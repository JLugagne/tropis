package app_test

import (
	"context"
	"testing"

	"github.com/JLugagne/tropis/internal/pkg/reqcache"
	"github.com/JLugagne/tropis/internal/review/domain"
)

func TestReadQueriesShareReferentialWithinRequestCache(t *testing.T) {
	calls := 0
	h := newHarness(t, &domain.Referential{
		InboxItems: []*domain.InboxItem{},
		Comments:   []*domain.Comment{},
		Decisions:  []*domain.Decision{},
	})
	h.port.LoadFn = func(ctx context.Context) (*domain.Referential, error) {
		calls++
		return h.ref, nil
	}
	ctx := reqcache.WithCache(context.Background())
	if _, err := h.app.ListInbox(ctx, domain.InboxFilter{}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.app.ListComments(ctx, domain.CommentFilter{}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.app.ListDecisions(ctx); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("Load calls = %d, want 1", calls)
	}
}
