package app

import (
	"context"
	"strings"

	"github.com/JLugagne/tropis/internal/model/domain"
)

// Hashes returns the current semantic hash, unit hashes and, for rules, the
// glossary hash of a document.
func (a *App) Hashes(ctx context.Context, id string) (*domain.HashView, error) {
	ref, err := a.Load(ctx)
	if err != nil {
		return nil, err
	}
	if rule := ref.RuleByID(id); rule != nil {
		return hashRuleView(rule, ref)
	}
	if ing := ref.IngressByID(id); ing != nil {
		return &domain.HashView{ID: id, Kind: "ingress", Hash: domain.HashIngress(ing), Units: map[string]string{}}, nil
	}
	if dec := ref.DecisionByID(id); dec != nil {
		return &domain.HashView{ID: id, Kind: "decision", Hash: domain.HashDecision(dec), Units: map[string]string{}}, nil
	}
	return nil, domain.ErrUnknownDocument
}

// HashesOverride computes the hashes of the document at path as if its content
// were content. It never writes a file.
func (a *App) HashesOverride(ctx context.Context, path string, content []byte) (*domain.HashView, error) {
	cfg, err := a.Config(ctx)
	if err != nil {
		return nil, err
	}
	rel := strings.ReplaceAll(path, "\\", "/")
	prefix := strings.TrimSuffix(cfg.Root, "/") + "/"
	rel = strings.TrimPrefix(rel, prefix)
	doc, err := a.repo.Decode(ctx, rel, content)
	if err != nil {
		if doc.DecodeErr != nil {
			return nil, doc.DecodeErr
		}
		return nil, err
	}
	ref, err := a.Load(ctx)
	if err != nil {
		return nil, err
	}
	switch doc.Kind {
	case "rule":
		if doc.Rule == nil {
			return nil, domain.ErrUnknownDocument
		}
		return hashRuleView(doc.Rule, ref)
	case "ingress":
		if doc.Ingress == nil {
			return nil, domain.ErrUnknownDocument
		}
		return &domain.HashView{ID: string(doc.Ingress.ID()), Kind: "ingress", Hash: domain.HashIngress(doc.Ingress), Units: map[string]string{}}, nil
	case "decision":
		if doc.Decision == nil {
			return nil, domain.ErrUnknownDocument
		}
		return &domain.HashView{ID: string(doc.Decision.ID()), Kind: "decision", Hash: domain.HashDecision(doc.Decision), Units: map[string]string{}}, nil
	default:
		return nil, domain.ErrUnknownDocument
	}
}

func hashRuleView(rule *domain.Rule, ref *domain.Referential) (*domain.HashView, error) {
	gh, err := domain.GlossaryHash(rule.Terms(), ref.GlossaryFor(rule.Domain()))
	if err != nil {
		return nil, err
	}
	return &domain.HashView{
		ID:           string(rule.ID()),
		Kind:         "rule",
		Hash:         domain.HashRule(rule),
		GlossaryHash: gh,
		Units:        domain.UnitHashes(rule),
	}, nil
}
