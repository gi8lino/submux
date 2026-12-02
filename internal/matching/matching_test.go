package matching

import (
	"testing"

	"github.com/gi8lino/submux/internal/discovery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBuild verifies subtitle assignment strategies.
func TestBuild(t *testing.T) {
	t.Parallel()

	t.Run("season_without_subtitles", func(t *testing.T) {
		t.Parallel()

		p := Build(discovery.Inventory{Videos: []string{"Show.S03E01.mkv", "Show.S03E02.mkv"}})
		assert.Len(t, p.Jobs, 2)
		assert.Empty(t, p.Unmatched)
	})

	t.Run("filename_and_nested_episode", func(t *testing.T) {
		t.Parallel()

		p := Build(discovery.Inventory{
			Videos: []string{"Show.S03E01.mkv", "Show.S03E02.mkv"},
			Subtitles: []discovery.Subtitle{
				{Path: "Show.S03E01.de.srt"},
				{Path: "Subs/S03E02/English.srt"},
			},
		})
		require.Len(t, p.Jobs, 2)
		require.Len(t, p.Jobs[0].Subtitles, 1)
		require.Len(t, p.Jobs[1].Subtitles, 1)
		assert.Equal(t, "Show.S03E01.de.srt", p.Jobs[0].Subtitles[0].Path)
		assert.Equal(t, "Subs/S03E02/English.srt", p.Jobs[1].Subtitles[0].Path)
		assert.Empty(t, p.Unmatched)
	})

	t.Run("directory", func(t *testing.T) {
		t.Parallel()

		p := Build(discovery.Inventory{
			Videos: []string{"Episode 1/video.mkv", "Episode 2/video.mkv"},
			Subtitles: []discovery.Subtitle{
				{Path: "Episode 2/Subs/German.srt"},
			},
		})
		require.Len(t, p.Jobs, 2)
		require.Len(t, p.Jobs[1].Subtitles, 1)
		assert.Equal(t, "Episode 2/Subs/German.srt", p.Jobs[1].Subtitles[0].Path)
		assert.Empty(t, p.Jobs[0].Subtitles)
	})

	t.Run("ambiguous", func(t *testing.T) {
		t.Parallel()

		p := Build(discovery.Inventory{
			Videos: []string{"Show.S03E01.mkv", "Show.S03E02.mkv"},
			Subtitles: []discovery.Subtitle{
				{Path: "German.srt"},
				{Path: "S03E99.srt"},
			},
		})
		assert.Len(t, p.Unmatched, 2)
	})

	t.Run("wrong_episode_single_video", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, unmatched, match("S03E02.srt", []string{"S03E01.mkv"}))
	})

	t.Run("multi_episode", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, unmatched, match("S03E01.srt", []string{"S03E01E02.mkv"}))
	})

	t.Run("equivalent_episode_formats", func(t *testing.T) {
		t.Parallel()

		p := Build(discovery.Inventory{
			Videos:    []string{"Show.S01E02.mkv"},
			Subtitles: []discovery.Subtitle{{Path: "Show.1x2.en.srt"}},
		})
		require.Len(t, p.Jobs, 1)
		require.Len(t, p.Jobs[0].Subtitles, 1)
		assert.Empty(t, p.Unmatched)
	})
}

// TestEpisode verifies episode identifier parsing.
func TestEpisode(t *testing.T) {
	t.Parallel()

	t.Run("same_identifier_in_parent_and_file", func(t *testing.T) {
		t.Parallel()

		id, ok := episode("S03E01/Show.s03e01.de.srt")
		require.True(t, ok)
		assert.Equal(t, "s03e01", id)
	})

	t.Run("conflicting_identifiers", func(t *testing.T) {
		t.Parallel()

		_, ok := episode("S03E01/Show.S03E02.srt")
		assert.False(t, ok)
	})

	t.Run("no_identifier", func(t *testing.T) {
		t.Parallel()

		id, ok := episode("Movie.srt")
		require.True(t, ok)
		assert.Empty(t, id)
	})

	t.Run("three_digit_identifiers", func(t *testing.T) {
		t.Parallel()

		id, ok := episode("Show.S123E456.mkv")
		require.True(t, ok)
		assert.Equal(t, "s123e456", id)
	})

	t.Run("single_digit_sxe_format", func(t *testing.T) {
		t.Parallel()

		id, ok := episode("Show.S1E2.mkv")
		require.True(t, ok)
		assert.Equal(t, "s01e02", id)
	})

	t.Run("one_by_two_format", func(t *testing.T) {
		t.Parallel()

		id, ok := episode("Show.1x02.mkv")
		require.True(t, ok)
		assert.Equal(t, "s01e02", id)
	})

	t.Run("equivalent_spellings_in_path", func(t *testing.T) {
		t.Parallel()

		id, ok := episode("S1E2/Show.S01E02.de.srt")
		require.True(t, ok)
		assert.Equal(t, "s01e02", id)
	})

	t.Run("separated_multi_episode", func(t *testing.T) {
		t.Parallel()

		_, ok := episode("Show.S03E01-E02.srt")
		assert.False(t, ok)
	})

	t.Run("combined_multi_episode", func(t *testing.T) {
		t.Parallel()

		_, ok := episode("Show.S03E01E02.srt")
		assert.False(t, ok)
	})

	t.Run("invalid_digit_count", func(t *testing.T) {
		t.Parallel()

		id, ok := episode("Show.S0003E01.mkv")
		require.True(t, ok)
		assert.Empty(t, id)
	})

	t.Run("identifier_boundary", func(t *testing.T) {
		t.Parallel()

		id, ok := episode("Show.AS03E01.mkv")
		require.True(t, ok)
		assert.Empty(t, id)
	})
}
