package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/JLugagne/tropis/internal/traceability/app"
	"github.com/JLugagne/tropis/internal/traceability/domain"
	"github.com/JLugagne/tropis/internal/traceability/domain/modelport"
	"github.com/JLugagne/tropis/internal/traceability/domain/modelport/modelporttest"
	"github.com/JLugagne/tropis/internal/traceability/domain/sourcescan/sourcescantest"
)

func newReportApp(t *testing.T, snap *modelport.Snapshot, tags []domain.Tag) *app.App {
	t.Helper()
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*modelport.Snapshot, error) { return snap, nil },
	}
	scanner := &sourcescantest.MockScanner{
		ScanFn: func(ctx context.Context, root string, exclude []string, kinds []string) ([]domain.Tag, []domain.MalformedTag, []domain.Warning, error) {
			if root != snap.Config.Root {
				t.Errorf("scanner root = %q, want %q", root, snap.Config.Root)
			}
			return tags, nil, nil, nil
		},
	}
	return app.New(app.Deps{Model: model, Scanner: scanner})
}

func reportSnap() *modelport.Snapshot {
	return &modelport.Snapshot{
		Config: baseConfig(),
		Rules: []modelport.RuleView{
			{
				ID:        "AAA-X-002",
				Kind:      "rule",
				Domain:    "alpha",
				Title:     "Second rule",
				Status:    "draft",
				Rev:       1,
				Traceable: true,
				Hash:      "bbbb2222",
			},
			{
				ID:        "AAA-X-001",
				Kind:      "rule",
				Domain:    "alpha",
				Title:     "First rule",
				Status:    "draft",
				Rev:       2,
				Traceable: true,
				Hash:      "aaaa1111",
				Units: []modelport.UnitView{
					{ID: "AAA-X-001.I1", Suffix: "I1", Kind: "invariant", Description: "Invariant text.", Hash: "1111aaaa"},
					{ID: "AAA-X-001.S1", Suffix: "S1", Kind: "scenario", Description: "Given a; when b; then c.", Verify: []string{"test"}, Hash: "2222aaaa"},
					{ID: "AAA-X-001.E1", Suffix: "E1", Kind: "error", Description: "When bad; response error.", Verify: []string{"integration"}, Hash: "3333aaaa"},
				},
			},
		},
		Ingresses: []modelport.IngressView{
			{
				ID: "AAA-IN-001", Kind: "ingress", IngressKind: "http", Operation: "GET /things",
				Actor: "member", Status: "validated", Hash: "cccc3333", Rules: []string{"AAA-X-001"},
			},
		},
	}
}

func reportTags() []domain.Tag {
	return []domain.Tag{
		{Kind: "implements", Document: "AAA-X-001", Hash: "aaaa1111", File: "src/service.go", Line: 10},
		{Kind: "implements", Document: "AAA-X-001", Hash: "00000000", File: "src/legacy.go", Line: 11},
		{Kind: "test", Document: "AAA-X-001", Unit: "S1", Hash: "2222aaaa", File: "src/service_test.go", Line: 20},
		{Kind: "integration", Document: "AAA-X-001", Unit: "E1", Hash: "00000000", File: "src/integration_test.go", Line: 30},
		{Kind: "test", Document: "AAA-X-001", Unit: "I1", File: "src/invariant_test.go", Line: 40},
		{Kind: "test", Document: "UNKNOWN-XX-999", File: "src/orphan_test.go", Line: 50},
		{Kind: "implements", Document: "AAA-IN-001", Hash: "cccc3333", File: "src/handler.go", Line: 60},
	}
}

// @test(TRC-MAP-001.S3#79742791)
func TestReportListsRulesUnitsAndTagLocations(t *testing.T) {
	a := newReportApp(t, reportSnap(), reportTags())
	report, err := a.Report(context.Background(), "")
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	if len(report.Rules) != 2 || report.Rules[0].ID != "AAA-X-001" || report.Rules[1].ID != "AAA-X-002" {
		t.Fatalf("rules = %+v", report.Rules)
	}
	rule := report.Rules[0]
	if rule.Domain != "alpha" || rule.Title != "First rule" || rule.Status != "draft" || rule.Rev != 2 || !rule.Traceable {
		t.Fatalf("rule metadata = %+v", rule)
	}
	if len(rule.Ingresses) != 1 || rule.Ingresses[0] != "AAA-IN-001" {
		t.Fatalf("rule ingresses = %+v", rule.Ingresses)
	}
	if len(rule.Tags) != 2 {
		t.Fatalf("rule tags = %+v", rule.Tags)
	}
	if rule.Tags[0].Status != domain.StatusStale || rule.Tags[0].File != "src/legacy.go" || rule.Tags[0].Line != 11 || rule.Tags[0].Hash != "00000000" || rule.Tags[0].CurrentHash != "aaaa1111" {
		t.Fatalf("stale rule tag = %+v", rule.Tags[0])
	}
	if rule.Tags[1].Status != domain.StatusOK || rule.Tags[1].File != "src/service.go" || rule.Tags[1].Line != 10 {
		t.Fatalf("fresh rule tag = %+v", rule.Tags[1])
	}
	if len(rule.Units) != 3 {
		t.Fatalf("units = %+v", rule.Units)
	}
	inv, scenario, errUnit := rule.Units[0], rule.Units[1], rule.Units[2]
	if inv.Kind != "invariant" || inv.Description != "Invariant text." || len(inv.Tags) != 1 || inv.Tags[0].Line != 40 || inv.Tags[0].Status != domain.StatusOK {
		t.Fatalf("invariant mapping = %+v", inv)
	}
	if scenario.Kind != "scenario" || scenario.Description != "Given a; when b; then c." || len(scenario.Verify) != 1 || scenario.Verify[0] != "test" || len(scenario.Tags) != 1 || scenario.Tags[0].Line != 20 {
		t.Fatalf("scenario mapping = %+v", scenario)
	}
	if errUnit.Kind != "error" || len(errUnit.Tags) != 1 || errUnit.Tags[0].Status != domain.StatusStale || errUnit.Tags[0].CurrentHash != "3333aaaa" {
		t.Fatalf("error mapping = %+v", errUnit)
	}
	if len(report.Rules[1].Tags) != 0 || len(report.Rules[1].Units) != 0 {
		t.Fatalf("second rule mapping = %+v", report.Rules[1])
	}
	if len(report.Ingresses) != 1 {
		t.Fatalf("ingresses = %+v", report.Ingresses)
	}
	ing := report.Ingresses[0]
	if ing.IngressKind != "http" || ing.Operation != "GET /things" || ing.Actor != "member" || ing.Status != "validated" {
		t.Fatalf("ingress metadata = %+v", ing)
	}
	if len(ing.Rules) != 1 || ing.Rules[0] != "AAA-X-001" || len(ing.Tags) != 1 || ing.Tags[0].File != "src/handler.go" || ing.Tags[0].Line != 60 {
		t.Fatalf("ingress mapping = %+v", ing)
	}
}

func TestReportFiltersByDocumentID(t *testing.T) {
	a := newReportApp(t, reportSnap(), reportTags())
	report, err := a.Report(context.Background(), "AAA-X-001")
	if err != nil {
		t.Fatalf("Report rule: %v", err)
	}
	if len(report.Rules) != 1 || report.Rules[0].ID != "AAA-X-001" || len(report.Ingresses) != 0 {
		t.Fatalf("rule filter = %+v", report)
	}
	report, err = a.Report(context.Background(), "AAA-IN-001")
	if err != nil {
		t.Fatalf("Report ingress: %v", err)
	}
	if len(report.Rules) != 0 || len(report.Ingresses) != 1 || report.Ingresses[0].ID != "AAA-IN-001" {
		t.Fatalf("ingress filter = %+v", report)
	}
	_, err = a.Report(context.Background(), "UNKNOWN-XX-999")
	if err == nil {
		t.Fatal("Report unknown must fail")
	}
	var domainErr *domain.Error
	if !errors.As(err, &domainErr) || domainErr.Code != "UNKNOWN_DOCUMENT" || !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown error = %v", err)
	}
}

// @test(TRC-MAP-001.S1#b0c1b56e)
func TestReportValidatedRuleFreshImplAndStaleScenario(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules: []modelport.RuleView{{
			ID:        "AAA-X-001",
			Kind:      "rule",
			Domain:    "alpha",
			Title:     "Validated rule",
			Status:    "validated",
			Rev:       2,
			Traceable: true,
			Hash:      "aaaa1111",
			Units: []modelport.UnitView{
				{ID: "AAA-X-001.S1", Suffix: "S1", Kind: "scenario", Description: "Given a; when b; then c.", Hash: "2222aaaa"},
			},
		}},
	}
	tags := []domain.Tag{
		{Kind: "implements", Document: "AAA-X-001", Hash: "aaaa1111", File: "src/service.go", Line: 10},
		{Kind: "test", Document: "AAA-X-001", Unit: "S1", Hash: "00000000", File: "src/service_test.go", Line: 25},
	}
	a := newReportApp(t, snap, tags)
	report, err := a.Report(context.Background(), "")
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	if len(report.Rules) != 1 {
		t.Fatalf("rules = %+v", report.Rules)
	}
	r := report.Rules[0]
	if len(r.Tags) != 1 || r.Tags[0].Kind != "implements" || r.Tags[0].Status != domain.StatusOK || r.Tags[0].File != "src/service.go" || r.Tags[0].Line != 10 {
		t.Fatalf("rule impl tag = %+v", r.Tags)
	}
	if len(r.Units) != 1 || r.Units[0].Suffix != "S1" || len(r.Units[0].Tags) != 1 {
		t.Fatalf("rule units = %+v", r.Units)
	}
	s1Tag := r.Units[0].Tags[0]
	if s1Tag.Status != domain.StatusStale || s1Tag.Hash != "00000000" || s1Tag.CurrentHash != "2222aaaa" || s1Tag.File != "src/service_test.go" || s1Tag.Line != 25 {
		t.Fatalf("S1 tag = %+v", s1Tag)
	}
}

// @test(TRC-MAP-001.S2#7b5684d6)
func TestReportDraftRuleScenarioWithoutHash(t *testing.T) {
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules: []modelport.RuleView{{
			ID:        "AAA-X-001",
			Kind:      "rule",
			Domain:    "alpha",
			Title:     "Draft rule",
			Status:    "draft",
			Rev:       1,
			Traceable: true,
			Hash:      "aaaa1111",
			Units: []modelport.UnitView{
				{ID: "AAA-X-001.S1", Suffix: "S1", Kind: "scenario", Description: "Given a; when b; then c.", Hash: "2222aaaa"},
			},
		}},
	}
	tags := []domain.Tag{
		{Kind: "test", Document: "AAA-X-001", Unit: "S1", Hash: "", File: "src/draft_test.go", Line: 14},
	}
	a := newReportApp(t, snap, tags)
	report, err := a.Report(context.Background(), "")
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	if len(report.Rules) != 1 || report.Rules[0].ID != "AAA-X-001" || report.Rules[0].Status != "draft" {
		t.Fatalf("rules = %+v", report.Rules)
	}
	if len(report.Rules[0].Units) != 1 || report.Rules[0].Units[0].Suffix != "S1" {
		t.Fatalf("units = %+v", report.Rules[0].Units)
	}
	unitTags := report.Rules[0].Units[0].Tags
	if len(unitTags) != 1 || unitTags[0].Kind != "test" || unitTags[0].Hash != "" || unitTags[0].Status != domain.StatusOK {
		t.Fatalf("S1 tags = %+v", unitTags)
	}
}
