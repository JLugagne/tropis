// Package reviewadapter implements the CLI review port from the review
// context's use-case ports.
package reviewadapter

import (
	"context"
	"errors"

	clidom "github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/reportport"
	reviewdom "github.com/JLugagne/tropis/internal/review/domain"
	"github.com/JLugagne/tropis/internal/review/domain/usecases/reviewuc"
)

type adapter struct {
	queries  reviewuc.ReviewQueries
	commands reviewuc.ReviewCommands
}

// New creates a review bridge for the CLI context.
func New(queries reviewuc.ReviewQueries, commands reviewuc.ReviewCommands) reportport.Review {
	return &adapter{queries: queries, commands: commands}
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := errors.AsType[*reviewdom.Error](err); ok {
		return &clidom.Error{Code: e.Code, Message: e.Message}
	}
	return err
}

func mapInboxItem(it *reviewdom.InboxItem) *clidom.InboxItem {
	if it == nil {
		return nil
	}
	d := it.Data()
	out := &clidom.InboxItem{
		ID:         d.ID,
		Kind:       d.Kind,
		Targets:    append([]string(nil), d.Targets...),
		Status:     d.Status,
		Blocking:   d.Blocking,
		OpenedBy:   d.OpenedBy,
		AssignedTo: d.AssignedTo,
		Severity:   d.Severity,
		Title:      d.Title,
		Evidence:   append([]string(nil), d.Evidence...),
		Decision:   cloneString(d.Decision),
	}
	for _, o := range d.Options {
		out.Options = append(out.Options, clidom.Option{
			ID: o.ID, Text: o.Text, Consequence: o.Consequence, Recommended: o.Recommended,
		})
	}
	for _, t := range d.Thread {
		out.Thread = append(out.Thread, clidom.ThreadEntry{By: t.By, At: t.At, Text: t.Text})
	}
	if d.Resolution != nil {
		out.Resolution = &clidom.Resolution{Action: d.Resolution.Action, Ref: d.Resolution.Ref}
	}
	return out
}

func cloneString(p *string) *string {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func mapComment(c *reviewdom.Comment) *clidom.Comment {
	if c == nil {
		return nil
	}
	d := c.Data()
	out := &clidom.Comment{
		ID: d.ID, Target: d.Target, Author: d.Author, At: d.At, Text: d.Text, Status: d.Status,
	}
	for _, r := range d.Replies {
		out.Replies = append(out.Replies, clidom.Reply{By: r.By, At: r.At, Text: r.Text})
	}
	return out
}

func (a *adapter) Ready(ctx context.Context, id string) (*clidom.ReadyReport, error) {
	rep, err := a.queries.Ready(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	out := &clidom.ReadyReport{Ready: rep.Ready, Scope: rep.Scope, Rules: append([]string(nil), rep.Rules...)}
	for _, r := range rep.Reasons {
		out.Reasons = append(out.Reasons, clidom.ReadyReason{
			Code: r.Code, Message: r.Message, Document: r.Document, InboxID: r.InboxID,
			Targets: append([]string(nil), r.Targets...),
		})
	}
	return out, nil
}

func mapSync(rep *reviewdom.SyncReport) *clidom.SyncReport {
	out := &clidom.SyncReport{CreatedInbox: append([]string(nil), rep.CreatedInbox...)}
	for _, s := range rep.Stale {
		out.Stale = append(out.Stale, clidom.SyncDocument{
			ID: s.ID, Kind: s.Kind, Status: s.Status, Reason: s.Reason,
			SemanticHash: s.SemanticHash, ValidatedHash: s.ValidatedHash,
			GlossaryHash: s.GlossaryHash, CurrentGlossaryHash: s.CurrentGlossaryHash, Path: s.Path,
		})
	}
	for _, s := range rep.Reopened {
		out.Reopened = append(out.Reopened, clidom.SyncDocument{
			ID: s.ID, Kind: s.Kind, Status: s.Status, Reason: s.Reason,
			SemanticHash: s.SemanticHash, ValidatedHash: s.ValidatedHash,
			GlossaryHash: s.GlossaryHash, CurrentGlossaryHash: s.CurrentGlossaryHash, Path: s.Path,
		})
	}
	return out
}

func (a *adapter) SyncCheck(ctx context.Context) (*clidom.SyncReport, error) {
	rep, err := a.queries.SyncCheck(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	return mapSync(rep), nil
}

func (a *adapter) Sync(ctx context.Context) (*clidom.SyncReport, error) {
	rep, err := a.commands.Sync(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	return mapSync(rep), nil
}

func (a *adapter) ListInbox(ctx context.Context, filter clidom.InboxFilter) ([]clidom.InboxItem, error) {
	items, err := a.queries.ListInbox(ctx, reviewdom.InboxFilter{
		Status: filter.Status, Assigned: filter.Assigned, Blocking: filter.Blocking,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]clidom.InboxItem, 0, len(items))
	for _, it := range items {
		out = append(out, *mapInboxItem(it))
	}
	return out, nil
}

func (a *adapter) GetInbox(ctx context.Context, id string) (*clidom.InboxItem, error) {
	it, err := a.queries.GetInbox(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return mapInboxItem(it), nil
}

func (a *adapter) OpenInbox(ctx context.Context, in clidom.InboxOpenInput) (*clidom.InboxItem, error) {
	it, err := a.commands.OpenInbox(ctx, reviewdom.OpenInboxInput{
		Kind: in.Kind, Targets: in.Targets, Blocking: in.Blocking,
		OpenedBy: in.OpenedBy, AssignedTo: in.AssignedTo, Title: in.Title,
		Text: in.Text, Severity: in.Severity, Evidence: in.Evidence,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return mapInboxItem(it), nil
}

func (a *adapter) ReplyInbox(ctx context.Context, id string, in clidom.InboxReplyInput) (*clidom.InboxItem, error) {
	it, err := a.commands.ReplyInbox(ctx, id, reviewdom.ReplyInboxInput{By: in.By, Text: in.Text, Decision: in.Decision})
	if err != nil {
		return nil, mapErr(err)
	}
	return mapInboxItem(it), nil
}

func (a *adapter) ResolveInbox(ctx context.Context, id string, in clidom.InboxResolveInput) (*clidom.InboxItem, error) {
	it, err := a.commands.ResolveInbox(ctx, id, reviewdom.ResolveInboxInput{
		By: in.By, Action: in.Action, Ref: in.Ref, Text: in.Text, Decision: in.Decision,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return mapInboxItem(it), nil
}

func (a *adapter) WontfixInbox(ctx context.Context, id string, in clidom.InboxWontfixInput) (*clidom.InboxItem, error) {
	it, err := a.commands.WontfixInbox(ctx, id, reviewdom.WontfixInboxInput{By: in.By, Text: in.Text})
	if err != nil {
		return nil, mapErr(err)
	}
	return mapInboxItem(it), nil
}

func (a *adapter) ListComments(ctx context.Context, filter clidom.CommentFilter) ([]clidom.Comment, error) {
	items, err := a.queries.ListComments(ctx, reviewdom.CommentFilter{Target: filter.Target, Status: filter.Status})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]clidom.Comment, 0, len(items))
	for _, c := range items {
		out = append(out, *mapComment(c))
	}
	return out, nil
}

func (a *adapter) AddComment(ctx context.Context, in clidom.CommentAddInput) (*clidom.Comment, error) {
	c, err := a.commands.AddComment(ctx, reviewdom.AddCommentInput{
		Target: in.Target, Author: in.Author, Text: in.Text,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return mapComment(c), nil
}

func (a *adapter) ReplyComment(ctx context.Context, id string, in clidom.CommentReplyInput) (*clidom.Comment, error) {
	c, err := a.commands.ReplyComment(ctx, id, reviewdom.ReplyCommentInput{By: in.By, Text: in.Text})
	if err != nil {
		return nil, mapErr(err)
	}
	return mapComment(c), nil
}

func (a *adapter) ResolveComment(ctx context.Context, id string, in clidom.CommentResolveInput) (*clidom.Comment, error) {
	c, err := a.commands.ResolveComment(ctx, id, reviewdom.ResolveCommentInput{By: in.By, Text: in.Text})
	if err != nil {
		return nil, mapErr(err)
	}
	return mapComment(c), nil
}

func (a *adapter) ValidateRule(ctx context.Context, id string) (*clidom.ValidateResult, error) {
	r, err := a.commands.ValidateRule(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return &clidom.ValidateResult{
		ID: r.ID, Kind: "rule", Status: r.Status, Rev: r.Rev,
		ValidatedHash: r.ValidatedHash, GlossaryHash: r.GlossaryHash,
	}, nil
}

func (a *adapter) RejectRule(ctx context.Context, id, reason string) (*clidom.ValidateResult, error) {
	r, err := a.commands.RejectRule(ctx, id, reason)
	if err != nil {
		return nil, mapErr(err)
	}
	return &clidom.ValidateResult{
		ID: r.ID, Kind: "rule", Status: r.Status, Rev: r.Rev,
		ValidatedHash: r.ValidatedHash, GlossaryHash: r.GlossaryHash,
	}, nil
}

func mapDecision(d *reviewdom.Decision) *clidom.ValidateResult {
	return &clidom.ValidateResult{
		ID: d.ID(), Kind: "decision", Status: d.Status(), Rev: d.Rev(),
		ValidatedHash: d.ValidatedHash(),
	}
}

func (a *adapter) AcceptDecision(ctx context.Context, id string) (*clidom.ValidateResult, error) {
	d, err := a.commands.AcceptDecision(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return mapDecision(d), nil
}

func (a *adapter) RejectDecision(ctx context.Context, id, reason string) (*clidom.ValidateResult, error) {
	d, err := a.commands.RejectDecision(ctx, id, reason)
	if err != nil {
		return nil, mapErr(err)
	}
	return mapDecision(d), nil
}
