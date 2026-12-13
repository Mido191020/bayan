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

func TestConPTYPowerShellBatchStress(t *testing.T) {
	shell := "pwsh"
	if _, err := exec.LookPath(shell); err != nil {
		shell = "powershell"
		if _, err := exec.LookPath(shell); err != nil {
			t.Skip("neither pwsh nor powershell available for ConPTY batch test")
		}
	}

	psScript := strings.Join([]string{
		`[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)`,
		`$esc = [char]27`,
		`$lines = @(`,
		`  "1. مرحبا بالعالم C:\Users\dev\bayan\main.go 2026-12-13"`,
		`  "2. من می‌خواهم برنامه‌نویسی انجام دهم --bidi-mode=auto"`,
		`  "3. שלום עולם SELECT COUNT(*) FROM users;"`,
		`  "4. ${esc}[32mنجاح${esc}[0m ${esc}[38;5;208mتحذير${esc}[0m"`,
		`  "5. ├── cmd/bayan/main.go (نقطة الدخول)"`,
		`  "6. └── التحميل: ███░░░ 45% [=====>    ]"`,
		`)`,
		`foreach ($l in $lines) { Write-Output $l }`,
	}, "\n")

	const batches = 3
	for b := 0; b < batches; b++ {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		var outBuf bytes.Buffer
		code, err := RunWithIO(ctx, []string{shell, "-NoProfile", "-Command", psScript}, "", nil, &outBuf, false)
		cancel()

		if err != nil {
			t.Fatalf("batch %d: RunWithIO failed: %v", b+1, err)
		}
		if code != 0 {
			t.Fatalf("batch %d: expected exit code 0, got %d (out=%q)", b+1, code, outBuf.String())
		}

		out := outBuf.String()
		if !strings.Contains(out, bidi.ShapeArabicVisual("مرحبا")) {
			t.Fatalf("batch %d: expected shaped Arabic in ConPTY output, got:\n%q", b+1, out)
		}
		if !strings.Contains(out, `C:\Users\dev\bayan\main.go`) {
			t.Fatalf("batch %d: expected Windows path preserved LTR in ConPTY output, got:\n%q", b+1, out)
		}
		if !strings.Contains(out, "SELECT COUNT(*) FROM users;") {
			t.Fatalf("batch %d: expected SQL preserved LTR in ConPTY output, got:\n%q", b+1, out)
		}
		if !strings.Contains(out, "2026-12-13") {
			t.Fatalf("batch %d: expected ISO date preserved LTR in ConPTY output, got:\n%q", b+1, out)
		}
	}
}
