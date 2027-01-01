// Package merge exposes manual release processing.
package merge

import (
	"context"
	"io"

	"github.com/containeroo/tinyflags"
	"github.com/gi8lino/submux/internal/command/appflags"
)

// Register adds the manual merge command and its flags.
func Register(root *tinyflags.Command, stdout io.Writer) {
	command := root.Command("merge", "Merge external subtitles into videos in a release directory")
	command.ExactPositional(1)
	flags := appflags.Register(command)

	command.RunFunc(func(ctx context.Context) error {
		return run(ctx, command.Args()[0], flags.Process, flags.Logger(stdout))
	})
}
