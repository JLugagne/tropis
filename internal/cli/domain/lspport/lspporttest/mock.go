// Package lspporttest provides function-based test doubles for lspport.
package lspporttest

import (
	"context"

	"github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/lspport"
)

type MockServer struct {
	ServeFn func(ctx context.Context, in domain.LspInput) (int, error)
}

var _ lspport.Server = (*MockServer)(nil)

func (m *MockServer) Serve(ctx context.Context, in domain.LspInput) (int, error) {
	if m.ServeFn == nil {
		panic("MockServer.ServeFn not set")
	}
	return m.ServeFn(ctx, in)
}
