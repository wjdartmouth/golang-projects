package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"
)

func summarizeSession(sess *QuizSession) SessionSummary {
	accuracy := 0.0
	if sess.Total > 0 {
		accuracy = float64(sess.Correct) / float64(sess.Total) * 100
	}
	summary := SessionSummary{
		SessionID:  sess.ID,
		Level:      sess.Level,
		Kind:       sess.Kind,
		Mode:       sess.Mode,
		Total:      sess.Total,
		Correct:    sess.Correct,
		Wrong:      sess.Wrong,
		Score:      sess.Score,
		Accuracy:   accuracy,
		BestStreak: sess.BestStreak,
		Duration:   time.Since(sess.StartedAt).Round(time.Second).String(),
		Grade:      gradeSession(sess),
		Misses:     sess.Misses,
		StartedAt:  sess.StartedAt,
	}
	if sess.Kind == KindVocab {
		for _, m := range sess.Misses {
			if w, ok := vocabByID[m.ID]; ok {
				summary.WrongWords = append(summary.WrongWords, w)
			}
		}
	}

	return summary
}

func lifecycleFailure(err error) *answerFailure {
	if errors.Is(err, sql.ErrNoRows) {
		return &answerFailure{http.StatusNotFound, "session_not_found", "セッションが見つかりません"}
	}
	if errors.Is(err, ErrSessionExpired) {
		return &answerFailure{http.StatusGone, "session_expired", "セッションの有効期限が切れました"}
	}
	if errors.Is(err, ErrSessionConflict) {
		return &answerFailure{http.StatusConflict, "session_conflict", "セッションが更新されました"}
	}
	return &answerFailure{http.StatusServiceUnavailable, "session_unavailable", "セッションを保存できません"}
}

// repositoryStart persists a fully initialized session before exposing its ID.
func repositoryStart(ctx context.Context, repo SessionRepository, sess *QuizSession) (map[string]interface{}, *answerFailure) {
	if sess == nil || sess.CurrentQuestion == nil {
		return nil, lifecycleFailure(errors.New("uninitialized session"))
	}
	if err := repo.Insert(ctx, sess); err != nil {
		return nil, lifecycleFailure(err)
	}
	return map[string]interface{}{"session_id": sess.ID, "level": sess.Level, "kind": sess.Kind, "mode": sess.Mode, "total": sess.Total, "first_question": cloneQuestion(sess.CurrentQuestion)}, nil
}

func repositoryCurrent(ctx context.Context, repo SessionRepository, id string) (*QuizQuestion, *answerFailure) {
	stored, err := repo.Load(ctx, id)
	if err != nil {
		return nil, lifecycleFailure(err)
	}
	if stored.Session.Finished {
		return nil, &answerFailure{http.StatusGone, "session_finished", "クイズは終了しています。/summary を呼び出してください"}
	}
	// Never generate unpersisted choice tokens on a read.
	if stored.Session.CurrentQuestion == nil {
		return nil, lifecycleFailure(errors.New("missing cached question"))
	}
	return cloneQuestion(stored.Session.CurrentQuestion), nil
}

func repositorySummary(ctx context.Context, repo SessionRepository, id string) (SessionSummary, *answerFailure) {
	stored, err := repo.Load(ctx, id)
	if err != nil {
		return SessionSummary{}, lifecycleFailure(err)
	}
	return summarizeSession(&stored.Session), nil
}

func sessionBackendName() string {
	if activeRepository != nil {
		return "postgres"
	}
	return "memory"
}

func activeSessionCount(ctx context.Context) int {
	if activeRepository != nil {
		n, err := activeRepository.ActiveCount(ctx)
		if err != nil {
			return 0
		}
		return n
	}
	return store.ActiveCount()
}

func startExpiredSessionCleanup(repo SessionRepository) func() {
	if repo == nil {
		return func() {}
	}
	parent, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		cleanup := func() {
			ctx, cancel := context.WithTimeout(parent, 10*time.Second)
			defer cancel()
			if _, err := repo.DeleteExpired(ctx); err != nil {
				log.Printf("JLPT expired session cleanup failed: %v", err)
			}
		}
		cleanup()
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-parent.Done():
				return
			case <-ticker.C:
				cleanup()
			}
		}
	}()
	return func() { stop(); <-done }
}
