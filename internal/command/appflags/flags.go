// Package appflags registers shared processing and logging flags.
package appflags

import (
	"io"
	"log/slog"

	appkitlogging "github.com/containeroo/appkit/logging"
	"github.com/containeroo/tinyflags"
	"github.com/gi8lino/submux/internal/process"
)

const (
	sectionProcessing = "Processing"
	sectionSubtitles  = "Subtitles"
	sectionLogging    = "Logging"
)

// Flags holds the shared command settings.
type Flags struct {
	// Process contains the shared release-processing options.
	Process process.Config
	// LogFormat selects the logger's output encoding.
	LogFormat appkitlogging.LogFormat
	// Debug enables detailed diagnostic logging.
	Debug bool
}

// Register adds processing and logging flags to a command.
func Register(command *tinyflags.Command) *Flags {
	flags := &Flags{}
	cfg := &flags.Process

	command.HideEnvs()
	command.Note("\nFlags can also be set using SUBMUX__<FLAG_NAME> environment variables; for example SUBMUX__DESTINATION.")
	command.SectionOrder(sectionProcessing, sectionSubtitles, sectionLogging)

	command.StringVar(&cfg.Destination, "destination", "", "Move completed job to this directory (empty: leave in place)").
		Section(sectionProcessing).
		Placeholder("DIR")
	command.StringVar(&cfg.Mkvmerge, "mkvmerge", "mkvmerge", "Path to mkvmerge executable").
		Section(sectionProcessing).
		Placeholder("EXECUTABLE")
	command.BoolVar(&cfg.DryRun, "dry-run", false, "Print the plan without modifying files").
		Section(sectionProcessing)
	command.BoolVar(&cfg.Mux.AllowWarnings, "allow-mux-warnings", false, "Accept mkvmerge exit status 1").
		Section(sectionProcessing)

	command.BoolVar(&cfg.RemoveSubtitles, "remove-subtitles", true, "Remove successfully merged subtitle sidecars").
		Section(sectionSubtitles)
	command.BoolVar(&cfg.RemoveEmptyDirs, "remove-empty-dirs", true, "Prune empty subtitle directories").
		Section(sectionSubtitles)
	command.BoolVar(&cfg.FailOnUnmatched, "fail-on-unmatched-subtitles", false, "Fail before remuxing if subtitles cannot be matched").
		Section(sectionSubtitles)
	command.BoolVar(&cfg.Mux.DetectLanguage, "detect-subtitle-language", true, "Detect subtitle language from filename").
		Section(sectionSubtitles)
	command.BoolVar(&cfg.Mux.DetectForced, "detect-forced-subtitles", true, "Detect forced subtitle tracks").
		Section(sectionSubtitles)
	command.BoolVar(&cfg.Mux.DetectSDH, "detect-sdh-subtitles", true, "Detect hearing-impaired tracks").
		Section(sectionSubtitles)
	command.BoolVar(&cfg.Mux.DefaultTrack, "default-subtitle-track", false, "Mark new subtitle tracks as default").
		Section(sectionSubtitles)

	tinyflags.EnumVar(command.FlagSet, &flags.LogFormat, "log-format", appkitlogging.LogFormatText, "Log output format",
		appkitlogging.LogFormatText,
		appkitlogging.LogFormatJSON).
		Section(sectionLogging).
		Short("l")
	command.BoolVar(&flags.Debug, "debug", false, "Enable detailed diagnostic logs").
		Section(sectionLogging)

	// Validate the effective value, including the default.
	command.Validate(func() error { return validateMkvmerge(cfg.Mkvmerge) })

	return flags
}

// Logger creates the logger for the parsed command.
func (f *Flags) Logger(stdout io.Writer) *slog.Logger {
	return appkitlogging.Setup(f.LogFormat, f.Debug, stdout)
}
