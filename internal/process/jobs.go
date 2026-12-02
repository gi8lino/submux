package process

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gi8lino/submux/internal/matching"
)

// resolveJobDir resolves and validates the release directory.
func resolveJobDir(root string) (string, error) {
	if root == "" {
		return "", errors.New("empty job directory")
	}

	root, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}

	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}

	if root == filepath.Dir(root) {
		return "", errors.New("refusing filesystem root")
	}

	info, err := os.Stat(root)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("not a directory: %s", root)
	}

	return root, nil
}

// pruneSubtitleDirs removes empty directories left by subtitle cleanup.
func pruneSubtitleDirs(root string, job matching.Job) {
	for _, sub := range job.Subtitles {
		prune(root, filepath.Dir(filepath.Join(root, sub.Path)))
	}
}

// prune removes only now-empty ancestors of successfully removed subtitles.
func prune(root, dir string) {
	for dir != root && dir != filepath.Dir(dir) {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 0 {
			return
		}

		if err := os.Remove(dir); err != nil {
			return
		}

		dir = filepath.Dir(dir)
	}
}
