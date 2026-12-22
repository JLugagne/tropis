// Package traceport declares the CLI port toward the traceability context.
package traceport

import (
	"context"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

// Trace is implemented by the CLI traceability bridge.
type Trace interface {
	Verify(ctx context.Context) (*domain.VerifyReport, error)
	Report(ctx context.Context, id string) (*domain.MappingReport, error)
	Ack(ctx context.Context, target, file string) (*domain.AckResult, error)
}
