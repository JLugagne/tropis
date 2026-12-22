package app

import (
	"context"

	"github.com/JLugagne/tropis/internal/web/domain"
)

const (
	authorHuman = "human"
	authorAgent = "agent"
)

func defaultHuman(value string) string {
	if value == "" {
		return authorHuman
	}
	return value
}

// ValidateRule validates a rule and returns its updated detail.
func (a *App) ValidateRule(ctx context.Context, id string) (*domain.RuleDetail, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, err := a.review.ValidateRule(ctx, id); err != nil {
		return nil, err
	}
	return a.GetRule(ctx, id)
}

// RejectRule rejects a rule with a reason and returns its updated detail.
func (a *App) RejectRule(ctx context.Context, id, reason string) (*domain.RuleDetail, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, err := a.review.RejectRule(ctx, id, reason); err != nil {
		return nil, err
	}
	return a.GetRule(ctx, id)
}

// CreateDecision creates a proposed decision record and returns its detail.
func (a *App) CreateDecision(ctx context.Context, kind, title string) (*domain.Decision, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.review.CreateDecision(ctx, kind, title)
	if err != nil {
		return nil, err
	}
	return a.buildDecisionDetail(ctx, *d)
}

// AcceptDecision accepts a decision record and returns its updated detail.
func (a *App) AcceptDecision(ctx context.Context, id string) (*domain.Decision, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.review.AcceptDecision(ctx, id)
	if err != nil {
		return nil, err
	}
	return a.buildDecisionDetail(ctx, *d)
}

// RejectDecision rejects a decision record and returns its updated detail.
func (a *App) RejectDecision(ctx context.Context, id, reason string) (*domain.Decision, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.review.RejectDecision(ctx, id, reason)
	if err != nil {
		return nil, err
	}
	return a.buildDecisionDetail(ctx, *d)
}

// OpenInbox opens a new inbox item.
func (a *App) OpenInbox(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	in.OpenedBy = defaultHuman(in.OpenedBy)
	in.AssignedTo = defaultHuman(in.AssignedTo)
	return a.review.OpenInbox(ctx, in)
}

// ReplyInbox appends a reply to an inbox item.
func (a *App) ReplyInbox(ctx context.Context, id string, in domain.ReplyInboxInput) (*domain.InboxItem, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	in.By = defaultHuman(in.By)
	return a.review.ReplyInbox(ctx, id, in)
}

// ResolveInbox resolves an inbox item.
func (a *App) ResolveInbox(ctx context.Context, id string, in domain.ResolveInboxInput) (*domain.InboxItem, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	in.By = defaultHuman(in.By)
	return a.review.ResolveInbox(ctx, id, in)
}

// WontfixInbox closes an inbox item as wontfix.
func (a *App) WontfixInbox(ctx context.Context, id string, in domain.WontfixInboxInput) (*domain.InboxItem, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	in.By = defaultHuman(in.By)
	return a.review.WontfixInbox(ctx, id, in)
}

// AddComment creates an open comment.
func (a *App) AddComment(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	in.Author = defaultHuman(in.Author)
	return a.review.AddComment(ctx, in)
}

// ReplyComment appends a reply to a comment.
func (a *App) ReplyComment(ctx context.Context, id string, in domain.ReplyCommentInput) (*domain.Comment, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	in.By = defaultHuman(in.By)
	return a.review.ReplyComment(ctx, id, in)
}

// ResolveComment resolves a comment with an optional final reply.
func (a *App) ResolveComment(ctx context.Context, id string, in domain.ResolveCommentInput) (*domain.Comment, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	in.By = defaultHuman(in.By)
	return a.review.ResolveComment(ctx, id, in)
}
