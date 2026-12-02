package mux

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/gi8lino/submux/internal/discovery"
	"github.com/gi8lino/submux/internal/matching"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestArgs verifies mkvmerge argument generation.
func TestArgs(t *testing.T) {
	t.Parallel()

	t.Run("language_forced_sdh", func(t *testing.T) {
		t.Parallel()

		args := Args("/job", "/tmp/output.mkv", "Show.German.mkv", []discovery.Subtitle{{Path: "Show.German.en.forced.sdh.srt"}}, Options{DetectLanguage: true, DetectForced: true, DetectSDH: true})
		want := []string{"-o", "/tmp/output.mkv", "/job/Show.German.mkv", "--language", "0:eng", "--default-track-flag", "0:no", "--forced-display-flag", "0:yes", "--hearing-impaired-flag", "0:yes", "/job/Show.German.en.forced.sdh.srt"}
		assert.Equal(t, want, args)
	})

	t.Run("vobsub", func(t *testing.T) {
		t.Parallel()

		args := Args("/job", "/out", "Movie.mkv", []discovery.Subtitle{{Path: "Movie.de.idx", Companion: "Movie.de.sub"}}, Options{DetectLanguage: true})
		assert.NotContains(t, args, "--language")
		assert.NotContains(t, args, "/job/Movie.de.sub")
	})
}

// TestRun verifies child process exit handling.
func TestRun(t *testing.T) {
	t.Parallel()

	t.Run("exit_status", func(t *testing.T) {
		t.Parallel()

		path := filepath.Join(t.TempDir(), "fake mux")
		require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n[ \"$1\" = 'a b; c' ] || exit 2\nexit 1\n"), 0o700))
		code, err := Run(context.Background(), path, []string{"a b; c"})
		require.NoError(t, err)
		assert.Equal(t, 1, code)
	})

	t.Run("not_found", func(t *testing.T) {
		t.Parallel()

		_, err := Run(context.Background(), filepath.Join(t.TempDir(), "missing"), nil)
		require.Error(t, err)
	})
}

func TestMergeRetainsRecoveryMarkerAfterCleanupFailure(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	videoPath := filepath.Join(root, "Movie.mkv")
	subtitlePath := filepath.Join(root, "Movie.srt")
	require.NoError(t, os.WriteFile(videoPath, []byte("original"), 0o600))
	require.NoError(t, os.WriteFile(subtitlePath, []byte("subtitle"), 0o600))

	err := Merge(
		context.Background(),
		root,
		"mkvmerge",
		matching.Job{Video: "Movie.mkv", Subtitles: []discovery.Subtitle{{Path: "Movie.srt"}}},
		Options{},
		true,
		func(_ context.Context, _ string, args []string) (int, error) {
			if err := os.WriteFile(args[1], []byte("muxed"), 0o600); err != nil {
				return -1, err
			}
			if err := os.Remove(subtitlePath); err != nil {
				return -1, err
			}
			if err := os.Mkdir(subtitlePath, 0o700); err != nil {
				return -1, err
			}
			return 0, os.WriteFile(filepath.Join(subtitlePath, "keep"), []byte("keep"), 0o600)
		},
	)
	require.Error(t, err)

	contents, readErr := os.ReadFile(videoPath)
	require.NoError(t, readErr)
	assert.Equal(t, "muxed", string(contents))
	stages, globErr := filepath.Glob(filepath.Join(root, ".submux-mux-*"))
	require.NoError(t, globErr)
	require.Len(t, stages, 1)
	assert.FileExists(t, filepath.Join(stages[0], "transaction"))
	_, scanErr := discovery.Scan(root)
	assert.ErrorContains(t, scanErr, "unfinished submux transaction")
}

// TestDetectMetadata verifies subtitle metadata detection.
func TestDetectMetadata(t *testing.T) {
	t.Parallel()

	t.Run("audio_language_ignored", func(t *testing.T) {
		t.Parallel()

		got := detectMetadata("Show.German.mkv", "Show.German.en.forced.srt")
		assert.Equal(t, metadata{language: "eng", forced: true}, got)
	})

	t.Run("conflicting_languages", func(t *testing.T) {
		t.Parallel()

		got := detectMetadata("Show.mkv", "Show.de.en.de.srt")
		assert.Equal(t, "und", got.language)
	})

	t.Run("nested_generic_subtitle", func(t *testing.T) {
		t.Parallel()

		got := detectMetadata("Show.S03E01.mkv", "Subs/S03E01/German.sdh.srt")
		assert.Equal(t, metadata{language: "deu", sdh: true}, got)
	})
}
