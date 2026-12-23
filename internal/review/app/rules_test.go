package app_test

import (
	"context"
	"testing"

	"github.com/JLugagne/tropis/internal/review/domain"
)

func TestValidateRuleWritesHashesAndIsIdempotent(t *testing.T) {
	ref := &domain.Referential{Rules: []*domain.RuleState{
		rule("REV-VAL-001", domain.RuleStatusDraft, "", "", "aaaa1111", "bbbb2222"),
	}}
	h := newHarness(t, ref)

	got, err := h.app.ValidateRule(context.Background(), "REV-VAL-001")
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if got.ID != "REV-VAL-001" || got.Status != domain.RuleStatusValidated || got.Rev != 2 {
		t.Fatalf("unexpected review: %+v", got)
	}
	if got.ValidatedHash != "aaaa1111" || got.GlossaryHash != "bbbb2222" {
		t.Fatalf("unexpected hashes: %+v", got)
	}
	if len(h.ruleSaves) != 1 {
		t.Fatalf("expected 1 rule save, got %d", len(h.ruleSaves))
	}
	stored := h.ref.RuleByID("REV-VAL-001")
	if stored.Status != domain.RuleStatusValidated || stored.Rev != 2 || stored.ValidatedHash != "aaaa1111" || stored.GlossaryHash != "bbbb2222" {
		t.Fatalf("stored state not updated: %+v", stored)
	}

	again, err := h.app.ValidateRule(context.Background(), "REV-VAL-001")
	if err != nil {
		t.Fatalf("validate again: %v", err)
	}
	if again.Status != domain.RuleStatusValidated || again.Rev != 2 || again.ValidatedHash != "aaaa1111" || again.GlossaryHash != "bbbb2222" {
		t.Fatalf("second validate changed revision or hashes: %+v", again)
	}
}

func TestValidateRuleRejectsUnknownAndDeprecated(t *testing.T) {
	ref := &domain.Referential{Rules: []*domain.RuleState{
		rule("REV-VAL-001", domain.RuleStatusDeprecated, "", "", "aaaa", "bbbb"),
	}}
	h := newHarness(t, ref)

	_, err := h.app.ValidateRule(context.Background(), "REV-NOPE-001")
	requireErrorIs(t, err, domain.ErrUnknownRule)
	requireErrorIs(t, err, domain.ErrUnknownDocument)

	_, err = h.app.ValidateRule(context.Background(), "REV-VAL-001")
	requireErrorIs(t, err, domain.ErrInvalidTransition)
	if len(h.ruleSaves) != 0 {
		t.Fatalf("expected no rule save, got %d", len(h.ruleSaves))
	}
}

func TestRejectRuleRequiresReasonAndCreatesComment(t *testing.T) {
	r := rule("REV-VAL-001", domain.RuleStatusValidated, "aaaa1111", "bbbb2222", "aaaa1111", "bbbb2222")
	r.Rev = 3
	h := newHarness(t, &domain.Referential{Rules: []*domain.RuleState{r}})

	// @test(REV-CMT-002.S3#cb7f4705)
	t.Run("empty reason refuses reject and keeps rule unchanged", func(t *testing.T) {
		_, err := h.app.RejectRule(context.Background(), "REV-VAL-001", "   ")
		requireErrorIs(t, err, domain.ErrReasonRequired)
		if len(h.ruleSaves) != 0 || len(h.commentSaves) != 0 {
			t.Fatalf("empty reason must not write: rules=%d comments=%d", len(h.ruleSaves), len(h.commentSaves))
		}
		stored := h.ref.RuleByID("REV-VAL-001")
		if stored.Status != domain.RuleStatusValidated || stored.ValidatedHash != "aaaa1111" || stored.GlossaryHash != "bbbb2222" {
			t.Fatalf("rule must stay validated on empty reason: %+v", stored)
		}
	})

	// @test(REV-CMT-002.S1#580550aa)
	t.Run("reject validated rule with reason sets draft clears hashes and opens human comment", func(t *testing.T) {
		got, err := h.app.RejectRule(context.Background(), "REV-VAL-001", "Statement is ambiguous.")
		if err != nil {
			t.Fatalf("reject: %v", err)
		}
		if got.Status != domain.RuleStatusDraft || got.Rev != 3 || got.ValidatedHash != "" || got.GlossaryHash != "" {
			t.Fatalf("unexpected review after reject: %+v", got)
		}
		if len(h.ruleSaves) != 1 || len(h.commentSaves) != 1 {
			t.Fatalf("expected one rule save and one comment save, got %d/%d", len(h.ruleSaves), len(h.commentSaves))
		}
		saved := h.commentSaves[0]
		if saved.ID != "CMT-0001" || saved.Target != "REV-VAL-001" || saved.Author != domain.AuthorHuman {
			t.Fatalf("unexpected reject comment: %+v", saved)
		}
		if saved.Text != "Statement is ambiguous." || saved.Status != domain.CommentStatusOpen || !saved.At.Equal(fixedNow) {
			t.Fatalf("unexpected reject comment body: %+v", saved)
		}
	})
}

// @test(REV-CMT-002.E1#f9deb261)
func TestRejectRuleRefusesUnknownAndDeprecated(t *testing.T) {
	ref := &domain.Referential{Rules: []*domain.RuleState{
		rule("REV-VAL-001", domain.RuleStatusDeprecated, "", "", "aaaa", "bbbb"),
		rule("REV-VAL-002", domain.RuleStatusValidated, "aaaa", "bbbb", "aaaa", "bbbb"),
	}}
	h := newHarness(t, ref)

	_, err := h.app.RejectRule(context.Background(), "REV-VAL-002", "")
	requireErrorIs(t, err, domain.ErrReasonRequired)

	_, err = h.app.RejectRule(context.Background(), "REV-NOPE-001", "reason")
	requireErrorIs(t, err, domain.ErrUnknownRule)

	_, err = h.app.RejectRule(context.Background(), "REV-VAL-001", "reason")
	requireErrorIs(t, err, domain.ErrInvalidTransition)
	if len(h.ruleSaves) != 0 || len(h.commentSaves) != 0 {
		t.Fatalf("refused reject must not write")
	}
}

func TestValidateRuleRefusesUnknownTermGlossaryError(t *testing.T) {
	r := rule("REV-VAL-001", domain.RuleStatusDraft, "", "", "aaaa1111", "")
	r.GlossaryError = `unknown term "Missing Term" in domain glossary`
	h := newHarness(t, &domain.Referential{Rules: []*domain.RuleState{r}})

	_, err := h.app.ValidateRule(context.Background(), "REV-VAL-001")
	requireErrorIs(t, err, domain.ErrValidation)
	if len(h.ruleSaves) != 0 {
		t.Fatalf("rule with glossary error must not be validated")
	}
}

func TestValidateRuleAutoResolvesReopenChangeRequest(t *testing.T) {
	reopenItem, err := domain.NewInboxItem(domain.InboxData{
		ID:         "INB-0010",
		Kind:       domain.InboxKindChangeRequest,
		Targets:    []string{"REV-VAL-001"},
		Blocking:   false,
		OpenedBy:   domain.AuthorAgent,
		AssignedTo: domain.AuthorHuman,
		Title:      "Reopen REV-VAL-001 for review",
	}, "Semantic hash changed.", fixedNow)
	if err != nil {
		t.Fatal(err)
	}
	otherItem := inboxItem("INB-0011", domain.InboxKindQuestion, domain.InboxStatusOpen, false, []string{"REV-VAL-001"}, domain.AuthorHuman)

	ref := &domain.Referential{
		Rules:      []*domain.RuleState{rule("REV-VAL-001", domain.RuleStatusDraft, "old", "old", "aaaa1111", "bbbb2222")},
		InboxItems: []*domain.InboxItem{reopenItem, otherItem},
	}
	h := newHarness(t, ref)

	if _, err := h.app.ValidateRule(context.Background(), "REV-VAL-001"); err != nil {
		t.Fatalf("ValidateRule: %v", err)
	}
	if h.ref.InboxByID("INB-0010").Status() != domain.InboxStatusResolved {
		t.Fatalf("expected reopen item INB-0010 to be auto-resolved, got %s", h.ref.InboxByID("INB-0010").Status())
	}
	if h.ref.InboxByID("INB-0011").Status() != domain.InboxStatusOpen {
		t.Fatalf("unrelated question item INB-0011 must stay open, got %s", h.ref.InboxByID("INB-0011").Status())
	}
}
