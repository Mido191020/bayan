//go:build !windows

package term

import "testing"

func TestTerminalSize_NonWindows_EnvAndDefaults(t *testing.T) {
	InitConsole()

	t.Setenv("COLUMNS", "")
	t.Setenv("LINES", "")
	cols, rows := TerminalSize()
	if cols != 100 || rows != 30 {
		t.Fatalf("default TerminalSize() = (%d, %d), want (100, 30)", cols, rows)
	}

	t.Setenv("COLUMNS", "132")
	t.Setenv("LINES", "45")
	cols, rows = TerminalSize()
	if cols != 132 || rows != 45 {
		t.Fatalf("env TerminalSize() = (%d, %d), want (132, 45)", cols, rows)
	}

	t.Setenv("COLUMNS", "-5")
	t.Setenv("LINES", "abc")
	cols, rows = TerminalSize()
	if cols != 100 || rows != 30 {
		t.Fatalf("invalid env TerminalSize() = (%d, %d), want fallback (100, 30)", cols, rows)
	}
}

func TestReader_NonWindows_Stub(t *testing.T) {
	rd, err := OpenReader()
	if err != nil {
		t.Fatalf("OpenReader() failed: %v", err)
	}
	defer rd.Close()

	ev, ok := rd.PollEvent(1)
	if ok || ev != (Event{}) {
		t.Fatalf("PollEvent(1) = (%+v, %v), want (zero, false)", ev, ok)
	}
}
