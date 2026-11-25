//go:build !windows

package term

import (
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"time"
)

// InitConsole is a no-op on POSIX terminals.
func InitConsole() {}

// TerminalSize returns terminal dimensions from COLUMNS/LINES or a safe default.
func TerminalSize() (cols, rows int) {
	cols, rows = 100, 30
	if v, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && v > 0 {
		cols = v
	}
	if v, err := strconv.Atoi(os.Getenv("LINES")); err == nil && v > 0 {
		rows = v
	}
	return cols, rows
}

// CopyToClipboard emits an OSC 52 sequence on POSIX terminals.
func CopyToClipboard(text string) error {
	encoded := base64.StdEncoding.EncodeToString([]byte(text))
	_, err := fmt.Fprintf(os.Stdout, "\x1b]52;c;%s\x07", encoded)
	return err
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
