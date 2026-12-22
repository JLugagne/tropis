package app_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/JLugagne/tropis/internal/web/domain"
	"github.com/JLugagne/tropis/internal/web/domain/filestore/filestoretest"
	"github.com/JLugagne/tropis/internal/web/domain/modelport/modelporttest"
	"github.com/JLugagne/tropis/internal/web/domain/reviewport/reviewporttest"
	"github.com/JLugagne/tropis/internal/web/domain/traceport/traceporttest"
)

// @test(WEB-RULE-001.S2#b47ccde2)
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

// @test(WEB-RULE-001.E2#0d91a355)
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

// @test(WEB-RULE-001.S3#f14a9d65, WEB-RULE-001.E1#f3698e65)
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

// @test(WEB-ADR-001.S1#a282eb36, WEB-ADR-001.S2#f3e5ee50)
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
	if !gotAccepted.Fresh || gotAccepted.Status != "accepted" || gotAccepted.ValidatedHash != "h7" {
		t.Fatalf("accepted = %+v", gotAccepted)
	}

	rejected := domain.Decision{ID: "ADR-0007", Status: "rejected"}
	review, trace = decisionMocks(t, rejected)
	review.ListCommentsFn = func(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) {
		return []domain.Comment{{ID: "CMT-0001", Target: "ADR-0007", Author: "human", Text: "No.", Status: "open"}}, nil
	}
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
	if gotRejected.Status != "rejected" || gotRejected.Fresh || len(gotRejected.Comments) != 1 || gotRejected.Comments[0].Text != "No." || gotRejected.Comments[0].Status != "open" {
		t.Fatalf("rejected = %+v", gotRejected)
	}
}

// @test(WEB-INB-001.S2#e607f0d0, WEB-INB-001.S3#9af7bebf, WEB-INB-001.S4#b7a1036d)
func TestInboxCommandDefaults(t *testing.T) {
	ctx := context.Background()
	item := &domain.InboxItem{ID: "INB-0005", Kind: "question", Status: "open", Target: []string{"X-A-001"}, OpenedBy: "human", AssignedTo: "human"}
	answeredItem := &domain.InboxItem{
		ID: "INB-0005", Kind: "question", Status: "answered", Target: []string{"X-A-001"},
		Thread: []domain.ThreadEntry{{By: "human", Text: "Q"}, {By: "human", Text: "reply"}},
	}
	resolvedItem := &domain.InboxItem{
		ID: "INB-0005", Kind: "question", Status: "resolved", Target: []string{"X-A-001"},
		Resolution: &domain.Resolution{Action: "rule_updated", Ref: "X-A-001"},
	}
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
			return answeredItem, nil
		},
		ResolveInboxFn: func(ctx context.Context, id string, in domain.ResolveInboxInput) (*domain.InboxItem, error) {
			if id != "INB-0005" || in.By != "human" || in.Action != "rule_updated" || in.Ref != "X-A-001" {
				t.Fatalf("ResolveInbox args = %q %+v", id, in)
			}
			return resolvedItem, nil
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
	replied, err := a.ReplyInbox(ctx, "INB-0005", domain.ReplyInboxInput{Text: "reply"})
	if err != nil || replied.Status != "answered" || len(replied.Thread) != 2 {
		t.Fatalf("ReplyInbox = %+v, %v", replied, err)
	}
	resolved, err := a.ResolveInbox(ctx, "INB-0005", domain.ResolveInboxInput{Action: "rule_updated", Ref: "X-A-001"})
	if err != nil || resolved.Status != "resolved" || resolved.Resolution == nil || resolved.Resolution.Action != "rule_updated" || resolved.Resolution.Ref != "X-A-001" {
		t.Fatalf("ResolveInbox = %+v, %v", resolved, err)
	}
	if _, err := a.WontfixInbox(ctx, "INB-0005", domain.WontfixInboxInput{Text: "reason"}); err != nil {
		t.Fatalf("WontfixInbox: %v", err)
	}
}

// @test(WEB-CMT-001.S1#8669b770, WEB-CMT-001.S2#851c9fe7, WEB-CMT-001.S3#c2c77cf1, WEB-CMT-001.S4#f5432174)
func TestCommentCommandDefaults(t *testing.T) {
	ctx := context.Background()
	comment := &domain.Comment{ID: "CMT-0005", Target: "X-A-001", Author: "human", Text: "note", Status: "open"}
	repliedComment := &domain.Comment{
		ID: "CMT-0005", Target: "X-A-001", Author: "human", Text: "note", Status: "open",
		Replies: []domain.CommentReply{{By: "human", Text: "reply"}},
	}
	resolvedComment := &domain.Comment{
		ID: "CMT-0005", Target: "X-A-001", Author: "human", Text: "note", Status: "resolved",
		Replies: []domain.CommentReply{{By: "human", Text: "reply"}, {By: "human", Text: "final"}},
	}
	review := &reviewporttest.MockReview{
		AddCommentFn: func(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error) {
			if in.Author != "human" || (in.Target != "X-A-001" && in.Target != "ADR-0007") || in.Text != "note" {
				t.Fatalf("AddComment input = %+v", in)
			}
			return &domain.Comment{ID: "CMT-0005", Target: in.Target, Author: in.Author, Text: in.Text, Status: "open"}, nil
		},
		ReplyCommentFn: func(ctx context.Context, id string, in domain.ReplyCommentInput) (*domain.Comment, error) {
			if id != "CMT-0005" || in.By != "human" || in.Text != "reply" {
				t.Fatalf("ReplyComment args = %q %+v", id, in)
			}
			return repliedComment, nil
		},
		ResolveCommentFn: func(ctx context.Context, id string, in domain.ResolveCommentInput) (*domain.Comment, error) {
			if id != "CMT-0005" || in.By != "human" || in.Text != "final" {
				t.Fatalf("ResolveComment args = %q %+v", id, in)
			}
			return resolvedComment, nil
		},
	}
	a := newApp(&modelporttest.MockModel{}, review, &traceporttest.MockVerify{}, &filestoretest.MockFileStore{})
	created, err := a.AddComment(ctx, domain.AddCommentInput{Target: "X-A-001", Text: "note"})
	if err != nil || created.ID != "CMT-0005" || created.Status != "open" || created.Target != "X-A-001" {
		t.Fatalf("AddComment = %+v, %v", created, err)
	}
	replied, err := a.ReplyComment(ctx, "CMT-0005", domain.ReplyCommentInput{Text: "reply"})
	if err != nil || len(replied.Replies) != 1 || replied.Replies[0].Text != "reply" {
		t.Fatalf("ReplyComment = %+v, %v", replied, err)
	}
	resolved, err := a.ResolveComment(ctx, "CMT-0005", domain.ResolveCommentInput{Text: "final"})
	if err != nil || resolved.Status != "resolved" || resolved.Text != "note" {
		t.Fatalf("ResolveComment = %+v, %v", resolved, err)
	}
	adrComment, err := a.AddComment(ctx, domain.AddCommentInput{Target: "ADR-0007", Text: "note"})
	if err != nil || adrComment.Target != "ADR-0007" || adrComment.Status != "open" {
		t.Fatalf("AddComment decision = %+v, %v", adrComment, err)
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

// @test(WEB-SEC-001.S3#1579e397)
func TestConcurrentMutationsAreSerialized(t *testing.T) {
	ctx := context.Background()
	startedFirst := make(chan struct{})
	releaseFirst := make(chan struct{})
	inFlight := 0
	var replies []string
	var stateMu sync.Mutex

	review := &reviewporttest.MockReview{
		ReplyCommentFn: func(ctx context.Context, id string, in domain.ReplyCommentInput) (*domain.Comment, error) {
			stateMu.Lock()
			inFlight++
			if inFlight > 1 {
				stateMu.Unlock()
				t.Errorf("concurrent mutation overlapped while App.mu should serialize it")
				return nil, errors.New("overlap")
			}
			stateMu.Unlock()

			if in.Text == "first" {
				close(startedFirst)
				<-releaseFirst
			}

			stateMu.Lock()
			replies = append(replies, in.Text)
			snapshot := make([]domain.CommentReply, len(replies))
			for i, r := range replies {
				snapshot[i] = domain.CommentReply{By: in.By, Text: r}
			}
			inFlight--
			stateMu.Unlock()

			return &domain.Comment{ID: id, Target: "X-A-001", Status: "open", Replies: snapshot}, nil
		},
	}

	a := newApp(&modelporttest.MockModel{}, review, &traceporttest.MockVerify{}, &filestoretest.MockFileStore{})
	var wg sync.WaitGroup
	var firstRes, secondRes *domain.Comment
	var firstErr, secondErr error

	wg.Add(1)
	go func() {
		defer wg.Done()
		firstRes, firstErr = a.ReplyComment(ctx, "CMT-0001", domain.ReplyCommentInput{Text: "first"})
	}()

	<-startedFirst

	wg.Add(1)
	go func() {
		defer wg.Done()
		secondRes, secondErr = a.ReplyComment(ctx, "CMT-0001", domain.ReplyCommentInput{Text: "second"})
	}()

	close(releaseFirst)
	wg.Wait()

	if firstErr != nil || secondErr != nil {
		t.Fatalf("errors: first=%v second=%v", firstErr, secondErr)
	}
	if len(firstRes.Replies) != 1 || firstRes.Replies[0].Text != "first" {
		t.Fatalf("first result = %+v", firstRes)
	}
	if len(secondRes.Replies) != 2 || secondRes.Replies[0].Text != "first" || secondRes.Replies[1].Text != "second" {
		t.Fatalf("second result did not see first write: %+v", secondRes)
	}
}
