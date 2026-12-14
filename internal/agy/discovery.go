package agy

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

var validConversationID = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// DefaultDir returns the default Antigravity CLI data directory (~/.gemini/antigravity-cli).
func DefaultDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".gemini", "antigravity-cli"), nil
}

// IsValidConversationID prevents path traversal on user/API-supplied session IDs.
func IsValidConversationID(id string) bool {
	return id != "" && len(id) <= 128 && validConversationID.MatchString(id)
}

type historyEntry struct {
	Display        string `json:"display"`
	Timestamp      int64  `json:"timestamp"`
	Workspace      string `json:"workspace"`
	ConversationID string `json:"conversationId"`
}

// ResolveTranscriptPath returns the best transcript file for a conversation ID
// (preferring transcript_full.jsonl, falling back to transcript.jsonl).
func ResolveTranscriptPath(agyDir, conversationID string) (path string, isFull bool, ok bool) {
	if !IsValidConversationID(conversationID) {
		return "", false, false
	}
	logsDir := filepath.Join(agyDir, "brain", conversationID, ".system_generated", "logs")
	fullPath := filepath.Join(logsDir, "transcript_full.jsonl")
	if info, err := os.Stat(fullPath); err == nil && !info.IsDir() {
		return fullPath, true, true
	}
	compactPath := filepath.Join(logsDir, "transcript.jsonl")
	if info, err := os.Stat(compactPath); err == nil && !info.IsDir() {
		return compactPath, false, true
	}
	return "", false, false
}

// DiscoverSessions inspects history.jsonl, brain/* transcripts, and presence locks
// strictly read-only, returning sessions ordered newest-first plus the active session ID.
func DiscoverSessions(agyDir string, limit int) ([]SessionSummary, string, error) {
	if limit <= 0 {
		limit = 50
	}

	byID := make(map[string]*SessionSummary)

	// 1. Read history.jsonl for workspace metadata and user prompt previews.
	if root, err := os.OpenRoot(agyDir); err == nil {
		defer root.Close()
		readHistoryFile(root, "history.jsonl", byID)
	} else {
		return nil, "", err
	}

	// 2. Scan brain/<id>/.system_generated/logs/ for transcript files and mtimes.
	brainDir := filepath.Join(agyDir, "brain")
	if entries, err := os.ReadDir(brainDir); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			id := entry.Name()
			if !IsValidConversationID(id) {
				continue
			}
			tPath, isFull, ok := ResolveTranscriptPath(agyDir, id)
			if !ok {
				continue
			}
			info, err := os.Stat(tPath)
			if err != nil {
				continue
			}

			s, exists := byID[id]
			if !exists {
				s = &SessionSummary{ID: id}
				byID[id] = s
			}
			s.HasFullLog = isFull
			s.TranscriptLen = info.Size()
			if info.ModTime().After(s.UpdatedAt) {
				s.UpdatedAt = info.ModTime()
			}
			if _, err := os.Stat(filepath.Join(agyDir, "presence", id+".lock")); err == nil {
				s.HasLock = true
			}
		}
	}

	// Keep only sessions that actually have a readable transcript file.
	sessions := make([]SessionSummary, 0, len(byID))
	for _, s := range byID {
		if s.TranscriptLen == 0 {
			if tPath, isFull, ok := ResolveTranscriptPath(agyDir, s.ID); ok {
				if info, err := os.Stat(tPath); err == nil {
					s.HasFullLog = isFull
					s.TranscriptLen = info.Size()
					if info.ModTime().After(s.UpdatedAt) {
						s.UpdatedAt = info.ModTime()
					}
				}
			}
		}
		if s.TranscriptLen == 0 {
			continue
		}
		if s.WorkspaceName == "" && s.Workspace != "" {
			s.WorkspaceName = filepath.Base(s.Workspace)
		}
		if s.Preview == "" {
			s.Preview = "(No prompt preview)"
		}
		if !s.UpdatedAt.IsZero() {
			s.UpdatedLabel = s.UpdatedAt.Local().Format("2006-01-02 15:04")
		}
		sessions = append(sessions, *s)
	}

	sort.Slice(sessions, func(i, j int) bool {
		if !sessions[i].UpdatedAt.Equal(sessions[j].UpdatedAt) {
			return sessions[i].UpdatedAt.After(sessions[j].UpdatedAt)
		}
		return sessions[i].ID < sessions[j].ID
	})

	if len(sessions) > limit {
		sessions = sessions[:limit]
	}

	activeID := ""
	for _, s := range sessions {
		if s.HasLock {
			activeID = s.ID
			break
		}
	}
	if activeID == "" && len(sessions) > 0 {
		activeID = sessions[0].ID
	}
	return sessions, activeID, nil
}

func readHistoryFile(root *os.Root, relPath string, byID map[string]*SessionSummary) {
	f, err := root.Open(relPath)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var item historyEntry
		if err := json.Unmarshal([]byte(line), &item); err != nil {
			continue
		}
		if !IsValidConversationID(item.ConversationID) {
			continue
		}

		ts := parseHistoryTimestamp(item.Timestamp)
		s, exists := byID[item.ConversationID]
		if !exists {
			s = &SessionSummary{ID: item.ConversationID}
			byID[item.ConversationID] = s
		}
		if ts.After(s.UpdatedAt) || s.UpdatedAt.IsZero() {
			s.UpdatedAt = ts
		}
		if item.Workspace != "" {
			s.Workspace = item.Workspace
			s.WorkspaceName = filepath.Base(item.Workspace)
		}
		if clean := cleanSnippet(item.Display, 96); clean != "" {
			s.Preview = clean
		}
	}
}

func parseHistoryTimestamp(raw int64) time.Time {
	if raw <= 0 {
		return time.Time{}
	}
	if raw > 1_000_000_000_000 {
		return time.UnixMilli(raw)
	}
	return time.Unix(raw, 0)
}

func cleanSnippet(s string, maxRunes int) string {
	s = strings.Join(strings.Fields(s), " ")
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes]) + "..."
}
