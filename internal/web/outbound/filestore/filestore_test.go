package filestore_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/JLugagne/tropis/internal/web/domain"
	outbound "github.com/JLugagne/tropis/internal/web/outbound/filestore"
)

func writeFile(t *testing.T, root, rel, content string) string {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o640); err != nil {
		t.Fatalf("write: %v", err)
	}
	return path
}

func etag(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// @test(WEB-FILE-001.S1#975892de, WEB-FILE-001.E2#0f2049a6, WEB-SEC-001.S1#52a84624, WEB-SEC-001.E1#0b00cbb5)
func TestListTropisAndRead(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "docs/specs/domains/a/rules/A-A-001.yaml", "id: A-A-001\n")
	writeFile(t, root, "docs/specs/schema/rule.json", "{}\n")
	writeFile(t, root, "docs/specs/notes.json", "{}\n")
	writeFile(t, root, "docs/specs/notes.txt", "hello\n")
	writeFile(t, root, "README.md", "readme\n")
	writeFile(t, root, "src/main.go", "package main\n")
	if err := os.Symlink(filepath.Join(root, "src/main.go"), filepath.Join(root, "docs/specs/link.go")); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	store := outbound.New(root)
	ctx := context.Background()

	entries, err := store.ListTropis(ctx, "docs/specs")
	if err != nil {
		t.Fatalf("ListTropis: %v", err)
	}
	want := map[string]string{
		"docs/specs/domains/a/rules/A-A-001.yaml": "yaml",
		"docs/specs/schema/rule.json":             "schema",
		"docs/specs/notes.json":                   "json",
		"docs/specs/notes.txt":                    "text",
	}
	if len(entries) != len(want) {
		t.Fatalf("ListTropis returned %d entries: %+v", len(entries), entries)
	}
	for _, entry := range entries {
		kind, ok := want[entry.Path]
		if !ok {
			t.Errorf("unexpected entry %q", entry.Path)
			continue
		}
		if entry.Kind != kind {
			t.Errorf("%s kind = %q, want %q", entry.Path, entry.Kind, kind)
		}
		if !entry.Editable {
			t.Errorf("%s editable = false, want true", entry.Path)
		}
	}

	content, err := store.Read(ctx, "docs/specs/domains/a/rules/A-A-001.yaml", "docs/specs", []string{".git", "docs/specs", "README.md"})
	if err != nil {
		t.Fatalf("Read tropis file: %v", err)
	}
	if content.Content != "id: A-A-001\n" || content.ETag != etag(content.Content) || content.Kind != "yaml" || !content.Editable {
		t.Fatalf("Read tropis file = %+v", content)
	}

	src, err := store.Read(ctx, "src/main.go", "docs/specs", []string{".git", "docs/specs", "README.md"})
	if err != nil {
		t.Fatalf("Read source file: %v", err)
	}
	if src.Editable || src.Kind != "source" {
		t.Fatalf("Read source file = %+v, want editable=false source", src)
	}

	if _, err := store.Read(ctx, "README.md", "docs/specs", []string{"README.md"}); !errors.Is(err, domain.ErrFileExcluded) {
		t.Fatalf("Read excluded error = %v, want ErrFileExcluded", err)
	}
	if _, err := store.Read(ctx, ".git/config", "docs/specs", nil); !errors.Is(err, domain.ErrFileExcluded) {
		t.Fatalf("Read .git error = %v, want ErrFileExcluded", err)
	}
	if _, err := store.Read(ctx, "../outside.txt", "docs/specs", nil); !errors.Is(err, domain.ErrFileOutsideRoot) {
		t.Fatalf("Read traversal error = %v, want ErrFileOutsideRoot", err)
	}
	if _, err := store.Read(ctx, "docs/specs/missing.yaml", "docs/specs", nil); !errors.Is(err, domain.ErrFileNotFound) {
		t.Fatalf("Read missing error = %v, want ErrFileNotFound", err)
	}
}

// @test(WEB-FILE-001.E2#0f2049a6, WEB-SEC-001.E1#0b00cbb5)
func TestReadExternalSymlinkRejected(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	outsideFile := writeFile(t, outside, "secret.txt", "secret")
	if err := os.Symlink(outsideFile, filepath.Join(root, "link.txt")); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	store := outbound.New(root)
	if _, err := store.Read(context.Background(), "link.txt", "docs/specs", nil); !errors.Is(err, domain.ErrFileOutsideRoot) {
		t.Fatalf("Read external symlink error = %v, want ErrFileOutsideRoot", err)
	}
}

// @test(WEB-SEC-001.S9#6713621b, WEB-SEC-001.E5#59f0259f, WEB-SEC-001.E1#0b00cbb5)
func TestSaveChecksETagAndWritesAtomically(t *testing.T) {
	root := t.TempDir()
	path := writeFile(t, root, "docs/specs/notes.txt", "old\n")
	store := outbound.New(root)
	ctx := context.Background()

	if _, err := store.Save(ctx, "docs/specs/notes.txt", "docs/specs", []byte("new\n"), "wrong"); !errors.Is(err, domain.ErrFileConflict) {
		t.Fatalf("Save stale etag error = %v, want ErrFileConflict", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "old\n" {
		t.Fatalf("file changed after conflict: %q, %v", data, err)
	}

	newETag, err := store.Save(ctx, "docs/specs/notes.txt", "docs/specs", []byte("new\n"), etag("old\n"))
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if newETag != etag("new\n") {
		t.Fatalf("new ETag = %q, want %q", newETag, etag("new\n"))
	}
	data, err = os.ReadFile(path)
	if err != nil || string(data) != "new\n" {
		t.Fatalf("file content = %q, %v", data, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Mode().Perm() != 0o640 {
		t.Fatalf("mode = %o, want 640", info.Mode().Perm())
	}

	// Writes outside the tropis root are refused.
	writeFile(t, root, "src/app.go", "package app\n")
	if _, err := store.Save(ctx, "src/app.go", "docs/specs", []byte("x"), etag("package app\n")); !errors.Is(err, domain.ErrFileOutsideRoot) {
		t.Fatalf("Save outside tropis root error = %v, want ErrFileOutsideRoot", err)
	}
	if _, err := store.Save(ctx, "docs/specs/missing.txt", "docs/specs", []byte("x"), "etag"); !errors.Is(err, domain.ErrFileNotFound) {
		t.Fatalf("Save missing error = %v, want ErrFileNotFound", err)
	}
}
