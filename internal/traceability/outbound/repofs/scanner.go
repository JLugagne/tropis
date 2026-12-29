package repofs

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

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

type scanCandidate struct {
	absPath string
	relPath string
}

type fileScanResult struct {
	tags      []domain.Tag
	malformed []domain.MalformedTag
	warning   *domain.Warning
}

func (s *scanner) Scan(ctx context.Context, tropisRoot string, exclude []string, kinds []string) ([]domain.Tag, []domain.MalformedTag, []domain.Warning, error) {
	root, err := atomicfile.ResolveRoot(s.root)
	if err != nil {
		return nil, nil, nil, err
	}
	tropis := normalizeRel(tropisRoot)
	excludes := normalizeExcludes(exclude)

	var candidates []scanCandidate
	var walkWarnings []domain.Warning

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
			walkWarnings = append(walkWarnings, domain.Warning{File: rel, Message: "cannot access path: " + err.Error()})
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

		candidates = append(candidates, scanCandidate{absPath: p, relPath: rel})
		return nil
	})
	if walkErr != nil {
		return nil, nil, walkWarnings, walkErr
	}
	if len(candidates) == 0 {
		return nil, nil, walkWarnings, nil
	}

	parser := domain.NewLineParser(kinds)
	results := make([]fileScanResult, len(candidates))

	workers := min(max(runtime.GOMAXPROCS(0), 1), 8, len(candidates))
	if workers == 1 {
		for i, cand := range candidates {
			if cerr := ctx.Err(); cerr != nil {
				return nil, nil, walkWarnings, cerr
			}
			results[i] = scanFile(parser, cand)
		}
	} else {
		jobs := make(chan int, workers*2)
		var wg sync.WaitGroup
		wg.Add(workers)
		for range workers {
			go func() {
				defer wg.Done()
				for idx := range jobs {
					if ctx.Err() != nil {
						continue
					}
					results[idx] = scanFile(parser, candidates[idx])
				}
			}()
		}
		for i := range candidates {
			if cerr := ctx.Err(); cerr != nil {
				close(jobs)
				wg.Wait()
				return nil, nil, walkWarnings, cerr
			}
			jobs <- i
		}
		close(jobs)
		wg.Wait()
		if cerr := ctx.Err(); cerr != nil {
			return nil, nil, walkWarnings, cerr
		}
	}

	var tags []domain.Tag
	var malformed []domain.MalformedTag
	warnings := walkWarnings
	for i := range results {
		res := &results[i]
		if res.warning != nil {
			warnings = append(warnings, *res.warning)
		}
		if len(res.tags) > 0 {
			tags = append(tags, res.tags...)
		}
		if len(res.malformed) > 0 {
			malformed = append(malformed, res.malformed...)
		}
	}
	return tags, malformed, warnings, nil
}

func scanFile(parser *domain.LineParser, cand scanCandidate) fileScanResult {
	data, binary, err := readCandidate(cand.absPath)
	if err != nil {
		w := domain.Warning{File: cand.relPath, Message: err.Error()}
		return fileScanResult{warning: &w}
	}
	if binary || bytes.IndexByte(data, '@') < 0 {
		return fileScanResult{}
	}
	var out fileScanResult
	lineNo := 1
	for len(data) > 0 {
		var rawLine []byte
		if idx := bytes.IndexByte(data, '\n'); idx >= 0 {
			rawLine = data[:idx]
			data = data[idx+1:]
		} else {
			rawLine = data
			data = nil
		}
		if bytes.IndexByte(rawLine, '@') >= 0 {
			rawLine = bytes.TrimSuffix(rawLine, []byte{'\r'})
			lineTags, lineMalformed := parser.ParseLine(cand.relPath, lineNo, string(rawLine))
			if len(lineTags) > 0 {
				out.tags = append(out.tags, lineTags...)
			}
			if len(lineMalformed) > 0 {
				out.malformed = append(out.malformed, lineMalformed...)
			}
		}
		lineNo++
	}
	return out
}

// readCandidate reads a file, skipping it as binary when the first 8192 bytes
// contain a NUL byte.
func readCandidate(p string) ([]byte, bool, error) {
	f, err := os.Open(p) //nolint:gosec // paths come from the confined repository scan
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = f.Close() }()

	const sniffLen = 8192
	var headBuf [sniffLen]byte
	n, err := io.ReadFull(f, headBuf[:])
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, false, err
	}
	head := headBuf[:n]
	if bytes.IndexByte(head, 0) >= 0 {
		return nil, true, nil
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		out := make([]byte, n)
		copy(out, head)
		return out, false, nil
	}
	var totalSize int
	if info, serr := f.Stat(); serr == nil && info.Size() > int64(n) && info.Size() < 1<<30 {
		totalSize = int(info.Size())
	}
	if totalSize > n {
		buf := make([]byte, totalSize)
		copy(buf, head)
		readN, rerr := io.ReadFull(f, buf[n:])
		if rerr != nil && !errors.Is(rerr, io.EOF) && !errors.Is(rerr, io.ErrUnexpectedEOF) {
			return nil, false, rerr
		}
		buf = buf[:n+readN]
		// Handle files that grew slightly while being read.
		if rerr == nil {
			extra, eerr := io.ReadAll(f)
			if eerr != nil {
				return nil, false, eerr
			}
			buf = append(buf, extra...)
		}
		return buf, false, nil
	}
	rest, err := io.ReadAll(f)
	if err != nil {
		return nil, false, err
	}
	out := make([]byte, len(head)+len(rest))
	copy(out, head)
	copy(out[len(head):], rest)
	return out, false, nil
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
		if !strings.Contains(entry, "/") {
			for seg := range strings.SplitSeq(rel, "/") {
				if seg == entry {
					return true
				}
			}
		}
	}
	return false
}

func hasBuiltinSkipSegment(rel string) bool {
	for seg := range strings.SplitSeq(rel, "/") {
		if builtinSkipDirs[seg] {
			return true
		}
	}
	return false
}
