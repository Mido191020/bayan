package main

import (
	"strings"
	"testing"

	"github.com/Mido191020/bayan/internal/bidi"
)

func TestRenderPipeLine_UsesV1Pipeline_PreservesArabicJoiningAcrossSGR(t *testing.T) {
	// Mid-word SGR color split: "عرب" with red on 'ع'
	input := "\x1b[31mع\x1b[0mرب"
	opts := bidi.Options{}
	got := renderPipeLine(input, opts)
	// In v1.0 pipeline (pkg/shaper + pkg/bidi), 'ع' is shaped as initial form U+FECB (ﻋ)
	// before splitting on SGR, and 'ب' after 'ر' is isolated form U+FE8F (ﺏ).
	if !strings.ContainsRune(got, '\uFECB') {
		t.Fatalf("expected initial ain U+FECB in v1 pipeline output, got %q", got)
	}
	if !strings.ContainsRune(got, '\uFE8F') {
		t.Fatalf("expected isolated beh U+FE8F in v1 pipeline output, got %q", got)
	}
}
