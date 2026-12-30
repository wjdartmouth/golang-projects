//go:build postgres_integration

package main

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

// Run only against a disposable database with migration 001 applied.
func TestPostgresSessionRepositoryIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Fatal("TEST_DATABASE_URL must point to a disposable database")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	r := PostgresSessionRepository{DB: db}
	id := "integration-" + time.Now().UTC().Format("20060102150405.000000000")
	defer db.Exec("DELETE FROM jlpt_quiz_sessions WHERE session_id=$1", id)
	s := QuizSession{ID: id, UpdatedAt: time.Now().UTC(), ChoiceKey: map[string]string{"opaque": "item"}}
	if err := r.Insert(ctx, &s); err != nil {
		t.Fatal(err)
	}
	if err := r.Insert(ctx, &s); !errors.Is(err, ErrSessionConflict) {
		t.Fatalf("duplicate insert: %v", err)
	}
	loaded, err := r.Load(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Revision != 0 || loaded.Session.ChoiceKey["opaque"] != "item" {
		t.Fatalf("unexpected round trip: %+v", loaded)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(score int) {
			defer wg.Done()
			candidate := s
			candidate.Score = score
			rev, err := r.UpdateCAS(ctx, &candidate, 0)
			if err == nil && rev != 1 {
				err = errors.New("unexpected revision")
			}
			results <- err
		}(i + 1)
	}
	wg.Wait()
	close(results)
	successes, conflicts := 0, 0
	for err := range results {
		if err == nil {
			successes++
		} else if errors.Is(err, ErrSessionConflict) {
			conflicts++
		} else {
			t.Fatal(err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("successes=%d conflicts=%d", successes, conflicts)
	}
	loaded, err = r.Load(ctx, id)
	if err != nil || loaded.Revision != 1 || (loaded.Session.Score != 1 && loaded.Session.Score != 2) {
		t.Fatalf("unexpected winner: %+v %v", loaded, err)
	}
	if _, err = db.ExecContext(ctx, "UPDATE jlpt_quiz_sessions SET updated_at=now()-interval '2 hours', expires_at=now()-interval '1 hour' WHERE session_id=$1", id); err != nil {
		t.Fatal(err)
	}
	if _, err = r.Load(ctx, id); !errors.Is(err, ErrSessionExpired) {
		t.Fatalf("expired load: %v", err)
	}
	if _, err = r.UpdateCAS(ctx, &s, 1); !errors.Is(err, ErrSessionConflict) {
		t.Fatalf("expired update: %v", err)
	}
	// Load already removed the expired fixture. Insert another expired row so
	// DeleteExpired still has work to do; the database must be disposable.
	expiredID := id + "-cleanup"
	expired := s
	expired.ID = expiredID
	if err := r.Insert(ctx, &expired); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "UPDATE jlpt_quiz_sessions SET updated_at=now()-interval '2 hours', expires_at=now()-interval '1 hour' WHERE session_id=$1", expiredID); err != nil {
		t.Fatal(err)
	}
	if n, err := r.DeleteExpired(ctx); err != nil || n < 1 {
		t.Fatalf("cleanup: %d %v", n, err)
	}
	if n, err := r.ActiveCount(ctx); err != nil || n < 0 {
		t.Fatalf("active count: %d %v", n, err)
	}
}
