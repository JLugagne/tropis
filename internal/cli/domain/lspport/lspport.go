// Package lspport declares the CLI port toward the LSP context.
package lspport

import (
	"context"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

// Server runs the tropis language server.
type Server interface {
	Serve(ctx context.Context, in domain.LspInput) (int, error)
}
