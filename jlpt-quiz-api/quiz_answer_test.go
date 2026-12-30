package main

import (
	"reflect"
	"testing"
)

func TestApplyQuizAnswerRejectsWithoutMutation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		finished bool
		mode     QuizMode
		req      AnswerRequest
		code     string
	}{
		{"finished", true, ModeFlashcard, AnswerRequest{ItemID: "a"}, "session_finished"},
		{"wrong item", false, ModeFlashcard, AnswerRequest{ItemID: "b"}, "item_mismatch"},
		{"missing correct", false, ModeFlashcard, AnswerRequest{ItemID: "a"}, "missing_correct"},
		{"invalid choice", false, QuizMode("choice"), AnswerRequest{ItemID: "a", ChoiceID: "bad"}, "invalid_choice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sess := QuizSession{Finished: tc.finished, Mode: tc.mode, ItemIDs: []string{"a"}, Total: 1}
			before := sess
			_, failure := applyQuizAnswer(&sess, tc.req)
			if failure == nil || failure.code != tc.code {
				t.Fatalf("failure=%+v", failure)
			}
			if !reflect.DeepEqual(before, sess) {
				t.Fatal("rejected answer mutated session")
			}
		})
	}
}
