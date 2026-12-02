// Package process coordinates discovery, planning, muxing and transfer.
package process

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/gi8lino/submux/internal/discovery"
	"github.com/gi8lino/submux/internal/matching"
	"github.com/gi8lino/submux/internal/mux"
	"github.com/gi8lino/submux/internal/transfer"
)

// Process executes a release plan sequentially, stopping on the first failure.
func Process(ctx context.Context, root string, cfg Config, log *slog.Logger, run mux.Runner) error {
	root, err := resolveJobDir(root)
	if err != nil {
		return err
	}

	if !cfg.DryRun {
		// Keep the lock outside the release tree so it is not moved with the job.
		lock := root + ".submux-lock"
		if err := os.Mkdir(lock, 0o700); err != nil {
			return fmt.Errorf("lock job: %w", err)
		}
		defer os.Remove(lock) //nolint:errcheck
	}

	inv, err := discovery.Scan(root)
	if err != nil {
		return err
	}
	if len(inv.Videos) == 0 {
		log.Info("no videos found; skipping")
		return nil
	}

	target, err := transfer.Target(root, cfg.Destination)
	if err != nil {
		return err
	}

	plan := matching.Build(inv)
	log.Info("discovered release",
		"videos", len(inv.Videos),
		"subtitles", len(inv.Subtitles),
		"unmatched", len(plan.Unmatched),
	)

	if err := validatePlan(root, plan, cfg, log); err != nil {
		return err
	}

	logPlan(plan, target, log)
	if cfg.DryRun {
		return nil
	}

	if err := executePlan(ctx, root, plan, cfg, log, run); err != nil {
		return err
	}

	if err := transfer.Move(ctx, root, target); err != nil {
		return fmt.Errorf("move release: %w", err)
	}

	log.Info("finished processing release")

	return nil
}

// validatePlan checks unmatched subtitles and output collisions before mutation.
func validatePlan(root string, plan matching.Plan, cfg Config, log *slog.Logger) error {
	for _, sub := range plan.Unmatched {
		log.Warn("preserving unmatched subtitle",
			"path", sub.Path,
		)
	}

	if cfg.FailOnUnmatched && len(plan.Unmatched) > 0 {
		return fmt.Errorf("%d unmatched subtitles", len(plan.Unmatched))
	}

	return mux.Preflight(root, plan.Jobs)
}

// logPlan logs subtitle assignments, unchanged videos, and the planned destination.
func logPlan(plan matching.Plan, target string, log *slog.Logger) {
	for _, job := range plan.Jobs {
		if len(job.Subtitles) == 0 {
			log.Info("no subtitles; leaving video unchanged",
				"video", job.Video,
			)
			continue
		}

		for _, sub := range job.Subtitles {
			log.Info("planned subtitle",
				"video", job.Video,
				"subtitle", sub.Path,
			)
		}
	}

	if target != "" {
		log.Info("planned move",
			"destination", target,
		)
	}
}

// executePlan remuxes each matched video in order.
func executePlan(
	ctx context.Context,
	root string,
	plan matching.Plan,
	cfg Config,
	log *slog.Logger,
	run mux.Runner,
) error {
	for _, job := range plan.Jobs {
		if err := ctx.Err(); err != nil {
			return err
		}

		if len(job.Subtitles) == 0 {
			continue
		}

		log.Info("merging subtitles",
			"video", job.Video,
			"count", len(job.Subtitles),
		)

		if err := mux.Merge(ctx, root, cfg.Mkvmerge, job, cfg.Mux, cfg.RemoveSubtitles, run); err != nil {
			return fmt.Errorf("merge %s: %w", job.Video, err)
		}

		if cfg.RemoveSubtitles && cfg.RemoveEmptyDirs {
			pruneSubtitleDirs(root, job)
		}
	}

	return nil
}
