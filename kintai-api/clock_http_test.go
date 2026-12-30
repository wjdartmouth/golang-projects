package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClockInvalidRequests(t *testing.T) {
	previous := db
	db = &Store{employees: map[string]*Employee{"test": {ID: "test"}}, attendance: make(map[string]*AttendanceRecord)}
	defer func() { db = previous }()
	for _, c := range []struct {
		method, body, code string
		status             int
	}{
		{"GET", "", "method_not_allowed", 405},
		{"POST", "{", "invalid_json", 400},
		{"POST", `{"employee_id":"test","type":"unknown"}`, "invalid_type", 400},
		{"POST", `{"employee_id":"missing","type":"clock_in"}`, "employee_not_found", 404},
		{"POST", `{"employee_id":"test","type":"clock_in","timestamp":"invalid"}`, "invalid_timestamp", 400},
	} {
		t.Run(c.code, func(t *testing.T) {
			w := httptest.NewRecorder()
			handleClock(w, httptest.NewRequest(c.method, "/api/v1/clock", strings.NewReader(c.body)))
			var body map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if w.Code != c.status || body["error"] != c.code {
				t.Fatalf("got %d %v", w.Code, body)
			}
			if len(db.clockRecords) != 0 || len(db.attendance) != 0 {
				t.Fatal("rejected request mutated store")
			}
		})
	}
}
