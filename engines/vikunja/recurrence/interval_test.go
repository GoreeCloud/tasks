// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package recurrence

import (
	"testing"
	"time"
)

func TestAddRepeatIntervalToTime(t *testing.T) {
	now := time.Date(2026, 4, 9, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour

	tests := []struct {
		name     string
		now      time.Time
		t        time.Time
		duration time.Duration
		want     time.Time
	}{
		{
			name:     "one day interval, t one day before now",
			now:      now,
			t:        now.Add(-day),
			duration: day,
			want:     now.Add(day),
		},
		{
			name:     "one day interval, t exactly one week before now",
			now:      now,
			t:        now.Add(-7 * day),
			duration: day,
			want:     now.Add(day),
		},
		{
			name:     "t in the far past (PoC case) completes with sane result",
			now:      now,
			t:        time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC),
			duration: time.Second,
			want:     now.Add(time.Second),
		},
		{
			name:     "zero t saturates and falls back",
			now:      now,
			t:        time.Time{},
			duration: time.Hour,
			want:     now.Add(time.Hour),
		},
		{
			name:     "t after now still advances by one interval",
			now:      now,
			t:        now.Add(time.Hour),
			duration: day,
			want:     now.Add(time.Hour + day),
		},
		{
			name:     "t equals now still advances",
			now:      now,
			t:        now,
			duration: day,
			want:     now.Add(day),
		},
		{
			name:     "zero duration returns t unchanged",
			now:      now,
			t:        now.Add(-day),
			duration: 0,
			want:     now.Add(-day),
		},
		{
			name:     "negative duration returns t unchanged",
			now:      now,
			t:        now.Add(-day),
			duration: -time.Hour,
			want:     now.Add(-day),
		},
		{
			name:     "tiny duration on ancient date does not overflow",
			now:      now,
			t:        time.Date(1800, 1, 1, 0, 0, 0, 0, time.UTC),
			duration: 1,
			want:     now.Add(1),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := addRepeatIntervalToTime(tc.now, tc.t, tc.duration)
			if !tc.want.Equal(got) {
				t.Fatalf("want %v; got %v", tc.want, got)
			}
		})
	}
}
