package merge

import (
	"context"
	"log/slog"

	"github.com/gi8lino/submux/internal/mux"
	"github.com/gi8lino/submux/internal/process"
)

// run processes a manually selected release and reports failures to the logger.
func run(ctx context.Context, directory string, cfg process.Config, log *slog.Logger) error {
	if err := process.Process(ctx, directory, cfg, log, mux.Run); err != nil {
		log.Error("merge failed", "error", err)
		return err
	}

	return nil
}
