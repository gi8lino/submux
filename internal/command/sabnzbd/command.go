// Package sabnzbd handles SABnzbd post-processing jobs.
package sabnzbd

import (
	"context"
	"io"

	"github.com/containeroo/tinyflags"
	"github.com/gi8lino/submux/internal/command/appflags"
)

// Register adds the SABnzbd processing command and its flags.
func Register(root *tinyflags.Command, stdout io.Writer, getEnv func(string) string) {
	command := root.Command("sabnzbd", "Process a completed release using SABnzbd job environment variables")
	command.NoPositional()
	flags := appflags.Register(command)

	command.RunFunc(func(ctx context.Context) error {
		return run(ctx, LoadJob(getEnv), flags.Process, flags.Logger(stdout))
	})
}
