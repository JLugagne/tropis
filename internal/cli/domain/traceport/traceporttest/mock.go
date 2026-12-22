// Package traceporttest provides function-based test doubles for traceport.
package traceporttest

import (
	"context"

	"github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/traceport"
)

type MockTrace struct {
	VerifyFn func(ctx context.Context) (*domain.VerifyReport, error)
	ReportFn func(ctx context.Context, id string) (*domain.MappingReport, error)
	AckFn    func(ctx context.Context, target, file string) (*domain.AckResult, error)
}

var _ traceport.Trace = (*MockTrace)(nil)

func (m *MockTrace) Verify(ctx context.Context) (*domain.VerifyReport, error) {
	if m.VerifyFn == nil {
		panic("MockTrace.VerifyFn not set")
	}
	return m.VerifyFn(ctx)
}

func (m *MockTrace) Report(ctx context.Context, id string) (*domain.MappingReport, error) {
	if m.ReportFn == nil {
		panic("MockTrace.ReportFn not set")
	}
	return m.ReportFn(ctx, id)
}

func (m *MockTrace) Ack(ctx context.Context, target, file string) (*domain.AckResult, error) {
	if m.AckFn == nil {
		panic("MockTrace.AckFn not set")
	}
	return m.AckFn(ctx, target, file)
}
