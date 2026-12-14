package pipeline

import (
	"strings"
	"testing"

	"github.com/Mido191020/bayan/pkg/bidi"
)

func TestOSC8SharedIDOnSplitLink(t *testing.T) {
	// A single OSC 8 hyperlink without an explicit id= wrapping mixed Arabic + English.
	// When UAX #9 reorders it, any split fragments must share the same auto-assigned id=b1.
	input := "\x1b]8;;https://bayan.dev\x1b\\بيان Go\x1b]8;;\x1b\\"
	styled, st, lt := ParseStyledLine(input)
	got := ProcessStyledLine(styled, st, bidi.Options{BaseDir: bidi.DirRTL}, lt)

	if !strings.Contains(got, "id=b1;https://bayan.dev") {
		t.Fatalf("expected auto-assigned shared id=b1 in output, got %q", got)
	}
	if !strings.HasSuffix(got, "\x1b]8;;\x1b\\") {
		t.Fatalf("expected OSC 8 close at end of line, got %q", got)
	}
}
