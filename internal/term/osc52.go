package term

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"
)

// MaxOSC52RawBytes is the safe raw UTF-8 ceiling corresponding to xterm/hterm's
// 100,000-byte total wire limit (74,991 raw bytes -> 99,988 Base64 bytes + 9 wrapper bytes = 99,997).
const MaxOSC52RawBytes = 74991

// FormatOSC52 builds an ST-terminated OSC 52 clipboard write sequence.
// Defaults to plain OSC 52 even inside tmux (matching Neovim); when
// tmuxPassthrough is true (BAYAN_TMUX_PASSTHROUGH=1), wraps in a tmux DCS
// passthrough with doubled ESC bytes.
func FormatOSC52(text string, tmuxPassthrough bool) (string, error) {
	if len(text) > MaxOSC52RawBytes {
		return "", fmt.Errorf("OSC 52 payload exceeds %d-byte safe limit (%d bytes)", MaxOSC52RawBytes, len(text))
	}
	encoded := base64.StdEncoding.EncodeToString([]byte(text))
	plain := "\x1b]52;c;" + encoded + "\x1b\\"
	if !tmuxPassthrough {
		return plain, nil
	}
	// Double every ESC inside DCS tmux;...ST
	doubled := strings.ReplaceAll(plain, "\x1b", "\x1b\x1b")
	return "\x1bPtmux;" + doubled + "\x1b\\", nil
}

func writeOSC52(text string) error {
	tmuxPassthrough := IsTruthyEnv(os.Getenv("BAYAN_TMUX_PASSTHROUGH"))
	seq, err := FormatOSC52(text, tmuxPassthrough)
	if err != nil {
		return err
	}
	if tty, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0); err == nil {
		defer tty.Close()
		_, wErr := tty.WriteString(seq)
		return wErr
	}
	_, wErr := os.Stdout.WriteString(seq)
	return wErr
}

// IsTruthyEnv reports whether an environment variable string is truthy.
func IsTruthyEnv(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// IsCtrlYWin32KeyEvent reports whether a Win32 KEY_EVENT_RECORD represents
// physical Ctrl+Y (VK_Y = 0x59) independent of active keyboard layout (Arabic-101),
// while rejecting AltGr (RIGHT_ALT | LEFT_CTRL) and key-up events.
func IsCtrlYWin32KeyEvent(bKeyDown uint32, vk uint16, controlState uint32) bool {
	if bKeyDown == 0 || vk != 0x59 {
		return false
	}
	const (
		rightAltPressed  = 0x0001
		leftAltPressed   = 0x0002
		rightCtrlPressed = 0x0004
		leftCtrlPressed  = 0x0008
	)
	hasCtrl := (controlState & (rightCtrlPressed | leftCtrlPressed)) != 0
	hasAlt := (controlState & (rightAltPressed | leftAltPressed)) != 0
	return hasCtrl && !hasAlt
}
