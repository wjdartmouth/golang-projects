package main

import (
	"fmt"
	"testing"
)

func BenchmarkPostalLookup(b *testing.B) {
	db := &PostalDB{byCode: make(map[string][]PostalRecord, 100000)}
	for i := 1500000; i < 1600000; i++ {
		code := fmt.Sprint(i)
		db.byCode[code] = []PostalRecord{{PostalCode: code}}
	}
	for b.Loop() {
		db.lookup("150-0001")
	}
}
