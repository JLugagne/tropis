package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JLugagne/tropis/internal/web/app"
	"github.com/JLugagne/tropis/internal/web/domain"
	"github.com/JLugagne/tropis/internal/web/domain/filestore/filestoretest"
	"github.com/JLugagne/tropis/internal/web/domain/modelport/modelporttest"
	"github.com/JLugagne/tropis/internal/web/domain/reviewport/reviewporttest"
	"github.com/JLugagne/tropis/internal/web/domain/traceport/traceporttest"
)

func newApp(model *modelporttest.MockModel, review *reviewporttest.MockReview, trace *traceporttest.MockVerify, files *filestoretest.MockFileStore) *app.App {
	if files != nil && files.ReadHistoryFn == nil {
		files.ReadHistoryFn = func(ctx context.Context, relPath string, limit int) ([]domain.FileRevision, error) {
			return nil, nil
		}
	}
	if model != nil && model.ConfigFn == nil {
		model.ConfigFn = func(ctx context.Context) (domain.Config, error) {
			return domain.Config{Root: "docs/specs"}, nil
		}
	}
	if model != nil && model.HashesOverrideFn == nil {
		model.HashesOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.HashView, error) {
			return nil, nil
		}
	}
	now := func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }
	return app.New(app.Deps{Model: model, Review: review, Trace: trace, Files: files, Now: now})
}

func TestOverviewCounts(t *testing.T) {
	ctx := context.Background()
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*domain.Snapshot, error) {
			return &domain.Snapshot{
				Config:  domain.Config{Root: "docs/specs"},
				Domains: []string{"a", "b"},
				Rules: []domain.RuleView{
					{ID: "X-A-001", Status: "validated"},
					{ID: "X-A-002", Status: "draft"},
					{ID: "X-A-003", Status: "deprecated"},
					{ID: "X-A-004", Status: "extracted"},
				},
				Ingresses: []domain.IngressView{{ID: "X-IN-001"}, {ID: "X-IN-002"}},
			}, nil
		},
	}
	review := &reviewporttest.MockReview{
		ListInboxFn: func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
			if filter.Status != "" || filter.Assigned != "" || filter.Blocking != nil {
				t.Fatalf("Overview called ListInbox with filter %+v, want empty", filter)
			}
			return []domain.InboxItem{
				{ID: "INB-0001", Status: "open", Blocking: true},
				{ID: "INB-0002", Status: "answered", Blocking: true},
				{ID: "INB-0003", Status: "resolved", Blocking: true},
				{ID: "INB-0004", Status: "wontfix"},
			}, nil
		},
		ListDecisionsFn: func(ctx context.Context) ([]domain.Decision, error) {
			return []domain.Decision{
				{ID: "ADR-0001", Status: "proposed"},
				{ID: "ADR-0002", Status: "accepted"},
				{ID: "ADR-0003", Status: "accepted"},
				{ID: "ADR-0004", Status: "superseded"},
				{ID: "ADR-0005", Status: "rejected"},
				{ID: "TDR-0001", Status: "draft"},
			}, nil
		},
		ListCommentsFn: func(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) {
			if filter.Target != "" || filter.Status != "" {
				t.Fatalf("Overview called ListComments with filter %+v, want empty", filter)
			}
			return []domain.Comment{
				{ID: "CMT-0001", Status: "open"},
				{ID: "CMT-0002", Status: "resolved"},
				{ID: "CMT-0003", Status: "open"},
			}, nil
		},
	}
	trace := &traceporttest.MockVerify{
		VerifyFn: func(ctx context.Context) (*domain.VerificationReport, error) {
			return &domain.VerificationReport{
				OK: false, StaleCount: 1, MissingCount: 2, UnknownCount: 3,
				MalformedCount: 4, OrphanCount: 5, DeprecatedCount: 6,
			}, nil
		},
	}
	a := newApp(model, review, trace, &filestoretest.MockFileStore{})
	overview, err := a.Overview(ctx)
	if err != nil {
		t.Fatalf("Overview: %v", err)
	}
	if overview.Domains != 2 {
		t.Errorf("Domains = %d, want 2", overview.Domains)
	}
	if overview.Rules != (domain.RuleCounts{Total: 4, Validated: 1, Draft: 1, Extracted: 1, Deprecated: 1}) {
		t.Errorf("Rules = %+v", overview.Rules)
	}
	if overview.Ingress != 2 {
		t.Errorf("Ingress = %d, want 2", overview.Ingress)
	}
	if overview.Inbox != (domain.InboxCounts{Total: 4, Open: 1, Answered: 1, Resolved: 1, Wontfix: 1, Blocking: 2}) {
		t.Errorf("Inbox = %+v", overview.Inbox)
	}
	if overview.Decisions != (domain.DecisionCounts{Total: 6, Proposed: 1, Accepted: 2, Rejected: 1, Superseded: 1, Draft: 1}) {
		t.Errorf("Decisions = %+v", overview.Decisions)
	}
	if overview.Verification != (domain.VerificationCounts{OK: false, Stale: 1, Missing: 2, Unknown: 3, Malformed: 4, Orphans: 5, Deprecated: 6}) {
		t.Errorf("Verification = %+v", overview.Verification)
	}
	if overview.Comments != (domain.CommentCounts{Total: 3, Open: 2, Resolved: 1}) {
		t.Errorf("Comments = %+v", overview.Comments)
	}
}

func TestListRulesSummaryFreshAndBlocking(t *testing.T) {
	ctx := context.Background()
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*domain.Snapshot, error) {
			return &domain.Snapshot{Rules: []domain.RuleView{
				{ID: "X-A-002", Title: "Second", Status: "draft", Rev: 1, SemanticHash: "s2", CurrentGlossaryHash: "g2"},
				{ID: "X-A-001", Title: "First", Status: "validated", Rev: 2, ValidatedHash: "s1", GlossaryHash: "g1", SemanticHash: "s1", CurrentGlossaryHash: "g1"},
				{ID: "X-A-003", Title: "Changed", Status: "validated", Rev: 2, ValidatedHash: "old", GlossaryHash: "g3", SemanticHash: "s3", CurrentGlossaryHash: "g3"},
			}}, nil
		},
	}
	review := &reviewporttest.MockReview{
		ListInboxFn: func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
			return []domain.InboxItem{
				{ID: "INB-0001", Status: "open", Blocking: true, Target: []string{"X-A-001"}},
				{ID: "INB-0002", Status: "answered", Blocking: true, Target: []string{"X-A-002"}},
				{ID: "INB-0003", Status: "resolved", Blocking: true, Target: []string{"X-A-003"}},
			}, nil
		},
	}
	a := newApp(model, review, &traceporttest.MockVerify{}, &filestoretest.MockFileStore{})
	rules, err := a.ListRules(ctx)
	if err != nil {
		t.Fatalf("ListRules: %v", err)
	}
	if len(rules) != 3 || rules[0].ID != "X-A-001" || rules[1].ID != "X-A-002" || rules[2].ID != "X-A-003" {
		t.Fatalf("ListRules order = %+v", rules)
	}
	if !rules[0].Fresh || rules[0].Blocking != true {
		t.Errorf("rule 001 fresh=%v blocking=%v", rules[0].Fresh, rules[0].Blocking)
	}
	if rules[1].Fresh || !rules[1].Blocking {
		t.Errorf("rule 002 fresh=%v blocking=%v, want false/true", rules[1].Fresh, rules[1].Blocking)
	}
	if rules[2].Fresh || rules[2].Blocking {
		t.Errorf("rule 003 fresh=%v blocking=%v, want false/false", rules[2].Fresh, rules[2].Blocking)
	}
}

func TestListDecisionsSortedFreshAndBlocking(t *testing.T) {
	ctx := context.Background()
	review := &reviewporttest.MockReview{
		ListDecisionsFn: func(ctx context.Context) ([]domain.Decision, error) {
			return []domain.Decision{
				{ID: "ADR-0002", Kind: "adr", Title: "Two", Status: "accepted", Rev: 2, ValidatedHash: "h2", SemanticHash: "h2"},
				{ID: "ADR-0001", Kind: "adr", Title: "One", Status: "accepted", Rev: 2, ValidatedHash: "old", SemanticHash: "h1"},
				{ID: "TDR-0001", Kind: "tdr", Title: "Three", Status: "proposed", Rev: 1, SemanticHash: "h3"},
			}, nil
		},
		ListInboxFn: func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
			return []domain.InboxItem{
				{ID: "INB-0001", Status: "open", Blocking: true, Target: []string{"ADR-0001"}},
			}, nil
		},
	}
	a := newApp(&modelporttest.MockModel{}, review, &traceporttest.MockVerify{}, &filestoretest.MockFileStore{})
	decisions, err := a.ListDecisions(ctx)
	if err != nil {
		t.Fatalf("ListDecisions: %v", err)
	}
	if len(decisions) != 3 || decisions[0].ID != "ADR-0001" || decisions[1].ID != "ADR-0002" || decisions[2].ID != "TDR-0001" {
		t.Fatalf("ListDecisions order = %+v", decisions)
	}
	if decisions[0].Fresh || !decisions[0].Blocking {
		t.Errorf("ADR-0001 fresh=%v blocking=%v, want false/true", decisions[0].Fresh, decisions[0].Blocking)
	}
	if !decisions[1].Fresh || decisions[1].Blocking {
		t.Errorf("ADR-0002 fresh=%v blocking=%v, want true/false", decisions[1].Fresh, decisions[1].Blocking)
	}
	if decisions[2].Fresh || decisions[2].Blocking {
		t.Errorf("TDR-0001 fresh=%v blocking=%v, want false/false", decisions[2].Fresh, decisions[2].Blocking)
	}
}

// @test(WEB-RULE-001.S1#f0a5e60e)
func TestGetRuleDetail(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*domain.Snapshot, error) {
			return &domain.Snapshot{Rules: []domain.RuleView{{
				ID: "X-A-001", Domain: "a", Title: "Rule", Status: "validated", Rev: 3,
				ValidatedHash: "h1", GlossaryHash: "g1", SemanticHash: "h1", CurrentGlossaryHash: "g1",
				Statement: "Statement.", Terms: []domain.Term{{Term: "Rule", Definition: "Def"}},
				Invariants: []domain.Invariant{{ID: "X-A-001.I1", Text: "Inv", Verify: []string{"property"}}},
				UnitHashes: map[string]string{"I1": "u1"},
			}}}, nil
		},
	}
	review := &reviewporttest.MockReview{
		ListCommentsFn: func(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) {
			if filter.Target != "X-A-001" {
				t.Fatalf("ListComments target = %q", filter.Target)
			}
			return []domain.Comment{{ID: "CMT-0001", Target: "X-A-001", Author: "human", At: now, Text: "note", Status: "open"}}, nil
		},
		ListInboxFn: func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
			return []domain.InboxItem{{ID: "INB-0001", Title: "Block", Status: "open", Blocking: true, Target: []string{"X-A-001"}}}, nil
		},
	}
	trace := &traceporttest.MockVerify{
		VerifyFn: func(ctx context.Context) (*domain.VerificationReport, error) {
			return &domain.VerificationReport{Documents: []domain.VerificationDocument{{ID: "X-A-001", Kind: "rule", OK: false}}}, nil
		},
	}
	a := newApp(model, review, trace, &filestoretest.MockFileStore{})
	detail, err := a.GetRule(ctx, "X-A-001")
	if err != nil {
		t.Fatalf("GetRule: %v", err)
	}
	if !detail.Fresh || detail.Statement != "Statement." || len(detail.Terms) != 1 || detail.UnitHashes["I1"] != "u1" {
		t.Errorf("detail = %+v", detail)
	}
	if len(detail.Invariants) != 1 || len(detail.Invariants[0].Verify) != 1 || detail.Invariants[0].Verify[0] != "property" {
		t.Errorf("invariants = %+v, want Verify [property]", detail.Invariants)
	}
	if detail.Verification == nil || detail.Verification.ID != "X-A-001" {
		t.Errorf("verification = %+v", detail.Verification)
	}
	if len(detail.Comments) != 1 || len(detail.Blocking) != 1 || detail.Blocking[0].ID != "INB-0001" {
		t.Errorf("comments=%+v blocking=%+v", detail.Comments, detail.Blocking)
	}
}

func TestGetRuleUnknown(t *testing.T) {
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*domain.Snapshot, error) {
			return &domain.Snapshot{}, nil
		},
	}
	a := newApp(model, &reviewporttest.MockReview{}, &traceporttest.MockVerify{}, &filestoretest.MockFileStore{})
	_, err := a.GetRule(context.Background(), "X-A-999")
	if !errors.Is(err, domain.ErrNotFound) || !errors.Is(err, domain.ErrRuleNotFound) {
		t.Fatalf("GetRule error = %v, want ErrRuleNotFound", err)
	}
}

// @test(WEB-INB-001.S1#f041a5ff)
func TestGetDynamicDetailsAndFilters(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	blocking := true
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*domain.Snapshot, error) {
			return &domain.Snapshot{Ingresses: []domain.IngressView{{
				ID: "X-IN-001", Domain: "a", Kind: "http", Operation: "GET /", Actor: "human",
				Rules: []string{"X-A-001"}, Authorization: []string{"X-A-001"},
				SemanticHash: "ih",
			}}}, nil
		},
	}
	review := &reviewporttest.MockReview{
		GetDecisionFn: func(ctx context.Context, id string) (*domain.Decision, error) {
			return &domain.Decision{
				ID: id, Kind: "adr", Title: "Dec", Status: "accepted", Rev: 2,
				ValidatedHash: "dh", SemanticHash: "dh", Context: "ctx", Decision: "dec", Consequences: "cons",
			}, nil
		},
		ListCommentsFn: func(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) {
			return []domain.Comment{{ID: "CMT-0001", Target: filter.Target, At: now, Status: "open"}}, nil
		},
		ListInboxFn: func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
			if filter.Status != "" {
				t.Fatalf("GetDecision/GetIngress called ListInbox with filter %+v", filter)
			}
			return []domain.InboxItem{{ID: "INB-0001", Status: "answered", Blocking: true, Target: []string{"ADR-0001"}}}, nil
		},
	}
	trace := &traceporttest.MockVerify{
		VerifyFn: func(ctx context.Context) (*domain.VerificationReport, error) {
			return &domain.VerificationReport{Documents: []domain.VerificationDocument{{ID: "X-IN-001"}}}, nil
		},
	}
	a := newApp(model, review, trace, &filestoretest.MockFileStore{})
	decision, err := a.GetDecision(ctx, "ADR-0001")
	if err != nil {
		t.Fatalf("GetDecision: %v", err)
	}
	if !decision.Fresh || decision.SemanticHash != "dh" || len(decision.Blocking) != 1 || len(decision.Comments) != 1 {
		t.Errorf("decision = %+v", decision)
	}
	ingress, err := a.GetIngress(ctx, "X-IN-001")
	if err != nil {
		t.Fatalf("GetIngress: %v", err)
	}
	if ingress.Domain != "a" || ingress.Verification == nil || len(ingress.Errors) != 0 {
		t.Errorf("ingress = %+v", ingress)
	}
	if _, err := a.GetIngress(ctx, "X-IN-999"); !errors.Is(err, domain.ErrIngressNotFound) {
		t.Fatalf("GetIngress unknown error = %v", err)
	}

	review.ListInboxFn = func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
		if filter.Status != "open" || filter.Assigned != "human" || filter.Blocking == nil || *filter.Blocking != true {
			t.Fatalf("ListInbox filter = %+v", filter)
		}
		return []domain.InboxItem{{ID: "INB-0001", Status: "open", Target: []string{"X-A-001"}}}, nil
	}
	items, err := a.ListInbox(ctx, domain.InboxFilter{Status: "open", Assigned: "human", Blocking: &blocking})
	if err != nil || len(items) != 1 {
		t.Fatalf("ListInbox = %+v, %v", items, err)
	}
	review.ListCommentsFn = func(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) {
		if filter.Target != "X-A-001" || filter.Status != "open" {
			t.Fatalf("ListComments filter = %+v", filter)
		}
		return []domain.Comment{}, nil
	}
	comments, err := a.ListComments(ctx, domain.CommentFilter{Target: "X-A-001", Status: "open"})
	if err != nil || len(comments) != 0 {
		t.Fatalf("ListComments = %+v, %v", comments, err)
	}
}

func TestListFilesReadFileAndVerify(t *testing.T) {
	ctx := context.Background()
	model := &modelporttest.MockModel{
		ConfigFn: func(ctx context.Context) (domain.Config, error) {
			return domain.Config{Root: "docs/specs", Exclude: []string{".git", "README.md"}}, nil
		},
	}
	files := &filestoretest.MockFileStore{
		ListTropisFn: func(ctx context.Context, tropisRoot string) ([]domain.FileEntry, error) {
			if tropisRoot != "docs/specs" {
				t.Fatalf("ListTropis tropisRoot = %q", tropisRoot)
			}
			return []domain.FileEntry{{Path: "docs/specs/a.yaml", Kind: "yaml", Editable: true}}, nil
		},
		ReadFn: func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
			if relPath != "docs/specs/a.yaml" || tropisRoot != "docs/specs" || len(excluded) != 2 {
				t.Fatalf("Read args = %q %q %v", relPath, tropisRoot, excluded)
			}
			return &domain.FileContent{Path: relPath, Content: "x", ETag: "e1", Kind: "yaml", Editable: true}, nil
		},
	}
	trace := &traceporttest.MockVerify{
		VerifyFn: func(ctx context.Context) (*domain.VerificationReport, error) {
			return &domain.VerificationReport{OK: true, StaleCount: 1}, nil
		},
	}
	a := newApp(model, &reviewporttest.MockReview{}, trace, files)
	entries, err := a.ListFiles(ctx)
	if err != nil || len(entries) != 1 || entries[0].Path != "docs/specs/a.yaml" {
		t.Fatalf("ListFiles = %+v, %v", entries, err)
	}
	content, err := a.ReadFile(ctx, "docs/specs/a.yaml")
	if err != nil || content.ETag != "e1" {
		t.Fatalf("ReadFile = %+v, %v", content, err)
	}
	if _, err := a.ReadFile(ctx, ""); !errors.Is(err, domain.ErrMissingPath) {
		t.Fatalf("ReadFile empty error = %v, want ErrMissingPath", err)
	}
	report, err := a.Verify(ctx)
	if err != nil || !report.OK || report.StaleCount != 1 || report.Documents == nil {
		t.Fatalf("Verify = %+v, %v", report, err)
	}
}

func TestListDomainsGetDomainAndReport(t *testing.T) {
	ctx := context.Background()
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*domain.Snapshot, error) {
			return &domain.Snapshot{
				Domains: []string{"cli", "model"},
				DomainDefs: []domain.DomainDef{
					{
						Domain:      "model",
						Prefix:      "MDL",
						Title:       "Specification model",
						Description: "Core normative documents.",
						Glossary:    []domain.Term{{Term: "Rule", Definition: "Normative statement", Not: []string{"Ticket"}}},
					},
					{
						Domain:      "cli",
						Prefix:      "CLI",
						Title:       "Command line interface",
						Description: "CLI subcommands.",
						DependsOn:   []string{"model"},
					},
				},
				Rules: []domain.RuleView{
					{
						ID: "MDL-ID-001", Domain: "model", Title: "Stable IDs", Status: "validated",
						Rev: 1, SemanticHash: "h1", ValidatedHash: "h1", GlossaryHash: "g1", CurrentGlossaryHash: "g1",
					},
					{
						ID: "CLI-CHK-001", Domain: "cli", Title: "Check command", Status: "draft",
						Rev: 1, SemanticHash: "h2", CurrentGlossaryHash: "g2",
						Links: []domain.Link{{Type: "depends_on", Target: "MDL-ID-001"}},
					},
				},
				Ingresses: []domain.IngressView{
					{ID: "CLI-IN-001", Domain: "cli", Kind: "cli", Operation: "tropis check", Actor: "human", Rules: []string{"CLI-CHK-001"}},
				},
			}, nil
		},
	}
	review := &reviewporttest.MockReview{
		ListInboxFn: func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
			return []domain.InboxItem{}, nil
		},
	}
	trace := &traceporttest.MockVerify{
		ReportFn: func(ctx context.Context, id string) (*domain.MappingReport, error) {
			if id != "MDL-ID-001" {
				t.Fatalf("Report id = %q, want MDL-ID-001", id)
			}
			return &domain.MappingReport{
				Rules: []domain.RuleMapping{{ID: "MDL-ID-001", Domain: "model", Traceable: true}},
			}, nil
		},
	}
	a := newApp(model, review, trace, &filestoretest.MockFileStore{})

	domains, err := a.ListDomains(ctx)
	if err != nil {
		t.Fatalf("ListDomains: %v", err)
	}
	if len(domains) != 2 || domains[0].Domain != "cli" || domains[1].Domain != "model" {
		t.Fatalf("ListDomains = %+v", domains)
	}
	if domains[0].RulesDraft != 1 || domains[0].IngressCount != 1 || len(domains[0].DependsOn) != 1 {
		t.Errorf("cli domain summary = %+v", domains[0])
	}
	if domains[1].RulesValidated != 1 || domains[1].GlossaryCount != 1 || len(domains[1].DependedBy) != 1 || domains[1].DependedBy[0] != "cli" {
		t.Errorf("model domain summary = %+v", domains[1])
	}

	detail, err := a.GetDomain(ctx, "cli")
	if err != nil {
		t.Fatalf("GetDomain(cli): %v", err)
	}
	if detail.Prefix != "CLI" || len(detail.Rules) != 1 || len(detail.Ingresses) != 1 || len(detail.RuleLinks) != 1 {
		t.Fatalf("GetDomain(cli) = %+v", detail)
	}
	if _, err := a.GetDomain(ctx, "missing"); !errors.Is(err, domain.ErrDomainNotFound) {
		t.Fatalf("GetDomain(missing) error = %v, want ErrDomainNotFound", err)
	}

	rep, err := a.Report(ctx, "MDL-ID-001")
	if err != nil || len(rep.Rules) != 1 || rep.Ingresses == nil {
		t.Fatalf("Report = %+v, %v", rep, err)
	}
}

// @test(WEB-VERIFY-001.E1#18478d75)
func TestVerifyReturnsDiagnosticErrorOnUnreadableDocument(t *testing.T) {
	trace := &traceporttest.MockVerify{
		VerifyFn: func(ctx context.Context) (*domain.VerificationReport, error) {
			return nil, domain.NewValidationError("UNREADABLE_DOCUMENT", "cannot read rule YAML", "docs/specs/domains/web/rules/WEB-API-001.yaml: invalid YAML")
		},
	}
	a := newApp(&modelporttest.MockModel{}, &reviewporttest.MockReview{}, trace, &filestoretest.MockFileStore{})
	_, err := a.Verify(context.Background())
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("Verify error = %v, want validation error", err)
	}
}
