package app

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/JLugagne/tropis/internal/pkg/reqcache"
	"github.com/JLugagne/tropis/internal/traceability/domain"
	"github.com/JLugagne/tropis/internal/traceability/domain/modelport"
)

type scanResult struct {
	tags      []domain.Tag
	malformed []domain.MalformedTag
	warnings  []domain.Warning
}

func (a *App) snapshotCached(ctx context.Context) (*modelport.Snapshot, error) {
	return reqcache.GetOrLoad(ctx, "trace.model.snapshot", func() (*modelport.Snapshot, error) {
		return a.model.Snapshot(ctx)
	})
}

func (a *App) scanCached(ctx context.Context, cfg modelport.Config) (*scanResult, error) {
	return reqcache.GetOrLoad(ctx, "traceability.scan", func() (*scanResult, error) {
		tags, malformed, warnings, err := a.scanner.Scan(ctx, cfg.Root, cfg.ScanExclude, cfg.Tags)
		if err != nil {
			return nil, err
		}
		return &scanResult{tags: tags, malformed: malformed, warnings: warnings}, nil
	})
}

type unitInfo struct {
	id     string
	suffix string
	kind   string
	verify []string
	hash   string
}

type docInfo struct {
	id        string
	kind      string // "rule" or "ingress"
	status    string
	rev       int
	hash      string
	traceable bool
	rules     []string
	required  bool
	units     map[string]*unitInfo
	unitOrder []string
}

type indexedTag struct {
	tag     domain.Tag
	stale   bool
	current string
}

type tagBucket struct {
	fresh []indexedTag
	stale []indexedTag
}

type tagIndex struct {
	data map[string]map[string]map[string]*tagBucket
}

func newTagIndex() *tagIndex {
	return &tagIndex{data: map[string]map[string]map[string]*tagBucket{}}
}

func (i *tagIndex) add(tag domain.Tag, stale bool, current string) {
	byUnit, ok := i.data[tag.Document]
	if !ok {
		byUnit = map[string]map[string]*tagBucket{}
		i.data[tag.Document] = byUnit
	}
	byKind, ok := byUnit[tag.Unit]
	if !ok {
		byKind = map[string]*tagBucket{}
		byUnit[tag.Unit] = byKind
	}
	bucket, ok := byKind[tag.Kind]
	if !ok {
		bucket = &tagBucket{}
		byKind[tag.Kind] = bucket
	}
	it := indexedTag{tag: tag, stale: stale, current: current}
	if stale {
		bucket.stale = append(bucket.stale, it)
	} else {
		bucket.fresh = append(bucket.fresh, it)
	}
}

func (i *tagIndex) lookup(doc, unit, kind string) *tagBucket {
	byUnit, ok := i.data[doc]
	if !ok {
		return nil
	}
	byKind, ok := byUnit[unit]
	if !ok {
		return nil
	}
	return byKind[kind]
}

func (i *tagIndex) unitKinds(doc, unit string) []string {
	byUnit, ok := i.data[doc]
	if !ok {
		return nil
	}
	byKind, ok := byUnit[unit]
	if !ok {
		return nil
	}
	kinds := make([]string, 0, len(byKind))
	for k := range byKind {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	return kinds
}

func (i *tagIndex) hasTags(doc string) bool {
	byUnit, ok := i.data[doc]
	if !ok {
		return false
	}
	for _, byKind := range byUnit {
		for _, b := range byKind {
			if len(b.fresh) > 0 || len(b.stale) > 0 {
				return true
			}
		}
	}
	return false
}

// Verify checks tags against the current referential and returns a report.
// @implements(TRC-COV-001#5f9f19a4, TRC-COV-002#ed104e86, TRC-ORPHAN-001#42d00cae, TRC-REPORT-001#7755462e, TRC-STALE-001#47fe1473)
func (a *App) Verify(ctx context.Context) (*domain.Report, error) {
	return reqcache.GetOrLoad(ctx, "traceability.verify", func() (*domain.Report, error) {
		return a.verify(ctx)
	})
}

func (a *App) verify(ctx context.Context) (*domain.Report, error) {
	snap, err := a.snapshotCached(ctx)
	if err != nil {
		return nil, err
	}
	scan, err := a.scanCached(ctx, snap.Config)
	if err != nil {
		return nil, err
	}
	tags, malformed, warnings := scan.tags, scan.malformed, scan.warnings

	docs, rules, ingresses := buildDocs(snap)
	for _, ing := range ingresses {
		ing.required = ingressRequired(ing, rules)
	}

	issues := make([]domain.Issue, 0)
	for _, m := range malformed {
		issues = append(issues, domain.Issue{
			Kind:    "malformed",
			File:    m.File,
			Line:    m.Line,
			Target:  m.Element,
			Message: m.Message,
		})
	}

	idx := newTagIndex()
	for _, t := range tags {
		doc, ok := docs[t.Document]
		if !ok {
			issues = append(issues, domain.Issue{
				Kind:     "orphan",
				Document: t.Document,
				Unit:     t.Unit,
				TagKind:  t.Kind,
				File:     t.File,
				Line:     t.Line,
				Target:   tagTarget(t.Document, t.Unit),
				OldHash:  t.Hash,
				Message:  fmt.Sprintf("unknown document %s", t.Document),
			})
			continue
		}
		if doc.kind == "rule" && doc.status == "deprecated" {
			issues = append(issues, domain.Issue{
				Kind:     "deprecated",
				Document: t.Document,
				Unit:     t.Unit,
				TagKind:  t.Kind,
				File:     t.File,
				Line:     t.Line,
				Target:   tagTarget(t.Document, t.Unit),
				OldHash:  t.Hash,
				Message:  fmt.Sprintf("tag targets deprecated rule %s", t.Document),
			})
			continue
		}
		if t.Unit != "" {
			unit, ok := doc.units[t.Unit]
			if !ok {
				issues = append(issues, domain.Issue{
					Kind:     "orphan",
					Document: t.Document,
					Unit:     t.Unit,
					TagKind:  t.Kind,
					File:     t.File,
					Line:     t.Line,
					Target:   tagTarget(t.Document, t.Unit),
					OldHash:  t.Hash,
					Message:  fmt.Sprintf("unknown unit %s.%s", t.Document, t.Unit),
				})
				continue
			}
			stale := t.Hash != "" && t.Hash != unit.hash
			idx.add(t, stale, unit.hash)
			continue
		}
		stale := t.Hash != "" && t.Hash != doc.hash
		idx.add(t, stale, doc.hash)
	}

	selected := make(map[string]bool)
	for _, d := range docs {
		if d.kind == "rule" && d.status == "validated" {
			selected[d.id] = true
		}
		if d.kind == "ingress" && d.required {
			selected[d.id] = true
		}
	}
	for id, d := range docs {
		if idx.hasTags(id) && (d.kind != "rule" || d.status != "deprecated") {
			selected[id] = true
		}
	}
	ids := make([]string, 0, len(selected))
	for id := range selected {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	reports := make([]domain.DocumentReport, 0, len(ids))
	rowOK := make(map[string]bool)
	for _, id := range ids {
		d := docs[id]
		rows, docIssues := verifyDocument(d, idx, snap.Config)
		issues = append(issues, docIssues...)
		ok := true
		for _, row := range rows {
			if row.Status != domain.StatusOK {
				ok = false
			}
		}
		if rows == nil {
			rows = []domain.Row{}
		}
		rowOK[id] = ok
		reports = append(reports, domain.DocumentReport{
			ID:     d.id,
			Kind:   d.kind,
			Status: d.status,
			Rev:    d.rev,
			Hash:   d.hash,
			Rows:   rows,
			OK:     ok,
		})
	}

	issueDocs := make(map[string]bool)
	for _, is := range issues {
		if is.Document != "" {
			issueDocs[is.Document] = true
		}
	}
	for i := range reports {
		reports[i].OK = rowOK[reports[i].ID] && !issueDocs[reports[i].ID]
	}

	type staleKey struct {
		doc  string
		unit string
		kind string
		file string
		line int
	}
	seenStale := map[staleKey]bool{}
	staleCount, missingCount, unknownCount := 0, 0, 0
	for _, rep := range reports {
		for _, row := range rep.Rows {
			switch row.Status {
			case domain.StatusStale:
				if len(row.Locations) == 0 {
					staleCount++
				} else {
					for _, loc := range row.Locations {
						k := staleKey{doc: row.Document, unit: row.Unit, kind: row.Kind, file: loc.File, line: loc.Line}
						if !seenStale[k] {
							seenStale[k] = true
							staleCount++
						}
					}
				}
			case domain.StatusMissing:
				missingCount++
			case domain.StatusUnknown:
				unknownCount++
			}
		}
	}
	malformedCount, orphanCount, deprecatedCount := 0, 0, 0
	for _, is := range issues {
		switch is.Kind {
		case "stale":
			k := staleKey{doc: is.Document, unit: is.Unit, kind: is.TagKind, file: is.File, line: is.Line}
			if !seenStale[k] {
				seenStale[k] = true
				staleCount++
			}
		case "malformed":
			malformedCount++
		case "orphan":
			orphanCount++
		case "deprecated":
			deprecatedCount++
		case "unknown":
			unknownCount++
		}
	}

	ok := len(issues) == 0
	if ok {
		for _, rep := range reports {
			if !rep.OK {
				ok = false
				break
			}
		}
	}

	return &domain.Report{
		OK:              ok,
		Documents:       reports,
		Issues:          issues,
		Warnings:        warnings,
		StaleCount:      staleCount,
		MissingCount:    missingCount,
		UnknownCount:    unknownCount,
		MalformedCount:  malformedCount,
		OrphanCount:     orphanCount,
		DeprecatedCount: deprecatedCount,
	}, nil
}

func buildDocs(snap *modelport.Snapshot) (map[string]*docInfo, map[string]*docInfo, []*docInfo) {
	docs := make(map[string]*docInfo, len(snap.Rules)+len(snap.Ingresses))
	rules := make(map[string]*docInfo, len(snap.Rules))
	ingresses := make([]*docInfo, 0, len(snap.Ingresses))

	for _, rv := range snap.Rules {
		d := &docInfo{
			id:        rv.ID,
			kind:      "rule",
			status:    rv.Status,
			rev:       rv.Rev,
			hash:      rv.Hash,
			traceable: rv.Traceable,
			units:     make(map[string]*unitInfo, len(rv.Units)),
		}
		for _, uv := range rv.Units {
			suffix := uv.Suffix
			if suffix == "" {
				if i := strings.LastIndex(uv.ID, "."); i >= 0 {
					suffix = uv.ID[i+1:]
				} else {
					suffix = uv.ID
				}
			}
			d.units[suffix] = &unitInfo{
				id:     uv.ID,
				suffix: suffix,
				kind:   uv.Kind,
				verify: append([]string(nil), uv.Verify...),
				hash:   uv.Hash,
			}
			d.unitOrder = append(d.unitOrder, suffix)
		}
		docs[d.id] = d
		rules[d.id] = d
	}
	for _, iv := range snap.Ingresses {
		status := iv.Status
		if status == "" {
			status = "validated"
		}
		d := &docInfo{
			id:     iv.ID,
			kind:   "ingress",
			status: status,
			hash:   iv.Hash,
			rules:  append([]string(nil), iv.Rules...),
			units:  map[string]*unitInfo{},
		}
		docs[d.id] = d
		ingresses = append(ingresses, d)
	}
	return docs, rules, ingresses
}

func ingressRequired(ing *docInfo, rules map[string]*docInfo) bool {
	if len(ing.rules) == 0 {
		return false
	}
	for _, rid := range ing.rules {
		r, ok := rules[rid]
		if !ok || r.status != "validated" {
			return false
		}
	}
	return true
}

func verifyDocument(d *docInfo, idx *tagIndex, cfg modelport.Config) ([]domain.Row, []domain.Issue) {
	var rows []domain.Row
	var issues []domain.Issue

	if d.kind == "ingress" {
		if row, rowIssues := implementationRow(d, idx, d.required); row != nil {
			rows = append(rows, *row)
			issues = append(issues, rowIssues...)
		}
		for _, kind := range idx.unitKinds(d.id, "") {
			if kind == "implements" {
				continue
			}
			b := idx.lookup(d.id, "", kind)
			for _, it := range b.stale {
				issues = append(issues, staleIssue(d.id, "", kind, it))
			}
		}
		return rows, issues
	}

	required := cfg.RuleImplementation && d.traceable && d.status == "validated"
	if row, rowIssues := implementationRow(d, idx, required); row != nil {
		rows = append(rows, *row)
		issues = append(issues, rowIssues...)
	}
	for _, kind := range idx.unitKinds(d.id, "") {
		if kind == "implements" {
			continue
		}
		b := idx.lookup(d.id, "", kind)
		for _, it := range b.stale {
			issues = append(issues, staleIssue(d.id, "", kind, it))
		}
	}
	for _, suffix := range d.unitOrder {
		u := d.units[suffix]
		unitRows, unitIssues := verifyUnit(d, u, idx, cfg)
		rows = append(rows, unitRows...)
		issues = append(issues, unitIssues...)
	}
	return rows, issues
}

func implementationRow(d *docInfo, idx *tagIndex, required bool) (*domain.Row, []domain.Issue) {
	b := idx.lookup(d.id, "", "implements")
	var issues []domain.Issue
	if b == nil || (len(b.fresh) == 0 && len(b.stale) == 0) {
		if required {
			return &domain.Row{
				Document: d.id,
				Unit:     "",
				Kind:     "implements",
				Status:   domain.StatusMissing,
				Required: true,
			}, nil
		}
		return nil, nil
	}
	if len(b.fresh) > 0 {
		row := &domain.Row{
			Document:  d.id,
			Unit:      "",
			Kind:      "implements",
			Status:    domain.StatusOK,
			Locations: locationsOf(b.fresh),
			Required:  required,
		}
		for _, it := range b.stale {
			issues = append(issues, staleIssue(d.id, "", "implements", it))
		}
		return row, issues
	}
	row := &domain.Row{
		Document:    d.id,
		Unit:        "",
		Kind:        "implements",
		Status:      domain.StatusStale,
		Locations:   locationsOf(b.stale),
		OldHash:     b.stale[0].tag.Hash,
		CurrentHash: b.stale[0].current,
		Required:    required,
	}
	if !required {
		for _, it := range b.stale {
			issues = append(issues, staleIssue(d.id, "", "implements", it))
		}
	} else if len(b.stale) > 1 {
		for _, it := range b.stale[1:] {
			issues = append(issues, staleIssue(d.id, "", "implements", it))
		}
	}
	return row, issues
}

func verifyUnit(d *docInfo, u *unitInfo, idx *tagIndex, cfg modelport.Config) ([]domain.Row, []domain.Issue) {
	if d.status == "draft" || d.status == "extracted" {
		var issues []domain.Issue
		for _, kind := range idx.unitKinds(d.id, u.suffix) {
			b := idx.lookup(d.id, u.suffix, kind)
			for _, it := range b.stale {
				issues = append(issues, staleIssue(d.id, u.suffix, kind, it))
			}
		}
		return nil, issues
	}

	if u.kind == "invariant" {
		if len(u.verify) > 0 {
			return allModeRows(d, u, idx, u.verify)
		}
		return optionalUnitRows(d, u, idx)
	}

	var requiredKinds []string
	mode := ""
	if len(u.verify) > 0 {
		requiredKinds = append([]string(nil), u.verify...)
		mode = "all"
	} else if d.traceable {
		requiredKinds = append([]string(nil), cfg.Verify...)
		if cfg.VerifyMode == "all" {
			mode = "all"
		} else {
			mode = "any"
		}
	}

	if len(requiredKinds) == 0 {
		return optionalUnitRows(d, u, idx)
	}
	if mode == "any" {
		return anyModeRows(d, u, idx, requiredKinds)
	}
	return allModeRows(d, u, idx, requiredKinds)
}

// optionalUnitRows checks tags on invariants and on non-required units. These
// units never produce MISSING rows. Every stale tag produces a stale issue.
func optionalUnitRows(d *docInfo, u *unitInfo, idx *tagIndex) ([]domain.Row, []domain.Issue) {
	var rows []domain.Row
	var issues []domain.Issue
	for _, kind := range idx.unitKinds(d.id, u.suffix) {
		b := idx.lookup(d.id, u.suffix, kind)
		if len(b.fresh) > 0 {
			rows = append(rows, domain.Row{
				Document:  d.id,
				Unit:      u.suffix,
				Kind:      kind,
				Status:    domain.StatusOK,
				Locations: locationsOf(b.fresh),
				Required:  false,
			})
		} else if len(b.stale) > 0 {
			rows = append(rows, domain.Row{
				Document:    d.id,
				Unit:        u.suffix,
				Kind:        kind,
				Status:      domain.StatusStale,
				Locations:   locationsOf(b.stale),
				OldHash:     b.stale[0].tag.Hash,
				CurrentHash: b.stale[0].current,
				Required:    false,
			})
		}
		for _, it := range b.stale {
			issues = append(issues, staleIssue(d.id, u.suffix, kind, it))
		}
	}
	return rows, issues
}

func allModeRows(d *docInfo, u *unitInfo, idx *tagIndex, kinds []string) ([]domain.Row, []domain.Issue) {
	var rows []domain.Row
	var issues []domain.Issue
	required := make(map[string]bool, len(kinds))
	for _, kind := range kinds {
		if required[kind] {
			continue
		}
		required[kind] = true
		b := idx.lookup(d.id, u.suffix, kind)
		if b == nil || (len(b.fresh) == 0 && len(b.stale) == 0) {
			rows = append(rows, domain.Row{
				Document: d.id,
				Unit:     u.suffix,
				Kind:     kind,
				Status:   domain.StatusMissing,
				Required: true,
			})
			continue
		}
		if len(b.fresh) > 0 {
			rows = append(rows, domain.Row{
				Document:  d.id,
				Unit:      u.suffix,
				Kind:      kind,
				Status:    domain.StatusOK,
				Locations: locationsOf(b.fresh),
				Required:  true,
			})
			for _, it := range b.stale {
				issues = append(issues, staleIssue(d.id, u.suffix, kind, it))
			}
			continue
		}
		rows = append(rows, domain.Row{
			Document:    d.id,
			Unit:        u.suffix,
			Kind:        kind,
			Status:      domain.StatusStale,
			Locations:   locationsOf(b.stale),
			OldHash:     b.stale[0].tag.Hash,
			CurrentHash: b.stale[0].current,
			Required:    true,
		})
		for _, it := range b.stale[1:] {
			issues = append(issues, staleIssue(d.id, u.suffix, kind, it))
		}
	}
	issues = append(issues, extraKindIssues(d, u, idx, required)...)
	return rows, issues
}

// anyModeRows implements verify_mode any. When no required kind has a tag, one
// MISSING row names every accepted kind joined with "|".
func anyModeRows(d *docInfo, u *unitInfo, idx *tagIndex, kinds []string) ([]domain.Row, []domain.Issue) {
	var rows []domain.Row
	var issues []domain.Issue
	required := make(map[string]bool, len(kinds))
	unique := make([]string, 0, len(kinds))
	for _, kind := range kinds {
		if required[kind] {
			continue
		}
		required[kind] = true
		unique = append(unique, kind)
	}
	anyFresh, anyStale := false, false
	for _, kind := range unique {
		b := idx.lookup(d.id, u.suffix, kind)
		if b == nil {
			continue
		}
		if len(b.fresh) > 0 {
			anyFresh = true
		}
		if len(b.stale) > 0 {
			anyStale = true
		}
	}
	switch {
	case anyFresh:
		for _, kind := range unique {
			b := idx.lookup(d.id, u.suffix, kind)
			if b == nil {
				continue
			}
			if len(b.fresh) > 0 {
				rows = append(rows, domain.Row{
					Document:  d.id,
					Unit:      u.suffix,
					Kind:      kind,
					Status:    domain.StatusOK,
					Locations: locationsOf(b.fresh),
					Required:  true,
				})
			}
			for _, it := range b.stale {
				issues = append(issues, staleIssue(d.id, u.suffix, kind, it))
			}
		}
	case anyStale:
		for _, kind := range unique {
			b := idx.lookup(d.id, u.suffix, kind)
			if b == nil || len(b.fresh) > 0 || len(b.stale) == 0 {
				continue
			}
			rows = append(rows, domain.Row{
				Document:    d.id,
				Unit:        u.suffix,
				Kind:        kind,
				Status:      domain.StatusStale,
				Locations:   locationsOf(b.stale),
				OldHash:     b.stale[0].tag.Hash,
				CurrentHash: b.stale[0].current,
				Required:    true,
			})
			for _, it := range b.stale[1:] {
				issues = append(issues, staleIssue(d.id, u.suffix, kind, it))
			}
		}
	default:
		if len(unique) > 0 {
			rows = append(rows, domain.Row{
				Document: d.id,
				Unit:     u.suffix,
				Kind:     strings.Join(unique, "|"),
				Status:   domain.StatusMissing,
				Required: true,
			})
		}
	}
	issues = append(issues, extraKindIssues(d, u, idx, required)...)
	return rows, issues
}

func extraKindIssues(d *docInfo, u *unitInfo, idx *tagIndex, required map[string]bool) []domain.Issue {
	var issues []domain.Issue
	for _, kind := range idx.unitKinds(d.id, u.suffix) {
		if required[kind] {
			continue
		}
		b := idx.lookup(d.id, u.suffix, kind)
		for _, it := range b.stale {
			issues = append(issues, staleIssue(d.id, u.suffix, kind, it))
		}
	}
	return issues
}

func locationsOf(tags []indexedTag) []domain.Location {
	locs := make([]domain.Location, 0, len(tags))
	for _, it := range tags {
		locs = append(locs, domain.Location{File: it.tag.File, Line: it.tag.Line})
	}
	return locs
}

func staleIssue(doc, unit, kind string, it indexedTag) domain.Issue {
	target := tagTarget(doc, unit)
	return domain.Issue{
		Kind:        "stale",
		Document:    doc,
		Unit:        unit,
		TagKind:     kind,
		File:        it.tag.File,
		Line:        it.tag.Line,
		Target:      target,
		OldHash:     it.tag.Hash,
		CurrentHash: it.current,
		Message:     fmt.Sprintf("stale tag for %s: hash %s differs from current hash %s", target, it.tag.Hash, it.current),
	}
}

func tagTarget(doc, unit string) string {
	if unit == "" {
		return doc
	}
	return doc + "." + unit
}
