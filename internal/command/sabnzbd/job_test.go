package sabnzbd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNormalizeArgs verifies direct invocation and explicit command precedence.
func TestNormalizeArgs(t *testing.T) {
	t.Parallel()
	sabEnv := func(key string) string {
		switch key {
		case "SAB_VERSION":
			return "5.2"
		case "SAB_COMPLETE_DIR":
			return "/job"
		}
		return ""
	}

	t.Run("automatic", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, []string{"sabnzbd"}, NormalizeArgs(nil, sabEnv))
	})
	t.Run("legacy_metadata_ignored", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, []string{"sabnzbd"}, NormalizeArgs([]string{"/job", "nzb", "release", "index", "tv", "group", "0"}, sabEnv))
	})
	t.Run("manual", func(t *testing.T) {
		t.Parallel()
		args := []string{"merge", "/job", "--dry-run"}
		assert.Equal(t, args, NormalizeArgs(args, sabEnv))
	})
	t.Run("explicit_sabnzbd", func(t *testing.T) {
		t.Parallel()
		args := []string{"sabnzbd", "--dry-run"}
		assert.Equal(t, args, NormalizeArgs(args, sabEnv))
	})
	t.Run("help_and_version", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, []string{"--help"}, NormalizeArgs([]string{"--help"}, sabEnv))
		assert.Equal(t, []string{"--version"}, NormalizeArgs([]string{"--version"}, sabEnv))
	})
	t.Run("unknown_command_is_not_swallowed", func(t *testing.T) {
		t.Parallel()
		args := []string{"merg", "/job"}
		assert.Equal(t, args, NormalizeArgs(args, sabEnv))
	})
	t.Run("no_version", func(t *testing.T) {
		t.Parallel()
		args := []string{"/job", "nzb", "release", "index", "tv", "group", "0"}
		assert.Equal(t, args, NormalizeArgs(args, func(string) string { return "" }))
	})
}

// TestLoadJob verifies metadata loading and status handling.
func TestLoadJob(t *testing.T) {
	t.Parallel()
	t.Run("complete", func(t *testing.T) {
		t.Parallel()
		env := map[string]string{"SAB_COMPLETE_DIR": "/job", "SAB_PP_STATUS": "0", "SAB_STATUS": "Running", "SAB_FAIL_MSG": ""}
		job := LoadJob(func(key string) string { return env[key] })
		assert.Equal(t, Job{Directory: "/job", Status: "0", State: "Running"}, job)
		assert.True(t, job.Successful())
		require.NoError(t, job.Validate())
	})
	t.Run("failed", func(t *testing.T) {
		t.Parallel()
		assert.False(t, Job{Status: "1"}.Successful())
	})
	t.Run("missing_status", func(t *testing.T) {
		t.Parallel()
		assert.False(t, Job{}.Successful())
	})
	t.Run("missing_directory", func(t *testing.T) {
		t.Parallel()
		require.Error(t, Job{Status: "0"}.Validate())
	})
	t.Run("relative_directory", func(t *testing.T) {
		t.Parallel()
		require.Error(t, Job{Directory: "release", Status: "0"}.Validate())
	})
}
