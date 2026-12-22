// Package reportporttest provides function-based test doubles for reportport.
package reportporttest

import (
	"context"

	"github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/reportport"
)

type MockReview struct {
	ReadyFn          func(ctx context.Context, id string) (*domain.ReadyReport, error)
	SyncCheckFn      func(ctx context.Context) (*domain.SyncReport, error)
	SyncFn           func(ctx context.Context) (*domain.SyncReport, error)
	ListInboxFn      func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error)
	GetInboxFn       func(ctx context.Context, id string) (*domain.InboxItem, error)
	OpenInboxFn      func(ctx context.Context, in domain.InboxOpenInput) (*domain.InboxItem, error)
	ReplyInboxFn     func(ctx context.Context, id string, in domain.InboxReplyInput) (*domain.InboxItem, error)
	ResolveInboxFn   func(ctx context.Context, id string, in domain.InboxResolveInput) (*domain.InboxItem, error)
	WontfixInboxFn   func(ctx context.Context, id string, in domain.InboxWontfixInput) (*domain.InboxItem, error)
	ListCommentsFn   func(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error)
	AddCommentFn     func(ctx context.Context, in domain.CommentAddInput) (*domain.Comment, error)
	ReplyCommentFn   func(ctx context.Context, id string, in domain.CommentReplyInput) (*domain.Comment, error)
	ResolveCommentFn func(ctx context.Context, id string, in domain.CommentResolveInput) (*domain.Comment, error)
	ValidateRuleFn   func(ctx context.Context, id string) (*domain.ValidateResult, error)
	RejectRuleFn     func(ctx context.Context, id, reason string) (*domain.ValidateResult, error)
	AcceptDecisionFn func(ctx context.Context, id string) (*domain.ValidateResult, error)
	RejectDecisionFn func(ctx context.Context, id, reason string) (*domain.ValidateResult, error)
}

var _ reportport.Review = (*MockReview)(nil)

func (m *MockReview) Ready(ctx context.Context, id string) (*domain.ReadyReport, error) {
	if m.ReadyFn == nil {
		panic("MockReview.ReadyFn not set")
	}
	return m.ReadyFn(ctx, id)
}

func (m *MockReview) SyncCheck(ctx context.Context) (*domain.SyncReport, error) {
	if m.SyncCheckFn == nil {
		panic("MockReview.SyncCheckFn not set")
	}
	return m.SyncCheckFn(ctx)
}

func (m *MockReview) Sync(ctx context.Context) (*domain.SyncReport, error) {
	if m.SyncFn == nil {
		panic("MockReview.SyncFn not set")
	}
	return m.SyncFn(ctx)
}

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

func (m *MockReview) OpenInbox(ctx context.Context, in domain.InboxOpenInput) (*domain.InboxItem, error) {
	if m.OpenInboxFn == nil {
		panic("MockReview.OpenInboxFn not set")
	}
	return m.OpenInboxFn(ctx, in)
}

func (m *MockReview) ReplyInbox(ctx context.Context, id string, in domain.InboxReplyInput) (*domain.InboxItem, error) {
	if m.ReplyInboxFn == nil {
		panic("MockReview.ReplyInboxFn not set")
	}
	return m.ReplyInboxFn(ctx, id, in)
}

func (m *MockReview) ResolveInbox(ctx context.Context, id string, in domain.InboxResolveInput) (*domain.InboxItem, error) {
	if m.ResolveInboxFn == nil {
		panic("MockReview.ResolveInboxFn not set")
	}
	return m.ResolveInboxFn(ctx, id, in)
}

func (m *MockReview) WontfixInbox(ctx context.Context, id string, in domain.InboxWontfixInput) (*domain.InboxItem, error) {
	if m.WontfixInboxFn == nil {
		panic("MockReview.WontfixInboxFn not set")
	}
	return m.WontfixInboxFn(ctx, id, in)
}

func (m *MockReview) ListComments(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) {
	if m.ListCommentsFn == nil {
		panic("MockReview.ListCommentsFn not set")
	}
	return m.ListCommentsFn(ctx, filter)
}

func (m *MockReview) AddComment(ctx context.Context, in domain.CommentAddInput) (*domain.Comment, error) {
	if m.AddCommentFn == nil {
		panic("MockReview.AddCommentFn not set")
	}
	return m.AddCommentFn(ctx, in)
}

func (m *MockReview) ReplyComment(ctx context.Context, id string, in domain.CommentReplyInput) (*domain.Comment, error) {
	if m.ReplyCommentFn == nil {
		panic("MockReview.ReplyCommentFn not set")
	}
	return m.ReplyCommentFn(ctx, id, in)
}

func (m *MockReview) ResolveComment(ctx context.Context, id string, in domain.CommentResolveInput) (*domain.Comment, error) {
	if m.ResolveCommentFn == nil {
		panic("MockReview.ResolveCommentFn not set")
	}
	return m.ResolveCommentFn(ctx, id, in)
}

func (m *MockReview) ValidateRule(ctx context.Context, id string) (*domain.ValidateResult, error) {
	if m.ValidateRuleFn == nil {
		panic("MockReview.ValidateRuleFn not set")
	}
	return m.ValidateRuleFn(ctx, id)
}

func (m *MockReview) RejectRule(ctx context.Context, id, reason string) (*domain.ValidateResult, error) {
	if m.RejectRuleFn == nil {
		panic("MockReview.RejectRuleFn not set")
	}
	return m.RejectRuleFn(ctx, id, reason)
}

func (m *MockReview) AcceptDecision(ctx context.Context, id string) (*domain.ValidateResult, error) {
	if m.AcceptDecisionFn == nil {
		panic("MockReview.AcceptDecisionFn not set")
	}
	return m.AcceptDecisionFn(ctx, id)
}

func (m *MockReview) RejectDecision(ctx context.Context, id, reason string) (*domain.ValidateResult, error) {
	if m.RejectDecisionFn == nil {
		panic("MockReview.RejectDecisionFn not set")
	}
	return m.RejectDecisionFn(ctx, id, reason)
}
