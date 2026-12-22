// Package serverporttest provides function-based test doubles for serverport.
package serverporttest

import (
	"context"

	"github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/serverport"
)

type MockServer struct {
	ServeFn func(ctx context.Context, in domain.ServeInput) error
}

var _ serverport.Server = (*MockServer)(nil)

func (m *MockServer) Serve(ctx context.Context, in domain.ServeInput) error {
	if m.ServeFn == nil {
		panic("MockServer.ServeFn not set")
	}
	return m.ServeFn(ctx, in)
}
