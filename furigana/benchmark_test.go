package main

import "testing"

func BenchmarkInjectFurigana(b *testing.B) {
	mw := New(Options{})
	const input = "<p>日本の学校で日本語を勉強します。</p><code>日本</code>"
	for b.Loop() {
		if _, _, err := mw.InjectFurigana(input); err != nil {
			b.Fatal(err)
		}
	}
}
