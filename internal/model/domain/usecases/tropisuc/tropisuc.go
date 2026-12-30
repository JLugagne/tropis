// Package tropisuc declares the inbound use-case ports of the model context.
// Other contexts use these ports through their own bridges.
package tropisuc

import (
	"context"

	"github.com/JLugagne/tropis/internal/model/domain"
)

// TropisQueries read the referential and its derived data.
type TropisQueries interface {
	// Config returns the repository configuration with defaults applied.
	Config(ctx context.Context) (domain.Config, error)
	// ConfigAt returns the repository configuration for repoRoot.
	ConfigAt(ctx context.Context, repoRoot string) (domain.Config, error)
	// Load returns the parsed referential. A parse or configuration error is
	// returned as an error.
	Load(ctx context.Context) (*domain.Referential, error)
	// LoadAt returns the parsed referential rooted at repoRoot.
	LoadAt(ctx context.Context, repoRoot string) (*domain.Referential, error)
	// Check validates the referential structure and returns every finding.
	Check(ctx context.Context) (*domain.CheckReport, error)
	// CheckOverride validates the referential as if path had content. It
	// never writes a file.
	CheckOverride(ctx context.Context, path string, content []byte) (*domain.CheckReport, error)
	// Describe returns the resolved view of a document.
	Describe(ctx context.Context, id string) (*domain.Description, error)
	// List returns the documents of the referential, optionally filtered by
	// kind (rule, decision, ingress or domain).
	List(ctx context.Context, kind string) ([]domain.ListItem, error)
	// Glossaries returns the glossaries of the referential, optionally
	// restricted to one domain.
	Glossaries(ctx context.Context, domain string) ([]domain.GlossaryView, error)
	// Hashes returns the current semantic hash, unit hashes and, for rules, the
	// glossary hash of a document.
	Hashes(ctx context.Context, id string) (*domain.HashView, error)
	// HashesOverride computes the hashes of the document at path as if its
	// content were content. It never writes a file.
	HashesOverride(ctx context.Context, path string, content []byte) (*domain.HashView, error)
	// FileExists reports whether a repository-relative file exists.
	FileExists(ctx context.Context, relPath string) (bool, error)
}

// TropisCommands write documents from the model context.
type TropisCommands interface {
	NewRule(ctx context.Context, in domain.NewRuleInput) (*domain.CreatedDocument, error)
	NewIngress(ctx context.Context, in domain.NewIngressInput) (*domain.CreatedDocument, error)
	NewDecision(ctx context.Context, in domain.NewDecisionInput) (*domain.CreatedDocument, error)

	SaveRule(ctx context.Context, r *domain.Rule) error
	SaveIngress(ctx context.Context, domainName string, i *domain.Ingress) error
	SaveDecision(ctx context.Context, d *domain.Decision) error
	SaveInboxItem(ctx context.Context, it *domain.InboxItem) error
	SaveComment(ctx context.Context, c *domain.Comment) error
	SaveDomain(ctx context.Context, d domain.DomainDef) error
	SaveGlossary(ctx context.Context, g domain.Glossary) error
}
