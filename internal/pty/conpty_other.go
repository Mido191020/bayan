//go:build !windows

package pty

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
)

// RunOptions configures PTY wrapping and BiDi filtering behavior.
type RunOptions struct {
	BidiTransform bool
}

// RunWrappedWithOptions executes cmdArgs directly on non-Windows platforms.
func RunWrappedWithOptions(ctx context.Context, cmdArgs []string, agyDir string, opts RunOptions) (int, error) {
	return RunWithIO(ctx, cmdArgs, agyDir, os.Stdin, os.Stdout, opts.BidiTransform)
}

// RunWithIO runs cmdArgs using the provided streams on non-Windows systems.
func RunWithIO(
	ctx context.Context,
	cmdArgs []string,
	_ string,
	stdin io.Reader,
	stdout io.Writer,
	_ bool,
) (int, error) {
	if len(cmdArgs) == 0 {
		return 1, fmt.Errorf("missing command to run")
	}
	cmd := exec.CommandContext(ctx, cmdArgs[0], cmdArgs[1:]...)
	cmd.Env = WithActiveSentinel(os.Environ())
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = stdout
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode(), nil
		}
		if ctx.Err() != nil {
			return 1, ctx.Err()
		}
		return 1, err
	}
	return 0, nil
}
