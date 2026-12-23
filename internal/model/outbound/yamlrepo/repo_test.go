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

func TestSaveInboxOmitsEmptyResolutionRefAndOptionConsequence(t *testing.T) {
	dir := t.TempDir()
	tropisRoot := "docs/specs"
	if err := os.MkdirAll(filepath.Join(dir, tropisRoot), 0o755); err != nil {
		t.Fatal(err)
	}
	repo := yamlrepo.New(dir)

	item := domain.ReconstituteInboxItem(domain.InboxData{
		ID:         "INB-0001",
		Kind:       "question",
		Targets:    []string{"MDL-ID-001"},
		Status:     domain.InboxResolved,
		Blocking:   false,
		OpenedBy:   "human",
		AssignedTo: "human",
		Title:      "Resolved with action none",
		Options: []domain.Option{
			{ID: "A", Text: "Keep current behavior"},
		},
		Resolution: &domain.Resolution{Action: "none", Ref: ""},
	})
	if err := repo.SaveInboxItem(context.Background(), tropisRoot, item); err != nil {
		t.Fatalf("SaveInboxItem: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, tropisRoot, "inbox", "INB-0001.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if strings.Contains(text, "ref:") {
		t.Fatalf("expected empty resolution.ref to be omitted, got:\n%s", text)
	}
	if strings.Contains(text, "consequence:") {
		t.Fatalf("expected empty option.consequence to be omitted, got:\n%s", text)
	}

	dec := domain.ReconstituteDecision(domain.DecisionData{
		ID:           "ADR-0001",
		Kind:         "adr",
		Title:        "Decision without date",
		Status:       domain.DecisionProposed,
		Rev:          1,
		Context:      "Context text.",
		Decision:     "Decision text.",
		Consequences: "Consequence text.",
	})
	if err := repo.SaveDecision(context.Background(), tropisRoot, dec); err != nil {
		t.Fatalf("SaveDecision: %v", err)
	}
	rawDec, err := os.ReadFile(filepath.Join(dir, tropisRoot, "decisions", "ADR-0001.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawDec), "date:") {
		t.Fatalf("expected empty decision.date to be omitted, got:\n%s", string(rawDec))
	}

	zeroRule := domain.ReconstituteRule(domain.RuleData{
		ID:        "TST-AA-001",
		Domain:    "test",
		Title:     "Zero rev rule",
		Status:    domain.RuleDraft,
		Rev:       0,
		Traceable: true,
		Statement: "Statement.",
	})
	if err := repo.SaveRule(context.Background(), tropisRoot, zeroRule); err != nil {
		t.Fatalf("SaveRule: %v", err)
	}
	rawRule, err := os.ReadFile(filepath.Join(dir, tropisRoot, "domains", "test", "rules", "TST-AA-001.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawRule), "rev:") {
		t.Fatalf("expected zero rule rev to be omitted, got:\n%s", string(rawRule))
	}

	zeroDec := domain.ReconstituteDecision(domain.DecisionData{
		ID:           "ADR-0002",
		Kind:         "adr",
		Title:        "Zero rev decision",
		Status:       domain.DecisionProposed,
		Rev:          0,
		Context:      "Context.",
		Decision:     "Decision.",
		Consequences: "Consequences.",
	})
	if err := repo.SaveDecision(context.Background(), tropisRoot, zeroDec); err != nil {
		t.Fatalf("SaveDecision zero rev: %v", err)
	}
	rawZeroDec, err := os.ReadFile(filepath.Join(dir, tropisRoot, "decisions", "ADR-0002.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawZeroDec), "rev:") {
		t.Fatalf("expected zero decision rev to be omitted, got:\n%s", string(rawZeroDec))
	}
}
