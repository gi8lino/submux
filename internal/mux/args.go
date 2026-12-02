package mux

import (
	"path/filepath"

	"github.com/gi8lino/submux/internal/discovery"
)

// Args constructs mkvmerge arguments without shell interpolation.
func Args(root, output, video string, subs []discovery.Subtitle, opts Options) []string {
	args := []string{"-o", output, filepath.Join(root, video)}
	for _, sub := range subs {
		args = append(args, trackArgs(video, sub, opts)...)
		args = append(args, filepath.Join(root, sub.Path))
	}
	return args
}

// trackArgs builds metadata flags for one subtitle input.
func trackArgs(video string, sub discovery.Subtitle, opts Options) []string {
	meta := detectMetadata(video, sub.Path)
	id := trackID(sub)
	var args []string
	if shouldSetLanguage(id, meta, opts) {
		args = append(args, "--language", "0:"+meta.language)
	}
	args = append(args, "--default-track-flag", id+":"+yesNo(opts.DefaultTrack))
	if opts.DetectForced && meta.forced {
		args = append(args, "--forced-display-flag", id+":yes")
	}
	if opts.DetectSDH && meta.sdh {
		args = append(args, "--hearing-impaired-flag", id+":yes")
	}
	return args
}

// trackID selects all VobSub tracks or track zero for other subtitles.
func trackID(sub discovery.Subtitle) string {
	if sub.Companion != "" {
		return "-1"
	}
	return "0"
}

// shouldSetLanguage reports whether a subtitle has a usable language override.
func shouldSetLanguage(id string, meta metadata, opts Options) bool {
	return id == "0" && opts.DetectLanguage && meta.language != "" && meta.language != "und"
}
