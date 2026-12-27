package pagefs

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestWriteSiteWritesSortedFilesInsideRoot(t *testing.T) {
	root := t.TempDir()
	w := New(root)
	files := map[string][]byte{
		"index.html":    []byte("<html></html>"),
		"assets/app.js": []byte("console.log(1);"),
		".nojekyll":     {},
		"data.json":     []byte("{}"),
	}
	written, err := w.WriteSite(context.Background(), "public", files)
	if err != nil {
		t.Fatalf("WriteSite: %v", err)
	}
	want := []string{".nojekyll", "assets/app.js", "data.json", "index.html"}
	if !reflect.DeepEqual(written, want) {
		t.Fatalf("written = %v, want %v", written, want)
	}
	got, err := os.ReadFile(filepath.Join(root, "public", "assets", "app.js"))
	if err != nil || string(got) != "console.log(1);" {
		t.Fatalf("assets/app.js = %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(root, "public", ".nojekyll")); err != nil {
		t.Fatalf(".nojekyll missing: %v", err)
	}
}

func TestWriteSiteRejectsInvalidOutputPaths(t *testing.T) {
	root := t.TempDir()
	w := New(root)
	if _, err := w.WriteSite(context.Background(), "../outside", map[string][]byte{"index.html": []byte("x")}); err == nil {
		t.Fatal("expected traversal output path to fail")
	}
	outside := t.TempDir()
	if _, err := w.WriteSite(context.Background(), outside, map[string][]byte{"index.html": []byte("x")}); err == nil {
		t.Fatal("expected absolute output path outside root to fail")
	}
	filePath := filepath.Join(root, "existing.txt")
	if err := os.WriteFile(filePath, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteSite(context.Background(), "existing.txt", map[string][]byte{"index.html": []byte("x")}); err == nil {
		t.Fatal("expected output path that is a file to fail")
	}
}

func TestWriteSiteRejectsGeneratedPathTraversal(t *testing.T) {
	root := t.TempDir()
	w := New(root)
	if _, err := w.WriteSite(context.Background(), "public", map[string][]byte{"../escape.txt": []byte("x")}); err == nil {
		t.Fatal("expected generated path traversal to fail")
	}
}
