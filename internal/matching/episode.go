package matching

import (
	"strings"

	"github.com/gi8lino/submux/internal/pathutil"
)

// episode returns the unique episode ID, rejecting conflicting or combined IDs.
func episode(path string) (string, bool) {
	if hasMultipleEpisodes(path) {
		return "", false
	}

	var id string
	for _, token := range pathutil.Tokens(path) {
		if episodeLength(token) != len(token) || token == "" {
			continue
		}

		if id != "" && id != token {
			return "", false
		}
		id = token
	}

	return id, true
}

// episodeLength returns the length of an initial SxxEyy or SxxxEyyy identifier.
func episodeLength(value string) int {
	if len(value) < 6 || value[0] != 's' {
		return 0
	}

	season := digitCount(value[1:])
	if season < 2 || season > 3 || 1+season >= len(value) || value[1+season] != 'e' {
		return 0
	}

	count := digitCount(value[2+season:])
	if count < 2 || count > 3 {
		return 0
	}

	return 2 + season + count
}

// digitCount counts consecutive ASCII digits at the start of a string.
func digitCount(value string) int {
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return i
		}
	}

	return len(value)
}

// hasMultipleEpisodes detects combined identifiers such as S03E01-E02.
func hasMultipleEpisodes(path string) bool {
	path = strings.ToLower(path)
	for i := 0; i < len(path); i++ {
		n := episodeLength(path[i:])
		if n == 0 {
			continue
		}

		suffix := strings.TrimLeft(path[i+n:], "-_. ")
		if isEpisodeSuffix(suffix) {
			return true
		}
	}

	return false
}

// isEpisodeSuffix reports whether another E-number starts the suffix.
func isEpisodeSuffix(value string) bool {
	return len(value) >= 3 && value[0] == 'e' && digitCount(value[1:]) >= 2
}

// compatibleEpisode rejects invalid or conflicting video episode identifiers.
func compatibleEpisode(id, video string) bool {
	vid, ok := episode(video)
	return ok && (id == "" || vid == "" || id == vid)
}
