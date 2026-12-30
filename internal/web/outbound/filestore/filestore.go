// Package filestore implements the web file store port on the local
// filesystem, confined to the repository root for reads and to the tropis root
// for writes. It uses internal/pkg/atomicfile for path resolution and atomic
// writes.
package filestore

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/JLugagne/tropis/internal/pkg/atomicfile"
	"github.com/JLugagne/tropis/internal/web/domain"
	webfilestore "github.com/JLugagne/tropis/internal/web/domain/filestore"
)

type fileStore struct {
	root string // canonical absolute repository root
}

var _ webfilestore.FileStore = (*fileStore)(nil)

// New returns a file store confined to repoRoot.
// @implements(WEB-SEC-001#c611cd98)
func New(repoRoot string) webfilestore.FileStore {
	if repoRoot == "" {
		repoRoot = "."
	}
	root, err := atomicfile.ResolveRoot(repoRoot)
	if err != nil {
		root = repoRoot
	}
	return &fileStore{root: root}
}

func (f *fileStore) ListTropis(ctx context.Context, tropisRoot string) ([]domain.FileEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	cleanRoot, err := atomicfile.CleanRelative(tropisRoot)
	if err != nil {
		return nil, resolveError(err, tropisRoot)
	}
	tropisDir, err := atomicfile.ResolveWithin(f.root, cleanRoot)
	if err != nil {
		return nil, resolveError(err, tropisRoot)
	}
	var entries []domain.FileEntry
	walkErr := filepath.WalkDir(tropisDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 || !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(tropisDir, p)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		relRepo := path.Join(cleanRoot, relSlash)
		if hasGitSegment(relRepo) {
			return nil
		}
		entries = append(entries, domain.FileEntry{
			Path:     relRepo,
			Kind:     kindFor(relRepo, cleanRoot, true),
			Editable: true,
		})
		return nil
	})
	if walkErr != nil {
		if errors.Is(walkErr, fs.ErrNotExist) {
			return []domain.FileEntry{}, nil
		}
		return nil, errors.Join(errors.New("web filestore: walk tropis root"), walkErr)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	if entries == nil {
		entries = []domain.FileEntry{}
	}
	return entries, nil
}

func (f *fileStore) Read(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	clean, err := atomicfile.CleanRelative(relPath)
	if err != nil {
		return nil, resolveError(err, relPath)
	}
	if !filepath.IsLocal(clean) {
		return nil, resolveError(atomicfile.ErrOutsideRoot, relPath)
	}
	if hasGitSegment(clean) {
		return nil, domain.Wrap(domain.ErrFileExcluded, "FILE_EXCLUDED", "file path is protected: "+relPath)
	}
	resolved, err := atomicfile.ResolveWithin(f.root, clean)
	if err != nil {
		return nil, resolveError(err, relPath)
	}
	relResolved, err := filepath.Rel(f.root, resolved)
	if err != nil {
		return nil, resolveError(err, relPath)
	}
	relResolvedSlash := filepath.ToSlash(relResolved)
	if hasGitSegment(relResolvedSlash) {
		return nil, domain.Wrap(domain.ErrFileExcluded, "FILE_EXCLUDED", "file path is protected: "+relPath)
	}
	directCandidate := filepath.Clean(filepath.Join(f.root, filepath.FromSlash(clean)))
	isSymlinkAlias := directCandidate != resolved

	cleanTropis, tropisErr := atomicfile.CleanRelative(tropisRoot)
	editable := false
	if tropisErr == nil && !isSymlinkAlias {
		if tropisDir, err := atomicfile.ResolveWithin(f.root, cleanTropis); err == nil {
			editable = atomicfile.Within(tropisDir, resolved)
		}
	}
	if !editable && (isExcluded(clean, excluded) || isExcluded(relResolvedSlash, excluded)) {
		return nil, domain.Wrap(domain.ErrFileExcluded, "FILE_EXCLUDED", "file path is excluded: "+relPath)
	}
	info, err := os.Stat(resolved)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, domain.Wrap(domain.ErrFileNotFound, "FILE_NOT_FOUND", "file "+relPath+" does not exist")
		}
		return nil, errors.Join(errors.New("web filestore: stat file"), err)
	}
	if info.IsDir() || !info.Mode().IsRegular() {
		return nil, domain.Wrap(domain.ErrFileNotFound, "FILE_NOT_FOUND", "file "+relPath+" does not exist")
	}
	data, err := os.ReadFile(resolved) //nolint:gosec // resolved is confined to the repository root
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, domain.Wrap(domain.ErrFileNotFound, "FILE_NOT_FOUND", "file "+relPath+" does not exist")
		}
		return nil, errors.Join(errors.New("web filestore: read file"), err)
	}
	return &domain.FileContent{
		Path:     clean,
		Content:  string(data),
		ETag:     etagOf(data),
		Kind:     kindFor(clean, cleanTropis, editable),
		Editable: editable,
	}, nil
}

// Save validates the expected ETag and writes data atomically while holding
// the repository cross-process lock, so web file saves and model writes
// serialize on the same lock.
// @implements(WEB-SEC-004#453bb243)
func (f *fileStore) Save(ctx context.Context, relPath, tropisRoot string, data []byte, expectedETag string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	var newETag string
	err := atomicfile.WithLock(atomicfile.RepoLockPath(f.root), func() error {
		clean, err := atomicfile.CleanRelative(relPath)
		if err != nil {
			return resolveError(err, relPath)
		}
		if !filepath.IsLocal(clean) {
			return resolveError(atomicfile.ErrOutsideRoot, relPath)
		}
		if hasGitSegment(clean) {
			return domain.Wrap(domain.ErrFileExcluded, "FILE_EXCLUDED", "file path is protected: "+relPath)
		}
		resolved, err := atomicfile.ResolveWithin(f.root, clean)
		if err != nil {
			return resolveError(err, relPath)
		}
		relResolved, err := filepath.Rel(f.root, resolved)
		if err != nil {
			return resolveError(err, relPath)
		}
		if hasGitSegment(filepath.ToSlash(relResolved)) {
			return domain.Wrap(domain.ErrFileExcluded, "FILE_EXCLUDED", "file path is protected: "+relPath)
		}
		if filepath.Clean(filepath.Join(f.root, filepath.FromSlash(clean))) != resolved {
			return domain.Wrap(domain.ErrFileOutsideRoot, "SYMLINK_WRITE_FORBIDDEN", "writes through symbolic links are not allowed: "+relPath)
		}
		cleanTropis, err := atomicfile.CleanRelative(tropisRoot)
		if err != nil {
			return resolveError(err, tropisRoot)
		}
		tropisDir, err := atomicfile.ResolveWithin(f.root, cleanTropis)
		if err != nil {
			return resolveError(err, tropisRoot)
		}
		if !atomicfile.Within(tropisDir, resolved) {
			return domain.Wrap(domain.ErrFileOutsideRoot, "WRITE_OUTSIDE_TROPIS_ROOT", "writes are limited to the tropis root: "+relPath)
		}
		info, err := os.Stat(resolved)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return domain.Wrap(domain.ErrFileNotFound, "FILE_NOT_FOUND", "file "+relPath+" does not exist")
			}
			return errors.Join(errors.New("web filestore: stat file"), err)
		}
		if info.IsDir() || !info.Mode().IsRegular() {
			return domain.Wrap(domain.ErrFileNotFound, "FILE_NOT_FOUND", "file "+relPath+" does not exist")
		}
		current, err := os.ReadFile(resolved) //nolint:gosec // resolved is confined to the tropis root
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return domain.Wrap(domain.ErrFileNotFound, "FILE_NOT_FOUND", "file "+relPath+" does not exist")
			}
			return errors.Join(errors.New("web filestore: read file"), err)
		}
		if expectedETag == "" || etagOf(current) != expectedETag {
			return domain.Wrap(domain.ErrFileConflict, "FILE_CONFLICT", "file "+relPath+" changed since load")
		}
		if err := atomicfile.WriteFile(resolved, data); err != nil {
			return errors.Join(errors.New("web filestore: write file"), err)
		}
		newETag = etagOf(data)
		return nil
	})
	if err != nil {
		return "", err
	}
	return newETag, nil
}

func etagOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func resolveError(err error, rel string) error {
	if errors.Is(err, atomicfile.ErrOutsideRoot) || errors.Is(err, atomicfile.ErrTraversal) {
		return domain.Wrap(domain.ErrFileOutsideRoot, "FILE_OUTSIDE_ROOT", "file path is outside the allowed root: "+rel)
	}
	return errors.Join(errors.New("web filestore: resolve path"), err)
}

func hasGitSegment(rel string) bool {
	for seg := range strings.SplitSeq(rel, "/") {
		if strings.EqualFold(seg, ".git") {
			return true
		}
	}
	return false
}

func isExcluded(rel string, excluded []string) bool {
	rel = strings.TrimPrefix(rel, "./")
	for _, pattern := range excluded {
		p := strings.TrimSpace(strings.ReplaceAll(pattern, "\\", "/"))
		p = strings.TrimPrefix(p, "./")
		p = strings.TrimSuffix(p, "/")
		if p == "" {
			continue
		}
		if rel == p || strings.HasPrefix(rel, p+"/") {
			return true
		}
		if !strings.Contains(p, "/") {
			if slices.Contains(strings.Split(rel, "/"), p) {
				return true
			}
		}
	}
	return false
}

func kindFor(relPath, tropisRoot string, editable bool) string {
	ext := strings.ToLower(filepath.Ext(relPath))
	if ext == ".json" {
		if editable && strings.HasPrefix(relToTropis(tropisRoot, relPath), "schema/") {
			return "schema"
		}
		return "json"
	}
	if ext == ".yaml" || ext == ".yml" {
		if editable {
			return "yaml"
		}
		return "source"
	}
	if editable {
		return "text"
	}
	return "source"
}

func relToTropis(tropisRoot, relPath string) string {
	root := strings.Trim(strings.ReplaceAll(tropisRoot, "\\", "/"), "/")
	p := strings.TrimPrefix(strings.ReplaceAll(relPath, "\\", "/"), "./")
	if root == "" {
		return p
	}
	prefix := root + "/"
	if after, ok := strings.CutPrefix(p, prefix); ok {
		return after
	}
	return p
}

func (f *fileStore) ReadHistory(ctx context.Context, relPath string, limit int) ([]domain.FileRevision, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	clean, err := atomicfile.CleanRelative(relPath)
	if err != nil {
		return nil, resolveError(err, relPath)
	}
	if hasGitSegment(clean) {
		return nil, domain.ErrFileExcluded
	}
	if limit <= 0 {
		limit = 20
	}
	logCmd := exec.CommandContext(ctx, "git", "-C", f.root, "log", "-n", strconv.Itoa(limit), "--format=%h\t%cI", "--", clean) //nolint:gosec // args are fixed git flags and a confined relative path
	out, err := logCmd.Output()
	if err != nil {
		// Not a Git repository, untracked file, or git unavailable: degrade gracefully.
		return nil, nil
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	type logEntry struct {
		sha string
		at  string
	}
	var entries []logEntry
	var batchInput bytes.Buffer
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		sha, at, ok := strings.Cut(line, "\t")
		if !ok || sha == "" {
			continue
		}
		entries = append(entries, logEntry{sha: sha, at: at})
		batchInput.WriteString(sha)
		batchInput.WriteByte(':')
		batchInput.WriteString(clean)
		batchInput.WriteByte('\n')
	}
	if len(entries) == 0 {
		return nil, nil
	}

	// Fetch all historical blobs in a single git cat-file --batch process.
	batchCmd := exec.CommandContext(ctx, "git", "-C", f.root, "cat-file", "--batch") //nolint:gosec // fixed git flags; object specs come from git log + confined clean path
	batchCmd.Stdin = &batchInput
	batchOut, err := batchCmd.Output()
	if err != nil {
		return nil, nil
	}

	reader := bufio.NewReader(bytes.NewReader(batchOut))
	revisions := make([]domain.FileRevision, 0, len(entries))
	for _, entry := range entries {
		header, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		header = strings.TrimSuffix(strings.TrimSuffix(header, "\n"), "\r")
		if strings.HasSuffix(header, " missing") {
			continue
		}
		parts := strings.Split(header, " ")
		if len(parts) < 3 {
			break
		}
		size, err := strconv.Atoi(parts[2])
		if err != nil || size < 0 {
			break
		}
		buf := make([]byte, size)
		if _, err := io.ReadFull(reader, buf); err != nil {
			break
		}
		// Consume the trailing LF written by git cat-file --batch after each object.
		_, _ = reader.ReadByte()
		revisions = append(revisions, domain.FileRevision{
			Commit:  entry.sha,
			At:      entry.at,
			Content: string(buf),
		})
	}
	return revisions, nil
}
