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
	var e *tracedom.Error
	if errors.As(err, &e) {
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
	return out, nil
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
