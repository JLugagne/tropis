package repofs

import (
	"context"
	"errors"
	"os"

	"github.com/JLugagne/tropis/internal/pkg/atomicfile"
	"github.com/JLugagne/tropis/internal/traceability/domain"
	"github.com/JLugagne/tropis/internal/traceability/domain/sourcescan"
)

type fileStore struct {
	root string
}

// NewFileStore returns a tag file store confined to repoRoot.
func NewFileStore(repoRoot string) sourcescan.TagFileStore {
	return &fileStore{root: repoRoot}
}

func (f *fileStore) Read(ctx context.Context, relPath string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p, err := f.resolve(relPath)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p) //nolint:gosec // path is resolved and confined to the repository root
	if err != nil {
		return nil, domain.Wrap(domain.ErrFileUnreadable, "FILE_UNREADABLE", "cannot read file "+relPath+": "+err.Error())
	}
	return data, nil
}

func (f *fileStore) Write(ctx context.Context, relPath string, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	p, err := f.resolve(relPath)
	if err != nil {
		return err
	}
	if err := atomicfile.WriteFile(p, data); err != nil {
		return domain.Wrap(domain.ErrFileUnreadable, "FILE_WRITE_FAILED", "cannot write file "+relPath+": "+err.Error())
	}
	return nil
}

func (f *fileStore) resolve(relPath string) (string, error) {
	p, err := atomicfile.ResolveWithin(f.root, relPath)
	if err == nil {
		return p, nil
	}
	if errors.Is(err, atomicfile.ErrOutsideRoot) || errors.Is(err, atomicfile.ErrTraversal) {
		return "", domain.Wrap(domain.ErrFileOutsideRoot, "FILE_OUTSIDE_ROOT", "file path is outside the repository root: "+relPath)
	}
	return "", domain.Wrap(domain.ErrFileUnreadable, "FILE_UNREADABLE", "cannot resolve file "+relPath+": "+err.Error())
}
