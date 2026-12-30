// Package atomicfile provides confined path resolution and atomic file
// writes. It contains no business logic.
// @implements(CLI-SAFE-001#065a5225)
package atomicfile

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

var (
	// ErrOutsideRoot means the resolved path leaves the allowed root.
	ErrOutsideRoot = errors.New("path is outside the allowed root")
	// ErrTraversal means the relative path contains a "." or ".." segment.
	ErrTraversal = errors.New("path contains a traversal segment")
)

// CleanRelative validates a slash-separated relative path and returns it in
// cleaned slash form. Absolute paths and "." or ".." segments are rejected.
func CleanRelative(rel string) (string, error) {
	if rel == "" {
		return "", ErrOutsideRoot
	}
	rel = strings.ReplaceAll(rel, "\\", "/")
	if strings.HasPrefix(rel, "/") || filepath.IsAbs(rel) {
		return "", ErrOutsideRoot
	}
	for seg := range strings.SplitSeq(rel, "/") {
		if seg == ".." || seg == "." {
			return "", ErrTraversal
		}
		if seg == "" {
			return "", ErrTraversal
		}
	}
	clean := path.Clean(rel)
	if !filepath.IsLocal(clean) {
		return "", ErrOutsideRoot
	}
	return clean, nil
}

// ResolveRoot returns the canonical absolute form of root. When root does not
// exist yet, its deepest existing ancestor is resolved and the remaining
// suffix is appended.
func ResolveRoot(root string) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	return evalExistingAncestors(abs)
}

// ResolveWithin resolves rel inside root. It rejects traversal segments and
// symbolic links whose final target leaves root. The returned path is clean
// and slash independent.
func ResolveWithin(root, rel string) (string, error) {
	clean, err := CleanRelative(rel)
	if err != nil {
		return "", err
	}
	if !filepath.IsLocal(clean) {
		return "", ErrOutsideRoot
	}
	rootReal, err := ResolveRoot(root)
	if err != nil {
		return "", err
	}
	candidate := filepath.Join(rootReal, filepath.FromSlash(clean))
	if !Within(rootReal, candidate) {
		return "", ErrOutsideRoot
	}
	realPath, err := evalExistingAncestors(candidate)
	if err != nil {
		return "", err
	}
	if !Within(rootReal, realPath) {
		return "", ErrOutsideRoot
	}
	return realPath, nil
}

// Within reports whether p is root or a descendant of root. Both paths must
// be clean and absolute.
func Within(root, p string) bool {
	if p == root {
		return true
	}
	return strings.HasPrefix(p, root+string(os.PathSeparator))
}

func evalExistingAncestors(p string) (string, error) {
	cur := p
	var suffix []string
	for {
		_, err := os.Lstat(cur)
		if err == nil {
			real, err := filepath.EvalSymlinks(cur)
			if err != nil {
				return "", err
			}
			for _, s := range slices.Backward(suffix) {
				real = filepath.Join(real, s)
			}
			return real, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", ErrOutsideRoot
		}
		suffix = append(suffix, filepath.Base(cur))
		cur = parent
	}
}

// WriteFile writes data atomically: it writes a temporary file in the
// destination directory, syncs it and renames it over path. On failure the
// temporary file is removed and the original file stays unchanged.
func WriteFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	base := filepath.Base(path)
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	tmp, err := os.CreateTemp(dir, "."+base+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if err := tmp.Chmod(mode); err != nil {
		cleanup()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}
