//go:build !windows

package pty

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestRunWithIO_NonWindows_MissingCmd(t *testing.T) {
	code, err := RunWithIO(context.Background(), nil, "", strings.NewReader(""), &bytes.Buffer{}, false)
	if err == nil {
		t.Fatal("expected error for empty cmdArgs, got nil")
	}
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
}

func TestRunWithIO_NonWindows_ExecFallback(t *testing.T) {
	var out bytes.Buffer
	code, err := RunWithIO(context.Background(), []string{"sh", "-c", "printf hello"}, "", strings.NewReader(""), &out, false)
	if err != nil {
		t.Fatalf("RunWithIO failed: %v", err)
	}
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if out.String() != "hello" {
		t.Fatalf("expected stdout %q, got %q", "hello", out.String())
	}
}

func TestRunWithIO_NonWindows_ExitCode(t *testing.T) {
	code, err := RunWithIO(context.Background(), []string{"sh", "-c", "exit 7"}, "", strings.NewReader(""), &bytes.Buffer{}, false)
	if err != nil {
		t.Fatalf("RunWithIO unexpected error for non-zero exit: %v", err)
	}
	if code != 7 {
		t.Fatalf("expected exit code 7, got %d", code)
	}
}
