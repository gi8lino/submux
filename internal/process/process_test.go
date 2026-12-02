package process

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/gi8lino/submux/internal/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// put creates a test file inside the release.
func put(t *testing.T, root, name string) {
	t.Helper()
	path := filepath.Join(root, name)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte("original"), 0o600))
}

// exists checks whether a test path exists.
func exists(t *testing.T, path string, want bool) {
	t.Helper()
	_, err := os.Stat(path)
	if want {
		require.NoError(t, err, path)
		return
	}
	require.True(t, os.IsNotExist(err), path)
}

// TestProcess verifies release processing and failure safety.
func TestProcess(t *testing.T) {
	t.Parallel()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	ctx := context.Background()
	t.Run("season_without_subtitles", func(t *testing.T) {
		t.Parallel()

		root, dest := t.TempDir(), t.TempDir()
		put(t, root, "S03E01.mkv")
		put(t, root, "S03E02.mkv")
		err := Process(
			ctx,
			root,
			Config{Destination: dest},
			log,
			func(context.Context, string, []string) (int, error) { return -1, errors.New("must not run") },
		)
		require.NoError(t, err)
		exists(t, filepath.Join(dest, filepath.Base(root), "S03E02.mkv"), true)
		exists(t, root, false)
	})

	t.Run("successful_merge", func(t *testing.T) {
		t.Parallel()

		root := t.TempDir()
		put(t, root, "S03E01.mp4")
		put(t, root, "Subs/S03E01/German.srt")
		cfg := Config{
			RemoveSubtitles: true,
			RemoveEmptyDirs: true,
			Mux:             mux.Options{DetectLanguage: true},
		}
		err := Process(ctx, root, cfg, log, func(_ context.Context, _ string, args []string) (int, error) {
			return 0, os.WriteFile(args[1], []byte("muxed"), 0o600)
		})
		require.NoError(t, err)
		exists(t, filepath.Join(root, "S03E01.mkv"), true)
		exists(t, filepath.Join(root, "S03E01.mp4"), false)
		exists(t, filepath.Join(root, "Subs"), false)
	})

	t.Run("mux_failure_preserves_original", func(t *testing.T) {
		t.Parallel()

		root, dest := t.TempDir(), t.TempDir()
		put(t, root, "Movie.mkv")
		put(t, root, "Movie.srt")
		err := Process(
			ctx,
			root,
			Config{
				Destination:     dest,
				RemoveSubtitles: true,
			},
			log,
			func(_ context.Context, _ string, args []string) (int, error) {
				return 2, os.WriteFile(args[1], []byte("broken"), 0o600)
			},
		)
		require.Error(t, err)
		b, e := os.ReadFile(filepath.Join(root, "Movie.mkv"))
		require.NoError(t, e)
		assert.Equal(t, "original", string(b))
		exists(t, filepath.Join(root, "Movie.srt"), true)
		exists(t, filepath.Join(dest, filepath.Base(root)), false)
	})

	t.Run("dry_run", func(t *testing.T) {
		t.Parallel()

		root := t.TempDir()
		put(t, root, "Movie.mkv")
		put(t, root, "Movie.srt")
		err := Process(
			ctx,
			root,
			Config{
				DryRun:          true,
				RemoveSubtitles: true,
			},
			log,
			func(context.Context, string, []string) (int, error) { return -1, errors.New("must not run") },
		)
		require.NoError(t, err)
		exists(t, filepath.Join(root, "Movie.srt"), true)
	})

	t.Run("destination_exists", func(t *testing.T) {
		t.Parallel()

		root, dest := t.TempDir(), t.TempDir()
		put(t, root, "Movie.mkv")
		put(t, root, "Movie.srt")
		require.NoError(t, os.Mkdir(filepath.Join(dest, filepath.Base(root)), 0o755))
		require.Error(t, Process(ctx, root, Config{Destination: dest}, log, nil))
		exists(t, filepath.Join(root, "Movie.srt"), true)
	})
}
