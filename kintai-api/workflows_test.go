package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

type workflow struct {
	t *testing.T
	h http.Handler
}

func (w workflow) call(token, method, path, body string, status int) map[string]any {
	w.t.Helper()
	r := request(w.h, method, path, body, token)
	if r.Code != status {
		w.t.Fatalf("%s %s got %d want %d: %.300s", method, path, r.Code, status, r.Body.String())
	}
	if r.Header().Get("Cache-Control") != "no-store" {
		w.t.Error("employee response can be cached")
	}
	var out map[string]any
	if err := json.Unmarshal(r.Body.Bytes(), &out); err != nil {
		w.t.Fatal(err)
	}
	return out
}

func newWorkflow(t *testing.T) workflow {
	w := workflow{t, testHandler(t, &backend{memory: newStore()})}
	w.call(adminToken, "POST", "employees", `{"name":"A","hire_date":"2010-01-01T00:00:00Z"}`, 201)
	return w
}

func TestAttendanceCorrectionAndReports(t *testing.T) {
	w := newWorkflow(t)
	profile := w.call(adminToken, "PATCH", "employees/emp-001", `{"name":"Tanaka","department":"Sales","position":"Lead","hourly_wage":2000}`, 200)
	if profile["department"] != "Sales" || profile["hourly_wage"] != 2000.0 {
		t.Fatal(profile)
	}
	day := "attendance/emp-001/2026-03-02"
	w.call(managerToken, "PUT", day, `{"clock_in":"09:00","clock_out":"18:00","break_minutes":60,"status":"出勤"}`, 200)
	w.call(managerToken, "PATCH", day, `{"clock_out":"19:00","note":"Correction"}`, 200)
	w.call(managerToken, "PATCH", day, `{"clock_out":"08:00"}`, 400)
	record := w.call(employeeToken, "GET", "attendance?date=2026-03-02", "", 200)
	if record["note"] != "Correction" || record["work_minutes"] != 540.0 {
		t.Fatal(record)
	}
	month := w.call(employeeToken, "GET", "attendance?month=2026-03", "", 200)
	if month["total_overtime_minutes"] != 60.0 || month["count"] != 1.0 {
		t.Fatal(month)
	}
	report := w.call(employeeToken, "GET", "reports/overtime?month=2026-03", "", 200)
	if report["total_overtime"] != "01:00" || report["total_pay"] != 18500.0 {
		t.Fatal(report)
	}
	all := w.call(managerToken, "GET", "reports/monthly?month=2026-03", "", 200)
	if all["employee_count"] != 1.0 || all["total_overtime_minutes"] != 60.0 {
		t.Fatal(all)
	}
	if stats := w.call(managerToken, "GET", "stats", "", 200); stats["total_attendance"] != 1.0 {
		t.Fatal(stats)
	}
}

func TestLeaveWorkflow(t *testing.T) {
	w := newWorkflow(t)
	initial := w.call(employeeToken, "GET", "leave/balance", "", 200)
	if initial["granted"] != 20.0 {
		t.Fatal(initial)
	}
	submit := func(body string, days float64) string {
		t.Helper()
		req := w.call(employeeToken, "POST", "leave", body, 201)
		if req["days"] != days || req["status"] != "pending" {
			t.Fatal(req)
		}
		return "leave/" + req["id"].(string) + "/approve"
	}
	// Friday through Monday counts only the two weekdays.
	path := submit(`{"employee_id":"emp-001","start_date":"2026-03-06","end_date":"2026-03-09"}`, 2)
	approve := `{"action":"approve","approved_by":"untrusted"}`
	decision := w.call(managerToken, "POST", path, approve, 200)
	if decision["approved_by"] != "boss" || decision["status"] != "approved" {
		t.Fatal(decision)
	}
	w.call(managerToken, "POST", path, approve, 409)
	overlap := submit(`{"employee_id":"emp-001","start_date":"2026-03-09"}`, 1)
	w.call(managerToken, "POST", overlap, approve, 409)
	w.call(managerToken, "POST", overlap, `{"action":"reject"}`, 200)
	half := submit(`{"employee_id":"emp-001","start_date":"2026-03-10","type":"午前半休"}`, 0.5)
	w.call(managerToken, "POST", half, approve, 200)
	if list := w.call(employeeToken, "GET", "leave?status=approved", "", 200); list["count"] != 2.0 {
		t.Fatal(list)
	}
	if day := w.call(employeeToken, "GET", "attendance?date=2026-03-10", "", 200); day["status"] != "半休" {
		t.Fatal(day)
	}
	if weekend := w.call(employeeToken, "GET", "attendance?date=2026-03-07", "", 200); weekend["status"] != "記録なし" {
		t.Fatal(weekend)
	}
	if list := w.call(managerToken, "GET", "leave/balance", "", 200); list["count"] != 1.0 {
		t.Fatal(list)
	}
}

func TestInvalidWorkflows(t *testing.T) {
	w := newWorkflow(t)
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", "employees/unknown", "", 404},
		{"PATCH", "employees/unknown", "{}", 404},
		{"PATCH", "employees/emp-001", `{"hourly_wage":-1}`, 400},
		{"POST", "employees", `{"name":" "}`, 400},
		{"POST", "employees", `{"name":"X","hourly_wage":-1}`, 400},
		{"GET", "attendance", "", 400},
		{"GET", "attendance?employee_id=missing", "", 404},
		{"GET", "attendance?date=2026-02-29", "", 400},
		{"PUT", "attendance/emp-001/2026-03-02", `{"status":"unknown"}`, 400},
		{"PUT", "attendance/emp-001/2026-03-02", `{"break_minutes":-1}`, 400},
		{"PUT", "attendance/missing/2026-03-02", "{}", 404},
		{"POST", "leave", "{}", 400},
		{"POST", "leave", `{"employee_id":"missing","start_date":"2026-03-02"}`, 404},
		{"POST", "leave", `{"employee_id":"emp-001","start_date":"2026-03-07"}`, 400},
		{"POST", "leave", `{"employee_id":"emp-001","start_date":"2026-03-02","type":"invalid"}`, 400},
		{"POST", "leave", `{"employee_id":"emp-001","start_date":"2026-03-02","end_date":"2026-03-03","type":"午前半休"}`, 400},
		{"POST", "leave/missing/approve", `{"action":"approve"}`, 404},
		{"POST", "leave/missing/approve", `{"action":"invalid"}`, 400},
		{"GET", "leave/balance?employee_id=unknown", "", 404},
		{"GET", "reports/overtime", "", 400},
		{"GET", "reports/overtime?employee_id=missing", "", 404},
		{"GET", "reports/monthly?employee_id=missing", "", 404},
	} {
		w.call(adminToken, tc.method, tc.path, tc.body, tc.status)
	}
}

func TestDemoReports(t *testing.T) {
	s := newStore()
	s.seedData()
	w := workflow{t, testHandler(t, &backend{memory: s})}
	stats := w.call(managerToken, "GET", "stats", "", 200)
	summary := w.call(managerToken, "GET", "reports/monthly", "", 200)
	if summary["employee_count"] != stats["total_employees"] || stats["total_employees"] != 5.0 {
		t.Fatal("demo employees missing from report")
	}
}
