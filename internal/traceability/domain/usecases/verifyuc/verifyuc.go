// Package verifyuc declares the inbound use-case ports for verification and
// tag acknowledgment.
package verifyuc

import (
	"context"

	"github.com/JLugagne/tropis/internal/traceability/domain"
)

// VerifyQueries checks code and test tags against the current referential.
type VerifyQueries interface {
	Verify(ctx context.Context) (*domain.Report, error)
}

// AckCommands rewrite stale tag hashes in one file.
type AckCommands interface {
	Ack(ctx context.Context, target, file string) (*domain.AckResult, error)
}
