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
