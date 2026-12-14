package agy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestQA_DiscoverSessionsAndMalformedJSONL(t *testing.T) {
	dir := t.TempDir()
	// Create a valid transcript for valid-id-123 so DiscoverSessions does not skip it
	logDir := filepath.Join(dir, "brain", "valid-id-123", ".system_generated", "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(logDir, "transcript.jsonl"), []byte(`{"role":"assistant","content":"مرحبا"}`+"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Malformed history.jsonl with invalid JSON, empty lines, and path traversal ID
	hist := `not-json
{"conversationId":"../../etc/passwd","display":"evil"}
{"conversationId":"valid-id-123","display":"مرحبا"}
`
	if err := os.WriteFile(filepath.Join(dir, "history.jsonl"), []byte(hist), 0644); err != nil {
		t.Fatal(err)
	}
	sessions, _, err := DiscoverSessions(dir, 10)
	if err != nil {
		t.Fatalf("DiscoverSessions failed: %v", err)
	}
	if len(sessions) != 1 || sessions[0].ID != "valid-id-123" {
		t.Fatalf("expected [valid-id-123], got %+v", sessions)
	}
	for _, s := range sessions {
		if !IsValidConversationID(s.ID) {
			t.Fatalf("unsafe conversation ID surfaced by DiscoverSessions: %q", s.ID)
		}
	}
}
