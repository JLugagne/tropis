// Package reviewuc declares the inbound use-case ports of the review context.
package reviewuc

import (
	"context"

	"github.com/JLugagne/tropis/internal/review/domain"
)

// ReviewQueries read the review referential, the inbox, the decision records,
// the comments and the readiness report.
type ReviewQueries interface {
	ListInbox(ctx context.Context, filter domain.InboxFilter) ([]*domain.InboxItem, error)
	GetInbox(ctx context.Context, id string) (*domain.InboxItem, error)
	ListDecisions(ctx context.Context) ([]*domain.Decision, error)
	GetDecision(ctx context.Context, id string) (*domain.Decision, error)
	ListComments(ctx context.Context, filter domain.CommentFilter) ([]*domain.Comment, error)
	// Ready checks the named rule and its depends_on closure. An empty id
	// checks the repository scope.
	Ready(ctx context.Context, id string) (*domain.ReadyReport, error)
	// SyncCheck reports stale documents without writing.
	SyncCheck(ctx context.Context) (*domain.SyncReport, error)
}

// ReviewCommands record human review actions and manage inbox items, decision
// records, comments and sync reopenings.
type ReviewCommands interface {
	ValidateRule(ctx context.Context, id string) (*domain.RuleReview, error)
	RejectRule(ctx context.Context, id, reason string) (*domain.RuleReview, error)
	CreateDecision(ctx context.Context, in domain.CreateDecisionInput) (*domain.Decision, error)
	AcceptDecision(ctx context.Context, id string) (*domain.Decision, error)
	RejectDecision(ctx context.Context, id, reason string) (*domain.Decision, error)
	OpenInbox(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error)
	ReplyInbox(ctx context.Context, id string, in domain.ReplyInboxInput) (*domain.InboxItem, error)
	ResolveInbox(ctx context.Context, id string, in domain.ResolveInboxInput) (*domain.InboxItem, error)
	WontfixInbox(ctx context.Context, id string, in domain.WontfixInboxInput) (*domain.InboxItem, error)
	AddComment(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error)
	ReplyComment(ctx context.Context, id string, in domain.ReplyCommentInput) (*domain.Comment, error)
	ResolveComment(ctx context.Context, id string, in domain.ResolveCommentInput) (*domain.Comment, error)
	Sync(ctx context.Context) (*domain.SyncReport, error)
}
