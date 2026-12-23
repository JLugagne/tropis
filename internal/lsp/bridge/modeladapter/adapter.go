// Package modeladapter is the anti-corruption layer between the LSP context
// and the model context. It implements the LSP model port on top of the model
// use-case ports.
package modeladapter

import (
	"context"
	"strings"

	"github.com/JLugagne/tropis/internal/lsp/domain"
	modeldomain "github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/model/domain/usecases/tropisuc"
)

// Adapter is safe for concurrent use.
type Adapter struct {
	queries tropisuc.TropisQueries
}

var _ domain.Model = (*Adapter)(nil)

// New builds the LSP model adapter.
func New(queries tropisuc.TropisQueries) domain.Model {
	return &Adapter{queries: queries}
}

// ConfigAt loads .tropis.yaml from repoRoot.
func (a *Adapter) ConfigAt(ctx context.Context, repoRoot string) (domain.Config, error) {
	cfg, err := a.queries.ConfigAt(ctx, repoRoot)
	if err != nil {
		return domain.Config{}, err
	}
	return domain.Config{
		Root:    cfg.Root,
		Tags:    append([]string(nil), cfg.Tags...),
		Exclude: append([]string(nil), cfg.Scan.Exclude...),
	}, nil
}

// LoadAt loads the referential from disk under repoRoot and computes current
// semantic and unit hashes.
func (a *Adapter) LoadAt(ctx context.Context, repoRoot string) (*domain.Referential, error) {
	ref, err := a.queries.LoadAt(ctx, repoRoot)
	if err != nil {
		return nil, err
	}
	out := &domain.Referential{
		Rules:     make(map[string]*domain.Rule, len(ref.Rules)),
		Ingresses: make(map[string]*domain.Ingress, len(ref.Ingresses)),
	}
	for _, r := range ref.Rules {
		ruleID := string(r.ID())
		rule := &domain.Rule{
			ID:        ruleID,
			Title:     r.Title(),
			Status:    string(r.Status()),
			Statement: r.Statement(),
			Hash:      modeldomain.HashRule(r),
			Units:     map[string]*domain.Unit{},
		}
		hashes := modeldomain.UnitHashes(r)
		for _, inv := range r.Invariants() {
			suffix := modeldomain.UnitSuffix(inv.ID)
			rule.Units[suffix] = &domain.Unit{
				ID:   fullUnitID(ruleID, inv.ID, suffix),
				Kind: "invariant",
				Hash: hashes[suffix],
				Text: inv.Text,
			}
		}
		for _, sc := range r.Scenarios() {
			suffix := modeldomain.UnitSuffix(sc.ID)
			rule.Units[suffix] = &domain.Unit{
				ID:    fullUnitID(ruleID, sc.ID, suffix),
				Kind:  "scenario",
				Hash:  hashes[suffix],
				Given: sc.Given,
				When:  sc.When,
				Then:  sc.Then,
			}
		}
		for _, ec := range r.Errors() {
			suffix := modeldomain.UnitSuffix(ec.ID)
			rule.Units[suffix] = &domain.Unit{
				ID:       fullUnitID(ruleID, ec.ID, suffix),
				Kind:     "error",
				Hash:     hashes[suffix],
				When:     ec.When,
				Response: ec.Response,
			}
		}
		out.Rules[ruleID] = rule
	}
	for _, ing := range ref.Ingresses {
		ingressID := string(ing.ID())
		out.Ingresses[ingressID] = &domain.Ingress{
			ID:        ingressID,
			Kind:      ing.Kind(),
			Operation: ing.Operation(),
			Actor:     ing.Actor(),
			Rules:     append([]string(nil), ing.Rules()...),
			Hash:      modeldomain.HashIngress(ing),
		}
	}
	return out, nil
}

func fullUnitID(ruleID, unitID, suffix string) string {
	if strings.Contains(unitID, ".") {
		return unitID
	}
	return ruleID + "." + suffix
}
