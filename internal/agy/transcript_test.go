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

func TestExtractCodeBlocks(t *testing.T) {
	md := "شرح:\n```sql\nSELECT COUNT(*)\nFROM cd.facilities;\n```\nو:\n~~~powershell\ngit status\n~~~"
	blocks := ExtractCodeBlocks(md)
	if len(blocks) != 2 {
		t.Fatalf("expected 2 code blocks, got %d", len(blocks))
	}
	if blocks[0].Lang != "sql" || blocks[0].Code != "SELECT COUNT(*)\nFROM cd.facilities;" {
		t.Fatalf("unexpected block 0: %+v", blocks[0])
	}
	if blocks[1].Lang != "powershell" || blocks[1].Code != "git status" {
		t.Fatalf("unexpected block 1: %+v", blocks[1])
	}
}

func TestLoadConversationLargeLinesFallbackAndPartialEOF(t *testing.T) {
	tmp := t.TempDir()
	convID := "conv-test-123"
	logsDir := filepath.Join(tmp, "brain", convID, ".system_generated", "logs")
	if err := os.MkdirAll(logsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	longArabic := strings.Repeat("مرحبا يا ميدو، هذا اختبار طويل لنص عربي داخل سجل الجلسة. ", 1500) + "\n```sql\nSELECT 1;\n```"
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
	if len(view.Turns[1].CodeBlocks) != 1 || view.Turns[1].CodeBlocks[0].Code != "SELECT 1;" {
		t.Fatalf("expected extracted code block, got %+v", view.Turns[1].CodeBlocks)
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

func TestTruncateRunesEdgeCases(t *testing.T) {
	if s, trunc := truncateRunes("مرحبا", 0); s != "" || !trunc {
		t.Fatalf("truncateRunes(max=0) = (%q, %v), want (\"\", true)", s, trunc)
	}
	if s, trunc := truncateRunes("مرحبا", -5); s != "" || !trunc {
		t.Fatalf("truncateRunes(max=-5) = (%q, %v), want (\"\", true)", s, trunc)
	}
	if s, trunc := truncateRunes("", 0); s != "" || trunc {
		t.Fatalf("truncateRunes(\"\", 0) = (%q, %v), want (\"\", false)", s, trunc)
	}
	if s, trunc := truncateRunes("مرحبا", 3); !trunc || s != "مرح\n... [truncated]" {
		t.Fatalf("truncateRunes(\"مرحبا\", 3) = (%q, %v)", s, trunc)
	}
}
