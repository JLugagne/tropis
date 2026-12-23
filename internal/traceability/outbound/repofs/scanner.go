package repofs

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/JLugagne/tropis/internal/pkg/atomicfile"
	"github.com/JLugagne/tropis/internal/traceability/domain"
	"github.com/JLugagne/tropis/internal/traceability/domain/sourcescan"
)

// builtinSkipDirs are VCS and dependency directories skipped in every scan.
var builtinSkipDirs = map[string]bool{
	".git":         true,
	".hg":          true,
	".svn":         true,
	"node_modules": true,
	"vendor":       true,
}

type scanner struct {
	root string
}

// NewScanner returns a repository scanner rooted at repoRoot.
// @implements(TRC-SCAN-001#65215392)
func NewScanner(repoRoot string) sourcescan.Scanner {
	return &scanner{root: repoRoot}
}

func (s *scanner) Scan(ctx context.Context, tropisRoot string, exclude []string, kinds []string) ([]domain.Tag, []domain.MalformedTag, []domain.Warning, error) {
	root, err := atomicfile.ResolveRoot(s.root)
	if err != nil {
		return nil, nil, nil, err
	}
	tropis := normalizeRel(tropisRoot)
	excludes := normalizeExcludes(exclude)

	var tags []domain.Tag
	var malformed []domain.MalformedTag
	var warnings []domain.Warning

	walkErr := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if cerr := ctx.Err(); cerr != nil {
			return cerr
		}
		relOS, relErr := filepath.Rel(root, p)
		if relErr != nil {
			return nil
		}
		rel := filepath.ToSlash(relOS)
		if rel == "." {
			return nil
		}
		if err != nil {
			warnings = append(warnings, domain.Warning{File: rel, Message: "cannot access path: " + err.Error()})
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if tropis != "" && pathWithin(rel, tropis) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if hasBuiltinSkipSegment(rel) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if matchesExcludes(rel, excludes) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			target, err := filepath.EvalSymlinks(p)
			if err != nil {
				return nil
			}
			absTarget, err := filepath.Abs(target)
			if err != nil {
				return nil
			}
			if !atomicfile.Within(root, filepath.Clean(absTarget)) {
				return nil
			}
			targetRelOS, relErr := filepath.Rel(root, filepath.Clean(absTarget))
			if relErr != nil {
				return nil
			}
			targetRel := filepath.ToSlash(targetRelOS)
			if (tropis != "" && pathWithin(targetRel, tropis)) || hasBuiltinSkipSegment(targetRel) || matchesExcludes(targetRel, excludes) {
				return nil
			}
			info, err := os.Stat(absTarget)
			if err != nil || info.IsDir() || !info.Mode().IsRegular() {
				return nil
			}
		} else if !d.Type().IsRegular() {
			return nil
		}

		data, binary, err := readCandidate(p)
		if err != nil {
			warnings = append(warnings, domain.Warning{File: rel, Message: err.Error()})
			return nil
		}
		if binary {
			return nil
		}
		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			line = strings.TrimSuffix(line, "\r")
			if strings.TrimSpace(line) == "" {
				continue
			}
			lineTags, lineMalformed := domain.ParseCommentLine(kinds, rel, i+1, line)
			tags = append(tags, lineTags...)
			malformed = append(malformed, lineMalformed...)
		}
		return nil
	})
	if walkErr != nil {
		return nil, nil, warnings, walkErr
	}
	return tags, malformed, warnings, nil
}

// readCandidate reads a file, skipping it as binary when the first 8192 bytes
// contain a NUL byte.
func readCandidate(p string) ([]byte, bool, error) {
	f, err := os.Open(p) //nolint:gosec // paths come from the confined repository scan
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = f.Close() }()
	head := make([]byte, 8192)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, false, err
	}
	head = head[:n]
	if bytes.IndexByte(head, 0) >= 0 {
		return nil, true, nil
	}
	rest, err := io.ReadAll(f)
	if err != nil {
		return nil, false, err
	}
	return append(head, rest...), false, nil
}

func normalizeRel(p string) string {
	p = strings.TrimSpace(filepath.ToSlash(p))
	p = strings.TrimPrefix(p, "./")
	p = strings.TrimSuffix(p, "/")
	return p
}

func normalizeExcludes(entries []string) []string {
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		entry = normalizeRel(entry)
		if entry != "" {
			out = append(out, entry)
		}
	}
	return out
}

func pathWithin(rel, entry string) bool {
	return rel == entry || strings.HasPrefix(rel, entry+"/")
}

func matchesExcludes(rel string, excludes []string) bool {
	for _, entry := range excludes {
		if pathWithin(rel, entry) {
			return true
		}
		for _, seg := range strings.Split(rel, "/") {
			if seg == entry {
				return true
			}
		}
	}
	return false
}

func hasBuiltinSkipSegment(rel string) bool {
	for _, seg := range strings.Split(rel, "/") {
		if builtinSkipDirs[seg] {
			return true
		}
	}
	return false
}
