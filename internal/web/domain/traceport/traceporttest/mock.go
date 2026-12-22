// Package traceporttest provides function-based test doubles for the
// traceport port. An unset func panics so unexpected calls surface.
package traceporttest

import (
	"context"

	"github.com/JLugagne/tropis/internal/web/domain"
	"github.com/JLugagne/tropis/internal/web/domain/traceport"
)

// MockVerify is a function-field double of traceport.Verify.
type MockVerify struct {
	VerifyFn func(ctx context.Context) (*domain.VerificationReport, error)
	ReportFn func(ctx context.Context, id string) (*domain.MappingReport, error)
}

var _ traceport.Verify = (*MockVerify)(nil)

func (m *MockVerify) Verify(ctx context.Context) (*domain.VerificationReport, error) {
	if m.VerifyFn == nil {
		panic("MockVerify.VerifyFn not set")
	}
	return m.VerifyFn(ctx)
}

func (m *MockVerify) Report(ctx context.Context, id string) (*domain.MappingReport, error) {
	if m.ReportFn == nil {
		panic("MockVerify.ReportFn not set")
	}
	return m.ReportFn(ctx, id)
}
