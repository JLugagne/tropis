// Package filestore declares the outbound port for confined repository file
// access. The filesystem adapter implements it on top of internal/pkg/atomicfile.
package filestore

import (
	"context"

	"github.com/JLugagne/tropis/internal/web/domain"
)

// FileStore lists, reads and saves repository files with confinement to the
// repository root and the tropis root. Read returns domain.ErrFileNotFound,
// domain.ErrFileOutsideRoot or domain.ErrFileExcluded on failure. Save returns
// domain.ErrFileConflict when the current ETag differs from expectedETag.
type FileStore interface {
	// ListTropis lists regular files under tropisRoot with repository-relative
	// paths.
	ListTropis(ctx context.Context, tropisRoot string) ([]domain.FileEntry, error)
	// Read returns the content and ETag of relPath. Reads are allowed inside
	// the repository root except .git and excluded paths. Editable is true only
	// inside tropisRoot.
	Read(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error)
	// Save writes data to relPath atomically. relPath must resolve inside
	// tropisRoot and must already exist as a regular file. It returns the new ETag.
	Save(ctx context.Context, relPath, tropisRoot string, data []byte, expectedETag string) (string, error)
	// ReadHistory returns recent committed revisions of relPath from Git
	// (newest first, up to limit). It returns an empty slice and nil error when
	// the repository has no Git history or git is unavailable.
	ReadHistory(ctx context.Context, relPath string, limit int) ([]domain.FileRevision, error)
}
