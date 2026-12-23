package osfs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/JLugagne/tropis/internal/cli/outbound/osfs"
)

func TestOSFSRejectsSymlinkedWritePaths(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}

	fs := osfs.New()
	if err := fs.EnsureDir(filepath.Join(root, "link", "dir")); err == nil {
		t.Fatal("EnsureDir followed a symlinked directory")
	}
	if _, err := os.Stat(filepath.Join(outside, "dir")); err == nil {
		t.Fatal("EnsureDir created a directory outside the root")
	}
	if err := fs.WriteFile(filepath.Join(root, "link", "file.txt"), []byte("x")); err == nil {
		t.Fatal("WriteFile followed a symlinked directory")
	}
	if _, err := os.Stat(filepath.Join(outside, "file.txt")); err == nil {
		t.Fatal("WriteFile created a file outside the root")
	}
}

func TestOSFSWritesNormalLayout(t *testing.T) {
	root := t.TempDir()
	fs := osfs.New()
	target := filepath.Join(root, "docs", "specs", "schema", "rule.json")
	written, err := fs.WriteFileIfAbsent(target, []byte("{}\n"))
	if err != nil || !written {
		t.Fatalf("WriteFileIfAbsent: written=%v err=%v", written, err)
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "{}\n" {
		t.Fatalf("read back = %q, err %v", string(data), err)
	}
}
