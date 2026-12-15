package agy

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDiscoverSessions_HasLockPrioritizesActiveID(t *testing.T) {
	dir := t.TempDir()
	// Session A (older, but holds presence lock)
	// Session B (newer, no lock)
	for _, id := range []string{"sess-locked", "sess-newer"} {
		logDir := filepath.Join(dir, "brain", id, ".system_generated", "logs")
		if err := os.MkdirAll(logDir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(logDir, "transcript.jsonl"), []byte(`{"role":"assistant","content":"hi"}`+"\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	older := now.Add(-10 * time.Minute)
	_ = os.Chtimes(filepath.Join(dir, "brain", "sess-locked", ".system_generated", "logs", "transcript.jsonl"), older, older)
	if err := os.MkdirAll(filepath.Join(dir, "presence"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "presence", "sess-locked.lock"), []byte("1"), 0644); err != nil {
		t.Fatal(err)
	}

	_, activeID, err := DiscoverSessions(dir, 10)
	if err != nil {
		t.Fatal(err)
	}
	if activeID != "sess-locked" {
		t.Fatalf("activeID = %q, want %q (session holding presence lock)", activeID, "sess-locked")
	}
}
