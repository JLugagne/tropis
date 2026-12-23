package app_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/JLugagne/tropis/internal/model/app"
	"github.com/JLugagne/tropis/internal/model/outbound/yamlrepo"
)

func TestCheckRepositoryIsClean(t *testing.T) {
	repo := yamlrepo.New("../../..")
	a := app.New(app.Deps{Repo: repo})
	report, err := a.Check(context.Background())
	if err != nil {
		t.Fatalf("check error: %v", err)
	}
	if !report.OK {
		for _, f := range report.Findings {
			t.Logf("%s %s %s: %s", f.File, f.Field, f.Code, f.Message)
		}
		t.Fatalf("expected clean check, got %d findings", len(report.Findings))
	}
}

func TestCheckFlagsDuplicateUnitSelfSupersedeAndAllowsFileInboxTargets(t *testing.T) {
	dir := t.TempDir()
	copyFile := func(src, dst string) {
		t.Helper()
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatalf("read %s: %v", src, err)
		}
		full := filepath.Join(dir, filepath.FromSlash(dst))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write := func(rel, content string) {
		t.Helper()
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	for _, name := range []string{"config", "domain", "glossary", "rule", "ingress", "decision", "inbox", "comment"} {
		copyFile(filepath.Join("../../../docs/specs/schema", name+".json"), "docs/specs/schema/"+name+".json")
	}
	write(".tropis.yaml", "root: docs/specs\ntags:\n  - implements\n  - test\ndefaults:\n  verify:\n    - test\n  verify_mode: any\n  rule_implementation: true\nscan:\n  exclude:\n    - docs/specs\n")
	write("src/code.go", "package src\n")
	write("docs/specs/domains/test/domain.yaml", "domain: test\nprefix: TST\ntitle: Test\ndescription: Test domain.\n")
	write("docs/specs/domains/test/glossary.yaml", "domain: test\nterms:\n  - term: Widget\n    definition: A test item.\n")
	write("docs/specs/domains/test/rules/TST-AA-001.yaml", `id: TST-AA-001
domain: test
title: Duplicate unit rule
status: draft
rev: 1
statement: Rule with duplicate unit IDs.
scenarios:
  - id: TST-AA-001.S1
    given: A.
    when: B.
    then: C.
  - id: TST-AA-001.S1
    given: D.
    when: E.
    then: F.
`)
	write("docs/specs/decisions/ADR-0001.yaml", `id: ADR-0001
kind: adr
title: Self supersede
status: proposed
rev: 1
context: Context.
decision: Decision.
consequences: Consequences.
supersedes: ADR-0001
`)
	write("docs/specs/inbox/INB-0001.yaml", `id: INB-0001
kind: question
target:
  - file:src/code.go
status: resolved
blocking: false
opened_by: agent
assigned_to: human
title: File target inbox
thread:
  - by: human
    at: 2026-01-01T00:00:00Z
    text: Checked.
resolution:
  action: rule_updated
  ref: file:src/code.go
`)

	repo := yamlrepo.New(dir)
	a := app.New(app.Deps{Repo: repo})
	rep, err := a.Check(context.Background())
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	hasCode := func(code string) bool {
		for _, f := range rep.Findings {
			if f.Code == code {
				return true
			}
		}
		return false
	}
	if !hasCode("DUPLICATE_UNIT_ID") {
		t.Errorf("expected DUPLICATE_UNIT_ID finding, got %+v", rep.Findings)
	}
	if !hasCode("SELF_SUPERSEDE") {
		t.Errorf("expected SELF_SUPERSEDE finding, got %+v", rep.Findings)
	}
	if hasCode("UNKNOWN_TARGET") || hasCode("UNKNOWN_RESOLUTION_REF") {
		t.Errorf("valid file:src/code.go target/ref must not fail check, got %+v", rep.Findings)
	}
}
