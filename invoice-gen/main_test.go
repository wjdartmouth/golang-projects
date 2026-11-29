package main

import (
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
)

func TestComputeInvoice(t *testing.T) {
    tests := []struct {
        name string
        items []InvoiceItem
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
        {"current per-item rounding", []InvoiceItem{{Description: "fractional tax", Quantity: 1, UnitPrice: 105, TaxRate: TaxRateStandard}}, 105, 10, 115},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := computeInvoice(InvoiceRequest{SellerName: "Seller", BuyerName: "Buyer", Items: tt.items})
            if got.SubtotalExTax != tt.subtotal || got.TotalTax != tt.tax || got.TotalAmount != tt.total {
                t.Errorf("totals = (%d, %d, %d), want (%d, %d, %d)", got.SubtotalExTax, got.TotalTax, got.TotalAmount, tt.subtotal, tt.tax, tt.total)
            }
            if got.HTML == "" { t.Error("expected rendered HTML") }
        })
    }
}

func TestInvoiceTaxBreakdown(t *testing.T) {
    got := computeInvoice(InvoiceRequest{Items: []InvoiceItem{
        {Description: "service", Quantity: 2, UnitPrice: 1000, TaxRate: TaxRateStandard},
        {Description: "food", Quantity: 1, UnitPrice: 500, TaxRate: TaxRateReduced, IsReduced: true},
    }})
    if len(got.TaxBreakdown) != 2 { t.Fatalf("tax groups = %d, want 2", len(got.TaxBreakdown)) }
    groups := make(map[float64]TaxGroup)
    for _, g := range got.TaxBreakdown { groups[g.TaxRate] = g }
    if g := groups[TaxRateStandard]; g.SubtotalExTax != 2000 || g.TaxAmount != 200 { t.Errorf("standard tax group = %+v", g) }
    if g := groups[TaxRateReduced]; g.SubtotalExTax != 500 || g.TaxAmount != 40 || !g.IsReduced { t.Errorf("reduced tax group = %+v", g) }
}

func TestInvoiceGenerateHTTP(t *testing.T) {
    tests := []struct {
        name, method, body string
        status int
        contains string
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
            if rec.Code != tt.status { t.Errorf("status = %d, want %d: %s", rec.Code, tt.status, rec.Body.String()) }
            if !strings.Contains(rec.Body.String(), tt.contains) { t.Errorf("body %q missing %q", rec.Body.String(), tt.contains) }
        })
    }
}

func TestInvoiceHTMLResponse(t *testing.T) {
    req := httptest.NewRequest(http.MethodPost, "/api/v1/invoice/generate?format=html",
        strings.NewReader(`{"seller_name":"Seller","buyer_name":"Buyer","items":[{"description":"Service","quantity":1,"unit_price":1000,"tax_rate":0.1}]}`))
    rec := httptest.NewRecorder()
    handleGenerate(rec, req)
    if rec.Code != http.StatusOK { t.Fatalf("status = %d: %s", rec.Code, rec.Body.String()) }
    if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") { t.Errorf("content type = %q", got) }
    if !strings.Contains(rec.Body.String(), "請求書") { t.Error("HTML missing invoice heading") }
}
