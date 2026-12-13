package tui

import (
	"strings"
	"testing"

	"github.com/Mido191020/bayan/internal/agy"
	"github.com/Mido191020/bayan/internal/bidi"
	"github.com/Mido191020/bayan/internal/sanitize"
)

func TestQA_TUITurnHeaderAndPadHelpers(t *testing.T) {
	turn := agy.TurnMessage{
		Role:       "assistant",
		Model:      "gemini-test",
		RawContent: "مرحبا بالعالم\n```go\nfmt.Println(1)\n```",
		CodeBlocks: []agy.CodeBlock{{Lang: "go", Code: "fmt.Println(1)"}},
	}
	hdr := formatTurnHeader(turn, 1, 3, true, 80)
	if !strings.Contains(hdr, "▶") || !strings.Contains(hdr, "[1/3]") || !strings.Contains(hdr, "[1 code]") {
		t.Fatalf("unexpected selected turn header: %q", hdr)
	}

	// Render in BiDi vs RAW mode
	bidiOut := bidi.RenderTerminalMarkdown(turn.RawContent, bidi.Options{Width: 78, Color: true, RightAlign: true, DisableBiDi: false})
	rawOut := bidi.RenderTerminalMarkdown(turn.RawContent, bidi.Options{Width: 78, Color: true, RightAlign: true, DisableBiDi: true})
	if bidiOut == rawOut {
		t.Fatalf("expected BiDi and RAW mode outputs to differ on Arabic turn")
	}

	// Lossless logical copy path used by TUI c / 1-9
	cleaned := sanitize.ForClipboard(turn.RawContent, false)
	if cleaned != turn.RawContent {
		t.Fatalf("TUI copy sanitizer altered logical Arabic markdown: got %q, want %q", cleaned, turn.RawContent)
	}

	// Edge widths for padOrClipRunes
	if got := padOrClipRunes("abcdef", 0); got != "" {
		t.Fatalf("width 0 should return empty, got %q", got)
	}
	if got := padOrClipRunes("abcdef", 3); got != "abc" {
		t.Fatalf("width 3 clip failed: %q", got)
	}
	if got := padOrClipRunes("ab", 5); got != "ab   " {
		t.Fatalf("width 5 pad failed: %q", got)
	}
}
