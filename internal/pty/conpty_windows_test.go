//go:build windows

package pty

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/Mido191020/bayan/internal/bidi"
)

func TestConPTYArabicAndColoredPillEndToEnd(t *testing.T) {
	if _, err := exec.LookPath("python"); err != nil {
		t.Skip("python not available for ConPTY child test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var outBuf bytes.Buffer
	pyCode := `import sys; sys.stdout.write("• تم تحديث \x1b[44mDaily_Progress_Log.md\x1b[0m بنجاح.\n")`
	code, err := RunWithIO(ctx, []string{"python", "-X", "utf8", "-c", pyCode}, "", nil, &outBuf, false)
	if err != nil {
		t.Fatalf("RunWithIO failed: %v", err)
	}
	if code != 0 {
		t.Fatalf("expected child exit code 0, got %d (output: %q)", code, outBuf.String())
	}

	out := outBuf.String()
	if !strings.Contains(out, bidi.ShapeArabicVisual("تم")) || !strings.Contains(out, bidi.ShapeArabicVisual("تحديث")) || !strings.Contains(out, bidi.ShapeArabicVisual("بنجاح")) {
		t.Fatalf("expected shaped Arabic words in ConPTY output, got:\n%q", out)
	}
	if !strings.Contains(out, "Daily_Progress_Log.md") {
		t.Fatalf("expected LTR filename Daily_Progress_Log.md preserved in ConPTY output, got:\n%q", out)
	}
	if !strings.Contains(out, "\x1b[44m") {
		t.Fatalf("expected ANSI blue background color preserved in ConPTY output, got:\n%q", out)
	}
}

func TestContainsAndStripCtrlY(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		wantHit  bool
		wantLeft string
	}{
		{"plain_text", "hello", false, "hello"},
		{"raw_ctrl_y_only", "\x19", true, ""},
		{"raw_ctrl_y_bundled", "abc\x19def", true, "abcdef"},
		{"win32_input_ctrl_y_only", "\x1b[89;21;25;1;8;1_", true, ""},
		{"win32_input_ctrl_y_bundled", "abc\x1b[89;21;25;1;8;1_def", true, "abcdef"},
		{"win32_input_arabic101_uc_zero", "\x1b[89;21;0;1;8;1_", true, ""},
		{"win32_input_arabic101_uc_ghain", "\x1b[89;21;1594;1;8;1_", true, ""},
		{"win32_input_altgr_rejected", "\x1b[89;21;0;1;9;1_", false, "\x1b[89;21;0;1;9;1_"},
		{"kitty_csiu_arabic101_base_layout_key", "\x1b[1594::121;5u", true, ""},
		{"kitty_csiu_latin_ctrl_y_bundled", "hi\x1b[121;5u!", true, "hi!"},
		{"kitty_csiu_alt_ctrl_rejected", "\x1b[121;7u", false, "\x1b[121;7u"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotHit := containsCtrlY([]byte(tc.input))
			if gotHit != tc.wantHit {
				t.Fatalf("containsCtrlY(%q) = %v, want %v", tc.input, gotHit, tc.wantHit)
			}
			if gotHit {
				gotLeft := string(stripCtrlY([]byte(tc.input)))
				if gotLeft != tc.wantLeft {
					t.Fatalf("stripCtrlY(%q) = %q, want %q", tc.input, gotLeft, tc.wantLeft)
				}
			}
		})
	}
}
