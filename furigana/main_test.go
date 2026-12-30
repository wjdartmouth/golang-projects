package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWrapResponseStatus(t *testing.T) {
	mw := New(Options{})
	for _, tc := range []struct {
		name, contentType, body string
		status, want            int
	}{
		{"implicit status", "", "hello", 0, 200},
		{"empty response", "", "", 0, 200},
		{"JSON", "application/json", `{"ok":true}`, 0, 200},
		{"explicit error", "text/plain", "missing", 404, 404},
		{"HTML", "text/html", "<p>日本</p>", 201, 201},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := mw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.contentType != "" {
					w.Header().Set("Content-Type", tc.contentType)
				}
				if tc.status != 0 {
					w.WriteHeader(tc.status)
				}
				if tc.body != "" {
					w.Write([]byte(tc.body))
				}
			}))
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
			if w.Code != tc.want {
				t.Fatalf("status %d, want %d", w.Code, tc.want)
			}
			if tc.contentType == "text/html" {
				if !strings.Contains(w.Body.String(), "<ruby") {
					t.Errorf("missing ruby annotation in %s", w.Body.String())
				}
			} else if got := w.Body.String(); got != tc.body {
				t.Errorf("body %q, want %q", got, tc.body)
			}
		})
	}
}

func TestInjectFuriganaPreservesTextAndSiblings(t *testing.T) {
	got, stats, err := New(Options{}).InjectFurigana(`<p>日本 &lt;tag&gt; <code>日本</code> 日本</p>`)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Injected != 2 || strings.Count(got, "<rt>にほん</rt>") != 2 || !strings.Contains(got, "&lt;tag&gt; <code>日本</code>") {
		t.Errorf("unexpected annotations (%+v) in %s", stats, got)
	}
}
