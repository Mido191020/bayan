package term

import (
	"strings"
	"testing"
)

func TestFormatOSC52(t *testing.T) {
	t.Run("plain_osc52_with_st", func(t *testing.T) {
		seq, err := FormatOSC52("مرحبا", false)
		if err != nil {
			t.Fatalf("FormatOSC52 failed: %v", err)
		}
		if !strings.HasPrefix(seq, "\x1b]52;c;") || !strings.HasSuffix(seq, "\x1b\\") {
			t.Fatalf("expected plain OSC 52 ST-terminated, got %q", seq)
		}
	})

	t.Run("tmux_dcs_passthrough_opt_in", func(t *testing.T) {
		seq, err := FormatOSC52("hello", true)
		if err != nil {
			t.Fatalf("FormatOSC52 tmux passthrough failed: %v", err)
		}
		if !strings.HasPrefix(seq, "\x1bPtmux;\x1b\x1b]52;c;") || !strings.HasSuffix(seq, "\x1b\x1b\\\x1b\\") {
			t.Fatalf("expected tmux DCS passthrough with doubled ESC, got %q", seq)
		}
	})

	t.Run("rejects_over_74994_bytes", func(t *testing.T) {
		big := strings.Repeat("a", MaxOSC52RawBytes+1)
		if _, err := FormatOSC52(big, false); err == nil {
			t.Fatalf("expected error for payload > %d bytes", MaxOSC52RawBytes)
		}
	})
}

func TestIsCtrlYWin32KeyEvent(t *testing.T) {
	const (
		vkY       = 0x59
		leftCtrl  = 0x0008
		rightCtrl = 0x0004
		rightAlt  = 0x0001
	)
	if !IsCtrlYWin32KeyEvent(1, vkY, leftCtrl) {
		t.Fatalf("expected Vk=0x59 + LEFT_CTRL to match Ctrl+Y")
	}
	if !IsCtrlYWin32KeyEvent(1, vkY, rightCtrl) {
		t.Fatalf("expected Vk=0x59 + RIGHT_CTRL to match Ctrl+Y")
	}
	if IsCtrlYWin32KeyEvent(1, vkY, leftCtrl|rightAlt) {
		t.Fatalf("expected AltGr (LEFT_CTRL|RIGHT_ALT) to be rejected")
	}
	if IsCtrlYWin32KeyEvent(0, vkY, leftCtrl) {
		t.Fatalf("expected key-up (Kd=0) to be rejected")
	}
}
