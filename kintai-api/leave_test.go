package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLeaveDecisionIsFinal(t *testing.T) {
	original := db
	defer func() { db = original }()
	balance := &LeaveBalance{Remaining: 10}
	request := &LeaveRequest{
		EmployeeID: "a", Days: 1, Status: "pending", Type: LeaveTypeAnnual,
		StartDate: "invalid", EndDate: "2026-03-02",
	}
	db = &Store{
		attendance:    make(map[string]*AttendanceRecord),
		leaveRequests: map[string]*LeaveRequest{"b": request},
		leaveBalances: map[string]*LeaveBalance{leaveBalanceKey("a", time.Now().Year()): balance},
	}
	decide := func(action string) int {
		w := httptest.NewRecorder()
		handleLeaveApprove(w, httptest.NewRequest("POST", "/api/v1/leave/b/approve", strings.NewReader(`{"action":"`+action+`"}`)), "b")
		return w.Code
	}
	if decide("invalid") != 400 || request.Status != "pending" {
		t.Fatal("invalid decision should leave request pending")
	}
	if decide("approve") != 400 || request.Status != "pending" {
		t.Fatal("invalid dates should leave request pending")
	}
	request.StartDate = request.EndDate
	statuses := make(chan int, 2)
	for i := 0; i < 2; i++ {
		go func() { statuses <- decide("approve") }()
	}
	counts := map[int]int{}
	for i := 0; i < 2; i++ {
		counts[<-statuses]++
	}
	if counts[200] != 1 || counts[409] != 1 {
		t.Fatalf("expected one approval and one conflict, got %v", counts)
	}
	if decide("reject") != 409 || request.Status != "approved" {
		t.Error("reversed a completed decision")
	}
	if balance.Remaining != 9 || balance.Used != 1 || len(db.attendance) != 1 {
		t.Errorf("unexpected leave balance %+v, attendance records %d", balance, len(db.attendance))
	}
}
