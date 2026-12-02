package mux

import (
	"slices"
	"strings"

	"github.com/gi8lino/submux/internal/pathutil"
)

// Options controls track metadata and mkvmerge exit status handling.
type Options struct {
	DetectLanguage bool
	DetectForced   bool
	DetectSDH      bool
	DefaultTrack   bool
	AllowWarnings  bool
}

var languages = map[string]string{
	"de": "deu", "deu": "deu", "ger": "deu", "german": "deu", "deutsch": "deu",
	"en": "eng", "eng": "eng", "english": "eng", "englisch": "eng",
	"fr": "fra", "fre": "fra", "fra": "fra", "french": "fra", "francais": "fra",
	"it": "ita", "ita": "ita", "italian": "ita", "italiano": "ita",
	"es": "spa", "spa": "spa", "spanish": "spa", "pt": "por", "por": "por", "portuguese": "por",
	"nl": "nld", "dut": "nld", "nld": "nld", "dutch": "nld", "ja": "jpn", "jpn": "jpn", "japanese": "jpn",
}

type metadata struct {
	language string
	forced   bool
	sdh      bool
}

// detectMetadata detects language, forced and SDH markers in subtitle names.
func detectMetadata(video, subtitle string) metadata {
	// Avoid interpreting audio-language markers in the shared release name.
	name := strings.TrimPrefix(pathutil.Stem(subtitle), pathutil.Stem(video))
	var result metadata
	tokens := pathutil.Tokens(name)
	for i := range slices.Backward(tokens) {
		token := tokens[i]
		switch token {
		case "forced":
			result.forced = true
		case "sdh", "hi":
			result.sdh = true
		default:
			lang, ok := languages[token]
			if !ok {
				return result
			}
			if result.language != "" && result.language != lang {
				result.language = "und"
				continue
			}
			result.language = lang
		}
	}
	return result
}

// yesNo converts a boolean to a mkvmerge flag value.
func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
