package recurrence

import (
	"testing"
	"time"
)

func TestNext(t *testing.T) {
	d := time.Date(2026, 1, 31, 9, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name                 string
		s                    Schedule
		due, completed, want time.Time
	}{
		{"fixed catchup", Schedule{Mode: Fixed, Interval: 24 * time.Hour}, d, d.Add(48 * time.Hour), d.Add(72 * time.Hour)},
		{"completion-relative", Schedule{Mode: CompletionRelative, Interval: time.Hour}, d, d.Add(48 * time.Hour), d.Add(49 * time.Hour)},
		{"month end", Schedule{Mode: Monthly, Zone: "UTC"}, d, d, time.Date(2026, 2, 28, 9, 0, 0, 0, time.UTC)},
		{"leap month", Schedule{Mode: Monthly, Zone: "UTC"}, time.Date(2028, 1, 31, 9, 0, 0, 0, time.UTC), d, time.Date(2028, 2, 29, 9, 0, 0, 0, time.UTC)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.s.Next(tc.due, tc.completed)
			if err != nil || !got.Equal(tc.want) {
				t.Fatalf("got %v %v; want %v", got, err, tc.want)
			}
		})
	}
}
func TestInvalid(t *testing.T) {
	d := time.Date(2026, 1, 31, 9, 0, 0, 0, time.UTC)
	for _, s := range []Schedule{{Mode: Fixed}, {Mode: CompletionRelative, Interval: -time.Second}, {Mode: Monthly, Zone: "Local"}, {Mode: Monthly, Zone: "Invalid/Zone"}, {Mode: "unknown"}} {
		if _, err := s.Next(d, d); err == nil {
			t.Fatalf("accepted invalid schedule: %+v", s)
		}
	}
	if _, err := (Schedule{Mode: Fixed, Interval: time.Second}).Next(time.Time{}, d); err == nil {
		t.Fatal("accepted missing due")
	}
}
func TestMonthlyLocalHourAcrossDST(t *testing.T) {
	zone, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	d := time.Date(2026, 2, 15, 9, 0, 0, 0, zone)
	got, err := (Schedule{Mode: Monthly, Zone: "America/Chicago"}).Next(d, d)
	if err != nil || got.Hour() != 9 || got.Month() != time.March {
		t.Fatalf("got %v %v", got, err)
	}
}
