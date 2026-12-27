package commands_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// @test(CLI-PAGES-001.S1#cd710489, CLI-PAGES-001.S2#f3b13900, CLI-PAGES-001.S3#907eaaad, CLI-PAGES-001.E1#280f98e1, CLI-PAGES-001.E2#4f740f77)
func TestPagesCommandGeneratesStaticSiteAndReportsFiles(t *testing.T) {
	repo := newMiniRepo(t)

	code, out, errw := repo.run("pages")
	if code != 0 {
		t.Fatalf("pages exit=%d stdout=%s stderr=%s", code, out, errw)
	}
	var report struct {
		Out   string   `json:"out"`
		Files []string `json:"files"`
	}
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("pages output is not JSON: %v (%q)", err, out)
	}
	if report.Out != "public" {
		t.Fatalf("out = %q, want public", report.Out)
	}
	wantFiles := []string{".nojekyll", "assets/app.js", "assets/favicon.svg", "assets/mermaid.min.js", "assets/purify.min.js", "assets/styles.css", "data.json", "index.html"}
	if len(report.Files) != len(wantFiles) {
		t.Fatalf("files = %v, want %v", report.Files, wantFiles)
	}
	for i, want := range wantFiles {
		if report.Files[i] != want {
			t.Fatalf("files[%d] = %q, want %q (all: %v)", i, report.Files[i], want, report.Files)
		}
	}
	indexBytes, err := os.ReadFile(filepath.Join(repo.root, "public", "index.html"))
	if err != nil {
		t.Fatalf("read generated index: %v", err)
	}
	if !strings.Contains(string(indexBytes), `href="assets/styles.css"`) || !strings.Contains(string(indexBytes), `<meta name="tropis-pages" content="static">`) {
		t.Fatal("generated index.html lacks relative assets or static marker")
	}
	dataBytes, err := os.ReadFile(filepath.Join(repo.root, "public", "data.json"))
	if err != nil {
		t.Fatalf("read generated data.json: %v", err)
	}
	if !strings.Contains(string(dataBytes), `"SHR-ACL-001"`) {
		t.Fatal("generated snapshot lacks the repository rule")
	}

	code, out, errw = repo.run("pages", "--out", "site")
	if code != 0 {
		t.Fatalf("pages --out site exit=%d stdout=%s stderr=%s", code, out, errw)
	}
	if _, err := os.Stat(filepath.Join(repo.root, "site", "index.html")); err != nil {
		t.Fatalf("site/index.html missing: %v", err)
	}

	code, out, errw = repo.run("pages", "--out", "")
	if code != 2 || out != "" || !strings.Contains(errw, "--out") {
		t.Fatalf("pages --out empty: exit=%d out=%q err=%q", code, out, errw)
	}

	code, out, errw = repo.run("pages", "--out", "../outside")
	if code != 1 || out != "" || !strings.Contains(errw, "output directory") {
		t.Fatalf("pages traversal: exit=%d out=%q err=%q", code, out, errw)
	}

	if err := os.WriteFile(filepath.Join(repo.root, "blocked"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errw = repo.run("pages", "--out", "blocked")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("pages file output: exit=%d out=%q err=%q", code, out, errw)
	}
}
