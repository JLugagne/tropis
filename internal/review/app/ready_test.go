package app_test

import (
	"context"
	"testing"

	"github.com/JLugagne/tropis/internal/review/domain"
)

func reasonCodes(reasons []domain.ReadyReason) []string {
	out := make([]string, 0, len(reasons))
	for _, reason := range reasons {
		out = append(out, reason.Code)
	}
	return out
}

func hasReason(reasons []domain.ReadyReason, code, document string) bool {
	for _, reason := range reasons {
		if reason.Code == code && reason.Document == document {
			return true
		}
	}
	return false
}

func TestReadyRepositoryAllClear(t *testing.T) {
	ref := &domain.Referential{
		Rules: []*domain.RuleState{
			rule("REV-B-002", domain.RuleStatusValidated, "s2", "g2", "s2", "g2"),
			rule("REV-A-001", domain.RuleStatusValidated, "s1", "g1", "s1", "g1"),
			rule("REV-C-003", domain.RuleStatusDeprecated, "old", "old", "new", "new"),
		},
		Decisions: []*domain.Decision{
			decision("ADR-0001", domain.DecisionStatusAccepted, "h1", "h1", ""),
			decision("ADR-0002", domain.DecisionStatusRejected, "", "h2", ""),
			decision("ADR-0003", domain.DecisionStatusSuperseded, "", "h3", ""),
		},
		InboxItems: []*domain.InboxItem{
			inboxItem("INB-0001", domain.InboxKindQuestion, domain.InboxStatusOpen, false, []string{"REV-A-001"}, domain.AuthorHuman),
			inboxItem("INB-0002", domain.InboxKindQuestion, domain.InboxStatusResolved, true, []string{"REV-A-001"}, domain.AuthorHuman),
			inboxItem("INB-0003", domain.InboxKindQuestion, domain.InboxStatusWontfix, true, []string{"REV-A-001"}, domain.AuthorHuman),
		},
	}
	h := newHarness(t, ref)

	report, err := h.app.Ready(context.Background(), "")
	if err != nil {
		t.Fatalf("ready: %v", err)
	}
	if !report.Ready {
		t.Fatalf("expected ready, reasons: %+v", report.Reasons)
	}
	if report.Scope != "repository" {
		t.Fatalf("scope = %q, want repository", report.Scope)
	}
	if len(report.Rules) != 2 || report.Rules[0] != "REV-A-001" || report.Rules[1] != "REV-B-002" {
		t.Fatalf("scope rules = %v", report.Rules)
	}
	if len(report.Reasons) != 0 {
		t.Fatalf("unexpected reasons: %+v", report.Reasons)
	}
}

func TestReadyRepositoryReportsEveryCondition(t *testing.T) {
	ref := &domain.Referential{
		Rules: []*domain.RuleState{
			rule("REV-A-001", domain.RuleStatusDraft, "", "", "draft-sem", "draft-gloss"),
			rule("REV-B-002", domain.RuleStatusValidated, "old", "g2", "new", "g2"),
			rule("REV-C-003", domain.RuleStatusValidated, "s3", "oldg", "s3", "newg"),
			rule("REV-D-004", domain.RuleStatusValidated, "s4", "g4", "s4", "g4"),
			rule("REV-E-005", domain.RuleStatusDeprecated, "old", "old", "new", "new"),
		},
		Decisions: []*domain.Decision{
			decision("ADR-0001", domain.DecisionStatusProposed, "", "h", ""),
			decision("ADR-0002", domain.DecisionStatusAccepted, "h", "h", ""),
		},
		InboxItems: []*domain.InboxItem{
			inboxItem("INB-0001", domain.InboxKindQuestion, domain.InboxStatusOpen, true, []string{"REV-C-003"}, domain.AuthorHuman),
			inboxItem("INB-0002", domain.InboxKindQuestion, domain.InboxStatusAnswered, true, []string{"REV-D-004"}, domain.AuthorHuman),
			inboxItem("INB-0003", domain.InboxKindQuestion, domain.InboxStatusOpen, false, []string{"REV-D-004"}, domain.AuthorHuman),
			inboxItem("INB-0004", domain.InboxKindQuestion, domain.InboxStatusResolved, true, []string{"REV-D-004"}, domain.AuthorHuman),
		},
	}
	h := newHarness(t, ref)

	report, err := h.app.Ready(context.Background(), "")
	if err != nil {
		t.Fatalf("ready: %v", err)
	}
	if report.Ready {
		t.Fatalf("expected not ready")
	}
	if len(report.Rules) != 4 || report.Rules[0] != "REV-A-001" || report.Rules[1] != "REV-B-002" || report.Rules[2] != "REV-C-003" || report.Rules[3] != "REV-D-004" {
		t.Fatalf("unexpected scope rules: %v", report.Rules)
	}
	if !hasReason(report.Reasons, "not_validated", "REV-A-001") {
		t.Fatalf("missing not_validated for draft rule: %+v", report.Reasons)
	}
	if !hasReason(report.Reasons, "stale_hash", "REV-B-002") {
		t.Fatalf("missing stale_hash for REV-B-002: %+v", report.Reasons)
	}
	if !hasReason(report.Reasons, "stale_glossary", "REV-C-003") {
		t.Fatalf("missing stale_glossary for REV-C-003: %+v", report.Reasons)
	}
	if hasReason(report.Reasons, "not_validated", "REV-D-004") || hasReason(report.Reasons, "stale_hash", "REV-D-004") {
		t.Fatalf("fresh rule REV-D-004 must not have rule reasons: %+v", report.Reasons)
	}
	if !hasReason(report.Reasons, "decision_open", "ADR-0001") {
		t.Fatalf("missing decision_open for ADR-0001: %+v", report.Reasons)
	}
	if hasReason(report.Reasons, "decision_open", "ADR-0002") {
		t.Fatalf("accepted decision ADR-0002 must not be open: %+v", report.Reasons)
	}
	var blockingIDs []string
	for _, reason := range report.Reasons {
		if reason.Code == "blocking_inbox" {
			blockingIDs = append(blockingIDs, reason.InboxID)
		}
	}
	if len(blockingIDs) != 2 || blockingIDs[0] != "INB-0001" || blockingIDs[1] != "INB-0002" {
		t.Fatalf("blocking reasons = %v, want [INB-0001 INB-0002]", blockingIDs)
	}
	for _, reason := range report.Reasons {
		if reason.Code == "blocking_inbox" && reason.InboxID == "INB-0001" {
			if len(reason.Targets) != 1 || reason.Targets[0] != "REV-C-003" || reason.Message == "" {
				t.Fatalf("unexpected blocking reason: %+v", reason)
			}
		}
	}
}

func TestReadyRuleScopeChecksDependenciesOnly(t *testing.T) {
	ref := &domain.Referential{
		Rules: []*domain.RuleState{
			rule("REV-A-001", domain.RuleStatusValidated, "sa", "ga", "sa", "ga", "REV-B-002"),
			rule("REV-B-002", domain.RuleStatusValidated, "sb", "gb", "sb", "gb"),
			rule("REV-C-003", domain.RuleStatusValidated, "sc", "gc", "sc", "gc", "REV-D-004"),
			rule("REV-D-004", domain.RuleStatusDraft, "sd", "gd", "sd", "gd"),
		},
		Decisions: []*domain.Decision{
			decision("ADR-0001", domain.DecisionStatusProposed, "", "h", ""),
		},
		InboxItems: []*domain.InboxItem{
			inboxItem("INB-0010", domain.InboxKindQuestion, domain.InboxStatusOpen, true, []string{"REV-B-002"}, domain.AuthorHuman),
			inboxItem("INB-0011", domain.InboxKindQuestion, domain.InboxStatusAnswered, true, []string{"REV-D-004"}, domain.AuthorHuman),
			inboxItem("INB-0012", domain.InboxKindQuestion, domain.InboxStatusOpen, true, []string{"ADR-0001"}, domain.AuthorHuman),
		},
	}
	h := newHarness(t, ref)
	ctx := context.Background()

	reportA, err := h.app.Ready(ctx, "REV-A-001")
	if err != nil {
		t.Fatalf("ready A: %v", err)
	}
	if reportA.Scope != "REV-A-001" {
		t.Fatalf("scope = %q, want REV-A-001", reportA.Scope)
	}
	if reportA.Ready {
		t.Fatalf("ready A must fail because blocking item INB-0010 targets dependency REV-B-002")
	}
	if len(reportA.Rules) != 2 || reportA.Rules[0] != "REV-A-001" || reportA.Rules[1] != "REV-B-002" {
		t.Fatalf("scope rules for A = %v", reportA.Rules)
	}
	var inboxIDs []string
	for _, reason := range reportA.Reasons {
		if reason.Code == "blocking_inbox" {
			inboxIDs = append(inboxIDs, reason.InboxID)
		}
	}
	if len(inboxIDs) != 1 || inboxIDs[0] != "INB-0010" {
		t.Fatalf("blocking inbox reasons for A = %v, want [INB-0010]", inboxIDs)
	}
	for _, reason := range reportA.Reasons {
		if reason.Code == "decision_open" {
			t.Fatalf("rule scope must not check decisions: %+v", reportA.Reasons)
		}
	}

	reportC, err := h.app.Ready(ctx, "REV-C-003")
	if err != nil {
		t.Fatalf("ready C: %v", err)
	}
	if reportC.Ready {
		t.Fatalf("ready C must fail because dependency REV-D-004 is draft")
	}
	if len(reportC.Rules) != 2 || reportC.Rules[0] != "REV-C-003" || reportC.Rules[1] != "REV-D-004" {
		t.Fatalf("scope rules for C = %v", reportC.Rules)
	}
	if !hasReason(reportC.Reasons, "not_validated", "REV-D-004") {
		t.Fatalf("missing not_validated for REV-D-004: %+v", reportC.Reasons)
	}
	if hasReason(reportC.Reasons, "blocking_inbox", "") {
		if len(reasonCodes(reportC.Reasons)) == 0 {
			t.Fatal("unreachable")
		}
	}
	blockingC := false
	for _, reason := range reportC.Reasons {
		if reason.Code == "blocking_inbox" && reason.InboxID == "INB-0011" {
			blockingC = true
			if len(reason.Targets) != 1 || reason.Targets[0] != "REV-D-004" {
				t.Fatalf("unexpected blocking targets for C: %+v", reason)
			}
		}
		if reason.Code == "blocking_inbox" && reason.InboxID == "INB-0012" {
			t.Fatalf("decision target must not block rule scope: %+v", reason)
		}
	}
	if !blockingC {
		t.Fatalf("expected blocking item INB-0011 for C: %+v", reportC.Reasons)
	}

	_, err = h.app.Ready(ctx, "REV-NOPE-001")
	requireErrorIs(t, err, domain.ErrUnknownRule)
}

func TestReadyRuleScopeIgnoresUnrelatedBlockingItem(t *testing.T) {
	ref := &domain.Referential{
		Rules: []*domain.RuleState{
			rule("REV-A-001", domain.RuleStatusValidated, "sa", "ga", "sa", "ga"),
		},
		InboxItems: []*domain.InboxItem{
			inboxItem("INB-0001", domain.InboxKindQuestion, domain.InboxStatusOpen, true, []string{"REV-B-002"}, domain.AuthorHuman),
		},
	}
	h := newHarness(t, ref)

	report, err := h.app.Ready(context.Background(), "REV-A-001")
	if err != nil {
		t.Fatalf("ready A: %v", err)
	}
	if !report.Ready || len(report.Reasons) != 0 {
		t.Fatalf("expected ready, got %+v", report)
	}
}
