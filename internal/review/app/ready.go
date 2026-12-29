package app

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/JLugagne/tropis/internal/pkg/reqcache"
	"github.com/JLugagne/tropis/internal/review/domain"
)

// Ready reports whether the named rule and its dependencies, or the whole
// repository when id is empty, are clear for implementation.
// @implements(REV-INB-002#3803a3e2)
func (a *App) Ready(ctx context.Context, id string) (*domain.ReadyReport, error) {
	ctx = reqcache.WithCache(ctx)
	ref, err := a.loadCached(ctx)
	if err != nil {
		return nil, err
	}
	report := &domain.ReadyReport{Ready: true}
	var scopeIDs []string
	if id != "" {
		if ref.RuleByID(id) == nil {
			return nil, unknownRule(id)
		}
		report.Scope = id
		scopeIDs = ref.DependsOnClosure(id)
	} else {
		report.Scope = "repository"
		for _, rule := range ref.Rules {
			if rule.Status == domain.RuleStatusDeprecated || rule.Status == domain.RuleStatusExtracted {
				continue
			}
			scopeIDs = append(scopeIDs, rule.ID)
		}
		sort.Strings(scopeIDs)
	}
	scopeSet := make(map[string]bool, len(scopeIDs))
	for _, ruleID := range scopeIDs {
		scopeSet[ruleID] = true
	}
	report.Rules = append([]string(nil), scopeIDs...)

	var reasons []domain.ReadyReason
	checkErrs, err := a.port.CheckErrors(ctx)
	if err != nil {
		return nil, err
	}
	for _, ce := range checkErrs {
		msg := ce.Message
		if ce.File != "" {
			if ce.Field != "" {
				msg = fmt.Sprintf("%s (%s): %s", ce.File, ce.Field, ce.Message)
			} else {
				msg = fmt.Sprintf("%s: %s", ce.File, ce.Message)
			}
		}
		if ce.Code != "" {
			msg = fmt.Sprintf("[%s] %s", ce.Code, msg)
		}
		reasons = append(reasons, domain.ReadyReason{
			Code:    "check_failed",
			Message: msg,
		})
	}

	for _, ruleID := range scopeIDs {
		rule := ref.RuleByID(ruleID)
		if rule == nil {
			reasons = append(reasons, domain.ReadyReason{
				Code:     "missing_rule",
				Document: ruleID,
				Message:  fmt.Sprintf("rule %s does not exist", ruleID),
			})
			continue
		}
		if rule.Status != domain.RuleStatusValidated {
			reasons = append(reasons, domain.ReadyReason{
				Code:     "not_validated",
				Document: ruleID,
				Message:  fmt.Sprintf("rule %s has status %s", ruleID, rule.Status),
			})
		}
		if rule.ValidatedHash != rule.SemanticHash {
			reasons = append(reasons, domain.ReadyReason{
				Code:     "stale_hash",
				Document: ruleID,
				Message:  fmt.Sprintf("rule %s has validated_hash %q but the current semantic hash is %q", ruleID, rule.ValidatedHash, rule.SemanticHash),
			})
		}
		if rule.GlossaryHash != rule.CurrentGlossaryHash {
			reasons = append(reasons, domain.ReadyReason{
				Code:     "stale_glossary",
				Document: ruleID,
				Message:  fmt.Sprintf("rule %s has glossary_hash %q but the current glossary hash is %q", ruleID, rule.GlossaryHash, rule.CurrentGlossaryHash),
			})
		}
	}

	items := append([]*domain.InboxItem(nil), ref.InboxItems...)
	sort.Slice(items, func(i, j int) bool { return items[i].ID() < items[j].ID() })
	for _, item := range items {
		if !item.IsBlockingOpen() {
			continue
		}
		if id != "" && !targetsIntersect(item.Targets(), scopeSet) {
			continue
		}
		targets := item.Targets()
		reasons = append(reasons, domain.ReadyReason{
			Code:    "blocking_inbox",
			InboxID: item.ID(),
			Targets: targets,
			Message: fmt.Sprintf("blocking inbox item %s targets %s", item.ID(), strings.Join(targets, ", ")),
		})
	}

	if id == "" {
		decisions := append([]*domain.Decision(nil), ref.Decisions...)
		sort.Slice(decisions, func(i, j int) bool { return decisions[i].ID() < decisions[j].ID() })
		for _, decision := range decisions {
			if decision.IsClosed() {
				continue
			}
			reasons = append(reasons, domain.ReadyReason{
				Code:     "decision_open",
				Document: decision.ID(),
				Message:  fmt.Sprintf("decision %s has status %s", decision.ID(), decision.Status()),
			})
		}
	}

	report.Reasons = reasons
	report.Ready = len(reasons) == 0
	return report, nil
}

func targetsIntersect(targets []string, set map[string]bool) bool {
	for _, target := range targets {
		if set[target] {
			return true
		}
	}
	return false
}
