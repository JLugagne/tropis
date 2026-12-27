// Package pagesport declares the CLI port toward the web static site exporter.
package pagesport

import (
	"context"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

// Pages generates a static documentation site.
type Pages interface {
	Generate(ctx context.Context, in domain.PagesInput) (*domain.PagesReport, error)
}
