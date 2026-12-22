package app

import (
	"context"

	"github.com/JLugagne/tropis/internal/model/domain"
)

// Describe returns the resolved view of a document.
func (a *App) Describe(ctx context.Context, id string) (*domain.Description, error) {
	ref, err := a.Load(ctx)
	if err != nil {
		return nil, err
	}
	if rule := ref.RuleByID(id); rule != nil {
		semantic := domain.HashRule(rule)
		glossary := ref.GlossaryFor(rule.Domain())
		gh, _ := domain.GlossaryHash(rule.Terms(), glossary)
		desc := &domain.Description{
			Kind:         "rule",
			ID:           id,
			Rule:         rule,
			Domain:       ref.DomainByName(rule.Domain()),
			SemanticHash: semantic,
			GlossaryHash: gh,
			UnitHashes:   domain.UnitHashes(rule),
			Fresh:        rule.IsFresh(semantic, gh),
		}
		for _, term := range rule.Terms() {
			for _, t := range glossary.Terms {
				if t.Term == term {
					desc.Terms = append(desc.Terms, domain.TermDefinition{
						Term: t.Term, Definition: t.Definition, Not: append([]string(nil), t.Not...),
					})
					break
				}
			}
		}
		return desc, nil
	}
	if ing := ref.IngressByID(id); ing != nil {
		return &domain.Description{
			Kind: "ingress", ID: id, Ingress: ing,
			SemanticHash: domain.HashIngress(ing), Fresh: true,
		}, nil
	}
	if dec := ref.DecisionByID(id); dec != nil {
		semantic := domain.HashDecision(dec)
		return &domain.Description{
			Kind: "decision", ID: id, Decision: dec,
			SemanticHash: semantic, Fresh: dec.IsFresh(semantic),
		}, nil
	}
	if item := ref.InboxByID(id); item != nil {
		return &domain.Description{Kind: "inbox", ID: id, Inbox: item, Fresh: true}, nil
	}
	return nil, domain.ErrUnknownDocument
}
