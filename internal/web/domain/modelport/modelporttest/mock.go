// Package modelporttest provides function-based test doubles for the modelport
// port. An unset func panics so unexpected calls surface.
package modelporttest

import (
	"context"

	"github.com/JLugagne/tropis/internal/web/domain"
	"github.com/JLugagne/tropis/internal/web/domain/modelport"
)

// MockModel is a function-field double of modelport.Model.
type MockModel struct {
	ConfigFn         func(ctx context.Context) (domain.Config, error)
	SnapshotFn       func(ctx context.Context) (*domain.Snapshot, error)
	CheckOverrideFn  func(ctx context.Context, path string, content []byte) (*domain.CheckReport, error)
	HashesOverrideFn func(ctx context.Context, path string, content []byte) (*domain.HashView, error)
	FileExistsFn     func(ctx context.Context, relPath string) (bool, error)
}

var _ modelport.Model = (*MockModel)(nil)

func (m *MockModel) Config(ctx context.Context) (domain.Config, error) {
	if m.ConfigFn == nil {
		panic("MockModel.ConfigFn not set")
	}
	return m.ConfigFn(ctx)
}

func (m *MockModel) Snapshot(ctx context.Context) (*domain.Snapshot, error) {
	if m.SnapshotFn == nil {
		panic("MockModel.SnapshotFn not set")
	}
	return m.SnapshotFn(ctx)
}

func (m *MockModel) CheckOverride(ctx context.Context, path string, content []byte) (*domain.CheckReport, error) {
	if m.CheckOverrideFn == nil {
		panic("MockModel.CheckOverrideFn not set")
	}
	return m.CheckOverrideFn(ctx, path, content)
}

func (m *MockModel) HashesOverride(ctx context.Context, path string, content []byte) (*domain.HashView, error) {
	if m.HashesOverrideFn == nil {
		panic("MockModel.HashesOverrideFn not set")
	}
	return m.HashesOverrideFn(ctx, path, content)
}

func (m *MockModel) FileExists(ctx context.Context, relPath string) (bool, error) {
	if m.FileExistsFn == nil {
		panic("MockModel.FileExistsFn not set")
	}
	return m.FileExistsFn(ctx, relPath)
}
