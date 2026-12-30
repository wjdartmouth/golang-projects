package main

import (
	"context"
	"errors"
	"testing"
)

type repositoryStub struct {
	stored             StoredQuizSession
	loadErr, updateErr error
	updates            int
	expected           int64
}

func (s *repositoryStub) Insert(context.Context, *QuizSession) error { return nil }
func (s *repositoryStub) Load(context.Context, string) (StoredQuizSession, error) {
	return s.stored, s.loadErr
}
func (s *repositoryStub) UpdateCAS(_ context.Context, _ *QuizSession, rev int64) (int64, error) {
	s.updates++
	s.expected = rev
	return rev + 1, s.updateErr
}
func (s *repositoryStub) DeleteExpired(context.Context) (int64, error) { return 0, nil }
func (s *repositoryStub) ActiveCount(context.Context) (int, error)     { return 0, nil }

func TestUpdateStoredSession(t *testing.T) {
	sentinel := errors.New("mutation rejected")
	for _, tc := range []struct {
		name                   string
		load, mutation, update error
		calls                  int
	}{
		{"success", nil, nil, nil, 1},
		{"load failure", sentinel, nil, nil, 0},
		{"mutation failure", nil, sentinel, nil, 0},
		{"conflict", nil, nil, ErrSessionConflict, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &repositoryStub{stored: StoredQuizSession{Session: QuizSession{ID: "test"}, Revision: 4}, loadErr: tc.load, updateErr: tc.update}
			got, err := updateStoredSession(context.Background(), repo, "test", func(s *QuizSession) error { s.Score++; return tc.mutation })
			want := tc.load
			if want == nil {
				want = tc.mutation
			}
			if want == nil {
				want = tc.update
			}
			if !errors.Is(err, want) || repo.updates != tc.calls {
				t.Fatalf("err=%v updates=%d", err, repo.updates)
			}
			if tc.calls == 1 && repo.expected != 4 {
				t.Fatal("wrong expected revision")
			}
			if want == nil && (got.Revision != 5 || got.Session.Score != 1) {
				t.Fatalf("unexpected result: %+v", got)
			}
		})
	}
}
