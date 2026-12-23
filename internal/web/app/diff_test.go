package app_test

import (
	"context"
	"strings"
	"testing"

	"github.com/JLugagne/tropis/internal/web/domain"
	"github.com/JLugagne/tropis/internal/web/domain/filestore/filestoretest"
	"github.com/JLugagne/tropis/internal/web/domain/modelport/modelporttest"
	"github.com/JLugagne/tropis/internal/web/domain/reviewport/reviewporttest"
	"github.com/JLugagne/tropis/internal/web/domain/traceport/traceporttest"
)

func TestGetRuleReviewDiffAgainstLastValidatedCommit(t *testing.T) {
	ctx := context.Background()

	oldValidatedYAML := `id: CLI-RDY-001
domain: cli
title: Ready command
status: validated
rev: 2
validated_hash: 0c6e476c
statement: The ready command reports readiness.
terms: [Subcommand, OldTerm]
invariants:
  - id: CLI-RDY-001.I1
    text: Unchanged invariant.
  - id: CLI-RDY-001.I2
    text: Old invariant text.
  - id: CLI-RDY-001.I3
    text: Removed invariant text.
scenarios:
  - id: CLI-RDY-001.S1
    given: All rules validated.
    when: tropis ready runs.
    then: Exit 0.
links:
  - { type: relates_to, target: CLI-CHK-001 }
`
	currentDraftYAML := `id: CLI-RDY-001
domain: cli
title: Ready command
status: draft
rev: 2
statement: The ready command runs check first and reports readiness.
terms: [Subcommand, NewTerm]
invariants:
  - id: CLI-RDY-001.I1
    text: Unchanged invariant.
  - id: CLI-RDY-001.I2
    text: Updated invariant text.
scenarios:
  - id: CLI-RDY-001.S1
    given: All rules validated.
    when: tropis ready runs.
    then: Exit 0.
  - id: CLI-RDY-001.S2
    given: Check fails.
    when: tropis ready runs.
    then: Exit 1.
links:
  - { type: relates_to, target: CLI-CHK-001 }
  - { type: depends_on, target: MDL-STAT-001 }
`

	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*domain.Snapshot, error) {
			return &domain.Snapshot{
				Config: domain.Config{Root: "docs/specs"},
				Rules: []domain.RuleView{{
					ID:           "CLI-RDY-001",
					Domain:       "cli",
					Title:        "Ready command",
					Status:       "draft",
					Rev:          2,
					SemanticHash: "5aefcf9a",
					Statement:    "The ready command runs check first and reports readiness.",
					Terms:        []domain.Term{{Term: "Subcommand"}, {Term: "NewTerm"}},
					Invariants: []domain.Invariant{
						{ID: "CLI-RDY-001.I1", Text: "Unchanged invariant."},
						{ID: "CLI-RDY-001.I2", Text: "Updated invariant text."},
					},
					Scenarios: []domain.Scenario{
						{ID: "CLI-RDY-001.S1", Given: "All rules validated.", When: "tropis ready runs.", Then: "Exit 0."},
						{ID: "CLI-RDY-001.S2", Given: "Check fails.", When: "tropis ready runs.", Then: "Exit 1."},
					},
					Links: []domain.Link{
						{Type: "relates_to", Target: "CLI-CHK-001"},
						{Type: "depends_on", Target: "MDL-STAT-001"},
					},
				}},
			}, nil
		},
	}
	review := &reviewporttest.MockReview{
		ListCommentsFn: func(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) { return nil, nil },
		ListInboxFn:    func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) { return nil, nil },
	}
	trace := &traceporttest.MockVerify{
		VerifyFn: func(ctx context.Context) (*domain.VerificationReport, error) {
			return &domain.VerificationReport{}, nil
		},
	}
	files := &filestoretest.MockFileStore{
		ReadHistoryFn: func(ctx context.Context, relPath string, limit int) ([]domain.FileRevision, error) {
			if relPath != "docs/specs/domains/cli/rules/CLI-RDY-001.yaml" {
				t.Fatalf("unexpected relPath: %q", relPath)
			}
			return []domain.FileRevision{
				{Commit: "bc4b7d9", At: "2026-12-22T15:00:00Z", Content: currentDraftYAML},
				{Commit: "2a31fc6", At: "2026-12-22T13:00:00Z", Content: oldValidatedYAML},
			}, nil
		},
		ReadFn: func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
			return &domain.FileContent{Path: relPath, Content: currentDraftYAML, ETag: "etag1", Editable: true}, nil
		},
	}

	a := newApp(model, review, trace, files)
	detail, err := a.GetRule(ctx, "CLI-RDY-001")
	if err != nil {
		t.Fatalf("GetRule: %v", err)
	}
	diff := detail.ReviewDiff
	if diff == nil {
		t.Fatal("expected ReviewDiff, got nil")
	}
	if diff.BaseCommit != "2a31fc6" || diff.BaseStatus != "validated" || diff.BaseHash != "0c6e476c" {
		t.Fatalf("unexpected baseline: %+v", diff)
	}
	stmt, ok := diff.Fields["statement"]
	if !ok || stmt.Status != "modified" || !strings.Contains(stmt.After, "runs check first") {
		t.Fatalf("unexpected statement diff: %+v", diff.Fields)
	}
	if _, hasTitle := diff.Fields["title"]; hasTitle {
		t.Fatalf("unchanged title should not appear in diff.Fields")
	}

	unitsByID := map[string]domain.UnitDiff{}
	for _, u := range diff.Units {
		unitsByID[u.ID] = u
	}
	if unitsByID["CLI-RDY-001.I2"].Status != "modified" {
		t.Fatalf("expected I2 modified, got %+v", unitsByID)
	}
	if unitsByID["CLI-RDY-001.I3"].Status != "removed" {
		t.Fatalf("expected I3 removed, got %+v", unitsByID)
	}
	if unitsByID["CLI-RDY-001.S2"].Status != "added" {
		t.Fatalf("expected S2 added, got %+v", unitsByID)
	}
	if _, unchanged := unitsByID["CLI-RDY-001.I1"]; unchanged {
		t.Fatalf("unchanged I1 should not appear in diff.Units")
	}
	if len(diff.AddedTerms) != 1 || diff.AddedTerms[0] != "NewTerm" || len(diff.RemovedTerms) != 1 || diff.RemovedTerms[0] != "OldTerm" {
		t.Fatalf("unexpected term diff: +%v -%v", diff.AddedTerms, diff.RemovedTerms)
	}
	if len(diff.AddedLinks) != 1 || diff.AddedLinks[0].Target != "MDL-STAT-001" {
		t.Fatalf("unexpected link diff: +%v -%v", diff.AddedLinks, diff.RemovedLinks)
	}
	if !strings.Contains(diff.UnifiedDiff, "-statement:") || !strings.Contains(diff.UnifiedDiff, "+statement:") {
		t.Fatalf("unexpected unified diff:\n%s", diff.UnifiedDiff)
	}
}

func TestGetDecisionReviewDiffAgainstLastAcceptedCommit(t *testing.T) {
	ctx := context.Background()
	oldADR := `id: ADR-0004
kind: adr
title: Embedded Web UI
status: accepted
rev: 1
validated_hash: 11112222
context: Old context.
decision: Old decision.
consequences: Same consequences.
`
	newADR := `id: ADR-0004
kind: adr
title: Embedded Web UI
status: proposed
rev: 1
context: Old context.
decision: New decision with Mermaid.
consequences: Same consequences.
`
	model := &modelporttest.MockModel{
		ConfigFn: func(ctx context.Context) (domain.Config, error) {
			return domain.Config{Root: "docs/specs"}, nil
		},
	}
	review := &reviewporttest.MockReview{
		GetDecisionFn: func(ctx context.Context, id string) (*domain.Decision, error) {
			return &domain.Decision{
				ID:           "ADR-0004",
				Kind:         "adr",
				Title:        "Embedded Web UI",
				Status:       "proposed",
				Rev:          1,
				Context:      "Old context.",
				Decision:     "New decision with Mermaid.",
				Consequences: "Same consequences.",
				SemanticHash: "33334444",
			}, nil
		},
		ListCommentsFn: func(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) { return nil, nil },
		ListInboxFn:    func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) { return nil, nil },
	}
	files := &filestoretest.MockFileStore{
		ReadHistoryFn: func(ctx context.Context, relPath string, limit int) ([]domain.FileRevision, error) {
			return []domain.FileRevision{
				{Commit: "abc1234", At: "2026-12-22T12:00:00Z", Content: oldADR},
			}, nil
		},
		ReadFn: func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
			return &domain.FileContent{Path: relPath, Content: newADR, ETag: "e2", Editable: true}, nil
		},
	}

	a := newApp(model, review, &traceporttest.MockVerify{}, files)
	dec, err := a.GetDecision(ctx, "ADR-0004")
	if err != nil {
		t.Fatalf("GetDecision: %v", err)
	}
	if dec.ReviewDiff == nil || dec.ReviewDiff.BaseCommit != "abc1234" || dec.ReviewDiff.Fields["decision"].Status != "modified" {
		t.Fatalf("unexpected decision review diff: %+v", dec.ReviewDiff)
	}
}

func TestGetRuleReviewDiffSkipsStaleValidatedCommit(t *testing.T) {
	ctx := context.Background()
	staleCommitYAML := `id: CLI-RDY-001
domain: cli
title: Ready command
status: validated
rev: 2
validated_hash: freshhash
statement: Unsynced manual edit while still marked validated.
`
	freshCommitYAML := `id: CLI-RDY-001
domain: cli
title: Ready command
status: validated
rev: 2
validated_hash: freshhash
statement: Original genuinely validated statement.
`
	currentDraftYAML := `id: CLI-RDY-001
domain: cli
title: Ready command
status: draft
rev: 2
statement: New draft statement.
`
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*domain.Snapshot, error) {
			return &domain.Snapshot{
				Config: domain.Config{Root: "docs/specs"},
				Rules: []domain.RuleView{{
					ID:           "CLI-RDY-001",
					Domain:       "cli",
					Title:        "Ready command",
					Status:       "draft",
					Rev:          2,
					SemanticHash: "newhash0",
					Statement:    "New draft statement.",
				}},
			}, nil
		},
		HashesOverrideFn: func(ctx context.Context, path string, content []byte) (*domain.HashView, error) {
			if strings.Contains(string(content), "Unsynced manual edit") {
				return &domain.HashView{ID: "CLI-RDY-001", Kind: "rule", Hash: "stale999"}, nil
			}
			return &domain.HashView{ID: "CLI-RDY-001", Kind: "rule", Hash: "freshhash"}, nil
		},
	}
	review := &reviewporttest.MockReview{
		ListCommentsFn: func(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) { return nil, nil },
		ListInboxFn:    func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) { return nil, nil },
	}
	trace := &traceporttest.MockVerify{
		VerifyFn: func(ctx context.Context) (*domain.VerificationReport, error) {
			return &domain.VerificationReport{}, nil
		},
	}
	files := &filestoretest.MockFileStore{
		ReadHistoryFn: func(ctx context.Context, relPath string, limit int) ([]domain.FileRevision, error) {
			return []domain.FileRevision{
				{Commit: "stale111", At: "2026-12-22T14:00:00Z", Content: staleCommitYAML},
				{Commit: "fresh222", At: "2026-12-22T12:00:00Z", Content: freshCommitYAML},
			}, nil
		},
		ReadFn: func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
			return &domain.FileContent{Path: relPath, Content: currentDraftYAML, ETag: "e1", Editable: true}, nil
		},
	}

	a := newApp(model, review, trace, files)
	detail, err := a.GetRule(ctx, "CLI-RDY-001")
	if err != nil {
		t.Fatalf("GetRule: %v", err)
	}
	if detail.ReviewDiff == nil || detail.ReviewDiff.BaseCommit != "fresh222" {
		t.Fatalf("expected baseline commit fresh222 (skipping stale validated commit), got %+v", detail.ReviewDiff)
	}
}

func TestGetRuleReviewDiffDetectsInvariantVerifyChange(t *testing.T) {
	ctx := context.Background()
	oldValidatedYAML := `id: CLI-RDY-001
domain: cli
title: Ready command
status: validated
rev: 2
validated_hash: oldhash1
statement: The ready command reports readiness.
invariants:
  - id: CLI-RDY-001.I1
    text: Unchanged invariant without verify.
  - id: CLI-RDY-001.I2
    text: Invariant whose verify changes.
    verify:
      - test
`
	currentDraftYAML := `id: CLI-RDY-001
domain: cli
title: Ready command
status: draft
rev: 2
statement: The ready command reports readiness.
invariants:
  - id: CLI-RDY-001.I1
    text: Unchanged invariant without verify.
  - id: CLI-RDY-001.I2
    text: Invariant whose verify changes.
    verify:
      - property
`
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*domain.Snapshot, error) {
			return &domain.Snapshot{
				Config: domain.Config{Root: "docs/specs"},
				Rules: []domain.RuleView{{
					ID:           "CLI-RDY-001",
					Domain:       "cli",
					Title:        "Ready command",
					Status:       "draft",
					Rev:          2,
					SemanticHash: "newhash2",
					Statement:    "The ready command reports readiness.",
					Invariants: []domain.Invariant{
						{ID: "CLI-RDY-001.I1", Text: "Unchanged invariant without verify."},
						{ID: "CLI-RDY-001.I2", Text: "Invariant whose verify changes.", Verify: []string{"property"}},
					},
				}},
			}, nil
		},
	}
	review := &reviewporttest.MockReview{
		ListCommentsFn: func(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) { return nil, nil },
		ListInboxFn:    func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) { return nil, nil },
	}
	trace := &traceporttest.MockVerify{
		VerifyFn: func(ctx context.Context) (*domain.VerificationReport, error) {
			return &domain.VerificationReport{}, nil
		},
	}
	files := &filestoretest.MockFileStore{
		ReadHistoryFn: func(ctx context.Context, relPath string, limit int) ([]domain.FileRevision, error) {
			return []domain.FileRevision{
				{Commit: "base123", At: "2026-12-22T12:00:00Z", Content: oldValidatedYAML},
			}, nil
		},
		ReadFn: func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
			return &domain.FileContent{Path: relPath, Content: currentDraftYAML, ETag: "e1", Editable: true}, nil
		},
	}

	a := newApp(model, review, trace, files)
	detail, err := a.GetRule(ctx, "CLI-RDY-001")
	if err != nil {
		t.Fatalf("GetRule: %v", err)
	}
	if detail.ReviewDiff == nil {
		t.Fatal("expected ReviewDiff when invariant verify changes, got nil")
	}
	if len(detail.ReviewDiff.Units) != 1 {
		t.Fatalf("diff.Units = %+v, want 1 modified invariant unit", detail.ReviewDiff.Units)
	}
	u := detail.ReviewDiff.Units[0]
	if u.ID != "CLI-RDY-001.I2" || u.Kind != "invariant" || u.Status != "modified" {
		t.Fatalf("unit diff = %+v, want modified invariant CLI-RDY-001.I2", u)
	}
}
