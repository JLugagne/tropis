// Package traceport declares the outbound port from the web context to the
// traceability context. The bridge adapter implements it on top of the
// traceability use cases.
package traceport

import (
	"context"

	"github.com/JLugagne/tropis/internal/web/domain"
)

// Verify runs the verification use case and returns its report.
type Verify interface {
	Verify(ctx context.Context) (*domain.VerificationReport, error)
}
