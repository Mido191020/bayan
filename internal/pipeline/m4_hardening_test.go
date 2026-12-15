package pipeline

import (
	"strings"
	"testing"

	"github.com/Mido191020/bayan/pkg/bidi"
)

func TestParseStyledLine_AccumulatesSGR(t *testing.T) {
	styled, st, _ := ParseStyledLine("\x1b[1m\x1b[31mtext\x1b[0m")
	if len(styled) != 4 {
		t.Fatalf("len(styled) = %d, want 4", len(styled))
	}
	sgr := st.Get(styled[0].StyleID)
	if !strings.Contains(sgr, "1") || !strings.Contains(sgr, "31") {
		t.Fatalf("expected accumulated bold+red SGR, got %q", sgr)
	}
}

func TestStyleTable_ValidatesAndNormalizesSGR(t *testing.T) {
	st := NewStyleTable()
	if id := st.Intern("\x1b]52;c;YQ==\x07"); id != 0 {
		t.Fatalf("non-SGR sequence interned as id=%d, want 0", id)
	}
	id := st.Intern("31;1")
	if id == 0 || st.Get(id) != "\x1b[31;1m" {
		t.Fatalf("bare SGR not normalized: id=%d, got=%q", id, st.Get(id))
	}
}

func TestLinkTable_RejectsSemicolonInParams(t *testing.T) {
	lt := NewLinkTable()
	if id := lt.Intern("id=1;http://evil", "https://ok"); id != 0 {
		t.Fatalf("expected LinkTable.Intern to reject ';' in params, got id=%d", id)
	}
}

func TestLogicalRingBuffer_ZeroCapNoPanic(t *testing.T) {
	var rb LogicalRingBuffer
	rb.Push("hello")
	if got := rb.LastN(1); got != nil {
		t.Fatalf("expected nil from zero-cap LastN, got %v", got)
	}
}

func TestParseStyledLine_StripsUnterminatedAndC1OSC52(t *testing.T) {
	cases := []string{
		"hello \x1b]52;c;dGVzdA==",
		"hello \x1b]52;c;dGVzdA==\xc2\x9c world",
		"hello \xc2\x9d52;c;dGVzdA==\x07 world",
		"hello \xc2\x9d52;c;dGVzdA==\xc2\x9c world",
	}
	for _, tc := range cases {
		styled, _, _ := ParseStyledLine(tc)
		var got strings.Builder
		for _, sr := range styled {
			got.WriteRune(sr.Rune)
		}
		if strings.Contains(got.String(), "52;c;") || strings.Contains(got.String(), "dGVzdA==") || strings.ContainsRune(got.String(), '\x1b') {
			t.Fatalf("ParseStyledLine(%q) leaked OSC 52 payload: %q", tc, got.String())
		}
	}
}

func TestLinkTable_AllowsUnicodeUTF8With0x85ContinuationByte(t *testing.T) {
	lt := NewLinkTable()
	// U+0405 (Cyrillic Dze) is 0xD0 0x85; Arabic U+0645 is 0xD9 0x85
	id := lt.Intern("", "https://example.com/م")
	if id == 0 {
		t.Fatalf("expected non-zero LinkID for valid UTF-8 URL containing 0x85 continuation byte")
	}
}

func TestParseStyledLine_MidResetAndUnterminatedCSI(t *testing.T) {
	styled, st, _ := ParseStyledLine("\x1b[31;0;1mA\x1b[38;2;1;2")
	if len(styled) != 1 || styled[0].Rune != 'A' {
		t.Fatalf("expected only 'A' (unterminated CSI stripped), got %+v", styled)
	}
	if got := st.Get(styled[0].StyleID); got != "\x1b[1m" {
		t.Fatalf("mid-sequence reset style = %q, want %q", got, "\x1b[1m")
	}
}

func TestParseStyledLine_StripsUnsupportedEscapes(t *testing.T) {
	styled, _, _ := ParseStyledLine("hi\x1bc\x1b(B\x1bPignored\x1b\\ok")
	var b strings.Builder
	for _, sr := range styled {
		b.WriteRune(sr.Rune)
	}
	if b.String() != "hiok" {
		t.Fatalf("expected %q, got %q", "hiok", b.String())
	}
}

func TestParseStyledLine_ExtendedSGRZeroNotReset(t *testing.T) {
	styled, st, _ := ParseStyledLine("\x1b[1;38;5;0;48;2;0;0;0mA")
	if len(styled) != 1 {
		t.Fatalf("expected 1 rune, got %d", len(styled))
	}
	want := "\x1b[1;38;5;0;48;2;0;0;0m"
	if got := st.Get(styled[0].StyleID); got != want {
		t.Fatalf("extended SGR style = %q, want %q", got, want)
	}
}

func TestProcessStyledLine_CombiningMarksAndL4Mirroring(t *testing.T) {
	// Arabic بَت: fatha (U+064E) must stay right after shaped ب, not jump to ت.
	styled, st, lt := ParseStyledLine("بَت")
	got := ProcessStyledLine(styled, st, bidi.Options{BaseDir: bidi.DirRTL}, lt)
	runes := []rune(got)
	fathaIdx := -1
	for i, r := range runes {
		if r == '\u064E' {
			fathaIdx = i
			break
		}
	}
	if fathaIdx <= 0 {
		t.Fatalf("fatha not attached to base glyph in %q (%U)", got, runes)
	}
	// Verify L4 mirroring in RTL context: "(مرحبا)" -> mirrored parens in visual order.
	pStyled, pSt, pLt := ParseStyledLine("(مرحبا)")
	pGot := ProcessStyledLine(pStyled, pSt, bidi.Options{BaseDir: bidi.DirRTL}, pLt)
	if !strings.HasPrefix(pGot, "(") || !strings.HasSuffix(pGot, ")") {
		// In RTL, logical '(' (idx 0) moves to end and mirrors to ')', logical ')' (end) moves to start and mirrors to '('
		t.Fatalf("expected L4 mirrored parens in RTL output, got %q", pGot)
	}
}
