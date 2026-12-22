// Package reportport declares the CLI port toward the review context.
package reportport

import (
	"context"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

// Review is implemented by the CLI review bridge.
type Review interface {
	Ready(ctx context.Context, id string) (*domain.ReadyReport, error)
	SyncCheck(ctx context.Context) (*domain.SyncReport, error)
	Sync(ctx context.Context) (*domain.SyncReport, error)
	ListInbox(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error)
	GetInbox(ctx context.Context, id string) (*domain.InboxItem, error)
	OpenInbox(ctx context.Context, in domain.InboxOpenInput) (*domain.InboxItem, error)
	ReplyInbox(ctx context.Context, id string, in domain.InboxReplyInput) (*domain.InboxItem, error)
	ResolveInbox(ctx context.Context, id string, in domain.InboxResolveInput) (*domain.InboxItem, error)
	WontfixInbox(ctx context.Context, id string, in domain.InboxWontfixInput) (*domain.InboxItem, error)
	ListComments(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error)
	AddComment(ctx context.Context, in domain.CommentAddInput) (*domain.Comment, error)
	ReplyComment(ctx context.Context, id string, in domain.CommentReplyInput) (*domain.Comment, error)
	ResolveComment(ctx context.Context, id string, in domain.CommentResolveInput) (*domain.Comment, error)
	ValidateRule(ctx context.Context, id string) (*domain.ValidateResult, error)
	RejectRule(ctx context.Context, id, reason string) (*domain.ValidateResult, error)
	AcceptDecision(ctx context.Context, id string) (*domain.ValidateResult, error)
	RejectDecision(ctx context.Context, id, reason string) (*domain.ValidateResult, error)
}
