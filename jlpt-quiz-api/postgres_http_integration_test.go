//go:build postgres_integration

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	_ "github.com/lib/pq"
)

func TestPostgresHTTPQuizLifecycle(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Fatal("TEST_DATABASE_URL must point to a disposable database")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}
	repo := PostgresSessionRepository{DB: db}
	if err := repo.Ready(context.Background()); err != nil {
		t.Fatal(err)
	}

	loadData()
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
		FirstQuestion QuizQuestion `json:"first_question"`
	}
	if err := json.Unmarshal(body, &start); err != nil {
		t.Fatal(err)
	}
	defer db.Exec("DELETE FROM jlpt_quiz_sessions WHERE session_id=$1", start.SessionID)

	code, body = request(http.MethodGet, "/api/v1/quiz/"+start.SessionID, "")
	if code != http.StatusOK {
		t.Fatalf("current: status=%d body=%s", code, body)
	}

	answer, _ := json.Marshal(map[string]interface{}{"session_id": start.SessionID, "item_id": start.FirstQuestion.ItemID, "correct": true})
	code, body = request(http.MethodPost, "/api/v1/quiz/answer", string(answer))
	if code != http.StatusOK {
		t.Fatalf("answer: status=%d body=%s", code, body)
	}
	var result AnswerResult
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}
	if result.NextQuestion == nil {
		t.Fatal("missing next question")
	}

	answer, _ = json.Marshal(map[string]interface{}{"session_id": start.SessionID, "item_id": result.NextQuestion.ItemID, "correct": false})
	code, body = request(http.MethodPost, "/api/v1/quiz/answer", string(answer))
	if code != http.StatusOK {
		t.Fatalf("final answer: status=%d body=%s", code, body)
	}

	code, body = request(http.MethodGet, "/api/v1/quiz/"+start.SessionID+"/summary", "")
	if code != http.StatusOK {
		t.Fatalf("summary: status=%d body=%s", code, body)
	}

	if _, err := db.Exec(`UPDATE jlpt_quiz_sessions SET updated_at=now()-interval '2 hours', expires_at=now()-interval '1 hour' WHERE session_id=$1`, start.SessionID); err != nil {
		t.Fatal(err)
	}
	code, body = request(http.MethodGet, "/api/v1/quiz/"+start.SessionID+"/summary", "")
	if code != http.StatusGone {
		t.Fatalf("expired summary status=%d, want 410: %s", code, body)
	}
	if !strings.Contains(string(body), "session_expired") {
		t.Fatalf("expired summary missing session_expired: %s", body)
	}
}
