//go:build windows

package pty

import (
	"testing"
)

func TestJobObjectCreateAndReleasePseudoConsoleDetect(t *testing.T) {
	hJob, err := createKillOnCloseJob()
	if err != nil {
		t.Fatalf("createKillOnCloseJob failed: %v", err)
	}
	if hJob == 0 {
		t.Fatalf("expected non-zero job handle")
	}
	if err := closeJobObject(hJob); err != nil {
		t.Fatalf("closeJobObject failed: %v", err)
	}

	// Just verify feature detection returns a deterministic bool without panicking.
	_ = hasReleasePseudoConsole()
}
