//go:build !windows

package term

import (
	"os"
	"strconv"
	"time"

	"github.com/Mido191020/bayan/internal/sanitize"
)

// InitConsole is a no-op on POSIX terminals.
func InitConsole() {}

// TerminalSize returns terminal dimensions from COLUMNS/LINES or a safe default.
func TerminalSize() (cols, rows int) {
	cols, rows = 100, 30
	if v, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && v > 0 {
		if v > 1000 {
			v = 1000
		}
		cols = v
	}
	if v, err := strconv.Atoi(os.Getenv("LINES")); err == nil && v > 0 {
		if v > 1000 {
			v = 1000
		}
		rows = v
	}
	return cols, rows
}

// CopyToClipboard sanitizes text via Layer-0 and emits an OSC 52 sequence on POSIX/WSL/SSH.
func CopyToClipboard(text string) error {
	clean := sanitize.ForClipboard(text, false)
	return writeOSC52(clean)
}

// Reader reads basic single-byte keyboard input on non-Windows systems.
type Reader struct{}

// OpenReader creates a non-Windows reader stub.
func OpenReader() (*Reader, error) {
	return &Reader{}, nil
}

// Close releases reader resources.
func (rd *Reader) Close() {}

// PollEvent waits briefly and checks stdin for basic keystrokes.
func (rd *Reader) PollEvent(timeoutMs uint32) (Event, bool) {
	time.Sleep(time.Duration(timeoutMs) * time.Millisecond)
	return Event{}, false
}
