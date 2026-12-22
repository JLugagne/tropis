package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/JLugagne/tropis/internal/model/app"
	"github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/model/domain/repositories/tropisrepo"
	"github.com/JLugagne/tropis/internal/model/domain/repositories/tropisrepo/tropisrepotest"
)

// @test(MDL-TERM-001.S2#12f8cf21)
func TestCheckReportsSchemaAndReferenceProblems(t *testing.T) {
	badRule := []byte("id: MDL-ID-001\ndomain: model\nstatus: draft\nstatement: X\n")
	missingTerm := []byte("id: MDL-ID-002\ndomain: model\ntitle: T\nstatus: draft\nrev: 1\nstatement: S\nterms: [Ghost]\n")
	repo := &tropisrepotest.MockRepository{
		LoadConfigFn: func(ctx context.Context) (tropisrepo.ConfigDocument, error) {
			return tropisrepo.ConfigDocument{Raw: []byte("root: docs/specs\n"), Config: domain.DefaultConfig()}, nil
		},
		ReadSchemasFn: func(ctx context.Context, tropisRoot string) (map[string][]byte, error) {
			return testSchemas(t), nil
		},
		ListFn: func(ctx context.Context, tropisRoot string) ([]tropisrepo.Document, error) {
			r1, _ := domain.ParseRuleID("MDL-ID-001")
			r2, _ := domain.ParseRuleID("MDL-ID-002")
			return []tropisrepo.Document{
				{Kind: "domain", Path: "docs/specs/domains/model/domain.yaml", Domain: &domain.DomainDef{Domain: "model", Prefix: "MDL", Title: "M", Description: "D"}},
				{Kind: "glossary", Path: "docs/specs/domains/model/glossary.yaml", Glossary: &domain.Glossary{Domain: "model", Terms: []domain.Term{{Term: "Rule", Definition: "R"}}}},
				{Kind: "rule", Path: "docs/specs/domains/model/rules/MDL-ID-001.yaml", Raw: badRule, Rule: domain.ReconstituteRule(domain.RuleData{ID: r1, Domain: "model", Title: "T", Status: domain.RuleDraft, Rev: 1, Traceable: true, Statement: "X"})},
				{Kind: "rule", Path: "docs/specs/domains/model/rules/MDL-ID-002.yaml", Raw: missingTerm, Rule: domain.ReconstituteRule(domain.RuleData{ID: r2, Domain: "model", Title: "T", Status: domain.RuleDraft, Rev: 1, Traceable: true, Statement: "S", Terms: []string{"Ghost"}})},
			}, nil
		},
	}
	a := app.New(app.Deps{Repo: repo})
	report, err := a.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("expected check failure")
	}
	find := func(file, code string) bool {
		for _, f := range report.Findings {
			if f.File == file && f.Code == code {
				return true
			}
		}
		return false
	}
	if !find("docs/specs/domains/model/rules/MDL-ID-001.yaml", "SCHEMA") {
		t.Errorf("expected schema finding, got %+v", report.Findings)
	}
	if !find("docs/specs/domains/model/rules/MDL-ID-002.yaml", "UNKNOWN_TERM") {
		t.Errorf("expected unknown term finding, got %+v", report.Findings)
	}
	foundNamed := false
	for _, f := range report.Findings {
		if f.Code == "UNKNOWN_TERM" && strings.Contains(f.Message, "MDL-ID-002") && strings.Contains(f.Message, "Ghost") {
			foundNamed = true
		}
	}
	if !foundNamed {
		t.Errorf("expected UNKNOWN_TERM finding to name rule and term, got %+v", report.Findings)
	}
	if len(report.Warnings) != 1 || report.Warnings[0].Code != "NO_VALIDATED_RULES" {
		t.Errorf("expected NO_VALIDATED_RULES warning, got %+v", report.Warnings)
	}
}

// @test(MDL-VAL-001.E1#53f100c7)
func TestHashesUnknownID(t *testing.T) {
	repo := &tropisrepotest.MockRepository{
		LoadConfigFn: func(ctx context.Context) (tropisrepo.ConfigDocument, error) {
			return tropisrepo.ConfigDocument{Raw: []byte("root: docs/specs\n"), Config: domain.DefaultConfig()}, nil
		},
		ListFn: func(ctx context.Context, tropisRoot string) ([]tropisrepo.Document, error) {
			return nil, nil
		},
	}
	a := app.New(app.Deps{Repo: repo})
	_, err := a.Hashes(context.Background(), "MDL-NO-999")
	if !errors.Is(err, domain.ErrUnknownDocument) {
		t.Fatalf("expected ErrUnknownDocument, got %v", err)
	}
	_, err = a.Describe(context.Background(), "MDL-NO-999")
	if !errors.Is(err, domain.ErrUnknownDocument) {
		t.Fatalf("Describe unknown ID expected ErrUnknownDocument, got %v", err)
	}
}
