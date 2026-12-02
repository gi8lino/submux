package mux

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/gi8lino/submux/internal/discovery"
)

// prepareOutput validates the staged output and restores file permissions.
func prepareOutput(path string, mode os.FileMode) error {
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("mux output: %w", err)
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return fmt.Errorf("invalid mux output: %s", path)
	}
	return os.Chmod(path, mode.Perm())
}

// writeTransaction records intent before any original file is replaced.
func writeTransaction(stage, video, final string) error {
	return os.WriteFile(filepath.Join(stage, "transaction"), []byte("video="+video+"\noutput="+final+"\n"), 0o600)
}

// replaceVideo publishes the staged video and removes the superseded input.
func replaceVideo(root, video, final, staged string) error {
	if err := checkOutput(video, final, root); err != nil {
		return err
	}
	if err := os.Rename(staged, filepath.Join(root, final)); err != nil {
		return err
	}
	if video == final {
		return nil
	}
	return os.Remove(filepath.Join(root, video))
}

// removeSubtitles deletes embedded subtitle sidecars and companions.
func removeSubtitles(root string, subtitles []discovery.Subtitle) error {
	for _, sub := range subtitles {
		if err := os.Remove(filepath.Join(root, sub.Path)); err != nil {
			return err
		}
		if sub.Companion == "" {
			continue
		}
		if err := os.Remove(filepath.Join(root, sub.Companion)); err != nil {
			return err
		}
	}
	return nil
}
