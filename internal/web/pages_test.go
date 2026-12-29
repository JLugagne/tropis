package web

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/JLugagne/tropis/internal/model"
	"github.com/JLugagne/tropis/internal/review"
	"github.com/JLugagne/tropis/internal/traceability"
	"github.com/JLugagne/tropis/internal/web/domain"
)

func createSpecRepo(t *testing.T) string {
	t.Helper()
	src, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	write(".tropis.yaml", `root: docs/specs
tags: [implements, test, integration, e2e, contract]
defaults:
  verify: [test, integration]
  verify_mode: any
  rule_implementation: true
scan:
  exclude: [.git, node_modules, vendor, dist, build, public, _site, docs/specs]
`)
	schemaEntries, err := os.ReadDir(filepath.Join(src, "docs", "specs", "schema"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range schemaEntries {
		if entry.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(src, "docs", "specs", "schema", entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		write("docs/specs/schema/"+entry.Name(), string(data))
	}
	write("docs/specs/domains/sharing/domain.yaml", "domain: sharing\nprefix: SHR\ntitle: Document sharing\ndescription: Controls access to shared documents.\ndepends_on: []\n")
	write("docs/specs/domains/sharing/glossary.yaml", "domain: sharing\nterms:\n  - term: Share\n    definition: A permission grant for a recipient.\n  - term: Recipient\n    definition: A user who receives access through a share.\n")
	write("docs/specs/domains/sharing/rules/SHR-ACL-001.yaml", `id: SHR-ACL-001
domain: sharing
title: Only the owner creates a share
status: draft
rev: 1
statement: Only the document owner creates a share for a recipient.
terms: [Share, Recipient]
invariants:
  - id: SHR-ACL-001.I1
    text: A share always has one owner and one recipient.
scenarios:
  - id: SHR-ACL-001.S1
    given: A document owned by Alice.
    when: Alice creates a share for Bob.
    then: Bob can read the document.
errors:
  - id: SHR-ACL-001.E1
    when: The caller is not the document owner.
    response: The system returns a permission error.
`)
	write("docs/specs/domains/sharing/ingress/SHR-IN-001.yaml", "id: SHR-IN-001\nkind: http\noperation: GET /shares\nactor: member\nrules: [SHR-ACL-001]\nauthorization: [SHR-ACL-001]\nerrors: [SHR-ACL-001.E1]\n")
	write("docs/specs/decisions/ADR-0001.yaml", "id: ADR-0001\nkind: adr\ntitle: Store shares as explicit grants\nstatus: proposed\ndate: \"2026-12-21\"\nrev: 1\ncontext: Sharing permissions must be auditable.\ndecision: Store each share as an explicit owner-recipient record.\nconsequences: Revocation deletes one record.\n")
	return root
}

func newTestModule(t *testing.T, root string) *Module {
	t.Helper()
	modelMod, err := model.New(model.Deps{RepoRoot: root})
	if err != nil {
		t.Fatalf("model.New: %v", err)
	}
	reviewMod, err := review.New(review.Deps{Model: modelMod.Queries(), ModelCommands: modelMod.Commands()})
	if err != nil {
		t.Fatalf("review.New: %v", err)
	}
	traceMod, err := traceability.New(traceability.Deps{RepoRoot: root, Model: modelMod.Queries()})
	if err != nil {
		t.Fatalf("traceability.New: %v", err)
	}
	mod, err := New(Deps{
		RepoRoot:       root,
		Model:          modelMod.Queries(),
		Review:         reviewMod.Queries(),
		ReviewCommands: reviewMod.Commands(),
		Verify:         traceMod.Queries(),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return mod
}

// @test(WEB-PAGES-001.S1#e49e8554, WEB-PAGES-001.S4#b0d71514, WEB-PAGES-001.I2#209290bc)
func TestGeneratePagesWritesStaticSiteAndDeterministicSnapshot(t *testing.T) {
	root := createSpecRepo(t)
	mod := newTestModule(t, root)
	ctx := context.Background()

	report, err := mod.GeneratePages(ctx, domain.PagesInput{OutDir: "public"})
	if err != nil {
		t.Fatalf("GeneratePages: %v", err)
	}
	wantFiles := []string{
		".nojekyll",
		"assets/app.js",
		"assets/favicon.svg",
		"assets/mermaid.min.js",
		"assets/purify.min.js",
		"assets/styles.css",
		"data.json",
		"index.html",
	}
	if !reflect.DeepEqual(report.Files, wantFiles) {
		t.Fatalf("files = %v, want %v", report.Files, wantFiles)
	}
	indexBytes, err := os.ReadFile(filepath.Join(root, "public", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	index := string(indexBytes)
	if !strings.Contains(index, `href="assets/styles.css"`) || !strings.Contains(index, `src="assets/app.js"`) {
		t.Fatal("index.html does not use relative asset paths")
	}
	if strings.Contains(index, `"/assets/`) {
		t.Fatal("index.html still contains an absolute asset path")
	}
	if !strings.Contains(index, `<meta name="tropis-pages" content="static">`) {
		t.Fatal("index.html lacks the static pages meta element")
	}

	dataBytes, err := os.ReadFile(filepath.Join(root, "public", "data.json"))
	if err != nil {
		t.Fatal(err)
	}
	var snap struct {
		Version         int                       `json:"version"`
		Rules           []map[string]any          `json:"rules"`
		RuleDetails     map[string]map[string]any `json:"rule_details"`
		Decisions       []map[string]any          `json:"decisions"`
		DecisionDetails map[string]map[string]any `json:"decision_details"`
		Files           struct {
			Files []struct {
				Path     string `json:"path"`
				Editable bool   `json:"editable"`
			} `json:"files"`
		} `json:"files"`
		FileContents map[string]struct {
			Editable bool `json:"editable"`
		} `json:"file_contents"`
	}
	if err := json.Unmarshal(dataBytes, &snap); err != nil {
		t.Fatalf("decode data.json: %v", err)
	}
	if snap.Version != 1 || len(snap.Rules) == 0 || len(snap.RuleDetails) != len(snap.Rules) {
		t.Fatalf("unexpected snapshot shape: version=%d rules=%d details=%d", snap.Version, len(snap.Rules), len(snap.RuleDetails))
	}
	if len(snap.Decisions) == 0 || len(snap.DecisionDetails) != len(snap.Decisions) {
		t.Fatalf("unexpected decision snapshot: decisions=%d details=%d", len(snap.Decisions), len(snap.DecisionDetails))
	}
	if len(snap.Files.Files) == 0 || len(snap.FileContents) != len(snap.Files.Files) {
		t.Fatalf("unexpected file snapshot: files=%d contents=%d", len(snap.Files.Files), len(snap.FileContents))
	}
	for _, f := range snap.Files.Files {
		if f.Editable {
			t.Fatalf("file entry %s is editable in static snapshot", f.Path)
		}
		if snap.FileContents[f.Path].Editable {
			t.Fatalf("file content %s is editable in static snapshot", f.Path)
		}
	}

	if _, err := mod.GeneratePages(ctx, domain.PagesInput{OutDir: "public"}); err != nil {
		t.Fatalf("second GeneratePages: %v", err)
	}
	again, err := os.ReadFile(filepath.Join(root, "public", "data.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != string(dataBytes) {
		t.Fatal("data.json changed between two runs on unchanged content")
	}
}

// @test(WEB-PAGES-001.E1#b399fe6b)
func TestGeneratePagesRejectsEmptyAndFileOutput(t *testing.T) {
	root := createSpecRepo(t)
	mod := newTestModule(t, root)
	ctx := context.Background()
	if _, err := mod.GeneratePages(ctx, domain.PagesInput{OutDir: " "}); err == nil {
		t.Fatal("expected empty output directory to fail")
	}
	if err := os.WriteFile(filepath.Join(root, "out-file"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := mod.GeneratePages(ctx, domain.PagesInput{OutDir: "out-file"}); err == nil {
		t.Fatal("expected output path that is a file to fail")
	}
}
