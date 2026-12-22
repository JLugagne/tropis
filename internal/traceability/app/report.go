package app

import (
	"context"
	"sort"
	"strings"

	"github.com/JLugagne/tropis/internal/traceability/domain"
	"github.com/JLugagne/tropis/internal/traceability/domain/modelport"
)

type tagBucketKey struct {
	doc  string
	unit string
}

// Report lists each rule, its verification units and each ingress point with
// the tags that resolve to them. An empty id includes every document. An id
// restricts the report to that rule or ingress point.
// @implements(TRC-MAP-001#2dffe180)
func (a *App) Report(ctx context.Context, id string) (*domain.MappingReport, error) {
	snap, err := a.model.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	tags, _, _, err := a.scanner.Scan(ctx, snap.Config.Root, snap.Config.ScanExclude, snap.Config.Tags)
	if err != nil {
		return nil, err
	}

	byTarget := make(map[tagBucketKey][]domain.Tag)
	for _, t := range tags {
		key := tagBucketKey{doc: t.Document, unit: t.Unit}
		byTarget[key] = append(byTarget[key], t)
	}

	ingressesByRule := make(map[string][]string)
	for _, ing := range snap.Ingresses {
		for _, ruleID := range ing.Rules {
			ingressesByRule[ruleID] = append(ingressesByRule[ruleID], ing.ID)
		}
	}
	for ruleID := range ingressesByRule {
		sort.Strings(ingressesByRule[ruleID])
	}

	rules := append([]modelport.RuleView(nil), snap.Rules...)
	sort.Slice(rules, func(i, j int) bool { return rules[i].ID < rules[j].ID })
	ingresses := append([]modelport.IngressView(nil), snap.Ingresses...)
	sort.Slice(ingresses, func(i, j int) bool { return ingresses[i].ID < ingresses[j].ID })

	report := &domain.MappingReport{
		Rules:     []domain.RuleMapping{},
		Ingresses: []domain.IngressMapping{},
	}
	found := false
	for _, rv := range rules {
		if id != "" && rv.ID != id {
			continue
		}
		found = true
		rule := domain.RuleMapping{
			ID:        rv.ID,
			Domain:    rv.Domain,
			Title:     rv.Title,
			Status:    rv.Status,
			Rev:       rv.Rev,
			Traceable: rv.Traceable,
			Hash:      rv.Hash,
			Ingresses: append([]string{}, ingressesByRule[rv.ID]...),
			Tags:      usageList(byTarget[tagBucketKey{doc: rv.ID}], rv.Hash),
			Units:     []domain.UnitMapping{},
		}
		for _, uv := range rv.Units {
			suffix := uv.Suffix
			if suffix == "" {
				suffix = unitSuffix(uv.ID)
			}
			rule.Units = append(rule.Units, domain.UnitMapping{
				ID:          uv.ID,
				Suffix:      suffix,
				Kind:        uv.Kind,
				Description: uv.Description,
				Verify:      append([]string{}, uv.Verify...),
				Hash:        uv.Hash,
				Tags:        usageList(byTarget[tagBucketKey{doc: rv.ID, unit: suffix}], uv.Hash),
			})
		}
		report.Rules = append(report.Rules, rule)
	}
	for _, iv := range ingresses {
		if id != "" && iv.ID != id {
			continue
		}
		found = true
		report.Ingresses = append(report.Ingresses, domain.IngressMapping{
			ID:          iv.ID,
			IngressKind: iv.IngressKind,
			Operation:   iv.Operation,
			Actor:       iv.Actor,
			Status:      iv.Status,
			Hash:        iv.Hash,
			Rules:       append([]string{}, iv.Rules...),
			Tags:        usageList(byTarget[tagBucketKey{doc: iv.ID}], iv.Hash),
		})
	}
	if id != "" && !found {
		return nil, domain.Wrap(domain.ErrNotFound, "UNKNOWN_DOCUMENT", "unknown document "+id)
	}
	return report, nil
}

func usageList(tags []domain.Tag, currentHash string) []domain.TagUsage {
	out := make([]domain.TagUsage, 0, len(tags))
	for _, t := range tags {
		status := domain.StatusOK
		if t.Hash != "" && t.Hash != currentHash {
			status = domain.StatusStale
		}
		out = append(out, domain.TagUsage{
			Kind:        t.Kind,
			File:        t.File,
			Line:        t.Line,
			Status:      status,
			Hash:        t.Hash,
			CurrentHash: currentHash,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		if out[i].Line != out[j].Line {
			return out[i].Line < out[j].Line
		}
		return out[i].Kind < out[j].Kind
	})
	return out
}

func unitSuffix(id string) string {
	if i := strings.LastIndex(id, "."); i >= 0 {
		return id[i+1:]
	}
	return id
}
