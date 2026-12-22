package app_test

import (
	"context"
	"testing"

	"github.com/JLugagne/tropis/internal/review/domain"
)

func TestCreateDecisionValidatesKindAndTitle(t *testing.T) {
	h := newHarness(t, &domain.Referential{})

	adr, err := h.app.CreateDecision(context.Background(), domain.CreateDecisionInput{Kind: "ADR", Title: "Use YAML"})
	if err != nil {
		t.Fatalf("create adr: %v", err)
	}
	if adr.ID() != "ADR-0001" || adr.Kind() != "adr" || adr.Status() != domain.DecisionStatusProposed {
		t.Fatalf("unexpected decision: %+v", adr.Data())
	}
	// @test(REV-ADR-001.S2#4d86aff0)
	t.Run("creates TDR with TDR prefix and kind tdr", func(t *testing.T) {
		tdr, err := h.app.CreateDecision(context.Background(), domain.CreateDecisionInput{Kind: "tdr", Title: "Use Go"})
		if err != nil {
			t.Fatalf("create tdr: %v", err)
		}
		if tdr.ID() != "TDR-0001" || tdr.Kind() != "tdr" {
			t.Fatalf("unexpected tdr: %+v", tdr.Data())
		}
	})

	_, err = h.app.CreateDecision(context.Background(), domain.CreateDecisionInput{Kind: "rfc", Title: "Bad"})
	requireErrorIs(t, err, domain.ErrInvalidKind)
	_, err = h.app.CreateDecision(context.Background(), domain.CreateDecisionInput{Kind: "adr", Title: " "})
	requireErrorIs(t, err, domain.ErrMissingTitle)
}

// @test(REV-ADR-002.S1#dc912b8f)
func TestAcceptProposedADRRecordsValidatedHash(t *testing.T) {
	ref := &domain.Referential{Decisions: []*domain.Decision{
		decision("ADR-0001", domain.DecisionStatusProposed, "", "abcd1234", ""),
	}}
	h := newHarness(t, ref)

	got, err := h.app.AcceptDecision(context.Background(), "ADR-0001")
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	if got.Status() != domain.DecisionStatusAccepted || got.ValidatedHash() != "abcd1234" || got.Rev() != 2 {
		t.Fatalf("unexpected accepted decision: %+v", got.Data())
	}
	stored := h.ref.DecisionByID("ADR-0001")
	if stored.Status() != domain.DecisionStatusAccepted || stored.ValidatedHash() != "abcd1234" {
		t.Fatalf("stored decision not updated: %+v", stored.Data())
	}
}

// @test(REV-ADR-002.S3#9270c350)
func TestAcceptDecisionIncrementsRevisionAndSupersedesOlder(t *testing.T) {
	ref := &domain.Referential{Decisions: []*domain.Decision{
		decision("ADR-0001", domain.DecisionStatusAccepted, "oldhash1", "oldhash1", ""),
		decision("ADR-0002", domain.DecisionStatusProposed, "", "newhash2", "ADR-0001"),
	}}
	h := newHarness(t, ref)

	got, err := h.app.AcceptDecision(context.Background(), "ADR-0002")
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	if got.Status() != domain.DecisionStatusAccepted || got.ValidatedHash() != "newhash2" || got.Rev() != 2 {
		t.Fatalf("unexpected accepted decision: %+v", got.Data())
	}
	older := h.ref.DecisionByID("ADR-0001")
	if older.Status() != domain.DecisionStatusSuperseded {
		t.Fatalf("older decision status = %s, want superseded", older.Status())
	}
	if len(h.decisionSaves) != 2 {
		t.Fatalf("expected 2 decision saves, got %d", len(h.decisionSaves))
	}

	again, err := h.app.AcceptDecision(context.Background(), "ADR-0002")
	if err != nil {
		t.Fatalf("accept again: %v", err)
	}
	if again.Rev() != 2 {
		t.Fatalf("accept unchanged decision changed rev to %d", again.Rev())
	}
}

func TestAcceptDecisionWithUnknownSupersedesWritesNothing(t *testing.T) {
	ref := &domain.Referential{Decisions: []*domain.Decision{
		decision("ADR-0003", domain.DecisionStatusProposed, "", "hash3", "ADR-9999"),
	}}
	h := newHarness(t, ref)

	_, err := h.app.AcceptDecision(context.Background(), "ADR-0003")
	requireErrorIs(t, err, domain.ErrInvalidReference)
	if len(h.decisionSaves) != 0 {
		t.Fatalf("expected no decision save, got %d", len(h.decisionSaves))
	}
	stored := h.ref.DecisionByID("ADR-0003")
	if stored.Status() != domain.DecisionStatusProposed || stored.ValidatedHash() != "" || stored.Rev() != 1 {
		t.Fatalf("decision must stay unchanged: %+v", stored.Data())
	}

	_, err = h.app.AcceptDecision(context.Background(), "ADR-9999")
	requireErrorIs(t, err, domain.ErrUnknownDecision)
}

func TestRejectDecisionRequiresReasonAndCreatesComment(t *testing.T) {
	ref := &domain.Referential{
		Decisions: []*domain.Decision{
			decision("ADR-0001", domain.DecisionStatusProposed, "oldhash1", "hash1", ""),
		},
		Comments: []*domain.Comment{commentItem("CMT-0004", "ADR-0001", domain.CommentStatusResolved)},
	}
	h := newHarness(t, ref)

	// @test(REV-ADR-002.E1#f9475c3f)
	t.Run("reject without reason fails and leaves decision unchanged", func(t *testing.T) {
		_, err := h.app.RejectDecision(context.Background(), "ADR-0001", "")
		requireErrorIs(t, err, domain.ErrReasonRequired)
		if len(h.decisionSaves) != 0 || len(h.commentSaves) != 0 {
			t.Fatalf("empty reason must not write")
		}
		stored := h.ref.DecisionByID("ADR-0001")
		if stored.Status() != domain.DecisionStatusProposed || stored.ValidatedHash() != "oldhash1" || stored.Rev() != 1 {
			t.Fatalf("decision must stay unchanged: %+v", stored.Data())
		}
	})

	// @test(REV-ADR-002.S2#b6c133c7, REV-CMT-002.S2#4520d4c7)
	t.Run("reject with reason sets rejected clears validated_hash and creates open human comment", func(t *testing.T) {
		got, err := h.app.RejectDecision(context.Background(), "ADR-0001", "Wrong trade-off.")
		if err != nil {
			t.Fatalf("reject decision: %v", err)
		}
		if got.Status() != domain.DecisionStatusRejected || got.ValidatedHash() != "" || got.Rev() != 1 {
			t.Fatalf("unexpected rejected decision: %+v", got.Data())
		}
		if len(h.commentSaves) != 1 {
			t.Fatalf("expected one comment save, got %d", len(h.commentSaves))
		}
		saved := h.commentSaves[0]
		if saved.ID != "CMT-0005" || saved.Target != "ADR-0001" || saved.Author != domain.AuthorHuman {
			t.Fatalf("unexpected reject comment: %+v", saved)
		}
		if saved.Text != "Wrong trade-off." || saved.Status != domain.CommentStatusOpen {
			t.Fatalf("unexpected reject comment body: %+v", saved)
		}
	})

	_, err := h.app.RejectDecision(context.Background(), "ADR-9999", "reason")
	requireErrorIs(t, err, domain.ErrUnknownDecision)
}
