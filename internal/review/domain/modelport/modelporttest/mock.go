// Package modelporttest provides function-based test doubles for the
// modelport port. An unset func panics so unexpected calls surface.
package modelporttest

import (
	"context"

	"github.com/JLugagne/tropis/internal/review/domain"
	"github.com/JLugagne/tropis/internal/review/domain/modelport"
)

type MockModelPort struct {
	LoadFn           func(ctx context.Context) (*domain.Referential, error)
	CheckErrorsFn    func(ctx context.Context) ([]domain.CheckError, error)
	SaveRuleStateFn  func(ctx context.Context, state domain.RuleState) error
	SaveDecisionFn   func(ctx context.Context, d *domain.Decision) error
	SaveInboxItemFn  func(ctx context.Context, it *domain.InboxItem) error
	SaveCommentFn    func(ctx context.Context, c *domain.Comment) error
	CreateDecisionFn func(ctx context.Context, kind, title string) (*domain.Decision, error)
	FileExistsFn     func(ctx context.Context, relPath string) (bool, error)
}

var _ modelport.ModelPort = (*MockModelPort)(nil)

func (m *MockModelPort) Load(ctx context.Context) (*domain.Referential, error) {
	if m.LoadFn == nil {
		panic("MockModelPort.LoadFn not set")
	}
	return m.LoadFn(ctx)
}

func (m *MockModelPort) CheckErrors(ctx context.Context) ([]domain.CheckError, error) {
	if m.CheckErrorsFn == nil {
		panic("MockModelPort.CheckErrorsFn not set")
	}
	return m.CheckErrorsFn(ctx)
}

func (m *MockModelPort) SaveRuleState(ctx context.Context, state domain.RuleState) error {
	if m.SaveRuleStateFn == nil {
		panic("MockModelPort.SaveRuleStateFn not set")
	}
	return m.SaveRuleStateFn(ctx, state)
}

func (m *MockModelPort) SaveDecision(ctx context.Context, d *domain.Decision) error {
	if m.SaveDecisionFn == nil {
		panic("MockModelPort.SaveDecisionFn not set")
	}
	return m.SaveDecisionFn(ctx, d)
}

func (m *MockModelPort) SaveInboxItem(ctx context.Context, it *domain.InboxItem) error {
	if m.SaveInboxItemFn == nil {
		panic("MockModelPort.SaveInboxItemFn not set")
	}
	return m.SaveInboxItemFn(ctx, it)
}

func (m *MockModelPort) SaveComment(ctx context.Context, c *domain.Comment) error {
	if m.SaveCommentFn == nil {
		panic("MockModelPort.SaveCommentFn not set")
	}
	return m.SaveCommentFn(ctx, c)
}

func (m *MockModelPort) CreateDecision(ctx context.Context, kind, title string) (*domain.Decision, error) {
	if m.CreateDecisionFn == nil {
		panic("MockModelPort.CreateDecisionFn not set")
	}
	return m.CreateDecisionFn(ctx, kind, title)
}

func (m *MockModelPort) FileExists(ctx context.Context, relPath string) (bool, error) {
	if m.FileExistsFn == nil {
		panic("MockModelPort.FileExistsFn not set")
	}
	return m.FileExistsFn(ctx, relPath)
}
