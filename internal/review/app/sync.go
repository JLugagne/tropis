package app

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/JLugagne/tropis/internal/review/domain"
)

// SyncCheck reports stale validated rules and stale accepted decision records
// without writing any file.
// SyncCheck reports stale documents without writing.
func (a *App) SyncCheck(ctx context.Context) (*domain.SyncReport, error) {
	ref, err := a.loadCached(ctx)
	if err != nil {
		return nil, err
	}
	return &domain.SyncReport{Stale: computeStale(ref)}, nil
}

// Sync reopens stale validated rules as draft and stale accepted decision
// records as proposed. It opens one change_request inbox item for each stale
// document unless an open change_request already targets it.
func (a *App) Sync(ctx context.Context) (*domain.SyncReport, error) {
	ref, err := a.load(ctx)
	if err != nil {
		return nil, err
	}
	stale := computeStale(ref)
	report := &domain.SyncReport{Stale: stale}
	if len(stale) == 0 {
		return report, nil
	}
	maxInbox := maxInboxNumber(ref.InboxItems)
	for _, doc := range stale {
		var reopenedStatus string
		switch doc.Kind {
		case "rule":
			rule := ref.RuleByID(doc.ID)
			if rule == nil {
				continue
			}
			rule.MarkDraft()
			if err := a.port.SaveRuleState(ctx, *rule); err != nil {
				return nil, err
			}
			reopenedStatus = domain.RuleStatusDraft
		case "decision":
			decision := ref.DecisionByID(doc.ID)
			if decision == nil {
				continue
			}
			decision.MarkProposed()
			if err := a.port.SaveDecision(ctx, decision); err != nil {
				return nil, err
			}
			reopenedStatus = domain.DecisionStatusProposed
		default:
			continue
		}
		reopened := doc
		reopened.Status = reopenedStatus
		report.Reopened = append(report.Reopened, reopened)
		if hasOpenChangeRequest(ref, doc.ID) {
			continue
		}
		maxInbox++
		item, err := domain.NewInboxItem(domain.InboxData{
			ID:         fmt.Sprintf("INB-%04d", maxInbox),
			Kind:       domain.InboxKindChangeRequest,
			Targets:    []string{doc.ID},
			Blocking:   false,
			OpenedBy:   domain.AuthorAgent,
			AssignedTo: domain.AuthorHuman,
			Title:      "Reopen " + doc.ID + " for review",
		}, changeRequestText(doc), a.now())
		if err != nil {
			return nil, err
		}
		if err := a.port.SaveInboxItem(ctx, item); err != nil {
			return nil, err
		}
		report.CreatedInbox = append(report.CreatedInbox, item.ID())
	}
	return report, nil
}

func computeStale(ref *domain.Referential) []domain.StaleDocument {
	var stale []domain.StaleDocument
	for _, rule := range ref.Rules {
		if rule.Status != domain.RuleStatusValidated {
			continue
		}
		var reasons []string
		if rule.ValidatedHash != rule.SemanticHash {
			reasons = append(reasons, "semantic")
		}
		if rule.GlossaryHash != rule.CurrentGlossaryHash {
			reasons = append(reasons, "glossary")
		}
		if len(reasons) == 0 {
			continue
		}
		stale = append(stale, domain.StaleDocument{
			ID:                  rule.ID,
			Kind:                "rule",
			Status:              rule.Status,
			Reason:              strings.Join(reasons, ","),
			SemanticHash:        rule.SemanticHash,
			ValidatedHash:       rule.ValidatedHash,
			GlossaryHash:        rule.GlossaryHash,
			CurrentGlossaryHash: rule.CurrentGlossaryHash,
			Path:                ref.Path(rule.ID),
		})
	}
	for _, decision := range ref.Decisions {
		if decision.Status() != domain.DecisionStatusAccepted {
			continue
		}
		if decision.ValidatedHash() == decision.CurrentHash() {
			continue
		}
		stale = append(stale, domain.StaleDocument{
			ID:            decision.ID(),
			Kind:          "decision",
			Status:        decision.Status(),
			Reason:        "semantic",
			SemanticHash:  decision.CurrentHash(),
			ValidatedHash: decision.ValidatedHash(),
			Path:          ref.Path(decision.ID()),
		})
	}
	sort.Slice(stale, func(i, j int) bool {
		if stale[i].ID != stale[j].ID {
			return stale[i].ID < stale[j].ID
		}
		return stale[i].Kind < stale[j].Kind
	})
	return stale
}

func hasOpenChangeRequest(ref *domain.Referential, docID string) bool {
	for _, item := range ref.InboxItems {
		if item.Kind() != domain.InboxKindChangeRequest || item.Status() != domain.InboxStatusOpen {
			continue
		}
		if containsString(item.Targets(), docID) {
			return true
		}
	}
	return false
}

func changeRequestText(doc domain.StaleDocument) string {
	switch doc.Reason {
	case "semantic":
		return "The current semantic hash differs from the recorded hash."
	case "glossary":
		return "The current glossary hash differs from the recorded glossary hash."
	default:
		return "The current semantic and glossary hashes differ from the recorded hashes."
	}
}
