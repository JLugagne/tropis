// Package scaffoldfs declares the file-writing port used by init and skill
// installation.
package scaffoldfs

// FileSystem creates directories and writes files for scaffolding.
type FileSystem interface {
	// IsFile reports whether path exists and is a regular file.
	IsFile(path string) (bool, error)
	// Exists reports whether path exists.
	Exists(path string) (bool, error)
	// EnsureDir creates path and its parents when absent.
	EnsureDir(path string) error
	// WriteFileIfAbsent writes data atomically when path does not exist. It
	// creates parent directories and returns written=false when the file
	// already exists.
	WriteFileIfAbsent(path string, data []byte) (written bool, err error)
	// WriteFile writes data atomically, replacing any existing file.
	WriteFile(path string, data []byte) error
}
