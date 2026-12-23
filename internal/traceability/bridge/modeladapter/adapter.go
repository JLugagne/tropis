// Package modeladapter is the anti-corruption layer between the traceability
// context and the model context. It implements the traceability model port on
// top of the model use-case ports.
package modeladapter

import (
	"context"
	"strings"

	modeldomain "github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/model/domain/usecases/tropisuc"
	"github.com/JLugagne/tropis/internal/traceability/domain/modelport"
)

// Adapter is safe for concurrent use.
type Adapter struct {
	queries tropisuc.TropisQueries
}

var _ modelport.Model = (*Adapter)(nil)

// New builds the model adapter.
func New(queries tropisuc.TropisQueries) modelport.Model {
	return &Adapter{queries: queries}
}

// Snapshot loads the referential and translates current hashes and statuses
// into the traceability model view.
func (a *Adapter) Snapshot(ctx context.Context) (*modelport.Snapshot, error) {
	ref, err := a.queries.Load(ctx)
	if err != nil {
		return nil, err
	}
	cfg := ref.Config.ApplyDefaults()
	snap := &modelport.Snapshot{
		Config: modelport.Config{
			Root:               cfg.Root,
			Tags:               append([]string(nil), cfg.Tags...),
			Verify:             append([]string(nil), cfg.Defaults.Verify...),
			VerifyMode:         cfg.Defaults.VerifyMode,
			RuleImplementation: cfg.Defaults.RuleImplementation,
			ScanExclude:        append([]string(nil), cfg.Scan.Exclude...),
		},
	}
	for _, r := range ref.Rules {
		ruleID := string(r.ID())
		rv := modelport.RuleView{
			ID:        ruleID,
			Kind:      "rule",
			Domain:    r.Domain(),
			Title:     r.Title(),
			Status:    string(r.Status()),
			Rev:       r.Rev(),
			Traceable: r.Traceable(),
			Hash:      modeldomain.HashRule(r),
		}
		unitHashes := modeldomain.UnitHashes(r)
		for _, inv := range r.Invariants() {
			suffix := modeldomain.UnitSuffix(inv.ID)
			rv.Units = append(rv.Units, modelport.UnitView{
				ID:          fullUnitID(ruleID, inv.ID, suffix),
				Suffix:      suffix,
				Kind:        "invariant",
				Description: inv.Text,
				Verify:      append([]string(nil), inv.Verify...),
				Hash:        unitHashes[suffix],
			})
		}
		for _, sc := range r.Scenarios() {
			suffix := modeldomain.UnitSuffix(sc.ID)
			rv.Units = append(rv.Units, modelport.UnitView{
				ID:          fullUnitID(ruleID, sc.ID, suffix),
				Suffix:      suffix,
				Kind:        "scenario",
				Description: scenarioDescription(sc),
				Verify:      append([]string(nil), sc.Verify...),
				Hash:        unitHashes[suffix],
			})
		}
		for _, ec := range r.Errors() {
			suffix := modeldomain.UnitSuffix(ec.ID)
			rv.Units = append(rv.Units, modelport.UnitView{
				ID:          fullUnitID(ruleID, ec.ID, suffix),
				Suffix:      suffix,
				Kind:        "error",
				Description: errorDescription(ec),
				Verify:      append([]string(nil), ec.Verify...),
				Hash:        unitHashes[suffix],
			})
		}
		snap.Rules = append(snap.Rules, rv)
	}
	for _, ing := range ref.Ingresses {
		snap.Ingresses = append(snap.Ingresses, modelport.IngressView{
			ID:          string(ing.ID()),
			Kind:        "ingress",
			IngressKind: ing.Kind(),
			Operation:   ing.Operation(),
			Actor:       ing.Actor(),
			Status:      "validated",
			Hash:        modeldomain.HashIngress(ing),
			Rules:       append([]string(nil), ing.Rules()...),
		})
	}
	return snap, nil
}

func fullUnitID(ruleID, unitID, suffix string) string {
	if strings.Contains(unitID, ".") {
		return unitID
	}
	return ruleID + "." + suffix
}

func scenarioDescription(s modeldomain.Scenario) string {
	return "Given " + s.Given + "; when " + s.When + "; then " + s.Then
}

func errorDescription(e modeldomain.ErrorCase) string {
	return "When " + e.When + "; response " + e.Response
}
