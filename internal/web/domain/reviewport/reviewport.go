// Package reviewport declares the outbound port from the web context to the
// review context. The bridge adapter implements it on top of the review use
// cases.
package reviewport

import (
	"context"

	"github.com/JLugagne/tropis/internal/web/domain"
)

// Review reads and mutates inbox items, decision records, comments and rule
// review state. Methods return domain.ErrNotFound, domain.ErrValidation or
// domain.ErrConflict on failure.
type Review interface {
	ListInbox(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error)
	GetInbox(ctx context.Context, id string) (*domain.InboxItem, error)
	ListDecisions(ctx context.Context) ([]domain.Decision, error)
	GetDecision(ctx context.Context, id string) (*domain.Decision, error)
	ListComments(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error)

	ValidateRule(ctx context.Context, id string) (*domain.RuleReview, error)
	RejectRule(ctx context.Context, id, reason string) (*domain.RuleReview, error)
	CreateDecision(ctx context.Context, kind, title string) (*domain.Decision, error)
	AcceptDecision(ctx context.Context, id string) (*domain.Decision, error)
	RejectDecision(ctx context.Context, id, reason string) (*domain.Decision, error)
	OpenInbox(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error)
	ReplyInbox(ctx context.Context, id string, in domain.ReplyInboxInput) (*domain.InboxItem, error)
	ResolveInbox(ctx context.Context, id string, in domain.ResolveInboxInput) (*domain.InboxItem, error)
	WontfixInbox(ctx context.Context, id string, in domain.WontfixInboxInput) (*domain.InboxItem, error)
	AddComment(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error)
	ReplyComment(ctx context.Context, id string, in domain.ReplyCommentInput) (*domain.Comment, error)
	ResolveComment(ctx context.Context, id string, in domain.ResolveCommentInput) (*domain.Comment, error)
	Sync(ctx context.Context) error
}
