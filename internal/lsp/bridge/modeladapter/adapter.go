// Package modeladapter is the anti-corruption layer between the LSP context
// and the model context. It implements the LSP model port on top of the model
// use-case ports.
package modeladapter

import (
	"context"
	"strings"
	"sync"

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

// LoadAt loads the referential from disk under repoRoot. Semantic and unit
// hashes are computed lazily for the targets that diagnostics or hover need.
func (a *Adapter) LoadAt(ctx context.Context, repoRoot string) (*domain.Referential, error) {
	ref, err := a.queries.LoadAt(ctx, repoRoot)
	if err != nil {
		return nil, err
	}
	rulesByID := make(map[string]*modeldomain.Rule, len(ref.Rules))
	ingressesByID := make(map[string]*modeldomain.Ingress, len(ref.Ingresses))
	out := &domain.Referential{
		Rules:     make(map[string]*domain.Rule, len(ref.Rules)),
		Ingresses: make(map[string]*domain.Ingress, len(ref.Ingresses)),
	}
	for _, r := range ref.Rules {
		ruleID := string(r.ID())
		rulesByID[ruleID] = r
		rule := &domain.Rule{
			ID:        ruleID,
			Title:     r.Title(),
			Status:    string(r.Status()),
			Statement: r.Statement(),
			Units:     map[string]*domain.Unit{},
		}
		for _, inv := range r.Invariants() {
			suffix := modeldomain.UnitSuffix(inv.ID)
			rule.Units[suffix] = &domain.Unit{
				ID:   fullUnitID(ruleID, inv.ID, suffix),
				Kind: "invariant",
				Text: inv.Text,
			}
		}
		for _, sc := range r.Scenarios() {
			suffix := modeldomain.UnitSuffix(sc.ID)
			rule.Units[suffix] = &domain.Unit{
				ID:    fullUnitID(ruleID, sc.ID, suffix),
				Kind:  "scenario",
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
				When:     ec.When,
				Response: ec.Response,
			}
		}
		out.Rules[ruleID] = rule
	}
	for _, ing := range ref.Ingresses {
		ingressID := string(ing.ID())
		ingressesByID[ingressID] = ing
		out.Ingresses[ingressID] = &domain.Ingress{
			ID:        ingressID,
			Kind:      ing.Kind(),
			Operation: ing.Operation(),
			Actor:     ing.Actor(),
			Rules:     append([]string(nil), ing.Rules()...),
		}
	}
	out.Hashes = &lazyHashes{
		rules:       rulesByID,
		ingresses:   ingressesByID,
		ruleHash:    map[string]string{},
		unitHashes:  map[string]map[string]string{},
		ingressHash: map[string]string{},
	}
	return out, nil
}

// lazyHashes computes and remembers hashes for one loaded referential. It is
// scoped to one request and discarded with the referential.
type lazyHashes struct {
	rules       map[string]*modeldomain.Rule
	ingresses   map[string]*modeldomain.Ingress
	mu          sync.Mutex
	ruleHash    map[string]string
	unitHashes  map[string]map[string]string
	ingressHash map[string]string
}

func (h *lazyHashes) RuleHash(id string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if hash, ok := h.ruleHash[id]; ok {
		return hash
	}
	rule := h.rules[id]
	if rule == nil {
		return ""
	}
	hash := modeldomain.HashRule(rule)
	h.ruleHash[id] = hash
	return hash
}

func (h *lazyHashes) UnitHash(ruleID, unit string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	hashes, ok := h.unitHashes[ruleID]
	if !ok {
		rule := h.rules[ruleID]
		if rule == nil {
			return ""
		}
		hashes = modeldomain.UnitHashes(rule)
		h.unitHashes[ruleID] = hashes
	}
	return hashes[unit]
}

func (h *lazyHashes) IngressHash(id string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if hash, ok := h.ingressHash[id]; ok {
		return hash
	}
	ingress := h.ingresses[id]
	if ingress == nil {
		return ""
	}
	hash := modeldomain.HashIngress(ingress)
	h.ingressHash[id] = hash
	return hash
}

func fullUnitID(ruleID, unitID, suffix string) string {
	if strings.Contains(unitID, ".") {
		return unitID
	}
	return ruleID + "." + suffix
}
