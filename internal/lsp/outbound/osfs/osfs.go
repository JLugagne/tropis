// Package osfs implements the LSP filesystem port on the local filesystem.
package osfs

import (
	"os"

	"github.com/JLugagne/tropis/internal/lsp/domain"
)

type fileSystem struct{}

var _ domain.FileSystem = (*fileSystem)(nil)

// New returns the local filesystem adapter.
func New() domain.FileSystem { return &fileSystem{} }

func (f *fileSystem) IsFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

func (f *fileSystem) Getwd() (string, error) {
	return os.Getwd()
}
