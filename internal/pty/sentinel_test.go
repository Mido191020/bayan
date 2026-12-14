package pty

import (
	"runtime"
	"testing"
)

func TestActiveSentinel(t *testing.T) {
	t.Setenv(ActiveEnvSentinel, "1")
	if !IsActiveSentinel() {
		t.Fatalf("expected IsActiveSentinel() == true when BAYAN_ACTIVE=1")
	}

	env := WithActiveSentinel([]string{"PATH=C:\\Windows", "BAYAN_ACTIVE=0"})
	found := false
	for _, e := range env {
		if e == "BAYAN_ACTIVE=1" {
			found = true
		}
		if e == "BAYAN_ACTIVE=0" {
			t.Fatalf("old BAYAN_ACTIVE=0 should have been replaced")
		}
	}
	if !found {
		t.Fatalf("BAYAN_ACTIVE=1 not found in %v", env)
	}

	if runtime.GOOS == "windows" {
		env2 := WithActiveSentinel([]string{"bayan_active=0", "FOO=bar"})
		count := 0
		for _, e := range env2 {
			if e == "bayan_active=0" {
				t.Fatalf("lowercase bayan_active=0 should have been replaced on Windows")
			}
			if e == "BAYAN_ACTIVE=1" {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("expected 1 BAYAN_ACTIVE=1 entry, got %d in %v", count, env2)
		}
	}
}
