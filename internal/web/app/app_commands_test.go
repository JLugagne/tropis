package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/JLugagne/tropis/internal/web/domain"
	"github.com/JLugagne/tropis/internal/web/domain/filestore/filestoretest"
	"github.com/JLugagne/tropis/internal/web/domain/modelport/modelporttest"
	"github.com/JLugagne/tropis/internal/web/domain/reviewport/reviewporttest"
	"github.com/JLugagne/tropis/internal/web/domain/traceport/traceporttest"
)

func TestValidateRule(t *testing.T) {
	ctx := context.Background()
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*domain.Snapshot, error) {
			return &domain.Snapshot{Rules: []domain.RuleView{{
				ID: "X-A-001", Status: "validated", Rev: 2,
				ValidatedHash: "h1", GlossaryHash: "g1", SemanticHash: "h1", CurrentGlossaryHash: "g1",
			}}}, nil
		},
	}
	review := &reviewporttest.MockReview{
		ValidateRuleFn: func(ctx context.Context, id string) (*domain.RuleReview, error) {
			if id != "X-A-001" {
				t.Fatalf("ValidateRule id = %q", id)
			}
			return &domain.RuleReview{ID: id, Status: "validated", Rev: 2, ValidatedHash: "h1", GlossaryHash: "g1"}, nil
		},
		ListCommentsFn: func(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) {
			return []domain.Comment{}, nil
		},
		ListInboxFn: func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
			return []domain.InboxItem{}, nil
		},
	}
	trace := &traceporttest.MockVerify{
		VerifyFn: func(ctx context.Context) (*domain.VerificationReport, error) {
			return &domain.VerificationReport{Documents: []domain.VerificationDocument{}}, nil
		},
	}
	a := newApp(model, review, trace, &filestoretest.MockFileStore{})
	detail, err := a.ValidateRule(ctx, "X-A-001")
	if err != nil {
		t.Fatalf("ValidateRule: %v", err)
	}
	if detail.Status != "validated" || !detail.Fresh {
		t.Fatalf("detail status=%q fresh=%v", detail.Status, detail.Fresh)
	}
}

func TestValidateRuleErrorDoesNotLoadDetail(t *testing.T) {
	review := &reviewporttest.MockReview{
		ValidateRuleFn: func(ctx context.Context, id string) (*domain.RuleReview, error) {
			return nil, domain.Wrap(domain.ErrRuleNotFound, "RULE_NOT_FOUND", "rule "+id+" does not exist")
		},
	}
	// SnapshotFn is intentionally unset: it panics if the app loads a detail.
	a := newApp(&modelporttest.MockModel{}, review, &traceporttest.MockVerify{}, &filestoretest.MockFileStore{})
	_, err := a.ValidateRule(context.Background(), "X-A-999")
	if !errors.Is(err, domain.ErrRuleNotFound) {
		t.Fatalf("ValidateRule error = %v, want ErrRuleNotFound", err)
	}
}

func TestRejectRule(t *testing.T) {
	ctx := context.Background()
	model := &modelporttest.MockModel{
		SnapshotFn: func(ctx context.Context) (*domain.Snapshot, error) {
			return &domain.Snapshot{Rules: []domain.RuleView{{ID: "X-A-001", Status: "draft", Rev: 2}}}, nil
		},
	}
	review := &reviewporttest.MockReview{
		RejectRuleFn: func(ctx context.Context, id, reason string) (*domain.RuleReview, error) {
			if id != "X-A-001" || reason != "Needs work." {
				t.Fatalf("RejectRule args = %q %q", id, reason)
			}
			return &domain.RuleReview{ID: id, Status: "draft", Rev: 2}, nil
		},
		ListCommentsFn: func(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) {
			return []domain.Comment{{ID: "CMT-0001", Target: "X-A-001", Author: "human", Text: "Needs work.", Status: "open"}}, nil
		},
		ListInboxFn: func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
			return nil, nil
		},
	}
	trace := &traceporttest.MockVerify{
		VerifyFn: func(ctx context.Context) (*domain.VerificationReport, error) {
			return &domain.VerificationReport{}, nil
		},
	}
	a := newApp(model, review, trace, &filestoretest.MockFileStore{})
	detail, err := a.RejectRule(ctx, "X-A-001", "Needs work.")
	if err != nil {
		t.Fatalf("RejectRule: %v", err)
	}
	if detail.Status != "draft" || len(detail.Comments) != 1 || detail.Comments[0].Text != "Needs work." {
		t.Fatalf("detail = %+v", detail)
	}

	review.RejectRuleFn = func(ctx context.Context, id, reason string) (*domain.RuleReview, error) {
		return nil, domain.NewValidationError("REASON_REQUIRED", "reason must not be empty", "reason must not be empty")
	}
	if _, err := a.RejectRule(ctx, "X-A-001", ""); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("RejectRule empty reason error = %v, want validation error", err)
	}
}

func decisionMocks(t *testing.T, decision domain.Decision) (*reviewporttest.MockReview, *traceporttest.MockVerify) {
	review := &reviewporttest.MockReview{
		ListCommentsFn: func(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) {
			if filter.Target != decision.ID {
				t.Fatalf("ListComments target = %q, want %q", filter.Target, decision.ID)
			}
			return []domain.Comment{}, nil
		},
		ListInboxFn: func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
			return []domain.InboxItem{}, nil
		},
	}
	return review, &traceporttest.MockVerify{}
}

func TestDecisionCommands(t *testing.T) {
	ctx := context.Background()

	proposed := domain.Decision{ID: "ADR-0007", Kind: "adr", Title: "New", Status: "proposed", Rev: 1, SemanticHash: "h7"}
	review, trace := decisionMocks(t, proposed)
	review.CreateDecisionFn = func(ctx context.Context, kind, title string) (*domain.Decision, error) {
		if kind != "adr" || title != "New" {
			t.Fatalf("CreateDecision args = %q %q", kind, title)
		}
		return &proposed, nil
	}
	a := newApp(&modelporttest.MockModel{}, review, trace, &filestoretest.MockFileStore{})
	created, err := a.CreateDecision(ctx, "adr", "New")
	if err != nil {
		t.Fatalf("CreateDecision: %v", err)
	}
	if created.ID != "ADR-0007" || created.Fresh || created.SemanticHash != "h7" {
		t.Fatalf("created = %+v", created)
	}

	accepted := domain.Decision{ID: "ADR-0007", Status: "accepted", ValidatedHash: "h7", SemanticHash: "h7"}
	review, trace = decisionMocks(t, accepted)
	review.AcceptDecisionFn = func(ctx context.Context, id string) (*domain.Decision, error) {
		if id != "ADR-0007" {
			t.Fatalf("AcceptDecision id = %q", id)
		}
		return &accepted, nil
	}
	a = newApp(&modelporttest.MockModel{}, review, trace, &filestoretest.MockFileStore{})
	gotAccepted, err := a.AcceptDecision(ctx, "ADR-0007")
	if err != nil {
		t.Fatalf("AcceptDecision: %v", err)
	}
	if !gotAccepted.Fresh || gotAccepted.Status != "accepted" {
		t.Fatalf("accepted = %+v", gotAccepted)
	}

	rejected := domain.Decision{ID: "ADR-0007", Status: "rejected"}
	review, trace = decisionMocks(t, rejected)
	review.RejectDecisionFn = func(ctx context.Context, id, reason string) (*domain.Decision, error) {
		if id != "ADR-0007" || reason != "No." {
			t.Fatalf("RejectDecision args = %q %q", id, reason)
		}
		return &rejected, nil
	}
	a = newApp(&modelporttest.MockModel{}, review, trace, &filestoretest.MockFileStore{})
	gotRejected, err := a.RejectDecision(ctx, "ADR-0007", "No.")
	if err != nil {
		t.Fatalf("RejectDecision: %v", err)
	}
	if gotRejected.Status != "rejected" || gotRejected.Fresh {
		t.Fatalf("rejected = %+v", gotRejected)
	}
}

func TestInboxCommandDefaults(t *testing.T) {
	ctx := context.Background()
	item := &domain.InboxItem{ID: "INB-0005", Kind: "question", Status: "open", Target: []string{"X-A-001"}, OpenedBy: "human", AssignedTo: "human"}
	review := &reviewporttest.MockReview{
		OpenInboxFn: func(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error) {
			if in.OpenedBy != "human" || in.AssignedTo != "human" {
				t.Fatalf("OpenInbox authors = %q/%q, want human/human", in.OpenedBy, in.AssignedTo)
			}
			if in.Kind != "question" || len(in.Targets) != 1 || in.Targets[0] != "X-A-001" || len(in.Options) != 1 {
				t.Fatalf("OpenInbox input = %+v", in)
			}
			return item, nil
		},
		ReplyInboxFn: func(ctx context.Context, id string, in domain.ReplyInboxInput) (*domain.InboxItem, error) {
			if id != "INB-0005" || in.By != "human" || in.Text != "reply" {
				t.Fatalf("ReplyInbox args = %q %+v", id, in)
			}
			return item, nil
		},
		ResolveInboxFn: func(ctx context.Context, id string, in domain.ResolveInboxInput) (*domain.InboxItem, error) {
			if id != "INB-0005" || in.By != "human" || in.Action != "none" {
				t.Fatalf("ResolveInbox args = %q %+v", id, in)
			}
			return item, nil
		},
		WontfixInboxFn: func(ctx context.Context, id string, in domain.WontfixInboxInput) (*domain.InboxItem, error) {
			if id != "INB-0005" || in.By != "human" || in.Text != "reason" {
				t.Fatalf("WontfixInbox args = %q %+v", id, in)
			}
			return item, nil
		},
	}
	a := newApp(&modelporttest.MockModel{}, review, &traceporttest.MockVerify{}, &filestoretest.MockFileStore{})
	opened, err := a.OpenInbox(ctx, domain.OpenInboxInput{
		Kind: "question", Targets: []string{"X-A-001"}, Title: "Q",
		Options: []domain.InboxOption{{ID: "a", Text: "A"}},
	})
	if err != nil || opened.ID != "INB-0005" {
		t.Fatalf("OpenInbox = %+v, %v", opened, err)
	}
	if _, err := a.ReplyInbox(ctx, "INB-0005", domain.ReplyInboxInput{Text: "reply"}); err != nil {
		t.Fatalf("ReplyInbox: %v", err)
	}
	if _, err := a.ResolveInbox(ctx, "INB-0005", domain.ResolveInboxInput{Action: "none"}); err != nil {
		t.Fatalf("ResolveInbox: %v", err)
	}
	if _, err := a.WontfixInbox(ctx, "INB-0005", domain.WontfixInboxInput{Text: "reason"}); err != nil {
		t.Fatalf("WontfixInbox: %v", err)
	}
}

func TestCommentCommandDefaults(t *testing.T) {
	ctx := context.Background()
	comment := &domain.Comment{ID: "CMT-0005", Target: "X-A-001", Author: "human", Text: "note", Status: "open"}
	review := &reviewporttest.MockReview{
		AddCommentFn: func(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error) {
			if in.Author != "human" || in.Target != "X-A-001" || in.Text != "note" {
				t.Fatalf("AddComment input = %+v", in)
			}
			return comment, nil
		},
		ReplyCommentFn: func(ctx context.Context, id string, in domain.ReplyCommentInput) (*domain.Comment, error) {
			if id != "CMT-0005" || in.By != "human" || in.Text != "reply" {
				t.Fatalf("ReplyComment args = %q %+v", id, in)
			}
			return comment, nil
		},
		ResolveCommentFn: func(ctx context.Context, id string, in domain.ResolveCommentInput) (*domain.Comment, error) {
			if id != "CMT-0005" || in.By != "human" || in.Text != "final" {
				t.Fatalf("ResolveComment args = %q %+v", id, in)
			}
			return comment, nil
		},
	}
	a := newApp(&modelporttest.MockModel{}, review, &traceporttest.MockVerify{}, &filestoretest.MockFileStore{})
	created, err := a.AddComment(ctx, domain.AddCommentInput{Target: "X-A-001", Text: "note"})
	if err != nil || created.ID != "CMT-0005" {
		t.Fatalf("AddComment = %+v, %v", created, err)
	}
	if _, err := a.ReplyComment(ctx, "CMT-0005", domain.ReplyCommentInput{Text: "reply"}); err != nil {
		t.Fatalf("ReplyComment: %v", err)
	}
	if _, err := a.ResolveComment(ctx, "CMT-0005", domain.ResolveCommentInput{Text: "final"}); err != nil {
		t.Fatalf("ResolveComment: %v", err)
	}

	review.AddCommentFn = func(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error) {
		if in.Author != "agent" {
			t.Fatalf("AddComment author = %q, want agent", in.Author)
		}
		return comment, nil
	}
	if _, err := a.AddComment(ctx, domain.AddCommentInput{Target: "X-A-001", Author: "agent", Text: "note"}); err != nil {
		t.Fatalf("AddComment agent: %v", err)
	}
}
