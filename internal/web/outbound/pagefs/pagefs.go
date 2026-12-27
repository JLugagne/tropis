// Package pagefs writes a static documentation site to the local filesystem.
// Relative output paths stay inside the repository root, and each file is
// written atomically.
package pagefs

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/JLugagne/tropis/internal/pkg/atomicfile"
	"github.com/JLugagne/tropis/internal/web/domain/sitewriter"
)

type writer struct {
	root string
}

var _ sitewriter.Writer = (*writer)(nil)

// New returns a static site writer that confines relative output paths to
// repoRoot.
func New(repoRoot string) sitewriter.Writer {
	if strings.TrimSpace(repoRoot) == "" {
		repoRoot = "."
	}
	root, err := atomicfile.ResolveRoot(repoRoot)
	if err != nil {
		root = repoRoot
	}
	return &writer{root: root}
}

// WriteSite writes each file to outDir and returns the written relative paths
// in sorted order.
func (w *writer) WriteSite(ctx context.Context, outDir string, files map[string][]byte) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	outDir = strings.TrimSpace(outDir)
	if outDir == "" {
		return nil, errors.New("pagefs: output directory is required")
	}
	targetDir, err := w.resolveOutDir(outDir)
	if err != nil {
		return nil, err
	}
	if info, statErr := os.Stat(targetDir); statErr == nil && !info.IsDir() {
		return nil, fmt.Errorf("pagefs: output path is not a directory: %s", outDir)
	}
	if err := os.MkdirAll(targetDir, 0o750); err != nil {
		return nil, fmt.Errorf("pagefs: create output directory: %w", err)
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	written := make([]string, 0, len(names))
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rel, err := atomicfile.CleanRelative(filepath.ToSlash(name))
		if err != nil {
			return nil, fmt.Errorf("pagefs: invalid generated path %q: %w", name, err)
		}
		dest, err := atomicfile.ResolveWithin(targetDir, rel)
		if err != nil {
			return nil, fmt.Errorf("pagefs: resolve generated path %q: %w", name, err)
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o750); err != nil {
			return nil, fmt.Errorf("pagefs: create directory for %s: %w", name, err)
		}
		if err := atomicfile.WriteFile(dest, files[name]); err != nil {
			return nil, fmt.Errorf("pagefs: write %s: %w", name, err)
		}
		written = append(written, rel)
	}
	return written, nil
}

func (w *writer) resolveOutDir(outDir string) (string, error) {
	if filepath.IsAbs(outDir) {
		abs, err := atomicfile.ResolveRoot(outDir)
		if err != nil {
			return "", fmt.Errorf("pagefs: resolve output directory: %w", err)
		}
		if !atomicfile.Within(w.root, abs) {
			return "", fmt.Errorf("pagefs: output directory is outside the repository root: %s", outDir)
		}
		return abs, nil
	}
	rel, err := atomicfile.CleanRelative(filepath.ToSlash(outDir))
	if err != nil {
		return "", fmt.Errorf("pagefs: invalid output directory %q: %w", outDir, err)
	}
	resolved, err := atomicfile.ResolveWithin(w.root, rel)
	if err != nil {
		return "", fmt.Errorf("pagefs: resolve output directory: %w", err)
	}
	return resolved, nil
}
