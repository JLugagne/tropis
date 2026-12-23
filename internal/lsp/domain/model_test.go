package domain_test

import (
	"testing"

	"github.com/JLugagne/tropis/internal/lsp/domain"
)

type fakeHashes struct {
	rule    string
	unit    string
	ingress string
}

func (f fakeHashes) RuleHash(string) string         { return f.rule }
func (f fakeHashes) UnitHash(string, string) string { return f.unit }
func (f fakeHashes) IngressHash(string) string      { return f.ingress }

func TestReferentialHashesUseHashSource(t *testing.T) {
	ref := &domain.Referential{
		Rules:     map[string]*domain.Rule{"A-AA-001": {ID: "A-AA-001", Hash: "stale"}},
		Ingresses: map[string]*domain.Ingress{"A-IN-001": {ID: "A-IN-001", Hash: "stale"}},
		Hashes:    fakeHashes{rule: "aaaaaaaa", unit: "bbbbbbbb", ingress: "cccccccc"},
	}
	if got := ref.RuleHash("A-AA-001"); got != "aaaaaaaa" {
		t.Fatalf("RuleHash = %q, want aaaaaaaa", got)
	}
	if got := ref.UnitHash("A-AA-001", "S1"); got != "bbbbbbbb" {
		t.Fatalf("UnitHash = %q, want bbbbbbbb", got)
	}
	if got := ref.IngressHash("A-IN-001"); got != "cccccccc" {
		t.Fatalf("IngressHash = %q, want cccccccc", got)
	}
}

func TestReferentialHashesFallBackToStoredFields(t *testing.T) {
	ref := &domain.Referential{
		Rules: map[string]*domain.Rule{
			"A-AA-001": {ID: "A-AA-001", Hash: "aaaaaaaa", Units: map[string]*domain.Unit{"S1": {Hash: "bbbbbbbb"}}},
		},
		Ingresses: map[string]*domain.Ingress{"A-IN-001": {ID: "A-IN-001", Hash: "cccccccc"}},
	}
	if got := ref.RuleHash("A-AA-001"); got != "aaaaaaaa" {
		t.Fatalf("RuleHash = %q", got)
	}
	if got := ref.UnitHash("A-AA-001", "S1"); got != "bbbbbbbb" {
		t.Fatalf("UnitHash = %q", got)
	}
	if got := ref.IngressHash("A-IN-001"); got != "cccccccc" {
		t.Fatalf("IngressHash = %q", got)
	}
}
