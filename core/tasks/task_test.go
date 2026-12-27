// SPDX-License-Identifier: AGPL-3.0-or-later
package tasks

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/GoreeCloud/tasks/adapters/recurrence"
)

var instant = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

func fixture(t *testing.T, f Fields) Task {
	t.Helper()
	x, err := New("task-1", f, instant)
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestOrdinaryLifecycle(t *testing.T) {
	original := fixture(t, Fields{ListID: "home", Title: "  Groceries  "})
	s := original.Snapshot()
	if s.Fields.Title != "Groceries" || s.Revision != 1 {
		t.Fatal(s)
	}
	f := s.Fields
	f.Title = "Groceries and milk"
	f.ListID = "shopping"
	edited, err := original.Edit(1, f, instant.Add(time.Minute))
	if err != nil || edited.Snapshot().Fields.ListID != "shopping" || edited.Snapshot().Revision != 2 {
		t.Fatal(edited, err)
	}
	if original.Snapshot() != s {
		t.Fatal("original mutated")
	}
	done, event, err := edited.Complete(2, instant.Add(2*time.Minute))
	if err != nil || done.Snapshot().CompletedAt.IsZero() || event.Revision != 3 ||
		event.TaskID != "task-1" || !event.NextDue.IsZero() {
		t.Fatal(done, event, err)
	}
	if _, _, err := done.Complete(3, instant.Add(3*time.Minute)); !errors.Is(err, ErrState) {
		t.Fatal(err)
	}
	reopened, err := done.Reopen(3, instant.Add(4*time.Minute))
	if err != nil || !reopened.Snapshot().CompletedAt.IsZero() || reopened.Snapshot().Revision != 4 {
		t.Fatal(reopened, err)
	}
}

func TestRecurringCompletion(t *testing.T) {
	for _, tc := range []struct {
		name          string
		due, at, want time.Time
		schedule      recurrence.Schedule
	}{
		{"fixed", instant, instant.Add(3 * time.Hour), instant.Add(4 * time.Hour), recurrence.Schedule{Mode: recurrence.Fixed, Interval: time.Hour}},
		{"relative", instant.Add(10 * time.Hour), instant.Add(time.Hour), instant.Add(2 * time.Hour), recurrence.Schedule{Mode: recurrence.CompletionRelative, Interval: time.Hour}},
		{"monthly", time.Date(2027, 1, 31, 12, 0, 0, 0, time.UTC), instant.Add(time.Hour), time.Date(2027, 2, 28, 12, 0, 0, 0, time.UTC), recurrence.Schedule{Mode: recurrence.Monthly, Zone: "UTC"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			task := fixture(t, Fields{ListID: "home", Title: "Repeat", Due: tc.due, Repeat: tc.schedule})
			next, event, err := task.Complete(1, tc.at)
			if err != nil || !next.Snapshot().Fields.Due.Equal(tc.want) || !next.Snapshot().CompletedAt.IsZero() ||
				!event.NextDue.Equal(tc.want) || !event.OccurrenceDue.Equal(tc.due) || event.Revision != 2 {
				t.Fatal(next, event, err)
			}
			unchanged, empty, err := next.Complete(1, tc.at)
			if !errors.Is(err, ErrConflict) || unchanged.Snapshot() != next.Snapshot() || empty != (Completion{}) {
				t.Fatal(unchanged, empty, err)
			}
		})
	}
}

func TestValidationAndConflict(t *testing.T) {
	for _, f := range []Fields{
		{ListID: "home", Title: " "},
		{ListID: "", Title: "Task"},
		{ListID: "home", Title: strings.Repeat("a", 1025)},
		{ListID: "home", Title: "\xff"},
		{ListID: "home", Title: "Task", Description: "\x00"},
		{ListID: "home", Title: "Task", Priority: 5},
		{ListID: "home", Title: "Task", Repeat: recurrence.Schedule{Mode: recurrence.Fixed, Interval: time.Hour}},
		{ListID: "home", Title: "Task", Due: instant, Repeat: recurrence.Schedule{Interval: time.Hour}},
	} {
		if _, err := New("id", f, instant); !errors.Is(err, ErrInvalid) {
			t.Fatalf("accepted %+v: %v", f, err)
		}
	}
	task := fixture(t, Fields{ListID: "home", Title: "Task"})
	for _, tc := range []struct {
		rev  uint64
		at   time.Time
		want error
	}{
		{0, instant, ErrConflict}, {1, instant.Add(-time.Second), ErrInvalid}, {1, time.Time{}, ErrInvalid},
	} {
		next, event, err := task.Complete(tc.rev, tc.at)
		if !errors.Is(err, tc.want) || next.Snapshot() != task.Snapshot() || event != (Completion{}) {
			t.Fatal(next, event, err)
		}
	}
	if _, err := task.Reopen(1, instant); !errors.Is(err, ErrState) {
		t.Fatal(err)
	}
	done, _, err := task.Complete(1, instant)
	if err != nil {
		t.Fatal(err)
	}
	f := done.Snapshot().Fields
	f.Due = instant.Add(time.Hour)
	if _, err := done.Edit(2, f, instant); !errors.Is(err, ErrState) {
		t.Fatal(err)
	}
	if _, err := (Task{}).Reopen(0, instant); !errors.Is(err, ErrState) {
		t.Fatal(err)
	}
}

func TestRestoreInitialRevisionIntegrity(t *testing.T) {
	original := fixture(t, Fields{ListID: "home", Title: "Example"})
	initial := original.Snapshot()
	if got, err := Restore(initial); err != nil || got.Snapshot() != initial {
		t.Fatalf("valid initial revision: %v", err)
	}
	for _, tc := range []struct {
		name   string
		change func(*Snapshot)
	}{
		{"updated without revision", func(s *Snapshot) { s.UpdatedAt = s.CreatedAt.Add(time.Second) }},
		{"completed without revision", func(s *Snapshot) { s.CompletedAt = s.CreatedAt }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			corrupt := initial
			tc.change(&corrupt)
			if _, err := Restore(corrupt); !errors.Is(err, ErrInvalid) {
				t.Fatalf("accepted impossible initial snapshot: %v", err)
			}
		})
	}
	completed, _, err := original.Complete(1, instant)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := Restore(completed.Snapshot()); err != nil || got.Snapshot() != completed.Snapshot() {
		t.Fatalf("valid completed revision: %v", err)
	}
}
