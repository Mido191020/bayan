package pty

import (
	"context"
	"io"
)

// ActiveEnvSentinel is set in child process environments to prevent
// double-shaping when bayan is nested (e.g. Windows Terminal -> bayan -> WSL2 -> bayan).
const ActiveEnvSentinel = "BAYAN_ACTIVE"

// Config configures a cross-platform PTY backend.
type Config struct {
	Command string
	Args    []string
	Env     []string
	Cols    uint16
	Rows    uint16
}

// Backend is the cross-platform PTY interface implemented by Windows ConPTY
// and Unix/WSL2 PTY.
type Backend interface {
	io.ReadWriteCloser
	Resize(cols, rows uint16) error
	Wait(ctx context.Context) (exitCode int, err error)
}
