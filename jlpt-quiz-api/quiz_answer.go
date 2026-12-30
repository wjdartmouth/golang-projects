package main

import (
	"net/http"
	"time"
)

type answerFailure struct {
	status        int
	code, message string
}

// applyQuizAnswer requires exclusive ownership of sess. Validation failures
// leave it unchanged. The caller handles expiry and persistence.
func applyQuizAnswer(sess *QuizSession, req AnswerRequest) (AnswerResult, *answerFailure) {
	if sess.Finished {
		return AnswerResult{}, &answerFailure{http.StatusConflict, "session_finished", "このセッションは既に終了しています"}
	}

	itemID := req.ItemID
	if itemID == "" {
		itemID = req.WordID
	}
	if sess.CurrentIdx >= len(sess.ItemIDs) || sess.ItemIDs[sess.CurrentIdx] != itemID {
		return AnswerResult{}, &answerFailure{http.StatusBadRequest, "item_mismatch", "この問題の item_id が一致しません"}
	}

	var isCorrect bool
	var correctTok string
	for tok, real := range sess.ChoiceKey {
		if real == itemID {
			correctTok = tok
			break
		}
	}
	if sess.Mode == ModeFlashcard {
		if req.Correct == nil {
			return AnswerResult{}, &answerFailure{http.StatusBadRequest, "missing_correct", "フラッシュカードモードでは correct フィールドが必要です"}
		}
		isCorrect = *req.Correct
	} else {
		real, ok := sess.ChoiceKey[req.ChoiceID]
		if !ok || req.ChoiceID == "" {
			return AnswerResult{}, &answerFailure{http.StatusBadRequest, "invalid_choice", "選択肢が無効です"}
		}
		isCorrect = real == itemID
	}

	if isCorrect {
		sess.Correct++
		sess.StreakCount++
		if sess.StreakCount > sess.BestStreak {
			sess.BestStreak = sess.StreakCount
		}
		sess.Score += scoreForAnswer(true, sess.StreakCount)
	} else {
		sess.Wrong++
		sess.StreakCount = 0
		sess.Misses = append(sess.Misses, missFor(sess, itemID))
	}
	sess.CurrentIdx++
	sess.CurrentQuestion = nil // invalidate only after accepting an answer
	sess.UpdatedAt = time.Now()
	finished := sess.CurrentIdx >= sess.Total
	sess.Finished = finished

	answer, sub, explanation, formation, notes, ex := revealFor(sess, itemID)
	result := AnswerResult{
		Correct:         isCorrect,
		CorrectAnswer:   answer,
		CorrectSub:      sub,
		Explanation:     explanation,
		Formation:       formation,
		Notes:           notes,
		Score:           sess.Score,
		CorrectCount:    sess.Correct,
		WrongCount:      sess.Wrong,
		Streak:          sess.StreakCount,
		SessionFinished: finished,
		CorrectChoiceID: correctTok,
	}
	if ex != nil {
		result.ExampleJa = ex.Ja
		result.ExampleFurigana = ex.Furigana
		result.ExampleEn = ex.En
	}
	if !finished {
		result.NextQuestion = currentQuestion(sess)
	}

	return result, nil
}
