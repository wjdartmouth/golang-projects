package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClockLifecycle(t *testing.T) {
	previous := db
	db = &Store{employees: map[string]*Employee{"test": {ID: "test"}}, attendance: make(map[string]*AttendanceRecord)}
	defer func() { db = previous }()
	for _, c := range []struct {
		kind, stamp   string
		status, count int
	}{
		{"clock_out", "08:00:00", 409, 0},
		{"clock_in", "09:00:00", 201, 1},
		{"clock_in", "10:00:00", 409, 1},
		{"clock_out", "08:00:00", 409, 1},
		{"clock_out", "18:00:00", 201, 2},
		{"clock_out", "19:00:00", 409, 2},
	} {
		w := httptest.NewRecorder()
		body := `{"employee_id":"test","type":"` + c.kind + `","timestamp":"2026-12-30T` + c.stamp + `+09:00"}`
		handleClock(w, httptest.NewRequest("POST", "/api/v1/clock", strings.NewReader(body)))
		if w.Code != c.status || len(db.clockRecords) != c.count {
			t.Fatalf("%s %s: got status %d records %d", c.kind, c.stamp, w.Code, len(db.clockRecords))
		}
	}
	att := db.attendance[attendanceKey("test", "2026-12-30")]
	if att == nil || att.ClockIn == nil || att.ClockOut == nil || att.ClockIn.Hour() != 9 || att.ClockOut.Hour() != 18 {
		t.Fatal("attendance timestamps changed unexpectedly")
	}
}
