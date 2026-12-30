package main

import (
	"testing"
	"time"
)

func BenchmarkEveningShift(b *testing.B) {
	jst, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		b.Fatal(err)
	}
	start := time.Date(2026, 3, 2, 13, 0, 0, 0, jst)
	end := start.Add(10 * time.Hour)
	for b.Loop() {
		computeAttendance("emp-001", "2026-03-02", &start, &end, 60)
	}
}
