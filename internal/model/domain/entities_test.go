package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/JLugagne/tropis/internal/model/domain"
)

func TestInboxLifecycle(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	item, err := domain.NewInboxItem(domain.InboxData{
		ID: "INB-0001", Kind: domain.InboxQuestion, Targets: []string{"MDL-ID-001"},
		Blocking: true, OpenedBy: domain.AuthorAgent, AssignedTo: domain.AuthorHuman,
		Title: "Question",
	}, "Initial question.", now)
	if err != nil {
		t.Fatal(err)
	}
	if item.Status() != domain.InboxOpen || len(item.Thread()) != 1 {
		t.Fatalf("unexpected new item: %+v", item.Data())
	}
	decision := "Use option A."
	if err := item.Reply(domain.AuthorHuman, now.Add(time.Minute), "Use option A.", &decision); err != nil {
		t.Fatal(err)
	}
	if item.Status() != domain.InboxAnswered || item.Decision() == nil || *item.Decision() != decision {
		t.Fatalf("unexpected answered item: %+v", item.Data())
	}
	if err := item.Resolve("rule_updated", "MDL-ID-001", domain.AuthorHuman, now.Add(2*time.Minute), "Applied.", nil); err != nil {
		t.Fatal(err)
	}
	if item.Status() != domain.InboxResolved || item.Resolution() == nil || item.Resolution().Action != "rule_updated" {
		t.Fatalf("unexpected resolved item: %+v", item.Data())
	}
	if err := item.Reply(domain.AuthorHuman, now.Add(3*time.Minute), "Late reply.", nil); !errors.Is(err, domain.ErrClosedItem) {
		t.Fatalf("reply on closed item = %v, want ErrClosedItem", err)
	}
	if len(item.Thread()) != 3 {
		t.Fatalf("thread is not append-only: %d entries", len(item.Thread()))
	}
}

func TestInboxResolveRequiresActionAndRef(t *testing.T) {
	now := time.Unix(0, 0)
	item, err := domain.NewInboxItem(domain.InboxData{
		ID: "INB-0002", Kind: domain.InboxQuestion, Targets: []string{"MDL-ID-001"},
		OpenedBy: domain.AuthorAgent, AssignedTo: domain.AuthorHuman, Title: "Q",
	}, "", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := item.Resolve("", "", domain.AuthorHuman, now, "", nil); !errors.Is(err, domain.ErrInvalidAction) {
		t.Fatalf("empty action error = %v", err)
	}
	if err := item.Resolve("rule_updated", "", domain.AuthorHuman, now, "", nil); err == nil {
		t.Fatal("expected missing ref to fail")
	}
	if item.Status() != domain.InboxOpen {
		t.Fatalf("failed resolve changed status to %s", item.Status())
	}
	if err := item.Wontfix(domain.AuthorHuman, now, "Not applicable."); err != nil {
		t.Fatal(err)
	}
	if item.Status() != domain.InboxWontfix {
		t.Fatalf("status = %s, want wontfix", item.Status())
	}
}

func TestCommentLifecycle(t *testing.T) {
	now := time.Unix(0, 0)
	c, err := domain.NewComment("CMT-0001", "MDL-ID-001", domain.AuthorHuman, "Text.", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Reply(domain.AuthorAgent, now, "Reply."); err != nil {
		t.Fatal(err)
	}
	if err := c.Resolve(domain.AuthorHuman, now, "Done."); err != nil {
		t.Fatal(err)
	}
	if c.Status() != domain.CommentResolved || len(c.Replies()) != 2 {
		t.Fatalf("unexpected comment: %+v", c.Data())
	}
	if err := c.Reply(domain.AuthorHuman, now, "More."); !errors.Is(err, domain.ErrCommentResolved) {
		t.Fatalf("reply on resolved comment = %v", err)
	}
}

func TestDecisionAcceptAndRev(t *testing.T) {
	now := time.Unix(0, 0)
	d, err := domain.NewDecision("ADR-0001", "adr", "Title", "2026-01-02", now)
	if err != nil {
		t.Fatal(err)
	}
	if d.Status() != domain.DecisionProposed || d.Rev() != 1 {
		t.Fatalf("unexpected new decision: %+v", d.Data())
	}
	d.Accept("aaaaaaaa")
	if d.Status() != domain.DecisionAccepted || d.Rev() != 2 || d.ValidatedHash() != "aaaaaaaa" {
		t.Fatalf("unexpected accepted decision: %+v", d.Data())
	}
	d.Accept("aaaaaaaa")
	if d.Rev() != 2 {
		t.Fatalf("unchanged accept changed rev to %d", d.Rev())
	}
	d.Reject()
	if d.Status() != domain.DecisionRejected || d.ValidatedHash() != "" {
		t.Fatalf("unexpected rejected decision: %+v", d.Data())
	}
}

func TestIngressAuthorizationSubset(t *testing.T) {
	now := time.Unix(0, 0)
	_, err := domain.NewIngress(domain.IngressData{
		ID: "MDL-IN-001", Kind: "http", Operation: "GET /x", Actor: "human",
		Rules: []string{"MDL-ID-001"}, Authorization: []string{"MDL-ID-002"},
	}, now)
	if err == nil {
		t.Fatal("expected authorization outside rules to fail")
	}
	in, err := domain.NewIngress(domain.IngressData{
		ID: "MDL-IN-001", Kind: "http", Operation: "GET /x", Actor: "human",
		Rules: []string{"MDL-ID-001", "MDL-ID-002"}, Authorization: []string{"MDL-ID-002"},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if in.Kind() != "http" || len(in.Rules()) != 2 {
		t.Fatalf("unexpected ingress: %+v", in.Data())
	}
}

func TestParseConfigValueDefaultsAndExplicitEmptyExclude(t *testing.T) {
	// Omitting defaults.rule_implementation must default to true.
	cfg, err := domain.ParseConfigValue(map[string]any{
		"root": "docs/specs",
	})
	if err != nil {
		t.Fatalf("ParseConfigValue minimal: %v", err)
	}
	if !cfg.Defaults.RuleImplementation {
		t.Fatalf("RuleImplementation = false when omitted, want true")
	}
	if len(cfg.Scan.Exclude) == 0 {
		t.Fatalf("omitted scan.exclude should receive default excludes")
	}

	// Explicit false and explicit empty scan.exclude must be preserved.
	cfg2, err := domain.ParseConfigValue(map[string]any{
		"root": "docs/specs",
		"defaults": map[string]any{
			"rule_implementation": false,
		},
		"scan": map[string]any{
			"exclude": []any{},
		},
	})
	if err != nil {
		t.Fatalf("ParseConfigValue explicit: %v", err)
	}
	if cfg2.Defaults.RuleImplementation {
		t.Fatalf("RuleImplementation = true, want explicit false")
	}
	if cfg2.Scan.Exclude == nil || len(cfg2.Scan.Exclude) != 0 {
		t.Fatalf("explicit empty scan.exclude = %#v, want empty non-nil slice", cfg2.Scan.Exclude)
	}
}
