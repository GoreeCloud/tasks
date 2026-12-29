// SPDX-License-Identifier: AGPL-3.0-or-later
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"github.com/GoreeCloud/tasks/adapters/recurrence"
	"github.com/GoreeCloud/tasks/core/tasks"
	_ "github.com/jackc/pgx/v5/stdlib"
	"os"
	"sync"
	"testing"
	"time"
)

func TestPostgresLifecycle(t *testing.T) {
	dsn := os.Getenv("TASKS_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("requires disposable PostgreSQL instance")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := New(db)
	if err = store.Init(ctx); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 14, 12, 0, 0, 123456789, time.UTC)
	fields := tasks.Fields{ListID: "home", Title: "Groceries", Due: now, Repeat: recurrence.Schedule{Mode: recurrence.Fixed, Interval: time.Hour}}
	if _, err = store.Create(ctx, "family-a", "task-1", fields, now); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Create(ctx, "family-a", "task-1", fields, now); !errors.Is(err, ErrAlreadyExists) {
		t.Fatal(err)
	}
	if _, err = store.Get(ctx, "family-b", "task-1"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, _, err = store.Complete(ctx, "family-b", "task-1", 1, now); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err = store.Create(ctx, "family-b", "task-1", tasks.Fields{ListID: "private", Title: "Other"}, now); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, err := store.Complete(ctx, "family-a", "task-1", 1, now.Add(time.Hour))
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	ok, conflict := 0, 0
	for err := range results {
		if err == nil {
			ok++
		} else if errors.Is(err, tasks.ErrConflict) {
			conflict++
		} else {
			t.Fatal(err)
		}
	}
	if ok != 1 || conflict != 7 {
		t.Fatalf("success=%d conflict=%d", ok, conflict)
	}
	// New connection pool reads committed state and history.
	db2, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	store = New(db2)
	got, err := store.Get(ctx, "family-a", "task-1")
	if err != nil || got.Snapshot().Revision != 2 || !got.Snapshot().Fields.Due.Equal(now.Add(2*time.Hour)) {
		t.Fatal(got, err)
	}
	hist, err := store.History(ctx, "family-a", "task-1", 0, 100)
	if err != nil || len(hist) != 1 || hist[0].Revision != 2 || !hist[0].OccurrenceDue.Equal(now) {
		t.Fatal(hist, err)
	}
	other, err := store.History(ctx, "family-b", "task-1", 0, 100)
	if err != nil || len(other) != 0 {
		t.Fatal(other, err)
	}
	// Force a completion-receipt conflict in this isolated fixture: update must roll back.
	if _, err = db2.ExecContext(ctx, "INSERT INTO task_completions(scope_id,task_id,revision,receipt) VALUES($1,$2,3,'{}'::jsonb)", "family-a", "task-1"); err != nil {
		t.Fatal(err)
	}
	if _, _, err = store.Complete(ctx, "family-a", "task-1", 2, now.Add(2*time.Hour)); err == nil {
		t.Fatal("expected receipt insertion failure")
	}
	got, err = store.Get(ctx, "family-a", "task-1")
	if err != nil || got.Snapshot().Revision != 2 {
		t.Fatal(got, err)
	}
	if _, err = db2.ExecContext(ctx, "DELETE FROM task_completions WHERE scope_id=$1 AND task_id=$2 AND revision=3", "family-a", "task-1"); err != nil {
		t.Fatal(err)
	}
	// Ordinary task edit/complete/reopen, persistence and pagination.
	f := tasks.Fields{ListID: "inbox", Title: "Wash dishes"}
	if _, err = store.Create(ctx, "family-a", "task-2", f, now); err != nil {
		t.Fatal(err)
	}
	f.Title = "Wash pans"
	if _, err = store.Edit(ctx, "family-a", "task-2", 1, f, now); err != nil {
		t.Fatal(err)
	}
	if _, _, err = store.Complete(ctx, "family-a", "task-2", 2, now); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Reopen(ctx, "family-a", "task-2", 3, now); err != nil {
		t.Fatal(err)
	}
	if _, _, err = store.Complete(ctx, "family-a", "task-2", 4, now); err != nil {
		t.Fatal(err)
	}
	page, err := store.History(ctx, "family-a", "task-2", 0, 1)
	if err != nil || len(page) != 1 || page[0].Revision != 3 {
		t.Fatal(page, err)
	}
	page, err = store.History(ctx, "family-a", "task-2", 3, 1)
	if err != nil || len(page) != 1 || page[0].Revision != 5 {
		t.Fatal(page, err)
	}
	receipt, err := store.CompletionReceipt(ctx, "family-a", "task-2", 3)
	if err != nil || receipt.Revision != 3 || !receipt.CompletedAt.Equal(now) {
		t.Fatal(receipt, err)
	}
	if _, err = store.CompletionReceipt(ctx, "family-b", "task-2", 3); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err = store.CompletionReceipt(ctx, "family-a", "task-2", 4); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	// Reading an old receipt after a later completion must not mutate the task.
	after, err := store.Get(ctx, "family-a", "task-2")
	if err != nil || after.Snapshot().Revision != 5 {
		t.Fatal(after, err)
	}

}

func TestCompletionReceiptValidation(t *testing.T) {
	// Invalid requests must be rejected before touching a database.
	s := New(nil)
	for _, rev := range []uint64{0, 1, ^uint64(0)} {
		if _, err := s.CompletionReceipt(context.Background(), "scope", "task", rev); !errors.Is(err, tasks.ErrInvalid) {
			t.Fatal(err)
		}
	}
	if _, err := s.CompletionReceipt(context.Background(), "", "task", 2); !errors.Is(err, tasks.ErrInvalid) {
		t.Fatal(err)
	}
}
