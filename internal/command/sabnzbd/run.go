package sabnzbd

import (
	"context"
	"log/slog"

	"github.com/gi8lino/submux/internal/mux"
	"github.com/gi8lino/submux/internal/process"
)

// run skips unsuccessful jobs and processes completed releases.
func run(ctx context.Context, job Job, cfg process.Config, log *slog.Logger) error {
	if !job.Successful() {
		log.Info("SABnzbd processing not successful; skipping", "status", job.Status, "state", job.State, "message", job.FailureMessage)
		return nil
	}
	if err := job.Validate(); err != nil {
		log.Error("invalid SABnzbd job", "error", err)
		return err
	}

	if err := process.Process(ctx, job.Directory, cfg, log, mux.Run); err != nil {
		log.Error("SABnzbd processing failed", "error", err)
		return err
	}

	return nil
}
