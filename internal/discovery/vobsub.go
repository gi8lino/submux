package discovery

import (
	"fmt"
	"path/filepath"
	"strings"
)

// pairSubtitles includes each VobSub pair once and uses its index as the input.
func pairSubtitles(raw []string) ([]Subtitle, error) {
	var result []Subtitle
	paired := make(map[string]bool)

	for _, path := range raw {
		if !hasExtension(path, ".idx") {
			continue
		}

		companion, err := findCompanion(path, raw)
		if err != nil {
			return nil, err
		}

		if paired[companion] {
			return nil, fmt.Errorf("missing or ambiguous VobSub companion: %s", path)
		}

		paired[companion] = true

		result = append(result, Subtitle{Path: path, Companion: companion})
	}

	for _, path := range raw {
		if paired[path] || hasExtension(path, ".idx") {
			continue
		}
		result = append(result, Subtitle{Path: path})
	}

	return result, nil
}

// findCompanion finds the unique SUB file for a VobSub index.
func findCompanion(index string, raw []string) (string, error) {
	stem := strings.TrimSuffix(index, filepath.Ext(index))
	var companion string

	for _, path := range raw {
		if !hasExtension(path, ".sub") || strings.TrimSuffix(path, filepath.Ext(path)) != stem {
			continue
		}

		if companion != "" {
			return "", fmt.Errorf("missing or ambiguous VobSub companion: %s", index)
		}

		companion = path
	}

	if companion == "" {
		return "", fmt.Errorf("missing or ambiguous VobSub companion: %s", index)
	}

	return companion, nil
}

// hasExtension compares the file extension case-insensitively.
func hasExtension(path, extension string) bool {
	return strings.EqualFold(filepath.Ext(path), extension)
}
