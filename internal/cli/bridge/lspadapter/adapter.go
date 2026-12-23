// Package lspadapter implements the CLI LSP port from the LSP context's
// server interface.
package lspadapter

import (
	"context"
	"errors"

	clidom "github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/lspport"
	lspdom "github.com/JLugagne/tropis/internal/lsp/domain"
)

type adapter struct {
	runner lspdom.Runner
}

// New creates an LSP bridge for the CLI context.
func New(runner lspdom.Runner) lspport.Server {
	return &adapter{runner: runner}
}

func (a *adapter) Serve(ctx context.Context, in clidom.LspInput) (int, error) {
	if a.runner == nil {
		return 0, errors.New("lsp: language server is not configured")
	}
	return a.runner.Serve(ctx, in.In, in.Out, in.Err), nil
}
