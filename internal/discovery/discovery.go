// Package discovery inventories a release without modifying it.
package discovery

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gi8lino/submux/internal/pathutil"
)

// Subtitle represents a sidecar and its optional VobSub binary companion.
type Subtitle struct {
	// Path is the subtitle path relative to the release root.
	Path string
	// Companion is the paired VobSub binary path, or empty when there is none.
	Companion string
}

// Inventory contains the discovered video and subtitle paths relative to a release.
type Inventory struct {
	// Videos contains supported video paths relative to the release root.
	Videos []string
	// Subtitles contains discovered sidecars, with VobSub pairs represented once.
	Subtitles []Subtitle
}

// Scan walks the release in lexical order, excludes samples and rejects special files.
func Scan(root string) (Inventory, error) {
	var result Inventory
	var raw []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if path == root {
			return nil
		}
		if err := validateEntry(path, d); err != nil {
			return err
		}

		if isSample(d.Name()) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		switch strings.ToLower(filepath.Ext(d.Name())) {
		case ".mkv", ".mp4", ".avi":
			result.Videos = append(result.Videos, rel)
		case ".srt", ".ass", ".ssa", ".sup", ".idx", ".sub":
			raw = append(raw, rel)
		}

		return nil
	})
	if err != nil {
		return Inventory{}, err
	}

	result.Subtitles, err = pairSubtitles(raw)
	if err != nil {
		return Inventory{}, err
	}
	return result, nil
}

// validateEntry rejects transaction markers, symlinks, and special files.
func validateEntry(path string, d fs.DirEntry) error {
	if strings.HasPrefix(strings.ToLower(d.Name()), ".submux-") {
		return fmt.Errorf("unfinished submux transaction: %s", path)
	}

	if d.Type()&fs.ModeSymlink != 0 {
		return fmt.Errorf("symlink is not supported: %s", path)
	}

	if !d.IsDir() && !d.Type().IsRegular() {
		return fmt.Errorf("special file is not supported: %s", path)
	}

	return nil
}

// isSample reports whether a name contains sample as a standalone token.
func isSample(name string) bool {
	return slices.Contains(pathutil.Tokens(name), "sample")
}
