package repofs_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/JLugagne/tropis/internal/traceability/domain"
	"github.com/JLugagne/tropis/internal/traceability/outbound/repofs"
)

func TestFileStoreReadWriteWithinRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "pkg"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	store := repofs.NewFileStore(root)
	if err := store.Write(context.Background(), "pkg/a.txt", []byte("hello")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	got, err := store.Read(context.Background(), "pkg/a.txt")
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if string(got) != "hello" {
		t.Fatalf("data = %q", string(got))
	}
}

func TestFileStoreAtomicWritePreservesMode(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "a.go")
	if err := os.WriteFile(p, []byte("old"), 0o600); err != nil {
		t.Fatalf("seed file: %v", err)
	}
	store := repofs.NewFileStore(root)
	if err := store.Write(context.Background(), "a.go", []byte("new content")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(data) != "new content" {
		t.Fatalf("content = %q", string(data))
	}
	info, err := os.Stat(p)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, want 0600", info.Mode().Perm())
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("readdir: %v", err)
	}
	for _, e := range entries {
		if filepath.Base(e.Name()) != "a.go" {
			t.Fatalf("unexpected leftover file: %s", e.Name())
		}
	}
}

func TestFileStoreRejectsTraversalAndMissing(t *testing.T) {
	root := t.TempDir()
	store := repofs.NewFileStore(root)
	if err := store.Write(context.Background(), "../escape.txt", []byte("x")); !errors.Is(err, domain.ErrFileOutsideRoot) {
		t.Fatalf("Write traversal err = %v, want ErrFileOutsideRoot", err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "escape.txt")); err == nil {
		t.Fatal("traversal write created a file outside the root")
	}
	if _, err := store.Read(context.Background(), "../escape.txt"); !errors.Is(err, domain.ErrFileOutsideRoot) {
		t.Fatalf("Read traversal err = %v, want ErrFileOutsideRoot", err)
	}
	if _, err := store.Read(context.Background(), "missing.go"); !errors.Is(err, domain.ErrFileUnreadable) {
		t.Fatalf("Read missing err = %v, want ErrFileUnreadable", err)
	}
}

func TestFileStoreRejectsSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "target.go")
	if err := os.WriteFile(outsideFile, []byte("outside"), 0o644); err != nil {
		t.Fatalf("seed outside file: %v", err)
	}
	link := filepath.Join(root, "link.go")
	if err := os.Symlink(outsideFile, link); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	store := repofs.NewFileStore(root)
	if _, err := store.Read(context.Background(), "link.go"); !errors.Is(err, domain.ErrFileOutsideRoot) {
		t.Fatalf("Read symlink err = %v, want ErrFileOutsideRoot", err)
	}
	if err := store.Write(context.Background(), "link.go", []byte("changed")); !errors.Is(err, domain.ErrFileOutsideRoot) {
		t.Fatalf("Write symlink err = %v, want ErrFileOutsideRoot", err)
	}
	data, err := os.ReadFile(outsideFile)
	if err != nil {
		t.Fatalf("read outside file: %v", err)
	}
	if string(data) != "outside" {
		t.Fatalf("outside file changed to %q", string(data))
	}
}
