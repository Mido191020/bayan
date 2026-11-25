package agy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractUserPrompt(t *testing.T) {
	raw := "<USER_REQUEST>\nمرحبا يا ميدو، عايزين نحل المشكلة\n</USER_REQUEST>\n<ADDITIONAL_METADATA>\nThe current local time is: 2026-11-25\n</ADDITIONAL_METADATA>\n<USER_SETTINGS_CHANGE>\nModel changed\n</USER_SETTINGS_CHANGE>"
	got := ExtractUserPrompt(raw)
	want := "مرحبا يا ميدو، عايزين نحل المشكلة"
	if got != want {
		t.Fatalf("ExtractUserPrompt got %q, want %q", got, want)
	}

	plain := "simple prompt\n<ADDITIONAL_METADATA>\ntime\n</ADDITIONAL_METADATA>"
	if gotPlain := ExtractUserPrompt(plain); gotPlain != "simple prompt" {
		t.Fatalf("ExtractUserPrompt fallback got %q, want %q", gotPlain, "simple prompt")
	}
}

func TestLoadConversationLargeLinesFallbackAndPartialEOF(t *testing.T) {
	tmp := t.TempDir()
	convID := "conv-test-123"
	logsDir := filepath.Join(tmp, "brain", convID, ".system_generated", "logs")
	if err := os.MkdirAll(logsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Build a >120 KB assistant response line to ensure scanner handles large transcript_full lines.
	longArabic := strings.Repeat("مرحبا يا ميدو، هذا اختبار طويل لنص عربي داخل سجل الجلسة. ", 1500)
	step1, _ := json.Marshal(map[string]any{
		"step_index": 0,
		"source":     "USER_EXPLICIT",
		"type":       "USER_INPUT",
		"status":     "DONE",
		"content":    "<USER_REQUEST>\nاختبار البحث\n</USER_REQUEST>\n<ADDITIONAL_METADATA>x</ADDITIONAL_METADATA>",
	})
	step2, _ := json.Marshal(map[string]any{
		"step_index": 1,
		"source":     "MODEL",
		"type":       "PLANNER_RESPONSE",
		"status":     "DONE",
		"model":      "gemini-test",
		"content":    longArabic,
		"tool_calls": []map[string]any{
			{"name": "run_command", "args": map[string]any{"toolSummary": "\"Sync repo\""}},
		},
	})
	step3, _ := json.Marshal(map[string]any{
		"step_index": 2,
		"source":     "MODEL",
		"type":       "GENERIC",
		"status":     "DONE",
		"content":    "Command exited with code 0.",
	})
	stepSys, _ := json.Marshal(map[string]any{
		"step_index": 3,
		"source":     "SYSTEM",
		"type":       "SYSTEM_MESSAGE",
		"content":    "Internal reminder",
	})
	// Incomplete trailing line simulating agy.exe currently flushing JSONL.
	partialEOF := `{"step_index":4,"source":"MODEL","type":"PLANNER_RESPONSE","content":"incomple`

	fullContent := strings.Join([]string{
		string(step1),
		string(step2),
		string(step3),
		string(stepSys),
		partialEOF,
	}, "\n")
	if err := os.WriteFile(filepath.Join(logsDir, "transcript_full.jsonl"), []byte(fullContent), 0o644); err != nil {
		t.Fatal(err)
	}

	view, err := LoadConversation(tmp, convID)
	if err != nil {
		t.Fatalf("LoadConversation failed: %v", err)
	}
	if !view.UsedFullLog {
		t.Fatalf("expected UsedFullLog=true")
	}
	if !view.SkippedPartial {
		t.Fatalf("expected SkippedPartial=true for incomplete EOF line")
	}
	if len(view.Turns) != 2 {
		t.Fatalf("expected 2 visible turns (user + assistant), got %d", len(view.Turns))
	}
	if view.Turns[0].Role != "user" || view.Turns[0].RawContent != "اختبار البحث" || view.Turns[0].Direction != "rtl" {
		t.Fatalf("unexpected user turn: %+v", view.Turns[0])
	}
	if view.Turns[1].Role != "assistant" || view.Turns[1].RawContent != strings.TrimSpace(longArabic) {
		t.Fatalf("large assistant line did not preserve logical content cleanly")
	}
	if len(view.Turns[1].ToolCalls) != 1 || view.Turns[1].ToolCalls[0].Summary != "Sync repo" {
		t.Fatalf("unexpected tool calls: %+v", view.Turns[1].ToolCalls)
	}
	if len(view.Turns[1].ToolOutputs) != 1 || view.Turns[1].ToolOutputs[0].Content != "Command exited with code 0." {
		t.Fatalf("unexpected tool outputs: %+v", view.Turns[1].ToolOutputs)
	}
}

func TestPathTraversalRejected(t *testing.T) {
	tmp := t.TempDir()
	if _, err := LoadConversation(tmp, `..\..\secret`); err == nil {
		t.Fatalf("expected path traversal conversation ID to fail")
	}
	if IsValidConversationID("../etc") || IsValidConversationID("") {
		t.Fatalf("expected invalid conversation IDs to be rejected")
	}
}
