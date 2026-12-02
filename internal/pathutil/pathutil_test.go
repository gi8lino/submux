package pathutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestTokens verifies filename tokenization.
func TestTokens(t *testing.T) {
	t.Parallel()

	t.Run("release_name", func(t *testing.T) {
		t.Parallel()

		got := Tokens("Subs/SHOW.S03E01_DE-forced.srt")
		want := []string{"subs", "show", "s03e01", "de", "forced", "srt"}
		assert.Equal(t, want, got)
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		assert.Empty(t, Tokens("._-"))
	})
}

// TestWithin verifies lexical path containment.
func TestWithin(t *testing.T) {
	t.Parallel()

	t.Run("child", func(t *testing.T) {
		t.Parallel()

		assert.True(t, Within("job/Subs/file.srt", "job"))
	})

	t.Run("sibling", func(t *testing.T) {
		t.Parallel()

		assert.False(t, Within("job-other/file.srt", "job"))
	})
}

// TestStem verifies filename stem extraction.
func TestStem(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "show.de", Stem("Subs/SHOW.DE.SRT"))
}
