package appflags

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestValidateMkvmerge verifies executable availability checks.
func TestValidateMkvmerge(t *testing.T) {
	t.Parallel()
	t.Run("executable", func(t *testing.T) {
		t.Parallel()
		path := filepath.Join(t.TempDir(), "mkvmerge")
		require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o700))
		require.NoError(t, validateMkvmerge(path))
	})
	t.Run("missing", func(t *testing.T) {
		t.Parallel()
		require.Error(t, validateMkvmerge(filepath.Join(t.TempDir(), "missing")))
	})
	t.Run("not_executable", func(t *testing.T) {
		t.Parallel()
		path := filepath.Join(t.TempDir(), "mkvmerge")
		require.NoError(t, os.WriteFile(path, nil, 0o600))
		require.Error(t, validateMkvmerge(path))
	})
	t.Run("directory", func(t *testing.T) {
		t.Parallel()
		require.Error(t, validateMkvmerge(t.TempDir()))
	})
}
