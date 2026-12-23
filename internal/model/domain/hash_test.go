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

// @test(MDL-HASH-001.S2#4211be08)
func TestRuleHashChangesWithNormativeContent(t *testing.T) {
	r := sampleRule(t)
	d0 := r.Data()
	d0.Scenarios = []domain.Scenario{
		{ID: "MDL-HASH-001.S1", Given: "A rule exists.", When: "Check runs.", Then: "Check passes."},
	}
	r = domain.ReconstituteRule(d0)
	base := domain.HashRule(r)

	d := r.Data()
	d.Statement = "Changed statement."
	if domain.HashRule(domain.ReconstituteRule(d)) == base {
		t.Fatal("statement change did not change the hash")
	}

	d = r.Data()
	d.Scenarios = []domain.Scenario{
		{ID: "MDL-HASH-001.S1", Given: "A rule exists.", When: "Check runs.", Then: "Check fails."},
	}
	if domain.HashRule(domain.ReconstituteRule(d)) == base {
		t.Fatal("scenario word change did not change the hash")
	}

	d = r.Data()
	d.Links = []domain.Link{{Type: domain.LinkDependsOn, Target: "MDL-ID-001"}}
	if domain.HashRule(domain.ReconstituteRule(d)) == base {
		t.Fatal("depends_on change did not change the hash")
	}

	d = r.Data()
	d.Invariants = []domain.Invariant{{ID: "MDL-HASH-001.I1", Text: "Always holds."}}
	invBase := domain.HashRule(domain.ReconstituteRule(d))
	d.Invariants = []domain.Invariant{{ID: "MDL-HASH-001.I1", Text: "Always holds.", Verify: []string{"property"}}}
	if domain.HashRule(domain.ReconstituteRule(d)) == invBase {
		t.Fatal("invariant verify change did not change the hash")
	}
}

// @test(MDL-HASH-001.S4#fa16be89)
func TestRuleHashChangesWhenDependsOnRemoved(t *testing.T) {
	r := sampleRule(t)
	d := r.Data()
	d.Links = []domain.Link{{Type: domain.LinkDependsOn, Target: "MDL-ID-001"}}
	r = domain.ReconstituteRule(d)
	origHash := domain.HashRule(r)
	gh, err := domain.GlossaryHash(r.Terms(), domain.Glossary{Domain: "model"})
	if err != nil {
		t.Fatal(err)
	}
	r.Validate(origHash, gh)
	if !r.IsFresh(origHash, gh) {
		t.Fatal("expected validated rule to be fresh before removing depends_on")
	}

	d2 := r.Data()
	d2.Links = nil
	r2 := domain.ReconstituteRule(d2)
	newHash := domain.HashRule(r2)
	if newHash == origHash {
		t.Fatal("removing depends_on link must change the semantic hash")
	}
	if r2.IsFresh(newHash, gh) {
		t.Fatal("rule must no longer be fresh after removing depends_on link")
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

	// @test(MDL-HASH-002.S1#f9ee1601)
	t.Run("editing S2 changes only S2 hash", func(t *testing.T) {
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
	})

	// @test(MDL-HASH-002.S3#a04d6912)
	t.Run("verify list change keeps unit hash unchanged", func(t *testing.T) {
		d3 := r.Data()
		d3.Scenarios = []domain.Scenario{
			{ID: "MDL-HASH-001.S1", Given: "a", When: "b", Then: "c", Verify: []string{"test", "e2e"}},
			{ID: "MDL-HASH-001.S2", Given: "x", When: "y", Then: "z"},
		}
		if got := domain.UnitHashes(domain.ReconstituteRule(d3))["S1"]; got != h["S1"] {
			t.Fatalf("verify list changed the unit hash: %s != %s", got, h["S1"])
		}
	})

	// @test(MDL-HASH-002.E1#dde730d9)
	t.Run("unknown unit suffix is absent from rule unit hashes", func(t *testing.T) {
		if got, ok := domain.UnitHashFor(r, "S1"); !ok || len(got) != 8 {
			t.Fatalf("UnitHashFor(S1) = (%q, %v), want 8-char hash and true", got, ok)
		}
		if got, ok := domain.UnitHashFor(r, "S99"); ok || got != "" {
			t.Fatalf("UnitHashFor(S99) = (%q, %v), want empty and false", got, ok)
		}
	})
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

	// @test(MDL-VAL-001.S1#32edebe4)
	t.Run("validating draft rule sets status hashes and rev", func(t *testing.T) {
		r.Validate("aaaaaaaa", "bbbbbbbb")
		if r.Status() != domain.RuleValidated || r.Rev() != 2 || r.ValidatedHash() != "aaaaaaaa" || r.GlossaryHash() != "bbbbbbbb" {
			t.Fatalf("unexpected state after validate: %+v", r.Data())
		}
	})

	// @test(MDL-VAL-001.S2#b8f40cab)
	t.Run("revalidating unchanged rule keeps rev constant", func(t *testing.T) {
		r.Validate("aaaaaaaa", "bbbbbbbb")
		if r.Rev() != 2 {
			t.Fatalf("unchanged validation must not change rev, got %d", r.Rev())
		}
	})

	r.Reject()
	if r.Status() != domain.RuleDraft || r.ValidatedHash() != "" || r.GlossaryHash() != "" {
		t.Fatalf("unexpected state after reject: %+v", r.Data())
	}
}

// @test(MDL-STAT-001.S2#8dd49331)
func TestRuleValidateRecordsCurrentSemanticAndGlossaryHashes(t *testing.T) {
	r := sampleRule(t)
	d := r.Data()
	d.Terms = []string{"Rule"}
	r = domain.ReconstituteRule(d)
	g := domain.Glossary{
		Domain: "model",
		Terms:  []domain.Term{{Term: "Rule", Definition: "A normative rule."}},
	}
	semHash := domain.HashRule(r)
	glHash, err := domain.GlossaryHash(r.Terms(), g)
	if err != nil {
		t.Fatal(err)
	}
	r.Validate(semHash, glHash)
	if r.Status() != domain.RuleValidated {
		t.Fatalf("status = %s, want validated", r.Status())
	}
	if r.ValidatedHash() != semHash || r.GlossaryHash() != glHash {
		t.Fatalf("hashes = (%s, %s), want (%s, %s)", r.ValidatedHash(), r.GlossaryHash(), semHash, glHash)
	}
	if !r.IsFresh(semHash, glHash) {
		t.Fatal("expected validated rule to be fresh")
	}
}

// @test(MDL-HASH-003.S3#3d96315b)
func TestRuleRevalidateAfterPreviousValidatedRevision(t *testing.T) {
	r := sampleRule(t)
	g := domain.Glossary{Domain: "model"}
	h1 := domain.HashRule(r)
	gh1, err := domain.GlossaryHash(r.Terms(), g)
	if err != nil {
		t.Fatal(err)
	}
	r.Validate(h1, gh1)
	if r.Rev() != 2 {
		t.Fatalf("initial validate rev = %d, want 2", r.Rev())
	}

	d := r.Data()
	d.Statement = "Updated normative statement."
	r = domain.ReconstituteRule(d)
	r.MarkDraft()

	h2 := domain.HashRule(r)
	if h2 == h1 {
		t.Fatal("expected new semantic hash after statement edit")
	}
	r.Validate(h2, gh1)
	if r.Status() != domain.RuleValidated || r.Rev() != 3 || r.ValidatedHash() != h2 || r.GlossaryHash() != gh1 {
		t.Fatalf("unexpected state after revalidation: %+v", r.Data())
	}
}

// @test(MDL-HASH-004.S2#6d07e0be)
func TestRuleRevalidateWithChangedGlossaryHash(t *testing.T) {
	r := sampleRule(t)
	d := r.Data()
	d.Terms = []string{"Member"}
	r = domain.ReconstituteRule(d)
	g1 := domain.Glossary{
		Domain: "model",
		Terms:  []domain.Term{{Term: "Member", Definition: "An active participant."}},
	}
	semHash := domain.HashRule(r)
	gh1, err := domain.GlossaryHash(r.Terms(), g1)
	if err != nil {
		t.Fatal(err)
	}
	r.Validate(semHash, gh1)
	if r.Rev() != 2 {
		t.Fatalf("rev = %d, want 2", r.Rev())
	}
	r.MarkDraft()

	g2 := domain.Glossary{
		Domain: "model",
		Terms:  []domain.Term{{Term: "Member", Definition: "A verified participant."}},
	}
	gh2, err := domain.GlossaryHash(r.Terms(), g2)
	if err != nil {
		t.Fatal(err)
	}
	if gh2 == gh1 {
		t.Fatal("expected glossary hash to change after definition edit")
	}
	r.Validate(semHash, gh2)
	if r.Status() != domain.RuleValidated {
		t.Fatalf("status = %s, want validated", r.Status())
	}
	if r.ValidatedHash() != semHash {
		t.Fatalf("validated_hash = %s, want unchanged %s", r.ValidatedHash(), semHash)
	}
	if r.GlossaryHash() != gh2 {
		t.Fatalf("glossary_hash = %s, want %s", r.GlossaryHash(), gh2)
	}
	if r.Rev() != 3 {
		t.Fatalf("rev = %d, want 3 after glossary hash change", r.Rev())
	}
}

func TestIngressSemanticHash(t *testing.T) {
	now := time.Unix(0, 0)
	in1, err := domain.NewIngress(domain.IngressData{
		ID:            "SHR-IN-001",
		Kind:          "http",
		Operation:     "GET /items",
		Actor:         "human",
		Rules:         []string{"SHR-ACL-001", "SHR-ACL-002"},
		Authorization: []string{"SHR-ACL-001"},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	base := domain.HashIngress(in1)

	// @test(MDL-ING-001.S3#f7759c61)
	t.Run("reordering rules keeps ingress semantic hash unchanged", func(t *testing.T) {
		in2, err := domain.NewIngress(domain.IngressData{
			ID:            "SHR-IN-001",
			Kind:          "http",
			Operation:     "GET /items",
			Actor:         "human",
			Rules:         []string{"SHR-ACL-002", "SHR-ACL-001"},
			Authorization: []string{"SHR-ACL-001"},
		}, now)
		if err != nil {
			t.Fatal(err)
		}
		if got := domain.HashIngress(in2); got != base {
			t.Fatalf("reordered rules hash = %s, want %s", got, base)
		}
	})

	// @test(MDL-ING-001.S4#42b7a671)
	t.Run("changing operation path changes ingress semantic hash", func(t *testing.T) {
		in3, err := domain.NewIngress(domain.IngressData{
			ID:            "SHR-IN-001",
			Kind:          "http",
			Operation:     "POST /items",
			Actor:         "human",
			Rules:         []string{"SHR-ACL-001", "SHR-ACL-002"},
			Authorization: []string{"SHR-ACL-001"},
		}, now)
		if err != nil {
			t.Fatal(err)
		}
		if got := domain.HashIngress(in3); got == base {
			t.Fatal("operation change did not change ingress semantic hash")
		}
	})
}
