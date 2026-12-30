package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadingAPI(t *testing.T) {
	h := router(New(Options{}))
	for _, tc := range []struct {
		method, path, body string
		status             int
		want               string
	}{
		{"GET", "/health", "", 200, `"status":"ok"`},
		{"GET", "/", "", 200, "<ruby"},
		{"GET", "/missing", "", 404, "not_found"},
		{"GET", "/api/v1/lookup", "", 400, "missing_word"},
		{"GET", "/api/v1/lookup?word=日本", "", 200, `"katakana":"ニホン"`},
		{"GET", "/api/v1/lookup?word=日麤", "", 200, `"reading":null`},
		{"GET", "/api/v1/stats", "", 200, "dict_size"},
		{"POST", "/api/v1/annotate", "{", 400, "invalid_json"},
		{"POST", "/api/v1/annotate", "{}", 400, "missing_content"},
		{"POST", "/api/v1/annotate", `{"mode":"bad","text":"日本"}`, 400, "invalid_mode"},
		{"POST", "/api/v1/annotate", `{"text":"日本です"}`, 200, `"romaji":"nihon"`},
		{"POST", "/api/v1/annotate", `{"html":"<p>日本</p>","mode":"katakana"}`, 200, "ニホン"},
		{"POST", "/api/v1/annotate", `{"html":"<p>日本</p>","mode":"romaji"}`, 200, "nihon"},
		{"POST", "/api/v1/annotate", `{"html":"<p>日本</p>"}`, 200, "にほん"},
		{"POST", "/api/v1/annotate", "<p>日本</p>", 200, "<rt>にほん</rt>"},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			if strings.HasPrefix(tc.body, "{") {
				req.Header.Set("Content-Type", "application/json")
			} else {
				req.Header.Set("Content-Type", "text/html")
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.want) {
				t.Fatalf("expected %d %q got %d %.180s", tc.status, tc.want, w.Code, w.Body.String())
			}
			if strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") && !json.Valid(w.Body.Bytes()) {
				t.Fatal("invalid JSON")
			}
		})
	}
}

func TestMeCabTokens(t *testing.T) {
	tokens := ParseMeCabOutput("東京\t名詞,固有名詞,地域,一般,*,*,東京,トウキョウ,トーキョー\ninvalid\n!\t記号\nEOS\n")
	if len(tokens) != 2 || tokens[0].Reading != "とうきょう" || !tokens[0].IsKanji || tokens[1].Reading != "" || tokens[1].IsKanji {
		t.Fatalf("unexpected tokens %+v", tokens)
	}
	if got := newDictAnnotator().hiraganaToRomaji(tokens[0].Reading + "!"); got != "toukyou!" {
		t.Fatalf("romaji %q", got)
	}
}

func TestLevelFiltering(t *testing.T) {
	for _, level := range []Level{LevelJLPTN5, LevelJLPTN4, LevelJLPTN3, LevelAdvanced} {
		mw := New(Options{Level: level})
		html, stats, err := mw.InjectFurigana(`<p>日本</p><span class="no-furigana">日本</span>`)
		if err != nil {
			t.Fatal(err)
		}
		want := 1
		if level == LevelAdvanced {
			want = 0
		}
		if stats.Injected != want || strings.Count(html, "<ruby") != want {
			t.Fatalf("level %v: %s", level, html)
		}
	}
}
