package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSessionSnapshotRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sessions.json")
	original := &SessionStore{sessions: map[string]*QuizSession{
		"active":  {ID: "active", UpdatedAt: time.Now(), ItemIDs: []string{"v1"}, ChoiceKey: map[string]string{"token": "v1"}, CurrentQuestion: &QuizQuestion{ItemID: "v1"}},
		"expired": {ID: "expired", UpdatedAt: time.Now().Add(-sessionTTL - time.Minute)},
	}}
	if err := original.SaveSnapshot(path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("permissions=%o", info.Mode().Perm())
	}
	restored := &SessionStore{sessions: make(map[string]*QuizSession)}
	if err := restored.LoadSnapshot(path); err != nil {
		t.Fatal(err)
	}
	if got := restored.ActiveCount(); got != 1 {
		t.Fatalf("restored count=%d", got)
	}
	sess, ok := restored.Get("active")
	if !ok || sess.CurrentQuestion == nil || sess.CurrentQuestion.ItemID != "v1" || sess.ChoiceKey["token"] != "v1" {
		t.Fatalf("restored session=%+v", sess)
	}
	if _, ok := restored.Get("expired"); ok {
		t.Fatal("restored expired session")
	}
}

func TestSessionSnapshotRejectsInvalidVersionWithoutReplacingStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sessions.json")
	if err := os.WriteFile(path, []byte(`{"version":999,"sessions":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	store := &SessionStore{sessions: map[string]*QuizSession{"existing": {ID: "existing", UpdatedAt: time.Now()}}}
	if err := store.LoadSnapshot(path); err == nil {
		t.Fatal("accepted incompatible snapshot")
	}
	if _, ok := store.Get("existing"); !ok {
		t.Fatal("failed restore modified live store")
	}
}

func TestSessionSnapshotPreservesProgressAndRejectsCorruption(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sessions.json")
	original := &SessionStore{sessions: map[string]*QuizSession{
		"progress": {ID: "progress", UpdatedAt: time.Now(), Total: 3, CurrentIdx: 2,
			Correct: 1, Wrong: 1, Score: 10, BestStreak: 1, ItemIDs: []string{"a", "b", "c"},
			Misses: []Miss{{ID: "b"}}, ChoiceKey: map[string]string{"opaque": "c"},
			CurrentQuestion: &QuizQuestion{ItemID: "c", QuestionNum: 3, Choices: []Choice{{ID: "opaque", Text: "answer"}}}},
	}}
	if err := original.SaveSnapshot(path); err != nil {
		t.Fatal(err)
	}
	restored := &SessionStore{sessions: make(map[string]*QuizSession)}
	if err := restored.LoadSnapshot(path); err != nil {
		t.Fatal(err)
	}
	got, ok := restored.Get("progress")
	if !ok || got.CurrentIdx != 2 || got.Score != 10 || got.Correct != 1 || got.Wrong != 1 ||
		len(got.Misses) != 1 || got.Misses[0].ID != "b" || got.CurrentQuestion == nil ||
		len(got.CurrentQuestion.Choices) != 1 || got.CurrentQuestion.Choices[0].ID != "opaque" {
		t.Fatalf("progress not restored: %+v", got)
	}
	if err := os.WriteFile(path, []byte("{broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := restored.LoadSnapshot(path); err == nil {
		t.Fatal("accepted corrupt JSON")
	}
	if got, ok := restored.Get("progress"); !ok || got.Score != 10 {
		t.Fatal("corrupt restore changed live state")
	}
}
