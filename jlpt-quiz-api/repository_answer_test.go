package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"testing"
)

func TestRepositoryAnswerFailures(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
	}{
		{"missing", sql.ErrNoRows, http.StatusNotFound},
		{"expired", ErrSessionExpired, http.StatusGone},
		{"database", errors.New("private database detail"), http.StatusServiceUnavailable},
		{"conflict", ErrSessionConflict, http.StatusConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &repositoryStub{loadErr: tc.err}
			_, failure := repositoryAnswer(context.Background(), repo, AnswerRequest{SessionID: "test"})
			if failure == nil || failure.status != tc.status || repo.updates != 0 {
				t.Fatalf("failure=%v writes=%d", failure, repo.updates)
			}
		})
	}
	repo := &repositoryStub{stored: StoredQuizSession{Session: QuizSession{ID: "test", Finished: true}}}
	_, failure := repositoryAnswer(context.Background(), repo, AnswerRequest{SessionID: "test"})
	if failure == nil || failure.code != "session_finished" || repo.updates != 0 {
		t.Fatalf("failure=%v writes=%d", failure, repo.updates)
	}
}
