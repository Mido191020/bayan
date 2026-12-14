package pipeline

import (
	"testing"

	"github.com/Mido191020/bayan/pkg/bidi"
)

func TestLogicalShapeBeforeSGRSplit(t *testing.T) {
	// Canonical rule from DESIGN.md:
	// fzf highlights ب and ن inside بيان with SGR.
	// Logical: \x1b[31mب\x1b[0mيا\x1b[31mن\x1b[0m
	// Shaped logical: ﺑ (red), ﻴ (none), ﺎ (none), ﻥ (red)
	// Visual RTL: ﻥ (red), ﺎ (none), ﻴ (none), ﺑ (red)
	input := "\x1b[31mب\x1b[0mيا\x1b[31mن\x1b[0m"
	styled, st := ParseSGRLine(input)
	got := ProcessStyledLine(styled, st, bidi.Options{BaseDir: bidi.DirRTL})
	want := "\x1b[31mﻥ\x1b[0mﺎﻴ\x1b[31mﺑ\x1b[0m"
	if got != want {
		t.Fatalf("mid-word SGR broke shaping or reordering:\n got: %q\nwant: %q", got, want)
	}
}
