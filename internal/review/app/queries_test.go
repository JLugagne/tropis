package app_test

import (
	"context"
	"testing"

	"github.com/JLugagne/tropis/internal/review/domain"
)

func queryFixture() *domain.Referential {
	return &domain.Referential{
		InboxItems: []*domain.InboxItem{
			inboxItem("INB-0002", domain.InboxKindQuestion, domain.InboxStatusOpen, true, []string{"REV-VAL-001"}, domain.AuthorHuman),
			inboxItem("INB-0001", domain.InboxKindQuestion, domain.InboxStatusAnswered, false, []string{"REV-VAL-001"}, domain.AuthorAgent),
			inboxItem("INB-0003", domain.InboxKindQuestion, domain.InboxStatusOpen, false, []string{"REV-VAL-001"}, domain.AuthorHuman),
		},
		Comments: []*domain.Comment{
			commentItem("CMT-0002", "REV-VAL-001", domain.CommentStatusOpen),
			commentItem("CMT-0001", "REV-VAL-001", domain.CommentStatusResolved),
			commentItem("CMT-0003", "REV-CMT-001", domain.CommentStatusOpen),
		},
		Decisions: []*domain.Decision{
			decision("ADR-0002", domain.DecisionStatusProposed, "", "h2", ""),
			decision("ADR-0001", domain.DecisionStatusAccepted, "h1", "h1", ""),
		},
	}
}

func TestListInboxFiltersAndOrder(t *testing.T) {
	h := newHarness(t, queryFixture())
	ctx := context.Background()

	all, err := h.app.ListInbox(ctx, domain.InboxFilter{})
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	if len(all) != 3 || all[0].ID() != "INB-0001" || all[1].ID() != "INB-0002" || all[2].ID() != "INB-0003" {
		t.Fatalf("unexpected inbox order: %+v", all)
	}

	open, err := h.app.ListInbox(ctx, domain.InboxFilter{Status: domain.InboxStatusOpen})
	if err != nil {
		t.Fatalf("list open: %v", err)
	}
	if len(open) != 2 || open[0].ID() != "INB-0002" || open[1].ID() != "INB-0003" {
		t.Fatalf("unexpected open inbox: %+v", open)
	}

	assigned, err := h.app.ListInbox(ctx, domain.InboxFilter{Assigned: domain.AuthorHuman})
	if err != nil {
		t.Fatalf("list assigned: %v", err)
	}
	if len(assigned) != 2 || assigned[0].ID() != "INB-0002" || assigned[1].ID() != "INB-0003" {
		t.Fatalf("unexpected assigned inbox: %+v", assigned)
	}

	blocking, err := h.app.ListInbox(ctx, domain.InboxFilter{Blocking: ptrBool(true)})
	if err != nil {
		t.Fatalf("list blocking: %v", err)
	}
	if len(blocking) != 1 || blocking[0].ID() != "INB-0002" {
		t.Fatalf("unexpected blocking inbox: %+v", blocking)
	}

	combined, err := h.app.ListInbox(ctx, domain.InboxFilter{
		Status:   domain.InboxStatusOpen,
		Assigned: domain.AuthorHuman,
		Blocking: ptrBool(false),
	})
	if err != nil {
		t.Fatalf("list combined: %v", err)
	}
	if len(combined) != 1 || combined[0].ID() != "INB-0003" {
		t.Fatalf("unexpected combined inbox: %+v", combined)
	}

	got, err := h.app.GetInbox(ctx, "INB-0002")
	if err != nil {
		t.Fatalf("get inbox: %v", err)
	}
	if got.ID() != "INB-0002" {
		t.Fatalf("unexpected item: %s", got.ID())
	}
	_, err = h.app.GetInbox(ctx, "INB-9999")
	requireErrorIs(t, err, domain.ErrUnknownInbox)
}

func TestListCommentsFiltersAndOrder(t *testing.T) {
	h := newHarness(t, queryFixture())
	ctx := context.Background()

	all, err := h.app.ListComments(ctx, domain.CommentFilter{})
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	if len(all) != 3 || all[0].ID() != "CMT-0001" || all[1].ID() != "CMT-0002" || all[2].ID() != "CMT-0003" {
		t.Fatalf("unexpected comment order: %+v", all)
	}

	byTarget, err := h.app.ListComments(ctx, domain.CommentFilter{Target: "REV-VAL-001"})
	if err != nil {
		t.Fatalf("list by target: %v", err)
	}
	if len(byTarget) != 2 || byTarget[0].ID() != "CMT-0001" || byTarget[1].ID() != "CMT-0002" {
		t.Fatalf("unexpected target comments: %+v", byTarget)
	}

	open, err := h.app.ListComments(ctx, domain.CommentFilter{Status: domain.CommentStatusOpen})
	if err != nil {
		t.Fatalf("list open: %v", err)
	}
	if len(open) != 2 || open[0].ID() != "CMT-0002" || open[1].ID() != "CMT-0003" {
		t.Fatalf("unexpected open comments: %+v", open)
	}

	combined, err := h.app.ListComments(ctx, domain.CommentFilter{Target: "REV-VAL-001", Status: domain.CommentStatusOpen})
	if err != nil {
		t.Fatalf("list combined: %v", err)
	}
	if len(combined) != 1 || combined[0].ID() != "CMT-0002" {
		t.Fatalf("unexpected combined comments: %+v", combined)
	}
}

func TestListAndGetDecisions(t *testing.T) {
	h := newHarness(t, queryFixture())
	ctx := context.Background()

	all, err := h.app.ListDecisions(ctx)
	if err != nil {
		t.Fatalf("list decisions: %v", err)
	}
	if len(all) != 2 || all[0].ID() != "ADR-0001" || all[1].ID() != "ADR-0002" {
		t.Fatalf("unexpected decisions order: %+v", all)
	}
	got, err := h.app.GetDecision(ctx, "ADR-0002")
	if err != nil {
		t.Fatalf("get decision: %v", err)
	}
	if got.ID() != "ADR-0002" || got.Status() != domain.DecisionStatusProposed {
		t.Fatalf("unexpected decision: %+v", got.Data())
	}
	_, err = h.app.GetDecision(ctx, "ADR-9999")
	requireErrorIs(t, err, domain.ErrUnknownDecision)
}
