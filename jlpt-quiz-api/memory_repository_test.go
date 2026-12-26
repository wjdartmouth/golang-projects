package main

import (
	"context"
	"database/sql"
	"sync"
	"time"
)

// memorySessionRepository is a process-local SessionRepository used by HTTP
// routing tests. Production memory mode continues to use SessionStore.
type memorySessionRepository struct {
	mu       sync.Mutex
	sessions map[string]StoredQuizSession
}

func newMemorySessionRepository() *memorySessionRepository {
	return &memorySessionRepository{sessions: make(map[string]StoredQuizSession)}
}

func (r *memorySessionRepository) Insert(_ context.Context, sess *QuizSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.sessions[sess.ID]; exists {
		return ErrSessionConflict
	}
	r.sessions[sess.ID] = StoredQuizSession{Session: cloneQuizSession(*sess), Revision: 0}
	return nil
}

func (r *memorySessionRepository) Load(_ context.Context, id string) (StoredQuizSession, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	stored, ok := r.sessions[id]
	if !ok {
		return StoredQuizSession{}, sql.ErrNoRows
	}
	if sessionExpired(&stored.Session, time.Now()) {
		delete(r.sessions, id)
		return StoredQuizSession{}, ErrSessionExpired
	}
	return StoredQuizSession{Session: cloneQuizSession(stored.Session), Revision: stored.Revision}, nil
}

func (r *memorySessionRepository) UpdateCAS(_ context.Context, sess *QuizSession, expectedRevision int64) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	stored, ok := r.sessions[sess.ID]
	if !ok {
		return 0, ErrSessionConflict
	}
	if sessionExpired(&stored.Session, time.Now()) {
		delete(r.sessions, sess.ID)
		return 0, ErrSessionExpired
	}
	if stored.Revision != expectedRevision {
		return 0, ErrSessionConflict
	}
	next := stored.Revision + 1
	r.sessions[sess.ID] = StoredQuizSession{Session: cloneQuizSession(*sess), Revision: next}
	return next, nil
}

func (r *memorySessionRepository) DeleteExpired(_ context.Context) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	var n int64
	for id, stored := range r.sessions {
		if sessionExpired(&stored.Session, now) {
			delete(r.sessions, id)
			n++
		}
	}
	return n, nil
}

func (r *memorySessionRepository) ActiveCount(_ context.Context) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	n := 0
	for id, stored := range r.sessions {
		if sessionExpired(&stored.Session, now) {
			delete(r.sessions, id)
			continue
		}
		n++
	}
	return n, nil
}
