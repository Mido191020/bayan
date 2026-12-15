package main

import (
	"strings"
	"testing"

	"github.com/Mido191020/bayan/internal/doctor"
	"github.com/Mido191020/bayan/internal/pipeline"
)

func TestBatch7UX(t *testing.T) {
	// 7.3 Init scripts
	for _, sh := range []string{"pwsh", "bash", "zsh"} {
		s, err := InitScript(sh)
		if err != nil || s == "" {
			t.Fatalf("InitScript(%q) failed: %v", sh, err)
		}
	}
	if _, err := InitScript("fish"); err == nil {
		t.Fatalf("expected error for unsupported shell")
	}

	// 7.3 Logical ring buffer + OSC 52
	rb := pipeline.NewLogicalRingBuffer(4)
	rb.Push("مرحبا")
	rb.Push("بالعالم")
	osc52 := rb.CopyLastOSC52(2)
	if !strings.HasPrefix(osc52, "\x1b]52;c;") || !strings.HasSuffix(osc52, "\x07") {
		t.Fatalf("invalid OSC 52: %q", osc52)
	}

	// 7.4 Doctor 10-point
	rep := doctor.Run10Point("ar", "\x1b[?2026;1$y")
	if len(rep.Checks) != 10 {
		t.Fatalf("expected 10 checks, got %d", len(rep.Checks))
	}
	js, err := rep.JSON()
	if err != nil || !strings.Contains(js, `"lang": "ar"`) {
		t.Fatalf("doctor JSON failed: %v", err)
	}

	// 7.5 RedactCapture
	redacted := RedactCapture([]byte("\x1b[31msecret\x1b[0m\n"))
	if strings.Contains(redacted, "secret") || !strings.Contains(redacted, "<ESC>") {
		t.Fatalf("RedactCapture did not redact properly: %q", redacted)
	}
	if !strings.Contains(redacted, "[31m") || !strings.Contains(redacted, "[0m") {
		t.Fatalf("RedactCapture must preserve VT CSI structure ([31m/[0m), got %q", redacted)
	}

	// InitScript PowerShell splatting & normalization
	ps, err := InitScript(" PowerShell ")
	if err != nil || !strings.Contains(ps, "@args") || !strings.Contains(ps, "'powershell'") {
		t.Fatalf("InitScript(PowerShell) = %q, %v", ps, err)
	}

	// --a11y alias
	_, a11yFlag, rest := extractBidiFlags([]string{"--a11y", "arg1"})
	if !a11yFlag || len(rest) != 1 || rest[0] != "arg1" {
		t.Fatalf("extractBidiFlags(--a11y) = (%v, %v), want (true, [arg1])", a11yFlag, rest)
	}
}
