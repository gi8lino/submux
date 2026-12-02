// Package pathutil provides lexical path and filename helpers for release files.
package pathutil

import (
	"path/filepath"
	"strings"
)

// Tokens splits a name into lowercase ASCII alphanumeric tokens.
func Tokens(value string) []string {
	return strings.FieldsFunc(strings.ToLower(value), isTokenSeparator)
}

// isTokenSeparator reports whether a rune separates ASCII alphanumeric tokens.
func isTokenSeparator(r rune) bool {
	return (r < 'a' || r > 'z') && (r < '0' || r > '9')
}

// Stem returns the lowercase base name without its extension.
func Stem(path string) string {
	name := filepath.Base(path)
	return strings.ToLower(strings.TrimSuffix(name, filepath.Ext(name)))
}

// Within reports whether path is dir itself or lies beneath it lexically.
// It does not resolve symlinks.
func Within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return false
	}

	return rel != ".." &&
		!strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
