package transfer

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCopyTree verifies recursive file copying.
func TestCopyTree(t *testing.T) {
	t.Parallel()
	root, dest := t.TempDir(), t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, "nested"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(root, "nested", "test"), []byte("contents"), 0o640))
	require.NoError(t, copyTree(context.Background(), root, dest))
	b, err := os.ReadFile(filepath.Join(dest, "nested", "test"))
	require.NoError(t, err)
	assert.Equal(t, "contents", string(b))
}

func TestMoveAcrossFilesystems(t *testing.T) {
	t.Parallel()

	t.Run("publishes_copy_then_removes_source", func(t *testing.T) {
		t.Parallel()

		root, parent := t.TempDir(), t.TempDir()
		target := filepath.Join(parent, "release")
		require.NoError(t, os.Mkdir(filepath.Join(root, "nested"), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(root, "nested", "video.mkv"), []byte("video"), 0o640))

		require.NoError(t, moveAcrossFilesystems(context.Background(), root, target))
		assert.NoDirExists(t, root)
		contents, err := os.ReadFile(filepath.Join(target, "nested", "video.mkv"))
		require.NoError(t, err)
		assert.Equal(t, "video", string(contents))
		assert.Empty(t, mustGlob(t, filepath.Join(parent, ".submux-transfer-*")))
	})

	t.Run("cancellation_keeps_source_and_cleans_staging", func(t *testing.T) {
		t.Parallel()

		root, parent := t.TempDir(), t.TempDir()
		target := filepath.Join(parent, "release")
		require.NoError(t, os.WriteFile(filepath.Join(root, "video.mkv"), []byte("video"), 0o600))
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		require.Error(t, moveAcrossFilesystems(ctx, root, target))
		assert.DirExists(t, root)
		_, err := os.Lstat(target)
		assert.True(t, os.IsNotExist(err))
		assert.Empty(t, mustGlob(t, filepath.Join(parent, ".submux-transfer-*")))
	})
}

func mustGlob(t *testing.T, pattern string) []string {
	t.Helper()
	paths, err := filepath.Glob(pattern)
	require.NoError(t, err)
	return paths
}
