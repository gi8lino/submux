package process

import "github.com/gi8lino/submux/internal/mux"

// Config contains release processing options.
type Config struct {
	Destination     string
	Mkvmerge        string
	DryRun          bool
	RemoveSubtitles bool
	RemoveEmptyDirs bool
	FailOnUnmatched bool
	Mux             mux.Options
}
