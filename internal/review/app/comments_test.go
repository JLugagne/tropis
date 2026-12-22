package app_test

import (
	"context"
	"testing"
	"time"

	"github.com/JLugagne/tropis/internal/review/domain"
)

func TestAddCommentValidatesTargetAndIdentity(t *testing.T) {
	ref := &domain.Referential{
		Rules:     []*domain.RuleState{rule("REV-VAL-001", domain.RuleStatusDraft, "", "", "aaaa", "bbbb")},
		Decisions: []*domain.Decision{decision("ADR-0001", domain.DecisionStatusProposed, "", "hash", "")},
		Comments:  []*domain.Comment{commentItem("CMT-0002", "REV-VAL-001", domain.CommentStatusOpen)},
	}
	h := newHarness(t, ref, "docs/specs/decisions/ADR-0001.yaml", "docs/specs/decisions/ADR-0002.yaml")
	ctx := context.Background()

	// @test(REV-CMT-001.S1#ee5d7bc2)
	t.Run("human comment on rule creates open CMT targeting rule", func(t *testing.T) {
		got, err := h.app.AddComment(ctx, domain.AddCommentInput{
			Target: "REV-VAL-001",
			Author: domain.AuthorHuman,
			Text:   "Confirm hash length.",
		})
		if err != nil {
			t.Fatalf("add comment: %v", err)
		}
		if got.ID() != "CMT-0003" || got.Target() != "REV-VAL-001" || got.Author() != domain.AuthorHuman {
			t.Fatalf("unexpected comment: %+v", got.Data())
		}
		if got.Status() != domain.CommentStatusOpen || got.Text() != "Confirm hash length." || !got.At().Equal(fixedNow) || len(got.Replies()) != 0 {
			t.Fatalf("unexpected comment body: %+v", got.Data())
		}
	})

	// @test(REV-CMT-001.S2#2a5f3008)
	t.Run("agent comment on decision record file sets file target", func(t *testing.T) {
		fileComment, err := h.app.AddComment(ctx, domain.AddCommentInput{
			Target: "file:docs/specs/decisions/ADR-0002.yaml",
			Author: domain.AuthorAgent,
			Text:   "Check this file.",
		})
		if err != nil {
			t.Fatalf("add file comment: %v", err)
		}
		if fileComment.ID() != "CMT-0004" || fileComment.Target() != "file:docs/specs/decisions/ADR-0002.yaml" || fileComment.Author() != domain.AuthorAgent || fileComment.Status() != domain.CommentStatusOpen {
			t.Fatalf("unexpected file comment: %+v", fileComment.Data())
		}
	})

	cases := []struct {
		name string
		in   domain.AddCommentInput
		want error
	}{
		{"empty target", domain.AddCommentInput{Target: "", Author: domain.AuthorHuman, Text: "x"}, domain.ErrEmptyTarget},
		{"unknown doc", domain.AddCommentInput{Target: "REV-NOPE-001", Author: domain.AuthorHuman, Text: "x"}, domain.ErrUnknownTarget},
		{"unknown file", domain.AddCommentInput{Target: "file:missing.yaml", Author: domain.AuthorHuman, Text: "x"}, domain.ErrUnknownTarget},
		{"empty file", domain.AddCommentInput{Target: "file:", Author: domain.AuthorHuman, Text: "x"}, domain.ErrEmptyTarget},
		{"bad author", domain.AddCommentInput{Target: "REV-VAL-001", Author: "robot", Text: "x"}, domain.ErrInvalidAuthor},
		{"empty text", domain.AddCommentInput{Target: "REV-VAL-001", Author: domain.AuthorHuman, Text: " "}, domain.ErrEmptyText},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := h.app.AddComment(ctx, tc.in)
			requireErrorIs(t, err, tc.want)
		})
	}
	if len(h.commentSaves) != 2 {
		t.Fatalf("expected only the 2 valid saves, got %d", len(h.commentSaves))
	}
}

func TestReplyAndResolveComment(t *testing.T) {
	ref := &domain.Referential{
		Comments: []*domain.Comment{
			commentItem("CMT-0001", "REV-VAL-001", domain.CommentStatusOpen),
			commentItem("CMT-0002", "REV-VAL-001", domain.CommentStatusOpen),
		},
	}
	h := newHarness(t, ref)
	ctx := context.Background()

	replied, err := h.app.ReplyComment(ctx, "CMT-0001", domain.ReplyCommentInput{By: domain.AuthorHuman, Text: "Confirmed."})
	if err != nil {
		t.Fatalf("reply: %v", err)
	}
	replies := replied.Replies()
	if len(replies) != 1 || replies[0].By != domain.AuthorHuman || replies[0].Text != "Confirmed." || !replies[0].At.Equal(fixedNow) {
		t.Fatalf("unexpected replies: %+v", replies)
	}
	if replied.Status() != domain.CommentStatusOpen {
		t.Fatalf("reply must keep comment open, got %s", replied.Status())
	}

	_, err = h.app.ReplyComment(ctx, "CMT-0001", domain.ReplyCommentInput{By: "robot", Text: "x"})
	requireErrorIs(t, err, domain.ErrInvalidAuthor)
	_, err = h.app.ReplyComment(ctx, "CMT-0001", domain.ReplyCommentInput{By: domain.AuthorHuman, Text: ""})
	requireErrorIs(t, err, domain.ErrEmptyText)
	_, err = h.app.ReplyComment(ctx, "CMT-9999", domain.ReplyCommentInput{By: domain.AuthorHuman, Text: "x"})
	requireErrorIs(t, err, domain.ErrUnknownComment)

	// @test(REV-CMT-001.S3#722b5bce)
	t.Run("resolve open comment with final reply preserves prior replies", func(t *testing.T) {
		resolved, err := h.app.ResolveComment(ctx, "CMT-0001", domain.ResolveCommentInput{By: domain.AuthorHuman, Text: "Done."})
		if err != nil {
			t.Fatalf("resolve: %v", err)
		}
		if resolved.Status() != domain.CommentStatusResolved {
			t.Fatalf("status = %s, want resolved", resolved.Status())
		}
		replies = resolved.Replies()
		if len(replies) != 2 || replies[0].By != domain.AuthorHuman || replies[0].Text != "Confirmed." || !replies[0].At.Equal(fixedNow) {
			t.Fatalf("first reply must stay unchanged: %+v", replies)
		}
		if replies[1].By != domain.AuthorHuman || replies[1].Text != "Done." || !replies[1].At.Equal(fixedNow) {
			t.Fatalf("unexpected replies after resolve: %+v", replies)
		}
	})

	_, err = h.app.ReplyComment(ctx, "CMT-0001", domain.ReplyCommentInput{By: domain.AuthorHuman, Text: "late"})
	requireErrorIs(t, err, domain.ErrCommentResolved)
	requireErrorIs(t, err, domain.ErrClosedItem)
	_, err = h.app.ResolveComment(ctx, "CMT-0001", domain.ResolveCommentInput{By: domain.AuthorHuman})
	requireErrorIs(t, err, domain.ErrCommentResolved)

	resolvedQuiet, err := h.app.ResolveComment(ctx, "CMT-0002", domain.ResolveCommentInput{By: domain.AuthorAgent})
	if err != nil {
		t.Fatalf("resolve without text: %v", err)
	}
	if resolvedQuiet.Status() != domain.CommentStatusResolved || len(resolvedQuiet.Replies()) != 0 {
		t.Fatalf("resolve without text must not append a reply: %+v", resolvedQuiet.Data())
	}
	_ = time.UTC
}
