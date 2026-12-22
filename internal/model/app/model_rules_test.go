package app_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JLugagne/tropis/internal/model/app"
	"github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/model/outbound/yamlrepo"
)

// newTempModelApp creates an isolated temporary specification repository on disk
// with .tropis.yaml and all JSON schemas copied from the main repository.
func newTempModelApp(t *testing.T) (string, *app.App) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".tropis.yaml"), []byte("root: docs/specs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	schemaDir := filepath.Join(dir, "docs", "specs", "schema")
	if err := os.MkdirAll(schemaDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range testSchemas(t) {
		if err := os.WriteFile(filepath.Join(schemaDir, name+".json"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fixedNow := func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }
	return dir, app.New(app.Deps{Repo: yamlrepo.New(dir), Now: fixedNow})
}

func writeRepoFile(t *testing.T, root, rel, content string) string {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return full
}

func findFinding(findings []domain.Finding, code string) (domain.Finding, bool) {
	for _, f := range findings {
		if f.Code == code {
			return f, true
		}
	}
	return domain.Finding{}, false
}

func seedDomain(t *testing.T, a *app.App, dom domain.DomainDef, glossary domain.Glossary) {
	t.Helper()
	ctx := context.Background()
	if err := a.SaveDomain(ctx, dom); err != nil {
		t.Fatal(err)
	}
	if err := a.SaveGlossary(ctx, glossary); err != nil {
		t.Fatal(err)
	}
}

func makeValidatedRule(t *testing.T, data domain.RuleData, g domain.Glossary) *domain.Rule {
	t.Helper()
	if data.Rev == 0 {
		data.Rev = 1
	}
	r := domain.ReconstituteRule(data)
	sem := domain.HashRule(r)
	gh, err := domain.GlossaryHash(r.Terms(), g)
	if err != nil {
		t.Fatal(err)
	}
	r.Validate(sem, gh)
	return r
}

// @integration(MDL-DOM-001.S1#4d83c3b0)
func TestCheckRuleInDomainDirectoryWithMatchingPrefix(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g := domain.Glossary{
		Domain: "sharing",
		Terms:  []domain.Term{{Term: "Member", Definition: "A user in a workspace."}},
	}
	seedDomain(t, a, domain.DomainDef{
		Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing domain.",
	}, g)
	r := makeValidatedRule(t, domain.RuleData{
		ID: "SHR-ACL-001", Domain: "sharing", Title: "Sharing rule",
		Traceable: true, Statement: "Only a Member shares a document.", Terms: []string{"Member"},
	}, g)
	if err := a.SaveRule(ctx, r); err != nil {
		t.Fatal(err)
	}

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !report.OK {
		t.Fatalf("expected clean check, got findings: %+v", report.Findings)
	}
}

// @integration(MDL-DOM-001.S2#83e3a185)
func TestCheckCrossDomainFlowWithInteractionDiagram(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	gAccess := domain.Glossary{Domain: "access", Terms: []domain.Term{{Term: "Grant", Definition: "An access grant."}}}
	gSharing := domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Member", Definition: "A member."}}}

	seedDomain(t, a, domain.DomainDef{
		Domain: "access", Prefix: "ACC", Title: "Access", Description: "Access control.",
	}, gAccess)
	seedDomain(t, a, domain.DomainDef{
		Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing.",
		DependsOn: []string{"access"},
	}, gSharing)

	accRule := makeValidatedRule(t, domain.RuleData{
		ID: "ACC-AUT-001", Domain: "access", Title: "Check grant",
		Traceable: true, Statement: "Access verifies the grant.",
	}, gAccess)
	if err := a.SaveRule(ctx, accRule); err != nil {
		t.Fatal(err)
	}

	diagram := "sequenceDiagram\n  Sharing->>Access: CheckGrant\n  alt denied\n    Access-->>Sharing: ErrForbidden\n  else allowed\n    Access-->>Sharing: OK\n  end"
	shrRule := makeValidatedRule(t, domain.RuleData{
		ID: "SHR-ACL-001", Domain: "sharing", Title: "Share checks access",
		Traceable:   true,
		Statement:   "Sharing calls Access before sharing a document.",
		Links:       []domain.Link{{Type: domain.LinkDependsOn, Target: "ACC-AUT-001"}},
		Interaction: diagram,
	}, gSharing)
	if err := a.SaveRule(ctx, shrRule); err != nil {
		t.Fatal(err)
	}

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !report.OK {
		t.Fatalf("expected valid cross-domain rule with interaction diagram, got %+v", report.Findings)
	}
	desc, err := a.Describe(ctx, "SHR-ACL-001")
	if err != nil {
		t.Fatal(err)
	}
	gotDiagram := desc.Rule.Interaction()
	if !strings.Contains(gotDiagram, "Sharing") || !strings.Contains(gotDiagram, "Access") || !strings.Contains(gotDiagram, "ErrForbidden") {
		t.Fatalf("interaction diagram missing domains or error branch: %q", gotDiagram)
	}
}

// @integration(MDL-DOM-001.E1#2a7c958a)
func TestCheckFailsOnDomainDirectoryOrPrefixMismatch(t *testing.T) {
	ctx := context.Background()

	t.Run("domain field does not match directory", func(t *testing.T) {
		dir, a := newTempModelApp(t)
		seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Item", Definition: "Item."}}})
		seedDomain(t, a, domain.DomainDef{Domain: "access", Prefix: "ACC", Title: "Access", Description: "Access."}, domain.Glossary{Domain: "access", Terms: []domain.Term{{Term: "Grant", Definition: "Grant."}}})

		writeRepoFile(t, dir, "docs/specs/domains/access/rules/SHR-ACL-001.yaml",
			"id: SHR-ACL-001\ndomain: sharing\ntitle: Mismatched dir\nstatus: draft\nrev: 1\nstatement: Statement.\n")

		report, err := a.Check(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if report.OK {
			t.Fatal("expected check failure for domain/directory mismatch")
		}
		f, ok := findFinding(report.Findings, "DOMAIN_MISMATCH")
		if !ok {
			t.Fatalf("expected DOMAIN_MISMATCH finding, got %+v", report.Findings)
		}
		if !strings.Contains(f.Message, "SHR-ACL-001") || !strings.Contains(f.Message, "access") {
			t.Fatalf("finding message should name rule and expected domain, got %q", f.Message)
		}
	})

	t.Run("rule prefix does not match domain prefix", func(t *testing.T) {
		dir, a := newTempModelApp(t)
		seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Item", Definition: "Item."}}})

		writeRepoFile(t, dir, "docs/specs/domains/sharing/rules/ACC-ACL-001.yaml",
			"id: ACC-ACL-001\ndomain: sharing\ntitle: Mismatched prefix\nstatus: draft\nrev: 1\nstatement: Statement.\n")

		report, err := a.Check(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if report.OK {
			t.Fatal("expected check failure for prefix mismatch")
		}
		f, ok := findFinding(report.Findings, "PREFIX_MISMATCH")
		if !ok {
			t.Fatalf("expected PREFIX_MISMATCH finding, got %+v", report.Findings)
		}
		if !strings.Contains(f.Message, "ACC-ACL-001") || !strings.Contains(f.Message, "sharing") || !strings.Contains(f.Message, "SHR") {
			t.Fatalf("finding message should name rule and domain prefix, got %q", f.Message)
		}
	})
}

// @integration(MDL-DOM-001.E2#33093e0c)
func TestCheckFailsOnUnknownDomainDependency(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	seedDomain(t, a, domain.DomainDef{
		Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing.",
		DependsOn: []string{"nonexistent"},
	}, domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Item", Definition: "Item."}}})

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("expected check failure for unknown domain dependency")
	}
	f, ok := findFinding(report.Findings, "UNKNOWN_DEPENDENCY")
	if !ok {
		t.Fatalf("expected UNKNOWN_DEPENDENCY finding, got %+v", report.Findings)
	}
	if !strings.Contains(f.Message, "nonexistent") {
		t.Fatalf("finding message should name unknown dependency, got %q", f.Message)
	}
}

// @integration(MDL-FILE-001.S2#1ec78925)
func TestDescribeRendersViewFromCurrentYAMLContent(t *testing.T) {
	ctx := context.Background()
	dir, a := newTempModelApp(t)
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Item", Definition: "Item."}}})

	rel := "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml"
	writeRepoFile(t, dir, rel, "id: SHR-ACL-001\ndomain: sharing\ntitle: Original title\nstatus: draft\nrev: 1\nstatement: Original statement.\n")

	d1, err := a.Describe(ctx, "SHR-ACL-001")
	if err != nil {
		t.Fatal(err)
	}
	if d1.Rule.Statement() != "Original statement." {
		t.Fatalf("initial statement = %q", d1.Rule.Statement())
	}

	writeRepoFile(t, dir, rel, "id: SHR-ACL-001\ndomain: sharing\ntitle: Updated title\nstatus: draft\nrev: 1\nstatement: Updated statement from YAML.\n")

	d2, err := a.Describe(ctx, "SHR-ACL-001")
	if err != nil {
		t.Fatal(err)
	}
	if d2.Rule.Title() != "Updated title" || d2.Rule.Statement() != "Updated statement from YAML." {
		t.Fatalf("Describe did not render current YAML: title=%q statement=%q", d2.Rule.Title(), d2.Rule.Statement())
	}
}

// @integration(MDL-FILE-001.E1#12661d58)
func TestCheckFailsOnUnknownFieldInRuleYAML(t *testing.T) {
	ctx := context.Background()
	dir, a := newTempModelApp(t)
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Item", Definition: "Item."}}})

	writeRepoFile(t, dir, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml",
		"id: SHR-ACL-001\ndomain: sharing\ntitle: Rule\nstatus: draft\nrev: 1\nstatement: Statement.\nunknown_extra_field: surprise\n")

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("expected schema failure for unknown field")
	}
	f, ok := findFinding(report.Findings, "SCHEMA")
	if !ok {
		t.Fatalf("expected SCHEMA finding, got %+v", report.Findings)
	}
	if f.File != "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml" || (!strings.Contains(f.Message, "unknown_extra_field") && !strings.Contains(f.Field, "unknown_extra_field")) {
		t.Fatalf("expected schema finding naming field location, got %+v", f)
	}
}

// @integration(MDL-HASH-001.S3#8fcf83eb)
func TestHashesReturnsRuleAndUnitHashesWithoutModifyingFiles(t *testing.T) {
	ctx := context.Background()
	dir, a := newTempModelApp(t)
	g := domain.Glossary{Domain: "model", Terms: []domain.Term{{Term: "Rule", Definition: "A rule."}}}
	seedDomain(t, a, domain.DomainDef{Domain: "model", Prefix: "MDL", Title: "Model", Description: "Model."}, g)

	ruleYAML := "id: MDL-HASH-001\ndomain: model\ntitle: Hash rule\nstatus: draft\nrev: 1\nstatement: A rule has a hash.\nterms:\n  - Rule\ninvariants:\n  - id: MDL-HASH-001.I1\n    text: Eight hex chars.\nscenarios:\n  - id: MDL-HASH-001.S1\n    given: A rule.\n    when: Hash runs.\n    then: Hash prints.\n"
	fullPath := writeRepoFile(t, dir, "docs/specs/domains/model/rules/MDL-HASH-001.yaml", ruleYAML)
	before, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatal(err)
	}

	hv, err := a.Hashes(ctx, "MDL-HASH-001")
	if err != nil {
		t.Fatal(err)
	}
	if len(hv.Hash) != 8 || len(hv.GlossaryHash) != 8 {
		t.Fatalf("expected 8-char hashes, got %+v", hv)
	}
	if len(hv.Units["I1"]) != 8 || len(hv.Units["S1"]) != 8 {
		t.Fatalf("expected unit hashes for I1 and S1, got %+v", hv.Units)
	}
	after, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("Hashes must not modify files on disk")
	}
}

// @integration(MDL-HASH-001.E1#2722ef94)
func TestHashesFailsOnInvalidRuleYAML(t *testing.T) {
	ctx := context.Background()
	dir, a := newTempModelApp(t)
	seedDomain(t, a, domain.DomainDef{Domain: "model", Prefix: "MDL", Title: "Model", Description: "Model."}, domain.Glossary{Domain: "model", Terms: []domain.Term{{Term: "Rule", Definition: "A rule."}}})

	writeRepoFile(t, dir, "docs/specs/domains/model/rules/MDL-HASH-001.yaml", "id: [broken yaml\n")

	if _, err := a.Hashes(ctx, "MDL-HASH-001"); err == nil {
		t.Fatal("expected Hashes to return an error for invalid rule YAML")
	}
	if _, err := a.HashesOverride(ctx, "docs/specs/domains/model/rules/MDL-HASH-001.yaml", []byte("id: not-a-rule-id\n")); err == nil {
		t.Fatal("expected HashesOverride to return an error for invalid rule document")
	}
}

// @integration(MDL-HASH-002.S2#10521602)
func TestHashesIncludesScenarioS2WithSiblingUnits(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g := domain.Glossary{Domain: "model", Terms: []domain.Term{{Term: "Rule", Definition: "A rule."}}}
	seedDomain(t, a, domain.DomainDef{Domain: "model", Prefix: "MDL", Title: "Model", Description: "Model."}, g)

	s2 := domain.Scenario{ID: "MDL-HASH-002.S2", Given: "Need S2 hash.", When: "Hash runs.", Then: "Returns S2 hash."}
	r := domain.ReconstituteRule(domain.RuleData{
		ID: "MDL-HASH-002", Domain: "model", Title: "Unit hashes", Status: domain.RuleDraft, Rev: 1, Traceable: true,
		Statement:  "Each unit has a hash.",
		Invariants: []domain.Invariant{{ID: "MDL-HASH-002.I1", Text: "Unit hash."}},
		Scenarios: []domain.Scenario{
			{ID: "MDL-HASH-002.S1", Given: "S1.", When: "Edit.", Then: "Unchanged."},
			s2,
		},
		Errors: []domain.ErrorCase{{ID: "MDL-HASH-002.E1", When: "Orphan.", Response: "Fail."}},
	})
	if err := a.SaveRule(ctx, r); err != nil {
		t.Fatal(err)
	}

	hv, err := a.Hashes(ctx, "MDL-HASH-002")
	if err != nil {
		t.Fatal(err)
	}
	wantS2 := domain.HashScenario(s2)
	if hv.Units["S2"] != wantS2 {
		t.Fatalf("Units[S2] = %q, want %q", hv.Units["S2"], wantS2)
	}
	for _, k := range []string{"I1", "S1", "S2", "E1"} {
		if len(hv.Units[k]) != 8 {
			t.Fatalf("missing or invalid sibling unit hash %s: %+v", k, hv.Units)
		}
	}
}

// @integration(MDL-HASH-003.S1#552a0c98)
func TestCheckFreshValidatedRuleOpensNoReview(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g := domain.Glossary{Domain: "model", Terms: []domain.Term{{Term: "Rule", Definition: "A rule."}}}
	seedDomain(t, a, domain.DomainDef{Domain: "model", Prefix: "MDL", Title: "Model", Description: "Model."}, g)

	r := makeValidatedRule(t, domain.RuleData{
		ID: "MDL-HASH-003", Domain: "model", Title: "Fresh rule",
		Traceable: true, Statement: "Unchanged statement.", Terms: []string{"Rule"},
	}, g)
	if err := a.SaveRule(ctx, r); err != nil {
		t.Fatal(err)
	}

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !report.OK {
		t.Fatalf("expected clean check for fresh rule, got %+v", report.Findings)
	}
	desc, err := a.Describe(ctx, "MDL-HASH-003")
	if err != nil {
		t.Fatal(err)
	}
	if !desc.Fresh {
		t.Fatal("expected Describe.Fresh to be true")
	}
	ref, err := a.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(ref.InboxItems) != 0 {
		t.Fatalf("expected no review inbox items opened, got %d", len(ref.InboxItems))
	}
}

// @integration(MDL-HASH-003.S2#bf77388e)
func TestExternalStatementEditMakesValidatedRuleStaleAndReopensDraftWithChangeRequest(t *testing.T) {
	ctx := context.Background()
	dir, a := newTempModelApp(t)
	g := domain.Glossary{Domain: "model", Terms: []domain.Term{{Term: "Rule", Definition: "A rule."}}}
	seedDomain(t, a, domain.DomainDef{Domain: "model", Prefix: "MDL", Title: "Model", Description: "Model."}, g)

	r := makeValidatedRule(t, domain.RuleData{
		ID: "MDL-HASH-003", Domain: "model", Title: "Validated rule",
		Traceable: true, Statement: "Original normative statement.",
	}, g)
	if err := a.SaveRule(ctx, r); err != nil {
		t.Fatal(err)
	}

	// Simulate an external editor editing the statement while status remains validated.
	rel := "docs/specs/domains/model/rules/MDL-HASH-003.yaml"
	full := filepath.Join(dir, filepath.FromSlash(rel))
	raw, err := os.ReadFile(full)
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(raw), "Original normative statement.", "Externally edited statement.", 1)
	if err := os.WriteFile(full, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("expected check to report stale validated hash after external statement edit")
	}
	if _, ok := findFinding(report.Findings, "STALE_VALIDATED_HASH"); !ok {
		t.Fatalf("expected STALE_VALIDATED_HASH finding, got %+v", report.Findings)
	}

	// Reopen the stale rule as draft and record an open change_request targeting it.
	ref, err := a.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	staleRule := ref.RuleByID("MDL-HASH-003")
	if staleRule.IsFresh(domain.HashRule(staleRule), r.GlossaryHash()) {
		t.Fatal("edited rule must not be fresh")
	}
	staleRule.MarkDraft()
	if err := a.SaveRule(ctx, staleRule); err != nil {
		t.Fatal(err)
	}
	item, err := domain.NewInboxItem(domain.InboxData{
		ID: "INB-0001", Kind: domain.InboxChangeRequest, Targets: []string{"MDL-HASH-003"},
		OpenedBy: domain.AuthorAgent, AssignedTo: domain.AuthorHuman, Title: "Reopen MDL-HASH-003",
	}, "Semantic hash changed.", time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.SaveInboxItem(ctx, item); err != nil {
		t.Fatal(err)
	}

	reloaded, err := a.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.RuleByID("MDL-HASH-003").Status() != domain.RuleDraft {
		t.Fatalf("status = %s, want draft", reloaded.RuleByID("MDL-HASH-003").Status())
	}
	gotItem := reloaded.InboxByID("INB-0001")
	if gotItem == nil || gotItem.Kind() != domain.InboxChangeRequest || gotItem.Status() != domain.InboxOpen || len(gotItem.Targets()) != 1 || gotItem.Targets()[0] != "MDL-HASH-003" {
		t.Fatalf("unexpected change_request inbox item: %+v", gotItem)
	}
}

// @integration(MDL-HASH-003.E1#62707b9b)
func TestCheckFailsWhenValidatedRuleLacksValidatedOrGlossaryHash(t *testing.T) {
	ctx := context.Background()

	t.Run("missing validated_hash", func(t *testing.T) {
		_, a := newTempModelApp(t)
		g := domain.Glossary{Domain: "model", Terms: []domain.Term{{Term: "Rule", Definition: "A rule."}}}
		seedDomain(t, a, domain.DomainDef{Domain: "model", Prefix: "MDL", Title: "Model", Description: "Model."}, g)
		gh, _ := domain.GlossaryHash(nil, g)
		r := domain.ReconstituteRule(domain.RuleData{
			ID: "MDL-HASH-003", Domain: "model", Title: "No val hash",
			Status: domain.RuleValidated, Rev: 2, GlossaryHash: gh, Traceable: true, Statement: "Statement.",
		})
		if err := a.SaveRule(ctx, r); err != nil {
			t.Fatal(err)
		}
		report, err := a.Check(ctx)
		if err != nil {
			t.Fatal(err)
		}
		f, ok := findFinding(report.Findings, "MISSING_VALIDATED_HASH")
		if !ok || f.Field != "validated_hash" {
			t.Fatalf("expected MISSING_VALIDATED_HASH on field validated_hash, got %+v", report.Findings)
		}
	})

	t.Run("missing glossary_hash", func(t *testing.T) {
		_, a := newTempModelApp(t)
		g := domain.Glossary{Domain: "model", Terms: []domain.Term{{Term: "Rule", Definition: "A rule."}}}
		seedDomain(t, a, domain.DomainDef{Domain: "model", Prefix: "MDL", Title: "Model", Description: "Model."}, g)
		r := domain.ReconstituteRule(domain.RuleData{
			ID: "MDL-HASH-003", Domain: "model", Title: "No glossary hash",
			Status: domain.RuleValidated, Rev: 2, Traceable: true, Statement: "Statement.",
		})
		d := r.Data()
		d.ValidatedHash = domain.HashRule(r)
		if err := a.SaveRule(ctx, domain.ReconstituteRule(d)); err != nil {
			t.Fatal(err)
		}
		report, err := a.Check(ctx)
		if err != nil {
			t.Fatal(err)
		}
		f, ok := findFinding(report.Findings, "MISSING_GLOSSARY_HASH")
		if !ok || f.Field != "glossary_hash" {
			t.Fatalf("expected MISSING_GLOSSARY_HASH on field glossary_hash, got %+v", report.Findings)
		}
	})
}

// @integration(MDL-HASH-004.S1#9c001423)
func TestGlossaryDefinitionEditStalesGlossaryHashWithoutChangingSemanticOrUnitHashes(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g1 := domain.Glossary{
		Domain: "sharing",
		Terms:  []domain.Term{{Term: "Member", Definition: "A workspace member."}},
	}
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, g1)

	r := makeValidatedRule(t, domain.RuleData{
		ID: "SHR-ACL-001", Domain: "sharing", Title: "Member rule",
		Traceable: true, Statement: "A Member can share.", Terms: []string{"Member"},
		Scenarios: []domain.Scenario{{ID: "SHR-ACL-001.S1", Given: "Member.", When: "Share.", Then: "Shared."}},
	}, g1)
	if err := a.SaveRule(ctx, r); err != nil {
		t.Fatal(err)
	}
	origSem := domain.HashRule(r)
	origUnits := domain.UnitHashes(r)
	origValHash := r.ValidatedHash()

	// Edit only Member's definition in the glossary.
	g2 := domain.Glossary{
		Domain: "sharing",
		Terms:  []domain.Term{{Term: "Member", Definition: "An active workspace member with an account."}},
	}
	if err := a.SaveGlossary(ctx, g2); err != nil {
		t.Fatal(err)
	}

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("expected check to report STALE_GLOSSARY_HASH")
	}
	if _, ok := findFinding(report.Findings, "STALE_GLOSSARY_HASH"); !ok {
		t.Fatalf("expected STALE_GLOSSARY_HASH, got %+v", report.Findings)
	}
	if _, ok := findFinding(report.Findings, "STALE_VALIDATED_HASH"); ok {
		t.Fatalf("semantic hash must not be stale: %+v", report.Findings)
	}

	hv, err := a.Hashes(ctx, "SHR-ACL-001")
	if err != nil {
		t.Fatal(err)
	}
	if hv.Hash != origSem || hv.Units["S1"] != origUnits["S1"] {
		t.Fatalf("semantic/unit hashes changed on glossary edit: %+v", hv)
	}

	// Reopen as draft with change_request targeting the rule while keeping validated_hash intact.
	ref, err := a.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	rule := ref.RuleByID("SHR-ACL-001")
	rule.MarkDraft()
	if err := a.SaveRule(ctx, rule); err != nil {
		t.Fatal(err)
	}
	item, err := domain.NewInboxItem(domain.InboxData{
		ID: "INB-0001", Kind: domain.InboxChangeRequest, Targets: []string{"SHR-ACL-001"},
		OpenedBy: domain.AuthorAgent, AssignedTo: domain.AuthorHuman, Title: "Glossary definition changed",
	}, "Member definition changed.", time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.SaveInboxItem(ctx, item); err != nil {
		t.Fatal(err)
	}

	reloaded, err := a.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	gotRule := reloaded.RuleByID("SHR-ACL-001")
	if gotRule.Status() != domain.RuleDraft || gotRule.ValidatedHash() != origValHash {
		t.Fatalf("rule status=%s validated_hash=%s, want draft and %s", gotRule.Status(), gotRule.ValidatedHash(), origValHash)
	}
	gotItem := reloaded.InboxByID("INB-0001")
	if gotItem == nil || gotItem.Kind() != domain.InboxChangeRequest || gotItem.Targets()[0] != "SHR-ACL-001" {
		t.Fatalf("unexpected change_request item: %+v", gotItem)
	}
}

// @integration(MDL-HASH-004.S3#0502f492)
func TestEditingUnlistedGlossaryTermKeepsRuleGlossaryHashFresh(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g1 := domain.Glossary{
		Domain: "sharing",
		Terms: []domain.Term{
			{Term: "Member", Definition: "A workspace member."},
			{Term: "Visitor", Definition: "An external reader."},
		},
	}
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, g1)

	r := makeValidatedRule(t, domain.RuleData{
		ID: "SHR-ACL-001", Domain: "sharing", Title: "Member rule",
		Traceable: true, Statement: "A Member can share.", Terms: []string{"Member"},
	}, g1)
	if err := a.SaveRule(ctx, r); err != nil {
		t.Fatal(err)
	}

	// Edit only Visitor's definition; SHR-ACL-001 does not list Visitor.
	g2 := domain.Glossary{
		Domain: "sharing",
		Terms: []domain.Term{
			{Term: "Member", Definition: "A workspace member."},
			{Term: "Visitor", Definition: "An unauthenticated external guest."},
		},
	}
	if err := a.SaveGlossary(ctx, g2); err != nil {
		t.Fatal(err)
	}

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !report.OK {
		t.Fatalf("editing unlisted term must keep rule valid, got %+v", report.Findings)
	}
	desc, err := a.Describe(ctx, "SHR-ACL-001")
	if err != nil {
		t.Fatal(err)
	}
	if !desc.Fresh || desc.GlossaryHash != r.GlossaryHash() || desc.Rule.Status() != domain.RuleValidated {
		t.Fatalf("expected rule to stay validated and fresh, got fresh=%v hash=%s status=%s", desc.Fresh, desc.GlossaryHash, desc.Rule.Status())
	}
}

// @integration(MDL-HASH-004.S4#6328a931)
func TestRemovingGlossaryNotExclusionChangesGlossaryHashAndStalesRule(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g1 := domain.Glossary{
		Domain: "sharing",
		Terms: []domain.Term{
			{Term: "Member", Definition: "A workspace member.", Not: []string{"Visitor"}},
		},
	}
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, g1)

	r := makeValidatedRule(t, domain.RuleData{
		ID: "SHR-ACL-001", Domain: "sharing", Title: "Member rule",
		Traceable: true, Statement: "A Member can share.", Terms: []string{"Member"},
		Scenarios: []domain.Scenario{{ID: "SHR-ACL-001.S1", Given: "Member.", When: "Share.", Then: "Shared."}},
	}, g1)
	if err := a.SaveRule(ctx, r); err != nil {
		t.Fatal(err)
	}
	origSem := domain.HashRule(r)
	origUnits := domain.UnitHashes(r)

	// Remove Visitor from Member.Not.
	g2 := domain.Glossary{
		Domain: "sharing",
		Terms: []domain.Term{
			{Term: "Member", Definition: "A workspace member."},
		},
	}
	if err := a.SaveGlossary(ctx, g2); err != nil {
		t.Fatal(err)
	}

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := findFinding(report.Findings, "STALE_GLOSSARY_HASH"); !ok {
		t.Fatalf("expected STALE_GLOSSARY_HASH after removing not exclusion, got %+v", report.Findings)
	}
	hv, err := a.Hashes(ctx, "SHR-ACL-001")
	if err != nil {
		t.Fatal(err)
	}
	if hv.GlossaryHash == r.GlossaryHash() {
		t.Fatal("glossary hash must change when not exclusion is removed")
	}
	if hv.Hash != origSem || hv.Units["S1"] != origUnits["S1"] {
		t.Fatalf("semantic and unit hashes must stay unchanged: %+v", hv)
	}

	ref, err := a.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	rule := ref.RuleByID("SHR-ACL-001")
	rule.MarkDraft()
	if err := a.SaveRule(ctx, rule); err != nil {
		t.Fatal(err)
	}
	reloaded, err := a.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.RuleByID("SHR-ACL-001").Status() != domain.RuleDraft {
		t.Fatalf("status = %s, want draft", reloaded.RuleByID("SHR-ACL-001").Status())
	}
}

// @integration(MDL-HASH-004.E1#5d46b2cc)
func TestCheckFailsWhenValidatedRuleHasNoGlossaryHash(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g := domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Member", Definition: "A member."}}}
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, g)

	r := domain.ReconstituteRule(domain.RuleData{
		ID: "SHR-ACL-001", Domain: "sharing", Title: "Missing glossary hash",
		Status: domain.RuleValidated, Rev: 2, Traceable: true, Statement: "Statement.",
	})
	d := r.Data()
	d.ValidatedHash = domain.HashRule(r)
	if err := a.SaveRule(ctx, domain.ReconstituteRule(d)); err != nil {
		t.Fatal(err)
	}

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("expected check failure when glossary_hash is absent on validated rule")
	}
	f, ok := findFinding(report.Findings, "MISSING_GLOSSARY_HASH")
	if !ok {
		t.Fatalf("expected MISSING_GLOSSARY_HASH, got %+v", report.Findings)
	}
	if !strings.Contains(f.Message, "SHR-ACL-001") || !strings.Contains(f.Message, "glossary_hash") {
		t.Fatalf("finding message should name rule and absent glossary hash, got %q", f.Message)
	}
}

// @integration(MDL-ID-001.S1#b911b147)
func TestNewRuleAssignsNextSequentialNumber(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g := domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Member", Definition: "A member."}}}
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, g)

	for _, id := range []domain.RuleID{"SHR-ACL-001", "SHR-ACL-002"} {
		r, err := domain.NewRule(id, "sharing", "Rule "+string(id), "Statement.", time.Unix(0, 0))
		if err != nil {
			t.Fatal(err)
		}
		if err := a.SaveRule(ctx, r); err != nil {
			t.Fatal(err)
		}
	}

	created, err := a.NewRule(ctx, domain.NewRuleInput{Domain: "sharing", Area: "ACL", Title: "Third rule"})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != "SHR-ACL-003" {
		t.Fatalf("created.ID = %s, want SHR-ACL-003", created.ID)
	}
}

// @integration(MDL-ID-001.S2#d392074a)
func TestNewRuleDoesNotReuseDeprecatedIdentifier(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g := domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Member", Definition: "A member."}}}
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, g)

	r1, _ := domain.NewRule("SHR-ACL-001", "sharing", "Active rule", "Statement.", time.Unix(0, 0))
	r2 := domain.ReconstituteRule(domain.RuleData{
		ID: "SHR-ACL-002", Domain: "sharing", Title: "Old rule",
		Status: domain.RuleDeprecated, Rev: 2, Traceable: true, Statement: "Deprecated statement.",
	})
	if err := a.SaveRule(ctx, r1); err != nil {
		t.Fatal(err)
	}
	if err := a.SaveRule(ctx, r2); err != nil {
		t.Fatal(err)
	}

	created, err := a.NewRule(ctx, domain.NewRuleInput{Domain: "sharing", Area: "ACL", Title: "New rule"})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != "SHR-ACL-003" {
		t.Fatalf("created.ID = %s, want SHR-ACL-003 (must not reuse deprecated 002)", created.ID)
	}
	ref, err := a.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	dep := ref.RuleByID("SHR-ACL-002")
	if dep == nil || dep.Status() != domain.RuleDeprecated {
		t.Fatalf("deprecated rule must stay intact: %+v", dep)
	}
}

// @integration(MDL-ID-001.E1#dc79f2c4)
func TestCheckFailsOnDuplicateDocumentIdentifierNamingBothFiles(t *testing.T) {
	ctx := context.Background()
	dir, a := newTempModelApp(t)
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Item", Definition: "Item."}}})

	writeRepoFile(t, dir, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml",
		"id: SHR-ACL-001\ndomain: sharing\ntitle: First\nstatus: draft\nrev: 1\nstatement: First.\n")
	writeRepoFile(t, dir, "docs/specs/domains/sharing/rules/SHR-ACL-002.yaml",
		"id: SHR-ACL-001\ndomain: sharing\ntitle: Duplicate\nstatus: draft\nrev: 1\nstatement: Duplicate.\n")

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("expected duplicate identifier check failure")
	}
	f, ok := findFinding(report.Findings, "DUPLICATE_ID")
	if !ok {
		t.Fatalf("expected DUPLICATE_ID finding, got %+v", report.Findings)
	}
	if f.File != "docs/specs/domains/sharing/rules/SHR-ACL-002.yaml" || !strings.Contains(f.Message, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml") {
		t.Fatalf("DUPLICATE_ID finding must name both files, got %+v", f)
	}
}

// @integration(MDL-ING-001.S1#7191e3ad)
func TestCheckValidIngressWhenAuthorizationIsSubsetOfRules(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g := domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Item", Definition: "Item."}}}
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, g)

	for _, id := range []domain.RuleID{"SHR-ACL-001", "SHR-ACL-002"} {
		r := makeValidatedRule(t, domain.RuleData{
			ID: id, Domain: "sharing", Title: "Rule " + string(id), Traceable: true, Statement: "Statement.",
		}, g)
		if err := a.SaveRule(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	ing, err := domain.NewIngress(domain.IngressData{
		ID: "SHR-IN-001", Kind: "http", Operation: "POST /shares", Actor: "human",
		Rules:         []string{"SHR-ACL-001", "SHR-ACL-002"},
		Authorization: []string{"SHR-ACL-001"},
	}, time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.SaveIngress(ctx, "sharing", ing); err != nil {
		t.Fatal(err)
	}

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !report.OK {
		t.Fatalf("expected valid ingress, got %+v", report.Findings)
	}
}

// @integration(MDL-ING-001.S2#d9c26db3)
func TestCheckFailsWhenIngressAuthorizationRuleNotInRules(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g := domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Item", Definition: "Item."}}}
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, g)

	for _, id := range []domain.RuleID{"SHR-ACL-001", "SHR-ACL-002"} {
		r := makeValidatedRule(t, domain.RuleData{
			ID: id, Domain: "sharing", Title: "Rule " + string(id), Traceable: true, Statement: "Statement.",
		}, g)
		if err := a.SaveRule(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	ing := domain.ReconstituteIngress(domain.IngressData{
		ID: "SHR-IN-001", Kind: "http", Operation: "POST /shares", Actor: "human",
		Rules:         []string{"SHR-ACL-001"},
		Authorization: []string{"SHR-ACL-002"},
	})
	if err := a.SaveIngress(ctx, "sharing", ing); err != nil {
		t.Fatal(err)
	}

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("expected check failure when authorization rule is absent from rules")
	}
	f, ok := findFinding(report.Findings, "AUTHORIZATION_NOT_IN_RULES")
	if !ok {
		t.Fatalf("expected AUTHORIZATION_NOT_IN_RULES, got %+v", report.Findings)
	}
	if !strings.Contains(f.Message, "SHR-IN-001") || !strings.Contains(f.Message, "SHR-ACL-002") {
		t.Fatalf("finding must name ingress and unlisted rule, got %q", f.Message)
	}
}

// @integration(MDL-ING-001.E1#3ef525b5)
func TestCheckFailsWhenIngressPrefixDoesNotMatchDomain(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g := domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Item", Definition: "Item."}}}
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, g)

	r := makeValidatedRule(t, domain.RuleData{
		ID: "SHR-ACL-001", Domain: "sharing", Title: "Rule", Traceable: true, Statement: "Statement.",
	}, g)
	if err := a.SaveRule(ctx, r); err != nil {
		t.Fatal(err)
	}
	ing := domain.ReconstituteIngress(domain.IngressData{
		ID: "ACC-IN-001", Kind: "http", Operation: "POST /shares", Actor: "human",
		Rules: []string{"SHR-ACL-001"}, Authorization: []string{"SHR-ACL-001"},
	})
	if err := a.SaveIngress(ctx, "sharing", ing); err != nil {
		t.Fatal(err)
	}

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("expected check failure for ingress prefix mismatch")
	}
	f, ok := findFinding(report.Findings, "PREFIX_MISMATCH")
	if !ok {
		t.Fatalf("expected PREFIX_MISMATCH, got %+v", report.Findings)
	}
	if !strings.Contains(f.Message, "ACC-IN-001") || !strings.Contains(f.Message, "SHR") {
		t.Fatalf("finding must name ingress and expected prefix, got %q", f.Message)
	}
}

// @integration(MDL-ING-001.E2#bd8ed7cd)
func TestCheckFailsWhenIngressReferencesUnknownOrDisallowedRuleOrError(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	gSharing := domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Item", Definition: "Item."}}}
	gOther := domain.Glossary{Domain: "other", Terms: []domain.Term{{Term: "Thing", Definition: "Thing."}}}
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, gSharing)
	seedDomain(t, a, domain.DomainDef{Domain: "other", Prefix: "OTH", Title: "Other", Description: "Other."}, gOther)

	rShr := makeValidatedRule(t, domain.RuleData{
		ID: "SHR-ACL-001", Domain: "sharing", Title: "Sharing rule", Traceable: true, Statement: "Statement.",
		Errors: []domain.ErrorCase{{ID: "SHR-ACL-001.E1", When: "Denied.", Response: "403."}},
	}, gSharing)
	rOth := makeValidatedRule(t, domain.RuleData{
		ID: "OTH-GEN-001", Domain: "other", Title: "Other rule", Traceable: true, Statement: "Statement.",
	}, gOther)
	if err := a.SaveRule(ctx, rShr); err != nil {
		t.Fatal(err)
	}
	if err := a.SaveRule(ctx, rOth); err != nil {
		t.Fatal(err)
	}

	ing := domain.ReconstituteIngress(domain.IngressData{
		ID: "SHR-IN-001", Kind: "http", Operation: "POST /shares", Actor: "human",
		Rules:         []string{"SHR-ACL-001", "SHR-NO-999", "OTH-GEN-001"},
		Authorization: []string{"SHR-ACL-001"},
		Errors:        []string{"SHR-ACL-001.E99"},
	})
	if err := a.SaveIngress(ctx, "sharing", ing); err != nil {
		t.Fatal(err)
	}

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("expected check failures for invalid ingress references")
	}
	fUnknown, ok := findFinding(report.Findings, "UNKNOWN_RULE")
	if !ok || !strings.Contains(fUnknown.Message, "SHR-IN-001") || !strings.Contains(fUnknown.Message, "SHR-NO-999") {
		t.Fatalf("expected UNKNOWN_RULE naming ingress and rule, got %+v", report.Findings)
	}
	fDep, ok := findFinding(report.Findings, "DOMAIN_DEPENDENCY")
	if !ok || !strings.Contains(fDep.Message, "SHR-IN-001") || !strings.Contains(fDep.Message, "OTH-GEN-001") {
		t.Fatalf("expected DOMAIN_DEPENDENCY naming ingress and cross-domain rule, got %+v", report.Findings)
	}
	fErr, ok := findFinding(report.Findings, "UNKNOWN_ERROR_UNIT")
	if !ok || !strings.Contains(fErr.Message, "SHR-IN-001") || !strings.Contains(fErr.Message, "SHR-ACL-001.E99") {
		t.Fatalf("expected UNKNOWN_ERROR_UNIT naming ingress and error unit, got %+v", report.Findings)
	}
}

// @integration(MDL-LINK-001.S2#296329ef)
func TestCheckFailsWithSuspectLinkNamingSourceTargetAndType(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g := domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Item", Definition: "Item."}}}
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, g)

	r := domain.ReconstituteRule(domain.RuleData{
		ID: "SHR-ACL-001", Domain: "sharing", Title: "Broken link",
		Status: domain.RuleDraft, Rev: 1, Traceable: true, Statement: "Statement.",
		Links: []domain.Link{{Type: domain.LinkDependsOn, Target: "SHR-ACL-999"}},
	})
	if err := a.SaveRule(ctx, r); err != nil {
		t.Fatal(err)
	}

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("expected check failure for suspect link")
	}
	f, ok := findFinding(report.Findings, "SUSPECT_LINK")
	if !ok {
		t.Fatalf("expected SUSPECT_LINK finding, got %+v", report.Findings)
	}
	if !strings.Contains(f.Message, "SHR-ACL-001") || !strings.Contains(f.Message, "SHR-ACL-999") || !strings.Contains(f.Message, "depends_on") {
		t.Fatalf("SUSPECT_LINK must name source, target and link type, got %q", f.Message)
	}
}

// @integration(MDL-LINK-001.E1#413d0894)
func TestCheckSuspectLinkDiagnosticForUnknownTarget(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g := domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Item", Definition: "Item."}}}
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, g)

	r := domain.ReconstituteRule(domain.RuleData{
		ID: "SHR-ACL-001", Domain: "sharing", Title: "Broken decision link",
		Status: domain.RuleDraft, Rev: 1, Traceable: true, Statement: "Statement.",
		Links: []domain.Link{{Type: domain.LinkRelatesTo, Target: "ADR-9999"}},
	})
	if err := a.SaveRule(ctx, r); err != nil {
		t.Fatal(err)
	}

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("expected suspect link failure")
	}
	f, ok := findFinding(report.Findings, "SUSPECT_LINK")
	if !ok || !strings.Contains(f.Message, "ADR-9999") {
		t.Fatalf("expected SUSPECT_LINK diagnostic naming ADR-9999, got %+v", report.Findings)
	}
}

// @integration(MDL-STAT-001.S1#48c627dd)
func TestNewRuleSavesAsDraftWithRev1(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Item", Definition: "Item."}}})

	created, err := a.NewRule(ctx, domain.NewRuleInput{Domain: "sharing", Area: "ACL", Title: "Brand new rule"})
	if err != nil {
		t.Fatal(err)
	}
	ref, err := a.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	r := ref.RuleByID(created.ID)
	if r == nil {
		t.Fatalf("saved rule %s not found after reload", created.ID)
	}
	if r.Status() != domain.RuleDraft || r.Rev() != 1 {
		t.Fatalf("new rule status=%s rev=%d, want draft and 1", r.Status(), r.Rev())
	}
}

// @integration(MDL-STAT-001.S3#de90bf28)
func TestNormativeChangeToValidatedRuleTransitionsToDraftAndOpensChangeRequest(t *testing.T) {
	ctx := context.Background()
	dir, a := newTempModelApp(t)
	g := domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Item", Definition: "Item."}}}
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, g)

	r := makeValidatedRule(t, domain.RuleData{
		ID: "SHR-ACL-001", Domain: "sharing", Title: "Access rule",
		Traceable: true, Statement: "Only owners delete items.",
	}, g)
	if err := a.SaveRule(ctx, r); err != nil {
		t.Fatal(err)
	}

	rel := "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml"
	raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	modified := []byte(strings.Replace(string(raw), "Only owners delete items.", "Owners and admins delete items.", 1))
	overrideReport, err := a.CheckOverride(ctx, rel, modified)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := findFinding(overrideReport.Findings, "STALE_VALIDATED_HASH"); !ok {
		t.Fatalf("expected STALE_VALIDATED_HASH on normative change, got %+v", overrideReport.Findings)
	}

	// Persist the normative change with status reopened to draft and an open change_request.
	d := r.Data()
	d.Statement = "Owners and admins delete items."
	updated := domain.ReconstituteRule(d)
	updated.MarkDraft()
	if err := a.SaveRule(ctx, updated); err != nil {
		t.Fatal(err)
	}
	cr, err := domain.NewInboxItem(domain.InboxData{
		ID: "INB-0001", Kind: domain.InboxChangeRequest, Targets: []string{"SHR-ACL-001"},
		OpenedBy: domain.AuthorHuman, AssignedTo: domain.AuthorHuman, Title: "Review SHR-ACL-001 change",
	}, "Normative statement updated.", time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.SaveInboxItem(ctx, cr); err != nil {
		t.Fatal(err)
	}

	ref, err := a.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if ref.RuleByID("SHR-ACL-001").Status() != domain.RuleDraft {
		t.Fatalf("status = %s, want draft", ref.RuleByID("SHR-ACL-001").Status())
	}
	gotCR := ref.InboxByID("INB-0001")
	if gotCR == nil || gotCR.Kind() != domain.InboxChangeRequest || gotCR.Status() != domain.InboxOpen {
		t.Fatalf("expected open change_request inbox item, got %+v", gotCR)
	}
}

// @integration(MDL-STAT-001.E1#ae50ee89)
func TestCheckFailsAgainstSchemaForDisallowedRuleStatus(t *testing.T) {
	ctx := context.Background()
	dir, a := newTempModelApp(t)
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Item", Definition: "Item."}}})

	writeRepoFile(t, dir, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml",
		"id: SHR-ACL-001\ndomain: sharing\ntitle: Bad status\nstatus: approved\nrev: 1\nstatement: Statement.\n")

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("expected schema failure for disallowed status value")
	}
	f, ok := findFinding(report.Findings, "SCHEMA")
	if !ok {
		t.Fatalf("expected SCHEMA finding, got %+v", report.Findings)
	}
	if !strings.Contains(f.Field, "status") && !strings.Contains(f.Message, "status") {
		t.Fatalf("expected SCHEMA finding about status, got %+v", f)
	}
}

// @integration(MDL-TERM-001.S1#55bdf742)
func TestCheckAndDescribeResolveDefinedGlossaryTerm(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g := domain.Glossary{
		Domain: "sharing",
		Terms: []domain.Term{
			{Term: "Member", Definition: "A user belonging to a shared workspace.", Not: []string{"Visitor"}},
		},
	}
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, g)

	r := makeValidatedRule(t, domain.RuleData{
		ID: "SHR-ACL-001", Domain: "sharing", Title: "Member access",
		Traceable: true, Statement: "Each Member sees shared folders.", Terms: []string{"Member"},
	}, g)
	if err := a.SaveRule(ctx, r); err != nil {
		t.Fatal(err)
	}

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !report.OK {
		t.Fatalf("expected clean check for defined term, got %+v", report.Findings)
	}
	desc, err := a.Describe(ctx, "SHR-ACL-001")
	if err != nil {
		t.Fatal(err)
	}
	if len(desc.Terms) != 1 || desc.Terms[0].Term != "Member" || desc.Terms[0].Definition != "A user belonging to a shared workspace." {
		t.Fatalf("Describe did not include Member definition: %+v", desc.Terms)
	}
}

// @integration(MDL-TERM-001.S3#3de620eb)
func TestCheckFailsOnDuplicateGlossaryTerm(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g := domain.Glossary{
		Domain: "sharing",
		Terms: []domain.Term{
			{Term: "Member", Definition: "First definition."},
			{Term: "Member", Definition: "Second definition."},
		},
	}
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."}, g)

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("expected check failure for duplicate glossary term")
	}
	f, ok := findFinding(report.Findings, "DUPLICATE_TERM")
	if !ok || !strings.Contains(f.Message, "Member") {
		t.Fatalf("expected DUPLICATE_TERM naming Member, got %+v", report.Findings)
	}
}

// @integration(MDL-TERM-001.E1#a4131057)
func TestCheckFailsWhenRuleTermIsNotInItsDomainGlossary(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	seedDomain(t, a, domain.DomainDef{Domain: "sharing", Prefix: "SHR", Title: "Sharing", Description: "Sharing."},
		domain.Glossary{Domain: "sharing", Terms: []domain.Term{{Term: "Member", Definition: "A member."}}})
	seedDomain(t, a, domain.DomainDef{Domain: "access", Prefix: "ACC", Title: "Access", Description: "Access."},
		domain.Glossary{Domain: "access", Terms: []domain.Term{{Term: "Token", Definition: "An auth token."}}})

	// Token exists in access glossary, not in sharing glossary.
	r := domain.ReconstituteRule(domain.RuleData{
		ID: "SHR-ACL-001", Domain: "sharing", Title: "Cross-glossary term",
		Status: domain.RuleDraft, Rev: 1, Traceable: true, Statement: "Uses Token.", Terms: []string{"Token"},
	})
	if err := a.SaveRule(ctx, r); err != nil {
		t.Fatal(err)
	}

	report, err := a.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("expected check failure when term is absent from rule domain glossary")
	}
	f, ok := findFinding(report.Findings, "UNKNOWN_TERM")
	if !ok {
		t.Fatalf("expected UNKNOWN_TERM finding, got %+v", report.Findings)
	}
	if !strings.Contains(f.Message, "SHR-ACL-001") || !strings.Contains(f.Message, "Token") {
		t.Fatalf("UNKNOWN_TERM must name rule ID and term, got %q", f.Message)
	}
}

// @integration(MDL-VAL-001.S3#2d193ceb)
func TestHashesProducesAuthoritativeTagHashesForRule(t *testing.T) {
	ctx := context.Background()
	_, a := newTempModelApp(t)
	g := domain.Glossary{Domain: "model", Terms: []domain.Term{{Term: "Rule", Definition: "A rule."}}}
	seedDomain(t, a, domain.DomainDef{Domain: "model", Prefix: "MDL", Title: "Model", Description: "Model."}, g)

	r := domain.ReconstituteRule(domain.RuleData{
		ID: "MDL-VAL-001", Domain: "model", Title: "Human validation",
		Status: domain.RuleDraft, Rev: 1, Traceable: true, Statement: "CLI computes hashes.",
		Terms:     []string{"Rule"},
		Scenarios: []domain.Scenario{{ID: "MDL-VAL-001.S3", Given: "Need tag hash.", When: "Run hash.", Then: "Output gives hash."}},
	})
	if err := a.SaveRule(ctx, r); err != nil {
		t.Fatal(err)
	}

	hv, err := a.Hashes(ctx, "MDL-VAL-001")
	if err != nil {
		t.Fatal(err)
	}
	wantRuleHash := domain.HashRule(r)
	wantGlossaryHash, err := domain.GlossaryHash(r.Terms(), g)
	if err != nil {
		t.Fatal(err)
	}
	wantUnitHash := domain.UnitHashes(r)["S3"]
	if hv.Hash != wantRuleHash || hv.GlossaryHash != wantGlossaryHash || hv.Units["S3"] != wantUnitHash {
		t.Fatalf("Hashes() = %+v, want hash=%s glossary=%s S3=%s", hv, wantRuleHash, wantGlossaryHash, wantUnitHash)
	}
}
