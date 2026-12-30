package app

import (
	"context"
	"sort"
	"strings"

	"github.com/JLugagne/tropis/internal/model/domain"
)

// List returns the documents of the referential, optionally filtered by kind.
func (a *App) List(ctx context.Context, kind string) ([]domain.ListItem, error) {
	switch kind {
	case "", "rule", "decision", "ingress", "domain":
	default:
		return nil, domain.Wrap(domain.ErrValidation, "INVALID_KIND", "list kind must be rule, decision, ingress or domain")
	}
	ref, err := a.Load(ctx)
	if err != nil {
		return nil, err
	}
	var items []domain.ListItem
	if kind == "" || kind == "rule" {
		for _, r := range ref.Rules {
			id := string(r.ID())
			items = append(items, domain.ListItem{
				ID: id, Kind: "rule", Title: r.Title(), Status: string(r.Status()),
				Domain: r.Domain(), File: ref.Files[id],
			})
		}
	}
	if kind == "" || kind == "ingress" {
		for _, i := range ref.Ingresses {
			id := string(i.ID())
			file := ref.Files[id]
			items = append(items, domain.ListItem{
				ID: id, Kind: "ingress", Title: i.Operation(),
				Domain: domainFromFile(file), File: file,
			})
		}
	}
	if kind == "" || kind == "decision" {
		for _, d := range ref.Decisions {
			id := string(d.ID())
			items = append(items, domain.ListItem{
				ID: id, Kind: "decision", Title: d.Title(), Status: string(d.Status()),
				File: ref.Files[id],
			})
		}
	}
	if kind == "" || kind == "domain" {
		for i := range ref.Domains {
			d := ref.Domains[i]
			items = append(items, domain.ListItem{
				ID: d.Domain, Kind: "domain", Title: d.Title,
				Domain: d.Domain, File: ref.Files[d.Domain],
			})
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Kind != items[j].Kind {
			return items[i].Kind < items[j].Kind
		}
		return items[i].ID < items[j].ID
	})
	return items, nil
}

func domainFromFile(path string) string {
	const marker = "/domains/"
	idx := strings.Index(path, marker)
	if idx < 0 {
		return ""
	}
	rest := path[idx+len(marker):]
	if slash := strings.Index(rest, "/"); slash >= 0 {
		return rest[:slash]
	}
	return ""
}
