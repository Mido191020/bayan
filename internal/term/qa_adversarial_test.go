package term

import (
	"strings"
	"testing"
)

func TestQA_OSC52ExactBoundaryAndTmux(t *testing.T) {
	pass := strings.Repeat("a", MaxOSC52RawBytes)
	seq, err := FormatOSC52(pass, false)
	if err != nil {
		t.Fatalf("exact %d bytes should pass, got err: %v", MaxOSC52RawBytes, err)
	}
	if !strings.HasSuffix(seq, "\x1b\\") {
		t.Fatalf("expected ST terminator, got %q", seq[len(seq)-4:])
	}

	fail := strings.Repeat("a", MaxOSC52RawBytes+1)
	if _, err := FormatOSC52(fail, false); err == nil {
		t.Fatalf("expected %d bytes to fail", MaxOSC52RawBytes+1)
	}

	tmuxSeq, err := FormatOSC52("hello", true)
	if err != nil || !strings.HasPrefix(tmuxSeq, "\x1bPtmux;\x1b\x1b]52;c;") {
		t.Fatalf("unexpected tmux passthrough OSC 52: %q err=%v", tmuxSeq, err)
	}
}

func TestQA_Arabic101CtrlYVsAltGr(t *testing.T) {
	// Vk=0x59 (89), LEFT_CTRL (0x0008), bKeyDown=1 -> true regardless of Uc
	if !IsCtrlYWin32KeyEvent(1, 0x59, 0x0008) {
		t.Fatalf("expected Ctrl+Y with LEFT_CTRL to match")
	}
	// AltGr on Windows = LEFT_CTRL (0x0008) | RIGHT_ALT (0x0001) = 0x0009 -> MUST be rejected!
	if IsCtrlYWin32KeyEvent(1, 0x59, 0x0009) {
		t.Fatalf("AltGr (LEFT_CTRL|RIGHT_ALT) falsely matched Ctrl+Y")
	}
	// Key-up (bKeyDown=0) -> MUST be rejected
	if IsCtrlYWin32KeyEvent(0, 0x59, 0x0008) {
		t.Fatalf("key-up falsely matched Ctrl+Y")
	}
}
