package transfer

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// copyTree copies a directory tree and restores its metadata.
func copyTree(ctx context.Context, root, dest string) error {
	// directory stores source metadata until its children have been copied.
	type directory struct {
		// path is the destination directory to restore metadata on.
		path string
		// info is the source directory metadata captured during traversal.
		info fs.FileInfo
	}

	var dirs []directory

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		target := filepath.Join(dest, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}

		if d.IsDir() {
			if rel != "." {
				if err := os.Mkdir(target, 0o700); err != nil {
					return err
				}
			}
			dirs = append(dirs, directory{target, info})
			return nil
		}

		if !info.Mode().IsRegular() {
			return fmt.Errorf("not a regular file: %s", path)
		}

		return copyFile(ctx, path, target, info)
	})
	if err != nil {
		return err
	}

	for i := range slices.Backward(dirs) {
		d := dirs[i]

		if err := os.Chmod(d.path, d.info.Mode().Perm()); err != nil {
			return err
		}

		if err := os.Chtimes(d.path, d.info.ModTime(), d.info.ModTime()); err != nil {
			return err
		}
	}

	return nil
}

// copyFile copies a regular file without overwriting its destination.
func copyFile(ctx context.Context, source, target string, info fs.FileInfo) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close() // nolint:errcheck

	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer out.Close() // nolint:errcheck

	n, err := io.Copy(out, contextReader{ctx, in})
	if err != nil {
		return err
	}

	if n != info.Size() {
		return fmt.Errorf("source size changed: %s", source)
	}

	if err := out.Chmod(info.Mode().Perm()); err != nil {
		return err
	}

	if err := out.Sync(); err != nil {
		return err
	}

	if err := out.Close(); err != nil {
		return err
	}

	return os.Chtimes(target, info.ModTime(), info.ModTime())
}

// contextReader interrupts reads when its context is canceled.
type contextReader struct {
	// ctx is checked before every read.
	ctx context.Context
	// r is the underlying file reader.
	r io.Reader
}

// Read returns data from the underlying reader unless the context is canceled.
func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}

	return r.r.Read(p)
}
