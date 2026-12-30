package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newSampleDB() *PostalDB {
	d := &PostalDB{byCode: make(map[string][]PostalRecord), byPref: make(map[string][]PostalRecord)}
	d.loadSampleData()
	return d
}

func TestPostalLookup(t *testing.T) {
	d := newSampleDB()
	for _, tt := range []struct {
		code  string
		found bool
		city  string
	}{
		{"1500001", true, "渋谷区"},
		{"150-0001", true, "渋谷区"},
		{" 1500001 ", true, "渋谷区"},
		{"9999999", false, ""},
	} {
		t.Run(tt.code, func(t *testing.T) {
			records, ok := d.lookup(tt.code)
			if ok != tt.found {
				t.Fatalf("found=%v, want %v", ok, tt.found)
			}
			if ok && (len(records) == 0 || records[0].City != tt.city) {
				t.Errorf("unexpected records: %+v", records)
			}
		})
	}
}

func TestPostalSearch(t *testing.T) {
	d := newSampleDB()
	results := d.search("渋谷区", 20)
	if len(results) < 2 {
		t.Fatalf("expected multiple Shibuya records, got %d", len(results))
	}
	for _, r := range results {
		if !strings.Contains(r.FullAddress, "渋谷区") {
			t.Errorf("unexpected address: %s", r.FullAddress)
		}
	}
	if got := len(d.search("東京都", 1)); got != 1 {
		t.Errorf("limited results=%d, want 1", got)
	}
}

func TestPostalParsing(t *testing.T) {
	for _, tt := range []struct {
		input string
		want  []string
	}{
		{`a,"b,c",d`, []string{"a", "b,c", "d"}},
		{"a,b,", []string{"a", "b", ""}},
	} {
		got := parseCSVLine(tt.input)
		if len(got) != len(tt.want) {
			t.Fatalf("parseCSVLine(%q)=%v", tt.input, got)
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Errorf("field %d=%q, want %q", i, got[i], tt.want[i])
			}
		}
	}
	for _, tt := range []struct{ input, want string }{
		{" 神宮前（その他） ", "神宮前"},
		{"梅田(extra)", "梅田"},
		{" ", "（以下に掲載がない場合）"},
	} {
		if got := cleanTownName(tt.input); got != tt.want {
			t.Errorf("cleanTownName(%q)=%q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestPostalHandlers(t *testing.T) {
	previous := db
	db = newSampleDB()
	defer func() { db = previous }()
	for _, tt := range []struct {
		name, path string
		handler    http.HandlerFunc
		status     int
		contains   string
	}{
		{"lookup", "/api/v1/postal/lookup?code=150-0001", handleLookup, 200, "渋谷区"},
		{"missing code", "/api/v1/postal/lookup", handleLookup, 400, "missing_code"},
		{"short code", "/api/v1/postal/lookup?code=123", handleLookup, 400, "invalid_format"},
		{"unknown code", "/api/v1/postal/lookup?code=9999999", handleLookup, 404, "not_found"},
		{"search", "/api/v1/postal/search?q=渋谷", handleSearch, 200, "results"},
		{"missing query", "/api/v1/postal/search", handleSearch, 400, "missing_query"},
		{"valid format", "/api/v1/postal/validate?code=150-0001", handleValidate, 200, `"is_valid_format":true`},
		{"invalid format", "/api/v1/postal/validate?code=123", handleValidate, 200, `"is_valid_format":false`},
		{"stats", "/api/v1/postal/stats", handleStats, 200, "total_records"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			tt.handler(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if rec.Code != tt.status {
				t.Errorf("status=%d, want %d: %s", rec.Code, tt.status, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("response missing %q: %s", tt.contains, rec.Body.String())
			}
		})
	}
}

func TestValidPostalCode(t *testing.T) {
	for _, tt := range []struct {
		code string
		want bool
	}{
		{"1500001", true}, {"0000000", true}, {"150-0001", false},
		{"123456", false}, {"12345678", false}, {"abcdefg", false},
		{"１２３４５６７", false}, {"123 567", false}, {"", false},
	} {
		if got := validPostalCode(tt.code); got != tt.want {
			t.Errorf("validPostalCode(%q)=%v, want %v", tt.code, got, tt.want)
		}
	}
}

func TestPostalRejectsNonNumericCodes(t *testing.T) {
	previous := db
	db = newSampleDB()
	defer func() { db = previous }()
	for _, tt := range []struct {
		path     string
		handler  http.HandlerFunc
		status   int
		contains string
	}{
		{"/api/v1/postal/lookup?code=abcdefg", handleLookup, 400, "invalid_format"},
		{"/api/v1/postal/lookup?code=１２３４５６７", handleLookup, 400, "invalid_format"},
		{"/api/v1/postal/validate?code=abcdefg", handleValidate, 200, `"is_valid_format":false`},
		{"/api/v1/postal/validate?code=150-0001", handleValidate, 200, `"is_valid_format":true`},
	} {
		rec := httptest.NewRecorder()
		tt.handler(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
		if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.contains) {
			t.Errorf("%s: status=%d body=%s", tt.path, rec.Code, rec.Body.String())
		}
	}
}
