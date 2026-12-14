package pty

import "testing"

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
}
