package yamlrepo_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/model/outbound/yamlrepo"
)

func TestSaveRuleRoundTripAndAtomic(t *testing.T) {
	dir := t.TempDir()
	tropisRoot := "docs/specs"
	if err := os.MkdirAll(filepath.Join(dir, tropisRoot, "domains", "sharing", "rules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".tropis.yaml"), []byte("root: docs/specs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := yamlrepo.New(dir)
	r, err := domain.NewRule("SHR-ACL-001", "sharing", "A title", "A statement.", time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	d := r.Data()
	d.Invariants = []domain.Invariant{{ID: "SHR-ACL-001.I1", Text: "Invariant."}}
	d.Scenarios = []domain.Scenario{{ID: "SHR-ACL-001.S1", Given: "g", When: "w", Then: "t", Verify: []string{"test"}}}
	d.Errors = []domain.ErrorCase{{ID: "SHR-ACL-001.E1", When: "w", Response: "r"}}
	d.Links = []domain.Link{{Type: domain.LinkDependsOn, Target: "MDL-ID-001"}}
	r = domain.ReconstituteRule(d)
	if err := repo.SaveRule(context.Background(), tropisRoot, r); err != nil {
		t.Fatal(err)
	}
	docs, err := repo.List(context.Background(), tropisRoot)
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 1 || docs[0].Rule == nil {
		t.Fatalf("expected one decoded rule, got %+v", docs)
	}
	got := docs[0].Rule
	if got.Title() != "A title" || len(got.Scenarios()) != 1 || got.Scenarios()[0].Verify[0] != "test" {
		t.Fatalf("round-trip lost data: %+v", got.Data())
	}
	// The temporary file must not remain.
	entries, _ := os.ReadDir(filepath.Join(dir, tropisRoot, "domains", "sharing", "rules"))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			t.Fatalf("temporary file remains: %s", e.Name())
		}
	}
}

func TestSaveRuleRejectsEscape(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "docs")); err == nil {
		repo := yamlrepo.New(dir)
		r, _ := domain.NewRule("SHR-ACL-001", "sharing", "T", "S", time.Unix(0, 0))
		if err := repo.SaveRule(context.Background(), "docs/specs", r); err == nil {
			t.Fatal("expected symlink escape to fail")
		}
	}
}

func TestFileExistsConfined(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := yamlrepo.New(dir)
	ok, err := repo.FileExists(context.Background(), "a.txt")
	if err != nil || !ok {
		t.Fatalf("expected file to exist: %v %v", ok, err)
	}
	ok, err = repo.FileExists(context.Background(), "../escape")
	if err != nil || ok {
		t.Fatalf("expected outside path to be false: %v %v", ok, err)
	}
}

// @integration(MDL-FILE-001.S1#3cf28e0f)
func TestSaveRuleCreatesCanonicalDomainPath(t *testing.T) {
	dir := t.TempDir()
	tropisRoot := "docs/specs"
	if err := os.MkdirAll(filepath.Join(dir, tropisRoot), 0o755); err != nil {
		t.Fatal(err)
	}
	repo := yamlrepo.New(dir)
	r, err := domain.NewRule("SHR-ACL-012", "sharing", "Sharing rule", "A sharing statement.", time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveRule(context.Background(), tropisRoot, r); err != nil {
		t.Fatal(err)
	}
	expectedPath := filepath.Join(dir, "docs", "specs", "domains", "sharing", "rules", "SHR-ACL-012.yaml")
	if _, err := os.Stat(expectedPath); err != nil {
		t.Fatalf("expected rule file at %s: %v", expectedPath, err)
	}
	docs, err := repo.List(context.Background(), tropisRoot)
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 1 || docs[0].Path != "docs/specs/domains/sharing/rules/SHR-ACL-012.yaml" || docs[0].Rule == nil || docs[0].Rule.ID() != "SHR-ACL-012" {
		t.Fatalf("unexpected listed docs: %+v", docs)
	}
}
