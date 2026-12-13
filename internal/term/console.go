package term

import "os"

// KeyAction identifies high-level keyboard/terminal events consumed by the TUI.
type KeyAction int

const (
	KeyNone KeyAction = iota
	KeyQuit
	KeyUp
	KeyDown
	KeyPageUp
	KeyPageDown
	KeyHome
	KeyEnd
	KeyEnter
	KeyEscape
	KeyChar
	KeyResize
	KeyCtrlY
)

// Event represents a normalized keyboard or resize event.
type Event struct {
	Action KeyAction
	Rune   rune
	Cols   int
	Rows   int
}

// IsStdinPiped reports whether stdin is receiving piped or redirected input.
func IsStdinPiped() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) == 0
}
