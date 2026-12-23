package app

import (
	"context"
	"strings"

	"github.com/JLugagne/tropis/internal/review/domain"
)

// ValidateRule records a human validation of a rule with the current semantic
// and glossary hashes. It refuses a deprecated rule.
// @implements(MDL-VAL-001#10788e10)
func (a *App) ValidateRule(ctx context.Context, id string) (*domain.RuleReview, error) {
	ref, err := a.load(ctx)
	if err != nil {
		return nil, err
	}
	rule := ref.RuleByID(id)
	if rule == nil {
		return nil, unknownRule(id)
	}
	if rule.IsDeprecated() {
		return nil, domain.ErrRuleDeprecated
	}
	if rule.GlossaryError != "" {
		return nil, domain.Wrap(domain.ErrValidation, "UNKNOWN_TERM", rule.GlossaryError)
	}
	rule.Validate(rule.SemanticHash, rule.CurrentGlossaryHash)
	if err := a.port.SaveRuleState(ctx, *rule); err != nil {
		return nil, err
	}
	a.resolveReopenChangeRequests(ctx, ref, rule.ID, domain.ResolutionActionRuleUpdated, "Rule validated.")
	return rule.Review(), nil
}

func (a *App) resolveReopenChangeRequests(ctx context.Context, ref *domain.Referential, docID, action, text string) {
	expectedTitle := "Reopen " + docID + " for review"
	for _, item := range ref.InboxItems {
		if !item.IsOpen() || item.Blocking() || item.Kind() != domain.InboxKindChangeRequest {
			continue
		}
		targets := item.Targets()
		if len(targets) != 1 || targets[0] != docID || item.Title() != expectedTitle {
			continue
		}
		if err := item.Resolve(action, docID, domain.AuthorHuman, a.now(), text, nil); err == nil {
			_ = a.port.SaveInboxItem(ctx, item)
		}
	}
}

// RejectRule reopens a rule for review, removes its validation hashes and
// records the reason as an open human comment.
// @implements(REV-CMT-002#fe8f3381)
func (a *App) RejectRule(ctx context.Context, id, reason string) (*domain.RuleReview, error) {
	if strings.TrimSpace(reason) == "" {
		return nil, domain.ErrReasonRequired
	}
	ref, err := a.load(ctx)
	if err != nil {
		return nil, err
	}
	rule := ref.RuleByID(id)
	if rule == nil {
		return nil, unknownRule(id)
	}
	if rule.IsDeprecated() {
		return nil, domain.ErrRuleDeprecated
	}
	rule.Reject()
	if err := a.port.SaveRuleState(ctx, *rule); err != nil {
		return nil, err
	}
	comment, err := domain.NewComment(nextCommentID(ref), rule.ID, domain.AuthorHuman, reason, a.now())
	if err != nil {
		return nil, err
	}
	if err := a.port.SaveComment(ctx, comment); err != nil {
		return nil, err
	}
	return rule.Review(), nil
}
