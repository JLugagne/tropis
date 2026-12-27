package app_test

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JLugagne/tropis/internal/review/app"
	"github.com/JLugagne/tropis/internal/review/domain"
	"github.com/JLugagne/tropis/internal/review/domain/modelport/modelporttest"
)

var fixedNow = time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)

type harness struct {
	ref           *domain.Referential
	port          *modelporttest.MockModelPort
	app           *app.App
	files         map[string]bool
	ruleSaves     []domain.RuleState
	decisionSaves []domain.DecisionData
	inboxSaves    []domain.InboxData
	commentSaves  []domain.CommentData
}

func newHarness(t *testing.T, ref *domain.Referential, files ...string) *harness {
	t.Helper()
	if ref == nil {
		ref = &domain.Referential{}
	}
	if ref.Paths == nil {
		ref.Paths = map[string]string{}
	}
	h := &harness{ref: ref, files: map[string]bool{}}
	for _, file := range files {
		h.files[file] = true
	}
	h.port = &modelporttest.MockModelPort{
		LoadFn: func(ctx context.Context) (*domain.Referential, error) {
			return h.ref, nil
		},
		CheckErrorsFn: func(ctx context.Context) ([]domain.CheckError, error) {
			return nil, nil
		},
		SaveRuleStateFn: func(ctx context.Context, state domain.RuleState) error {
			h.ruleSaves = append(h.ruleSaves, state)
			for i, rule := range h.ref.Rules {
				if rule.ID == state.ID {
					saved := state
					saved.DependsOn = append([]string(nil), state.DependsOn...)
					h.ref.Rules[i] = &saved
					return nil
				}
			}
			return domain.ErrUnknownRule
		},
		SaveDecisionFn: func(ctx context.Context, d *domain.Decision) error {
			h.decisionSaves = append(h.decisionSaves, d.Data())
			for i, existing := range h.ref.Decisions {
				if existing.ID() == d.ID() {
					h.ref.Decisions[i] = d
					return nil
				}
			}
			h.ref.Decisions = append(h.ref.Decisions, d)
			return nil
		},
		SaveInboxItemFn: func(ctx context.Context, it *domain.InboxItem) error {
			h.inboxSaves = append(h.inboxSaves, it.Data())
			for i, existing := range h.ref.InboxItems {
				if existing.ID() == it.ID() {
					h.ref.InboxItems[i] = it
					return nil
				}
			}
			h.ref.InboxItems = append(h.ref.InboxItems, it)
			return nil
		},
		SaveCommentFn: func(ctx context.Context, c *domain.Comment) error {
			h.commentSaves = append(h.commentSaves, c.Data())
			for i, existing := range h.ref.Comments {
				if existing.ID() == c.ID() {
					h.ref.Comments[i] = c
					return nil
				}
			}
			h.ref.Comments = append(h.ref.Comments, c)
			return nil
		},
		CreateDecisionFn: func(ctx context.Context, kind, title string) (*domain.Decision, error) {
			prefix := "ADR-"
			if kind == "tdr" {
				prefix = "TDR-"
			}
			max := 0
			for _, d := range h.ref.Decisions {
				id := d.ID()
				if after, ok := strings.CutPrefix(id, prefix); ok {
					if n, err := strconv.Atoi(after); err == nil && n > max {
						max = n
					}
				}
			}
			id := fmt.Sprintf("%s%04d", prefix, max+1)
			dec := domain.ReconstituteDecision(domain.DecisionData{
				ID:           id,
				Kind:         kind,
				Title:        title,
				Status:       domain.DecisionStatusProposed,
				Date:         fixedNow.Format("2006-01-02"),
				Rev:          1,
				Context:      "To be written.",
				Decision:     "To be written.",
				Consequences: "To be written.",
				CurrentHash:  "current-" + id,
			})
			h.ref.Decisions = append(h.ref.Decisions, dec)
			return dec, nil
		},
		FileExistsFn: func(ctx context.Context, relPath string) (bool, error) {
			return h.files[relPath], nil
		},
	}
	h.app = app.New(app.Deps{Port: h.port, Now: func() time.Time { return fixedNow }})
	return h
}

func rule(id, status, validatedHash, glossaryHash, semanticHash, currentGlossary string, dependsOn ...string) *domain.RuleState {
	return &domain.RuleState{
		ID:                  id,
		Domain:              "review",
		Title:               "Rule " + id,
		Status:              status,
		Rev:                 1,
		ValidatedHash:       validatedHash,
		GlossaryHash:        glossaryHash,
		SemanticHash:        semanticHash,
		CurrentGlossaryHash: currentGlossary,
		Traceable:           true,
		DependsOn:           dependsOn,
	}
}

func decision(id, status, validatedHash, currentHash, supersedes string) *domain.Decision {
	kind := "adr"
	if strings.HasPrefix(id, "TDR-") {
		kind = "tdr"
	}
	return domain.ReconstituteDecision(domain.DecisionData{
		ID:            id,
		Kind:          kind,
		Title:         "Decision " + id,
		Status:        status,
		Date:          "2026-12-21",
		Rev:           1,
		ValidatedHash: validatedHash,
		Context:       "Context",
		Decision:      "Decision",
		Consequences:  "Consequences",
		Supersedes:    supersedes,
		CurrentHash:   currentHash,
	})
}

func inboxItem(id, kind, status string, blocking bool, targets []string, assignedTo string) *domain.InboxItem {
	return domain.ReconstituteInboxItem(domain.InboxData{
		ID:         id,
		Kind:       kind,
		Targets:    targets,
		Status:     status,
		Blocking:   blocking,
		OpenedBy:   domain.AuthorAgent,
		AssignedTo: assignedTo,
		Title:      "Item " + id,
		Thread: []domain.ThreadEntry{
			{By: domain.AuthorAgent, At: fixedNow.Add(-time.Hour), Text: "opened"},
		},
	})
}

func commentItem(id, target, status string, replies ...domain.Reply) *domain.Comment {
	return domain.ReconstituteComment(domain.CommentData{
		ID:      id,
		Target:  target,
		Author:  domain.AuthorHuman,
		At:      fixedNow.Add(-time.Hour),
		Text:    "Comment " + id,
		Status:  status,
		Replies: replies,
	})
}

//go:fix inline
func ptrBool(v bool) *bool { return new(v) }

//go:fix inline
func ptrString(v string) *string { return new(v) }

func requireErrorIs(t *testing.T, err error, target error) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %v, got nil", target)
	}
	if !errors.Is(err, target) {
		t.Fatalf("expected error %v, got %v", target, err)
	}
}
