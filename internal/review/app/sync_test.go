package app_test

import (
	"context"
	"testing"

	"github.com/JLugagne/tropis/internal/review/domain"
)

func syncFixture(t *testing.T) (*domain.Referential, *harness) {
	r1 := rule("REV-A-001", domain.RuleStatusValidated, "old1", "g1", "new1", "g1")
	r1.Rev = 2
	r2 := rule("REV-A-002", domain.RuleStatusValidated, "s2", "oldg2", "s2", "newg2")
	r3 := rule("REV-A-003", domain.RuleStatusValidated, "s3", "g3", "s3", "g3")
	r4 := rule("REV-A-004", domain.RuleStatusDraft, "", "", "s4", "g4")
	r5 := rule("REV-A-005", domain.RuleStatusValidated, "old5", "oldg5", "new5", "newg5")
	d1 := decision("ADR-0006", domain.DecisionStatusAccepted, "old", "new", "")
	d1Data := d1.Data()
	d2 := domain.ReconstituteDecision(domain.DecisionData{
		ID: d1Data.ID, Kind: d1Data.Kind, Title: "Fresh", Status: domain.DecisionStatusAccepted,
		Date: d1Data.Date, Rev: 3, ValidatedHash: "same", CurrentHash: "same",
	})
	d3 := decision("ADR-0007", domain.DecisionStatusProposed, "", "hash7", "")
	ref := &domain.Referential{
		Rules:     []*domain.RuleState{r1, r2, r3, r4, r5},
		Decisions: []*domain.Decision{d1, d2, d3},
		InboxItems: []*domain.InboxItem{
			inboxItem("INB-0001", domain.InboxKindChangeRequest, domain.InboxStatusOpen, false, []string{"REV-A-001"}, domain.AuthorHuman),
			inboxItem("INB-0002", domain.InboxKindChangeRequest, domain.InboxStatusResolved, false, []string{"REV-A-002"}, domain.AuthorHuman),
		},
		Paths: map[string]string{
			"REV-A-001": "docs/specs/domains/review/rules/REV-A-001.yaml",
			"REV-A-002": "docs/specs/domains/review/rules/REV-A-002.yaml",
			"REV-A-005": "docs/specs/domains/review/rules/REV-A-005.yaml",
			"ADR-0006":  "docs/specs/decisions/ADR-0006.yaml",
		},
	}
	return ref, newHarness(t, ref)
}

func TestSyncCheckReportsStaleWithoutWriting(t *testing.T) {
	_, h := syncFixture(t)
	ref := h.ref

	report, err := h.app.SyncCheck(context.Background())
	if err != nil {
		t.Fatalf("sync check: %v", err)
	}
	if len(report.Stale) != 4 {
		t.Fatalf("expected 4 stale documents, got %d: %+v", len(report.Stale), report.Stale)
	}
	wantOrder := []string{"ADR-0006", "REV-A-001", "REV-A-002", "REV-A-005"}
	for i, id := range wantOrder {
		if report.Stale[i].ID != id {
			t.Fatalf("stale[%d] = %s, want %s", i, report.Stale[i].ID, id)
		}
	}
	byID := map[string]domain.StaleDocument{}
	for _, doc := range report.Stale {
		byID[doc.ID] = doc
	}
	if byID["REV-A-001"].Reason != "semantic" || byID["REV-A-001"].Kind != "rule" || byID["REV-A-001"].Status != domain.RuleStatusValidated {
		t.Fatalf("unexpected REV-A-001 stale entry: %+v", byID["REV-A-001"])
	}
	if byID["REV-A-001"].Path != "docs/specs/domains/review/rules/REV-A-001.yaml" {
		t.Fatalf("missing path: %+v", byID["REV-A-001"])
	}
	if byID["REV-A-002"].Reason != "glossary" || byID["REV-A-002"].ValidatedHash != "s2" || byID["REV-A-002"].CurrentGlossaryHash != "newg2" {
		t.Fatalf("unexpected REV-A-002 stale entry: %+v", byID["REV-A-002"])
	}
	if byID["REV-A-005"].Reason != "semantic,glossary" {
		t.Fatalf("unexpected REV-A-005 reason: %+v", byID["REV-A-005"])
	}
	if byID["ADR-0006"].Kind != "decision" || byID["ADR-0006"].Reason != "semantic" || byID["ADR-0006"].SemanticHash != "new" {
		t.Fatalf("unexpected ADR-0006 stale entry: %+v", byID["ADR-0006"])
	}
	if len(report.Reopened) != 0 || len(report.CreatedInbox) != 0 {
		t.Fatalf("check mode must not report reopened or created items: %+v", report)
	}
	if len(h.ruleSaves) != 0 || len(h.decisionSaves) != 0 || len(h.inboxSaves) != 0 {
		t.Fatalf("check mode must not write")
	}
	if ref.RuleByID("REV-A-001").Status != domain.RuleStatusValidated {
		t.Fatalf("check mode must not change rule status")
	}
	if ref.DecisionByID("ADR-0006").Status() != domain.DecisionStatusAccepted {
		t.Fatalf("check mode must not change decision status")
	}
}

func TestSyncReopensStaleDocumentsAndCreatesChangeRequests(t *testing.T) {
	_, h := syncFixture(t)
	ctx := context.Background()

	report, err := h.app.Sync(ctx)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(report.Stale) != 4 {
		t.Fatalf("expected 4 stale documents, got %d", len(report.Stale))
	}
	if len(report.Reopened) != 4 {
		t.Fatalf("expected 4 reopened documents, got %d: %+v", len(report.Reopened), report.Reopened)
	}
	for _, doc := range report.Reopened {
		if doc.Kind == "rule" && doc.Status != domain.RuleStatusDraft {
			t.Fatalf("reopened rule %s status = %s, want draft", doc.ID, doc.Status)
		}
		if doc.Kind == "decision" && doc.Status != domain.DecisionStatusProposed {
			t.Fatalf("reopened decision %s status = %s, want proposed", doc.ID, doc.Status)
		}
	}

	if len(h.ruleSaves) != 3 || len(h.decisionSaves) != 1 {
		t.Fatalf("unexpected saves: rules=%d decisions=%d", len(h.ruleSaves), len(h.decisionSaves))
	}
	r1 := h.ref.RuleByID("REV-A-001")
	if r1.Status != domain.RuleStatusDraft || r1.ValidatedHash != "old1" || r1.GlossaryHash != "g1" || r1.Rev != 2 {
		t.Fatalf("sync must keep hashes and rev: %+v", r1)
	}
	r2 := h.ref.RuleByID("REV-A-002")
	if r2.Status != domain.RuleStatusDraft || r2.ValidatedHash != "s2" || r2.GlossaryHash != "oldg2" {
		t.Fatalf("sync must keep hashes: %+v", r2)
	}
	d1 := h.ref.DecisionByID("ADR-0006")
	if d1.Status() != domain.DecisionStatusProposed || d1.ValidatedHash() != "old" || d1.Rev() != 1 {
		t.Fatalf("sync must keep hashes and rev on decision: %+v", d1.Data())
	}

	wantCreated := []string{"INB-0003", "INB-0004", "INB-0005"}
	if len(report.CreatedInbox) != len(wantCreated) {
		t.Fatalf("created inbox = %v, want %v", report.CreatedInbox, wantCreated)
	}
	for i, id := range wantCreated {
		if report.CreatedInbox[i] != id {
			t.Fatalf("created inbox[%d] = %s, want %s", i, report.CreatedInbox[i], id)
		}
	}
	targetsByID := map[string]bool{}
	for _, id := range []string{"INB-0003", "INB-0004", "INB-0005"} {
		item := h.ref.InboxByID(id)
		if item == nil {
			t.Fatalf("created inbox item %s not saved", id)
		}
		if item.Kind() != domain.InboxKindChangeRequest || item.Status() != domain.InboxStatusOpen || item.Blocking() {
			t.Fatalf("unexpected created item %s: %+v", id, item.Data())
		}
		if item.OpenedBy() != domain.AuthorAgent || item.AssignedTo() != domain.AuthorHuman {
			t.Fatalf("unexpected owners on %s: %s/%s", id, item.OpenedBy(), item.AssignedTo())
		}
		if len(item.Targets()) != 1 || len(item.Thread()) == 0 {
			t.Fatalf("unexpected target/thread on %s: %+v", id, item.Data())
		}
		targetsByID[item.Targets()[0]] = true
	}
	for _, docID := range []string{"ADR-0006", "REV-A-002", "REV-A-005"} {
		if !targetsByID[docID] {
			t.Fatalf("missing change_request for %s", docID)
		}
	}
	if targetsByID["REV-A-001"] {
		t.Fatalf("REV-A-001 already has an open change_request; sync created a duplicate")
	}
	countForR1 := 0
	for _, item := range h.ref.InboxItems {
		if item.Kind() == domain.InboxKindChangeRequest && contains(item.Targets(), "REV-A-001") {
			countForR1++
		}
	}
	if countForR1 != 1 {
		t.Fatalf("expected exactly one change_request for REV-A-001, got %d", countForR1)
	}

	second, err := h.app.Sync(ctx)
	if err != nil {
		t.Fatalf("second sync: %v", err)
	}
	if len(second.Stale) != 0 || len(second.Reopened) != 0 || len(second.CreatedInbox) != 0 {
		t.Fatalf("second sync must be a no-op: %+v", second)
	}
	if len(h.ruleSaves) != 3 || len(h.decisionSaves) != 1 || len(h.inboxSaves) != 3 {
		t.Fatalf("second sync must not write: rules=%d decisions=%d inbox=%d", len(h.ruleSaves), len(h.decisionSaves), len(h.inboxSaves))
	}
}

func TestSyncNoStaleMakesNoChange(t *testing.T) {
	ref := &domain.Referential{
		Rules: []*domain.RuleState{
			rule("REV-A-001", domain.RuleStatusValidated, "s", "g", "s", "g"),
		},
		Decisions: []*domain.Decision{
			decision("ADR-0001", domain.DecisionStatusAccepted, "h", "h", ""),
		},
	}
	h := newHarness(t, ref)

	report, err := h.app.Sync(context.Background())
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(report.Stale) != 0 || len(report.Reopened) != 0 || len(report.CreatedInbox) != 0 {
		t.Fatalf("unexpected report: %+v", report)
	}
	if len(h.ruleSaves) != 0 || len(h.decisionSaves) != 0 || len(h.inboxSaves) != 0 {
		t.Fatalf("sync with no stale documents must not write")
	}
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
