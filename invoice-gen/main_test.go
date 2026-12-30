package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestComputeInvoice(t *testing.T) {
	tests := []struct {
		name                 string
		items                []InvoiceItem
		subtotal, tax, total int64
	}{
		{"empty invoice", nil, 0, 0, 0},
		{"standard 10 percent", []InvoiceItem{{Description: "service", Quantity: 2, UnitPrice: 1000, TaxRate: TaxRateStandard}}, 2000, 200, 2200},
		{"reduced 8 percent", []InvoiceItem{{Description: "food", Quantity: 1, UnitPrice: 500, TaxRate: TaxRateReduced, IsReduced: true}}, 500, 40, 540},
		{"default tax rate", []InvoiceItem{{Description: "service", Quantity: 1, UnitPrice: 1000}}, 1000, 100, 1100},
		{"mixed tax rates", []InvoiceItem{
			{Description: "service", Quantity: 1, UnitPrice: 1000, TaxRate: TaxRateStandard},
			{Description: "food", Quantity: 1, UnitPrice: 500, TaxRate: TaxRateReduced, IsReduced: true},
		}, 1500, 140, 1640},
		{"single line fractional tax", []InvoiceItem{{Description: "fractional tax", Quantity: 1, UnitPrice: 105, TaxRate: TaxRateStandard}}, 105, 10, 115},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := computeInvoice(InvoiceRequest{SellerName: "Seller", BuyerName: "Buyer", Items: tt.items})
			if got.SubtotalExTax != tt.subtotal || got.TotalTax != tt.tax || got.TotalAmount != tt.total {
				t.Errorf("totals = (%d, %d, %d), want (%d, %d, %d)", got.SubtotalExTax, got.TotalTax, got.TotalAmount, tt.subtotal, tt.tax, tt.total)
			}
			if got.HTML == "" {
				t.Error("expected rendered HTML")
			}
		})
	}
}

func TestInvoiceTaxBreakdown(t *testing.T) {
	got := computeInvoice(InvoiceRequest{Items: []InvoiceItem{
		{Description: "service", Quantity: 2, UnitPrice: 1000, TaxRate: TaxRateStandard},
		{Description: "food", Quantity: 1, UnitPrice: 500, TaxRate: TaxRateReduced, IsReduced: true},
	}})
	if len(got.TaxBreakdown) != 2 {
		t.Fatalf("tax groups = %d, want 2", len(got.TaxBreakdown))
	}
	groups := make(map[float64]TaxGroup)
	for _, g := range got.TaxBreakdown {
		groups[g.TaxRate] = g
	}
	if g := groups[TaxRateStandard]; g.SubtotalExTax != 2000 || g.TaxAmount != 200 {
		t.Errorf("standard tax group = %+v", g)
	}
	if g := groups[TaxRateReduced]; g.SubtotalExTax != 500 || g.TaxAmount != 40 || !g.IsReduced {
		t.Errorf("reduced tax group = %+v", g)
	}
}

func TestInvoiceGenerateHTTP(t *testing.T) {
	tests := []struct {
		name, method, body string
		status             int
		contains           string
	}{
		{"sample GET", http.MethodGet, "", 200, "\"total_amount\""},
		{"valid POST", http.MethodPost, `{"seller_name":"Seller","buyer_name":"Buyer","items":[{"description":"Service","quantity":1,"unit_price":1000,"tax_rate":0.1}]}`, 200, "\"total_amount\":1100"},
		{"malformed JSON", http.MethodPost, "{", 400, "invalid_json"},
		{"missing seller", http.MethodPost, `{"buyer_name":"Buyer"}`, 400, "missing_required"},
		{"missing buyer", http.MethodPost, `{"seller_name":"Seller"}`, 400, "missing_required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/api/v1/invoice/generate", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			handleGenerate(rec, req)
			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d: %s", rec.Code, tt.status, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("body %q missing %q", rec.Body.String(), tt.contains)
			}
		})
	}
}

func TestInvoiceHTMLResponse(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/invoice/generate?format=html",
		strings.NewReader(`{"seller_name":"Seller","buyer_name":"Buyer","items":[{"description":"Service","quantity":1,"unit_price":1000,"tax_rate":0.1}]}`))
	rec := httptest.NewRecorder()
	handleGenerate(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("content type = %q", got)
	}
	if !strings.Contains(rec.Body.String(), "請求書") {
		t.Error("HTML missing invoice heading")
	}
}

func TestInvoiceTaxRoundingPerRate(t *testing.T) {
	// Two 5-yen items yield one yen at 10%. The 8% lines cross a
	// separate rounding boundary even when the rates are interleaved.
	standard := InvoiceItem{Quantity: 1, UnitPrice: 5}
	reduced := InvoiceItem{Quantity: 1, UnitPrice: 7, TaxRate: TaxRateReduced, IsReduced: true}
	got := computeInvoice(InvoiceRequest{Items: []InvoiceItem{standard, reduced, standard, reduced}})
	if got.SubtotalExTax != 24 || got.TotalTax != 2 || got.TotalAmount != 26 || len(got.TaxBreakdown) != 2 {
		t.Fatalf("subtotal=%d tax=%d total=%d groups=%+v", got.SubtotalExTax, got.TotalTax, got.TotalAmount, got.TaxBreakdown)
	}
	for _, g := range got.TaxBreakdown {
		var tax, total int64
		for _, item := range got.Items {
			if item.TaxRate == g.TaxRate {
				tax += item.TaxAmount
				total += item.TotalAmount
			}
		}
		if g.TaxAmount != 1 || tax != g.TaxAmount || total != g.SubtotalIncTax {
			t.Errorf("line totals (%d tax, %d gross) disagree with %+v", tax, total, g)
		}
	}
	split := computeInvoice(InvoiceRequest{Items: []InvoiceItem{standard, reduced}})
	if split.TotalTax != 0 {
		t.Errorf("fractional tax from separate rates combined to %d", split.TotalTax)
	}
}

func TestInvoiceInputAndEscaping(t *testing.T) {
	for _, body := range []string{
		`{"seller_name":"A","buyer_name":"B","items":[]}`,
		`{"seller_name":"A","buyer_name":"B","items":[{"quantity":1,"unit_price":-10}]}`,
		`{"seller_name":"A","buyer_name":"B","items":[{"quantity":1,"unit_price":10,"tax_rate":2}]}`,
	} {
		w := httptest.NewRecorder()
		handleGenerate(w, httptest.NewRequest("POST", "/", strings.NewReader(body)))
		if w.Code != 400 {
			t.Errorf("accepted invalid invoice %s", body)
		}
	}
	req := sampleRequest()
	req.SellerName = "<company>"
	req.Items[0].Description = "<description>"
	req.Notes = "<notes>"
	result := computeInvoice(req)
	for _, text := range []string{"company", "description", "notes"} {
		if !strings.Contains(result.HTML, "&lt;"+text+"&gt;") {
			t.Errorf("unescaped %s", text)
		}
	}
}
