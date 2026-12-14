// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright 2026 GoreeCloud and contributors.
package recurrence

import (
	"errors"
	engine "github.com/GoreeCloud/tasks/engines/vikunja/recurrence"
	"time"
)

type Mode string

const (
	Fixed              Mode = "fixed"
	CompletionRelative Mode = "completion-relative"
	Monthly            Mode = "monthly"
)

type Schedule struct {
	Mode     Mode
	Interval time.Duration
	// Zone is mandatory for calendar recurrence; IANA timezone.
	Zone string
}

// Next returns the next due instant without persisting or mutating a task.
// Fixed intervals are elapsed time, not calendar-day semantics. Monthly
// recurrence advances a single calendar month and clamps invalid month days.
// Callers must decide whether and how missed monthly occurrences are skipped.
func (s Schedule) Next(due, completed time.Time) (time.Time, error) {
	if due.IsZero() || completed.IsZero() {
		return time.Time{}, errors.New("due and completion instants required")
	}
	if due.Year() < 1 || due.Year() > 9999 || completed.Year() < 1 || completed.Year() > 9999 {
		return time.Time{}, errors.New("instant out of supported range")
	}
	var next time.Time
	switch s.Mode {
	case Fixed:
		if s.Interval <= 0 {
			return time.Time{}, errors.New("positive interval required")
		}
		next = engine.Advance(completed, due, s.Interval)
	case CompletionRelative:
		if s.Interval <= 0 {
			return time.Time{}, errors.New("positive interval required")
		}
		next = completed.Add(s.Interval)
	case Monthly:
		if s.Interval != 0 || s.Zone == "" || s.Zone == "Local" {
			return time.Time{}, errors.New("monthly mode requires explicit timezone and no interval")
		}
		zone, err := time.LoadLocation(s.Zone)
		if err != nil {
			return time.Time{}, errors.New("invalid timezone")
		}
		d := due.In(zone)
		day := d.Day()
		last := time.Date(d.Year(), d.Month()+2, 0, 0, 0, 0, 0, time.UTC).Day()
		if day > last {
			day = last
		}
		next = time.Date(d.Year(), d.Month()+1, day, d.Hour(), d.Minute(), d.Second(), d.Nanosecond(), zone)
	default:
		return time.Time{}, errors.New("unsupported recurrence mode")
	}
	if next.Year() < 1 || next.Year() > 9999 || !next.After(due) && s.Mode != CompletionRelative {
		return time.Time{}, errors.New("next occurrence outside supported range")
	}
	return next, nil
}
