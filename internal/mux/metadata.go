package mux

import (
	"slices"
	"strings"

	"github.com/gi8lino/submux/internal/pathutil"
)

// Options controls track metadata and mkvmerge exit status handling.
type Options struct {
	// DetectLanguage sets a subtitle language when a filename marker is recognized.
	DetectLanguage bool
	// DetectForced marks subtitles whose filename contains the forced marker.
	DetectForced bool
	// DetectSDH marks subtitles whose filename contains an SDH marker.
	DetectSDH bool
	// DefaultTrack marks added subtitle tracks as default tracks.
	DefaultTrack bool
	// AllowWarnings accepts mkvmerge's warning exit status of 1.
	AllowWarnings bool
}

var languages = map[string]string{
	"de": "deu", "deu": "deu", "ger": "deu", "german": "deu", "deutsch": "deu",
	"en": "eng", "eng": "eng", "english": "eng", "englisch": "eng",
	"fr": "fra", "fre": "fra", "fra": "fra", "french": "fra", "francais": "fra",
	"it": "ita", "ita": "ita", "italian": "ita", "italiano": "ita",
	"es": "spa", "spa": "spa", "spanish": "spa", "pt": "por", "por": "por", "portuguese": "por",
	"nl": "nld", "dut": "nld", "nld": "nld", "dutch": "nld", "ja": "jpn", "jpn": "jpn", "japanese": "jpn",
}

// metadata contains track properties inferred from a subtitle filename.
type metadata struct {
	// language is the recognized ISO 639-2 language code, or empty when unknown.
	language string
	// forced reports whether the filename marks this subtitle as forced.
	forced bool
	// sdh reports whether the filename marks this subtitle as hearing impaired.
	sdh bool
}

// detectMetadata detects language, forced, and SDH markers in subtitle names.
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
