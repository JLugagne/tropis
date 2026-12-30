// Package modelport declares the CLI port toward the model context.
package modelport

import (
	"context"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

// Model is implemented by the CLI model bridge.
type Model interface {
	Config(ctx context.Context) (domain.Config, error)
	Check(ctx context.Context) (*domain.CheckReport, error)
	Describe(ctx context.Context, id string) (*domain.Description, error)
	List(ctx context.Context, kind string) ([]domain.ListItem, error)
	Glossaries(ctx context.Context, domain string) ([]domain.GlossaryView, error)
	Hash(ctx context.Context, id string) (*domain.HashView, error)
	DocumentKind(ctx context.Context, id string) (string, error)
	NewRule(ctx context.Context, in domain.NewRuleInput) (*domain.Created, error)
	NewIngress(ctx context.Context, in domain.NewIngressInput) (*domain.Created, error)
	NewDecision(ctx context.Context, in domain.NewDecisionInput) (*domain.Created, error)
}
