package main

import "testing"

func BenchmarkCalendar2026(b *testing.B) {
	for b.Loop() {
		japaneseHolidays(2026)
	}
}
