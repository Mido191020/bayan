//go:build !windows

package pty

import (
	"errors"
	"os"
	"os/signal"
	"syscall"
	"unsafe"
)

// Winsize mirrors struct winsize for TIOCSWINSZ.
type Winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

// SetWinsize issues TIOCSWINSZ on the given PTY file descriptor.
func SetWinsize(f *os.File, cols, rows uint16) error {
	if f == nil {
		return errors.New("nil pty file")
	}
	ws := Winsize{Row: rows, Col: cols}
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		f.Fd(),
		uintptr(syscall.TIOCSWINSZ),
		uintptr(unsafe.Pointer(&ws)),
	)
	if errno != 0 {
		return errno
	}
	return nil
}

// WatchSIGWINCH subscribes to SIGWINCH and invokes onResize until stop is closed.
func WatchSIGWINCH(stop <-chan struct{}, onResize func()) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGWINCH)
	go func() {
		defer signal.Stop(ch)
		for {
			select {
			case <-stop:
				return
			case <-ch:
				if onResize != nil {
					onResize()
				}
			}
		}
	}()
}
