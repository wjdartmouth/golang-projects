package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestNormalizeLevel(t *testing.T) {
	for _, tt := range []struct {
		input string
		want  JLPTLevel
	}{
		{"n5", N5}, {" N4 ", N4}, {"N3", N3}, {"n2", N2}, {"N1", N1}, {"N0", ""}, {"", ""},
	} {
		t.Run(tt.input, func(t *testing.T) {
			if got := normalizeLevel(tt.input); got != tt.want {
				t.Errorf("normalizeLevel(%q)=%q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestQuizModes(t *testing.T) {
	for _, tt := range []struct {
		kind  QuizKind
		mode  QuizMode
		valid bool
	}{
		{KindVocab, ModeKanjiToMeaning, true},
		{KindVocab, ModeFlashcard, true},
		{KindVocab, ModeCharToReading, false},
		{KindKanji, ModeCharToReading, true},
		{KindKanji, ModeFlashcard, false},
		{KindGrammar, ModePatternToMeaning, true},
		{KindGrammar, ModeMeaningToPattern, true},
		{KindGrammar, ModeKanjiToMeaning, false},
		{QuizKind("invalid"), ModeKanjiToMeaning, false},
	} {
		if got := validMode(tt.kind, tt.mode); got != tt.valid {
			t.Errorf("validMode(%q,%q)=%v, want %v", tt.kind, tt.mode, got, tt.valid)
		}
	}
	if defaultMode(KindKanji) != ModeCharToMeaning {
		t.Error("incorrect kanji default")
	}
	if defaultMode(KindGrammar) != ModePatternToMeaning {
		t.Error("incorrect grammar default")
	}
	if defaultMode(KindVocab) != ModeKanjiToMeaning {
		t.Error("incorrect vocab default")
	}
}

func TestScoreForAnswer(t *testing.T) {
	for _, tt := range []struct {
		correct      bool
		streak, want int
	}{
		{false, 0, 0}, {false, 9, 0}, {true, 0, 10}, {true, 2, 10}, {true, 3, 20}, {true, 4, 20}, {true, 5, 30},
	} {
		if got := scoreForAnswer(tt.correct, tt.streak); got != tt.want {
			t.Errorf("scoreForAnswer(%v,%d)=%d, want %d", tt.correct, tt.streak, got, tt.want)
		}
	}
}

func TestGradeSession(t *testing.T) {
	for _, tt := range []struct {
		correct, total int
		prefix         string
	}{
		{0, 0, "N/A"}, {10, 10, "S"}, {95, 100, "S"}, {80, 100, "A"}, {65, 100, "B"}, {50, 100, "C"}, {49, 100, "D"},
	} {
		sess := &QuizSession{Correct: tt.correct, Total: tt.total}
		if got := gradeSession(sess); !strings.HasPrefix(got, tt.prefix) {
			t.Errorf("gradeSession(%d/%d)=%q, want prefix %q", tt.correct, tt.total, got, tt.prefix)
		}
	}
}

func TestJLPTHTTPMethodValidation(t *testing.T) {
	for _, path := range []string{"/api/v1/quiz/start", "/api/v1/quiz/answer"} {
		rec := httptest.NewRecorder()
		router().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("GET %s status=%d, want 405", path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "method_not_allowed") {
			t.Errorf("GET %s missing error code: %s", path, rec.Body.String())
		}
	}
}

func TestJLPTHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	router().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health status=%d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "ok") {
		t.Errorf("unexpected health response: %s", rec.Body.String())
	}
}

func TestQuizStartValidation(t *testing.T) {
	for _, tt := range []struct{ name, body, code string }{
		{"malformed", "{", "invalid_json"},
		{"invalid level", `{"level":"N0"}`, "invalid_level"},
		{"invalid kind", `{"level":"N5","kind":"unknown"}`, "invalid_kind"},
		{"incompatible mode", `{"level":"N5","kind":"kanji","mode":"flashcard"}`, "invalid_mode"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/quiz/start", strings.NewReader(tt.body)))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status=%d, want 400: %s", rec.Code, rec.Body.String())
			}
			var body map[string]interface{}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid response JSON: %v", err)
			}
			if !strings.Contains(rec.Body.String(), tt.code) {
				t.Errorf("response missing %q: %s", tt.code, rec.Body.String())
			}
		})
	}
}

func TestQuizAnswerUnknownSession(t *testing.T) {
	rec := httptest.NewRecorder()
	router().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/quiz/answer", strings.NewReader(`{"session_id":"does-not-exist","item_id":"x","choice_id":"y"}`)))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status=%d, want 404: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "session_not_found") {
		t.Errorf("unexpected body: %s", rec.Body.String())
	}
}

func TestFlashcardQuizLifecycle(t *testing.T) {
	loadData()
	previousStore := store
	store = &SessionStore{sessions: make(map[string]*QuizSession)}
	defer func() { store = previousStore }()
	h := router()
	request := func(method, path, body string) (int, []byte) {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec.Code, rec.Body.Bytes()
	}
	code, body := request(http.MethodPost, "/api/v1/quiz/start", `{"level":"N5","kind":"vocab","mode":"flashcard","count":2}`)
	if code != http.StatusCreated {
		t.Fatalf("start: status=%d body=%s", code, body)
	}
	var start struct {
		SessionID     string       `json:"session_id"`
		Total         int          `json:"total"`
		FirstQuestion QuizQuestion `json:"first_question"`
	}
	if err := json.Unmarshal(body, &start); err != nil {
		t.Fatal(err)
	}
	if start.SessionID == "" || start.Total != 2 {
		t.Fatalf("unexpected start: %+v", start)
	}
	question := start.FirstQuestion
	for i := 0; i < 2; i++ {
		answer, _ := json.Marshal(map[string]interface{}{"session_id": start.SessionID, "item_id": question.ItemID, "correct": i == 0})
		code, body = request(http.MethodPost, "/api/v1/quiz/answer", string(answer))
		if code != http.StatusOK {
			t.Fatalf("answer %d: status=%d body=%s", i, code, body)
		}
		var result AnswerResult
		if err := json.Unmarshal(body, &result); err != nil {
			t.Fatal(err)
		}
		if result.SessionFinished != (i == 1) {
			t.Fatalf("finish state after answer %d: %+v", i, result)
		}
		if i == 0 {
			if result.NextQuestion == nil {
				t.Fatal("missing next question")
			}
			question = *result.NextQuestion
		} else if result.NextQuestion != nil {
			t.Fatal("finished quiz returned next question")
		}
	}
	code, body = request(http.MethodGet, "/api/v1/quiz/"+start.SessionID+"/summary", "")
	if code != http.StatusOK {
		t.Fatalf("summary: status=%d body=%s", code, body)
	}
	var summary SessionSummary
	if err := json.Unmarshal(body, &summary); err != nil {
		t.Fatal(err)
	}
	if summary.Total != 2 || summary.Correct != 1 || summary.Wrong != 1 || summary.Accuracy != 50 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	code, _ = request(http.MethodGet, "/api/v1/quiz/"+start.SessionID, "")
	if code != http.StatusGone {
		t.Errorf("finished session current status=%d, want 410", code)
	}
	code, _ = request(http.MethodPost, "/api/v1/quiz/answer", `{"session_id":"`+start.SessionID+`","item_id":"ignored","correct":true}`)
	if code != http.StatusConflict {
		t.Errorf("repeated answer status=%d, want 409", code)
	}
}

func TestSessionStoreExpiresInactiveSessions(t *testing.T) {
	now := time.Now()
	sessions := &SessionStore{sessions: map[string]*QuizSession{
		"fresh":    {ID: "fresh", UpdatedAt: now.Add(-time.Minute)},
		"expired":  {ID: "expired", UpdatedAt: now.Add(-sessionTTL - time.Minute)},
		"boundary": {ID: "boundary", UpdatedAt: now.Add(-sessionTTL)},
	}}
	if _, ok := sessions.Get("expired"); ok {
		t.Fatal("expired session was returned")
	}
	if _, ok := sessions.Get("fresh"); !ok {
		t.Fatal("fresh session was lost")
	}
	if got := sessions.ActiveCount(); got != 1 {
		t.Fatalf("active count=%d, want 1", got)
	}
	if _, ok := sessions.Get("boundary"); ok {
		t.Fatal("boundary session was not expired")
	}
}

func TestExpiredQuizAnswerReturnsGone(t *testing.T) {
	previous := store
	store = &SessionStore{sessions: map[string]*QuizSession{
		"stale": {ID: "stale", UpdatedAt: time.Now().Add(-sessionTTL - time.Minute)},
	}}
	defer func() { store = previous }()
	rec := httptest.NewRecorder()
	router().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/quiz/answer", strings.NewReader(`{"session_id":"stale","item_id":"any","correct":true}`)))
	if rec.Code != http.StatusGone {
		t.Fatalf("status=%d, want 410: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "session_expired") {
		t.Errorf("missing expiration error: %s", rec.Body.String())
	}
	if got := store.ActiveCount(); got != 0 {
		t.Errorf("expired session remains in store: %d", got)
	}
}

func TestSessionGetReturnsDetachedSnapshot(t *testing.T) {
	sessions := &SessionStore{sessions: make(map[string]*QuizSession)}
	sessions.Set(&QuizSession{
		ID: "snapshot", UpdatedAt: time.Now(), ItemIDs: []string{"first"},
		Misses: []Miss{{ID: "miss"}}, ChoiceKey: map[string]string{"token": "first"},
	})
	snapshot, ok := sessions.Get("snapshot")
	if !ok {
		t.Fatal("session not found")
	}
	snapshot.Score = 999
	snapshot.ItemIDs[0] = "changed"
	snapshot.Misses[0].ID = "changed"
	snapshot.ChoiceKey["token"] = "changed"
	original, ok := sessions.Get("snapshot")
	if !ok || original.Score != 0 || original.ItemIDs[0] != "first" ||
		original.Misses[0].ID != "miss" || original.ChoiceKey["token"] != "first" {
		t.Fatalf("session was mutated through snapshot: %+v", original)
	}
}

func TestSessionConcurrentSnapshotsAndCounts(t *testing.T) {
	sessions := &SessionStore{sessions: make(map[string]*QuizSession)}
	sessions.Set(&QuizSession{ID: "concurrent", UpdatedAt: time.Now(), ItemIDs: []string{"a"}})
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				snapshot, ok := sessions.Get("concurrent")
				if !ok {
					t.Error("missing concurrent session")
					return
				}
				snapshot.Score++
				if got := sessions.ActiveCount(); got != 1 {
					t.Errorf("active count=%d", got)
					return
				}
			}
		}()
	}
	wg.Wait()
	snapshot, _ := sessions.Get("concurrent")
	if snapshot.Score != 0 {
		t.Fatalf("concurrent snapshots mutated stored score: %d", snapshot.Score)
	}
}

func TestCurrentQuestionIsStableAcrossRetries(t *testing.T) {
	loadData()
	previous := store
	store = &SessionStore{sessions: make(map[string]*QuizSession)}
	defer func() { store = previous }()
	h := router()
	call := func(method, path, body string) (int, []byte) {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec.Code, rec.Body.Bytes()
	}
	status, body := call(http.MethodPost, "/api/v1/quiz/start", `{"level":"N5","kind":"vocab","mode":"kanji_to_meaning","count":2}`)
	if status != http.StatusCreated {
		t.Fatalf("start: %d %s", status, body)
	}
	var start struct {
		SessionID     string       `json:"session_id"`
		FirstQuestion QuizQuestion `json:"first_question"`
	}
	if err := json.Unmarshal(body, &start); err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/quiz/" + start.SessionID
	for i := 0; i < 3; i++ {
		status, body = call(http.MethodGet, path, "")
		if status != http.StatusOK {
			t.Fatalf("GET %d: %d %s", i, status, body)
		}
		var q QuizQuestion
		if err := json.Unmarshal(body, &q); err != nil {
			t.Fatal(err)
		}
		if q.ItemID != start.FirstQuestion.ItemID || !reflect.DeepEqual(q.Choices, start.FirstQuestion.Choices) {
			t.Fatalf("GET %d changed first question tokens", i)
		}
	}
	// An invalid choice must not rotate the active tokens.
	answer, _ := json.Marshal(map[string]interface{}{"session_id": start.SessionID, "item_id": start.FirstQuestion.ItemID, "choice_id": "invalid"})
	status, _ = call(http.MethodPost, "/api/v1/quiz/answer", string(answer))
	if status != http.StatusBadRequest {
		t.Fatalf("invalid choice status=%d", status)
	}
	_, body = call(http.MethodGet, path, "")
	var retry QuizQuestion
	if err := json.Unmarshal(body, &retry); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(retry.Choices, start.FirstQuestion.Choices) {
		t.Fatal("invalid answer rotated tokens")
	}
	// A valid choice advances to a new cached question.
	if len(retry.Choices) == 0 {
		t.Fatal("no choices returned")
	}
	answer, _ = json.Marshal(map[string]interface{}{"session_id": start.SessionID, "item_id": retry.ItemID, "choice_id": retry.Choices[0].ID})
	status, body = call(http.MethodPost, "/api/v1/quiz/answer", string(answer))
	if status != http.StatusOK {
		t.Fatalf("answer: %d %s", status, body)
	}
	var result AnswerResult
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}
	if result.NextQuestion == nil {
		t.Fatal("missing next question")
	}
	_, body = call(http.MethodGet, path, "")
	var next QuizQuestion
	if err := json.Unmarshal(body, &next); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(next.Choices, result.NextQuestion.Choices) || next.ItemID != result.NextQuestion.ItemID {
		t.Fatal("next question changed between answer and GET")
	}
}
