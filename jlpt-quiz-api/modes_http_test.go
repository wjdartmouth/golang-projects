package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func quizCall(t *testing.T, h http.Handler, method, path, body string, status int, dst any) {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	if w.Code != status {
		t.Fatalf("%s %s got %d want %d: %.200s", method, path, w.Code, status, w.Body.String())
	}
	if dst != nil {
		if err := json.Unmarshal(w.Body.Bytes(), dst); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMultipleChoiceModes(t *testing.T) {
	if len(allVocab) == 0 {
		loadData()
	}
	previous := store
	store = &SessionStore{sessions: map[string]*QuizSession{}}
	t.Cleanup(func() { store = previous })
	h := router()
	for _, tc := range []struct {
		kind QuizKind
		mode QuizMode
	}{
		{KindVocab, ModeKanjiToMeaning}, {KindVocab, ModeMeaningToKanji}, {KindVocab, ModeKanaToKanji},
		{KindKanji, ModeCharToMeaning}, {KindKanji, ModeMeaningToChar}, {KindKanji, ModeCharToReading},
		{KindGrammar, ModePatternToMeaning}, {KindGrammar, ModeMeaningToPattern},
	} {
		t.Run(string(tc.mode), func(t *testing.T) {
			var start struct {
				First QuizQuestion `json:"first_question"`
			}
			body := fmt.Sprintf(`{"kind":%q,"mode":%q,"level":"n5","count":2}`, tc.kind, tc.mode)
			quizCall(t, h, "POST", "/api/v1/quiz/start", body, 201, &start)
			q := &start.First
			for turn := 1; turn <= 2; turn++ {
				if q == nil || q.Kind != tc.kind || q.Mode != tc.mode || q.QuestionNum != turn || len(q.Choices) != 4 || q.Answer != "" {
					t.Fatalf("unexpected question %+v", q)
				}
				session, ok := store.Get(q.SessionID)
				if !ok {
					t.Fatal("missing session")
				}
				// Pick a distractor and then the correct token regardless of shuffling.
				var correct, wrong string
				for _, c := range q.Choices {
					if c.ID == q.ItemID {
						t.Fatal("choice exposed item id")
					}
					if session.ChoiceKey[c.ID] == q.ItemID {
						correct = c.ID
					} else {
						wrong = c.ID
					}
				}
				if correct == "" || wrong == "" {
					t.Fatal("missing correct choice or distractor")
				}
				choice := wrong
				if turn == 2 {
					choice = correct
				}
				var result AnswerResult
				answer := fmt.Sprintf(`{"session_id":%q,"item_id":%q,"choice_id":%q}`, q.SessionID, q.ItemID, choice)
				quizCall(t, h, "POST", "/api/v1/quiz/answer", answer, 200, &result)
				if result.CorrectChoiceID != correct || result.Correct != (turn == 2) || result.WrongCount != 1 || result.SessionFinished != (turn == 2) {
					t.Fatalf("unexpected result %+v", result)
				}
				q = result.NextQuestion
			}
			var summary struct{ Correct, Wrong int }
			quizCall(t, h, "GET", "/api/v1/quiz/"+start.First.SessionID+"/summary", "", 200, &summary)
			if summary.Correct != 1 || summary.Wrong != 1 {
				t.Fatalf("unexpected summary %+v", summary)
			}
		})
	}
}

func TestStudyCatalogue(t *testing.T) {
	if len(allVocab) == 0 {
		loadData()
	}
	h := router()
	for _, path := range []string{"stats", "levels"} {
		var totals map[string]any
		quizCall(t, h, "GET", "/api/v1/"+path, "", 200, &totals)
		if totals["total_words"] != float64(len(allVocab)) || totals["total_grammar"] != float64(len(allGrammar)) || totals["total_kanji"] != float64(len(allKanji)) {
			t.Fatal("inconsistent counts")
		}
	}
	var list struct {
		Count int
		Words []Vocab
	}
	quizCall(t, h, "GET", "/api/v1/vocabulary?level=N5&pos=v5u", "", 200, &list)
	if list.Count == 0 || len(list.Words) != list.Count {
		t.Fatal("empty verb list")
	}
	for _, word := range list.Words {
		if word.Level != N5 || !strings.Contains(","+strings.Join(word.Pos, ",")+",", ",v5u,") {
			t.Fatalf("wrong filter result %+v", word)
		}
	}
	var one Vocab
	quizCall(t, h, "GET", "/api/v1/vocabulary/"+url.PathEscape(list.Words[0].ID), "", 200, &one)
	if one.Word != list.Words[0].Word {
		t.Fatal("incorrect word returned")
	}
	quizCall(t, h, "GET", "/api/v1/vocabulary/random?category=v5u&count=2", "", 200, &list)
	if list.Count != 2 || len(list.Words) != 2 {
		t.Fatal("wrong sample size")
	}
	quizCall(t, h, "GET", "/api/v1/vocabulary/random?pos=nonexistent", "", 404, nil)
	quizCall(t, h, "GET", "/api/v1/vocabulary/unknown", "", 404, nil)
	quizCall(t, h, "GET", "/demo.html", "", 200, nil)
	quizCall(t, h, "GET", "/missing", "", 404, nil)
}
