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
	if cols == 0 || rows == 0 {
		return errors.New("invalid zero winsize")
	}
	conn, err := f.SyscallConn()
	if err != nil {
		return err
	}
	ws := Winsize{Row: rows, Col: cols}
	var ioctlErr error
	if cErr := conn.Control(func(fd uintptr) {
		_, _, errno := syscall.Syscall(
			syscall.SYS_IOCTL,
			fd,
			uintptr(syscall.TIOCSWINSZ),
			uintptr(unsafe.Pointer(&ws)),
		)
		if errno != 0 {
			ioctlErr = errno
		}
	}); cErr != nil {
		return cErr
	}
	return ioctlErr
}

// WatchSIGWINCH subscribes to SIGWINCH and invokes onResize until stop is closed.
func WatchSIGWINCH(stop <-chan struct{}, onResize func()) {
	if stop == nil || onResize == nil {
		return
	}
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGWINCH)
	go func() {
		defer signal.Stop(ch)
		for {
			select {
			case <-stop:
				return
			case <-ch:
				select {
				case <-stop:
					return
				default:
					onResize()
				}
			}
		}
	}()
}
