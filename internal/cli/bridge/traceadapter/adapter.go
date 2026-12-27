// Package traceadapter implements the CLI traceability port from the
// traceability context's use-case ports.
package traceadapter

import (
	"context"
	"errors"

	clidom "github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/traceport"
	tracedom "github.com/JLugagne/tropis/internal/traceability/domain"
	"github.com/JLugagne/tropis/internal/traceability/domain/usecases/verifyuc"
)

type adapter struct {
	verify verifyuc.VerifyQueries
	ack    verifyuc.AckCommands
}

// New creates a traceability bridge for the CLI context.
func New(verify verifyuc.VerifyQueries, ack verifyuc.AckCommands) traceport.Trace {
	return &adapter{verify: verify, ack: ack}
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := errors.AsType[*tracedom.Error](err); ok {
		return &clidom.Error{Code: e.Code, Message: e.Message}
	}
	return err
}

func (a *adapter) Verify(ctx context.Context) (*clidom.VerifyReport, error) {
	rep, err := a.verify.Verify(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	out := &clidom.VerifyReport{
		OK:              rep.OK,
		StaleCount:      rep.StaleCount,
		MissingCount:    rep.MissingCount,
		UnknownCount:    rep.UnknownCount,
		MalformedCount:  rep.MalformedCount,
		OrphanCount:     rep.OrphanCount,
		DeprecatedCount: rep.DeprecatedCount,
	}
	for _, d := range rep.Documents {
		doc := clidom.VerifyDocument{
			ID: d.ID, Kind: d.Kind, Status: d.Status, Rev: d.Rev, Hash: d.Hash, OK: d.OK,
		}
		for _, r := range d.Rows {
			row := clidom.VerifyRow{
				Document: r.Document, Unit: r.Unit, Kind: r.Kind, Status: string(r.Status),
				OldHash: r.OldHash, CurrentHash: r.CurrentHash, Required: r.Required,
			}
			for _, l := range r.Locations {
				row.Locations = append(row.Locations, clidom.Location{File: l.File, Line: l.Line})
			}
			doc.Rows = append(doc.Rows, row)
		}
		out.Documents = append(out.Documents, doc)
	}
	for _, i := range rep.Issues {
		out.Issues = append(out.Issues, clidom.VerifyIssue{
			Kind: i.Kind, Document: i.Document, Unit: i.Unit, TagKind: i.TagKind,
			File: i.File, Line: i.Line, Target: i.Target,
			OldHash: i.OldHash, CurrentHash: i.CurrentHash, Message: i.Message,
		})
	}
	for _, w := range rep.Warnings {
		out.Warnings = append(out.Warnings, clidom.VerifyWarning{
			File: w.File, Message: w.Message,
		})
	}
	return out, nil
}

func (a *adapter) Report(ctx context.Context, id string) (*clidom.MappingReport, error) {
	rep, err := a.verify.Report(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	out := &clidom.MappingReport{
		Rules:     make([]clidom.RuleMapping, 0, len(rep.Rules)),
		Ingresses: make([]clidom.IngressMapping, 0, len(rep.Ingresses)),
	}
	for _, r := range rep.Rules {
		rule := clidom.RuleMapping{
			ID: r.ID, Domain: r.Domain, Title: r.Title, Status: r.Status,
			Rev: r.Rev, Traceable: r.Traceable, Hash: r.Hash,
			Ingresses: append([]string{}, r.Ingresses...),
			Tags:      mapTagUsages(r.Tags),
			Units:     make([]clidom.UnitMapping, 0, len(r.Units)),
		}
		for _, u := range r.Units {
			rule.Units = append(rule.Units, clidom.UnitMapping{
				ID: u.ID, Suffix: u.Suffix, Kind: u.Kind, Description: u.Description,
				Verify: append([]string{}, u.Verify...), Hash: u.Hash,
				Tags: mapTagUsages(u.Tags),
			})
		}
		out.Rules = append(out.Rules, rule)
	}
	for _, i := range rep.Ingresses {
		out.Ingresses = append(out.Ingresses, clidom.IngressMapping{
			ID: i.ID, IngressKind: i.IngressKind, Operation: i.Operation, Actor: i.Actor,
			Status: i.Status, Hash: i.Hash, Rules: append([]string{}, i.Rules...),
			Tags: mapTagUsages(i.Tags),
		})
	}
	return out, nil
}

func mapTagUsages(in []tracedom.TagUsage) []clidom.TagUsage {
	out := make([]clidom.TagUsage, 0, len(in))
	for _, t := range in {
		out = append(out, clidom.TagUsage{
			Kind: t.Kind, File: t.File, Line: t.Line, Status: string(t.Status),
			Hash: t.Hash, CurrentHash: t.CurrentHash,
		})
	}
	return out
}

func (a *adapter) Ack(ctx context.Context, target, file string) (*clidom.AckResult, error) {
	res, err := a.ack.Ack(ctx, target, file)
	if err != nil {
		return nil, mapErr(err)
	}
	out := &clidom.AckResult{Target: res.Target, File: res.File, AllCurrent: res.AllCurrent}
	for _, r := range res.Rewritten {
		out.Rewritten = append(out.Rewritten, clidom.RewrittenTag{
			Line: r.Line, Kind: r.Kind, Target: r.Target, OldHash: r.OldHash, NewHash: r.NewHash,
		})
	}
	return out, nil
}
