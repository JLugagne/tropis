package app

import (
	"context"
	"fmt"

	"github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/model/domain/repositories/tropisrepo"
	"github.com/JLugagne/tropis/internal/pkg/reqcache"
	"github.com/JLugagne/tropis/internal/pkg/yamlutil"
)

// readConfig loads and decodes .tropis.yaml. A missing or unreadable file is an
// error. Decoding problems become findings so check can report every problem.
func (a *App) readConfig(ctx context.Context) (tropisrepo.ConfigDocument, any, []domain.Finding, error) {
	return a.readConfigFrom(ctx, a.repo)
}

func (a *App) readConfigFrom(ctx context.Context, repo tropisrepo.Repository) (tropisrepo.ConfigDocument, any, []domain.Finding, error) {
	doc, err := repo.LoadConfig(ctx)
	if err != nil {
		return doc, nil, nil, err
	}
	var value any
	var findings []domain.Finding
	if doc.DecodeErr != nil {
		findings = append(findings, domain.Finding{File: ".tropis.yaml", Code: "CONFIG", Message: doc.DecodeErr.Error()})
		return doc, nil, findings, nil
	}
	value, err = yamlutil.ToJSONValue(doc.Raw)
	if err != nil {
		findings = append(findings, domain.Finding{File: ".tropis.yaml", Code: "CONFIG", Message: err.Error()})
		return doc, nil, findings, nil
	}
	if doc.Config.Root == "" {
		doc.Config = domain.DefaultConfig()
	}
	if err := doc.Config.ValidateRoot(); err != nil {
		findings = append(findings, domain.Finding{File: ".tropis.yaml", Field: "root", Code: "CONFIG", Message: err.Error()})
	}
	return doc, value, findings, nil
}

// Config returns the repository configuration with defaults applied.
func (a *App) Config(ctx context.Context) (domain.Config, error) {
	return a.configFrom(ctx, a.repo, "default")
}

// ConfigAt returns the repository configuration for repoRoot with defaults
// applied.
func (a *App) ConfigAt(ctx context.Context, repoRoot string) (domain.Config, error) {
	return a.configFrom(ctx, a.repoFor(repoRoot), "root:"+repoRoot)
}

func (a *App) configFrom(ctx context.Context, repo tropisrepo.Repository, cacheKey string) (domain.Config, error) {
	return reqcache.GetOrLoad(ctx, "model.config:"+cacheKey, func() (domain.Config, error) {
		doc, _, findings, err := a.readConfigFrom(ctx, repo)
		if err != nil {
			return domain.Config{}, err
		}
		if len(findings) > 0 {
			return domain.Config{}, fmt.Errorf("%s: %s", findings[0].Code, findings[0].Message)
		}
		if err := doc.Config.ValidateRoot(); err != nil {
			return domain.Config{}, err
		}
		return doc.Config, nil
	})
}

// Load returns the parsed referential. A configuration or parse error is an
// error.
func (a *App) Load(ctx context.Context) (*domain.Referential, error) {
	return a.loadFrom(ctx, a.repo, "default")
}

// LoadAt returns the parsed referential rooted at repoRoot.
func (a *App) LoadAt(ctx context.Context, repoRoot string) (*domain.Referential, error) {
	return a.loadFrom(ctx, a.repoFor(repoRoot), "root:"+repoRoot)
}

func (a *App) loadFrom(ctx context.Context, repo tropisrepo.Repository, cacheKey string) (*domain.Referential, error) {
	return reqcache.GetOrLoad(ctx, "model.load:"+cacheKey, func() (*domain.Referential, error) {
		cfg, err := a.configFrom(ctx, repo, cacheKey)
		if err != nil {
			return nil, err
		}
		docs, err := repo.List(ctx, cfg.Root)
		if err != nil {
			return nil, err
		}
		ref, findings := buildReferential(cfg, docs)
		if len(findings) > 0 {
			f := findings[0]
			return nil, domain.Wrap(domain.ErrValidation, "INVALID_DOCUMENT", f.File+": "+f.Message)
		}
		return ref, nil
	})
}

func buildReferential(cfg domain.Config, docs []tropisrepo.Document) (*domain.Referential, []domain.Finding) {
	ref := domain.NewReferential(cfg)
	var findings []domain.Finding
	for _, doc := range docs {
		if doc.DecodeErr != nil {
			findings = append(findings, domain.Finding{File: doc.Path, Code: "DECODE", Message: doc.DecodeErr.Error()})
		}
		switch doc.Kind {
		case "domain":
			if doc.Domain != nil {
				ref.Domains = append(ref.Domains, *doc.Domain)
				ref.Files[doc.Domain.Domain] = doc.Path
			}
		case "glossary":
			if doc.Glossary != nil {
				ref.Glossaries[doc.Glossary.Domain] = *doc.Glossary
				ref.Files["glossary:"+doc.Glossary.Domain] = doc.Path
			}
		case "rule":
			if doc.Rule != nil {
				ref.Rules = append(ref.Rules, doc.Rule)
				ref.Files[string(doc.Rule.ID())] = doc.Path
			}
		case "ingress":
			if doc.Ingress != nil {
				ref.Ingresses = append(ref.Ingresses, doc.Ingress)
				ref.Files[string(doc.Ingress.ID())] = doc.Path
			}
		case "decision":
			if doc.Decision != nil {
				ref.Decisions = append(ref.Decisions, doc.Decision)
				ref.Files[string(doc.Decision.ID())] = doc.Path
			}
		case "inbox":
			if doc.InboxItem != nil {
				ref.InboxItems = append(ref.InboxItems, doc.InboxItem)
				ref.Files[string(doc.InboxItem.ID())] = doc.Path
			}
		case "comment":
			if doc.Comment != nil {
				ref.Comments = append(ref.Comments, doc.Comment)
				ref.Files[string(doc.Comment.ID())] = doc.Path
			}
		}
	}
	ref.Index()
	return ref, findings
}
