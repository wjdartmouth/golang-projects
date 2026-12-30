package main

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type rakutenTransport struct{}

func (rakutenTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader(`<span class="price">900円</span>`)),
	}, nil
}

func TestScheduledTargetAlert(t *testing.T) {
	original := store
	defer func() { store = original }()
	listing := ProductListing{IsActive: true, Platform: PlatformRakuten, URL: "https://item.rakuten.co.jp/example/item/"}
	product := &TrackedProduct{
		ID: "p", IsActive: true, TargetPrice: 1000,
		Listings: []ProductListing{listing},
	}
	k := histKey(product.ID, listing.Platform)
	store = &PriceStore{
		products: map[string]*TrackedProduct{product.ID: product},
		stats:    make(map[Platform]*ScrapeStat),
		history:  map[string][]PricePoint{k: {{Price: 1100, Platform: listing.Platform, IsAvailable: true}}},
	}
	s := newScraper()
	s.delay = 0
	s.client.Transport = rakutenTransport{}
	newScheduler(s, 0).runChecks()
	if len(store.history[k]) != 2 || store.history[k][1].Price != 900 {
		t.Fatal("expected recorded price of 900")
	}
	if len(store.alerts) != 1 || store.alerts[0].AlertType != "target_hit" {
		t.Fatal("expected target_hit for 1100 to 900")
	}
	if a := store.alerts[0]; a.OldPrice != 1100 || a.NewPrice != 900 || a.URL != listing.URL {
		t.Errorf("incorrect alert details %+v", a)
	}
}

func TestPriceAlerts(t *testing.T) {
	product := &TrackedProduct{AlertPct: 10}
	for _, tc := range []struct {
		name    string
		history []PricePoint
		want    string
	}{
		{"first observation", nil, ""},
		{"no change", []PricePoint{{Price: 900, IsAvailable: true}}, ""},
		{"new low", []PricePoint{{Price: 1000, IsAvailable: true}}, "new_low"},
		{"drop above prior low", []PricePoint{{Price: 800}, {Price: 1000, IsAvailable: true}}, "drop_pct"},
		{"restocked", []PricePoint{{Price: 900, IsAvailable: false}}, "back_in_stock"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			alert := checkAlerts(product, &PricePoint{Platform: PlatformRakuten, Price: 900, IsAvailable: true}, tc.history)
			got := ""
			if alert != nil {
				got = alert.AlertType
			}
			if got != tc.want {
				t.Errorf("alert %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAllowedListings(t *testing.T) {
	for _, tc := range []struct {
		raw string
		ok  bool
	}{
		{"https://item.rakuten.co.jp/example", true}, {"http://item.rakuten.co.jp/", false}, {"https://example.com/", false}, {"https://jp.mercari.com/", false},
	} {
		u, err := url.Parse(tc.raw)
		if err != nil || allowedURL(u, PlatformRakuten) != tc.ok {
			t.Errorf("wrong decision for %s", tc.raw)
		}
	}
}
