// Package scaffoldfstest provides function-based test doubles for scaffoldfs.
package scaffoldfstest

import (
	"github.com/JLugagne/tropis/internal/cli/domain/scaffoldfs"
)

type MockFileSystem struct {
	IsFileFn            func(path string) (bool, error)
	ExistsFn            func(path string) (bool, error)
	EnsureDirFn         func(path string) error
	WriteFileIfAbsentFn func(path string, data []byte) (bool, error)
	WriteFileFn         func(path string, data []byte) error
}

var _ scaffoldfs.FileSystem = (*MockFileSystem)(nil)

func (m *MockFileSystem) IsFile(path string) (bool, error) {
	if m.IsFileFn == nil {
		panic("MockFileSystem.IsFileFn not set")
	}
	return m.IsFileFn(path)
}

func (m *MockFileSystem) Exists(path string) (bool, error) {
	if m.ExistsFn == nil {
		panic("MockFileSystem.ExistsFn not set")
	}
	return m.ExistsFn(path)
}

func (m *MockFileSystem) EnsureDir(path string) error {
	if m.EnsureDirFn == nil {
		panic("MockFileSystem.EnsureDirFn not set")
	}
	return m.EnsureDirFn(path)
}

func (m *MockFileSystem) WriteFileIfAbsent(path string, data []byte) (bool, error) {
	if m.WriteFileIfAbsentFn == nil {
		panic("MockFileSystem.WriteFileIfAbsentFn not set")
	}
	return m.WriteFileIfAbsentFn(path, data)
}

func (m *MockFileSystem) WriteFile(path string, data []byte) error {
	if m.WriteFileFn == nil {
		panic("MockFileSystem.WriteFileFn not set")
	}
	return m.WriteFileFn(path, data)
}
