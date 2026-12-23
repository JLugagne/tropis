package app

import (
	"context"
	"sort"
	"strings"

	"github.com/JLugagne/tropis/internal/review/domain"
)

// ListComments returns the comments that match filter sorted by identifier.
func (a *App) ListComments(ctx context.Context, filter domain.CommentFilter) ([]*domain.Comment, error) {
	ref, err := a.loadCached(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*domain.Comment, 0, len(ref.Comments))
	for _, comment := range ref.Comments {
		if filter.Target != "" && comment.Target() != filter.Target {
			continue
		}
		if filter.Status != "" && comment.Status() != filter.Status {
			continue
		}
		out = append(out, comment)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID() < out[j].ID() })
	return out, nil
}

// AddComment creates an open comment on an existing document or file.
// @implements(REV-CMT-001#d8095482)
func (a *App) AddComment(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error) {
	if in.Target == "" || in.Target == "file:" {
		return nil, domain.ErrEmptyTarget
	}
	if !domain.ValidAuthor(in.Author) {
		return nil, domain.ErrInvalidAuthor
	}
	if strings.TrimSpace(in.Text) == "" {
		return nil, domain.ErrEmptyText
	}
	ref, err := a.load(ctx)
	if err != nil {
		return nil, err
	}
	exists, err := a.targetExists(ctx, ref, in.Target)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, unknownTarget(in.Target)
	}
	comment, err := domain.NewComment(nextCommentID(ref), in.Target, in.Author, in.Text, a.now())
	if err != nil {
		return nil, err
	}
	if err := a.port.SaveComment(ctx, comment); err != nil {
		return nil, err
	}
	return comment, nil
}

// ReplyComment appends a reply to an open comment.
func (a *App) ReplyComment(ctx context.Context, id string, in domain.ReplyCommentInput) (*domain.Comment, error) {
	ref, err := a.load(ctx)
	if err != nil {
		return nil, err
	}
	comment := ref.CommentByID(id)
	if comment == nil {
		return nil, unknownComment(id)
	}
	if err := comment.Reply(in.By, a.now(), in.Text); err != nil {
		return nil, err
	}
	if err := a.port.SaveComment(ctx, comment); err != nil {
		return nil, err
	}
	return comment, nil
}

// ResolveComment sets a comment status to resolved and appends an optional
// final reply.
func (a *App) ResolveComment(ctx context.Context, id string, in domain.ResolveCommentInput) (*domain.Comment, error) {
	ref, err := a.load(ctx)
	if err != nil {
		return nil, err
	}
	comment := ref.CommentByID(id)
	if comment == nil {
		return nil, unknownComment(id)
	}
	if err := comment.Resolve(in.By, a.now(), in.Text); err != nil {
		return nil, err
	}
	if err := a.port.SaveComment(ctx, comment); err != nil {
		return nil, err
	}
	return comment, nil
}
