// Package modelport declares the outbound port from the web context to the
// model context. The bridge adapter implements it on top of the model use
// cases.
package modelport

import (
	"context"

	"github.com/JLugagne/tropis/internal/web/domain"
)

// Model reads the specification referential and evaluates checks and hashes on
// candidate content. CheckOverride never writes a file.
type Model interface {
	// Config returns the repository configuration with defaults applied.
	Config(ctx context.Context) (domain.Config, error)
	// Snapshot returns the current referential with derived hashes. It returns
	// domain.ErrNotFound or a wrapped domain.ErrValidation error on failure.
	Snapshot(ctx context.Context) (*domain.Snapshot, error)
	// CheckOverride validates the referential as if path had content.
	CheckOverride(ctx context.Context, path string, content []byte) (*domain.CheckReport, error)
	// HashesOverride computes the hashes of the document at path as if its
	// content were content.
	HashesOverride(ctx context.Context, path string, content []byte) (*domain.HashView, error)
	// FileExists reports whether a repository-relative file exists.
	FileExists(ctx context.Context, relPath string) (bool, error)
}
