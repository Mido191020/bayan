package security

import "testing"

func TestSanitizeLine_TrojanSourceIsolatesAndZalgoCfBypass(t *testing.T) {
	// Unclosed RLE + LRI must be closed inside-out with PDI then PDF
	res := SanitizeLine([]rune("a\u202Bb\u2066c"), 4)
	if !res.ClosedOverride {
		t.Fatalf("expected ClosedOverride=true for unclosed RLE/LRI")
	}
	got := string(res.Runes)
	if got != "a\u202Bb\u2066c\u2069\u202C" {
		t.Fatalf("got %q, want %q", got, "a\u202Bb\u2066c\u2069\u202C")
	}

	// Zalgo Cf-reset bypass: 4 marks + ZWSP + 2 marks must cap the 2 extra marks
	zalgo := []rune{'a', '\u0301', '\u0302', '\u0303', '\u0304', '\u200B', '\u0305', '\u0306'}
	zRes := SanitizeLine(zalgo, 4)
	if zRes.CappedMarks != 2 {
		t.Fatalf("CappedMarks = %d, want 2", zRes.CappedMarks)
	}
}
