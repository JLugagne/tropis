// Package filestoretest provides function-based test doubles for the filestore
// port. An unset func panics so unexpected calls surface.
package filestoretest

import (
	"context"

	"github.com/JLugagne/tropis/internal/web/domain"
	"github.com/JLugagne/tropis/internal/web/domain/filestore"
)

// MockFileStore is a function-field double of filestore.FileStore.
type MockFileStore struct {
	ListTropisFn  func(ctx context.Context, tropisRoot string) ([]domain.FileEntry, error)
	ReadFn        func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error)
	SaveFn        func(ctx context.Context, relPath, tropisRoot string, data []byte, expectedETag string) (string, error)
	ReadHistoryFn func(ctx context.Context, relPath string, limit int) ([]domain.FileRevision, error)
}

var _ filestore.FileStore = (*MockFileStore)(nil)

func (m *MockFileStore) ListTropis(ctx context.Context, tropisRoot string) ([]domain.FileEntry, error) {
	if m.ListTropisFn == nil {
		panic("MockFileStore.ListTropisFn not set")
	}
	return m.ListTropisFn(ctx, tropisRoot)
}

func (m *MockFileStore) Read(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
	if m.ReadFn == nil {
		panic("MockFileStore.ReadFn not set")
	}
	return m.ReadFn(ctx, relPath, tropisRoot, excluded)
}

func (m *MockFileStore) Save(ctx context.Context, relPath, tropisRoot string, data []byte, expectedETag string) (string, error) {
	if m.SaveFn == nil {
		panic("MockFileStore.SaveFn not set")
	}
	return m.SaveFn(ctx, relPath, tropisRoot, data, expectedETag)
}

func (m *MockFileStore) ReadHistory(ctx context.Context, relPath string, limit int) ([]domain.FileRevision, error) {
	if m.ReadHistoryFn == nil {
		panic("MockFileStore.ReadHistoryFn not set")
	}
	return m.ReadHistoryFn(ctx, relPath, limit)
}
