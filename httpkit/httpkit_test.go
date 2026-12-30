package httpkit

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServerLimitsAndErrors(t *testing.T) {
	server := Server(":0", Allow(func(w http.ResponseWriter, r *http.Request) {
		var obj struct {
			Value string `json:"value"`
		}
		if err := Decode(r, &obj); err != nil {
			Error(w, 400, "invalid_json", "Expected a single object")
			return
		}
		w.WriteHeader(201)
	}, "POST"))
	if server.ReadTimeout <= 0 || server.WriteTimeout <= 0 || server.ReadHeaderTimeout <= 0 || server.IdleTimeout <= 0 {
		t.Fatal("timeouts must be positive")
	}
	for _, tc := range []struct {
		method, body string
		want         int
	}{
		{"POST", `{"value":"ok"}`, 201}, {"POST", `{} {}`, 400}, {"POST", "null", 400}, {"POST", `{"unexpected":true}`, 400}, {"POST", strings.Repeat("x", MaxBody+1), 413}, {"GET", "", 405}, {"OPTIONS", "", 204},
	} {
		w := httptest.NewRecorder()
		server.Handler.ServeHTTP(w, httptest.NewRequest(tc.method, "/api", strings.NewReader(tc.body)))
		if w.Code != tc.want {
			t.Errorf("got %d want %d", w.Code, tc.want)
		}
		if w.Code >= 400 {
			var body map[string]string
			if json.Unmarshal(w.Body.Bytes(), &body) != nil || body["error"] == "" || body["message"] == "" {
				t.Error("invalid error envelope")
			}
		}
	}
}
