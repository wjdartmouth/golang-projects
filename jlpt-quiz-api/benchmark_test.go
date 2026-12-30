package main

import "testing"

func BenchmarkFilterN5(b *testing.B) {
	// Use exactly one copy of each embedded level, even after lifecycle tests.
	previous := allVocab
	defer func() { allVocab = previous }()
	allVocab = nil
	for _, level := range []string{"n5", "n4", "n3", "n2", "n1"} {
		allVocab = append(allVocab, mustLoad[[]Vocab]("data/vocab/"+level+".json")...)
	}
	for b.Loop() {
		filterVocab(N5, "")
	}
}
