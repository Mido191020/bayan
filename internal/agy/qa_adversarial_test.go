package agy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestQA_DiscoverSessionsAndMalformedJSONL(t *testing.T) {
	dir := t.TempDir()
	// Malformed history.jsonl with invalid JSON, empty lines, and path traversal ID
	hist := `not-json
{"conversation_id":"../../etc/passwd","title":"evil"}
{"conversation_id":"valid-id-123","title":"مرحبا"}
`
	if err := os.WriteFile(filepath.Join(dir, "history.jsonl"), []byte(hist), 0644); err != nil {
		t.Fatal(err)
	}
	sessions, _, err := DiscoverSessions(dir, 10)
	if err != nil {
		t.Fatalf("DiscoverSessions failed: %v", err)
	}
	for _, s := range sessions {
		if !IsValidConversationID(s.ID) {
			t.Fatalf("unsafe conversation ID surfaced by DiscoverSessions: %q", s.ID)
		}
	}
}
