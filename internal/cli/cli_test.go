package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRun verifies command parsing and execution boundaries.
func TestRun(t *testing.T) {
	// Environment overrides are process-wide, so these subtests are serial.
	t.Run("help_without_mkvmerge", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		t.Setenv("SUBMUX__MKVMERGE", filepath.Join(t.TempDir(), "missing"))
		var stdout, stderr bytes.Buffer
		err := Run(context.Background(), []string{"merge", "--help"}, "test", &stdout, &stderr, emptyEnv)
		require.NoError(t, err)
		assert.Contains(t, stdout.String(), "mkvmerge")
		assert.Empty(t, stderr.String())
	})

	t.Run("missing_default_mkvmerge", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		t.Setenv("SUBMUX__MKVMERGE", "mkvmerge")
		require.NoError(t, os.Unsetenv("SUBMUX__MKVMERGE"))
		root, destination := t.TempDir(), t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "Movie.mkv"), []byte("original"), 0o600))

		var stdout, stderr bytes.Buffer
		err := Run(context.Background(), []string{"merge", root, "--destination", destination}, "test", &stdout, &stderr, emptyEnv)
		require.Error(t, err)
		assert.Contains(t, stderr.String(), "mkvmerge")
		assert.DirExists(t, root)
		assert.NoDirExists(t, filepath.Join(destination, filepath.Base(root)))
		assert.NoDirExists(t, root+".submux-lock")
		assert.Empty(t, stdout.String())
	})

	t.Run("default_mkvmerge_on_path", func(t *testing.T) {
		t.Setenv("PATH", filepath.Dir(fakeMkvmerge(t)))
		t.Setenv("SUBMUX__MKVMERGE", "mkvmerge")
		require.NoError(t, os.Unsetenv("SUBMUX__MKVMERGE"))
		var stdout, stderr bytes.Buffer
		err := Run(context.Background(), []string{"merge", t.TempDir(), "--dry-run"}, "test", &stdout, &stderr, emptyEnv)
		require.NoError(t, err)
		assert.Empty(t, stderr.String())
	})

	t.Run("explicit_mkvmerge_overrides_environment", func(t *testing.T) {
		t.Setenv("SUBMUX__MKVMERGE", filepath.Join(t.TempDir(), "missing"))
		var stdout, stderr bytes.Buffer
		err := Run(context.Background(), []string{"merge", t.TempDir(), "--mkvmerge", fakeMkvmerge(t), "--dry-run"}, "test", &stdout, &stderr, emptyEnv)
		require.NoError(t, err)
		assert.Empty(t, stderr.String())
	})

	t.Run("missing_explicit_mkvmerge", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		err := Run(context.Background(), []string{"merge", t.TempDir(), "--mkvmerge", filepath.Join(t.TempDir(), "missing"), "--dry-run"}, "test", &stdout, &stderr, emptyEnv)
		require.Error(t, err)
		assert.Contains(t, stderr.String(), "mkvmerge")
		assert.Empty(t, stdout.String())
	})

	t.Run("missing_environment_mkvmerge", func(t *testing.T) {
		t.Setenv("SUBMUX__MKVMERGE", filepath.Join(t.TempDir(), "missing"))
		var stdout, stderr bytes.Buffer
		err := Run(context.Background(), []string{"merge", t.TempDir()}, "test", &stdout, &stderr, emptyEnv)
		require.Error(t, err)
		assert.Contains(t, stderr.String(), "mkvmerge")
		assert.Empty(t, stdout.String())
	})

	t.Run("missing_directory_argument", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		err := Run(context.Background(), []string{"merge", "--mkvmerge", fakeMkvmerge(t)}, "test", &stdout, &stderr, emptyEnv)
		require.Error(t, err)
		assert.NotEmpty(t, stderr.String())
	})

	t.Run("unknown_flag", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		err := Run(context.Background(), []string{"merge", t.TempDir(), "--unknown"}, "test", &stdout, &stderr, emptyEnv)
		require.Error(t, err)
		assert.Contains(t, stderr.String(), "unknown")
	})
}

// emptyEnv simulates an ordinary manual invocation.
func emptyEnv(string) string { return "" }

// fakeMkvmerge creates an executable for parse-only tests.
func fakeMkvmerge(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "mkvmerge")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o700))
	return path
}
