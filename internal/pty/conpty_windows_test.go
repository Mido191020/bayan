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
