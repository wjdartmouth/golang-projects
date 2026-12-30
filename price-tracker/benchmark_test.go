package main

import (
	"testing"
	"time"
)

func BenchmarkSummarize500(b *testing.B) {
	history := make([]PricePoint, 500)
	now := time.Now()
	for i := range history {
		history[i] = PricePoint{Price: 10000 + i%200, CapturedAt: now.Add(-time.Duration(499-i) * time.Hour)}
	}
	for b.Loop() {
		summarizeHistory("product", PlatformRakuten, history)
	}
}
