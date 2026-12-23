// Package reviewporttest provides function-based test doubles for the
// reviewport port. An unset func panics so unexpected calls surface.
package reviewporttest

import (
	"context"

	"github.com/JLugagne/tropis/internal/web/domain"
	"github.com/JLugagne/tropis/internal/web/domain/reviewport"
)

// MockReview is a function-field double of reviewport.Review.
type MockReview struct {
	ListInboxFn      func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error)
	GetInboxFn       func(ctx context.Context, id string) (*domain.InboxItem, error)
	ListDecisionsFn  func(ctx context.Context) ([]domain.Decision, error)
	GetDecisionFn    func(ctx context.Context, id string) (*domain.Decision, error)
	ListCommentsFn   func(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error)
	ValidateRuleFn   func(ctx context.Context, id string) (*domain.RuleReview, error)
	RejectRuleFn     func(ctx context.Context, id, reason string) (*domain.RuleReview, error)
	CreateDecisionFn func(ctx context.Context, kind, title string) (*domain.Decision, error)
	AcceptDecisionFn func(ctx context.Context, id string) (*domain.Decision, error)
	RejectDecisionFn func(ctx context.Context, id, reason string) (*domain.Decision, error)
	OpenInboxFn      func(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error)
	ReplyInboxFn     func(ctx context.Context, id string, in domain.ReplyInboxInput) (*domain.InboxItem, error)
	ResolveInboxFn   func(ctx context.Context, id string, in domain.ResolveInboxInput) (*domain.InboxItem, error)
	WontfixInboxFn   func(ctx context.Context, id string, in domain.WontfixInboxInput) (*domain.InboxItem, error)
	AddCommentFn     func(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error)
	ReplyCommentFn   func(ctx context.Context, id string, in domain.ReplyCommentInput) (*domain.Comment, error)
	ResolveCommentFn func(ctx context.Context, id string, in domain.ResolveCommentInput) (*domain.Comment, error)
	SyncFn           func(ctx context.Context) error
}

var _ reviewport.Review = (*MockReview)(nil)

func (m *MockReview) ListInbox(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
	if m.ListInboxFn == nil {
		panic("MockReview.ListInboxFn not set")
	}
	return m.ListInboxFn(ctx, filter)
}

func (m *MockReview) GetInbox(ctx context.Context, id string) (*domain.InboxItem, error) {
	if m.GetInboxFn == nil {
		panic("MockReview.GetInboxFn not set")
	}
	return m.GetInboxFn(ctx, id)
}

func (m *MockReview) ListDecisions(ctx context.Context) ([]domain.Decision, error) {
	if m.ListDecisionsFn == nil {
		panic("MockReview.ListDecisionsFn not set")
	}
	return m.ListDecisionsFn(ctx)
}

func (m *MockReview) GetDecision(ctx context.Context, id string) (*domain.Decision, error) {
	if m.GetDecisionFn == nil {
		panic("MockReview.GetDecisionFn not set")
	}
	return m.GetDecisionFn(ctx, id)
}

func (m *MockReview) ListComments(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) {
	if m.ListCommentsFn == nil {
		panic("MockReview.ListCommentsFn not set")
	}
	return m.ListCommentsFn(ctx, filter)
}

func (m *MockReview) ValidateRule(ctx context.Context, id string) (*domain.RuleReview, error) {
	if m.ValidateRuleFn == nil {
		panic("MockReview.ValidateRuleFn not set")
	}
	return m.ValidateRuleFn(ctx, id)
}

func (m *MockReview) RejectRule(ctx context.Context, id, reason string) (*domain.RuleReview, error) {
	if m.RejectRuleFn == nil {
		panic("MockReview.RejectRuleFn not set")
	}
	return m.RejectRuleFn(ctx, id, reason)
}

func (m *MockReview) CreateDecision(ctx context.Context, kind, title string) (*domain.Decision, error) {
	if m.CreateDecisionFn == nil {
		panic("MockReview.CreateDecisionFn not set")
	}
	return m.CreateDecisionFn(ctx, kind, title)
}

func (m *MockReview) AcceptDecision(ctx context.Context, id string) (*domain.Decision, error) {
	if m.AcceptDecisionFn == nil {
		panic("MockReview.AcceptDecisionFn not set")
	}
	return m.AcceptDecisionFn(ctx, id)
}

func (m *MockReview) RejectDecision(ctx context.Context, id, reason string) (*domain.Decision, error) {
	if m.RejectDecisionFn == nil {
		panic("MockReview.RejectDecisionFn not set")
	}
	return m.RejectDecisionFn(ctx, id, reason)
}

func (m *MockReview) OpenInbox(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error) {
	if m.OpenInboxFn == nil {
		panic("MockReview.OpenInboxFn not set")
	}
	return m.OpenInboxFn(ctx, in)
}

func (m *MockReview) ReplyInbox(ctx context.Context, id string, in domain.ReplyInboxInput) (*domain.InboxItem, error) {
	if m.ReplyInboxFn == nil {
		panic("MockReview.ReplyInboxFn not set")
	}
	return m.ReplyInboxFn(ctx, id, in)
}

func (m *MockReview) ResolveInbox(ctx context.Context, id string, in domain.ResolveInboxInput) (*domain.InboxItem, error) {
	if m.ResolveInboxFn == nil {
		panic("MockReview.ResolveInboxFn not set")
	}
	return m.ResolveInboxFn(ctx, id, in)
}

func (m *MockReview) WontfixInbox(ctx context.Context, id string, in domain.WontfixInboxInput) (*domain.InboxItem, error) {
	if m.WontfixInboxFn == nil {
		panic("MockReview.WontfixInboxFn not set")
	}
	return m.WontfixInboxFn(ctx, id, in)
}

func (m *MockReview) AddComment(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error) {
	if m.AddCommentFn == nil {
		panic("MockReview.AddCommentFn not set")
	}
	return m.AddCommentFn(ctx, in)
}

func (m *MockReview) ReplyComment(ctx context.Context, id string, in domain.ReplyCommentInput) (*domain.Comment, error) {
	if m.ReplyCommentFn == nil {
		panic("MockReview.ReplyCommentFn not set")
	}
	return m.ReplyCommentFn(ctx, id, in)
}

func (m *MockReview) ResolveComment(ctx context.Context, id string, in domain.ResolveCommentInput) (*domain.Comment, error) {
	if m.ResolveCommentFn == nil {
		panic("MockReview.ResolveCommentFn not set")
	}
	return m.ResolveCommentFn(ctx, id, in)
}

func (m *MockReview) Sync(ctx context.Context) error {
	if m.SyncFn == nil {
		panic("MockReview.SyncFn not set")
	}
	return m.SyncFn(ctx)
}
