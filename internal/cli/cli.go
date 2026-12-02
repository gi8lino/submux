// Package cli defines the command tree and dispatches individual commands.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/containeroo/tinyflags"
	"github.com/gi8lino/submux/internal/command/merge"
	"github.com/gi8lino/submux/internal/command/sabnzbd"
)

// Run parses and executes one submux command.
func Run(parent context.Context, args []string, version string, stdout, stderr io.Writer, getEnv func(string) string) error {
	root := tinyflags.NewCommand("submux", tinyflags.ContinueOnError).RequireCommand()
	root.Version(version)
	root.EnvPrefix("SUBMUX_")
	root.HideEnvs()
	root.Note("\nFlags can also be set using SUBMUX__<FLAG_NAME> environment variables; for example SUBMUX__DESTINATION.")

	merge.Register(root, stdout)
	sabnzbd.Register(root, stdout, getEnv)

	runner, err := root.ParseRunner(sabnzbd.NormalizeArgs(args, getEnv))
	if err != nil {
		switch {
		case tinyflags.IsHelpRequested(err), tinyflags.IsVersionRequested(err):
			_, _ = fmt.Fprint(stdout, err.Error())
			return nil
		case tinyflags.IsCommandRequired(err):
			help, _ := tinyflags.HelpText(err)
			_, _ = fmt.Fprint(stderr, help)
			return err
		default:
			_, _ = fmt.Fprintln(stderr, err)
			return err
		}
	}

	parent, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer stop()

	return runner.Run(parent)
}
