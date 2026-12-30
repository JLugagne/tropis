// Package cliuc declares the inbound use-case ports of the CLI context.
package cliuc

import (
	"context"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

// Queries read from the referential and return reports.
type Queries interface {
	Describe(ctx context.Context, id string) (*domain.Description, error)
	List(ctx context.Context, kind string) ([]domain.ListItem, error)
	Glossaries(ctx context.Context, domain string) ([]domain.GlossaryView, error)
	Check(ctx context.Context) (*domain.CheckReport, error)
	Ready(ctx context.Context, id string) (*domain.ReadyReport, error)
	Verify(ctx context.Context) (*domain.VerifyReport, error)
	Report(ctx context.Context, id string) (*domain.MappingReport, error)
	Hash(ctx context.Context, id string) (*domain.HashView, error)
	InboxList(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error)
	InboxShow(ctx context.Context, id string) (*domain.InboxItem, error)
	CommentList(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error)
	SyncCheck(ctx context.Context) (*domain.SyncReport, error)
	SkillText(ctx context.Context) string
	Version(ctx context.Context) domain.VersionInfo
}

// Commands change the referential or run a process.
type Commands interface {
	Init(ctx context.Context, in domain.InitInput) (*domain.InitReport, error)
	InstallSkill(ctx context.Context, in domain.InstallSkillInput) (*domain.SkillReport, error)
	NewRule(ctx context.Context, in domain.NewRuleInput) (*domain.Created, error)
	NewIngress(ctx context.Context, in domain.NewIngressInput) (*domain.Created, error)
	NewDecision(ctx context.Context, in domain.NewDecisionInput) (*domain.Created, error)
	Validate(ctx context.Context, id string) (*domain.ValidateResult, error)
	Reject(ctx context.Context, id, reason string) (*domain.ValidateResult, error)
	Ack(ctx context.Context, target, file string) (*domain.AckResult, error)
	Sync(ctx context.Context) (*domain.SyncReport, error)
	InboxOpen(ctx context.Context, in domain.InboxOpenInput) (*domain.InboxItem, error)
	InboxReply(ctx context.Context, id string, in domain.InboxReplyInput) (*domain.InboxItem, error)
	InboxResolve(ctx context.Context, id string, in domain.InboxResolveInput) (*domain.InboxItem, error)
	InboxWontfix(ctx context.Context, id string, in domain.InboxWontfixInput) (*domain.InboxItem, error)
	CommentAdd(ctx context.Context, in domain.CommentAddInput) (*domain.Comment, error)
	CommentReply(ctx context.Context, id string, in domain.CommentReplyInput) (*domain.Comment, error)
	CommentResolve(ctx context.Context, id string, in domain.CommentResolveInput) (*domain.Comment, error)
	Serve(ctx context.Context, in domain.ServeInput) error
	Pages(ctx context.Context, in domain.PagesInput) (*domain.PagesReport, error)
	Lsp(ctx context.Context, in domain.LspInput) (int, error)
	Upgrade(ctx context.Context, in domain.UpgradeInput) (*domain.UpgradeReport, error)
}
