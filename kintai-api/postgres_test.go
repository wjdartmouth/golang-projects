package main

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"
)

// Requires a fresh database with migrations/001_kintai.sql applied.
func TestPostgresLifecycle(t *testing.T) {
	dsn := os.Getenv("TEST_KINTAI_DATABASE_URL")
	if dsn == "" {
		t.Skip("disposable PostgreSQL not configured")
	}
	connect := func() *backend {
		b, err := openPostgres(dsn)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { b.pool.Close() })
		return b
	}
	b := connect()
	h := testHandler(t, b)
	call := func(method, path, body, token string, status int) []byte {
		w := request(h, method, path, body, token)
		if w.Code != status {
			t.Fatalf("%s %s got %d, want %d: %s", method, path, w.Code, status, w.Body.String())
		}
		return w.Body.Bytes()
	}
	var empty bool
	if err := b.pool.QueryRow("SELECT payload='{}'::jsonb FROM kintai_state WHERE id=1").Scan(&empty); err != nil || !empty {
		t.Fatal("integration test requires an empty migrated database")
	}
	call("POST", "employees", `{"name":"Test","hire_date":"2015-01-01T00:00:00Z"}`, adminToken, 201)
	call("POST", "clock", `{"employee_id":"emp-001","type":"clock_in","timestamp":"2026-03-03T09:00:00+09:00"}`, managerToken, 201)
	var leave LeaveRequest
	data := call("POST", "leave", `{"employee_id":"emp-001","start_date":"2026-03-02"}`, employeeToken, 201)
	if err := json.Unmarshal(data, &leave); err != nil || leave.ID == "" {
		t.Fatal("missing leave ID")
	}
	b.pool.Close()
	b = connect()
	h = testHandler(t, b)
	other := testHandler(t, connect())
	statuses := make(chan int, 2)
	for _, handler := range []http.Handler{h, other} {
		go func() {
			statuses <- request(handler, "POST", "leave/"+leave.ID+"/approve", `{"action":"approve","approved_by":"spoof"}`, managerToken).Code
		}()
	}
	first, second := <-statuses, <-statuses
	if !((first == 200 && second == 409) || (first == 409 && second == 200)) {
		t.Fatalf("approval outcomes %d and %d", first, second)
	}
	call("POST", "clock", `{"employee_id":"emp-001","type":"clock_out","timestamp":"2026-03-03T18:00:00+09:00"}`, managerToken, 201)
	var att AttendanceRecord
	if err := json.Unmarshal(call("GET", "attendance?date=2026-03-03", "", employeeToken, 200), &att); err != nil || att.WorkMinutes != 480 {
		t.Fatalf("unexpected attendance %+v", att)
	}
	var count int
	var approver string
	var used float64
	err := b.pool.QueryRow("SELECT (SELECT count(*) FROM kintai_clock_events),payload->'requests'->$1->>'approved_by', payload->'balances'->'emp-001:2026'->>'used' FROM kintai_state WHERE id=1", leave.ID).Scan(&count, &approver, &used)
	if err != nil || count != 2 || approver != "boss" || used != 1 {
		t.Fatalf("events %d approver %s used %v err %v", count, approver, used, err)
	}
	b.pool.Close()
	call("GET", "employees", "", adminToken, 503)
}
