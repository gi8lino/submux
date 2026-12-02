package mux

import (
	"context"
	"errors"
	"os"
	"os/exec"
)

// Run executes mkvmerge directly and streams its output to SABnzbd.
func Run(ctx context.Context, executable string, args []string) (int, error) {
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	err := cmd.Run()

	if ctx.Err() != nil {
		return -1, ctx.Err()
	}

	if err == nil {
		return 0, nil
	}

	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return exit.ExitCode(), nil
	}

	return -1, err
}
