package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fixturePage struct {
	status int
	body   string
}

func (f fixturePage) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: f.status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(f.body)), Request: r}, nil
}

func TestMarketplacePages(t *testing.T) {
	for _, tc := range []struct {
		name          string
		platform      Platform
		page          string
		price, points int
		available     bool
	}{
		{"rakuten", PlatformRakuten, `<span class="price">1,100円</span><span class="point">55ポイント</span><span class="shop-name">店</span><div class="stock">在庫あり</div><div class="shipping">送料無料</div>`, 1100, 55, true},
		{"sold out", PlatformRakuten, `<b>￥1,200</b><div class="stock">在庫なし</div><div class="shipping">300円</div>`, 1200, 0, false},
		{"yahoo sale", PlatformYahoo, `<span class="sale_price">2,000円</span><span class="paypay">2.5%</span><a class="store">店</a>`, 2000, 50, true},
		{"yahoo fallback", PlatformYahoo, `<div>¥2,100</div>`, 2100, 0, true},
		{"amazon", PlatformAmazonJP, `<span class="a-price-whole">3,300</span><div id="availability">在庫あり</div><i id="primeIcon"></i>`, 3300, 0, true},
		{"amazon sold out", PlatformAmazonJP, `<span id="priceblock_ourprice">3,300円</span><div id="availability">在庫なし</div>`, 3300, 0, false},
		{"mercari", PlatformMercari, `<script id="__NEXT_DATA__">{"props":{"pageProps":{"item":{"price":800,"status":"sold_out","item_condition":{"name":"中古"}}}}}</script>`, 800, 0, false},
		{"mercari fallback", PlatformMercari, `{"price":900}`, 900, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newScraper()
			s.delay = 0
			s.client.Transport = fixturePage{200, tc.page}
			listing := ProductListing{Platform: tc.platform, URL: platformMeta[tc.platform].BaseURL + "/fixture"}
			got, err := s.ScrapeProduct(listing)
			if err != nil {
				t.Fatal(err)
			}
			if got.Platform != tc.platform || got.Price != tc.price || got.Points != tc.points || got.IsAvailable != tc.available {
				t.Fatalf("unexpected observation %+v", got)
			}
			s.client.Transport = fixturePage{429, tc.page}
			if _, err := s.ScrapeProduct(listing); err == nil || !strings.Contains(err.Error(), "429") {
				t.Fatalf("expected rate limit, got %v", err)
			}
		})
	}
}

func TestHistoryWindow(t *testing.T) {
	now := time.Now()
	history := []PricePoint{{Price: 2000, CapturedAt: now.Add(-192 * time.Hour)}, {Price: 1500, CapturedAt: now.Add(-25 * time.Hour)}, {Price: 1000, CapturedAt: now}}
	s := summarizeHistory("p", PlatformRakuten, history)
	if s.TrendDir != "down" || s.Change24h != -500 || s.Change7d != -1000 || s.AvgPrice != 1500 || s.AllTimeLow != 1000 || s.AllTimeHigh != 2000 {
		t.Fatalf("unexpected summary %+v", s)
	}
}

func TestPriceAPI(t *testing.T) {
	old := store
	store = &PriceStore{products: map[string]*TrackedProduct{}, stats: map[Platform]*ScrapeStat{}, history: map[string][]PricePoint{}}
	defer func() { store = old }()
	seedData()
	s := newScraper()
	s.delay = 0
	s.client.Transport = fixturePage{200, `<span class="price">1,000円</span>`}
	scheduler := newScheduler(s, time.Hour)
	defer scheduler.Stop()
	h := router(scheduler)
	call := func(method, path, body string, status int) map[string]any {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != status {
			t.Fatalf("%s %s got %d want %d: %.200s", method, path, w.Code, status, w.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	get := func(path string) map[string]any { return call("GET", "/api/v1/"+path, "", 200) }
	if call("GET", "/health", "", 200)["status"] != "ok" || get("products")["count"] != 5.0 {
		t.Fatal("missing seed products")
	}
	for _, body := range []string{"{", "{}", `{"name":"bad","alert_pct":101}`, `{"name":"bad","listings":[{"platform":"yahoo","url":"https://example.org/"}]}`} {
		call("POST", "/api/v1/products", body, 400)
	}
	item := call("POST", "/api/v1/products", `{"name":"Test","listings":[{"platform":"rakuten","url":"https://item.rakuten.co.jp/shop/item","is_active":true}]}`, 201)
	path := "products/" + item["id"].(string)
	call("POST", "/api/v1/"+path+"/scrape", "", 202)
	scheduler.workers.Wait()
	if get(path + "/history?days=1&platform=rakuten")["summaries"].([]any)[0].(map[string]any)["current_price"] != 1000.0 {
		t.Fatal("manual scrape missing")
	}
	if len(get("products/prod-001/history")["summaries"].([]any)) != 3 {
		t.Fatal("expected three marketplaces")
	}
	prices := get("products/prod-001/compare")
	comparisons := prices["comparisons"].([]any)
	best := prices["best_price"].(map[string]any)["current_price"].(float64)
	for _, item := range comparisons {
		if item.(map[string]any)["current_price"].(float64) < best {
			t.Fatal("incorrect cheapest offer")
		}
	}
	if get("alerts?unread=true")["count"] != 2.0 {
		t.Fatal("unexpected initial unread count")
	}
	call("POST", "/api/v1/alerts/alert-001/read", "", 200)
	if get("alerts")["unread"] != 1.0 || get("stats")["total_products"] != 6.0 {
		t.Fatal("stats did not reflect writes")
	}
	for _, path := range []string{"products/missing/compare", "products/missing/history", "missing"} {
		call("GET", "/api/v1/"+path, "", 404)
	}
	call("POST", "/api/v1/alerts/missing/read", "", 404)
	call("POST", "/api/v1/products/missing/scrape", "", 404)
	call("DELETE", "/api/v1/products", "", 405)
}
