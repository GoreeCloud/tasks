// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright 2026 GoreeCloud and contributors.

// Package tasks implements deterministic task lifecycle transitions.
// Persistence, authentication, resource authorization and idempotent command
// receipts belong to the application service; this package performs no I/O.
package tasks

import (
	"errors"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/GoreeCloud/tasks/adapters/recurrence"
)

var (
	ErrInvalid  = errors.New("invalid task input")
	ErrConflict = errors.New("task revision conflict")
	ErrState    = errors.New("invalid task state transition")
)

// Fields contains editable task content. ID and revision are not editable.
type Fields struct {
	ListID      string
	Title       string
	Description string
	Priority    uint8               // 0 = none, 1 through 4 = increasing priority.
	Due         time.Time           // zero means unscheduled.
	Repeat      recurrence.Schedule // zero value means nonrecurring.
}

// Snapshot is a value copy; changes to it do not modify the Task.
type Snapshot struct {
	ID          string
	Fields      Fields
	Revision    uint64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt time.Time // zero when open, including the next recurring occurrence.
}

// Task has no exported mutable state. Its zero value is invalid.
type Task struct{ state Snapshot }

// Completion describes a single successful completion for transactional
// history persistence by a future application service.
type Completion struct {
	TaskID        string
	Revision      uint64
	OccurrenceDue time.Time
	CompletedAt   time.Time
	NextDue       time.Time // zero for nonrecurring tasks.
}

func validID(s string) bool {
	return s != "" && len(s) <= 128 && utf8.ValidString(s) &&
		strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}

func validInstant(t time.Time) bool {
	return !t.IsZero() && t.Year() >= 1 && t.Year() <= 9999
}

func normalize(f Fields) (Fields, error) {
	f.Title = strings.TrimSpace(f.Title)
	if !validID(f.ListID) || f.Title == "" || len(f.Title) > 1024 ||
		!utf8.ValidString(f.Title) || strings.ContainsRune(f.Title, 0) ||
		len(f.Description) > 65536 || !utf8.ValidString(f.Description) ||
		strings.ContainsRune(f.Description, 0) || f.Priority > 4 ||
		(!f.Due.IsZero() && !validInstant(f.Due)) {
		return Fields{}, ErrInvalid
	}
	if f.Repeat.Mode == "" {
		if f.Repeat != (recurrence.Schedule{}) {
			return Fields{}, ErrInvalid
		}
	} else {
		if (f.Repeat.Mode == recurrence.Fixed || f.Repeat.Mode == recurrence.CompletionRelative) && f.Repeat.Zone != "" {
			return Fields{}, ErrInvalid
		}
		if _, err := f.Repeat.Next(f.Due, f.Due); err != nil {
			return Fields{}, ErrInvalid
		}
	}
	return f, nil
}

func New(id string, fields Fields, at time.Time) (Task, error) {
	if !validID(id) || !validInstant(at) {
		return Task{}, ErrInvalid
	}
	f, err := normalize(fields)
	if err != nil {
		return Task{}, err
	}
	return Task{Snapshot{ID: id, Fields: f, Revision: 1, CreatedAt: at, UpdatedAt: at}}, nil
}

func (t Task) Snapshot() Snapshot { return t.state }

func (t Task) check(expected uint64, at time.Time) error {
	if t.state.Revision == 0 || t.state.Revision == math.MaxUint64 {
		return ErrState
	}
	if expected != t.state.Revision {
		return ErrConflict
	}
	if !validInstant(at) || at.Before(t.state.UpdatedAt) {
		return ErrInvalid
	}
	return nil
}

func (t Task) advance(at time.Time) Task {
	t.state.Revision++
	t.state.UpdatedAt = at
	return t
}

// Edit replaces editable fields. Scheduling a completed task requires reopening
// it first; otherwise recurring completion semantics could become ambiguous.
func (t Task) Edit(expected uint64, fields Fields, at time.Time) (Task, error) {
	if err := t.check(expected, at); err != nil {
		return t, err
	}
	f, err := normalize(fields)
	if err != nil {
		return t, err
	}
	if !t.state.CompletedAt.IsZero() &&
		(!f.Due.Equal(t.state.Fields.Due) || f.Repeat != t.state.Fields.Repeat) {
		return t, ErrState
	}
	t.state.Fields = f
	return t.advance(at), nil
}

// Complete records one completion. Recurring tasks remain open with the next
// occurrence, while ordinary tasks close. Failed operations return the original
// value and no receipt. A transactional store must atomically persist both
// the new revision and receipt, and compare the expected stored revision.
func (t Task) Complete(expected uint64, at time.Time) (Task, Completion, error) {
	if err := t.check(expected, at); err != nil {
		return t, Completion{}, err
	}
	if !t.state.CompletedAt.IsZero() {
		return t, Completion{}, ErrState
	}
	event := Completion{TaskID: t.state.ID, OccurrenceDue: t.state.Fields.Due, CompletedAt: at}
	if t.state.Fields.Repeat.Mode != "" {
		next, err := t.state.Fields.Repeat.Next(t.state.Fields.Due, at)
		if err != nil {
			return t, Completion{}, ErrInvalid
		}
		t.state.Fields.Due = next
		event.NextDue = next
	} else {
		t.state.CompletedAt = at
	}
	t = t.advance(at)
	event.Revision = t.state.Revision
	return t, event, nil
}

func (t Task) Reopen(expected uint64, at time.Time) (Task, error) {
	if err := t.check(expected, at); err != nil {
		return t, err
	}
	if t.state.CompletedAt.IsZero() {
		return t, ErrState
	}
	t.state.CompletedAt = time.Time{}
	return t.advance(at), nil
}

// Restore validates a snapshot loaded from trusted durable storage. It never
// accepts a zero revision, inconsistent timestamps, or a completed repeat.
func Restore(s Snapshot) (Task, error) {
	if !validID(s.ID) || s.Revision == 0 || !validInstant(s.CreatedAt) ||
		!validInstant(s.UpdatedAt) || s.UpdatedAt.Before(s.CreatedAt) {
		return Task{}, ErrInvalid
	}
	// Revision one is exactly the result of New, never an edit or completion.
	if s.Revision == 1 && (!s.UpdatedAt.Equal(s.CreatedAt) || !s.CompletedAt.IsZero()) {
		return Task{}, ErrInvalid
	}
	f, err := normalize(s.Fields)
	if err != nil || f != s.Fields {
		return Task{}, ErrInvalid
	}
	if !s.CompletedAt.IsZero() && (!validInstant(s.CompletedAt) ||
		s.CompletedAt.Before(s.CreatedAt) || s.CompletedAt.After(s.UpdatedAt) ||
		s.Fields.Repeat.Mode != "") {
		return Task{}, ErrInvalid
	}
	return Task{s}, nil
}
