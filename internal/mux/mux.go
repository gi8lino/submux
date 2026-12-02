// Package mux wraps mkvmerge and replaces videos only after successful muxing.
package mux

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gi8lino/submux/internal/matching"
)

// Runner executes a mux command and returns its exit status.
type Runner func(context.Context, string, []string) (int, error)

// Output returns the final Matroska filename for a video.
func Output(video string) string {
	ext := filepath.Ext(video)
	if strings.EqualFold(ext, ".mkv") {
		return video
	}
	return strings.TrimSuffix(video, ext) + ".mkv"
}

// Preflight rejects conflicting output files before any job is modified.
func Preflight(root string, jobs []matching.Job) error {
	seen := make(map[string]bool)
	for _, job := range jobs {
		if len(job.Subtitles) == 0 {
			continue
		}

		output := Output(job.Video)
		key := strings.ToLower(output)
		if seen[key] {
			return fmt.Errorf("duplicate output: %s", output)
		}

		seen[key] = true
		if err := checkOutput(job.Video, output, root); err != nil {
			return err
		}
	}

	return nil
}

// checkOutput rejects a conflicting output path.
func checkOutput(video, output, root string) error {
	if output == video {
		return nil
	}

	if _, err := os.Lstat(filepath.Join(root, output)); !os.IsNotExist(err) {
		return fmt.Errorf("output unavailable: %s (stat: %v)", output, err)
	}

	return nil
}

// Merge stages output next to the original. A transaction marker is retained
// on post-commit failure, preventing a retry from duplicating tracks.
func Merge(
	ctx context.Context,
	root, executable string,
	job matching.Job,
	opts Options,
	remove bool,
	run Runner,
) error {
	if len(job.Subtitles) == 0 {
		return nil
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	video := filepath.Join(root, job.Video)
	final := filepath.Join(root, Output(job.Video))
	info, err := os.Stat(video)
	if err != nil {
		return err
	}

	stage, err := os.MkdirTemp(filepath.Dir(video), ".submux-mux-")
	if err != nil {
		return err
	}

	// Once commit starts, retain the stage on failure for manual recovery.
	committing := false
	defer func() {
		if !committing {
			_ = os.RemoveAll(stage)
		}
	}()

	output := filepath.Join(stage, "output.mkv")
	args := Args(root, output, job.Video, job.Subtitles, opts)
	if err := runMux(ctx, executable, args, job.Video, opts.AllowWarnings, run); err != nil {
		return err
	}

	if err := prepareOutput(output, info.Mode()); err != nil {
		return err
	}

	if err := writeTransaction(stage, video, final); err != nil {
		return err
	}

	committing = true
	if err := replaceVideo(root, job.Video, Output(job.Video), output); err != nil {
		return err
	}

	if !remove {
		return os.RemoveAll(stage)
	}

	if err := removeSubtitles(root, job.Subtitles); err != nil {
		return err
	}
	return os.RemoveAll(stage)
}

// runMux runs mkvmerge and validates its exit status.
func runMux(ctx context.Context, executable string, args []string, video string, allowWarnings bool, run Runner) error {
	code, err := run(ctx, executable, args)
	if err != nil {
		return fmt.Errorf("mkvmerge: %w", err)
	}

	if !successfulExit(code, allowWarnings) {
		return fmt.Errorf("mkvmerge exit %d for %s", code, video)
	}

	return ctx.Err()
}

// successfulExit reports whether the mux exit status is acceptable.
func successfulExit(code int, allowWarnings bool) bool {
	return code == 0 || (code == 1 && allowWarnings)
}
