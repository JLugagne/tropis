// Package sourcescan declares the outbound ports for repository scanning and
// confined tag file access.
package sourcescan

import (
	"context"

	"github.com/JLugagne/tropis/internal/traceability/domain"
)

// Scanner walks the repository and extracts verification tags from comment
// lines. It returns tags, malformed targets and non-fatal warnings.
type Scanner interface {
	Scan(ctx context.Context, tropisRoot string, exclude []string, kinds []string) ([]domain.Tag, []domain.MalformedTag, []domain.Warning, error)
}

// TagFileStore reads and writes files confined to the repository root.
// Read returns domain.ErrFileOutsideRoot or domain.ErrFileUnreadable on
// failure. Write is atomic and returns the same errors on failure.
type TagFileStore interface {
	Read(ctx context.Context, relPath string) ([]byte, error)
	Write(ctx context.Context, relPath string, data []byte) error
}
