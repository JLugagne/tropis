package app_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/JLugagne/tropis/internal/model/app"
	"github.com/JLugagne/tropis/internal/model/domain"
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

// @test(MDL-TERM-001.S4#5b2cf998)
func TestCheckWarnsOnUndeclaredGlossaryTermsAndValidatesInvariantVerify(t *testing.T) {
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
	write(".tropis.yaml", "root: docs/specs\ntags:\n  - implements\n  - test\n  - property\ndefaults:\n  verify:\n    - test\n  verify_mode: any\n  rule_implementation: true\nscan:\n  exclude:\n    - docs/specs\n")
	write("docs/specs/domains/sharing/domain.yaml", "domain: sharing\nprefix: SHR\ntitle: Sharing\ndescription: Sharing domain.\n")
	write("docs/specs/domains/sharing/glossary.yaml", `domain: sharing
terms:
  - term: Member
    definition: A user in a shared workspace.
  - term: Workspace
    definition: A shared container.
  - term: Key
    definition: An access credential.
`)
	write("docs/specs/domains/sharing/rules/SHR-ACL-001.yaml", `id: SHR-ACL-001
domain: sharing
title: Member access rule
status: draft
rev: 1
statement: A Member must belong to a Workspace. Remember the monkey rule.
terms:
  - Workspace
invariants:
  - id: SHR-ACL-001.I1
    text: A Member keeps read access.
    verify:
      - property
`)
	write("docs/specs/domains/sharing/rules/SHR-ACL-002.yaml", `id: SHR-ACL-002
domain: sharing
title: Unknown invariant verify kind
status: draft
rev: 1
statement: No glossary words here.
invariants:
  - id: SHR-ACL-002.I1
    text: Holds always.
    verify:
      - fuzz
`)

	repo := yamlrepo.New(dir)
	a := app.New(app.Deps{Repo: repo})
	rep, err := a.Check(context.Background())
	if err != nil {
		t.Fatalf("Check: %v", err)
	}

	// SHR-ACL-002.I1 declares undeclared verify kind "fuzz".
	foundVerifyErr := false
	for _, f := range rep.Findings {
		if f.Code == "VERIFY_KIND" && f.Field == "verify" {
			foundVerifyErr = true
		}
	}
	if !foundVerifyErr {
		t.Errorf("expected VERIFY_KIND finding for invariant verify kind 'fuzz', got findings=%+v", rep.Findings)
	}

	// SHR-ACL-001 uses Member without listing it in terms; Workspace is listed;
	// "Remember" and "monkey" must NOT match "Member" or "Key".
	foundMemberWarn := false
	for _, w := range rep.Warnings {
		if w.Code != "UNDECLARED_TERM" {
			continue
		}
		if w.File == "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml" && w.Field == "terms" {
			if containsSubstr(w.Message, "Member") {
				foundMemberWarn = true
			}
			if containsSubstr(w.Message, "Workspace") {
				t.Errorf("declared term Workspace must not trigger UNDECLARED_TERM warning: %+v", w)
			}
			if containsSubstr(w.Message, "Key") {
				t.Errorf("substring match 'monkey' must not trigger UNDECLARED_TERM for Key: %+v", w)
			}
		}
	}
	if !foundMemberWarn {
		t.Errorf("expected UNDECLARED_TERM warning for Member on SHR-ACL-001, got warnings=%+v", rep.Warnings)
	}
}

func containsSubstr(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// @test(MDL-TERM-001.S5#602f7ce5)
func TestCheckWarnsOnUnusedGlossaryTerms(t *testing.T) {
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
	write("docs/specs/domains/sharing/domain.yaml", "domain: sharing\nprefix: SHR\ntitle: Sharing\ndescription: Sharing domain.\n")
	write("docs/specs/domains/sharing/glossary.yaml", `domain: sharing
terms:
  - term: Member
    definition: A user in a shared workspace.
  - term: Workspace
    definition: A shared container.
`)
	// SHR-ACL-001 lists Member (unused) and Workspace (used).
	write("docs/specs/domains/sharing/rules/SHR-ACL-001.yaml", `id: SHR-ACL-001
domain: sharing
title: Workspace rule
status: draft
rev: 1
statement: A Workspace must have a name.
terms:
  - Member
  - Workspace
`)
	// SHR-ACL-002 lists Ghost (not in glossary -> UNKNOWN_TERM finding, not UNUSED_TERM warning).
	write("docs/specs/domains/sharing/rules/SHR-ACL-002.yaml", `id: SHR-ACL-002
domain: sharing
title: Unknown term rule
status: draft
rev: 1
statement: Plain rule.
terms:
  - Ghost
`)

	repo := yamlrepo.New(dir)
	a := app.New(app.Deps{Repo: repo})
	rep, err := a.Check(context.Background())
	if err != nil {
		t.Fatalf("Check: %v", err)
	}

	foundUnusedMember := false
	for _, w := range rep.Warnings {
		if w.Code != "UNUSED_TERM" {
			continue
		}
		if w.File == "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml" && w.Field == "terms" {
			if containsSubstr(w.Message, "Member") {
				foundUnusedMember = true
			}
			if containsSubstr(w.Message, "Workspace") {
				t.Errorf("used term Workspace must not trigger UNUSED_TERM: %+v", w)
			}
		}
		if w.File == "docs/specs/domains/sharing/rules/SHR-ACL-002.yaml" && containsSubstr(w.Message, "Ghost") {
			t.Errorf("unknown term Ghost must not trigger UNUSED_TERM warning: %+v", w)
		}
	}
	if !foundUnusedMember {
		t.Errorf("expected UNUSED_TERM warning for Member on SHR-ACL-001, got warnings=%+v", rep.Warnings)
	}
}

// @test(MDL-STAT-001.S4#71df0da5)
func TestNewRuleAndCheckSupportExtractedStatus(t *testing.T) {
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
	write("docs/specs/domains/legacy/domain.yaml", "domain: legacy\nprefix: LEG\ntitle: Legacy\ndescription: Legacy domain.\n")
	write("docs/specs/domains/legacy/glossary.yaml", "domain: legacy\nterms:\n  - term: Session\n    definition: A user session.\n")

	repo := yamlrepo.New(dir)
	a := app.New(app.Deps{Repo: repo})
	ctx := context.Background()

	// Creating an extracted rule succeeds with status extracted and rev 1.
	created, err := a.NewRule(ctx, domain.NewRuleInput{
		Domain: "legacy",
		Area:   "AUTH",
		Title:  "Existing login behavior",
		Status: domain.RuleExtracted,
	})
	if err != nil {
		t.Fatalf("NewRule(extracted): %v", err)
	}
	ref, err := a.Load(ctx)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	r := ref.RuleByID(created.ID)
	if r == nil {
		t.Fatalf("created rule %s not found", created.ID)
	}
	if r.Status() != domain.RuleExtracted || r.Rev() != 1 {
		t.Fatalf("got status=%q rev=%d, want extracted rev=1", r.Status(), r.Rev())
	}

	// Creating a rule directly as validated must fail.
	if _, err := a.NewRule(ctx, domain.NewRuleInput{
		Domain: "legacy",
		Area:   "AUTH",
		Title:  "Invalid direct validated rule",
		Status: domain.RuleValidated,
	}); err == nil {
		t.Fatalf("expected error when creating rule with status validated")
	}

	// Check passes and warns about extracted rule count.
	rep, err := a.Check(ctx)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !rep.OK {
		t.Fatalf("expected check OK for extracted rule, got findings=%+v", rep.Findings)
	}
	foundExtractedWarn := false
	for _, w := range rep.Warnings {
		if containsSubstr(w.Message, "1 extracted") {
			foundExtractedWarn = true
		}
	}
	if !foundExtractedWarn {
		t.Fatalf("expected validation warning mentioning '1 extracted', got warnings=%+v", rep.Warnings)
	}
}
