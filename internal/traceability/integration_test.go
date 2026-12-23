package traceability_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JLugagne/tropis/internal/cli"
	"github.com/JLugagne/tropis/internal/cli/inbound/commands"
	"github.com/JLugagne/tropis/internal/model"
	modeldomain "github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/review"
	"github.com/JLugagne/tropis/internal/traceability"
	"github.com/JLugagne/tropis/internal/traceability/domain"
	webdom "github.com/JLugagne/tropis/internal/web/domain"
)

type noopWebServer struct{}

func (noopWebServer) Serve(context.Context, webdom.ServeInput) error { return nil }

func writeRepoFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func seedDemoRepo(t *testing.T, interaction string) (string, *model.Module, *traceability.Module, func(args ...string) (int, string, string)) {
	t.Helper()
	root := t.TempDir()

	writeRepoFile(t, root, ".tropis.yaml", `root: docs/specs
tags:
  - implements
  - test
  - integration
  - e2e
  - contract
defaults:
  verify:
    - test
    - integration
  verify_mode: any
  rule_implementation: true
scan:
  exclude:
    - .git
    - node_modules
    - vendor
    - docs/specs
`)
	writeRepoFile(t, root, "docs/specs/domains/demo/domain.yaml", `domain: demo
prefix: DMO
title: Demo domain
description: Minimal domain for traceability integration tests.
`)
	writeRepoFile(t, root, "docs/specs/domains/demo/glossary.yaml", `domain: demo
terms:
  - term: Widget
    definition: A demo object.
`)

	ruleYAML := `id: DMO-EX-001
domain: demo
title: Demo rule for traceability
status: validated
rev: 1
statement: Every widget action checks permissions.
invariants:
  - id: DMO-EX-001.I1
    text: A widget action requires permission.
scenarios:
  - id: DMO-EX-001.S1
    given: A caller has permission.
    when: The caller runs the action.
    then: The action succeeds.
errors:
  - id: DMO-EX-001.E1
    when: The caller has no permission.
    response: The action returns forbidden.
    verify:
      - integration
`
	if interaction != "" {
		ruleYAML += "interaction: |\n" + interaction
	}
	writeRepoFile(t, root, "docs/specs/domains/demo/rules/DMO-EX-001.yaml", ruleYAML)

	m, err := model.New(model.Deps{RepoRoot: root})
	if err != nil {
		t.Fatalf("model.New: %v", err)
	}
	tr, err := traceability.New(traceability.Deps{RepoRoot: root, Model: m.Queries()})
	if err != nil {
		t.Fatalf("traceability.New: %v", err)
	}
	rv, err := review.New(review.Deps{Model: m.Queries(), ModelCommands: m.Commands()})
	if err != nil {
		t.Fatalf("review.New: %v", err)
	}
	cliMod, err := cli.New(cli.Deps{
		RepoRoot:       root,
		Model:          m.Queries(),
		ModelCommands:  m.Commands(),
		Review:         rv.Queries(),
		ReviewCommands: rv.Commands(),
		Trace:          tr.Queries(),
		Ack:            tr.Commands(),
		Web:            noopWebServer{},
	})
	if err != nil {
		t.Fatalf("cli.New: %v", err)
	}
	runCLI := func(args ...string) (int, string, string) {
		var out, errw bytes.Buffer
		code := commands.Execute(context.Background(), cliMod.Queries(), cliMod.Commands(), &out, &errw, args)
		return code, out.String(), errw.String()
	}
	return root, m, tr, runCLI
}

func ruleHashes(t *testing.T, m *model.Module, id string) (string, map[string]string) {
	t.Helper()
	hv, err := m.Queries().Hashes(context.Background(), id)
	if err != nil {
		t.Fatalf("Hashes(%s): %v", id, err)
	}
	return hv.Hash, hv.Units
}

// @integration(TRC-MAP-001.E1#ca4eb912)
func TestIntegrationReportWithoutConfigReturnsDomainError(t *testing.T) {
	emptyDir := t.TempDir()
	m, err := model.New(model.Deps{RepoRoot: emptyDir})
	if err != nil {
		t.Fatalf("model.New: %v", err)
	}
	tr, err := traceability.New(traceability.Deps{RepoRoot: emptyDir, Model: m.Queries()})
	if err != nil {
		t.Fatalf("traceability.New: %v", err)
	}
	_, err = tr.Report(context.Background(), "")
	if err == nil {
		t.Fatal("Report must fail when .tropis.yaml is missing")
	}
	var modelErr *modeldomain.Error
	if !errors.As(err, &modelErr) || !errors.Is(err, modeldomain.ErrConfigMissing) {
		t.Fatalf("Report err = %v, want domain error ErrConfigMissing", err)
	}
}

// @integration(TRC-REPORT-001.S1#dc6d3d33)
func TestIntegrationVerifyCleanRepoExitsZero(t *testing.T) {
	root, m, _, runCLI := seedDemoRepo(t, "")
	rHash, units := ruleHashes(t, m, "DMO-EX-001")

	writeRepoFile(t, root, "src/widget.go",
		"package widget\n\n"+
			"// "+"@implements(DMO-EX-001#"+rHash+")\n"+
			"func Run() {}\n")
	writeRepoFile(t, root, "src/widget_test.go",
		"package widget\n\n"+
			"// "+"@test(DMO-EX-001.S1#"+units["S1"]+")\n"+
			"func TestS1() {}\n\n"+
			"// "+"@integration(DMO-EX-001.E1#"+units["E1"]+")\n"+
			"func TestE1() {}\n")

	code, stdout, stderr := runCLI("verify")
	if code != 0 {
		t.Fatalf("verify exit = %d, want 0; stdout=%s stderr=%s", code, stdout, stderr)
	}
	var payload struct {
		OK              bool  `json:"ok"`
		Issues          []any `json:"issues"`
		StaleCount      int   `json:"stale_count"`
		MissingCount    int   `json:"missing_count"`
		OrphanCount     int   `json:"orphan_count"`
		MalformedCount  int   `json:"malformed_count"`
		DeprecatedCount int   `json:"deprecated_count"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("verify stdout is not JSON: %v (%s)", err, stdout)
	}
	if !payload.OK || len(payload.Issues) != 0 || payload.StaleCount != 0 || payload.MissingCount != 0 || payload.OrphanCount != 0 || payload.MalformedCount != 0 || payload.DeprecatedCount != 0 {
		t.Fatalf("unexpected verify JSON: %+v", payload)
	}
}

// @integration(TRC-REPORT-001.S2#59b92af4)
func TestIntegrationVerifyStaleAndMissingExitsOne(t *testing.T) {
	root, m, _, runCLI := seedDemoRepo(t, "")
	rHash, units := ruleHashes(t, m, "DMO-EX-001")

	writeRepoFile(t, root, "src/widget.go",
		"package widget\n\n"+
			"// "+"@implements(DMO-EX-001#"+rHash+")\n"+
			"func Run() {}\n")
	writeRepoFile(t, root, "src/widget_test.go",
		"package widget\n\n"+
			"// "+"@test(DMO-EX-001.S1#00000000)\n"+
			"func TestS1() {}\n")

	code, stdout, stderr := runCLI("verify")
	if code != 1 {
		t.Fatalf("verify exit = %d, want 1; stdout=%s stderr=%s", code, stdout, stderr)
	}
	var payload struct {
		OK           bool `json:"ok"`
		StaleCount   int  `json:"stale_count"`
		MissingCount int  `json:"missing_count"`
		Documents    []struct {
			ID   string `json:"id"`
			Rows []struct {
				Unit        string `json:"unit"`
				Kind        string `json:"kind"`
				Status      string `json:"status"`
				OldHash     string `json:"old_hash"`
				CurrentHash string `json:"current_hash"`
			} `json:"rows"`
		} `json:"documents"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("verify stdout is not JSON: %v (%s)", err, stdout)
	}
	if payload.OK || payload.StaleCount != 1 || payload.MissingCount != 1 {
		t.Fatalf("unexpected counts: %+v", payload)
	}
	foundStale, foundMissing := false, false
	for _, doc := range payload.Documents {
		if doc.ID != "DMO-EX-001" {
			continue
		}
		for _, row := range doc.Rows {
			if row.Unit == "S1" && row.Status == "STALE" && row.OldHash == "00000000" && row.CurrentHash == units["S1"] {
				foundStale = true
			}
			if row.Unit == "E1" && row.Kind == "integration" && row.Status == "MISSING" {
				foundMissing = true
			}
		}
	}
	if !foundStale || !foundMissing {
		t.Fatalf("expected STALE S1 and MISSING E1 rows, got %+v", payload.Documents)
	}
}

// @integration(TRC-REPORT-001.S3#348dfd2e)
func TestIntegrationVerifyMarkdownFormat(t *testing.T) {
	root, m, _, runCLI := seedDemoRepo(t, "")
	rHash, units := ruleHashes(t, m, "DMO-EX-001")

	writeRepoFile(t, root, "src/widget.go",
		"package widget\n\n"+
			"// "+"@implements(DMO-EX-001#"+rHash+")\n"+
			"func Run() {}\n")
	writeRepoFile(t, root, "src/widget_test.go",
		"package widget\n\n"+
			"// "+"@test(DMO-EX-001.S1#"+units["S1"]+")\n"+
			"func TestS1() {}\n\n"+
			"// "+"@integration(DMO-EX-001.E1#"+units["E1"]+")\n"+
			"func TestE1() {}\n")

	code, stdout, stderr := runCLI("verify", "--format", "md")
	if code != 0 {
		t.Fatalf("verify --format md exit = %d, want 0; stderr=%s", code, stderr)
	}
	for _, want := range []string{
		"# Verification report",
		"DMO-EX-001",
		"S1",
		"E1",
		"implements",
		"test",
		"integration",
		"src/widget.go:3",
		"src/widget_test.go:3",
		"src/widget_test.go:6",
		"ok",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("markdown report missing %q:\n%s", want, stdout)
		}
	}
}

// @integration(TRC-REPORT-001.E1#27c2a62b)
func TestIntegrationVerifyWithoutConfigExitsOne(t *testing.T) {
	emptyDir := t.TempDir()
	m, err := model.New(model.Deps{RepoRoot: emptyDir})
	if err != nil {
		t.Fatalf("model.New: %v", err)
	}
	tr, err := traceability.New(traceability.Deps{RepoRoot: emptyDir, Model: m.Queries()})
	if err != nil {
		t.Fatalf("traceability.New: %v", err)
	}
	rv, err := review.New(review.Deps{Model: m.Queries(), ModelCommands: m.Commands()})
	if err != nil {
		t.Fatalf("review.New: %v", err)
	}
	cliMod, err := cli.New(cli.Deps{
		RepoRoot:       emptyDir,
		Model:          m.Queries(),
		ModelCommands:  m.Commands(),
		Review:         rv.Queries(),
		ReviewCommands: rv.Commands(),
		Trace:          tr.Queries(),
		Ack:            tr.Commands(),
		Web:            noopWebServer{},
	})
	if err != nil {
		t.Fatalf("cli.New: %v", err)
	}
	var out, errw bytes.Buffer
	code := commands.Execute(context.Background(), cliMod.Queries(), cliMod.Commands(), &out, &errw, []string{"verify"})
	if code != 1 {
		t.Fatalf("verify without config exit = %d, want 1; stdout=%s stderr=%s", code, out.String(), errw.String())
	}
	if errw.Len() == 0 {
		t.Fatal("expected diagnostic on stderr when .tropis.yaml is missing")
	}
}

// @integration(TRC-SCAN-001.S3#71643f9f)
func TestIntegrationVerifySkipsNodeModulesNoCoverage(t *testing.T) {
	root, m, tr, _ := seedDemoRepo(t, "")
	rHash, units := ruleHashes(t, m, "DMO-EX-001")

	writeRepoFile(t, root, "node_modules/pkg/index.js",
		"// "+"@implements(DMO-EX-001#"+rHash+")\n"+
			"// "+"@test(DMO-EX-001.S1#"+units["S1"]+")\n"+
			"// "+"@integration(DMO-EX-001.E1#"+units["E1"]+")\n")

	report, err := tr.Verify(context.Background())
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if report.OK {
		t.Fatal("verify must fail when tags only exist inside node_modules")
	}
	if report.MissingCount == 0 {
		t.Fatalf("expected MISSING coverage for rule tagged only in node_modules: %+v", report)
	}
	for _, doc := range report.Documents {
		if doc.ID != "DMO-EX-001" {
			continue
		}
		for _, row := range doc.Rows {
			if row.Status != domain.StatusMissing {
				t.Fatalf("node_modules tag must give no coverage, got row = %+v", row)
			}
		}
	}
}

// @integration(TRC-STALE-001.S2#770bd5c9)
func TestIntegrationInteractionDiagramChangeStalesOnlyRuleTag(t *testing.T) {
	initialInteraction := "  sequenceDiagram\n    Caller->>Service: Run()\n    Service-->>Caller: ok\n"
	root, m, tr, _ := seedDemoRepo(t, initialInteraction)
	rHash, units := ruleHashes(t, m, "DMO-EX-001")

	writeRepoFile(t, root, "src/widget.go",
		"package widget\n\n"+
			"// "+"@implements(DMO-EX-001#"+rHash+")\n"+
			"func Run() {}\n")
	writeRepoFile(t, root, "src/widget_test.go",
		"package widget\n\n"+
			"// "+"@test(DMO-EX-001.S1#"+units["S1"]+")\n"+
			"func TestS1() {}\n\n"+
			"// "+"@integration(DMO-EX-001.E1#"+units["E1"]+")\n"+
			"func TestE1() {}\n")

	before, err := tr.Verify(context.Background())
	if err != nil {
		t.Fatalf("Verify before diagram change: %v", err)
	}
	if !before.OK {
		t.Fatalf("expected initial verify to pass: %+v", before)
	}

	// Change only the interaction diagram in the rule YAML.
	rulePath := filepath.Join(root, "docs/specs/domains/demo/rules/DMO-EX-001.yaml")
	raw, err := os.ReadFile(rulePath)
	if err != nil {
		t.Fatalf("read rule yaml: %v", err)
	}
	updated := strings.Replace(string(raw), "Service-->>Caller: ok", "Service-->>Caller: updated", 1)
	if updated == string(raw) {
		t.Fatal("failed to update interaction diagram")
	}
	if err := os.WriteFile(rulePath, []byte(updated), 0o644); err != nil {
		t.Fatalf("write updated rule yaml: %v", err)
	}

	newRuleHash, newUnits := ruleHashes(t, m, "DMO-EX-001")
	if newRuleHash == rHash {
		t.Fatal("expected rule hash to change when interaction diagram changes")
	}
	if newUnits["S1"] != units["S1"] || newUnits["E1"] != units["E1"] {
		t.Fatalf("expected unit hashes to stay unchanged: before=%v after=%v", units, newUnits)
	}

	after, err := tr.Verify(context.Background())
	if err != nil {
		t.Fatalf("Verify after diagram change: %v", err)
	}
	if after.OK {
		t.Fatal("expected verify to fail after interaction diagram change")
	}
	for _, doc := range after.Documents {
		if doc.ID != "DMO-EX-001" {
			continue
		}
		for _, row := range doc.Rows {
			switch row.Unit {
			case "":
				if row.Status != domain.StatusStale || row.OldHash != rHash || row.CurrentHash != newRuleHash {
					t.Fatalf("rule-level row = %+v, want STALE (%s -> %s)", row, rHash, newRuleHash)
				}
			case "S1", "E1":
				if row.Status != domain.StatusOK {
					t.Fatalf("unit %s row = %+v, want ok", row.Unit, row)
				}
			}
		}
	}
}

// @integration(TRC-STALE-001.S3#c00226ec)
func TestIntegrationAckFixesStaleTagAndVerifyPasses(t *testing.T) {
	root, m, _, runCLI := seedDemoRepo(t, "")
	rHash, units := ruleHashes(t, m, "DMO-EX-001")

	writeRepoFile(t, root, "src/widget.go",
		"package widget\n\n"+
			"// "+"@implements(DMO-EX-001#"+rHash+")\n"+
			"func Run() {}\n")
	writeRepoFile(t, root, "src/widget_test.go",
		"package widget\n\n"+
			"// "+"@test(DMO-EX-001.S1#00000000)\n"+
			"func TestS1() {}\n\n"+
			"// "+"@integration(DMO-EX-001.E1#"+units["E1"]+")\n"+
			"func TestE1() {}\n")

	code, _, _ := runCLI("verify")
	if code != 1 {
		t.Fatalf("initial verify exit = %d, want 1", code)
	}

	code, stdout, stderr := runCLI("ack", "DMO-EX-001.S1", "--file", "src/widget_test.go")
	if code != 0 {
		t.Fatalf("ack exit = %d, want 0; stdout=%s stderr=%s", code, stdout, stderr)
	}

	data, err := os.ReadFile(filepath.Join(root, "src/widget_test.go"))
	if err != nil {
		t.Fatalf("read updated test file: %v", err)
	}
	if !strings.Contains(string(data), "DMO-EX-001.S1#"+units["S1"]) {
		t.Fatalf("expected ack to rewrite hash to %s, got:\n%s", units["S1"], string(data))
	}

	code, stdout, stderr = runCLI("verify")
	if code != 0 {
		t.Fatalf("verify after ack exit = %d, want 0; stdout=%s stderr=%s", code, stdout, stderr)
	}
}

// @integration(TRC-COV-002.S6#12fb0980)
func TestIntegrationVerifyInvariantWithVerifyProperty(t *testing.T) {
	root := t.TempDir()

	writeRepoFile(t, root, ".tropis.yaml", `root: docs/specs
tags:
  - implements
  - test
  - integration
  - property
defaults:
  verify:
    - test
    - integration
  verify_mode: any
  rule_implementation: true
scan:
  exclude:
    - .git
    - node_modules
    - vendor
    - docs/specs
`)
	writeRepoFile(t, root, "docs/specs/domains/demo/domain.yaml", `domain: demo
prefix: DMO
title: Demo domain
description: Minimal domain for invariant verify integration test.
`)
	writeRepoFile(t, root, "docs/specs/domains/demo/glossary.yaml", `domain: demo
terms:
  - term: Widget
    definition: A demo object.
`)
	writeRepoFile(t, root, "docs/specs/domains/demo/rules/DMO-EX-001.yaml", `id: DMO-EX-001
domain: demo
title: Demo rule with invariant verify
status: validated
rev: 1
statement: Every widget action checks permissions.
invariants:
  - id: DMO-EX-001.I1
    text: A widget action requires permission.
    verify:
      - property
scenarios:
  - id: DMO-EX-001.S1
    given: A caller has permission.
    when: The caller runs the action.
    then: The action succeeds.
errors:
  - id: DMO-EX-001.E1
    when: The caller has no permission.
    response: The action returns forbidden.
    verify:
      - integration
`)

	m, err := model.New(model.Deps{RepoRoot: root})
	if err != nil {
		t.Fatalf("model.New: %v", err)
	}
	tr, err := traceability.New(traceability.Deps{RepoRoot: root, Model: m.Queries()})
	if err != nil {
		t.Fatalf("traceability.New: %v", err)
	}

	rHash, units := ruleHashes(t, m, "DMO-EX-001")
	if units["I1"] == "" {
		t.Fatalf("expected unit hash for I1, got units=%v", units)
	}

	writeRepoFile(t, root, "src/widget.go",
		"package widget\n\n"+
			"// "+"@implements(DMO-EX-001#"+rHash+")\n"+
			"func Run() {}\n")
	writeRepoFile(t, root, "src/widget_test.go",
		"package widget\n\n"+
			"// "+"@test(DMO-EX-001.S1#"+units["S1"]+")\n"+
			"func TestS1() {}\n\n"+
			"// "+"@integration(DMO-EX-001.E1#"+units["E1"]+")\n"+
			"func TestE1() {}\n")

	before, err := tr.Verify(context.Background())
	if err != nil {
		t.Fatalf("Verify without property tag: %v", err)
	}
	if before.OK || before.MissingCount != 1 {
		t.Fatalf("expected Verify to fail with 1 MISSING row, got OK=%v MissingCount=%d report=%+v", before.OK, before.MissingCount, before)
	}
	foundMissing := false
	for _, doc := range before.Documents {
		if doc.ID != "DMO-EX-001" {
			continue
		}
		for _, row := range doc.Rows {
			if row.Unit == "I1" && row.Kind == "property" && row.Status == domain.StatusMissing && row.Required {
				foundMissing = true
			}
		}
	}
	if !foundMissing {
		t.Fatalf("expected required MISSING row for I1 property, got %+v", before.Documents)
	}

	writeRepoFile(t, root, "src/widget_prop_test.go",
		"package widget\n\n"+
			"// "+"@property(DMO-EX-001.I1#"+units["I1"]+")\n"+
			"func TestI1Property() {}\n")

	after, err := tr.Verify(context.Background())
	if err != nil {
		t.Fatalf("Verify with fresh property tag: %v", err)
	}
	if !after.OK || after.MissingCount != 0 || len(after.Issues) != 0 {
		t.Fatalf("expected Verify to pass with fresh @property tag, got %+v", after)
	}
	foundOK := false
	for _, doc := range after.Documents {
		if doc.ID != "DMO-EX-001" {
			continue
		}
		for _, row := range doc.Rows {
			if row.Unit == "I1" && row.Kind == "property" && row.Status == domain.StatusOK && row.Required &&
				len(row.Locations) == 1 && row.Locations[0].File == "src/widget_prop_test.go" && row.Locations[0].Line == 3 {
				foundOK = true
			}
		}
	}
	if !foundOK {
		t.Fatalf("expected ok row for I1 property at src/widget_prop_test.go:3, got %+v", after.Documents)
	}
}
