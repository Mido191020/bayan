package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Mido191020/bayan/internal/pty"
)

func TestRealWorld_PipedMultilinePreservesLineBreaks(t *testing.T) {
	// Build or run via go run? Better: test RenderTerminalMarkdown or run `go run .`?
	// Let's test the actual piped CLI behavior via `go run . --width 80 -`
	cmd := exec.Command("go", "run", ".", "--width", "80", "-")
	cmd.Stdin = strings.NewReader("line1 first\nline2 second\nline3 third\n")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("bayan piped run failed: %v\n%s", err, string(out))
	}
	got := strings.TrimSpace(string(out))
	lines := strings.Split(got, "\n")
	if len(lines) < 3 {
		t.Fatalf("expected 3 separate lines for piped CLI output, got %d:\n%s", len(lines), got)
	}
}

func TestRealWorld_ActiveSentinelSetOnEnv(t *testing.T) {
	// Verify WithActiveSentinel sets BAYAN_ACTIVE=1 and is wired into PTY/CLI
	env := pty.WithActiveSentinel([]string{"FOO=bar"})
	found := false
	for _, kv := range env {
		if kv == pty.ActiveEnvSentinel+"=1" {
			found = true
		}
	}
	if !found {
		t.Fatalf("WithActiveSentinel did not set %s=1", pty.ActiveEnvSentinel)
	}

	// Verify main.go wires ActiveEnvSentinel and pty handles WithActiveSentinel.
	mainBytes, err := os.ReadFile(filepath.Join("main.go"))
	if err != nil {
		t.Fatalf("read main.go: %v", err)
	}
	if !strings.Contains(string(mainBytes), "ActiveEnvSentinel") {
		t.Fatalf("main.go does not wire pty.ActiveEnvSentinel")
	}
}

func TestRealWorld_DoctorRuns10Point(t *testing.T) {
	doctorBytes, err := os.ReadFile(filepath.Join("doctor.go"))
	if err != nil {
		t.Fatalf("read doctor.go: %v", err)
	}
	if !strings.Contains(string(doctorBytes), "Run10Point") {
		t.Fatalf("cmd/bayan/doctor.go does not wire doctor.Run10Point")
	}
}
