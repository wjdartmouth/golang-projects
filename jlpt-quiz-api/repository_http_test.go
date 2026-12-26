package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func withActiveRepository(t *testing.T, repo SessionRepository) {
	t.Helper()
	previous := activeRepository
	activeRepository = repo
	t.Cleanup(func() { activeRepository = previous })
}

func TestRepositoryHTTPQuizLifecycle(t *testing.T) {
	loadData()
	repo := newMemorySessionRepository()
	withActiveRepository(t, repo)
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

	code, body = request(http.MethodGet, "/api/v1/quiz/"+start.SessionID, "")
	if code != http.StatusOK {
		t.Fatalf("current: status=%d body=%s", code, body)
	}
	var current QuizQuestion
	if err := json.Unmarshal(body, &current); err != nil {
		t.Fatal(err)
	}
	if current.ItemID != start.FirstQuestion.ItemID {
		t.Fatal("current question changed after start")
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
	if summary.Total != 2 || summary.Correct != 1 || summary.Wrong != 1 {
		t.Fatalf("unexpected summary: %+v", summary)
	}

	code, _ = request(http.MethodGet, "/api/v1/quiz/"+start.SessionID, "")
	if code != http.StatusGone {
		t.Errorf("finished session current status=%d, want 410", code)
	}

	code, body = request(http.MethodGet, "/health", "")
	if code != http.StatusOK {
		t.Fatalf("health: status=%d body=%s", code, body)
	}
	if !strings.Contains(string(body), `"session_backend":"postgres"`) {
		t.Fatalf("health missing repository backend: %s", body)
	}
}

func TestRepositoryHTTPExpiredSessionReturnsGone(t *testing.T) {
	repo := newMemorySessionRepository()
	repo.sessions["stale"] = StoredQuizSession{
		Session:  QuizSession{ID: "stale", UpdatedAt: time.Now().Add(-sessionTTL - time.Minute)},
		Revision: 0,
	}
	withActiveRepository(t, repo)

	rec := httptest.NewRecorder()
	router().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/quiz/stale", nil))
	if rec.Code != http.StatusGone {
		t.Fatalf("current status=%d, want 410: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "session_expired") {
		t.Errorf("missing expiration error: %s", rec.Body.String())
	}

	repo.sessions["stale"] = StoredQuizSession{
		Session:  QuizSession{ID: "stale", UpdatedAt: time.Now().Add(-sessionTTL - time.Minute)},
		Revision: 0,
	}
	rec = httptest.NewRecorder()
	router().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/quiz/answer", strings.NewReader(`{"session_id":"stale","item_id":"any","correct":true}`)))
	if rec.Code != http.StatusGone {
		t.Fatalf("answer status=%d, want 410: %s", rec.Code, rec.Body.String())
	}
}
