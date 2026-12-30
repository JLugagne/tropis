package modeladapter_test

import (
	"context"
	"testing"

	modeldomain "github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/traceability/bridge/modeladapter"
)

type fakeQueries struct {
	ref *modeldomain.Referential
	err error
}

func (f *fakeQueries) Config(ctx context.Context) (modeldomain.Config, error) {
	return modeldomain.Config{}, f.err
}

func (f *fakeQueries) ConfigAt(ctx context.Context, repoRoot string) (modeldomain.Config, error) {
	return modeldomain.Config{}, f.err
}

func (f *fakeQueries) Load(ctx context.Context) (*modeldomain.Referential, error) {
	return f.ref, f.err
}

func (f *fakeQueries) LoadAt(ctx context.Context, repoRoot string) (*modeldomain.Referential, error) {
	return f.ref, f.err
}

func (f *fakeQueries) Check(ctx context.Context) (*modeldomain.CheckReport, error) { return nil, nil }

func (f *fakeQueries) CheckOverride(ctx context.Context, path string, content []byte) (*modeldomain.CheckReport, error) {
	return nil, nil
}

func (f *fakeQueries) Describe(ctx context.Context, id string) (*modeldomain.Description, error) {
	return nil, nil
}

func (f *fakeQueries) List(ctx context.Context, kind string) ([]modeldomain.ListItem, error) {
	return nil, nil
}

func (f *fakeQueries) Glossaries(ctx context.Context, domainName string) ([]modeldomain.GlossaryView, error) {
	return nil, nil
}

func (f *fakeQueries) Hashes(ctx context.Context, id string) (*modeldomain.HashView, error) {
	return nil, nil
}

func (f *fakeQueries) HashesOverride(ctx context.Context, path string, content []byte) (*modeldomain.HashView, error) {
	return nil, nil
}

func (f *fakeQueries) FileExists(ctx context.Context, relPath string) (bool, error) {
	return false, nil
}

func TestSnapshotTranslatesReferentialAndHashes(t *testing.T) {
	rule := modeldomain.ReconstituteRule(modeldomain.RuleData{
		ID:         "SHR-ACL-012",
		Domain:     "sharing",
		Title:      "Readers cannot write",
		Status:     modeldomain.RuleValidated,
		Rev:        3,
		Traceable:  true,
		Statement:  "A reader cannot modify a document.",
		Invariants: []modeldomain.Invariant{{ID: "SHR-ACL-012.I1", Text: "Reader implies no write.", Verify: []string{"property"}}},
		Scenarios: []modeldomain.Scenario{{
			ID: "SHR-ACL-012.S1", Given: "A reader", When: "writes", Then: "it fails", Verify: []string{"test"},
		}},
	})
	ingress := modeldomain.ReconstituteIngress(modeldomain.IngressData{
		ID:            "SHR-IN-001",
		Kind:          "http",
		Operation:     "update",
		Actor:         "member",
		Rules:         []string{"SHR-ACL-012"},
		Authorization: []string{"SHR-ACL-012"},
	})
	ref := modeldomain.NewReferential(modeldomain.DefaultConfig())
	ref.Rules = []*modeldomain.Rule{rule}
	ref.Ingresses = []*modeldomain.Ingress{ingress}

	adapter := modeladapter.New(&fakeQueries{ref: ref})
	snap, err := adapter.Snapshot(context.Background())
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	if snap.Config.Root != "docs/specs" || snap.Config.VerifyMode != "any" || !snap.Config.RuleImplementation {
		t.Fatalf("config = %+v", snap.Config)
	}
	if len(snap.Config.Tags) == 0 || len(snap.Config.Verify) == 0 || len(snap.Config.ScanExclude) == 0 {
		t.Fatalf("config defaults missing: %+v", snap.Config)
	}
	if len(snap.Rules) != 1 || len(snap.Ingresses) != 1 {
		t.Fatalf("snapshot = %+v", snap)
	}
	rv := snap.Rules[0]
	if rv.ID != "SHR-ACL-012" || rv.Kind != "rule" || rv.Domain != "sharing" || rv.Title != "Readers cannot write" || rv.Status != "validated" || rv.Rev != 3 || !rv.Traceable {
		t.Fatalf("rule view = %+v", rv)
	}
	if rv.Hash != modeldomain.HashRule(rule) {
		t.Fatalf("rule hash = %q, want %q", rv.Hash, modeldomain.HashRule(rule))
	}
	if len(rv.Units) != 2 {
		t.Fatalf("units = %+v", rv.Units)
	}
	if rv.Units[0].ID != "SHR-ACL-012.I1" || rv.Units[0].Suffix != "I1" || rv.Units[0].Kind != "invariant" || rv.Units[0].Description != "Reader implies no write." || len(rv.Units[0].Verify) != 1 || rv.Units[0].Verify[0] != "property" {
		t.Fatalf("invariant view = %+v", rv.Units[0])
	}
	if rv.Units[1].ID != "SHR-ACL-012.S1" || rv.Units[1].Suffix != "S1" || rv.Units[1].Kind != "scenario" || rv.Units[1].Description != "Given A reader; when writes; then it fails" || len(rv.Units[1].Verify) != 1 {
		t.Fatalf("scenario view = %+v", rv.Units[1])
	}
	wantS1, _ := modeldomain.UnitHashFor(rule, "S1")
	if rv.Units[1].Hash != wantS1 {
		t.Fatalf("S1 hash = %q, want %q", rv.Units[1].Hash, wantS1)
	}
	iv := snap.Ingresses[0]
	if iv.ID != "SHR-IN-001" || iv.Kind != "ingress" || iv.IngressKind != "http" || iv.Operation != "update" || iv.Actor != "member" || iv.Status != "validated" {
		t.Fatalf("ingress view = %+v", iv)
	}
	if iv.Hash != modeldomain.HashIngress(ingress) {
		t.Fatalf("ingress hash = %q, want %q", iv.Hash, modeldomain.HashIngress(ingress))
	}
	if len(iv.Rules) != 1 || iv.Rules[0] != "SHR-ACL-012" {
		t.Fatalf("ingress rules = %+v", iv.Rules)
	}
}
