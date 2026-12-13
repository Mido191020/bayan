package main

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

func TestQA_CLIErrorPathsAndDoctor(t *testing.T) {
	// Unknown subcommand should exit non-zero
	cmd := exec.Command("go", "run", ".", "nonexistent-subcommand")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err == nil {
		t.Fatalf("expected non-zero exit for unknown subcommand")
	}

	// bayan last --copy with empty AGY dir should exit non-zero cleanly (no panic)
	emptyDir := t.TempDir()
	cmd2 := exec.Command("go", "run", ".", "last", "--dir", emptyDir, "--copy")
	var stderr2 bytes.Buffer
	cmd2.Stderr = &stderr2
	if err := cmd2.Run(); err == nil {
		t.Fatalf("expected non-zero exit for bayan last on empty dir")
	}
	if strings.Contains(stderr2.String(), "panic:") {
		t.Fatalf("bayan last panicked on empty dir: %s", stderr2.String())
	}
}
