// Package modelporttest provides function-based test doubles for the
// modelport port. An unset func panics so unexpected calls surface.
package modelporttest

import (
	"context"

	"github.com/JLugagne/tropis/internal/traceability/domain/modelport"
)

type MockModel struct {
	SnapshotFn func(ctx context.Context) (*modelport.Snapshot, error)
}

var _ modelport.Model = (*MockModel)(nil)

func (m *MockModel) Snapshot(ctx context.Context) (*modelport.Snapshot, error) {
	if m.SnapshotFn == nil {
		panic("MockModel.SnapshotFn not set")
	}
	return m.SnapshotFn(ctx)
}
