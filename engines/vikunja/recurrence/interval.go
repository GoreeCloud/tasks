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
	"math"
	"time"
)

// addRepeatIntervalToTime advances t by whole multiples of duration until
// it is strictly after now. The previous O(n) loop made a one-second
// interval with an ancient due_date trivial DoS (GHSA-r4fg-73rc-hhh7);
// this computes the answer in constant time.
func addRepeatIntervalToTime(now, t time.Time, duration time.Duration) time.Time {
	if duration <= 0 {
		return t
	}

	// Preserve the original contract: always advance t by at least one
	// interval, even when t is already at or after now.
	if !t.Before(now) {
		return t.Add(duration)
	}

	// time.Time.Sub saturates at math.MaxInt64 nanoseconds (~292 years).
	// Fall back to "one interval past now" for pathologically old t.
	diff := now.Sub(t)
	if diff == math.MaxInt64 {
		return now.Add(duration)
	}

	intervals := int64(diff/duration) + 1

	// Guard against int64 overflow when multiplying intervals by duration.
	if intervals > math.MaxInt64/int64(duration) {
		return now.Add(duration)
	}

	return t.Add(time.Duration(intervals) * duration)
}

// Advance exposes the imported fixed-interval algorithm to the product adapter.
func Advance(now, due time.Time, interval time.Duration) time.Time {
	return addRepeatIntervalToTime(now, due, interval)
}
