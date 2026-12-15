package bidi

import (
	"strings"
	"testing"
)

func TestRenderTerminalMarkdown_DisableBiDiSanitizesOSC52(t *testing.T) {
	in := "hello\x1b]52;c;YQ==\x07world"
	out := RenderTerminalMarkdown(in, Options{Width: 80, DisableBiDi: true})
	if strings.Contains(out, "\x1b]52;") {
		t.Fatalf("DisableBiDi leaked raw OSC 52: %q", out)
	}
}

func TestRenderTerminalMarkdown_NarrowTableNeverOverflowsWidth(t *testing.T) {
	in := "| Col1 | Col2 | Col3 |\n| --- | --- | --- |\n| one | two | three |"
	out := RenderTerminalMarkdown(in, Options{Width: 30})
	for _, line := range strings.Split(out, "\n") {
		if w := VisibleWidth(line); w > 30 {
			t.Fatalf("table line width %d exceeds Width=30: %q", w, line)
		}
	}
}

func TestRenderTerminalMarkdown_DisableBiDi_StripsUnterminatedAndC1OSC52(t *testing.T) {
	cases := []string{
		"hello \x1b]52;c;dGVzdA==",
		"hello \x1b]52;c;dGVzdA==\xc2\x9c world",
		"hello \xc2\x9d52;c;dGVzdA==\x07 world",
	}
	for _, tc := range cases {
		got := RenderTerminalMarkdown(tc, Options{DisableBiDi: true})
		if strings.Contains(got, "52;c;") || strings.Contains(got, "dGVzdA==") {
			t.Fatalf("RenderTerminalMarkdown(%q) leaked OSC 52 payload: %q", tc, got)
		}
	}
}

func TestRenderTerminalMarkdown_DisableBiDi_StripsCANSubSmuggledOSC52(t *testing.T) {
	in := "\x1b]0;ok\x18\x1b]52;c;dGVzdA==\x07"
	got := RenderTerminalMarkdown(in, Options{DisableBiDi: true})
	if strings.Contains(got, "52;c;") || strings.Contains(got, "dGVzdA==") {
		t.Fatalf("CAN-aborted OSC smuggled OSC 52: %q", got)
	}
}
