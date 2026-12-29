// Package modeladapter is the anti-corruption layer between the web context
// and the model context. It implements web's model port on top of the model
// use-case ports, translating types and errors in both directions.
package modeladapter

import (
	"context"
	"errors"
	"maps"
	"sort"
	"strings"

	modeldomain "github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/model/domain/usecases/tropisuc"
	"github.com/JLugagne/tropis/internal/web/domain"
	"github.com/JLugagne/tropis/internal/web/domain/modelport"
)

// Adapter is safe for concurrent use.
type Adapter struct {
	queries tropisuc.TropisQueries
}

var _ modelport.Model = (*Adapter)(nil)

// New builds the model adapter from the model use-case queries.
func New(queries tropisuc.TropisQueries) *Adapter {
	return &Adapter{queries: queries}
}

// Config returns the repository configuration needed by the web context.
func (a *Adapter) Config(ctx context.Context) (domain.Config, error) {
	cfg, err := a.queries.Config(ctx)
	if err != nil {
		return domain.Config{}, translateError(err)
	}
	cfg = cfg.ApplyDefaults()
	return domain.Config{
		Root:    cfg.Root,
		Exclude: append([]string(nil), cfg.Scan.Exclude...),
	}, nil
}

// Snapshot returns the model referential translated to the web view types.
func (a *Adapter) Snapshot(ctx context.Context) (*domain.Snapshot, error) {
	ref, err := a.queries.Load(ctx)
	if err != nil {
		return nil, translateError(err)
	}
	cfg := ref.Config.ApplyDefaults()
	out := &domain.Snapshot{
		Config: domain.Config{
			Root:    cfg.Root,
			Exclude: append([]string(nil), cfg.Scan.Exclude...),
		},
	}
	glossaryMaps := make(map[string]map[string]modeldomain.Term, len(ref.Glossaries))
	for dom, g := range ref.Glossaries {
		tm := make(map[string]modeldomain.Term, len(g.Terms))
		for _, entry := range g.Terms {
			if _, exists := tm[entry.Term]; !exists {
				tm[entry.Term] = entry
			}
		}
		glossaryMaps[dom] = tm
	}
	for _, d := range ref.Domains {
		out.Domains = append(out.Domains, d.Domain)
		glossary := ref.GlossaryFor(d.Domain)
		terms := make([]domain.Term, 0, len(glossary.Terms))
		for _, entry := range glossary.Terms {
			terms = append(terms, domain.Term{
				Term:       entry.Term,
				Definition: entry.Definition,
				Not:        append([]string(nil), entry.Not...),
			})
		}
		sort.Slice(terms, func(i, j int) bool { return terms[i].Term < terms[j].Term })
		out.DomainDefs = append(out.DomainDefs, domain.DomainDef{
			Domain:      d.Domain,
			Prefix:      d.Prefix,
			Title:       d.Title,
			Description: d.Description,
			DependsOn:   append([]string(nil), d.DependsOn...),
			Glossary:    terms,
		})
	}
	sort.Strings(out.Domains)
	sort.Slice(out.DomainDefs, func(i, j int) bool { return out.DomainDefs[i].Domain < out.DomainDefs[j].Domain })
	for _, rule := range ref.Rules {
		out.Rules = append(out.Rules, convertRule(rule, ref, glossaryMaps[rule.Domain()]))
	}
	sort.Slice(out.Rules, func(i, j int) bool { return out.Rules[i].ID < out.Rules[j].ID })
	for _, ingress := range ref.Ingresses {
		id := string(ingress.ID())
		out.Ingresses = append(out.Ingresses, domain.IngressView{
			ID:            id,
			Domain:        domainFromPath(ref.Files[id]),
			Kind:          ingress.Kind(),
			Operation:     ingress.Operation(),
			Actor:         ingress.Actor(),
			Rules:         ingress.Rules(),
			Authorization: ingress.Authorization(),
			Errors:        ingress.Errors(),
			SemanticHash:  modeldomain.HashIngress(ingress),
		})
	}
	sort.Slice(out.Ingresses, func(i, j int) bool { return out.Ingresses[i].ID < out.Ingresses[j].ID })
	return out, nil
}

func convertRule(rule *modeldomain.Rule, ref *modeldomain.Referential, glossaryIndex map[string]modeldomain.Term) domain.RuleView {
	data := rule.Data()
	glossary := ref.GlossaryFor(data.Domain)
	terms := make([]domain.Term, 0, len(data.Terms))
	for _, name := range data.Terms {
		term := domain.Term{Term: name}
		if entry, ok := glossaryIndex[name]; ok {
			term.Definition = entry.Definition
			term.Not = append([]string(nil), entry.Not...)
		}
		terms = append(terms, term)
	}
	invariants := make([]domain.Invariant, 0, len(data.Invariants))
	for _, inv := range data.Invariants {
		invariants = append(invariants, domain.Invariant{
			ID: inv.ID, Text: inv.Text, Verify: append([]string(nil), inv.Verify...),
		})
	}
	scenarios := make([]domain.Scenario, 0, len(data.Scenarios))
	for _, sc := range data.Scenarios {
		scenarios = append(scenarios, domain.Scenario{
			ID: sc.ID, Given: sc.Given, When: sc.When, Then: sc.Then, Verify: append([]string(nil), sc.Verify...),
		})
	}
	errCases := make([]domain.ErrorCase, 0, len(data.Errors))
	for _, ec := range data.Errors {
		errCases = append(errCases, domain.ErrorCase{
			ID: ec.ID, When: ec.When, Response: ec.Response, Verify: append([]string(nil), ec.Verify...),
		})
	}
	links := make([]domain.Link, 0, len(data.Links))
	for _, l := range data.Links {
		links = append(links, domain.Link{Type: l.Type, Target: l.Target})
	}
	glossaryHash, err := modeldomain.GlossaryHash(data.Terms, glossary)
	if err != nil {
		glossaryHash = ""
	}
	return domain.RuleView{
		ID:                  string(data.ID),
		Domain:              data.Domain,
		Title:               data.Title,
		Status:              string(data.Status),
		Rev:                 data.Rev,
		ValidatedHash:       data.ValidatedHash,
		GlossaryHash:        data.GlossaryHash,
		Statement:           data.Statement,
		Terms:               terms,
		Invariants:          invariants,
		Scenarios:           scenarios,
		Errors:              errCases,
		Links:               links,
		Interaction:         data.Interaction,
		SemanticHash:        modeldomain.HashRule(rule),
		CurrentGlossaryHash: glossaryHash,
		UnitHashes:          modeldomain.UnitHashes(rule),
	}
}

func domainFromPath(rel string) string {
	parts := strings.Split(strings.ReplaceAll(rel, "\\", "/"), "/")
	for i, seg := range parts {
		if seg == "domains" && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return ""
}

// CheckOverride validates the referential as if path had content.
func (a *Adapter) CheckOverride(ctx context.Context, path string, content []byte) (*domain.CheckReport, error) {
	report, err := a.queries.CheckOverride(ctx, path, content)
	if err != nil {
		return nil, translateError(err)
	}
	out := &domain.CheckReport{OK: report.OK}
	for _, f := range report.Findings {
		out.Findings = append(out.Findings, domain.Finding{
			File: f.File, Field: f.Field, Code: f.Code, Message: f.Message,
		})
	}
	return out, nil
}

// HashesOverride computes hashes as if path had content.
func (a *Adapter) HashesOverride(ctx context.Context, path string, content []byte) (*domain.HashView, error) {
	view, err := a.queries.HashesOverride(ctx, path, content)
	if err != nil {
		return nil, translateError(err)
	}
	units := map[string]string{}
	maps.Copy(units, view.Units)
	return &domain.HashView{
		ID:           view.ID,
		Kind:         view.Kind,
		Hash:         view.Hash,
		GlossaryHash: view.GlossaryHash,
		Units:        units,
	}, nil
}

// FileExists reports whether a repository-relative file exists.
func (a *Adapter) FileExists(ctx context.Context, relPath string) (bool, error) {
	exists, err := a.queries.FileExists(ctx, relPath)
	if err != nil {
		return false, translateError(err)
	}
	return exists, nil
}

func translateError(err error) error {
	if err == nil {
		return nil
	}
	code := "MODEL_ERROR"
	message := err.Error()
	if merr, ok := errors.AsType[*modeldomain.Error](err); ok {
		if merr.Code != "" {
			code = merr.Code
		}
		if merr.Message != "" {
			message = merr.Message
		}
	}
	switch {
	case errors.Is(err, modeldomain.ErrNotFound):
		return domain.Wrap(domain.ErrNotFound, code, message)
	case errors.Is(err, modeldomain.ErrValidation):
		return domain.NewValidationError(code, message, message)
	case errors.Is(err, modeldomain.ErrConflict):
		return domain.Wrap(domain.ErrConflict, code, message)
	case errors.Is(err, modeldomain.ErrForbidden):
		return domain.Wrap(domain.ErrForbidden, code, message)
	case errors.Is(err, modeldomain.ErrUnauthorized):
		return domain.Wrap(domain.ErrUnauthorized, code, message)
	default:
		return errors.Join(errors.New("web modeladapter"), err)
	}
}
