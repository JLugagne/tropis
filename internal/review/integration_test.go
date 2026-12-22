package review_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JLugagne/tropis/internal/model"
	modeldomain "github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/review"
	"github.com/JLugagne/tropis/internal/review/domain"
)

var integrationNow = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

type reviewFixture struct {
	root   string
	model  *model.Module
	review *review.Module
}

func newReviewFixture(t *testing.T) *reviewFixture {
	t.Helper()
	root := t.TempDir()

	writeRepoFile(t, root, ".tropis.yaml", "root: docs/specs\n")
	copySchemas(t, root)
	writeRepoFile(t, root, "docs/specs/domains/review/domain.yaml", ""+
		"domain: review\n"+
		"prefix: REV\n"+
		"title: Review\n"+
		"description: Review test domain.\n")
	writeRepoFile(t, root, "docs/specs/domains/review/glossary.yaml", ""+
		"domain: review\n"+
		"terms:\n"+
		"  - term: Review item\n"+
		"    definition: An item under review.\n")
	writeRepoFile(t, root, "docs/specs/domains/review/rules/REV-TST-001.yaml", ""+
		"id: REV-TST-001\n"+
		"domain: review\n"+
		"title: Sample rule\n"+
		"status: draft\n"+
		"rev: 1\n"+
		"statement: The review system keeps sample data.\n"+
		"terms:\n"+
		"  - Review item\n")

	m, err := model.New(model.Deps{
		RepoRoot: root,
		Now:      func() time.Time { return integrationNow },
	})
	if err != nil {
		t.Fatalf("model.New: %v", err)
	}
	r, err := review.New(review.Deps{
		Model:         m.Queries(),
		ModelCommands: m.Commands(),
		Now:           func() time.Time { return integrationNow },
	})
	if err != nil {
		t.Fatalf("review.New: %v", err)
	}
	return &reviewFixture{root: root, model: m, review: r}
}

func copySchemas(t *testing.T, root string) {
	t.Helper()
	srcDir := filepath.Join("..", "..", "docs", "specs", "schema")
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		t.Fatalf("read schema dir %s: %v", srcDir, err)
	}
	dstDir := filepath.Join(root, "docs", "specs", "schema")
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dstDir, err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(srcDir, entry.Name()))
		if err != nil {
			t.Fatalf("read schema %s: %v", entry.Name(), err)
		}
		if err := os.WriteFile(filepath.Join(dstDir, entry.Name()), data, 0o644); err != nil {
			t.Fatalf("write schema %s: %v", entry.Name(), err)
		}
	}
}

func writeRepoFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func hasFinding(findings []modeldomain.Finding, code string, substrs ...string) bool {
	for _, f := range findings {
		if f.Code != code {
			continue
		}
		ok := true
		for _, s := range substrs {
			if !strings.Contains(f.Message, s) && !strings.Contains(f.File, s) && !strings.Contains(f.Field, s) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

// @integration(REV-ADR-001.S1#aab00c05)
func TestIntegrationCreateADRProducesValidProposedFile(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()

	dec, err := f.review.Commands().CreateDecision(ctx, domain.CreateDecisionInput{
		Kind:  "adr",
		Title: "Store review records as YAML",
	})
	if err != nil {
		t.Fatalf("CreateDecision: %v", err)
	}
	if dec.ID() != "ADR-0001" || dec.Kind() != "adr" || dec.Status() != domain.DecisionStatusProposed {
		t.Fatalf("unexpected decision: %+v", dec.Data())
	}
	if dec.Context() == "" || dec.Decision() == "" || dec.Consequences() == "" {
		t.Fatalf("ADR must include context, decision and consequences: %+v", dec.Data())
	}

	raw, err := os.ReadFile(filepath.Join(f.root, "docs", "specs", "decisions", "ADR-0001.yaml"))
	if err != nil {
		t.Fatalf("expected decisions/ADR-0001.yaml on disk: %v", err)
	}
	text := string(raw)
	for _, want := range []string{"id: ADR-0001", "kind: adr", "status: proposed", "context:", "decision:", "consequences:"} {
		if !strings.Contains(text, want) {
			t.Fatalf("ADR-0001.yaml missing %q:\n%s", want, text)
		}
	}

	// Add alternatives and verify the ADR passes schema check.
	writeRepoFile(t, f.root, "docs/specs/decisions/ADR-0001.yaml", text+
		"alternatives:\n"+
		"  - option: Database table\n"+
		"    reason: Harder to review in pull requests.\n")
	report, err := f.model.Queries().Check(ctx)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if !report.OK {
		t.Fatalf("expected clean check, got findings: %+v", report.Findings)
	}
}

// @integration(REV-ADR-001.S3#4302d463)
func TestIntegrationSyncReopensModifiedAcceptedDecision(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()

	dec, err := f.review.Commands().CreateDecision(ctx, domain.CreateDecisionInput{
		Kind:  "adr",
		Title: "Use YAML for specs",
	})
	if err != nil {
		t.Fatalf("CreateDecision: %v", err)
	}
	accepted, err := f.review.Commands().AcceptDecision(ctx, dec.ID())
	if err != nil {
		t.Fatalf("AcceptDecision: %v", err)
	}
	oldHash := accepted.ValidatedHash()
	if accepted.Status() != domain.DecisionStatusAccepted || oldHash == "" {
		t.Fatalf("expected accepted ADR with hash, got %+v", accepted.Data())
	}

	// Simulate an external edit to the decision section.
	rel := "docs/specs/decisions/ADR-0001.yaml"
	raw, err := os.ReadFile(filepath.Join(f.root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read ADR: %v", err)
	}
	edited := strings.Replace(string(raw), "decision: "+accepted.Decision(), "decision: Store specs as structured YAML files.", 1)
	if edited == string(raw) {
		edited = string(raw) + "\n"
		t.Fatalf("failed to edit decision field in:\n%s", string(raw))
	}
	writeRepoFile(t, f.root, rel, edited)

	syncReport, err := f.review.Commands().Sync(ctx)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if len(syncReport.Reopened) != 1 || syncReport.Reopened[0].ID != "ADR-0001" || syncReport.Reopened[0].Status != domain.DecisionStatusProposed {
		t.Fatalf("expected ADR-0001 reopened as proposed, got %+v", syncReport.Reopened)
	}
	if syncReport.Reopened[0].SemanticHash == oldHash {
		t.Fatalf("expected semantic hash to change from %s", oldHash)
	}
	if len(syncReport.CreatedInbox) != 1 {
		t.Fatalf("expected 1 created change_request inbox item, got %v", syncReport.CreatedInbox)
	}

	reloaded, err := f.review.Queries().GetDecision(ctx, "ADR-0001")
	if err != nil {
		t.Fatalf("GetDecision: %v", err)
	}
	if reloaded.Status() != domain.DecisionStatusProposed || reloaded.CurrentHash() == reloaded.ValidatedHash() {
		t.Fatalf("unexpected reloaded decision: %+v", reloaded.Data())
	}
	item, err := f.review.Queries().GetInbox(ctx, syncReport.CreatedInbox[0])
	if err != nil {
		t.Fatalf("GetInbox: %v", err)
	}
	if item.Kind() != domain.InboxKindChangeRequest || item.Status() != domain.InboxStatusOpen || len(item.Targets()) != 1 || item.Targets()[0] != "ADR-0001" {
		t.Fatalf("unexpected change_request inbox item: %+v", item.Data())
	}
}

// @integration(REV-ADR-001.E1#c544a08e)
func TestIntegrationCheckRejectsDecisionPrefixMismatch(t *testing.T) {
	f := newReviewFixture(t)
	writeRepoFile(t, f.root, "docs/specs/decisions/ADR-0001.yaml", ""+
		"id: ADR-0001\n"+
		"kind: tdr\n"+
		"title: Mismatched prefix\n"+
		"status: proposed\n"+
		"rev: 1\n"+
		"context: Some context.\n"+
		"decision: Some decision.\n"+
		"consequences: Some consequences.\n")

	report, err := f.model.Queries().Check(context.Background())
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if report.OK {
		t.Fatalf("expected check failure for decision prefix mismatch")
	}
	if !hasFinding(report.Findings, "PREFIX_MISMATCH", "ADR-0001", "tdr") {
		t.Fatalf("expected PREFIX_MISMATCH naming ADR-0001 and tdr, got %+v", report.Findings)
	}
}

// @integration(REV-ADR-001.E2#4ac3aef2)
func TestIntegrationCheckRejectsDecisionMissingRequiredSections(t *testing.T) {
	cases := []struct {
		name string
		yaml string
	}{
		{
			name: "missing context",
			yaml: "id: ADR-0001\nkind: adr\ntitle: T\nstatus: proposed\ndecision: D.\nconsequences: C.\n",
		},
		{
			name: "missing decision",
			yaml: "id: ADR-0001\nkind: adr\ntitle: T\nstatus: proposed\ncontext: X.\nconsequences: C.\n",
		},
		{
			name: "missing consequences",
			yaml: "id: ADR-0001\nkind: adr\ntitle: T\nstatus: proposed\ncontext: X.\ndecision: D.\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newReviewFixture(t)
			writeRepoFile(t, f.root, "docs/specs/decisions/ADR-0001.yaml", tc.yaml)
			report, err := f.model.Queries().Check(context.Background())
			if err != nil {
				t.Fatalf("check: %v", err)
			}
			if report.OK {
				t.Fatalf("expected schema failure for %s", tc.name)
			}
			if !hasFinding(report.Findings, "SCHEMA", "ADR-0001.yaml") {
				t.Fatalf("expected SCHEMA finding on ADR-0001.yaml, got %+v", report.Findings)
			}
		})
	}
}

// @integration(REV-ADR-002.E2#2769f3bb)
func TestIntegrationCheckRejectsUnknownSupersedesTarget(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	writeRepoFile(t, f.root, "docs/specs/decisions/ADR-0002.yaml", ""+
		"id: ADR-0002\n"+
		"kind: adr\n"+
		"title: Supersedes missing record\n"+
		"status: proposed\n"+
		"rev: 1\n"+
		"context: Context.\n"+
		"decision: Decision.\n"+
		"consequences: Consequences.\n"+
		"supersedes: ADR-9999\n")

	report, err := f.model.Queries().Check(ctx)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if report.OK {
		t.Fatalf("expected check failure for unknown supersedes target")
	}
	if !hasFinding(report.Findings, "UNKNOWN_SUPERSEDES", "ADR-0002", "ADR-9999") {
		t.Fatalf("expected UNKNOWN_SUPERSEDES naming ADR-0002 and ADR-9999, got %+v", report.Findings)
	}

	if _, err := f.review.Commands().AcceptDecision(ctx, "ADR-0002"); !errors.Is(err, domain.ErrInvalidReference) {
		t.Fatalf("expected ErrInvalidReference on AcceptDecision, got %v", err)
	}
}

// @integration(REV-CMT-001.E1#30daf767)
func TestIntegrationCheckRejectsCommentWithUnresolvedTarget(t *testing.T) {
	f := newReviewFixture(t)
	writeRepoFile(t, f.root, "docs/specs/comments/CMT-0001.yaml", ""+
		"id: CMT-0001\n"+
		"target: REV-NOPE-999\n"+
		"author: human\n"+
		"at: \"2026-12-22T12:00:00Z\"\n"+
		"text: Missing rule target.\n"+
		"status: open\n")
	writeRepoFile(t, f.root, "docs/specs/comments/CMT-0002.yaml", ""+
		"id: CMT-0002\n"+
		"target: file:docs/specs/decisions/ADR-9999.yaml\n"+
		"author: agent\n"+
		"at: \"2026-12-22T12:00:00Z\"\n"+
		"text: Missing file target.\n"+
		"status: open\n")

	report, err := f.model.Queries().Check(context.Background())
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if report.OK {
		t.Fatalf("expected check failure for unresolved comment targets")
	}
	if !hasFinding(report.Findings, "UNKNOWN_TARGET", "CMT-0001", "REV-NOPE-999") {
		t.Fatalf("expected UNKNOWN_TARGET for CMT-0001 -> REV-NOPE-999, got %+v", report.Findings)
	}
	if !hasFinding(report.Findings, "UNKNOWN_TARGET", "CMT-0002", "docs/specs/decisions/ADR-9999.yaml") {
		t.Fatalf("expected UNKNOWN_TARGET for CMT-0002 -> missing file, got %+v", report.Findings)
	}
}

// @integration(REV-CMT-001.E2#57067cfb)
func TestIntegrationCheckRejectsCommentSchemaViolations(t *testing.T) {
	cases := []struct {
		name string
		yaml string
	}{
		{
			name: "empty text",
			yaml: "id: CMT-0001\ntarget: REV-TST-001\nauthor: human\nat: \"2026-12-22T12:00:00Z\"\ntext: \"\"\nstatus: open\n",
		},
		{
			name: "bad author",
			yaml: "id: CMT-0001\ntarget: REV-TST-001\nauthor: robot\nat: \"2026-12-22T12:00:00Z\"\ntext: Hello.\nstatus: open\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newReviewFixture(t)
			writeRepoFile(t, f.root, "docs/specs/comments/CMT-0001.yaml", tc.yaml)
			report, err := f.model.Queries().Check(context.Background())
			if err != nil {
				t.Fatalf("check: %v", err)
			}
			if report.OK {
				t.Fatalf("expected schema failure for %s", tc.name)
			}
			if !hasFinding(report.Findings, "SCHEMA", "CMT-0001.yaml") {
				t.Fatalf("expected SCHEMA finding on CMT-0001.yaml, got %+v", report.Findings)
			}
		})
	}
}

// @integration(REV-INB-001.S2#a6d33c12)
func TestIntegrationSuspectLinkCheckAndInboxItem(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()

	writeRepoFile(t, f.root, "docs/specs/domains/review/rules/REV-TST-001.yaml", ""+
		"id: REV-TST-001\n"+
		"domain: review\n"+
		"title: Sample rule\n"+
		"status: draft\n"+
		"rev: 1\n"+
		"statement: The review system keeps sample data.\n"+
		"terms:\n"+
		"  - Review item\n"+
		"links:\n"+
		"  - type: depends_on\n"+
		"    target: REV-OLD-999\n")

	report, err := f.model.Queries().Check(ctx)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if report.OK {
		t.Fatalf("expected check failure for link to removed rule")
	}
	if !hasFinding(report.Findings, "SUSPECT_LINK", "REV-TST-001", "REV-OLD-999") {
		t.Fatalf("expected SUSPECT_LINK naming REV-TST-001 and REV-OLD-999, got %+v", report.Findings)
	}

	item, err := f.review.Commands().OpenInbox(ctx, domain.OpenInboxInput{
		Kind:       domain.InboxKindSuspectLink,
		Targets:    []string{"REV-TST-001"},
		Blocking:   false,
		OpenedBy:   domain.AuthorAgent,
		AssignedTo: domain.AuthorHuman,
		Title:      "REV-TST-001 links to absent target REV-OLD-999",
		Text:       "Link depends_on from REV-TST-001 targets removed rule REV-OLD-999.",
	})
	if err != nil {
		t.Fatalf("OpenInbox suspect_link: %v", err)
	}
	if item.Kind() != domain.InboxKindSuspectLink || item.Status() != domain.InboxStatusOpen {
		t.Fatalf("unexpected suspect_link inbox item: %+v", item.Data())
	}
	if !strings.Contains(item.Title(), "REV-TST-001") || !strings.Contains(item.Title(), "REV-OLD-999") {
		t.Fatalf("suspect_link item must name source rule and absent target: %+v", item.Data())
	}
}

// @integration(REV-INB-001.S3#f4f5ef52)
func TestIntegrationCheckAcceptsStructuredInboxItemWithoutThread(t *testing.T) {
	f := newReviewFixture(t)
	writeRepoFile(t, f.root, "docs/specs/inbox/INB-0001.yaml", ""+
		"id: INB-0001\n"+
		"kind: question\n"+
		"target:\n"+
		"  - REV-TST-001\n"+
		"status: open\n"+
		"blocking: true\n"+
		"opened_by: agent\n"+
		"assigned_to: human\n"+
		"severity: high\n"+
		"title: Clarify review item retention\n"+
		"evidence:\n"+
		"  - REV-TST-001 statement has no retention window.\n"+
		"options:\n"+
		"  - id: A\n"+
		"    text: Keep indefinitely.\n"+
		"    recommended: true\n"+
		"  - id: B\n"+
		"    text: Archive after 90 days.\n"+
		"    consequence: Needs archive policy.\n"+
		"decision: null\n")

	report, err := f.model.Queries().Check(context.Background())
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if !report.OK {
		t.Fatalf("expected valid inbox item without thread, got findings: %+v", report.Findings)
	}
}

// @integration(REV-INB-001.S4#5cee84f9)
func TestIntegrationCheckRejectsInboxOptionWithoutText(t *testing.T) {
	f := newReviewFixture(t)
	writeRepoFile(t, f.root, "docs/specs/inbox/INB-0001.yaml", ""+
		"id: INB-0001\n"+
		"kind: question\n"+
		"target:\n"+
		"  - REV-TST-001\n"+
		"status: open\n"+
		"blocking: false\n"+
		"opened_by: agent\n"+
		"assigned_to: human\n"+
		"title: Option missing text\n"+
		"options:\n"+
		"  - id: A\n")

	report, err := f.model.Queries().Check(context.Background())
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if report.OK {
		t.Fatalf("expected schema failure for option without text")
	}
	if !hasFinding(report.Findings, "SCHEMA", "INB-0001.yaml") {
		t.Fatalf("expected SCHEMA finding on INB-0001.yaml, got %+v", report.Findings)
	}
}

// @integration(REV-INB-001.E1#3eda7c0d)
func TestIntegrationCheckRejectsInboxSchemaViolations(t *testing.T) {
	cases := []struct {
		name string
		yaml string
	}{
		{
			name: "missing title",
			yaml: "id: INB-0001\nkind: question\ntarget: [REV-TST-001]\nstatus: open\nblocking: false\nopened_by: agent\nassigned_to: human\n",
		},
		{
			name: "bad kind",
			yaml: "id: INB-0001\nkind: bogus\ntarget: [REV-TST-001]\nstatus: open\nblocking: false\nopened_by: agent\nassigned_to: human\ntitle: T\n",
		},
		{
			name: "bad author",
			yaml: "id: INB-0001\nkind: question\ntarget: [REV-TST-001]\nstatus: open\nblocking: false\nopened_by: robot\nassigned_to: human\ntitle: T\n",
		},
		{
			name: "bad severity",
			yaml: "id: INB-0001\nkind: question\ntarget: [REV-TST-001]\nstatus: open\nblocking: false\nopened_by: agent\nassigned_to: human\nseverity: urgent\ntitle: T\n",
		},
		{
			name: "bad option",
			yaml: "id: INB-0001\nkind: question\ntarget: [REV-TST-001]\nstatus: open\nblocking: false\nopened_by: agent\nassigned_to: human\ntitle: T\noptions:\n  - id: bad-lower\n    text: x\n",
		},
		{
			name: "empty decision string",
			yaml: "id: INB-0001\nkind: question\ntarget: [REV-TST-001]\nstatus: open\nblocking: false\nopened_by: agent\nassigned_to: human\ntitle: T\ndecision: \"\"\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newReviewFixture(t)
			writeRepoFile(t, f.root, "docs/specs/inbox/INB-0001.yaml", tc.yaml)
			report, err := f.model.Queries().Check(context.Background())
			if err != nil {
				t.Fatalf("check: %v", err)
			}
			if report.OK {
				t.Fatalf("expected schema failure for %s", tc.name)
			}
			if !hasFinding(report.Findings, "SCHEMA", "INB-0001.yaml") {
				t.Fatalf("expected SCHEMA finding on INB-0001.yaml for %s, got %+v", tc.name, report.Findings)
			}
		})
	}
}

// @integration(REV-INB-001.E2#9ecdfd37)
func TestIntegrationCheckRejectsInboxUnknownTarget(t *testing.T) {
	f := newReviewFixture(t)
	writeRepoFile(t, f.root, "docs/specs/inbox/INB-0001.yaml", ""+
		"id: INB-0001\n"+
		"kind: question\n"+
		"target:\n"+
		"  - REV-NOPE-999\n"+
		"status: open\n"+
		"blocking: false\n"+
		"opened_by: agent\n"+
		"assigned_to: human\n"+
		"title: Unknown target\n")

	report, err := f.model.Queries().Check(context.Background())
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if report.OK {
		t.Fatalf("expected check failure for unknown inbox target")
	}
	if !hasFinding(report.Findings, "UNKNOWN_TARGET", "INB-0001", "REV-NOPE-999") {
		t.Fatalf("expected UNKNOWN_TARGET naming INB-0001 and REV-NOPE-999, got %+v", report.Findings)
	}
}

// @integration(REV-INB-004.E1#d258cbb1)
func TestIntegrationCheckRejectsResolvedInboxWithoutResolution(t *testing.T) {
	f := newReviewFixture(t)
	writeRepoFile(t, f.root, "docs/specs/inbox/INB-0001.yaml", ""+
		"id: INB-0001\n"+
		"kind: question\n"+
		"target:\n"+
		"  - REV-TST-001\n"+
		"status: resolved\n"+
		"blocking: false\n"+
		"opened_by: agent\n"+
		"assigned_to: human\n"+
		"title: Resolved without resolution\n")

	report, err := f.model.Queries().Check(context.Background())
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if report.OK {
		t.Fatalf("expected check failure for resolved inbox item without resolution")
	}
	if !hasFinding(report.Findings, "MISSING_RESOLUTION", "INB-0001") {
		t.Fatalf("expected MISSING_RESOLUTION naming INB-0001, got %+v", report.Findings)
	}
}
