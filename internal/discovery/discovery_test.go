package discovery

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestScan verifies discovery and VobSub pairing.
func TestScan(t *testing.T) {
	t.Parallel()

	t.Run("nested_and_vobsub", func(t *testing.T) {
		t.Parallel()

		root := t.TempDir()
		for _, p := range []string{
			"Show.mkv",
			"Subs/Show.idx",
			"Subs/Show.sub",
			"Subs/English.srt",
			"Sample/example.mkv",
		} {
			p = filepath.Join(root, p)
			require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
			require.NoError(t, os.WriteFile(p, []byte("x"), 0o600))
		}
		inv, err := Scan(root)
		require.NoError(t, err)
		assert.Equal(t, []string{"Show.mkv"}, inv.Videos)
		require.Len(t, inv.Subtitles, 2)
		assert.Equal(t, "Subs/Show.sub", inv.Subtitles[0].Companion)
	})

	t.Run("missing_companion", func(t *testing.T) {
		t.Parallel()

		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "a.idx"), nil, 0o600))
		_, err := Scan(root)
		require.Error(t, err)
	})
}
