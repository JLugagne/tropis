// Package serverport declares the CLI port toward the web server context.
package serverport

import (
	"context"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

// Server is implemented by the CLI web bridge.
type Server interface {
	Serve(ctx context.Context, in domain.ServeInput) error
}
