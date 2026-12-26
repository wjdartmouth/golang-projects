package main

import "testing"

func TestBackendConfiguration(t *testing.T) {
	for _, c := range []struct {
		mode, dsn, snapshot string
		fail                bool
	}{
		{"", "", "", false},
		{"memory", "", "snapshot.json", false},
		{"unknown", "", "", true},
		{"postgres", "", "", true},
		{"postgres", "dsn", "snapshot.json", true},
		{"postgres", "dsn", "", true},
	} {
		repo, closeDB, err := configureSessionBackend(c.mode, c.dsn, c.snapshot)
		closeDB()
		if (err != nil) != c.fail || repo != nil {
			t.Fatalf("mode %q: unexpected result %v", c.mode, err)
		}
	}
}
