package domain_test

import (
	"reflect"
	"testing"

	"github.com/JLugagne/tropis/internal/model/domain"
)

func linkedRule(id string, statement string, links ...domain.Link) *domain.Rule {
	return domain.ReconstituteRule(domain.RuleData{
		ID:        domain.RuleID(id),
		Domain:    "sharing",
		Title:     "Rule " + id,
		Status:    domain.RuleDraft,
		Rev:       1,
		Traceable: true,
		Statement: statement,
		Links:     links,
	})
}

// @test(MDL-LINK-001.S1#d697f9cd)
func TestLinkDependencyImpactAndHashIsolation(t *testing.T) {
	ruleA := linkedRule("SHR-ACL-001", "Rule A statement.", domain.Link{
		Type:   domain.LinkDependsOn,
		Target: "SHR-ACL-002",
	})
	ruleB := linkedRule("SHR-ACL-002", "Rule B original statement.")

	hashABefore := domain.HashRule(ruleA)

	// Edit and validate target rule B.
	dB := ruleB.Data()
	dB.Statement = "Rule B revised statement."
	ruleB = domain.ReconstituteRule(dB)
	ruleB.Validate(domain.HashRule(ruleB), domain.CanonicalHash([]any{}))

	ref := domain.NewReferential(domain.DefaultConfig())
	ref.Rules = []*domain.Rule{ruleA, ruleB}

	dependents := domain.TransitiveDependents(ref, "SHR-ACL-002")
	if !reflect.DeepEqual(dependents, []string{"SHR-ACL-001"}) {
		t.Fatalf("TransitiveDependents(SHR-ACL-002) = %v, want [SHR-ACL-001]", dependents)
	}
	if hashAAfter := domain.HashRule(ruleA); hashAAfter != hashABefore {
		t.Fatalf("editing target rule changed dependent hash: %s != %s", hashAAfter, hashABefore)
	}
}

// @test(MDL-LINK-001.S3#7a7c9690)
func TestLinkGraphTransitiveChain(t *testing.T) {
	ruleA := linkedRule("SHR-ACL-001", "A.", domain.Link{Type: domain.LinkDependsOn, Target: "SHR-ACL-002"})
	ruleB := linkedRule("SHR-ACL-002", "B.", domain.Link{Type: domain.LinkDependsOn, Target: "SHR-ACL-003"})
	ruleC := linkedRule("SHR-ACL-003", "C.")

	ref := domain.NewReferential(domain.DefaultConfig())
	ref.Rules = []*domain.Rule{ruleA, ruleB, ruleC}

	g := domain.BuildLinkGraph(ref)
	steps := domain.WalkLinks(g, "SHR-ACL-001")
	wantSteps := []domain.PathStep{
		{ID: "SHR-ACL-002", Type: domain.LinkDependsOn},
		{ID: "SHR-ACL-003", Type: domain.LinkDependsOn},
	}
	if !reflect.DeepEqual(steps, wantSteps) {
		t.Fatalf("WalkLinks() = %+v, want %+v", steps, wantSteps)
	}

	closure := domain.DependsOnClosure(ref, "SHR-ACL-001")
	wantClosure := []string{"SHR-ACL-001", "SHR-ACL-002", "SHR-ACL-003"}
	if !reflect.DeepEqual(closure, wantClosure) {
		t.Fatalf("DependsOnClosure() = %v, want %v", closure, wantClosure)
	}

	deps := domain.TransitiveDependents(ref, "SHR-ACL-003")
	wantDeps := []string{"SHR-ACL-001", "SHR-ACL-002"}
	if !reflect.DeepEqual(deps, wantDeps) {
		t.Fatalf("TransitiveDependents() = %v, want %v", deps, wantDeps)
	}
}

// @test(MDL-LINK-001.S4#a7ee6012)
func TestLinkGraphCycleTerminates(t *testing.T) {
	ruleA := linkedRule("SHR-ACL-001", "A.", domain.Link{Type: domain.LinkDependsOn, Target: "SHR-ACL-002"})
	ruleB := linkedRule("SHR-ACL-002", "B.", domain.Link{Type: domain.LinkDependsOn, Target: "SHR-ACL-001"})

	ref := domain.NewReferential(domain.DefaultConfig())
	ref.Rules = []*domain.Rule{ruleA, ruleB}

	g := domain.BuildLinkGraph(ref)
	steps := domain.WalkLinks(g, "SHR-ACL-001")
	wantSteps := []domain.PathStep{{ID: "SHR-ACL-002", Type: domain.LinkDependsOn}}
	if !reflect.DeepEqual(steps, wantSteps) {
		t.Fatalf("WalkLinks() on cycle = %+v, want %+v", steps, wantSteps)
	}

	closure := domain.DependsOnClosure(ref, "SHR-ACL-001")
	if !reflect.DeepEqual(closure, []string{"SHR-ACL-001", "SHR-ACL-002"}) {
		t.Fatalf("DependsOnClosure() on cycle = %v, want [SHR-ACL-001 SHR-ACL-002]", closure)
	}

	deps := domain.TransitiveDependents(ref, "SHR-ACL-001")
	if !reflect.DeepEqual(deps, []string{"SHR-ACL-001", "SHR-ACL-002"}) {
		t.Fatalf("TransitiveDependents() on cycle = %v, want [SHR-ACL-001 SHR-ACL-002]", deps)
	}
}
