//go:build !windows

package pty

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
)

// RunOptions configures PTY wrapping and BiDi filtering behavior.
type RunOptions struct {
	BidiTransform bool
}

// RunWrapped executes cmdArgs directly on non-Windows platforms.
func RunWrapped(ctx context.Context, cmdArgs []string, agyDir string) (int, error) {
	return RunWithIO(ctx, cmdArgs, agyDir, os.Stdin, os.Stdout, false)
}

// RunWrappedWithOptions executes cmdArgs directly on non-Windows platforms.
func RunWrappedWithOptions(ctx context.Context, cmdArgs []string, agyDir string, _ RunOptions) (int, error) {
	return RunWithIO(ctx, cmdArgs, agyDir, os.Stdin, os.Stdout, false)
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
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode(), nil
		}
		return 1, err
	}
	return 0, nil
}
