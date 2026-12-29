// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright 2026 GoreeCloud and contributors.

// Package postgres stores task snapshots and completion receipts atomically.
// A scope ID must come from a trusted service after authorization. This
// storage layer is not authentication, sharing policy, or a public API.
package postgres

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/GoreeCloud/tasks/core/tasks"
)

//go:embed schema.sql
var schema string

var (
	ErrNotFound      = errors.New("task not found")
	ErrAlreadyExists = errors.New("task already exists")
	ErrCorrupt       = errors.New("stored task data inconsistent")
)

type Store struct{ db *sql.DB }

func New(db *sql.DB) *Store { return &Store{db: db} }

// Init creates only the initial schema in the caller's dedicated development
// database. A versioned migration system is required before production use.
func (s *Store) Init(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, stmt := range strings.Split(schema, ";") {
		if strings.TrimSpace(stmt) != "" {
			if _, err = tx.ExecContext(ctx, stmt); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
func validKey(x string) bool {
	return x != "" && len(x) <= 128 && utf8.ValidString(x) &&
		strings.TrimSpace(x) == x && !strings.ContainsAny(x, "\x00\r\n\t")
}
func validate(scope, id string) error {
	if !validKey(scope) || !validKey(id) {
		return tasks.ErrInvalid
	}
	return nil
}
func marshal(t tasks.Task) ([]byte, error) {
	snap := t.Snapshot()
	if snap.Revision > math.MaxInt64 {
		return nil, tasks.ErrState
	}
	if _, err := tasks.Restore(snap); err != nil {
		return nil, err
	}
	return json.Marshal(snap)
}

type scanner interface{ Scan(...any) error }

func decode(row scanner, id string) (tasks.Task, error) {
	var raw []byte
	var rev int64
	if err := row.Scan(&raw, &rev); errors.Is(err, sql.ErrNoRows) {
		return tasks.Task{}, ErrNotFound
	} else if err != nil {
		return tasks.Task{}, err
	}
	var snap tasks.Snapshot
	if err := json.Unmarshal(raw, &snap); err != nil || rev <= 0 || snap.Revision != uint64(rev) || snap.ID != id {
		return tasks.Task{}, ErrCorrupt
	}
	t, err := tasks.Restore(snap)
	if err != nil {
		return tasks.Task{}, ErrCorrupt
	}
	return t, nil
}
func (s *Store) Create(ctx context.Context, scope, id string, f tasks.Fields, at time.Time) (tasks.Task, error) {
	if err := validate(scope, id); err != nil {
		return tasks.Task{}, err
	}
	t, err := tasks.New(id, f, at)
	if err != nil {
		return tasks.Task{}, err
	}
	raw, err := marshal(t)
	if err != nil {
		return tasks.Task{}, err
	}
	r, err := s.db.ExecContext(ctx, "INSERT INTO tasks(scope_id,task_id,revision,snapshot) VALUES($1,$2,1,$3::jsonb) ON CONFLICT DO NOTHING", scope, id, string(raw))
	if err != nil {
		return tasks.Task{}, err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return tasks.Task{}, err
	}
	if n != 1 {
		return tasks.Task{}, ErrAlreadyExists
	}
	return t, nil
}
func (s *Store) Get(ctx context.Context, scope, id string) (tasks.Task, error) {
	if err := validate(scope, id); err != nil {
		return tasks.Task{}, err
	}
	return decode(s.db.QueryRowContext(ctx, "SELECT snapshot,revision FROM tasks WHERE scope_id=$1 AND task_id=$2", scope, id), id)
}

type transition func(tasks.Task) (tasks.Task, tasks.Completion, error)

func (s *Store) change(ctx context.Context, scope, id string, expected uint64, apply transition) (tasks.Task, tasks.Completion, error) {
	var empty tasks.Completion
	if err := validate(scope, id); err != nil {
		return tasks.Task{}, empty, err
	}
	if expected == 0 || expected >= math.MaxInt64 {
		return tasks.Task{}, empty, tasks.ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return tasks.Task{}, empty, err
	}
	defer tx.Rollback()
	current, err := decode(tx.QueryRowContext(ctx, "SELECT snapshot,revision FROM tasks WHERE scope_id=$1 AND task_id=$2 FOR UPDATE", scope, id), id)
	if err != nil {
		return tasks.Task{}, empty, err
	}
	if current.Snapshot().Revision != expected {
		return tasks.Task{}, empty, tasks.ErrConflict
	}
	next, event, err := apply(current)
	if err != nil {
		return tasks.Task{}, empty, err
	}
	if next.Snapshot().ID != id || next.Snapshot().Revision != expected+1 {
		return tasks.Task{}, empty, tasks.ErrState
	}
	raw, err := marshal(next)
	if err != nil {
		return tasks.Task{}, empty, err
	}
	r, err := tx.ExecContext(ctx, "UPDATE tasks SET revision=$1,snapshot=$2::jsonb WHERE scope_id=$3 AND task_id=$4 AND revision=$5", int64(expected+1), string(raw), scope, id, int64(expected))
	if err != nil {
		return tasks.Task{}, empty, err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return tasks.Task{}, empty, err
	}
	if n != 1 {
		return tasks.Task{}, empty, tasks.ErrConflict
	}
	if event.TaskID != "" {
		if event.TaskID != id || event.Revision != expected+1 {
			return tasks.Task{}, empty, tasks.ErrState
		}
		receipt, err := json.Marshal(event)
		if err != nil {
			return tasks.Task{}, empty, err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO task_completions(scope_id,task_id,revision,receipt) VALUES($1,$2,$3,$4::jsonb)", scope, id, int64(event.Revision), string(receipt)); err != nil {
			return tasks.Task{}, empty, err
		}
	}
	if err = tx.Commit(); err != nil {
		return tasks.Task{}, empty, fmt.Errorf("transaction commit outcome requires readback: %w", err)
	}
	return next, event, nil
}
func (s *Store) Edit(ctx context.Context, scope, id string, expected uint64, f tasks.Fields, at time.Time) (tasks.Task, error) {
	t, _, err := s.change(ctx, scope, id, expected, func(old tasks.Task) (tasks.Task, tasks.Completion, error) {
		next, err := old.Edit(expected, f, at)
		return next, tasks.Completion{}, err
	})
	return t, err
}
func (s *Store) Complete(ctx context.Context, scope, id string, expected uint64, at time.Time) (tasks.Task, tasks.Completion, error) {
	return s.change(ctx, scope, id, expected, func(old tasks.Task) (tasks.Task, tasks.Completion, error) { return old.Complete(expected, at) })
}
func (s *Store) Reopen(ctx context.Context, scope, id string, expected uint64, at time.Time) (tasks.Task, error) {
	t, _, err := s.change(ctx, scope, id, expected, func(old tasks.Task) (tasks.Task, tasks.Completion, error) {
		next, err := old.Reopen(expected, at)
		return next, tasks.Completion{}, err
	})
	return t, err
}

// History returns bounded receipt pages in increasing revision order. Scope
// authorization and the choice of page cursor are caller responsibilities.
func (s *Store) History(ctx context.Context, scope, id string, after uint64, limit int) ([]tasks.Completion, error) {
	if err := validate(scope, id); err != nil {
		return nil, err
	}
	if after > math.MaxInt64 || limit < 1 || limit > 1000 {
		return nil, tasks.ErrInvalid
	}
	if _, err := s.Get(ctx, scope, id); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, "SELECT receipt,revision FROM task_completions WHERE scope_id=$1 AND task_id=$2 AND revision>$3 ORDER BY revision LIMIT $4", scope, id, int64(after), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]tasks.Completion, 0)
	for rows.Next() {
		var raw []byte
		var rev int64
		var c tasks.Completion
		if err = rows.Scan(&raw, &rev); err != nil {
			return nil, err
		}
		if json.Unmarshal(raw, &c) != nil || rev <= 1 || c.Revision != uint64(rev) || c.TaskID != id || c.CompletedAt.IsZero() {
			return nil, ErrCorrupt
		}
		out = append(out, c)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// CompletionReceipt reads one committed receipt by the exact resulting task
// revision. It is read-only: a retry can settle an ambiguous completion without
// completing a later occurrence. It is not an idempotency-key API and does not
// prove which caller made the original change. Scope must be authorized upstream.
func (s *Store) CompletionReceipt(ctx context.Context, scope, id string, revision uint64) (tasks.Completion, error) {
	if err := validate(scope, id); err != nil {
		return tasks.Completion{}, err
	}
	if revision < 2 || revision > math.MaxInt64 {
		return tasks.Completion{}, tasks.ErrInvalid
	}
	var raw []byte
	var rev, current int64
	err := s.db.QueryRowContext(ctx, "SELECT c.receipt,c.revision,t.revision FROM task_completions c JOIN tasks t ON t.scope_id=c.scope_id AND t.task_id=c.task_id WHERE c.scope_id=$1 AND c.task_id=$2 AND c.revision=$3", scope, id, int64(revision)).Scan(&raw, &rev, &current)
	if errors.Is(err, sql.ErrNoRows) {
		return tasks.Completion{}, ErrNotFound
	}
	if err != nil {
		return tasks.Completion{}, err
	}
	var receipt tasks.Completion
	if json.Unmarshal(raw, &receipt) != nil || rev != int64(revision) || rev > current || receipt.Revision != revision || receipt.TaskID != id || receipt.CompletedAt.IsZero() {
		return tasks.Completion{}, ErrCorrupt
	}
	return receipt, nil
}
