// Package reviewadapter is the anti-corruption layer between the web context
// and the review context. It implements web's review port on top of the review
// use-case ports, translating types and errors in both directions.
package reviewadapter

import (
	"context"
	"errors"

	reviewdomain "github.com/JLugagne/tropis/internal/review/domain"
	"github.com/JLugagne/tropis/internal/review/domain/usecases/reviewuc"
	"github.com/JLugagne/tropis/internal/web/domain"
	"github.com/JLugagne/tropis/internal/web/domain/reviewport"
)

// Adapter is safe for concurrent use.
type Adapter struct {
	queries  reviewuc.ReviewQueries
	commands reviewuc.ReviewCommands
}

var _ reviewport.Review = (*Adapter)(nil)

// New builds the review adapter from the review use-case ports.
func New(queries reviewuc.ReviewQueries, commands reviewuc.ReviewCommands) *Adapter {
	return &Adapter{queries: queries, commands: commands}
}

// ListInbox returns the inbox items that match filter.
func (a *Adapter) ListInbox(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
	items, err := a.queries.ListInbox(ctx, reviewdomain.InboxFilter{
		Status:   filter.Status,
		Assigned: filter.Assigned,
		Blocking: filter.Blocking,
	})
	if err != nil {
		return nil, translateError(err)
	}
	out := make([]domain.InboxItem, 0, len(items))
	for _, item := range items {
		out = append(out, convertInboxItem(item))
	}
	return out, nil
}

// GetInbox returns one inbox item.
func (a *Adapter) GetInbox(ctx context.Context, id string) (*domain.InboxItem, error) {
	item, err := a.queries.GetInbox(ctx, id)
	if err != nil {
		return nil, translateError(err)
	}
	out := convertInboxItem(item)
	return &out, nil
}

// ListDecisions returns every decision record.
func (a *Adapter) ListDecisions(ctx context.Context) ([]domain.Decision, error) {
	items, err := a.queries.ListDecisions(ctx)
	if err != nil {
		return nil, translateError(err)
	}
	out := make([]domain.Decision, 0, len(items))
	for _, item := range items {
		out = append(out, convertDecision(item))
	}
	return out, nil
}

// GetDecision returns one decision record.
func (a *Adapter) GetDecision(ctx context.Context, id string) (*domain.Decision, error) {
	item, err := a.queries.GetDecision(ctx, id)
	if err != nil {
		return nil, translateError(err)
	}
	out := convertDecision(item)
	return &out, nil
}

// ListComments returns the comments that match filter.
func (a *Adapter) ListComments(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) {
	items, err := a.queries.ListComments(ctx, reviewdomain.CommentFilter{
		Target: filter.Target,
		Status: filter.Status,
	})
	if err != nil {
		return nil, translateError(err)
	}
	out := make([]domain.Comment, 0, len(items))
	for _, item := range items {
		out = append(out, convertComment(item))
	}
	return out, nil
}

// ValidateRule records a human validation of a rule.
func (a *Adapter) ValidateRule(ctx context.Context, id string) (*domain.RuleReview, error) {
	result, err := a.commands.ValidateRule(ctx, id)
	if err != nil {
		return nil, translateError(err)
	}
	return convertRuleReview(result), nil
}

// RejectRule rejects a rule with a reason.
func (a *Adapter) RejectRule(ctx context.Context, id, reason string) (*domain.RuleReview, error) {
	result, err := a.commands.RejectRule(ctx, id, reason)
	if err != nil {
		return nil, translateError(err)
	}
	return convertRuleReview(result), nil
}

// CreateDecision creates a proposed decision record.
func (a *Adapter) CreateDecision(ctx context.Context, kind, title string) (*domain.Decision, error) {
	item, err := a.commands.CreateDecision(ctx, reviewdomain.CreateDecisionInput{Kind: kind, Title: title})
	if err != nil {
		return nil, translateError(err)
	}
	out := convertDecision(item)
	return &out, nil
}

// AcceptDecision accepts a decision record.
func (a *Adapter) AcceptDecision(ctx context.Context, id string) (*domain.Decision, error) {
	item, err := a.commands.AcceptDecision(ctx, id)
	if err != nil {
		return nil, translateError(err)
	}
	out := convertDecision(item)
	return &out, nil
}

// RejectDecision rejects a decision record with a reason.
func (a *Adapter) RejectDecision(ctx context.Context, id, reason string) (*domain.Decision, error) {
	item, err := a.commands.RejectDecision(ctx, id, reason)
	if err != nil {
		return nil, translateError(err)
	}
	out := convertDecision(item)
	return &out, nil
}

// OpenInbox opens a new inbox item.
func (a *Adapter) OpenInbox(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error) {
	options := make([]reviewdomain.Option, 0, len(in.Options))
	for _, option := range in.Options {
		options = append(options, reviewdomain.Option{
			ID:          option.ID,
			Text:        option.Text,
			Consequence: option.Consequence,
			Recommended: option.Recommended,
		})
	}
	item, err := a.commands.OpenInbox(ctx, reviewdomain.OpenInboxInput{
		Kind:       in.Kind,
		Targets:    append([]string(nil), in.Targets...),
		Blocking:   in.Blocking,
		OpenedBy:   in.OpenedBy,
		AssignedTo: in.AssignedTo,
		Title:      in.Title,
		Text:       in.Text,
		Severity:   in.Severity,
		Evidence:   append([]string(nil), in.Evidence...),
		Options:    options,
	})
	if err != nil {
		return nil, translateError(err)
	}
	out := convertInboxItem(item)
	return &out, nil
}

// ReplyInbox appends a reply to an inbox item.
func (a *Adapter) ReplyInbox(ctx context.Context, id string, in domain.ReplyInboxInput) (*domain.InboxItem, error) {
	item, err := a.commands.ReplyInbox(ctx, id, reviewdomain.ReplyInboxInput{
		By:       in.By,
		Text:     in.Text,
		Decision: in.Decision,
	})
	if err != nil {
		return nil, translateError(err)
	}
	out := convertInboxItem(item)
	return &out, nil
}

// ResolveInbox resolves an inbox item.
func (a *Adapter) ResolveInbox(ctx context.Context, id string, in domain.ResolveInboxInput) (*domain.InboxItem, error) {
	item, err := a.commands.ResolveInbox(ctx, id, reviewdomain.ResolveInboxInput{
		By:       in.By,
		Action:   in.Action,
		Ref:      in.Ref,
		Text:     in.Text,
		Decision: in.Decision,
	})
	if err != nil {
		return nil, translateError(err)
	}
	out := convertInboxItem(item)
	return &out, nil
}

// WontfixInbox closes an inbox item as wontfix.
func (a *Adapter) WontfixInbox(ctx context.Context, id string, in domain.WontfixInboxInput) (*domain.InboxItem, error) {
	item, err := a.commands.WontfixInbox(ctx, id, reviewdomain.WontfixInboxInput{
		By:   in.By,
		Text: in.Text,
	})
	if err != nil {
		return nil, translateError(err)
	}
	out := convertInboxItem(item)
	return &out, nil
}

// AddComment creates an open comment.
func (a *Adapter) AddComment(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error) {
	comment, err := a.commands.AddComment(ctx, reviewdomain.AddCommentInput{
		Target: in.Target,
		Author: in.Author,
		Text:   in.Text,
	})
	if err != nil {
		return nil, translateError(err)
	}
	out := convertComment(comment)
	return &out, nil
}

// ReplyComment appends a reply to a comment.
func (a *Adapter) ReplyComment(ctx context.Context, id string, in domain.ReplyCommentInput) (*domain.Comment, error) {
	comment, err := a.commands.ReplyComment(ctx, id, reviewdomain.ReplyCommentInput{
		By:   in.By,
		Text: in.Text,
	})
	if err != nil {
		return nil, translateError(err)
	}
	out := convertComment(comment)
	return &out, nil
}

// ResolveComment resolves a comment with an optional final reply.
func (a *Adapter) ResolveComment(ctx context.Context, id string, in domain.ResolveCommentInput) (*domain.Comment, error) {
	comment, err := a.commands.ResolveComment(ctx, id, reviewdomain.ResolveCommentInput{
		By:   in.By,
		Text: in.Text,
	})
	if err != nil {
		return nil, translateError(err)
	}
	out := convertComment(comment)
	return &out, nil
}

// Sync reopens stale validated rules and accepted decisions after a glossary or
// external edit.
func (a *Adapter) Sync(ctx context.Context) error {
	_, err := a.commands.Sync(ctx)
	return translateError(err)
}

func convertRuleReview(in *reviewdomain.RuleReview) *domain.RuleReview {
	if in == nil {
		return nil
	}
	return &domain.RuleReview{
		ID:            in.ID,
		Status:        in.Status,
		Rev:           in.Rev,
		ValidatedHash: in.ValidatedHash,
		GlossaryHash:  in.GlossaryHash,
	}
}

func convertInboxItem(in *reviewdomain.InboxItem) domain.InboxItem {
	if in == nil {
		return domain.InboxItem{}
	}
	data := in.Data()
	options := make([]domain.InboxOption, 0, len(data.Options))
	for _, option := range data.Options {
		options = append(options, domain.InboxOption{
			ID:          option.ID,
			Text:        option.Text,
			Consequence: option.Consequence,
			Recommended: option.Recommended,
		})
	}
	thread := make([]domain.ThreadEntry, 0, len(data.Thread))
	for _, entry := range data.Thread {
		thread = append(thread, domain.ThreadEntry{By: entry.By, At: entry.At, Text: entry.Text})
	}
	var resolution *domain.Resolution
	if data.Resolution != nil {
		resolution = &domain.Resolution{Action: data.Resolution.Action, Ref: data.Resolution.Ref}
	}
	return domain.InboxItem{
		ID:         data.ID,
		Kind:       data.Kind,
		Target:     append([]string(nil), data.Targets...),
		Status:     data.Status,
		Blocking:   data.Blocking,
		OpenedBy:   data.OpenedBy,
		AssignedTo: data.AssignedTo,
		Severity:   data.Severity,
		Title:      data.Title,
		Evidence:   append([]string(nil), data.Evidence...),
		Options:    options,
		Decision:   data.Decision,
		Thread:     thread,
		Resolution: resolution,
	}
}

func convertDecision(in *reviewdomain.Decision) domain.Decision {
	if in == nil {
		return domain.Decision{}
	}
	data := in.Data()
	alternatives := make([]domain.Alternative, 0, len(data.Alternatives))
	for _, alternative := range data.Alternatives {
		alternatives = append(alternatives, domain.Alternative{Option: alternative.Option, Reason: alternative.Reason})
	}
	links := make([]domain.Link, 0, len(data.Links))
	for _, link := range data.Links {
		links = append(links, domain.Link{Type: link.Type, Target: link.Target})
	}
	return domain.Decision{
		ID:            data.ID,
		Kind:          data.Kind,
		Title:         data.Title,
		Status:        data.Status,
		Date:          data.Date,
		Rev:           data.Rev,
		ValidatedHash: data.ValidatedHash,
		Context:       data.Context,
		Decision:      data.Decision,
		Consequences:  data.Consequences,
		Alternatives:  alternatives,
		Links:         links,
		Supersedes:    data.Supersedes,
		SemanticHash:  data.CurrentHash,
	}
}

func convertComment(in *reviewdomain.Comment) domain.Comment {
	if in == nil {
		return domain.Comment{}
	}
	data := in.Data()
	replies := make([]domain.CommentReply, 0, len(data.Replies))
	for _, reply := range data.Replies {
		replies = append(replies, domain.CommentReply{By: reply.By, At: reply.At, Text: reply.Text})
	}
	return domain.Comment{
		ID:      data.ID,
		Target:  data.Target,
		Author:  data.Author,
		At:      data.At,
		Text:    data.Text,
		Status:  data.Status,
		Replies: replies,
	}
}

func translateError(err error) error {
	if err == nil {
		return nil
	}
	code := "REVIEW_ERROR"
	message := err.Error()
	if rerr, ok := errors.AsType[*reviewdomain.Error](err); ok {
		if rerr.Code != "" {
			code = rerr.Code
		}
		if rerr.Message != "" {
			message = rerr.Message
		}
	}
	switch {
	case errors.Is(err, reviewdomain.ErrNotFound):
		return domain.Wrap(domain.ErrNotFound, code, message)
	case errors.Is(err, reviewdomain.ErrValidation):
		return domain.NewValidationError(code, message, message)
	case errors.Is(err, reviewdomain.ErrConflict):
		return domain.Wrap(domain.ErrConflict, code, message)
	case errors.Is(err, reviewdomain.ErrForbidden):
		return domain.Wrap(domain.ErrForbidden, code, message)
	case errors.Is(err, reviewdomain.ErrUnauthorized):
		return domain.Wrap(domain.ErrUnauthorized, code, message)
	default:
		return errors.Join(errors.New("web reviewadapter"), err)
	}
}
