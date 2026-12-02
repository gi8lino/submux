package appflags

import (
	"fmt"
	"os/exec"
)

// validateMkvmerge checks whether the selected executable is available on PATH.
func validateMkvmerge(executable string) error {
	if _, err := exec.LookPath(executable); err != nil {
		return fmt.Errorf("--mkvmerge: %w", err)
	}

	return nil
}
