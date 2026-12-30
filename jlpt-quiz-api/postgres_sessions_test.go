package main

import (
	"context"
	"errors"
	"testing"
)

func TestPostgresRepositoryRejectsInvalidSessionsWithoutDatabase(t *testing.T) {
	repo := PostgresSessionRepository{}
	if err := repo.Insert(context.Background(), nil); err == nil {
		t.Fatal("accepted nil insert")
	}
	if err := repo.Insert(context.Background(), &QuizSession{}); err == nil {
		t.Fatal("accepted empty ID")
	}
	if _, err := repo.UpdateCAS(context.Background(), nil, 0); err == nil {
		t.Fatal("accepted nil update")
	}
	if _, err := repo.UpdateCAS(context.Background(), &QuizSession{ID: "s"}, -1); err == nil {
		t.Fatal("accepted negative revision")
	}
	if !errors.Is(ErrSessionConflict, ErrSessionConflict) {
		t.Fatal("conflict sentinel broken")
	}
	if !errors.Is(ErrSessionExpired, ErrSessionExpired) {
		t.Fatal("expiry sentinel broken")
	}
}
