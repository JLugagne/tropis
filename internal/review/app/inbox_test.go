package app_test

import (
	"context"
	"testing"

	"github.com/JLugagne/tropis/internal/review/domain"
)

// @test(REV-INB-001.S1#fa508873)
func TestOpenInboxCreatesItemWithNextIDAndThread(t *testing.T) {
	ref := &domain.Referential{
		Rules:      []*domain.RuleState{rule("REV-VAL-001", domain.RuleStatusDraft, "", "", "aaaa", "bbbb")},
		InboxItems: []*domain.InboxItem{inboxItem("INB-0003", domain.InboxKindQuestion, domain.InboxStatusResolved, false, []string{"REV-VAL-001"}, domain.AuthorHuman)},
	}
	h := newHarness(t, ref, "docs/specs/example.yaml")

	got, err := h.app.OpenInbox(context.Background(), domain.OpenInboxInput{
		Kind:       domain.InboxKindQuestion,
		Targets:    []string{"REV-VAL-001", "file:docs/specs/example.yaml"},
		Blocking:   true,
		OpenedBy:   domain.AuthorAgent,
		AssignedTo: domain.AuthorHuman,
		Title:      "Does the rule cover downloads?",
		Text:       "The rule has no download case.",
		Severity:   "high",
		Evidence:   []string{"REV-VAL-001.I1"},
		Options: []domain.Option{
			{ID: "A", Text: "Allow downloads.", Recommended: true},
			{ID: "B", Text: "Refuse downloads."},
		},
	})
	if err != nil {
		t.Fatalf("open inbox: %v", err)
	}
	if got.ID() != "INB-0004" || got.Status() != domain.InboxStatusOpen {
		t.Fatalf("unexpected item identity/status: %s %s", got.ID(), got.Status())
	}
	if got.Kind() != domain.InboxKindQuestion || !got.Blocking() || got.OpenedBy() != domain.AuthorAgent || got.AssignedTo() != domain.AuthorHuman {
		t.Fatalf("unexpected item fields: %+v", got.Data())
	}
	if got.Title() != "Does the rule cover downloads?" || got.Severity() != "high" || len(got.Evidence()) != 1 || len(got.Options()) != 2 {
		t.Fatalf("unexpected item content: %+v", got.Data())
	}
	thread := got.Thread()
	if len(thread) != 1 || thread[0].By != domain.AuthorAgent || thread[0].Text != "The rule has no download case." || !thread[0].At.Equal(fixedNow) {
		t.Fatalf("unexpected initial thread: %+v", thread)
	}
	if got.Decision() != nil || got.Resolution() != nil {
		t.Fatalf("new item must have no decision or resolution")
	}
	if len(h.inboxSaves) != 1 {
		t.Fatalf("expected one inbox save, got %d", len(h.inboxSaves))
	}
}

func TestOpenInboxDefaultsAuthorsToHuman(t *testing.T) {
	ref := &domain.Referential{
		Rules: []*domain.RuleState{rule("REV-VAL-001", domain.RuleStatusDraft, "", "", "aaaa", "bbbb")},
	}
	h := newHarness(t, ref)

	got, err := h.app.OpenInbox(context.Background(), domain.OpenInboxInput{
		Kind:    domain.InboxKindMissingRule,
		Targets: []string{"REV-VAL-001"},
		Title:   "Missing rule",
	})
	if err != nil {
		t.Fatalf("open inbox: %v", err)
	}
	if got.OpenedBy() != domain.AuthorHuman || got.AssignedTo() != domain.AuthorHuman {
		t.Fatalf("authors = %s/%s, want human/human", got.OpenedBy(), got.AssignedTo())
	}
	if len(got.Thread()) != 0 {
		t.Fatalf("empty text must produce no thread entry")
	}
}

func TestOpenInboxValidation(t *testing.T) {
	ref := &domain.Referential{
		Rules:     []*domain.RuleState{rule("REV-VAL-001", domain.RuleStatusDraft, "", "", "aaaa", "bbbb")},
		Ingresses: []string{"REV-IN-001"},
	}
	h := newHarness(t, ref)

	valid := domain.OpenInboxInput{
		Kind:    domain.InboxKindQuestion,
		Targets: []string{"REV-VAL-001"},
		Title:   "Question",
	}

	cases := []struct {
		name   string
		modify func(*domain.OpenInboxInput)
		want   error
	}{
		{"bad kind", func(in *domain.OpenInboxInput) { in.Kind = "bogus" }, domain.ErrInvalidKind},
		{"no targets", func(in *domain.OpenInboxInput) { in.Targets = nil }, domain.ErrMissingTarget},
		{"empty target", func(in *domain.OpenInboxInput) { in.Targets = []string{""} }, domain.ErrEmptyTarget},
		{"unknown target", func(in *domain.OpenInboxInput) { in.Targets = []string{"REV-NOPE-001"} }, domain.ErrUnknownTarget},
		{"unknown file target", func(in *domain.OpenInboxInput) { in.Targets = []string{"file:missing.yaml"} }, domain.ErrUnknownTarget},
		{"empty title", func(in *domain.OpenInboxInput) { in.Title = " " }, domain.ErrMissingTitle},
		{"bad author", func(in *domain.OpenInboxInput) { in.OpenedBy = "robot" }, domain.ErrInvalidAuthor},
		{"bad assignee", func(in *domain.OpenInboxInput) { in.AssignedTo = "robot" }, domain.ErrInvalidAuthor},
		{"bad severity", func(in *domain.OpenInboxInput) { in.Severity = "urgent" }, domain.ErrInvalidSeverity},
		{"empty evidence", func(in *domain.OpenInboxInput) { in.Evidence = []string{" "} }, domain.ErrInvalidEvidence},
		{"bad option", func(in *domain.OpenInboxInput) { in.Options = []domain.Option{{ID: "A"}} }, domain.ErrInvalidOption},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := valid
			in.Targets = append([]string(nil), valid.Targets...)
			tc.modify(&in)
			_, err := h.app.OpenInbox(context.Background(), in)
			requireErrorIs(t, err, tc.want)
		})
	}
	if len(h.inboxSaves) != 0 {
		t.Fatalf("failed opens must not save, got %d", len(h.inboxSaves))
	}

	got, err := h.app.OpenInbox(context.Background(), domain.OpenInboxInput{
		Kind:    domain.InboxKindQuestion,
		Targets: []string{"REV-IN-001"},
		Title:   "Ingress question",
	})
	if err != nil {
		t.Fatalf("ingress target should be accepted: %v", err)
	}
	if got.ID() != "INB-0001" {
		t.Fatalf("expected next id INB-0001, got %s", got.ID())
	}
}

// @test(REV-INB-003.S1#09092aae, REV-INB-004.S1#3dc80f23)
func TestReplyInboxTransitions(t *testing.T) {
	ref := &domain.Referential{
		InboxItems: []*domain.InboxItem{
			inboxItem("INB-0001", domain.InboxKindQuestion, domain.InboxStatusOpen, true, []string{"REV-VAL-001"}, domain.AuthorHuman),
		},
	}
	h := newHarness(t, ref)

	origFirst := h.ref.InboxByID("INB-0001").Thread()[0]
	decision := "A"
	got, err := h.app.ReplyInbox(context.Background(), "INB-0001", domain.ReplyInboxInput{
		By:       domain.AuthorHuman,
		Text:     "Use option A.",
		Decision: &decision,
	})
	if err != nil {
		t.Fatalf("reply: %v", err)
	}
	if got.Status() != domain.InboxStatusAnswered {
		t.Fatalf("status = %s, want answered", got.Status())
	}
	if got.Decision() == nil || *got.Decision() != "A" {
		t.Fatalf("decision not stored: %v", got.Decision())
	}
	thread := got.Thread()
	if len(thread) != 2 || thread[0] != origFirst {
		t.Fatalf("earlier thread entry changed: got %+v, want %+v", thread, origFirst)
	}
	if thread[1].By != domain.AuthorHuman || thread[1].Text != "Use option A." || !thread[1].At.Equal(fixedNow) {
		t.Fatalf("unexpected thread after reply: %+v", thread)
	}

	savesBefore := len(h.inboxSaves)
	_, err = h.app.ReplyInbox(context.Background(), "INB-0001", domain.ReplyInboxInput{By: "robot", Text: "bad"})
	requireErrorIs(t, err, domain.ErrInvalidAuthor)
	_, err = h.app.ReplyInbox(context.Background(), "INB-0001", domain.ReplyInboxInput{By: domain.AuthorHuman, Text: ""})
	requireErrorIs(t, err, domain.ErrEmptyText)
	if len(h.inboxSaves) != savesBefore {
		t.Fatalf("failed replies must not save")
	}
	if len(h.ref.InboxByID("INB-0001").Thread()) != 2 {
		t.Fatalf("failed replies must not mutate thread")
	}

	_, err = h.app.ReplyInbox(context.Background(), "INB-9999", domain.ReplyInboxInput{By: domain.AuthorHuman, Text: "x"})
	requireErrorIs(t, err, domain.ErrUnknownInbox)
}

func TestResolveInboxTransitions(t *testing.T) {
	ref := &domain.Referential{
		Rules: []*domain.RuleState{rule("REV-VAL-001", domain.RuleStatusValidated, "a", "b", "a", "b")},
		InboxItems: []*domain.InboxItem{
			inboxItem("INB-0001", domain.InboxKindQuestion, domain.InboxStatusAnswered, false, []string{"REV-VAL-001"}, domain.AuthorHuman),
		},
	}
	h := newHarness(t, ref)

	ctx := context.Background()
	// @test(REV-INB-003.E1#81b9cf5b)
	t.Run("missing action or unknown ref fails and leaves item unchanged", func(t *testing.T) {
		_, err := h.app.ResolveInbox(ctx, "INB-0001", domain.ResolveInboxInput{By: domain.AuthorHuman, Action: ""})
		requireErrorIs(t, err, domain.ErrInvalidAction)
		_, err = h.app.ResolveInbox(ctx, "INB-0001", domain.ResolveInboxInput{By: domain.AuthorHuman, Action: "bogus", Ref: "REV-VAL-001"})
		requireErrorIs(t, err, domain.ErrInvalidAction)
		_, err = h.app.ResolveInbox(ctx, "INB-0001", domain.ResolveInboxInput{By: domain.AuthorHuman, Action: domain.ResolutionActionRuleUpdated})
		requireErrorIs(t, err, domain.ErrInvalidReference)
		_, err = h.app.ResolveInbox(ctx, "INB-0001", domain.ResolveInboxInput{By: domain.AuthorHuman, Action: domain.ResolutionActionRuleUpdated, Ref: "REV-NOPE-001"})
		requireErrorIs(t, err, domain.ErrInvalidReference)
		_, err = h.app.ResolveInbox(ctx, "INB-0001", domain.ResolveInboxInput{By: "robot", Action: domain.ResolutionActionNone})
		requireErrorIs(t, err, domain.ErrInvalidAuthor)
		if len(h.inboxSaves) != 0 {
			t.Fatalf("failed resolves must not save")
		}
		item := h.ref.InboxByID("INB-0001")
		if item.Status() != domain.InboxStatusAnswered || len(item.Thread()) != 1 || item.Resolution() != nil {
			t.Fatalf("failed resolves must not mutate item: %+v", item.Data())
		}
	})

	// @test(REV-INB-004.S2#76277ff2)
	t.Run("resolve answered item stores resolution and appends thread entry", func(t *testing.T) {
		decision := "fixed"
		got, err := h.app.ResolveInbox(ctx, "INB-0001", domain.ResolveInboxInput{
			By:       domain.AuthorHuman,
			Action:   domain.ResolutionActionRuleUpdated,
			Ref:      "REV-VAL-001",
			Text:     "Rule updated.",
			Decision: &decision,
		})
		if err != nil {
			t.Fatalf("resolve: %v", err)
		}
		if got.Status() != domain.InboxStatusResolved {
			t.Fatalf("status = %s, want resolved", got.Status())
		}
		res := got.Resolution()
		if res == nil || res.Action != domain.ResolutionActionRuleUpdated || res.Ref != "REV-VAL-001" {
			t.Fatalf("unexpected resolution: %+v", res)
		}
		if got.Decision() == nil || *got.Decision() != "fixed" {
			t.Fatalf("decision not stored: %v", got.Decision())
		}
		thread := got.Thread()
		if len(thread) != 2 || thread[1].Text != "Rule updated." || thread[1].By != domain.AuthorHuman || !thread[1].At.Equal(fixedNow) {
			t.Fatalf("unexpected thread after resolve: %+v", thread)
		}
	})

	// @test(REV-INB-004.S3#0f6d7640)
	t.Run("reply to resolved item is refused", func(t *testing.T) {
		_, err := h.app.ReplyInbox(ctx, "INB-0001", domain.ReplyInboxInput{By: domain.AuthorHuman, Text: "late reply"})
		requireErrorIs(t, err, domain.ErrClosedItem)
	})
	_, err := h.app.ResolveInbox(ctx, "INB-0001", domain.ResolveInboxInput{By: domain.AuthorHuman, Action: domain.ResolutionActionNone})
	requireErrorIs(t, err, domain.ErrClosedItem)
}

// @test(REV-INB-003.S2#69e766d8)
func TestResolveInboxByAgentRecordsMechanicalFix(t *testing.T) {
	ref := &domain.Referential{
		Rules: []*domain.RuleState{rule("REV-VAL-001", domain.RuleStatusDraft, "", "", "a", "b")},
		InboxItems: []*domain.InboxItem{
			inboxItem("INB-0001", domain.InboxKindChangeRequest, domain.InboxStatusOpen, false, []string{"REV-VAL-001"}, domain.AuthorAgent),
		},
	}
	h := newHarness(t, ref)

	got, err := h.app.ResolveInbox(context.Background(), "INB-0001", domain.ResolveInboxInput{
		By:     domain.AuthorAgent,
		Action: domain.ResolutionActionRuleUpdated,
		Ref:    "REV-VAL-001",
		Text:   "Fixed typo in statement.",
	})
	if err != nil {
		t.Fatalf("agent resolve mechanical item: %v", err)
	}
	if got.Status() != domain.InboxStatusResolved {
		t.Fatalf("status = %s, want resolved", got.Status())
	}
	res := got.Resolution()
	if res == nil || res.Action != domain.ResolutionActionRuleUpdated || res.Ref != "REV-VAL-001" {
		t.Fatalf("unexpected resolution: %+v", res)
	}
	thread := got.Thread()
	if len(thread) != 2 || thread[1].By != domain.AuthorAgent || thread[1].Text != "Fixed typo in statement." || !thread[1].At.Equal(fixedNow) {
		t.Fatalf("unexpected thread after agent resolve: %+v", thread)
	}
}

// @test(REV-INB-003.S3#8f4e6b57)
func TestResolveInboxByAgentRefusesSubstantiveItem(t *testing.T) {
	cases := []struct {
		name     string
		kind     string
		blocking bool
		assigned string
	}{
		{name: "question assigned to agent", kind: domain.InboxKindQuestion, blocking: false},
		{name: "blocking question", kind: domain.InboxKindQuestion, blocking: true},
		{name: "contradiction", kind: domain.InboxKindContradiction, blocking: false},
		{name: "missing rule", kind: domain.InboxKindMissingRule, blocking: false},
		{name: "blocking change request", kind: domain.InboxKindChangeRequest, blocking: true},
		{name: "human-assigned change request", kind: domain.InboxKindChangeRequest, blocking: false, assigned: domain.AuthorHuman},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assigned := tc.assigned
			if assigned == "" {
				assigned = domain.AuthorAgent
			}
			ref := &domain.Referential{
				Rules: []*domain.RuleState{rule("REV-VAL-001", domain.RuleStatusDraft, "", "", "a", "b")},
				InboxItems: []*domain.InboxItem{
					inboxItem("INB-0001", tc.kind, domain.InboxStatusOpen, tc.blocking, []string{"REV-VAL-001"}, assigned),
				},
			}
			h := newHarness(t, ref)

			_, err := h.app.ResolveInbox(context.Background(), "INB-0001", domain.ResolveInboxInput{
				By:     domain.AuthorAgent,
				Action: domain.ResolutionActionRuleUpdated,
				Ref:    "REV-VAL-001",
				Text:   "Attempted agent resolution.",
			})
			requireErrorIs(t, err, domain.ErrForbidden)
			if len(h.inboxSaves) != 0 {
				t.Fatalf("refused agent resolve must not save")
			}
			item := h.ref.InboxByID("INB-0001")
			if item.Status() != domain.InboxStatusOpen || item.Resolution() != nil || len(item.Thread()) != 1 {
				t.Fatalf("item must stay open and unchanged: %+v", item.Data())
			}

			// Wontfix by agent on substantive/blocking item must also be refused.
			_, err = h.app.WontfixInbox(context.Background(), "INB-0001", domain.WontfixInboxInput{
				By:   domain.AuthorAgent,
				Text: "Attempted agent wontfix.",
			})
			requireErrorIs(t, err, domain.ErrForbidden)
			if len(h.inboxSaves) != 0 {
				t.Fatalf("refused agent wontfix must not save")
			}
			if item.Status() != domain.InboxStatusOpen || len(item.Thread()) != 1 {
				t.Fatalf("item must stay open after refused wontfix: %+v", item.Data())
			}

			// Agent setting decision via Reply on substantive item must be refused.
			dec := "A"
			_, err = h.app.ReplyInbox(context.Background(), "INB-0001", domain.ReplyInboxInput{
				By:       domain.AuthorAgent,
				Text:     "Choosing option A.",
				Decision: &dec,
			})
			requireErrorIs(t, err, domain.ErrForbidden)
			if len(h.inboxSaves) != 0 {
				t.Fatalf("refused agent decision reply must not save")
			}
		})
	}
}

func TestAgentReplyOnHumanAssignedItemKeepsOpenStatus(t *testing.T) {
	ref := &domain.Referential{
		InboxItems: []*domain.InboxItem{
			inboxItem("INB-0001", domain.InboxKindQuestion, domain.InboxStatusOpen, true, []string{"REV-VAL-001"}, domain.AuthorHuman),
		},
	}
	h := newHarness(t, ref)

	got, err := h.app.ReplyInbox(context.Background(), "INB-0001", domain.ReplyInboxInput{
		By:   domain.AuthorAgent,
		Text: "Additional context for the human reviewer.",
	})
	if err != nil {
		t.Fatalf("agent context reply: %v", err)
	}
	if got.Status() != domain.InboxStatusOpen {
		t.Fatalf("status = %s, want open when agent replies to human-assigned item", got.Status())
	}
	if len(got.Thread()) != 2 {
		t.Fatalf("thread len = %d, want 2", len(got.Thread()))
	}
}

func TestResolveInboxActionNoneNeedsNoReference(t *testing.T) {
	ref := &domain.Referential{
		InboxItems: []*domain.InboxItem{
			inboxItem("INB-0001", domain.InboxKindQuestion, domain.InboxStatusOpen, false, []string{"REV-VAL-001"}, domain.AuthorHuman),
		},
	}
	h := newHarness(t, ref)

	got, err := h.app.ResolveInbox(context.Background(), "INB-0001", domain.ResolveInboxInput{
		By:     domain.AuthorHuman,
		Action: domain.ResolutionActionNone,
	})
	if err != nil {
		t.Fatalf("resolve none: %v", err)
	}
	if got.Status() != domain.InboxStatusResolved {
		t.Fatalf("status = %s, want resolved", got.Status())
	}
	res := got.Resolution()
	if res == nil || res.Action != domain.ResolutionActionNone || res.Ref != "" {
		t.Fatalf("unexpected resolution: %+v", res)
	}
	if len(got.Thread()) != 2 || got.Thread()[1].By != domain.AuthorHuman || got.Thread()[1].Text == "" {
		t.Fatalf("resolve without text must append a transition thread entry (REV-INB-004), got %+v", got.Thread())
	}
}

// @test(REV-INB-004.S4#ffeb98ee)
func TestWontfixInboxTransitions(t *testing.T) {
	ref := &domain.Referential{
		InboxItems: []*domain.InboxItem{
			inboxItem("INB-0001", domain.InboxKindQuestion, domain.InboxStatusOpen, false, []string{"REV-VAL-001"}, domain.AuthorHuman),
		},
	}
	h := newHarness(t, ref)
	ctx := context.Background()

	_, err := h.app.WontfixInbox(ctx, "INB-0001", domain.WontfixInboxInput{By: domain.AuthorHuman, Text: " "})
	requireErrorIs(t, err, domain.ErrReasonRequired)
	_, err = h.app.WontfixInbox(ctx, "INB-0001", domain.WontfixInboxInput{By: "robot", Text: "reason"})
	requireErrorIs(t, err, domain.ErrInvalidAuthor)
	if len(h.inboxSaves) != 0 {
		t.Fatalf("failed wontfix must not save")
	}

	got, err := h.app.WontfixInbox(ctx, "INB-0001", domain.WontfixInboxInput{By: domain.AuthorHuman, Text: "Not needed."})
	if err != nil {
		t.Fatalf("wontfix: %v", err)
	}
	if got.Status() != domain.InboxStatusWontfix {
		t.Fatalf("status = %s, want wontfix", got.Status())
	}
	thread := got.Thread()
	if len(thread) != 2 || thread[1].Text != "Not needed." || !thread[1].At.Equal(fixedNow) {
		t.Fatalf("unexpected thread after wontfix: %+v", thread)
	}

	_, err = h.app.ReplyInbox(ctx, "INB-0001", domain.ReplyInboxInput{By: domain.AuthorHuman, Text: "late"})
	requireErrorIs(t, err, domain.ErrClosedItem)
	_, err = h.app.WontfixInbox(ctx, "INB-9999", domain.WontfixInboxInput{By: domain.AuthorHuman, Text: "reason"})
	requireErrorIs(t, err, domain.ErrUnknownInbox)
}

// @test(REV-INB-004.E2#74d2eab8)
func TestReplyToResolvedOrWontfixInboxIsRefused(t *testing.T) {
	ref := &domain.Referential{
		InboxItems: []*domain.InboxItem{
			inboxItem("INB-0001", domain.InboxKindQuestion, domain.InboxStatusResolved, false, []string{"REV-VAL-001"}, domain.AuthorHuman),
			inboxItem("INB-0002", domain.InboxKindQuestion, domain.InboxStatusWontfix, false, []string{"REV-VAL-001"}, domain.AuthorHuman),
		},
	}
	h := newHarness(t, ref)
	ctx := context.Background()

	for _, id := range []string{"INB-0001", "INB-0002"} {
		_, err := h.app.ReplyInbox(ctx, id, domain.ReplyInboxInput{By: domain.AuthorHuman, Text: "late reply"})
		requireErrorIs(t, err, domain.ErrClosedItem)
		if err.Error() == "" {
			t.Fatalf("expected explanatory error for %s", id)
		}
		if len(h.ref.InboxByID(id).Thread()) != 1 {
			t.Fatalf("refused reply must not mutate thread for %s", id)
		}
	}
	if len(h.inboxSaves) != 0 {
		t.Fatalf("refused replies must not save, got %d saves", len(h.inboxSaves))
	}
}

func TestOpenInboxRejectsDuplicateTargetsAndInvalidOptionID(t *testing.T) {
	ref := &domain.Referential{
		Rules: []*domain.RuleState{rule("REV-VAL-001", domain.RuleStatusDraft, "", "", "a", "b")},
	}
	h := newHarness(t, ref)
	ctx := context.Background()

	_, err := h.app.OpenInbox(ctx, domain.OpenInboxInput{
		Kind:    domain.InboxKindQuestion,
		Targets: []string{"REV-VAL-001", "REV-VAL-001"},
		Title:   "Duplicate targets",
	})
	requireErrorIs(t, err, domain.ErrValidation)

	_, err = h.app.OpenInbox(ctx, domain.OpenInboxInput{
		Kind:    domain.InboxKindQuestion,
		Targets: []string{"REV-VAL-001"},
		Title:   "Bad option ID",
		Options: []domain.Option{{ID: "bad-lowercase", Text: "Option"}},
	})
	requireErrorIs(t, err, domain.ErrInvalidOption)

	_, err = h.app.OpenInbox(ctx, domain.OpenInboxInput{
		Kind:    domain.InboxKindQuestion,
		Targets: []string{"REV-VAL-001"},
		Title:   "Duplicate option ID",
		Options: []domain.Option{{ID: "A", Text: "One"}, {ID: "A", Text: "Two"}},
	})
	requireErrorIs(t, err, domain.ErrInvalidOption)
}
