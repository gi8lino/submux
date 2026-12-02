// Package transfer moves releases without flattening their directory structure.
package transfer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/gi8lino/submux/internal/pathutil"
)

// Target validates the destination and refuses existing releases and nested destinations.
func Target(root, dest string) (string, error) {
	if dest == "" {
		return "", nil
	}

	dest, err := filepath.Abs(dest)
	if err != nil {
		return "", err
	}

	dest, err = filepath.EvalSymlinks(dest)
	if err != nil {
		return "", err
	}

	info, err := os.Stat(dest)
	if err != nil {
		return "", err
	}

	if !info.IsDir() {
		return "", fmt.Errorf("not a directory: %s", dest)
	}

	if pathutil.Within(dest, root) {
		return "", fmt.Errorf("destination inside source: %s", dest)
	}

	target := filepath.Join(dest, filepath.Base(root))
	if err := absent(target); err != nil {
		return "", err
	}

	return target, nil
}

// absent rejects an existing destination.
func absent(path string) error {
	_, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}

	if err != nil {
		return err
	}

	return fmt.Errorf("destination exists: %s", path)
}

// Move first attempts a rename. On EXDEV, copy to a hidden staging directory,
// publish only after a complete copy, and remove the original last.
func Move(ctx context.Context, root, target string) error {
	if target == "" {
		return nil
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	// Serialize submux publishers for the same target. External processes must
	// also avoid creating the final destination while a job is in progress.
	lock := target + ".submux-lock"
	if err := os.Mkdir(lock, 0o700); err != nil {
		return fmt.Errorf("lock destination: %w", err)
	}
	defer os.Remove(lock) // nolint:errcheck
	if err := absent(target); err != nil {
		return err
	}

	err := os.Rename(root, target)
	if err == nil {
		return nil
	}

	if !errors.Is(err, syscall.EXDEV) {
		return err
	}

	return moveAcrossFilesystems(ctx, root, target)
}

// moveAcrossFilesystems stages and publishes a cross-filesystem move.
func moveAcrossFilesystems(ctx context.Context, root, target string) error {
	staging, err := os.MkdirTemp(filepath.Dir(target), ".submux-transfer-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging) // nolint:errcheck

	if err := copyTree(ctx, root, staging); err != nil {
		return fmt.Errorf("copy release: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if err := absent(target); err != nil {
		return err
	}

	if err := os.Rename(staging, target); err != nil {
		return err
	}

	if err := os.RemoveAll(root); err != nil {
		return fmt.Errorf("release published at %s but source cleanup failed: %w", target, err)
	}

	return nil
}
