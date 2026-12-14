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
