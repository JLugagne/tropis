package app

import (
	"context"
	"sort"

	"github.com/JLugagne/tropis/internal/model/domain"
)

// Glossaries returns the glossaries of the referential, optionally restricted
// to one domain.
func (a *App) Glossaries(ctx context.Context, domainName string) ([]domain.GlossaryView, error) {
	ref, err := a.Load(ctx)
	if err != nil {
		return nil, err
	}
	if domainName != "" {
		if ref.DomainByName(domainName) == nil {
			if _, ok := ref.Glossaries[domainName]; !ok {
				return nil, domain.ErrUnknownDocument
			}
		}
		return []domain.GlossaryView{glossaryView(ref, domainName)}, nil
	}
	seen := map[string]bool{}
	var names []string
	for i := range ref.Domains {
		name := ref.Domains[i].Domain
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	for name := range ref.Glossaries {
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	sort.Strings(names)
	out := make([]domain.GlossaryView, 0, len(names))
	for _, name := range names {
		out = append(out, glossaryView(ref, name))
	}
	return out, nil
}

func glossaryView(ref *domain.Referential, name string) domain.GlossaryView {
	view := domain.GlossaryView{
		Domain:       name,
		File:         ref.Files[name],
		GlossaryFile: ref.Files["glossary:"+name],
	}
	if def := ref.DomainByName(name); def != nil {
		view.Title = def.Title
		view.Description = def.Description
	}
	glossary := ref.GlossaryFor(name)
	for _, t := range glossary.Terms {
		view.Terms = append(view.Terms, domain.TermDefinition{
			Term: t.Term, Definition: t.Definition, Not: append([]string(nil), t.Not...),
		})
	}
	return view
}
