package main

import (
	"testing"
	"time"
)

func TestAttendanceDailyBoundaries(t *testing.T) {
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.FixedZone("JST", 9*3600))
	for _, c := range []struct {
		name                                    string
		elapsed, supplied, rest, work, overtime int
	}{
		{"six hours", 360, 0, 0, 360, 0},
		{"over six", 361, 0, 45, 316, 0},
		{"eight hours", 480, 0, 45, 435, 0},
		{"over eight", 481, 0, 60, 421, 0},
		{"nine hours", 540, 60, 60, 480, 0},
		{"ten hours", 600, 60, 60, 540, 60},
		{"break exceeds shift", 30, 60, 60, 0, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			end := start.Add(time.Duration(c.elapsed) * time.Minute)
			got := computeAttendance("test", "2026-12-01", &start, &end, c.supplied)
			if got.BreakMinutes != c.rest || got.WorkMinutes != c.work || got.OvertimeMinutes != c.overtime {
				t.Fatalf("got break/work/overtime %d/%d/%d; want %d/%d/%d", got.BreakMinutes, got.WorkMinutes, got.OvertimeMinutes, c.rest, c.work, c.overtime)
			}
		})
	}
}

func TestLateNightWindow(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.FixedZone("JST", 9*3600))
	for _, c := range []struct{ start, end, want int }{
		{5, 22, 0}, {21, 23, 60}, {22, 29, 420}, {23, 26, 180}, {2, 6, 180}, {22, 22, 0}, {23, 22, 0},
	} {
		got := calcLateNightMinutes(day.Add(time.Duration(c.start)*time.Hour), day.Add(time.Duration(c.end)*time.Hour))
		if got != c.want {
			t.Errorf("%d–%d: got %d want %d", c.start, c.end, got, c.want)
		}
	}
}
