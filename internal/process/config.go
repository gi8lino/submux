package process

import "github.com/gi8lino/submux/internal/mux"

// Config contains release processing options.
type Config struct {
	// Destination is the parent directory for the completed release, or empty to leave it in place.
	Destination string
	// Mkvmerge is the mkvmerge executable path.
	Mkvmerge string
	// DryRun logs the plan without changing files.
	DryRun bool
	// RemoveSubtitles removes sidecars after they are embedded successfully.
	RemoveSubtitles bool
	// RemoveEmptyDirs prunes directories emptied by subtitle removal.
	RemoveEmptyDirs bool
	// FailOnUnmatched rejects a release before muxing when subtitles remain unmatched.
	FailOnUnmatched bool
	// Mux contains subtitle track metadata and warning-exit options.
	Mux mux.Options
}
