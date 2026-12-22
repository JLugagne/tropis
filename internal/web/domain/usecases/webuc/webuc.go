// Package webuc declares the inbound use-case ports of the web context.
package webuc

import (
	"context"

	"github.com/JLugagne/tropis/internal/web/domain"
)

// Queries read the local web views. They never mutate files.
type Queries interface {
	Overview(ctx context.Context) (*domain.Overview, error)
	ListDomains(ctx context.Context) ([]domain.DomainSummary, error)
	GetDomain(ctx context.Context, name string) (*domain.DomainDetail, error)
	ListRules(ctx context.Context) ([]domain.RuleSummary, error)
	GetRule(ctx context.Context, id string) (*domain.RuleDetail, error)
	ListIngresses(ctx context.Context) ([]domain.IngressSummary, error)
	GetIngress(ctx context.Context, id string) (*domain.IngressDetail, error)
	ListInbox(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error)
	GetInbox(ctx context.Context, id string) (*domain.InboxItem, error)
	ListDecisions(ctx context.Context) ([]domain.DecisionSummary, error)
	GetDecision(ctx context.Context, id string) (*domain.Decision, error)
	ListComments(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error)
	ListFiles(ctx context.Context) ([]domain.FileEntry, error)
	ReadFile(ctx context.Context, path string) (*domain.FileContent, error)
	Verify(ctx context.Context) (*domain.VerificationReport, error)
	Report(ctx context.Context, id string) (*domain.MappingReport, error)
}

// Commands apply review mutations, inbox and comment changes and file saves.
type Commands interface {
	ValidateRule(ctx context.Context, id string) (*domain.RuleDetail, error)
	RejectRule(ctx context.Context, id, reason string) (*domain.RuleDetail, error)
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
	SaveFile(ctx context.Context, in domain.FileSaveInput) (*domain.FileSaveResult, error)
}
