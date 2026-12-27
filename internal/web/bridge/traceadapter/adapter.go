// Package traceadapter is the anti-corruption layer between the web context
// and the traceability context. It implements web's verify port on top of the
// traceability use cases, translating types and errors.
package traceadapter

import (
	"context"
	"errors"

	tracedomain "github.com/JLugagne/tropis/internal/traceability/domain"
	"github.com/JLugagne/tropis/internal/traceability/domain/usecases/verifyuc"
	"github.com/JLugagne/tropis/internal/web/domain"
	"github.com/JLugagne/tropis/internal/web/domain/traceport"
)

// Adapter is safe for concurrent use.
type Adapter struct {
	queries verifyuc.VerifyQueries
}

var _ traceport.Verify = (*Adapter)(nil)

// New builds the traceability adapter from the verification queries.
func New(queries verifyuc.VerifyQueries) *Adapter {
	return &Adapter{queries: queries}
}

// Verify runs verification and translates the report.
func (a *Adapter) Verify(ctx context.Context) (*domain.VerificationReport, error) {
	report, err := a.queries.Verify(ctx)
	if err != nil {
		return nil, translateError(err)
	}
	out := &domain.VerificationReport{
		OK:              report.OK,
		StaleCount:      report.StaleCount,
		MissingCount:    report.MissingCount,
		UnknownCount:    report.UnknownCount,
		MalformedCount:  report.MalformedCount,
		OrphanCount:     report.OrphanCount,
		DeprecatedCount: report.DeprecatedCount,
		Documents:       make([]domain.VerificationDocument, 0, len(report.Documents)),
		Issues:          make([]domain.VerificationIssue, 0, len(report.Issues)),
	}
	for _, doc := range report.Documents {
		rows := make([]domain.VerificationRow, 0, len(doc.Rows))
		for _, row := range doc.Rows {
			locations := make([]domain.TagLocation, 0, len(row.Locations))
			for _, loc := range row.Locations {
				locations = append(locations, domain.TagLocation{File: loc.File, Line: loc.Line})
			}
			rows = append(rows, domain.VerificationRow{
				Document:    row.Document,
				Unit:        row.Unit,
				Kind:        row.Kind,
				Status:      string(row.Status),
				Locations:   locations,
				OldHash:     row.OldHash,
				CurrentHash: row.CurrentHash,
				Required:    row.Required,
			})
		}
		out.Documents = append(out.Documents, domain.VerificationDocument{
			ID:     doc.ID,
			Kind:   doc.Kind,
			Status: doc.Status,
			Rev:    doc.Rev,
			Hash:   doc.Hash,
			Rows:   rows,
			OK:     doc.OK,
		})
	}
	for _, issue := range report.Issues {
		out.Issues = append(out.Issues, domain.VerificationIssue{
			Kind:        issue.Kind,
			Document:    issue.Document,
			Unit:        issue.Unit,
			TagKind:     issue.TagKind,
			File:        issue.File,
			Line:        issue.Line,
			Target:      issue.Target,
			OldHash:     issue.OldHash,
			CurrentHash: issue.CurrentHash,
			Message:     issue.Message,
		})
	}
	return out, nil
}

// Report returns the implementation and test tag mapping report.
func (a *Adapter) Report(ctx context.Context, id string) (*domain.MappingReport, error) {
	rep, err := a.queries.Report(ctx, id)
	if err != nil {
		return nil, translateError(err)
	}
	out := &domain.MappingReport{
		Rules:     make([]domain.RuleMapping, 0, len(rep.Rules)),
		Ingresses: make([]domain.IngressMapping, 0, len(rep.Ingresses)),
	}
	for _, r := range rep.Rules {
		units := make([]domain.UnitMapping, 0, len(r.Units))
		for _, u := range r.Units {
			units = append(units, domain.UnitMapping{
				ID:          u.ID,
				Suffix:      u.Suffix,
				Kind:        u.Kind,
				Description: u.Description,
				Verify:      append([]string(nil), u.Verify...),
				Hash:        u.Hash,
				Tags:        convertTagUsages(u.Tags),
			})
		}
		out.Rules = append(out.Rules, domain.RuleMapping{
			ID:        r.ID,
			Domain:    r.Domain,
			Title:     r.Title,
			Status:    r.Status,
			Rev:       r.Rev,
			Traceable: r.Traceable,
			Hash:      r.Hash,
			Ingresses: append([]string(nil), r.Ingresses...),
			Tags:      convertTagUsages(r.Tags),
			Units:     units,
		})
	}
	for _, ing := range rep.Ingresses {
		out.Ingresses = append(out.Ingresses, domain.IngressMapping{
			ID:          ing.ID,
			IngressKind: ing.IngressKind,
			Operation:   ing.Operation,
			Actor:       ing.Actor,
			Status:      ing.Status,
			Hash:        ing.Hash,
			Rules:       append([]string(nil), ing.Rules...),
			Tags:        convertTagUsages(ing.Tags),
		})
	}
	return out, nil
}

func convertTagUsages(in []tracedomain.TagUsage) []domain.TagUsage {
	if len(in) == 0 {
		return nil
	}
	out := make([]domain.TagUsage, 0, len(in))
	for _, t := range in {
		out = append(out, domain.TagUsage{
			Kind:        t.Kind,
			File:        t.File,
			Line:        t.Line,
			Status:      string(t.Status),
			Hash:        t.Hash,
			CurrentHash: t.CurrentHash,
		})
	}
	return out
}

func translateError(err error) error {
	if err == nil {
		return nil
	}
	code := "TRACEABILITY_ERROR"
	message := err.Error()
	if terr, ok := errors.AsType[*tracedomain.Error](err); ok {
		if terr.Code != "" {
			code = terr.Code
		}
		if terr.Message != "" {
			message = terr.Message
		}
	}
	switch {
	case errors.Is(err, tracedomain.ErrNotFound):
		return domain.Wrap(domain.ErrNotFound, code, message)
	case errors.Is(err, tracedomain.ErrValidation):
		return domain.NewValidationError(code, message, message)
	case errors.Is(err, tracedomain.ErrConflict):
		return domain.Wrap(domain.ErrConflict, code, message)
	case errors.Is(err, tracedomain.ErrForbidden):
		return domain.Wrap(domain.ErrForbidden, code, message)
	default:
		return errors.Join(errors.New("web traceadapter"), err)
	}
}
