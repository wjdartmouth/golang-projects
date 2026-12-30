package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// sessionSnapshotVersion enables explicit rejection of incompatible on-disk data.
const sessionSnapshotVersion = 1

type sessionSnapshot struct {
	Version  int            `json:"version"`
	SavedAt  time.Time      `json:"saved_at"`
	Sessions []*QuizSession `json:"sessions"`
}

// SaveSnapshot writes an atomic checkpoint of active sessions. It does not
// provide per-request durability: changes since the last checkpoint can be lost.
func (s *SessionStore) SaveSnapshot(path string) error {
	s.mu.Lock()
	now := time.Now()
	snapshot := sessionSnapshot{Version: sessionSnapshotVersion, SavedAt: now}
	for id, sess := range s.sessions {
		if sessionExpired(sess, now) {
			delete(s.sessions, id)
			continue
		}
		copySession := *sess
		copySession.ItemIDs = append([]string(nil), sess.ItemIDs...)
		copySession.Misses = append([]Miss(nil), sess.Misses...)
		copySession.CurrentQuestion = cloneQuestion(sess.CurrentQuestion)
		if sess.ChoiceKey != nil {
			copySession.ChoiceKey = make(map[string]string, len(sess.ChoiceKey))
			for k, v := range sess.ChoiceKey {
				copySession.ChoiceKey[k] = v
			}
		}
		snapshot.Sessions = append(snapshot.Sessions, &copySession)
	}
	s.mu.Unlock()
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return fmt.Errorf("encode session snapshot: %w", err)
	}
	dir := filepath.Dir(path)
	file, err := os.CreateTemp(dir, ".jlpt-sessions-*")
	if err != nil {
		return fmt.Errorf("create snapshot temp file: %w", err)
	}
	temp := file.Name()
	defer os.Remove(temp)
	if err := file.Chmod(0600); err != nil {
		file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(temp, path); err != nil {
		return fmt.Errorf("replace session snapshot: %w", err)
	}
	return nil
}

// LoadSnapshot restores only unexpired sessions. It leaves the store unchanged
// when the file cannot be decoded or has an unsupported version.
func (s *SessionStore) LoadSnapshot(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var snapshot sessionSnapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return fmt.Errorf("decode session snapshot: %w", err)
	}
	if snapshot.Version != sessionSnapshotVersion {
		return fmt.Errorf("unsupported session snapshot version: %d", snapshot.Version)
	}
	now := time.Now()
	restored := make(map[string]*QuizSession, len(snapshot.Sessions))
	for _, sess := range snapshot.Sessions {
		if sess == nil || sess.ID == "" || sessionExpired(sess, now) {
			continue
		}
		if _, exists := restored[sess.ID]; exists {
			return fmt.Errorf("duplicate session ID in snapshot")
		}
		restored[sess.ID] = sess
	}
	s.mu.Lock()
	s.sessions = restored
	s.mu.Unlock()
	return nil
}
