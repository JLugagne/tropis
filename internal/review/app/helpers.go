package app

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/JLugagne/tropis/internal/pkg/reqcache"
	"github.com/JLugagne/tropis/internal/review/domain"
)

func (a *App) load(ctx context.Context) (*domain.Referential, error) {
	return a.port.Load(ctx)
}

// loadCached shares one review referential across read use cases in the same
// request cache scope. Command use cases keep calling load directly.
func (a *App) loadCached(ctx context.Context) (*domain.Referential, error) {
	return reqcache.GetOrLoad(ctx, "review.load", func() (*domain.Referential, error) {
		return a.port.Load(ctx)
	})
}

func unknownRule(id string) error {
	return domain.Wrap(domain.ErrUnknownRule, "UNKNOWN_RULE", "rule "+id+" does not exist")
}

func unknownDecision(id string) error {
	return domain.Wrap(domain.ErrUnknownDecision, "UNKNOWN_DECISION", "decision "+id+" does not exist")
}

func unknownInbox(id string) error {
	return domain.Wrap(domain.ErrUnknownInbox, "UNKNOWN_INBOX", "inbox item "+id+" does not exist")
}

func unknownComment(id string) error {
	return domain.Wrap(domain.ErrUnknownComment, "UNKNOWN_COMMENT", "comment "+id+" does not exist")
}

func unknownTarget(target string) error {
	return domain.Wrap(domain.ErrUnknownTarget, "UNKNOWN_TARGET", "target "+target+" does not exist")
}

// targetExists reports whether target names an existing document or an existing
// file inside the repository root. A file target uses the file: prefix.
func (a *App) targetExists(ctx context.Context, ref *domain.Referential, target string) (bool, error) {
	if strings.HasPrefix(target, "file:") {
		rel := strings.TrimPrefix(target, "file:")
		if rel == "" {
			return false, nil
		}
		return a.port.FileExists(ctx, rel)
	}
	if target == "" {
		return false, nil
	}
	return ref.DocumentExists(target), nil
}

func inboxNumber(id string) int {
	if !strings.HasPrefix(id, "INB-") {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimPrefix(id, "INB-"))
	if err != nil {
		return 0
	}
	return n
}

func maxInboxNumber(items []*domain.InboxItem) int {
	max := 0
	for _, item := range items {
		if n := inboxNumber(item.ID()); n > max {
			max = n
		}
	}
	return max
}

func nextInboxID(ref *domain.Referential) string {
	return fmt.Sprintf("INB-%04d", maxInboxNumber(ref.InboxItems)+1)
}

func commentNumber(id string) int {
	if !strings.HasPrefix(id, "CMT-") {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimPrefix(id, "CMT-"))
	if err != nil {
		return 0
	}
	return n
}

func nextCommentID(ref *domain.Referential) string {
	max := 0
	for _, comment := range ref.Comments {
		if n := commentNumber(comment.ID()); n > max {
			max = n
		}
	}
	return fmt.Sprintf("CMT-%04d", max+1)
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
