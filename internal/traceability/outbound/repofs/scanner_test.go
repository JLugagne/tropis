package repofs_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/JLugagne/tropis/internal/traceability/domain"
	"github.com/JLugagne/tropis/internal/traceability/domain/sourcescan"
	"github.com/JLugagne/tropis/internal/traceability/outbound/repofs"
)

var testKinds = []string{"implements", "test", "integration", "e2e", "contract"}

func writeFile(t *testing.T, root, rel, content string) string {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
	return p
}

func findTag(tags []domain.Tag, file string, line int, kind, doc, unit string) *domain.Tag {
	for i := range tags {
		tg := &tags[i]
		if tg.File == file && tg.Line == line && tg.Kind == kind && tg.Document == doc && tg.Unit == unit {
			return tg
		}
	}
	return nil
}

// @test(TRC-SCAN-001.S1#2d4e38c4, TRC-SCAN-001.S2#67377880)
func TestScannerExtractsLanguagesAndRespectsExclusions(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "main.go", "package main\n\n// @implements(ABC-DEF-001#a1b2c3d4)\nfunc main() {}\n")
	writeFile(t, root, "web/app.ts", "// @test(ABC-DEF-001.S1, ABC-DEF-001.E1)\n")
	writeFile(t, root, "py/service.py", "# @integration(ABC-DEF-001.E1#11223344)\n")
	writeFile(t, root, "migrations/001.sql", "-- @e2e(ABC-DEF-001.S1)\n")
	writeFile(t, root, "notcomment.go", "const s = \"// @test(ABC-DEF-001.S1)\"\n")
	writeFile(t, root, "binary.dat", "before\x00// @test(ABC-DEF-001.S1)\n")
	writeFile(t, root, "docs/specs/example.md", "// @test(ABC-DEF-001.S1)\n")
	writeFile(t, root, ".git/config", "// @test(ABC-DEF-001.S1)\n")
	writeFile(t, root, "node_modules/pkg/index.js", "// @test(ABC-DEF-001.S1)\n")
	writeFile(t, root, "vendor/lib/x.go", "// @test(ABC-DEF-001.S1)\n")
	writeFile(t, root, "skipme/a.go", "// @test(ABC-DEF-001.S1)\n")
	writeFile(t, root, "nested/skipme/b.go", "// @test(ABC-DEF-001.S1)\n")
	writeFile(t, root, "build/out/c.go", "// @test(ABC-DEF-001.S1)\n")
	writeFile(t, root, "README.md", "// @test(ABC-DEF-001.S1)\n")
	writeFile(t, root, "bad.go", "// @test(ABC-DEF-001.S1#123456)\n")

	scanner := repofs.NewScanner(root)
	tags, malformed, warnings, err := scanner.Scan(context.Background(), "docs/specs", []string{"skipme", "build/out", "README.md"}, testKinds)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %+v", warnings)
	}
	if len(tags) != 5 {
		t.Fatalf("want 5 tags, got %d: %+v", len(tags), tags)
	}
	if tg := findTag(tags, "main.go", 3, "implements", "ABC-DEF-001", ""); tg == nil || tg.Hash != "a1b2c3d4" {
		t.Fatalf("main.go tag missing: %+v", tags)
	}
	if findTag(tags, "web/app.ts", 1, "test", "ABC-DEF-001", "S1") == nil {
		t.Fatalf("web/app.ts S1 tag missing: %+v", tags)
	}
	if findTag(tags, "web/app.ts", 1, "test", "ABC-DEF-001", "E1") == nil {
		t.Fatalf("web/app.ts E1 tag missing: %+v", tags)
	}
	if findTag(tags, "py/service.py", 1, "integration", "ABC-DEF-001", "E1") == nil {
		t.Fatalf("python tag missing: %+v", tags)
	}
	if findTag(tags, "migrations/001.sql", 1, "e2e", "ABC-DEF-001", "S1") == nil {
		t.Fatalf("sql tag missing: %+v", tags)
	}
	for _, tg := range tags {
		switch tg.File {
		case "notcomment.go", "binary.dat", "docs/specs/example.md", ".git/config", "node_modules/pkg/index.js", "vendor/lib/x.go", "skipme/a.go", "nested/skipme/b.go", "build/out/c.go", "README.md":
			t.Fatalf("tag from excluded file: %+v", tg)
		}
	}
	if len(malformed) != 1 {
		t.Fatalf("want 1 malformed tag, got %+v", malformed)
	}
	if malformed[0].File != "bad.go" || malformed[0].Line != 1 || malformed[0].Element != "ABC-DEF-001.S1#123456" {
		t.Fatalf("malformed = %+v", malformed[0])
	}
}

func TestScannerSkipsSymlinkOutsideRoot(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	target := writeFile(t, outside, "target.go", "// @test(ABC-DEF-001.S1)\n")
	link := filepath.Join(root, "link.go")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	scanner := repofs.NewScanner(root)
	tags, malformed, warnings, err := scanner.Scan(context.Background(), "docs/specs", nil, testKinds)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(tags) != 0 || len(malformed) != 0 || len(warnings) != 0 {
		t.Fatalf("symlink outside root must be skipped: tags=%+v malformed=%+v warnings=%+v", tags, malformed, warnings)
	}
}

func TestScannerSkipsSymlinkToTropisRootOrExcludedPath(t *testing.T) {
	root := t.TempDir()
	specFile := writeFile(t, root, "docs/specs/example.md", "// @test(ABC-DEF-001.S1)\n")
	excludedFile := writeFile(t, root, "skipme/a.go", "// @test(ABC-DEF-001.S1)\n")
	if err := os.Symlink(specFile, filepath.Join(root, "link_spec.go")); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	if err := os.Symlink(excludedFile, filepath.Join(root, "link_excl.go")); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	scanner := repofs.NewScanner(root)
	tags, malformed, warnings, err := scanner.Scan(context.Background(), "docs/specs", []string{"skipme"}, testKinds)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(tags) != 0 || len(malformed) != 0 || len(warnings) != 0 {
		t.Fatalf("symlink to tropis root or excluded path must be skipped: tags=%+v", tags)
	}
}

// @test(TRC-SCAN-001.E1#e46154bc)
func TestScannerUnreadableFileWarning(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read files with mode 000")
	}
	root := t.TempDir()
	bad := writeFile(t, root, "secret.go", "// @test(ABC-DEF-001.S1)\n")
	writeFile(t, root, "ok.go", "// @test(ABC-DEF-001.S1)\n")
	if err := os.Chmod(bad, 0o000); err != nil {
		t.Skipf("chmod failed: %v", err)
	}
	defer func() { _ = os.Chmod(bad, 0o644) }()
	scanner := repofs.NewScanner(root)
	tags, _, warnings, err := scanner.Scan(context.Background(), "docs/specs", nil, testKinds)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(tags) != 1 || tags[0].File != "ok.go" {
		t.Fatalf("scan must continue after warning: %+v", tags)
	}
	if len(warnings) != 1 || warnings[0].File != "secret.go" || warnings[0].Message == "" {
		t.Fatalf("warnings = %+v", warnings)
	}
}

func TestScannerParallelOrderAndLargeFiles(t *testing.T) {
	root := t.TempDir()
	// Create many files with and without '@' plus CRLF and files larger than 8 KiB.
	pad := make([]byte, 16*1024)
	for i := range pad {
		pad[i] = 'x'
		if i%80 == 79 {
			pad[i] = '\n'
		}
	}
	pad[len(pad)-1] = '\n'
	for i := range 24 {
		name := filepath.Join("pkg", string(rune('a'+i/6)), string(rune('0'+i%6))+".go")
		if i%3 == 0 {
			content := string(pad) + "// @test(ABC-DEF-001.S1#11223344)\r\n"
			writeFile(t, root, name, content)
		} else {
			writeFile(t, root, name, string(pad))
		}
	}
	scanner := repofs.NewScanner(root)
	first, _, _, err := scanner.Scan(context.Background(), "docs/specs", nil, testKinds)
	if err != nil {
		t.Fatalf("first Scan: %v", err)
	}
	if len(first) != 8 {
		t.Fatalf("want 8 tags, got %d", len(first))
	}
	second, _, _, err := scanner.Scan(context.Background(), "docs/specs", nil, testKinds)
	if err != nil {
		t.Fatalf("second Scan: %v", err)
	}
	if len(first) != len(second) {
		t.Fatalf("tag counts differ across runs: %d vs %d", len(first), len(second))
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("tag[%d] differs across runs: %+v vs %+v", i, first[i], second[i])
		}
		if first[i].Line != 206 {
			t.Fatalf("tag[%d] line = %d, want 206", i, first[i].Line)
		}
	}
}

var _ sourcescan.Scanner = repofs.NewScanner(".")
