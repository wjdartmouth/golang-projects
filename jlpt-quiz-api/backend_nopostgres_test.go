//go:build !postgres

package main

import (
	"strings"
	"testing"
)

func TestPostgresBackendRequiresDriverBuild(t *testing.T) {
	repo, closeDB, err := configureSessionBackend("postgres", "postgres://localhost/jlpt?sslmode=disable", "")
	closeDB()
	if repo != nil || err == nil {
		t.Fatal("expected postgres configuration to require -tags postgres")
	}
	if !strings.Contains(err.Error(), "-tags postgres") {
		t.Fatalf("unexpected error: %v", err)
	}
}
