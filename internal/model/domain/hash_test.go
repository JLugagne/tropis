package domain_test

import (
	"testing"
	"time"

	"github.com/JLugagne/tropis/internal/model/domain"
)

func sampleRule(t *testing.T) *domain.Rule {
	t.Helper()
	r, err := domain.NewRule("MDL-HASH-001", "model", "A title", "First statement.", time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestNormalizeText(t *testing.T) {
	in := "\n  a\t\tb   c  \r\nd\n\n"
	got := domain.NormalizeText(in)
	want := " a b c\nd"
	if got != want {
		t.Fatalf("NormalizeText() = %q, want %q", got, want)
	}
}

func TestRuleHashIgnoresNonNormativeFields(t *testing.T) {
	r := sampleRule(t)
	base := domain.HashRule(r)
	d := r.Data()
	d.Title = "Another title"
	d.Rev = 9
	d.Status = domain.RuleValidated
	d.ValidatedHash = "abcdabcd"
	d.GlossaryHash = "01230123"
	d.Terms = []string{"Rule"}
	d.Links = []domain.Link{{Type: domain.LinkRelatesTo, Target: "MDL-ID-001"}}
	if got := domain.HashRule(domain.ReconstituteRule(d)); got != base {
		t.Fatalf("non-normative fields changed the hash: %s != %s", got, base)
	}
}

func TestRuleHashChangesWithNormativeContent(t *testing.T) {
	r := sampleRule(t)
	base := domain.HashRule(r)

	d := r.Data()
	d.Statement = "Changed statement."
	if domain.HashRule(domain.ReconstituteRule(d)) == base {
		t.Fatal("statement change did not change the hash")
	}

	d = r.Data()
	d.Links = []domain.Link{{Type: domain.LinkDependsOn, Target: "MDL-ID-001"}}
	if domain.HashRule(domain.ReconstituteRule(d)) == base {
		t.Fatal("depends_on change did not change the hash")
	}
}

func TestRuleHashDependsOnOrderIsSorted(t *testing.T) {
	r := sampleRule(t)
	d := r.Data()
	d.Links = []domain.Link{
		{Type: domain.LinkDependsOn, Target: "MDL-ID-001"},
		{Type: domain.LinkDependsOn, Target: "MDL-DOM-001"},
	}
	h1 := domain.HashRule(domain.ReconstituteRule(d))
	d.Links[0], d.Links[1] = d.Links[1], d.Links[0]
	if h2 := domain.HashRule(domain.ReconstituteRule(d)); h1 != h2 {
		t.Fatalf("depends_on order changed the hash: %s != %s", h1, h2)
	}
}

func TestUnitHashesAreIndependent(t *testing.T) {
	r, err := domain.NewRule("MDL-HASH-001", "model", "A title", "Statement.", time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	d := r.Data()
	d.Scenarios = []domain.Scenario{
		{ID: "MDL-HASH-001.S1", Given: "a", When: "b", Then: "c", Verify: []string{"test"}},
		{ID: "MDL-HASH-001.S2", Given: "x", When: "y", Then: "z"},
	}
	r = domain.ReconstituteRule(d)
	h := domain.UnitHashes(r)
	d2 := r.Data()
	d2.Scenarios = []domain.Scenario{
		{ID: "MDL-HASH-001.S1", Given: "a", When: "b", Then: "c", Verify: []string{"test"}},
		{ID: "MDL-HASH-001.S2", Given: "changed", When: "y", Then: "z"},
	}
	h2 := domain.UnitHashes(domain.ReconstituteRule(d2))
	if h["S1"] != h2["S1"] {
		t.Fatalf("S1 hash changed: %s != %s", h["S1"], h2["S1"])
	}
	if h["S2"] == h2["S2"] {
		t.Fatal("S2 hash did not change")
	}
	d3 := r.Data()
	d3.Scenarios = []domain.Scenario{
		{ID: "MDL-HASH-001.S1", Given: "a", When: "b", Then: "c", Verify: []string{"test", "e2e"}},
		{ID: "MDL-HASH-001.S2", Given: "x", When: "y", Then: "z"},
	}
	if got := domain.UnitHashes(domain.ReconstituteRule(d3))["S1"]; got != h["S1"] {
		t.Fatalf("verify list changed the unit hash: %s != %s", got, h["S1"])
	}
}

func TestGlossaryHash(t *testing.T) {
	g := domain.Glossary{Domain: "model", Terms: []domain.Term{
		{Term: "Rule", Definition: "A rule."},
		{Term: "Member", Definition: "A user.", Not: []string{"Visitor", "Guest"}},
	}}
	h1, err := domain.GlossaryHash([]string{"Rule", "Member"}, g)
	if err != nil {
		t.Fatal(err)
	}
	h2, err := domain.GlossaryHash([]string{"Member", "Rule"}, g)
	if err != nil {
		t.Fatal(err)
	}
	if h1 != h2 {
		t.Fatalf("term order changed glossary hash: %s != %s", h1, h2)
	}
	g.Terms[1].Definition = "Changed."
	h3, _ := domain.GlossaryHash([]string{"Rule", "Member"}, g)
	if h3 == h1 {
		t.Fatal("definition change did not change glossary hash")
	}
	g.Terms[1].Definition = "A user."
	g.Terms[1].Not = []string{"Guest", "Visitor"}
	h4, _ := domain.GlossaryHash([]string{"Rule", "Member"}, g)
	if h4 != h1 {
		t.Fatal("sorted not exclusions should not change glossary hash")
	}
	empty, _ := domain.GlossaryHash(nil, g)
	if empty != domain.CanonicalHash([]any{}) {
		t.Fatalf("empty terms hash = %s, want hash of [] = %s", empty, domain.CanonicalHash([]any{}))
	}
}

func TestRuleValidateAndReject(t *testing.T) {
	r := sampleRule(t)
	if r.Rev() != 1 || r.Status() != domain.RuleDraft {
		t.Fatalf("new rule rev=%d status=%s", r.Rev(), r.Status())
	}
	r.Validate("aaaaaaaa", "bbbbbbbb")
	if r.Status() != domain.RuleValidated || r.Rev() != 2 || r.ValidatedHash() != "aaaaaaaa" || r.GlossaryHash() != "bbbbbbbb" {
		t.Fatalf("unexpected state after validate: %+v", r.Data())
	}
	r.Validate("aaaaaaaa", "bbbbbbbb")
	if r.Rev() != 2 {
		t.Fatalf("unchanged validation must not change rev, got %d", r.Rev())
	}
	r.Reject()
	if r.Status() != domain.RuleDraft || r.ValidatedHash() != "" || r.GlossaryHash() != "" {
		t.Fatalf("unexpected state after reject: %+v", r.Data())
	}
}
