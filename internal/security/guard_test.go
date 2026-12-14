package security

import (
	"strings"
	"testing"

	"github.com/Mido191020/bayan/internal/pipeline"
)

func TestSecurityGuards(t *testing.T) {
	// 1. Tag smuggling (U+E0000-U+E007F)
	smuggled := []rune("hello" + string(rune(0xE0020)) + string(rune(0xE0061)) + "world")
	res := SanitizeLine(smuggled, DefaultMaxCombining)
	if res.StrippedTags != 2 || string(res.Runes) != "helloworld" {
		t.Fatalf("tag scrubber failed: %+v (%q)", res, string(res.Runes))
	}

	// 2. CVE-2021-42574 unbalanced RLO terminated at EOL with PDF (U+202C)
	rlo := []rune("user" + "\u202E" + "admin")
	resRLO := SanitizeLine(rlo, DefaultMaxCombining)
	if !resRLO.ClosedOverride {
		t.Fatalf("expected ClosedOverride=true for unbalanced RLO")
	}
	if resRLO.Runes[len(resRLO.Runes)-1] != '\u202C' {
		t.Fatalf("expected trailing PDF U+202C, got %U", resRLO.Runes[len(resRLO.Runes)-1])
	}

	// 3. 10k-mark Zalgo DoS cap (default 4)
	zalgo := []rune("a" + strings.Repeat("\u0301", 10000) + "b")
	resZalgo := SanitizeLine(zalgo, DefaultMaxCombining)
	if resZalgo.CappedMarks != 9996 {
		t.Fatalf("expected 9996 capped marks, got %d", resZalgo.CappedMarks)
	}
	if len(resZalgo.Runes) != 6 { // 'a' + 4 marks + 'b'
		t.Fatalf("expected 6 runes after Zalgo cap, got %d", len(resZalgo.Runes))
	}

	// 4. 1 MB unfinished-line ceiling
	big := make([]byte, pipeline.MaxLineBytes+512)
	capped := pipeline.ApplyLineCeiling(big)
	if len(capped) != pipeline.MaxLineBytes {
		t.Fatalf("expected %d bytes, got %d", pipeline.MaxLineBytes, len(capped))
	}
}
