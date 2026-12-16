package main

import "context"

// SessionRepository defines the persistence boundary for future HTTP handlers.
// Implementations must return detached sessions and reject stale revisions.
type SessionRepository interface {
 Insert(context.Context, *QuizSession) error
 Load(context.Context, string) (StoredQuizSession, error)
 UpdateCAS(context.Context, *QuizSession, int64) (int64, error)
 DeleteExpired(context.Context) (int64, error)
}

var _ SessionRepository = PostgresSessionRepository{}

// updateStoredSession applies a mutation to a loaded session and persists it
// exactly once. A conflict is returned to the caller, never silently retried.
func updateStoredSession(ctx context.Context, repo SessionRepository, id string, mutate func(*QuizSession) error) (StoredQuizSession, error) {
 stored, err := repo.Load(ctx, id)
 if err != nil { return StoredQuizSession{}, err }
 if err = mutate(&stored.Session); err != nil { return StoredQuizSession{}, err }
 revision, err := repo.UpdateCAS(ctx, &stored.Session, stored.Revision)
 if err != nil { return StoredQuizSession{}, err }
 stored.Revision = revision
 return stored, nil
}
