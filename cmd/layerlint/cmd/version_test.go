package cmd

import "testing"

func TestFormatVersion(t *testing.T) {
	oldVersion, oldCommit, oldDate := version, commit, date
	defer func() {
		version, commit, date = oldVersion, oldCommit, oldDate
	}()

	version = "v2.0.0"
	commit = ""
	date = ""
	if got, want := FormatVersion(), "v2.0.0"; got != want {
		t.Fatalf("local build: got %q, want %q", got, want)
	}

	commit = "abc123"
	date = "2026-01-01T00:00:00Z"
	if got, want := FormatVersion(), "v2.0.0 (commit=abc123, date=2026-01-01T00:00:00Z)"; got != want {
		t.Fatalf("release build: got %q, want %q", got, want)
	}

	commit = ""
	if got, want := FormatVersion(), "v2.0.0 (date=2026-01-01T00:00:00Z)"; got != want {
		t.Fatalf("date only: got %q, want %q", got, want)
	}
}
