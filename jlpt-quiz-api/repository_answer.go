package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
)

// repositoryAnswer is the opt-in answer service. A response is returned only
// after the repository commits the revision; rejected answers never write.
func repositoryAnswer(ctx context.Context, repo SessionRepository, req AnswerRequest) (AnswerResult, *answerFailure) {
	var result AnswerResult
	var failure *answerFailure
	rejected := errors.New("answer rejected")
	_, err := updateStoredSession(ctx, repo, req.SessionID, func(sess *QuizSession) error {
		result, failure = applyQuizAnswer(sess, req)
		if failure != nil {
			return rejected
		}
		return nil
	})
	if errors.Is(err, rejected) {
		return AnswerResult{}, failure
	}
	if errors.Is(err, sql.ErrNoRows) {
		return AnswerResult{}, &answerFailure{http.StatusNotFound, "session_not_found", "セッションが見つかりません"}
	}
	if errors.Is(err, ErrSessionExpired) {
		return AnswerResult{}, &answerFailure{http.StatusGone, "session_expired", "セッションの有効期限が切れました"}
	}
	if errors.Is(err, ErrSessionConflict) {
		return AnswerResult{}, &answerFailure{http.StatusConflict, "session_conflict", "セッションが更新されました"}
	}
	if err != nil {
		return AnswerResult{}, &answerFailure{http.StatusServiceUnavailable, "session_unavailable", "セッションを保存できません"}
	}
	return result, nil
}
