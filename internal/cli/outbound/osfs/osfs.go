// Package osfs implements the scaffold file system port with the os package.
package osfs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/JLugagne/tropis/internal/cli/domain/scaffoldfs"
)

// errSymlink refuses any path whose existing components traverse a symbolic
// link. Callers resolve paths inside a canonical root first, so a valid
// repository layout always passes this check.
func rejectSymlinkComponents(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	cur := abs
	for {
		info, err := os.Lstat(cur)
		if err == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("osfs: refusing symbolic link path %s", abs)
			}
			real, err := filepath.EvalSymlinks(cur)
			if err != nil {
				return err
			}
			if real != cur {
				return fmt.Errorf("osfs: refusing path with symbolic link ancestor %s", abs)
			}
			return nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return nil
		}
		cur = parent
	}
}

type fileSystem struct{}

// New returns a FileSystem backed by the operating system filesystem.
func New() scaffoldfs.FileSystem { return &fileSystem{} }

func (f *fileSystem) IsFile(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return !info.IsDir(), nil
}

func (f *fileSystem) Exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func (f *fileSystem) EnsureDir(path string) error {
	if err := rejectSymlinkComponents(path); err != nil {
		return err
	}
	return os.MkdirAll(path, 0o755) //nolint:gosec // scaffold directories must be readable by repository users
}

func (f *fileSystem) WriteFileIfAbsent(path string, data []byte) (bool, error) {
	exists, err := f.Exists(path)
	if err != nil {
		return false, err
	}
	if exists {
		return false, nil
	}
	if err := f.WriteFile(path, data); err != nil {
		return false, err
	}
	return true, nil
}

func (f *fileSystem) WriteFile(path string, data []byte) error {
	if err := rejectSymlinkComponents(path); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // parent directories match the repository layout
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tropis-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(name)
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
		_ = os.Remove(name)
		return err
	}
	if err := os.Chmod(name, 0o644); err != nil { //nolint:gosec // generated specification files are readable by the repository user
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return err
	}
	return nil
}
