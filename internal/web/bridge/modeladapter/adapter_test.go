package modeladapter_test

import (
	"context"
	"testing"

	modeldomain "github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/web/bridge/modeladapter"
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

func TestSnapshotCopiesInvariantVerify(t *testing.T) {
	rule := modeldomain.ReconstituteRule(modeldomain.RuleData{
		ID:        "SHR-ACL-012",
		Domain:    "sharing",
		Title:     "Readers cannot write",
		Status:    modeldomain.RuleValidated,
		Rev:       1,
		Traceable: true,
		Statement: "A reader cannot modify a document.",
		Invariants: []modeldomain.Invariant{
			{ID: "SHR-ACL-012.I1", Text: "Reader implies no write.", Verify: []string{"property", "test"}},
			{ID: "SHR-ACL-012.I2", Text: "Document stays unchanged."},
		},
	})
	ref := modeldomain.NewReferential(modeldomain.DefaultConfig())
	ref.Rules = []*modeldomain.Rule{rule}

	adapter := modeladapter.New(&fakeQueries{ref: ref})
	snap, err := adapter.Snapshot(context.Background())
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	if len(snap.Rules) != 1 || len(snap.Rules[0].Invariants) != 2 {
		t.Fatalf("rules = %+v", snap.Rules)
	}
	inv1 := snap.Rules[0].Invariants[0]
	if inv1.ID != "SHR-ACL-012.I1" || len(inv1.Verify) != 2 || inv1.Verify[0] != "property" || inv1.Verify[1] != "test" {
		t.Fatalf("inv1 = %+v, want Verify [property test]", inv1)
	}
	inv2 := snap.Rules[0].Invariants[1]
	if inv2.ID != "SHR-ACL-012.I2" || len(inv2.Verify) != 0 {
		t.Fatalf("inv2 = %+v, want empty Verify", inv2)
	}
}
