package app_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/JLugagne/tropis/internal/traceability/app"
	"github.com/JLugagne/tropis/internal/traceability/domain"
	"github.com/JLugagne/tropis/internal/traceability/domain/modelport"
	"github.com/JLugagne/tropis/internal/traceability/domain/modelport/modelporttest"
	"github.com/JLugagne/tropis/internal/traceability/domain/sourcescan/sourcescantest"
)

const (
	ruleHash    = "a1b2c3d4"
	s1Hash      = "11223344"
	s2Hash      = "99aabbcc"
	e1Hash      = "55667788"
	i1Hash      = "deadbeef"
	ingressHash = "cafebabe"
)

func baseConfig() modelport.Config {
	return modelport.Config{
		Root:               "docs/specs",
		Tags:               []string{"implements", "test", "integration", "e2e", "contract"},
		Verify:             []string{"test", "integration"},
		VerifyMode:         "any",
		RuleImplementation: true,
		ScanExclude:        []string{".git", "docs/specs"},
	}
}

func scenario(suffix, hash string, verify ...string) modelport.UnitView {
	return modelport.UnitView{ID: "SHR-ACL-012." + suffix, Suffix: suffix, Kind: "scenario", Verify: verify, Hash: hash}
}

func errorUnit(suffix, hash string, verify ...string) modelport.UnitView {
	return modelport.UnitView{ID: "SHR-ACL-012." + suffix, Suffix: suffix, Kind: "error", Verify: verify, Hash: hash}
}

func invariant(suffix, hash string) modelport.UnitView {
	return modelport.UnitView{ID: "SHR-ACL-012." + suffix, Suffix: suffix, Kind: "invariant", Hash: hash}
}

func rule(units ...modelport.UnitView) modelport.RuleView {
	return modelport.RuleView{
		ID:        "SHR-ACL-012",
		Kind:      "rule",
		Status:    "validated",
		Rev:       3,
		Traceable: true,
		Hash:      ruleHash,
		Units:     units,
	}
}

func tag(kind, target, hash string, line int) domain.Tag {
	doc, unit := target, ""
	if i := strings.Index(target, "."); i >= 0 {
		doc, unit = target[:i], target[i+1:]
	}
	return domain.Tag{Kind: kind, Document: doc, Unit: unit, Hash: hash, File: "src/service.go", Line: line}
}

func verifyApp(t *testing.T, snap *modelport.Snapshot, tags []domain.Tag, malformed []domain.MalformedTag) *domain.Report {
	t.Helper()
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*modelport.Snapshot, error) { return snap, nil },
	}
	scanner := &sourcescantest.MockScanner{
		ScanFn: func(ctx context.Context, tropisRoot string, exclude []string, kinds []string) ([]domain.Tag, []domain.MalformedTag, []domain.Warning, error) {
			if tropisRoot != snap.Config.Root {
				t.Errorf("scanner tropisRoot = %q, want %q", tropisRoot, snap.Config.Root)
			}
			return tags, malformed, nil, nil
		},
	}
	a := app.New(app.Deps{Model: model, Scanner: scanner})
	report, err := a.Verify(context.Background())
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	return report
}

func findRow(report *domain.Report, doc, unit, kind string) *domain.Row {
	for i := range report.Documents {
		d := &report.Documents[i]
		if d.ID != doc {
			continue
		}
		for j := range d.Rows {
			r := &d.Rows[j]
			if r.Unit == unit && r.Kind == kind {
				return r
			}
		}
	}
	return nil
}

func countRows(report *domain.Report, doc string, status domain.Status) int {
	n := 0
	for _, d := range report.Documents {
		if d.ID != doc {
			continue
		}
		for _, r := range d.Rows {
			if r.Status == status {
				n++
			}
		}
	}
	return n
}

func findIssue(report *domain.Report, kind, doc, unit string) *domain.Issue {
	for i := range report.Issues {
		is := &report.Issues[i]
		if is.Kind == kind && is.Document == doc && is.Unit == unit {
			return is
		}
	}
	return nil
}

// @test(TRC-COV-001.S1#2ca4a82a)
func TestVerifyCleanRepositoryOK(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule(invariant("I1", i1Hash), scenario("S1", s1Hash), errorUnit("E1", e1Hash))},
	}
	tags := []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 10),
		tag("test", "SHR-ACL-012.S1", s1Hash, 20),
		tag("integration", "SHR-ACL-012.E1", e1Hash, 30),
	}
	report := verifyApp(t, snap, tags, nil)
	if !report.OK {
		t.Fatalf("report OK = false, issues=%+v docs=%+v", report.Issues, report.Documents)
	}
	if len(report.Issues) != 0 {
		t.Fatalf("unexpected issues: %+v", report.Issues)
	}
	implRow := findRow(report, "SHR-ACL-012", "", "implements")
	if implRow == nil || implRow.Status != domain.StatusOK || len(implRow.Locations) != 1 || implRow.Locations[0].Line != 10 {
		t.Fatalf("implementation row = %+v", implRow)
	}
	if !implRow.Required {
		t.Fatal("implementation row must be required")
	}
	s1Row := findRow(report, "SHR-ACL-012", "S1", "test")
	if s1Row == nil || s1Row.Status != domain.StatusOK || s1Row.Locations[0].Line != 20 {
		t.Fatalf("S1 row = %+v", s1Row)
	}
	e1Row := findRow(report, "SHR-ACL-012", "E1", "integration")
	if e1Row == nil || e1Row.Status != domain.StatusOK || e1Row.Locations[0].Line != 30 {
		t.Fatalf("E1 row = %+v", e1Row)
	}
	reportDoc := report.Documents[0]
	if reportDoc.Status != "validated" || reportDoc.Rev != 3 || reportDoc.Hash != ruleHash || reportDoc.Kind != "rule" || !reportDoc.OK {
		t.Fatalf("document report = %+v", reportDoc)
	}
}

// @test(TRC-COV-001.S2#ec1b1318)
func TestVerifyMissingImplementation(t *testing.T) {
	snap := &modelport.Snapshot{Config: baseConfig(), Rules: []modelport.RuleView{rule()}}
	report := verifyApp(t, snap, nil, nil)
	if report.OK {
		t.Fatal("report must fail")
	}
	row := findRow(report, "SHR-ACL-012", "", "implements")
	if row == nil || row.Status != domain.StatusMissing || !row.Required {
		t.Fatalf("row = %+v", row)
	}
	if report.MissingCount != 1 {
		t.Fatalf("MissingCount = %d, want 1", report.MissingCount)
	}
}

// @test(TRC-COV-001.S7#7ec8c75a, TRC-COV-002.S5#525b657e)
func TestVerifyTraceableFalseHasNoMissing(t *testing.T) {
	r := rule(invariant("I1", i1Hash), scenario("S1", s1Hash), errorUnit("E1", e1Hash))
	r.Traceable = false
	snap := &modelport.Snapshot{Config: baseConfig(), Rules: []modelport.RuleView{r}}
	report := verifyApp(t, snap, nil, nil)
	if !report.OK {
		t.Fatalf("report OK = false, docs=%+v issues=%+v", report.Documents, report.Issues)
	}
	if len(report.Documents) != 1 || len(report.Documents[0].Rows) != 0 {
		t.Fatalf("unexpected rows: %+v", report.Documents)
	}
}

// @test(TRC-COV-002.S1#318f8c76)
func TestVerifyMissingExplicitUnitKind(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule(scenario("S1", s1Hash, "test", "e2e"))},
	}
	tags := []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 1),
		tag("test", "SHR-ACL-012.S1", s1Hash, 2),
	}
	report := verifyApp(t, snap, tags, nil)
	if report.OK {
		t.Fatal("report must fail")
	}
	testRow := findRow(report, "SHR-ACL-012", "S1", "test")
	if testRow == nil || testRow.Status != domain.StatusOK {
		t.Fatalf("test row = %+v", testRow)
	}
	e2eRow := findRow(report, "SHR-ACL-012", "S1", "e2e")
	if e2eRow == nil || e2eRow.Status != domain.StatusMissing || !e2eRow.Required {
		t.Fatalf("e2e row = %+v", e2eRow)
	}
}

// @test(TRC-COV-002.S2#bea66589)
func TestVerifyDefaultAnyMode(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule(scenario("S1", s1Hash))},
	}
	tags := []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 1),
		tag("integration", "SHR-ACL-012.S1", s1Hash, 2),
	}
	report := verifyApp(t, snap, tags, nil)
	if !report.OK {
		t.Fatalf("report OK = false, docs=%+v issues=%+v", report.Documents, report.Issues)
	}
	row := findRow(report, "SHR-ACL-012", "S1", "integration")
	if row == nil || row.Status != domain.StatusOK {
		t.Fatalf("integration row = %+v", row)
	}
}

func TestVerifyDefaultAllMode(t *testing.T) {
	cfg := baseConfig()
	cfg.VerifyMode = "all"
	snap := &modelport.Snapshot{
		Config: cfg,
		Rules:  []modelport.RuleView{rule(scenario("S1", s1Hash))},
	}
	tags := []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 1),
		tag("test", "SHR-ACL-012.S1", s1Hash, 2),
	}
	report := verifyApp(t, snap, tags, nil)
	if report.OK {
		t.Fatal("report must fail")
	}
	row := findRow(report, "SHR-ACL-012", "S1", "integration")
	if row == nil || row.Status != domain.StatusMissing {
		t.Fatalf("integration row = %+v", row)
	}
}

// @test(TRC-COV-002.E1#0de394e2)
func TestVerifyDefaultAnyModeMissingRow(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule(scenario("S1", s1Hash))},
	}
	tags := []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 1),
	}
	report := verifyApp(t, snap, tags, nil)
	if report.OK {
		t.Fatal("report must fail")
	}
	row := findRow(report, "SHR-ACL-012", "S1", "test|integration")
	if row == nil || row.Status != domain.StatusMissing || !row.Required {
		t.Fatalf("missing row = %+v", row)
	}
	if report.MissingCount != 1 {
		t.Fatalf("MissingCount = %d, want 1", report.MissingCount)
	}
}

// @test(TRC-STALE-001.E1#4d67b5e8)
func TestVerifyStaleTag(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule(scenario("S1", s1Hash))},
	}
	tags := []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 1),
		tag("test", "SHR-ACL-012.S1", "00000000", 7),
	}
	report := verifyApp(t, snap, tags, nil)
	if report.OK {
		t.Fatal("report must fail on stale tag")
	}
	row := findRow(report, "SHR-ACL-012", "S1", "test")
	if row == nil || row.Status != domain.StatusStale {
		t.Fatalf("row = %+v", row)
	}
	if row.OldHash != "00000000" || row.CurrentHash != s1Hash {
		t.Fatalf("hashes = %q -> %q", row.OldHash, row.CurrentHash)
	}
	if len(row.Locations) != 1 || row.Locations[0].File != "src/service.go" || row.Locations[0].Line != 7 {
		t.Fatalf("locations = %+v", row.Locations)
	}
	if report.StaleCount != 1 {
		t.Fatalf("StaleCount = %d, want 1", report.StaleCount)
	}
}

// @test(TRC-STALE-001.S1#fcdaab1b)
func TestVerifyStaleSiblingOnlyInvalidatesThatUnit(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule(scenario("S1", s1Hash), scenario("S2", s2Hash))},
	}
	tags := []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 1),
		tag("test", "SHR-ACL-012.S1", s1Hash, 2),
		tag("test", "SHR-ACL-012.S2", "00000000", 3),
	}
	report := verifyApp(t, snap, tags, nil)
	if report.OK {
		t.Fatal("report must fail")
	}
	impl := findRow(report, "SHR-ACL-012", "", "implements")
	if impl == nil || impl.Status != domain.StatusOK {
		t.Fatalf("implements row = %+v", impl)
	}
	s1 := findRow(report, "SHR-ACL-012", "S1", "test")
	if s1 == nil || s1.Status != domain.StatusOK {
		t.Fatalf("S1 row = %+v", s1)
	}
	s2 := findRow(report, "SHR-ACL-012", "S2", "test")
	if s2 == nil || s2.Status != domain.StatusStale || s2.CurrentHash != s2Hash {
		t.Fatalf("S2 row = %+v", s2)
	}
}

func TestVerifyFreshSiblingWithStaleTagEmitsStaleIssue(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule(scenario("S1", s1Hash))},
	}
	tags := []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 1),
		tag("integration", "SHR-ACL-012.S1", s1Hash, 2),
		tag("test", "SHR-ACL-012.S1", "00000000", 3),
	}
	report := verifyApp(t, snap, tags, nil)
	if report.OK {
		t.Fatal("report must fail")
	}
	issue := findIssue(report, "stale", "SHR-ACL-012", "S1")
	if issue == nil || issue.TagKind != "test" || issue.OldHash != "00000000" || issue.CurrentHash != s1Hash || issue.Line != 3 {
		t.Fatalf("stale issue = %+v", issue)
	}
}

// @test(TRC-ORPHAN-001.S1#7a1bc2c5, TRC-ORPHAN-001.S2#5e9b9f7b, TRC-ORPHAN-001.E1#5d34b86a)
func TestVerifyOrphanDocumentAndUnit(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule(scenario("S1", s1Hash))},
	}
	tags := []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 1),
		tag("test", "SHR-ACL-012.S1", s1Hash, 2),
		tag("test", "UNK-XX-999.S1", "", 3),
		tag("test", "SHR-ACL-012.S9", "", 4),
	}
	report := verifyApp(t, snap, tags, nil)
	if report.OK {
		t.Fatal("report must fail")
	}
	if report.OrphanCount != 2 {
		t.Fatalf("OrphanCount = %d, want 2", report.OrphanCount)
	}
	docIssue := findIssue(report, "orphan", "UNK-XX-999", "S1")
	if docIssue == nil || docIssue.File != "src/service.go" || docIssue.Line != 3 || docIssue.Target != "UNK-XX-999.S1" {
		t.Fatalf("orphan doc issue = %+v", docIssue)
	}
	unitIssue := findIssue(report, "orphan", "SHR-ACL-012", "S9")
	if unitIssue == nil || unitIssue.File != "src/service.go" || unitIssue.Line != 4 || unitIssue.Target != "SHR-ACL-012.S9" || !strings.Contains(unitIssue.Message, "unknown unit") {
		t.Fatalf("orphan unit issue = %+v", unitIssue)
	}
}

// @test(TRC-COV-001.S6#0bf7989c, TRC-ORPHAN-001.S3#24c6f2fa)
func TestVerifyDeprecatedRuleIssue(t *testing.T) {
	r := rule(scenario("S1", s1Hash))
	r.Status = "deprecated"
	snap := &modelport.Snapshot{Config: baseConfig(), Rules: []modelport.RuleView{r}}
	tags := []domain.Tag{tag("implements", "SHR-ACL-012", ruleHash, 2)}
	report := verifyApp(t, snap, tags, nil)
	if report.OK {
		t.Fatal("report must fail")
	}
	if report.DeprecatedCount != 1 {
		t.Fatalf("DeprecatedCount = %d, want 1", report.DeprecatedCount)
	}
	issue := findIssue(report, "deprecated", "SHR-ACL-012", "")
	if issue == nil || issue.Line != 2 || issue.File != "src/service.go" {
		t.Fatalf("deprecated issue = %+v", issue)
	}
	if len(report.Documents) != 0 {
		t.Fatalf("deprecated rule must not appear in documents: %+v", report.Documents)
	}
}

// @test(TRC-COV-001.S3#54cf2730)
func TestVerifyIngressRequiredImplementationMissing(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule()},
		Ingresses: []modelport.IngressView{
			{ID: "SHR-IN-001", Kind: "ingress", Status: "validated", Hash: ingressHash, Rules: []string{"SHR-ACL-012"}},
		},
	}
	tags := []domain.Tag{tag("implements", "SHR-ACL-012", ruleHash, 1)}
	report := verifyApp(t, snap, tags, nil)
	if report.OK {
		t.Fatal("report must fail")
	}
	row := findRow(report, "SHR-IN-001", "", "implements")
	if row == nil || row.Status != domain.StatusMissing || !row.Required {
		t.Fatalf("ingress row = %+v", row)
	}
	if report.MissingCount != 1 {
		t.Fatalf("MissingCount = %d, want 1", report.MissingCount)
	}
}

func TestVerifyIngressFreshImplementationOK(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule()},
		Ingresses: []modelport.IngressView{
			{ID: "SHR-IN-001", Kind: "ingress", Status: "validated", Hash: ingressHash, Rules: []string{"SHR-ACL-012"}},
		},
	}
	tags := []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 1),
		tag("implements", "SHR-IN-001", ingressHash, 2),
	}
	report := verifyApp(t, snap, tags, nil)
	if !report.OK {
		t.Fatalf("report OK = false, docs=%+v issues=%+v", report.Documents, report.Issues)
	}
	row := findRow(report, "SHR-IN-001", "", "implements")
	if row == nil || row.Status != domain.StatusOK || !row.Required {
		t.Fatalf("ingress row = %+v", row)
	}
}

func TestVerifyIngressNotRequiredWhenRuleDraft(t *testing.T) {
	r := rule()
	r.Status = "draft"
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{r},
		Ingresses: []modelport.IngressView{
			{ID: "SHR-IN-001", Kind: "ingress", Status: "validated", Hash: ingressHash, Rules: []string{"SHR-ACL-012"}},
		},
	}
	report := verifyApp(t, snap, nil, nil)
	if !report.OK {
		t.Fatalf("report OK = false, docs=%+v issues=%+v", report.Documents, report.Issues)
	}
	if len(report.Documents) != 0 {
		t.Fatalf("draft rule and optional ingress must not produce document rows: %+v", report.Documents)
	}
}

func TestVerifyDraftRuleStaleTagNoMissing(t *testing.T) {
	r := rule(scenario("S1", s1Hash))
	r.Status = "draft"
	snap := &modelport.Snapshot{Config: baseConfig(), Rules: []modelport.RuleView{r}}
	tags := []domain.Tag{tag("test", "SHR-ACL-012.S1", "00000000", 3)}
	report := verifyApp(t, snap, tags, nil)
	if report.OK {
		t.Fatal("report must fail for stale draft tag")
	}
	if report.MissingCount != 0 {
		t.Fatalf("MissingCount = %d, want 0", report.MissingCount)
	}
	issue := findIssue(report, "stale", "SHR-ACL-012", "S1")
	if issue == nil || issue.Line != 3 {
		t.Fatalf("stale issue = %+v", issue)
	}
	doc := findDoc(report, "SHR-ACL-012")
	if doc == nil || len(doc.Rows) != 0 || doc.OK {
		t.Fatalf("draft document report = %+v", doc)
	}
}

// @test(TRC-COV-001.S8#700e1d91)
func TestVerifyExtractedRuleOptionalCoverageAndStaleCheck(t *testing.T) {
	r := rule(scenario("S1", s1Hash))
	r.Status = "extracted"
	snap := &modelport.Snapshot{Config: baseConfig(), Rules: []modelport.RuleView{r}}

	// Without any tags, extracted rule passes with zero MISSING rows.
	noTags := verifyApp(t, snap, nil, nil)
	if !noTags.OK {
		t.Fatalf("extracted rule without tags must pass verify, docs=%+v issues=%+v", noTags.Documents, noTags.Issues)
	}
	if noTags.MissingCount != 0 {
		t.Fatalf("MissingCount = %d, want 0", noTags.MissingCount)
	}

	// With a stale unit tag, verify fails with a stale issue and zero MISSING rows.
	staleTags := []domain.Tag{tag("test", "SHR-ACL-012.S1", "00000000", 5)}
	staleRep := verifyApp(t, snap, staleTags, nil)
	if staleRep.OK {
		t.Fatal("verify must fail for stale tag on extracted rule")
	}
	if staleRep.MissingCount != 0 {
		t.Fatalf("MissingCount = %d, want 0", staleRep.MissingCount)
	}
	if staleRep.StaleCount != 1 {
		t.Fatalf("StaleCount = %d, want 1", staleRep.StaleCount)
	}
	if issue := findIssue(staleRep, "stale", "SHR-ACL-012", "S1"); issue == nil || issue.Line != 5 {
		t.Fatalf("expected stale issue on S1 line 5, got %+v", staleRep.Issues)
	}

	// With fresh tags, verify passes and includes the rule document.
	freshTags := []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 1),
		tag("test", "SHR-ACL-012.S1", s1Hash, 2),
	}
	freshRep := verifyApp(t, snap, freshTags, nil)
	if !freshRep.OK {
		t.Fatalf("extracted rule with fresh tags must pass verify, docs=%+v issues=%+v", freshRep.Documents, freshRep.Issues)
	}
	if freshRep.MissingCount != 0 || freshRep.StaleCount != 0 {
		t.Fatalf("expected 0 missing/stale, got missing=%d stale=%d", freshRep.MissingCount, freshRep.StaleCount)
	}
}

func TestVerifyTagsWithoutHashSatisfyCoverage(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule(invariant("I1", i1Hash), scenario("S1", s1Hash), errorUnit("E1", e1Hash))},
	}
	tags := []domain.Tag{
		tag("implements", "SHR-ACL-012", "", 1),
		tag("test", "SHR-ACL-012.S1", "", 2),
		tag("integration", "SHR-ACL-012.E1", "", 3),
	}
	report := verifyApp(t, snap, tags, nil)
	if !report.OK {
		t.Fatalf("report OK = false, docs=%+v issues=%+v", report.Documents, report.Issues)
	}
	if report.StaleCount != 0 {
		t.Fatalf("StaleCount = %d, want 0", report.StaleCount)
	}
}

// @test(TRC-TAG-001.S5#1fee991a, TRC-TAG-001.E1#280e558a)
func TestVerifyMalformedTagIssue(t *testing.T) {
	snap := &modelport.Snapshot{Config: baseConfig(), Rules: []modelport.RuleView{rule()}}
	malformed := []domain.MalformedTag{
		{File: "src/a.go", Line: 9, Element: "SHR-ACL-012.S1#123456", Message: "bad hash"},
	}
	report := verifyApp(t, snap, nil, malformed)
	if report.OK {
		t.Fatal("report must fail")
	}
	if report.MalformedCount != 1 {
		t.Fatalf("MalformedCount = %d, want 1", report.MalformedCount)
	}
	issue := report.Issues[0]
	if issue.Kind != "malformed" || issue.File != "src/a.go" || issue.Line != 9 || issue.Target != "SHR-ACL-012.S1#123456" {
		t.Fatalf("malformed issue = %+v", issue)
	}
}

func TestVerifyTraceableFalseStaleUnitEmitsIssue(t *testing.T) {
	r := rule(scenario("S1", s1Hash))
	r.Traceable = false
	snap := &modelport.Snapshot{Config: baseConfig(), Rules: []modelport.RuleView{r}}
	tags := []domain.Tag{tag("test", "SHR-ACL-012.S1", "00000000", 4)}
	report := verifyApp(t, snap, tags, nil)
	if report.OK {
		t.Fatal("report must fail")
	}
	issue := findIssue(report, "stale", "SHR-ACL-012", "S1")
	if issue == nil || issue.Line != 4 {
		t.Fatalf("stale issue = %+v", issue)
	}
	row := findRow(report, "SHR-ACL-012", "S1", "test")
	if row == nil || row.Status != domain.StatusStale || row.Required {
		t.Fatalf("optional stale row = %+v", row)
	}
}

func TestVerifyInvariantStaleNeverMissing(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule(invariant("I1", i1Hash))},
	}
	tags := []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 1),
		tag("test", "SHR-ACL-012.I1", "00000000", 2),
	}
	report := verifyApp(t, snap, tags, nil)
	if report.OK {
		t.Fatal("report must fail")
	}
	row := findRow(report, "SHR-ACL-012", "I1", "test")
	if row == nil || row.Status != domain.StatusStale {
		t.Fatalf("invariant row = %+v", row)
	}
	if report.MissingCount != 0 {
		t.Fatalf("MissingCount = %d, want 0", report.MissingCount)
	}
	issue := findIssue(report, "stale", "SHR-ACL-012", "I1")
	if issue == nil {
		t.Fatal("stale invariant tag must emit a stale issue")
	}
	if report.StaleCount != 1 {
		t.Fatalf("StaleCount = %d, want 1 (must not double-count invariant stale tag)", report.StaleCount)
	}
}

func TestVerifyMultipleStaleTagsPreservesAllHashesAndCounts(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule(scenario("S1", s1Hash))},
	}
	tags := []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 1),
		tag("test", "SHR-ACL-012.S1", "11111111", 7),
		tag("test", "SHR-ACL-012.S1", "22222222", 12),
	}
	report := verifyApp(t, snap, tags, nil)
	if report.OK {
		t.Fatal("report must fail")
	}
	if report.StaleCount != 2 {
		t.Fatalf("StaleCount = %d, want 2", report.StaleCount)
	}
	foundSecond := false
	for _, is := range report.Issues {
		if is.Kind == "stale" && is.OldHash == "22222222" && is.Line == 12 {
			foundSecond = true
		}
	}
	if !foundSecond {
		t.Fatalf("expected second stale tag hash 22222222 to be preserved in issues: %+v", report.Issues)
	}
}

func TestVerifySurfacesScannerWarnings(t *testing.T) {
	snap := &modelport.Snapshot{Config: baseConfig(), Rules: []modelport.RuleView{rule()}}
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*modelport.Snapshot, error) { return snap, nil },
	}
	scanner := &sourcescantest.MockScanner{
		ScanFn: func(ctx context.Context, tropisRoot string, exclude []string, kinds []string) ([]domain.Tag, []domain.MalformedTag, []domain.Warning, error) {
			return []domain.Tag{tag("implements", "SHR-ACL-012", ruleHash, 1)}, nil, []domain.Warning{
				{File: "secret.go", Message: "permission denied"},
			}, nil
		},
	}
	a := app.New(app.Deps{Model: model, Scanner: scanner})
	report, err := a.Verify(context.Background())
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if len(report.Warnings) != 1 || report.Warnings[0].File != "secret.go" {
		t.Fatalf("Warnings = %+v, want 1 warning for secret.go", report.Warnings)
	}
}

func findDoc(report *domain.Report, id string) *domain.DocumentReport {
	for i := range report.Documents {
		if report.Documents[i].ID == id {
			return &report.Documents[i]
		}
	}
	return nil
}

func ackSnap() *modelport.Snapshot {
	return &modelport.Snapshot{
		Config: baseConfig(),
		Rules: []modelport.RuleView{{
			ID:        "SHR-ACL-012",
			Kind:      "rule",
			Status:    "validated",
			Rev:       3,
			Traceable: true,
			Hash:      "aaaa1111",
			Units: []modelport.UnitView{
				{ID: "SHR-ACL-012.S1", Suffix: "S1", Kind: "scenario", Hash: "bbbb2222"},
				{ID: "SHR-ACL-012.S2", Suffix: "S2", Kind: "scenario", Hash: "cccc3333"},
				{ID: "SHR-ACL-012.I1", Suffix: "I1", Kind: "invariant", Hash: "dddd4444"},
			},
		}},
		Ingresses: []modelport.IngressView{
			{ID: "SHR-IN-001", Kind: "ingress", Status: "validated", Hash: "eeee5555", Rules: []string{"SHR-ACL-012"}},
		},
	}
}

func newAckApp(snap *modelport.Snapshot, data []byte) (*app.App, *[]byte, *[]string, *int) {
	var written []byte
	var writePath []string
	writeCount := 0
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*modelport.Snapshot, error) { return snap, nil },
	}
	store := &sourcescantest.MockTagFileStore{
		ReadFn: func(ctx context.Context, relPath string) ([]byte, error) {
			return append([]byte(nil), data...), nil
		},
		WriteFn: func(ctx context.Context, relPath string, d []byte) error {
			writeCount++
			writePath = append(writePath, relPath)
			written = append([]byte(nil), d...)
			return nil
		},
	}
	a := app.New(app.Deps{Model: model, Files: store})
	return a, &written, &writePath, &writeCount
}

func TestAckRewritesOnlyTargetUnitStaleHash(t *testing.T) {
	original := "package service\n\n// @test(SHR-ACL-012.S1#00000001)\nfunc TestOne(t *testing.T) {}\n// @test(SHR-ACL-012.S2#cccc3333)\nfunc TestTwo(t *testing.T) {}\n"
	want := "package service\n\n// @test(SHR-ACL-012.S1#bbbb2222)\nfunc TestOne(t *testing.T) {}\n// @test(SHR-ACL-012.S2#cccc3333)\nfunc TestTwo(t *testing.T) {}\n"
	a, written, paths, count := newAckApp(ackSnap(), []byte(original))
	result, err := a.Ack(context.Background(), "SHR-ACL-012.S1", "service_test.go")
	if err != nil {
		t.Fatalf("Ack: %v", err)
	}
	if result.AllCurrent || len(result.Rewritten) != 1 {
		t.Fatalf("result = %+v", result)
	}
	rw := result.Rewritten[0]
	if rw.Line != 3 || rw.Kind != "test" || rw.Target != "SHR-ACL-012.S1" || rw.OldHash != "00000001" || rw.NewHash != "bbbb2222" {
		t.Fatalf("rewritten = %+v", rw)
	}
	if *count != 1 || len(*paths) != 1 || (*paths)[0] != "service_test.go" {
		t.Fatalf("write calls = %d paths=%v", *count, *paths)
	}
	if string(*written) != want {
		t.Fatalf("written data:\n%s\nwant:\n%s", string(*written), want)
	}
	if result.Target != "SHR-ACL-012.S1" || result.File != "service_test.go" {
		t.Fatalf("result metadata = %+v", result)
	}
}

func TestAckDocumentTargetRewritesDocAndUnitsMultipleOnOneLine(t *testing.T) {
	original := "// @implements(SHR-ACL-012#00000001)\n// @e2e(SHR-ACL-012#00000002, SHR-ACL-012.S1#00000003)\n// @test(SHR-ACL-012.S2#00000004)\n"
	want := "// @implements(SHR-ACL-012#aaaa1111)\n// @e2e(SHR-ACL-012#aaaa1111, SHR-ACL-012.S1#bbbb2222)\n// @test(SHR-ACL-012.S2#cccc3333)\n"
	a, written, _, _ := newAckApp(ackSnap(), []byte(original))
	result, err := a.Ack(context.Background(), "SHR-ACL-012", "service.go")
	if err != nil {
		t.Fatalf("Ack: %v", err)
	}
	if result.AllCurrent || len(result.Rewritten) != 4 {
		t.Fatalf("result = %+v", result)
	}
	wantRewrites := []domain.RewrittenTag{
		{Line: 1, Kind: "implements", Target: "SHR-ACL-012", OldHash: "00000001", NewHash: "aaaa1111"},
		{Line: 2, Kind: "e2e", Target: "SHR-ACL-012", OldHash: "00000002", NewHash: "aaaa1111"},
		{Line: 2, Kind: "e2e", Target: "SHR-ACL-012.S1", OldHash: "00000003", NewHash: "bbbb2222"},
		{Line: 3, Kind: "test", Target: "SHR-ACL-012.S2", OldHash: "00000004", NewHash: "cccc3333"},
	}
	if !reflect.DeepEqual(result.Rewritten, wantRewrites) {
		t.Fatalf("rewritten = %+v, want %+v", result.Rewritten, wantRewrites)
	}
	if string(*written) != want {
		t.Fatalf("written data:\n%s\nwant:\n%s", string(*written), want)
	}
}

func TestAckFreshAndNoHashTagsStayUnchanged(t *testing.T) {
	original := "// @test(SHR-ACL-012.S1#bbbb2222)\n// @test(SHR-ACL-012.S2)\n"
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*modelport.Snapshot, error) { return ackSnap(), nil },
	}
	store := &sourcescantest.MockTagFileStore{
		ReadFn: func(ctx context.Context, relPath string) ([]byte, error) {
			return []byte(original), nil
		},
		// WriteFn is intentionally unset: any write call panics and fails the test.
	}
	a := app.New(app.Deps{Model: model, Files: store})
	for _, target := range []string{"SHR-ACL-012.S1", "SHR-ACL-012"} {
		result, err := a.Ack(context.Background(), target, "service_test.go")
		if err != nil {
			t.Fatalf("Ack(%s): %v", target, err)
		}
		if !result.AllCurrent || len(result.Rewritten) != 0 {
			t.Fatalf("Ack(%s) result = %+v", target, result)
		}
	}
}

func TestAckPreservesCRLFAndMalformedTags(t *testing.T) {
	original := "// @test(SHR-ACL-012.S1#00000001)\r\n// @test(SHR-ACL-012.S1#bad)\r\n"
	want := "// @test(SHR-ACL-012.S1#bbbb2222)\r\n// @test(SHR-ACL-012.S1#bad)\r\n"
	a, written, _, _ := newAckApp(ackSnap(), []byte(original))
	result, err := a.Ack(context.Background(), "SHR-ACL-012.S1", "service_test.go")
	if err != nil {
		t.Fatalf("Ack: %v", err)
	}
	if len(result.Rewritten) != 1 || result.Rewritten[0].Line != 1 {
		t.Fatalf("result = %+v", result)
	}
	if string(*written) != want {
		t.Fatalf("written = %q, want %q", string(*written), want)
	}
}

func TestAckUnknownTarget(t *testing.T) {
	a, _, _, _ := newAckApp(ackSnap(), []byte("// @test(SHR-ACL-012.S1#00000001)\n"))
	for _, target := range []string{"NOPE-XX-001", "NOPE-XX-001.S1", "SHR-ACL-012.S9", "SHR-IN-001.S1", "ADR-0001"} {
		_, err := a.Ack(context.Background(), target, "service_test.go")
		if !errors.Is(err, domain.ErrUnknownTarget) {
			t.Fatalf("Ack(%s) err = %v, want ErrUnknownTarget", target, err)
		}
	}
}

func TestAckFileOutsideRootPropagatesWithoutWrite(t *testing.T) {
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*modelport.Snapshot, error) { return ackSnap(), nil },
	}
	store := &sourcescantest.MockTagFileStore{
		ReadFn: func(ctx context.Context, relPath string) ([]byte, error) {
			return nil, domain.ErrFileOutsideRoot
		},
	}
	a := app.New(app.Deps{Model: model, Files: store})
	_, err := a.Ack(context.Background(), "SHR-ACL-012.S1", "../outside.go")
	if !errors.Is(err, domain.ErrFileOutsideRoot) {
		t.Fatalf("err = %v, want ErrFileOutsideRoot", err)
	}
}

func TestAckIngressDocumentTag(t *testing.T) {
	original := "// @implements(SHR-IN-001#00000001)\n"
	want := "// @implements(SHR-IN-001#eeee5555)\n"
	a, written, _, _ := newAckApp(ackSnap(), []byte(original))
	result, err := a.Ack(context.Background(), "SHR-IN-001", "handler.go")
	if err != nil {
		t.Fatalf("Ack: %v", err)
	}
	if len(result.Rewritten) != 1 || result.Rewritten[0].NewHash != "eeee5555" {
		t.Fatalf("result = %+v", result)
	}
	if string(*written) != want {
		t.Fatalf("written = %q, want %q", string(*written), want)
	}
}

// @test(TRC-COV-001.S4#9e4b43bf)
func TestVerifyStaleImplementationTag(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule()},
	}
	tags := []domain.Tag{
		tag("implements", "SHR-ACL-012", "00000000", 12),
	}
	report := verifyApp(t, snap, tags, nil)
	if report.OK {
		t.Fatal("report must fail on stale implementation tag")
	}
	row := findRow(report, "SHR-ACL-012", "", "implements")
	if row == nil || row.Status != domain.StatusStale || !row.Required {
		t.Fatalf("implementation row = %+v", row)
	}
	if row.OldHash != "00000000" || row.CurrentHash != ruleHash {
		t.Fatalf("hashes = %q -> %q, want 00000000 -> %q", row.OldHash, row.CurrentHash, ruleHash)
	}
	if report.StaleCount != 1 {
		t.Fatalf("StaleCount = %d, want 1", report.StaleCount)
	}
}

// @test(TRC-COV-001.S5#63da6898)
func TestVerifyRuleImplementationDisabledNoMissing(t *testing.T) {
	cfg := baseConfig()
	cfg.RuleImplementation = false
	snap := &modelport.Snapshot{
		Config: cfg,
		Rules:  []modelport.RuleView{rule()},
	}
	report := verifyApp(t, snap, nil, nil)
	if !report.OK {
		t.Fatalf("report OK = false, docs=%+v issues=%+v", report.Documents, report.Issues)
	}
	if report.MissingCount != 0 {
		t.Fatalf("MissingCount = %d, want 0", report.MissingCount)
	}
	if row := findRow(report, "SHR-ACL-012", "", "implements"); row != nil {
		t.Fatalf("unexpected implements row: %+v", row)
	}
}

// @test(TRC-COV-001.E1#9d5bfb5b)
func TestVerifyMissingImplementationNamesDocument(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule()},
		Ingresses: []modelport.IngressView{
			{ID: "SHR-IN-001", Kind: "ingress", Status: "validated", Hash: ingressHash, Rules: []string{"SHR-ACL-012"}},
		},
	}
	report := verifyApp(t, snap, nil, nil)
	if report.OK {
		t.Fatal("report must fail when rule and required ingress lack implementation tags")
	}
	ruleRow := findRow(report, "SHR-ACL-012", "", "implements")
	if ruleRow == nil || ruleRow.Status != domain.StatusMissing || ruleRow.Document != "SHR-ACL-012" {
		t.Fatalf("rule missing row = %+v", ruleRow)
	}
	ingRow := findRow(report, "SHR-IN-001", "", "implements")
	if ingRow == nil || ingRow.Status != domain.StatusMissing || ingRow.Document != "SHR-IN-001" {
		t.Fatalf("ingress missing row = %+v", ingRow)
	}
	if report.MissingCount != 2 {
		t.Fatalf("MissingCount = %d, want 2", report.MissingCount)
	}
}

// @test(TRC-COV-002.S3#cf1e23f1)
func TestVerifyDefaultAllModeErrorCaseMissingIntegration(t *testing.T) {
	cfg := baseConfig()
	cfg.VerifyMode = "all"
	snap := &modelport.Snapshot{
		Config: cfg,
		Rules:  []modelport.RuleView{rule(errorUnit("E1", e1Hash))},
	}
	tags := []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 1),
		tag("test", "SHR-ACL-012.E1", e1Hash, 2),
	}
	report := verifyApp(t, snap, tags, nil)
	if report.OK {
		t.Fatal("report must fail when integration tag is missing in all mode")
	}
	testRow := findRow(report, "SHR-ACL-012", "E1", "test")
	if testRow == nil || testRow.Status != domain.StatusOK {
		t.Fatalf("test row = %+v", testRow)
	}
	intRow := findRow(report, "SHR-ACL-012", "E1", "integration")
	if intRow == nil || intRow.Status != domain.StatusMissing || !intRow.Required {
		t.Fatalf("integration row = %+v", intRow)
	}
}

// @test(TRC-COV-002.S4#62b60388)
func TestVerifyRuleTagDoesNotSatisfyErrorUnitVerify(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule(errorUnit("E1", e1Hash, "integration"))},
	}
	tags := []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 1),
		tag("test", "SHR-ACL-012", ruleHash, 2),
	}
	report := verifyApp(t, snap, tags, nil)
	if report.OK {
		t.Fatal("report must fail when only a parent rule tag exists")
	}
	intRow := findRow(report, "SHR-ACL-012", "E1", "integration")
	if intRow == nil || intRow.Status != domain.StatusMissing || !intRow.Required {
		t.Fatalf("E1 integration row = %+v", intRow)
	}
}

// @test(TRC-COV-002.S6#12fb0980)
func TestVerifyInvariantExplicitVerifyListRequiresFreshTag(t *testing.T) {
	cfg := baseConfig()
	cfg.Tags = append(cfg.Tags, "property")

	invWithVerify := modelport.UnitView{
		ID:     "SHR-ACL-012.I1",
		Suffix: "I1",
		Kind:   "invariant",
		Verify: []string{"property"},
		Hash:   i1Hash,
	}
	invOptional := invariant("I2", "aabbccdd")

	snap := &modelport.Snapshot{
		Config: cfg,
		Rules:  []modelport.RuleView{rule(invWithVerify, invOptional)},
	}

	// Without property tag on I1: must fail with MISSING for I1 property, while I2 stays optional.
	missingReport := verifyApp(t, snap, []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 1),
	}, nil)
	if missingReport.OK {
		t.Fatal("report must fail when invariant with explicit verify lacks required tag")
	}
	i1Row := findRow(missingReport, "SHR-ACL-012", "I1", "property")
	if i1Row == nil || i1Row.Status != domain.StatusMissing || !i1Row.Required {
		t.Fatalf("I1 property row = %+v", i1Row)
	}
	if i2Row := findRow(missingReport, "SHR-ACL-012", "I2", "property"); i2Row != nil {
		t.Fatalf("optional invariant I2 must not produce a row, got %+v", i2Row)
	}

	// With fresh property tag on I1: must pass.
	okReport := verifyApp(t, snap, []domain.Tag{
		tag("implements", "SHR-ACL-012", ruleHash, 1),
		tag("property", "SHR-ACL-012.I1", i1Hash, 10),
	}, nil)
	if !okReport.OK {
		t.Fatalf("expected OK report when invariant property tag is fresh, issues=%+v docs=%+v", okReport.Issues, okReport.Documents)
	}
	i1OK := findRow(okReport, "SHR-ACL-012", "I1", "property")
	if i1OK == nil || i1OK.Status != domain.StatusOK || !i1OK.Required {
		t.Fatalf("I1 property OK row = %+v", i1OK)
	}
}
