package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

type lifecycleStub struct {
	repositoryStub
	insertErr error
	inserts   int
}

func (s *lifecycleStub) Insert(context.Context, *QuizSession) error { s.inserts++; return s.insertErr }

func TestRepositoryLifecycle(t *testing.T) {
	ctx := context.Background()
	sess := QuizSession{ID: "test", Total: 2, Correct: 1, StartedAt: time.Now(), CurrentQuestion: &QuizQuestion{}}
	repo := &lifecycleStub{repositoryStub: repositoryStub{stored: StoredQuizSession{Session: sess}}}
	result, fail := repositoryStart(ctx, repo, &sess)
	if fail != nil || result["session_id"] != "test" || repo.inserts != 1 {
		t.Fatal("start failed")
	}
	q, fail := repositoryCurrent(ctx, repo, "test")
	if fail != nil || q == nil || q == sess.CurrentQuestion {
		t.Fatal("current must return detached question")
	}
	summary, fail := repositorySummary(ctx, repo, "test")
	if fail != nil || summary.Accuracy != 50 || summary.SessionID != "test" {
		t.Fatal("summary mismatch")
	}
	repo.insertErr = ErrSessionConflict
	if result, fail = repositoryStart(ctx, repo, &sess); result != nil || fail == nil {
		t.Fatal("insert failure exposed response")
	}
	for _, err := range []error{sql.ErrNoRows, ErrSessionExpired, errors.New("database down")} {
		repo.loadErr = err
		if q, fail = repositoryCurrent(ctx, repo, "test"); q != nil || fail == nil {
			t.Fatal("load failure ignored")
		}
		if _, fail = repositorySummary(ctx, repo, "test"); fail == nil {
			t.Fatal("summary failure ignored")
		}
	}
	repo.loadErr = nil
	repo.stored.Session.Finished = true
	if q, fail = repositoryCurrent(ctx, repo, "test"); q != nil || fail == nil {
		t.Fatal("finished session returned question")
	}
	if repo.updates != 0 {
		t.Fatal("read performed write")
	}
}
