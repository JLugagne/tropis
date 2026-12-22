// Package modelport declares the outbound port from the review context to the
// model context. The bridge adapter implements it on top of the model use
// cases.
package modelport

import (
	"context"

	"github.com/JLugagne/tropis/internal/review/domain"
)

// ModelPort reads the review view of the referential and writes review
// documents back through the model context. Load returns the current referential
// view with derived hashes. Save methods return domain.ErrUnknownDocument when
// the stored document does not exist and wrap model errors in review errors.
type ModelPort interface {
	Load(ctx context.Context) (*domain.Referential, error)
	CheckErrors(ctx context.Context) ([]domain.CheckError, error)
	SaveRuleState(ctx context.Context, state domain.RuleState) error
	SaveDecision(ctx context.Context, d *domain.Decision) error
	SaveInboxItem(ctx context.Context, it *domain.InboxItem) error
	SaveComment(ctx context.Context, c *domain.Comment) error
	CreateDecision(ctx context.Context, kind, title string) (*domain.Decision, error)
	FileExists(ctx context.Context, relPath string) (bool, error)
}
