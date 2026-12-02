package matching

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gi8lino/submux/internal/pathutil"
)

// episode returns the unique episode ID and rejects conflicting or combined IDs.
func episode(path string) (string, bool) {
	if hasMultipleEpisodes(path) {
		return "", false
	}

	var id string
	for _, token := range pathutil.Tokens(path) {
		if episodeLength(token) != len(token) {
			continue
		}
		current, ok := canonicalEpisode(token)
		if !ok {
			continue
		}

		if id != "" && id != current {
			return "", false
		}
		id = current
	}

	return id, true
}

// episodeLength returns the length of an initial SxEy, SxxEyy, or 1x02 identifier.
func episodeLength(value string) int {
	if len(value) == 0 {
		return 0
	}

	if value[0] == 's' {
		season := boundedDigitCount(value[1:])
		if season == 0 || 1+season >= len(value) || value[1+season] != 'e' {
			return 0
		}

		episode := boundedDigitCount(value[2+season:])
		if episode == 0 {
			return 0
		}

		return 2 + season + episode
	}

	season := boundedDigitCount(value)
	if season == 0 || season >= len(value) || value[season] != 'x' {
		return 0
	}

	episode := boundedDigitCount(value[season+1:])
	if episode == 0 {
		return 0
	}

	return season + 1 + episode
}

// boundedDigitCount counts one to three leading ASCII digits.
func boundedDigitCount(value string) int {
	count := digitCount(value)
	if count > 3 {
		return 0
	}

	return count
}

// canonicalEpisode normalizes equivalent season and episode spellings.
func canonicalEpisode(value string) (string, bool) {
	length := episodeLength(value)
	if length != len(value) {
		return "", false
	}

	seasonStart, separator, episodeStart := 0, 0, 0
	if value[0] == 's' {
		seasonStart = 1
		seasonDigits := boundedDigitCount(value[seasonStart:])
		separator = seasonStart + seasonDigits
		episodeStart = separator + 1
	} else {
		seasonStart = 0
		seasonDigits := boundedDigitCount(value)
		separator = seasonDigits
		episodeStart = separator + 1
	}

	season, err := strconv.Atoi(value[seasonStart:separator])
	if err != nil {
		return "", false
	}
	episode, err := strconv.Atoi(value[episodeStart:])
	if err != nil {
		return "", false
	}

	return fmt.Sprintf("s%02de%02d", season, episode), true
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
	return len(value) >= 2 && value[0] == 'e' && boundedDigitCount(value[1:]) > 0
}

// compatibleEpisode rejects invalid or conflicting video episode identifiers.
func compatibleEpisode(id, video string) bool {
	vid, ok := episode(video)
	return ok && (id == "" || vid == "" || id == vid)
}
