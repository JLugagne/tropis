// Package sourcescantest provides function-based test doubles for the
// sourcescan ports. An unset func panics so unexpected calls surface.
package sourcescantest

import (
	"context"

	"github.com/JLugagne/tropis/internal/traceability/domain"
	"github.com/JLugagne/tropis/internal/traceability/domain/sourcescan"
)

type MockScanner struct {
	ScanFn func(ctx context.Context, tropisRoot string, exclude []string, kinds []string) ([]domain.Tag, []domain.MalformedTag, []domain.Warning, error)
}

var _ sourcescan.Scanner = (*MockScanner)(nil)

func (m *MockScanner) Scan(ctx context.Context, tropisRoot string, exclude []string, kinds []string) ([]domain.Tag, []domain.MalformedTag, []domain.Warning, error) {
	if m.ScanFn == nil {
		panic("MockScanner.ScanFn not set")
	}
	return m.ScanFn(ctx, tropisRoot, exclude, kinds)
}

type MockTagFileStore struct {
	ReadFn  func(ctx context.Context, relPath string) ([]byte, error)
	WriteFn func(ctx context.Context, relPath string, data []byte) error
}

var _ sourcescan.TagFileStore = (*MockTagFileStore)(nil)

func (m *MockTagFileStore) Read(ctx context.Context, relPath string) ([]byte, error) {
	if m.ReadFn == nil {
		panic("MockTagFileStore.ReadFn not set")
	}
	return m.ReadFn(ctx, relPath)
}

func (m *MockTagFileStore) Write(ctx context.Context, relPath string, data []byte) error {
	if m.WriteFn == nil {
		panic("MockTagFileStore.WriteFn not set")
	}
	return m.WriteFn(ctx, relPath, data)
}
