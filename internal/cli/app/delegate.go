package app

import (
	"context"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

func (a *App) Describe(ctx context.Context, id string) (*domain.Description, error) {
	return a.model.Describe(ctx, id)
}

func (a *App) List(ctx context.Context, kind string) ([]domain.ListItem, error) {
	return a.model.List(ctx, kind)
}

func (a *App) Glossaries(ctx context.Context, domainName string) ([]domain.GlossaryView, error) {
	return a.model.Glossaries(ctx, domainName)
}

func (a *App) Check(ctx context.Context) (*domain.CheckReport, error) {
	return a.model.Check(ctx)
}

func (a *App) Ready(ctx context.Context, id string) (*domain.ReadyReport, error) {
	return a.review.Ready(ctx, id)
}

func (a *App) Verify(ctx context.Context) (*domain.VerifyReport, error) {
	return a.trace.Verify(ctx)
}

func (a *App) Report(ctx context.Context, id string) (*domain.MappingReport, error) {
	return a.trace.Report(ctx, id)
}

func (a *App) Hash(ctx context.Context, id string) (*domain.HashView, error) {
	return a.model.Hash(ctx, id)
}

func (a *App) InboxList(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
	return a.review.ListInbox(ctx, filter)
}

func (a *App) InboxShow(ctx context.Context, id string) (*domain.InboxItem, error) {
	return a.review.GetInbox(ctx, id)
}

func (a *App) CommentList(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) {
	return a.review.ListComments(ctx, filter)
}

func (a *App) SyncCheck(ctx context.Context) (*domain.SyncReport, error) {
	return a.review.SyncCheck(ctx)
}

func (a *App) NewRule(ctx context.Context, in domain.NewRuleInput) (*domain.Created, error) {
	return a.model.NewRule(ctx, in)
}

func (a *App) NewIngress(ctx context.Context, in domain.NewIngressInput) (*domain.Created, error) {
	return a.model.NewIngress(ctx, in)
}

func (a *App) NewDecision(ctx context.Context, in domain.NewDecisionInput) (*domain.Created, error) {
	return a.model.NewDecision(ctx, in)
}

func (a *App) Validate(ctx context.Context, id string) (*domain.ValidateResult, error) {
	kind, err := a.model.DocumentKind(ctx, id)
	if err != nil {
		return nil, err
	}
	switch kind {
	case "decision":
		return a.review.AcceptDecision(ctx, id)
	case "rule":
		return a.review.ValidateRule(ctx, id)
	default:
		return nil, domain.Wrap(domain.ErrValidation, "UNSUPPORTED_DOCUMENT", "validate accepts a rule or decision record identifier")
	}
}

func (a *App) Reject(ctx context.Context, id, reason string) (*domain.ValidateResult, error) {
	kind, err := a.model.DocumentKind(ctx, id)
	if err != nil {
		return nil, err
	}
	switch kind {
	case "decision":
		return a.review.RejectDecision(ctx, id, reason)
	case "rule":
		return a.review.RejectRule(ctx, id, reason)
	default:
		return nil, domain.Wrap(domain.ErrValidation, "UNSUPPORTED_DOCUMENT", "reject accepts a rule or decision record identifier")
	}
}

func (a *App) Ack(ctx context.Context, target, file string) (*domain.AckResult, error) {
	return a.trace.Ack(ctx, target, file)
}

func (a *App) Sync(ctx context.Context) (*domain.SyncReport, error) {
	return a.review.Sync(ctx)
}

func (a *App) InboxOpen(ctx context.Context, in domain.InboxOpenInput) (*domain.InboxItem, error) {
	return a.review.OpenInbox(ctx, in)
}

func (a *App) InboxReply(ctx context.Context, id string, in domain.InboxReplyInput) (*domain.InboxItem, error) {
	return a.review.ReplyInbox(ctx, id, in)
}

func (a *App) InboxResolve(ctx context.Context, id string, in domain.InboxResolveInput) (*domain.InboxItem, error) {
	return a.review.ResolveInbox(ctx, id, in)
}

func (a *App) InboxWontfix(ctx context.Context, id string, in domain.InboxWontfixInput) (*domain.InboxItem, error) {
	return a.review.WontfixInbox(ctx, id, in)
}

func (a *App) CommentAdd(ctx context.Context, in domain.CommentAddInput) (*domain.Comment, error) {
	return a.review.AddComment(ctx, in)
}

func (a *App) CommentReply(ctx context.Context, id string, in domain.CommentReplyInput) (*domain.Comment, error) {
	return a.review.ReplyComment(ctx, id, in)
}

func (a *App) CommentResolve(ctx context.Context, id string, in domain.CommentResolveInput) (*domain.Comment, error) {
	return a.review.ResolveComment(ctx, id, in)
}

func (a *App) Serve(ctx context.Context, in domain.ServeInput) error {
	return a.server.Serve(ctx, in)
}

func (a *App) Pages(ctx context.Context, in domain.PagesInput) (*domain.PagesReport, error) {
	if a.pages == nil {
		return nil, domain.Wrap(domain.ErrUsage, "PAGES_UNAVAILABLE", "the static site exporter is not configured")
	}
	return a.pages.Generate(ctx, in)
}

func (a *App) Lsp(ctx context.Context, in domain.LspInput) (int, error) {
	if a.lsp == nil {
		return 0, domain.Wrap(domain.ErrUsage, "LSP_UNAVAILABLE", "the language server is not configured")
	}
	return a.lsp.Serve(ctx, in)
}
