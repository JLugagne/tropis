package app_test

import (
	"context"
	"testing"

	"github.com/JLugagne/tropis/internal/pkg/reqcache"
	"github.com/JLugagne/tropis/internal/traceability/app"
	"github.com/JLugagne/tropis/internal/traceability/domain"
	"github.com/JLugagne/tropis/internal/traceability/domain/modelport"
	"github.com/JLugagne/tropis/internal/traceability/domain/modelport/modelporttest"
	"github.com/JLugagne/tropis/internal/traceability/domain/sourcescan/sourcescantest"
)

func TestVerifyAndReportShareScanWithinRequestCache(t *testing.T) {
	scanCalls := 0
	snap := &modelport.Snapshot{
		Config: baseConfig(),
		Rules:  []modelport.RuleView{rule(scenario("S1", s1Hash))},
	}
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*modelport.Snapshot, error) { return snap, nil },
	}
	scanner := &sourcescantest.MockScanner{
		ScanFn: func(ctx context.Context, tropisRoot string, exclude []string, kinds []string) ([]domain.Tag, []domain.MalformedTag, []domain.Warning, error) {
			scanCalls++
			return []domain.Tag{
				tag("implements", "SHR-ACL-012", ruleHash, 10),
				tag("test", "SHR-ACL-012.S1", s1Hash, 20),
			}, nil, nil, nil
		},
	}
	a := app.New(app.Deps{Model: model, Scanner: scanner})

	cached := reqcache.WithCache(context.Background())
	if _, err := a.Verify(cached); err != nil {
		t.Fatalf("Verify 1: %v", err)
	}
	if _, err := a.Verify(cached); err != nil {
		t.Fatalf("Verify 2: %v", err)
	}
	if _, err := a.Report(cached, ""); err != nil {
		t.Fatalf("Report: %v", err)
	}
	if scanCalls != 1 {
		t.Fatalf("within request cache: scanCalls = %d, want 1", scanCalls)
	}

	// A fresh request context must recompute from disk.
	if _, err := a.Verify(reqcache.WithCache(context.Background())); err != nil {
		t.Fatalf("Verify fresh request: %v", err)
	}
	if scanCalls != 2 {
		t.Fatalf("new request cache: scanCalls = %d, want 2", scanCalls)
	}

	// An uncached context must recompute every time.
	if _, err := a.Verify(context.Background()); err != nil {
		t.Fatalf("Verify uncached: %v", err)
	}
	if scanCalls != 3 {
		t.Fatalf("uncached context: scanCalls = %d, want 3", scanCalls)
	}
}
