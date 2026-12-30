// Package modelporttest provides function-based test doubles for modelport.
package modelporttest

import (
	"context"

	"github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/modelport"
)

type MockModel struct {
	ConfigFn       func(ctx context.Context) (domain.Config, error)
	CheckFn        func(ctx context.Context) (*domain.CheckReport, error)
	DescribeFn     func(ctx context.Context, id string) (*domain.Description, error)
	ListFn         func(ctx context.Context, kind string) ([]domain.ListItem, error)
	GlossariesFn   func(ctx context.Context, domainName string) ([]domain.GlossaryView, error)
	HashFn         func(ctx context.Context, id string) (*domain.HashView, error)
	DocumentKindFn func(ctx context.Context, id string) (string, error)
	NewRuleFn      func(ctx context.Context, in domain.NewRuleInput) (*domain.Created, error)
	NewIngressFn   func(ctx context.Context, in domain.NewIngressInput) (*domain.Created, error)
	NewDecisionFn  func(ctx context.Context, in domain.NewDecisionInput) (*domain.Created, error)
}

var _ modelport.Model = (*MockModel)(nil)

func (m *MockModel) Config(ctx context.Context) (domain.Config, error) {
	if m.ConfigFn == nil {
		panic("MockModel.ConfigFn not set")
	}
	return m.ConfigFn(ctx)
}

func (m *MockModel) Check(ctx context.Context) (*domain.CheckReport, error) {
	if m.CheckFn == nil {
		panic("MockModel.CheckFn not set")
	}
	return m.CheckFn(ctx)
}

func (m *MockModel) Describe(ctx context.Context, id string) (*domain.Description, error) {
	if m.DescribeFn == nil {
		panic("MockModel.DescribeFn not set")
	}
	return m.DescribeFn(ctx, id)
}

func (m *MockModel) List(ctx context.Context, kind string) ([]domain.ListItem, error) {
	if m.ListFn == nil {
		panic("MockModel.ListFn not set")
	}
	return m.ListFn(ctx, kind)
}

func (m *MockModel) Glossaries(ctx context.Context, domainName string) ([]domain.GlossaryView, error) {
	if m.GlossariesFn == nil {
		panic("MockModel.GlossariesFn not set")
	}
	return m.GlossariesFn(ctx, domainName)
}

func (m *MockModel) Hash(ctx context.Context, id string) (*domain.HashView, error) {
	if m.HashFn == nil {
		panic("MockModel.HashFn not set")
	}
	return m.HashFn(ctx, id)
}

func (m *MockModel) DocumentKind(ctx context.Context, id string) (string, error) {
	if m.DocumentKindFn == nil {
		panic("MockModel.DocumentKindFn not set")
	}
	return m.DocumentKindFn(ctx, id)
}

func (m *MockModel) NewRule(ctx context.Context, in domain.NewRuleInput) (*domain.Created, error) {
	if m.NewRuleFn == nil {
		panic("MockModel.NewRuleFn not set")
	}
	return m.NewRuleFn(ctx, in)
}

func (m *MockModel) NewIngress(ctx context.Context, in domain.NewIngressInput) (*domain.Created, error) {
	if m.NewIngressFn == nil {
		panic("MockModel.NewIngressFn not set")
	}
	return m.NewIngressFn(ctx, in)
}

func (m *MockModel) NewDecision(ctx context.Context, in domain.NewDecisionInput) (*domain.Created, error) {
	if m.NewDecisionFn == nil {
		panic("MockModel.NewDecisionFn not set")
	}
	return m.NewDecisionFn(ctx, in)
}
