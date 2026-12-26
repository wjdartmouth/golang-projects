package main

import (
	"context"
	"errors"
)

// ErrSessionConflict indicates that another writer advanced the session.
var ErrSessionConflict = errors.New("JLPT session revision conflict")

// ErrSessionExpired indicates that a stored session passed its inactivity TTL.
var ErrSessionExpired = errors.New("JLPT session expired")

// SessionRepository defines the persistence boundary for HTTP handlers.
// Implementations must return detached sessions and reject stale revisions.
type SessionRepository interface {
	Insert(context.Context, *QuizSession) error
	Load(context.Context, string) (StoredQuizSession, error)
	UpdateCAS(context.Context, *QuizSession, int64) (int64, error)
	DeleteExpired(context.Context) (int64, error)
	ActiveCount(context.Context) (int, error)
}

var _ SessionRepository = PostgresSessionRepository{}

// updateStoredSession applies a mutation to a loaded session and persists it
// exactly once. A conflict is returned to the caller, never silently retried.
func updateStoredSession(ctx context.Context, repo SessionRepository, id string, mutate func(*QuizSession) error) (StoredQuizSession, error) {
	stored, err := repo.Load(ctx, id)
	if err != nil {
		return StoredQuizSession{}, err
	}
	if err = mutate(&stored.Session); err != nil {
		return StoredQuizSession{}, err
	}
	revision, err := repo.UpdateCAS(ctx, &stored.Session, stored.Revision)
	if err != nil {
		return StoredQuizSession{}, err
	}
	stored.Revision = revision
	return stored, nil
}

func cloneQuizSession(sess QuizSession) QuizSession {
	copySession := sess
	copySession.ItemIDs = append([]string(nil), sess.ItemIDs...)
	copySession.Misses = append([]Miss(nil), sess.Misses...)
	copySession.CurrentQuestion = cloneQuestion(sess.CurrentQuestion)
	if sess.ChoiceKey != nil {
		copySession.ChoiceKey = make(map[string]string, len(sess.ChoiceKey))
		for key, value := range sess.ChoiceKey {
			copySession.ChoiceKey[key] = value
		}
	}
	return copySession
}
