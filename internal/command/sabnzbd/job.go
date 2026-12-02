package sabnzbd

import (
	"errors"
	"path/filepath"
)

// Job contains the metadata supplied by SABnzbd.
type Job struct {
	// Directory is the absolute path to SABnzbd's completed job directory.
	Directory string
	// Status is SABnzbd's post-processing exit status.
	Status string
	// State is SABnzbd's overall job state.
	State string
	// FailureMessage explains why SABnzbd marked the job unsuccessful.
	FailureMessage string
}

// NormalizeArgs selects the SABnzbd command without interpreting legacy metadata.
func NormalizeArgs(args []string, getEnv func(string) string) []string {
	if getEnv("SAB_VERSION") == "" {
		return args
	}
	if len(args) == 0 {
		return []string{"sabnzbd"}
	}
	if isJobArgument(args[0], getEnv("SAB_COMPLETE_DIR")) {
		return []string{"sabnzbd"}
	}

	return args
}

// isJobArgument reports whether arg is the absolute directory argument used by older SABnzbd releases.
func isJobArgument(arg, directory string) bool {
	return arg == directory && (arg == "" || filepath.IsAbs(arg))
}

// LoadJob reads the post-processing metadata from the environment.
func LoadJob(getEnv func(string) string) Job {
	return Job{
		Directory:      getEnv("SAB_COMPLETE_DIR"),
		Status:         getEnv("SAB_PP_STATUS"),
		State:          getEnv("SAB_STATUS"),
		FailureMessage: getEnv("SAB_FAIL_MSG"),
	}
}

// Successful reports whether SABnzbd completed post-processing successfully.
func (j Job) Successful() bool {
	return j.Status == "0"
}

// Validate rejects a missing or nonabsolute completed directory.
func (j Job) Validate() error {
	if !filepath.IsAbs(j.Directory) {
		return errors.New("SAB_COMPLETE_DIR must be an absolute directory path")
	}

	return nil
}
