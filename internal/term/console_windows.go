//go:build windows

package term

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")

	procSetConsoleCP                 = kernel32.NewProc("SetConsoleCP")
	procSetConsoleOutputCP           = kernel32.NewProc("SetConsoleOutputCP")
	procGetStdHandle                 = kernel32.NewProc("GetStdHandle")
	procGetConsoleMode               = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode               = kernel32.NewProc("SetConsoleMode")
	procGetConsoleScreenBufferInfo   = kernel32.NewProc("GetConsoleScreenBufferInfo")
	procWaitForSingleObject          = kernel32.NewProc("WaitForSingleObject")
	procGetNumberOfConsoleInputEvts  = kernel32.NewProc("GetNumberOfConsoleInputEvents")
	procReadConsoleInputW            = kernel32.NewProc("ReadConsoleInputW")
	procGlobalAlloc                  = kernel32.NewProc("GlobalAlloc")
	procGlobalFree                   = kernel32.NewProc("GlobalFree")
	procGlobalLock                   = kernel32.NewProc("GlobalLock")
	procGlobalUnlock                 = kernel32.NewProc("GlobalUnlock")
	procRtlMoveMemory                = kernel32.NewProc("RtlMoveMemory")

	procOpenClipboard    = user32.NewProc("OpenClipboard")
	procCloseClipboard   = user32.NewProc("CloseClipboard")
	procEmptyClipboard   = user32.NewProc("EmptyClipboard")
	procSetClipboardData = user32.NewProc("SetClipboardData")
)

const (
	stdInputHandle  = ^uintptr(9)  // -10
	stdOutputHandle = ^uintptr(10) // -11

	enableVirtualTerminalProcessing = 0x0004
	enableWindowInput               = 0x0008
	enableExtendedFlags             = 0x0080

	gmemMoveable  = 0x0002
	cfUnicodeText = 13

	keyEventType              = 0x0001
	windowBufferSizeEventType = 0x0004
)

type coord struct {
	X int16
	Y int16
}

type smallRect struct {
	Left   int16
	Top    int16
	Right  int16
	Bottom int16
}

type consoleScreenBufferInfo struct {
	Size              coord
	CursorPosition    coord
	Attributes        uint16
	Window            smallRect
	MaximumWindowSize coord
}

type inputRecord struct {
	EventType uint16
	_         uint16
	Event     [16]byte
}

// InitConsole switches PowerShell / Windows Console code pages to UTF-8 (65001)
// and enables ANSI Virtual Terminal processing.
func InitConsole() {
	_, _, _ = procSetConsoleCP.Call(65001)
	_, _, _ = procSetConsoleOutputCP.Call(65001)

	hOut, _, _ := procGetStdHandle.Call(stdOutputHandle)
	if hOut != 0 && hOut != uintptr(syscall.InvalidHandle) {
		var mode uint32
		r, _, _ := procGetConsoleMode.Call(hOut, uintptr(unsafe.Pointer(&mode)))
		if r != 0 {
			_, _, _ = procSetConsoleMode.Call(hOut, uintptr(mode|enableVirtualTerminalProcessing))
		}
	}
}

// TerminalSize returns the active Windows Terminal / PowerShell viewport dimensions.
// It falls back to CONOUT$ when stdout is redirected or piped.
func TerminalSize() (cols, rows int) {
	if hOut, _, _ := procGetStdHandle.Call(stdOutputHandle); hOut != 0 && hOut != uintptr(syscall.InvalidHandle) {
		if c, r, ok := queryScreenBuffer(hOut); ok {
			return c, r
		}
	}
	if f, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
		defer f.Close()
		if c, r, ok := queryScreenBuffer(f.Fd()); ok {
			return c, r
		}
	}
	return 100, 30
}

func queryScreenBuffer(handle uintptr) (cols, rows int, ok bool) {
	var info consoleScreenBufferInfo
	r, _, _ := procGetConsoleScreenBufferInfo.Call(handle, uintptr(unsafe.Pointer(&info)))
	if r == 0 {
		return 0, 0, false
	}
	c := int(info.Window.Right-info.Window.Left) + 1
	rows = int(info.Window.Bottom-info.Window.Top) + 1
	if c <= 0 || rows <= 0 {
		return 0, 0, false
	}
	return c, rows, true
}

// CopyToClipboard writes clean logical UTF-16 text to the Windows Clipboard.
func CopyToClipboard(text string) error {
	normalized := strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n")
	utf16Slice, err := syscall.UTF16FromString(normalized)
	if err != nil {
		return fmt.Errorf("utf16 encode: %w", err)
	}
	byteLen := uintptr(len(utf16Slice) * 2)

	hMem, _, allocErr := procGlobalAlloc.Call(gmemMoveable, byteLen)
	if hMem == 0 {
		return fmt.Errorf("GlobalAlloc: %w", allocErr)
	}

	ptr, _, lockErr := procGlobalLock.Call(hMem)
	if ptr == 0 {
		_, _, _ = procGlobalFree.Call(hMem)
		return fmt.Errorf("GlobalLock: %w", lockErr)
	}
	_, _, _ = procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&utf16Slice[0])), byteLen)
	_, _, _ = procGlobalUnlock.Call(hMem)

	var opened bool
	var openErr error
	for attempt := 0; attempt < 5; attempt++ {
		r, _, err := procOpenClipboard.Call(0)
		if r != 0 {
			opened = true
			break
		}
		openErr = err
		time.Sleep(15 * time.Millisecond)
	}
	if !opened {
		_, _, _ = procGlobalFree.Call(hMem)
		return fmt.Errorf("OpenClipboard: %w", openErr)
	}
	defer procCloseClipboard.Call()

	_, _, _ = procEmptyClipboard.Call()
	r, _, setErr := procSetClipboardData.Call(cfUnicodeText, hMem)
	if r == 0 {
		_, _, _ = procGlobalFree.Call(hMem)
		return fmt.Errorf("SetClipboardData: %w", setErr)
	}
	// Ownership of hMem transfers to Windows once SetClipboardData succeeds.
	return nil
}

// Reader reads non-blocking keyboard and resize events from the Windows Console.
type Reader struct {
	file     *os.File
	handle   uintptr
	origMode uint32
	hasMode  bool
}

// OpenReader configures CONIN$ for raw key + resize event capture.
func OpenReader() (*Reader, error) {
	f, err := os.OpenFile("CONIN$", os.O_RDWR, 0)
	var h uintptr
	if err == nil {
		h = f.Fd()
	} else {
		h, _, _ = procGetStdHandle.Call(stdInputHandle)
		if h == 0 || h == uintptr(syscall.InvalidHandle) {
			return nil, fmt.Errorf("open CONIN$: %w", err)
		}
	}

	rd := &Reader{file: f, handle: h}
	var mode uint32
	if r, _, _ := procGetConsoleMode.Call(h, uintptr(unsafe.Pointer(&mode))); r != 0 {
		rd.origMode = mode
		rd.hasMode = true
		newMode := uint32(enableWindowInput | enableExtendedFlags)
		_, _, _ = procSetConsoleMode.Call(h, uintptr(newMode))
	}
	return rd, nil
}

// Close restores the original console input mode.
func (rd *Reader) Close() {
	if rd == nil {
		return
	}
	if rd.hasMode {
		_, _, _ = procSetConsoleMode.Call(rd.handle, uintptr(rd.origMode))
	}
	if rd.file != nil {
		_ = rd.file.Close()
	}
}

// PollEvent waits up to timeoutMs for a console keyboard or window resize event.
func (rd *Reader) PollEvent(timeoutMs uint32) (Event, bool) {
	if rd == nil {
		return Event{}, false
	}
	waitRes, _, _ := procWaitForSingleObject.Call(rd.handle, uintptr(timeoutMs))
	if waitRes != 0 {
		return Event{}, false
	}

	var avail uint32
	r, _, _ := procGetNumberOfConsoleInputEvts.Call(rd.handle, uintptr(unsafe.Pointer(&avail)))
	if r == 0 || avail == 0 {
		return Event{}, false
	}

	var rec inputRecord
	var read uint32
	r, _, _ = procReadConsoleInputW.Call(
		rd.handle,
		uintptr(unsafe.Pointer(&rec)),
		1,
		uintptr(unsafe.Pointer(&read)),
	)
	if r == 0 || read == 0 {
		return Event{}, false
	}

	switch rec.EventType {
	case windowBufferSizeEventType:
		cols, rows := TerminalSize()
		return Event{Action: KeyResize, Cols: cols, Rows: rows}, true

	case keyEventType:
		bKeyDown := binary.LittleEndian.Uint32(rec.Event[0:4])
		if bKeyDown == 0 {
			return Event{}, false
		}
		vk := binary.LittleEndian.Uint16(rec.Event[6:8])
		uc := rune(binary.LittleEndian.Uint16(rec.Event[10:12]))

		if uc == 3 { // Ctrl+C
			return Event{Action: KeyQuit}, true
		}
		switch vk {
		case 0x1B: // VK_ESCAPE
			return Event{Action: KeyEscape}, true
		case 0x0D: // VK_RETURN
			return Event{Action: KeyEnter}, true
		case 0x26: // VK_UP
			return Event{Action: KeyUp}, true
		case 0x28: // VK_DOWN
			return Event{Action: KeyDown}, true
		case 0x21: // VK_PRIOR (PageUp)
			return Event{Action: KeyPageUp}, true
		case 0x22: // VK_NEXT (PageDown)
			return Event{Action: KeyPageDown}, true
		case 0x24: // VK_HOME
			return Event{Action: KeyHome}, true
		case 0x23: // VK_END
			return Event{Action: KeyEnd}, true
		}
		if uc >= 32 {
			return Event{Action: KeyChar, Rune: uc}, true
		}
	}
	return Event{}, false
}
