package main

import "testing"

func BenchmarkInvoiceWithHTML(b *testing.B) {
	req := sampleRequest()
	for b.Loop() {
		computeInvoice(req)
	}
}
