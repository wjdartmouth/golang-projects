package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const adminToken = "test-only-admin-token-00000000000000"
const managerToken = "test-only-manager-token-000000000000"
const employeeToken = "test-only-employee-token-00000000000"

func testHandler(t *testing.T, b *backend) http.Handler {
	t.Helper()
	keys, err := parseCredentials(`[
 {"id":"admin","role":"admin","token":"` + adminToken + `"},
 {"id":"boss","role":"manager","token":"` + managerToken + `"},
 {"id":"emp-001","role":"employee","token":"` + employeeToken + `"}]`)
	if err != nil {
		t.Fatal(err)
	}
	return api{backend: b, keys: keys}.handler()
}

func request(h http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	h.ServeHTTP(w, r)
	return w
}

func TestCredentials(t *testing.T) {
	for _, raw := range []string{"", "null", "[]", `[{"id":"a","role":"admin","token":"short"}]`,
		`[{"id":"a","role":"admin","token":"` + adminToken + `"},{"id":"b","role":"manager","token":"` + adminToken + `"}]`} {
		if _, err := parseCredentials(raw); err == nil {
			t.Fatal("accepted invalid credentials")
		}
	}
}

func TestPermissions(t *testing.T) {
	s := newStore()
	h := testHandler(t, &backend{memory: s})
	for _, tc := range []struct {
		token, method, path, body string
		status                    int
	}{
		{"", "GET", "employees", "", 401}, {"invalid", "GET", "employees", "", 401},
		{managerToken, "POST", "employees", `{"name":"A"}`, 403},
		{adminToken, "POST", "employees", `{"name":"A","hire_date":"2020-01-01T00:00:00Z"}`, 201},
		{adminToken, "POST", "employees", `{"name":"B"}`, 201},
		{employeeToken, "GET", "employees", "", 403},
		{employeeToken, "GET", "employees/emp-001", "", 200},
		{employeeToken, "GET", "employees/emp-002", "", 403},
		{employeeToken, "PATCH", "employees/emp-001", `{"hourly_wage":1}`, 403},
		{employeeToken, "GET", "leave?employee_id=emp-002", "", 403},
		{employeeToken, "POST", "clock", `{"employee_id":"emp-002","type":"clock_in"}`, 403},
		{employeeToken, "POST", "leave", `{"employee_id":"emp-002","start_date":"2026-03-02"}`, 403},
		{employeeToken, "POST", "leave/abc/approve", `{"action":"approve"}`, 403},
		{employeeToken, "POST", "leave", `{"employee_id":"emp-001","start_date":"bad"}`, 400},
		{employeeToken, "GET", "attendance?month=2026-22", "", 400},
		{managerToken, "PUT", "attendance/emp-001/2026-03-02", `{"clock_in":"25:00"}`, 400},
		{managerToken, "GET", "employees", "", 200},
		{employeeToken, "GET", "stats", "", 403},
		{adminToken, "DELETE", "employees", "", 405},
		{adminToken, "GET", "unknown", "", 404},
	} {
		w := request(h, tc.method, tc.path, tc.body, tc.token)
		if w.Code != tc.status {
			t.Errorf("%s %s => %d, expected %d. %s", tc.method, tc.path, w.Code, tc.status, w.Body.String())
		}
		if w.Code >= 400 {
			var body map[string]string
			if json.Unmarshal(w.Body.Bytes(), &body) != nil || body["error"] == "" || body["message"] == "" {
				t.Errorf("invalid error %s", w.Body.String())
			}
		}
	}
	if len(s.attendance)+len(s.leaveRequests)+len(s.clockRecords) != 0 {
		t.Error("invalid or unauthorized request mutated state")
	}
	w := request(h, "GET", "reports/monthly", "", employeeToken)
	if w.Code != 200 || strings.Contains(w.Body.String(), "emp-002") {
		t.Error("employee report was not scoped")
	}
}
