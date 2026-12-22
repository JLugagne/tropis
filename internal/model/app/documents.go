package app

import (
	"context"

	"github.com/JLugagne/tropis/internal/model/domain"
)

func (a *App) tropisRoot(ctx context.Context) (string, error) {
	cfg, err := a.Config(ctx)
	if err != nil {
		return "", err
	}
	return cfg.Root, nil
}

// SaveRule writes a rule inside the tropis root.
func (a *App) SaveRule(ctx context.Context, r *domain.Rule) error {
	root, err := a.tropisRoot(ctx)
	if err != nil {
		return err
	}
	return a.repo.SaveRule(ctx, root, r)
}

// SaveIngress writes an ingress point inside the domain ingress directory.
func (a *App) SaveIngress(ctx context.Context, domainName string, i *domain.Ingress) error {
	root, err := a.tropisRoot(ctx)
	if err != nil {
		return err
	}
	return a.repo.SaveIngress(ctx, root, domainName, i)
}

// SaveDecision writes a decision record inside the decisions directory.
func (a *App) SaveDecision(ctx context.Context, d *domain.Decision) error {
	root, err := a.tropisRoot(ctx)
	if err != nil {
		return err
	}
	return a.repo.SaveDecision(ctx, root, d)
}

// SaveInboxItem writes an inbox item inside the inbox directory.
func (a *App) SaveInboxItem(ctx context.Context, it *domain.InboxItem) error {
	root, err := a.tropisRoot(ctx)
	if err != nil {
		return err
	}
	return a.repo.SaveInboxItem(ctx, root, it)
}

// SaveComment writes a comment inside the comments directory.
func (a *App) SaveComment(ctx context.Context, c *domain.Comment) error {
	root, err := a.tropisRoot(ctx)
	if err != nil {
		return err
	}
	return a.repo.SaveComment(ctx, root, c)
}

// SaveDomain writes a domain declaration.
func (a *App) SaveDomain(ctx context.Context, d domain.DomainDef) error {
	root, err := a.tropisRoot(ctx)
	if err != nil {
		return err
	}
	return a.repo.SaveDomain(ctx, root, d)
}

// SaveGlossary writes a domain glossary.
func (a *App) SaveGlossary(ctx context.Context, g domain.Glossary) error {
	root, err := a.tropisRoot(ctx)
	if err != nil {
		return err
	}
	return a.repo.SaveGlossary(ctx, root, g)
}

// FileExists reports whether a repository-relative file exists.
func (a *App) FileExists(ctx context.Context, relPath string) (bool, error) {
	return a.repo.FileExists(ctx, relPath)
}
