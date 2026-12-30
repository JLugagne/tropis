// Package modeladapter implements the CLI model port from the model context's
// use-case ports.
package modeladapter

import (
	"context"
	"errors"
	"maps"

	clidom "github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/modelport"
	modeldom "github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/model/domain/usecases/tropisuc"
)

type adapter struct {
	queries  tropisuc.TropisQueries
	commands tropisuc.TropisCommands
}

// New creates a model bridge for the CLI context.
func New(queries tropisuc.TropisQueries, commands tropisuc.TropisCommands) modelport.Model {
	return &adapter{queries: queries, commands: commands}
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := errors.AsType[*modeldom.Error](err); ok {
		return &clidom.Error{Code: e.Code, Message: e.Message}
	}
	return err
}

func (a *adapter) Config(ctx context.Context) (clidom.Config, error) {
	cfg, err := a.queries.Config(ctx)
	if err != nil {
		return clidom.Config{}, mapErr(err)
	}
	return clidom.Config{Root: cfg.Root}, nil
}

func (a *adapter) Check(ctx context.Context) (*clidom.CheckReport, error) {
	report, err := a.queries.Check(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	out := &clidom.CheckReport{OK: report.OK}
	for _, f := range report.Findings {
		out.Findings = append(out.Findings, clidom.CheckFinding{
			File: f.File, Field: f.Field, Code: f.Code, Message: f.Message,
		})
	}
	for _, w := range report.Warnings {
		out.Warnings = append(out.Warnings, clidom.CheckFinding{
			File: w.File, Field: w.Field, Code: w.Code, Message: w.Message,
		})
	}
	return out, nil
}

func mapInboxData(d modeldom.InboxData) *clidom.InboxItem {
	out := &clidom.InboxItem{
		ID:         string(d.ID),
		Kind:       d.Kind,
		Targets:    append([]string(nil), d.Targets...),
		Status:     string(d.Status),
		Blocking:   d.Blocking,
		OpenedBy:   d.OpenedBy,
		AssignedTo: d.AssignedTo,
		Severity:   d.Severity,
		Title:      d.Title,
		Evidence:   append([]string(nil), d.Evidence...),
		Decision:   cloneString(d.Decision),
	}
	for _, o := range d.Options {
		out.Options = append(out.Options, clidom.Option{
			ID: o.ID, Text: o.Text, Consequence: o.Consequence, Recommended: o.Recommended,
		})
	}
	for _, t := range d.Thread {
		out.Thread = append(out.Thread, clidom.ThreadEntry{By: t.By, At: t.At, Text: t.Text})
	}
	if d.Resolution != nil {
		out.Resolution = &clidom.Resolution{Action: d.Resolution.Action, Ref: d.Resolution.Ref}
	}
	return out
}

func cloneString(p *string) *string {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func (a *adapter) Describe(ctx context.Context, id string) (*clidom.Description, error) {
	d, err := a.queries.Describe(ctx, id)
	if err != nil {
		var e *modeldom.Error
		if errors.As(err, &e) && e.Code == "UNKNOWN_DOCUMENT" {
			return nil, &clidom.Error{Code: e.Code, Message: "unknown document " + id}
		}
		return nil, mapErr(err)
	}
	out := &clidom.Description{
		Kind:         d.Kind,
		ID:           d.ID,
		File:         d.File,
		SemanticHash: d.SemanticHash,
		GlossaryHash: d.GlossaryHash,
		Units:        cloneMap(d.UnitHashes),
		Fresh:        d.Fresh,
	}
	for _, t := range d.Terms {
		out.Terms = append(out.Terms, clidom.Term{
			Term: t.Term, Definition: t.Definition, Not: append([]string(nil), t.Not...),
		})
	}
	if r := d.Rule; r != nil {
		out.ID = string(r.ID())
		out.Title = r.Title()
		out.Status = string(r.Status())
		out.Rev = r.Rev()
		out.Domain = r.Domain()
		out.Statement = r.Statement()
		out.Interaction = r.Interaction()
		for _, inv := range r.Invariants() {
			out.Invariants = append(out.Invariants, clidom.Invariant{
				ID: inv.ID, Text: inv.Text, Verify: append([]string(nil), inv.Verify...),
			})
		}
		for _, s := range r.Scenarios() {
			out.Scenarios = append(out.Scenarios, clidom.Scenario{
				ID: s.ID, Given: s.Given, When: s.When, Then: s.Then, Verify: append([]string(nil), s.Verify...),
			})
		}
		for _, e := range r.Errors() {
			out.Errors = append(out.Errors, clidom.ErrorCase{
				ID: e.ID, When: e.When, Response: e.Response, Verify: append([]string(nil), e.Verify...),
			})
		}
		for _, l := range r.Links() {
			out.Links = append(out.Links, clidom.Link{Type: l.Type, Target: l.Target})
		}
	}
	if i := d.Ingress; i != nil {
		out.ID = string(i.ID())
		out.IngressKind = i.Kind()
		out.Operation = i.Operation()
		out.Actor = i.Actor()
		out.Rules = i.Rules()
		out.Authorization = i.Authorization()
		out.IngressErrors = i.Errors()
	}
	if dec := d.Decision; dec != nil {
		out.ID = string(dec.ID())
		out.Title = dec.Title()
		out.Status = string(dec.Status())
		out.Rev = dec.Rev()
		out.DecisionType = dec.Kind()
		out.Date = dec.Date()
		out.Context = dec.Context()
		out.DecisionText = dec.DecisionText()
		out.Consequences = dec.Consequences()
		out.Supersedes = dec.Supersedes()
		out.ValidatedHash = dec.ValidatedHash()
		for _, alt := range dec.Alternatives() {
			out.Alternatives = append(out.Alternatives, clidom.Alternative{Option: alt.Option, Reason: alt.Reason})
		}
		for _, l := range dec.Links() {
			out.Links = append(out.Links, clidom.Link{Type: l.Type, Target: l.Target})
		}
	}
	if it := d.Inbox; it != nil {
		out.Inbox = mapInboxData(it.Data())
		out.ID = string(it.ID())
		out.Title = it.Title()
		out.Status = string(it.Status())
	}
	if dom := d.Domain; dom != nil && d.Kind == "domain" {
		out.Domain = dom.Domain
		out.Title = dom.Title
		out.DomainPrefix = dom.Prefix
		out.DomainDescription = dom.Description
		out.DomainDependsOn = append([]string(nil), dom.DependsOn...)
	}
	return out, nil
}

func (a *adapter) List(ctx context.Context, kind string) ([]clidom.ListItem, error) {
	items, err := a.queries.List(ctx, kind)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]clidom.ListItem, 0, len(items))
	for _, it := range items {
		out = append(out, clidom.ListItem{
			ID: it.ID, Kind: it.Kind, Title: it.Title, Status: it.Status,
			Domain: it.Domain, File: it.File,
		})
	}
	return out, nil
}

func (a *adapter) Glossaries(ctx context.Context, domainName string) ([]clidom.GlossaryView, error) {
	views, err := a.queries.Glossaries(ctx, domainName)
	if err != nil {
		if e, ok := errors.AsType[*modeldom.Error](err); ok && e.Code == "UNKNOWN_DOCUMENT" {
			return nil, &clidom.Error{Code: e.Code, Message: "unknown document " + domainName}
		}
		return nil, mapErr(err)
	}
	out := make([]clidom.GlossaryView, 0, len(views))
	for _, v := range views {
		gv := clidom.GlossaryView{
			Domain: v.Domain, Title: v.Title, Description: v.Description,
			File: v.File, GlossaryFile: v.GlossaryFile,
		}
		for _, t := range v.Terms {
			gv.Terms = append(gv.Terms, clidom.Term{
				Term: t.Term, Definition: t.Definition, Not: append([]string(nil), t.Not...),
			})
		}
		out = append(out, gv)
	}
	return out, nil
}

func cloneMap(in map[string]string) map[string]string {
	if in == nil {
		return map[string]string{}
	}
	out := make(map[string]string, len(in))
	maps.Copy(out, in)
	return out
}

func (a *adapter) Hash(ctx context.Context, id string) (*clidom.HashView, error) {
	h, err := a.queries.Hashes(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return &clidom.HashView{
		ID: h.ID, Kind: h.Kind, Hash: h.Hash, GlossaryHash: h.GlossaryHash, Units: cloneMap(h.Units),
	}, nil
}

func (a *adapter) DocumentKind(ctx context.Context, id string) (string, error) {
	ref, err := a.queries.Load(ctx)
	if err != nil {
		return "", mapErr(err)
	}
	kind := ref.DocumentKind(id)
	if kind == "" {
		return "", &clidom.Error{Code: "UNKNOWN_DOCUMENT", Message: "unknown document " + id}
	}
	return kind, nil
}

func (a *adapter) NewRule(ctx context.Context, in clidom.NewRuleInput) (*clidom.Created, error) {
	c, err := a.commands.NewRule(ctx, modeldom.NewRuleInput{
		Domain: in.Domain, Area: in.Area, Title: in.Title, Status: modeldom.RuleStatus(in.Status),
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return &clidom.Created{ID: c.ID, Path: c.Path}, nil
}

func (a *adapter) NewIngress(ctx context.Context, in clidom.NewIngressInput) (*clidom.Created, error) {
	c, err := a.commands.NewIngress(ctx, modeldom.NewIngressInput{
		Domain: in.Domain, Kind: in.Kind, Operation: in.Operation, Actor: in.Actor, Title: in.Title,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return &clidom.Created{ID: c.ID, Path: c.Path}, nil
}

func (a *adapter) NewDecision(ctx context.Context, in clidom.NewDecisionInput) (*clidom.Created, error) {
	c, err := a.commands.NewDecision(ctx, modeldom.NewDecisionInput{Kind: in.Kind, Title: in.Title})
	if err != nil {
		return nil, mapErr(err)
	}
	return &clidom.Created{ID: c.ID, Path: c.Path}, nil
}
