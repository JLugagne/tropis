package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/model/domain/repositories/tropisrepo"
	"github.com/JLugagne/tropis/internal/pkg/reqcache"
	"github.com/JLugagne/tropis/internal/pkg/schema"
	"github.com/JLugagne/tropis/internal/pkg/yamlutil"
)

type pathOverride struct {
	path    string
	content []byte
}

// Check validates the referential structure and returns every finding.
// @implements(MDL-DOM-001#c9f659c3, MDL-TERM-001#8af896c2)
func (a *App) Check(ctx context.Context) (*domain.CheckReport, error) {
	return a.check(ctx, nil)
}

// CheckOverride validates the referential as if path had content.
func (a *App) CheckOverride(ctx context.Context, path string, content []byte) (*domain.CheckReport, error) {
	return a.check(ctx, &pathOverride{path: path, content: content})
}

func (a *App) check(ctx context.Context, override *pathOverride) (*domain.CheckReport, error) {
	ctx = reqcache.WithCache(ctx)
	cfgDoc, cfgValue, cfgFindings, err := a.readConfig(ctx)
	if err != nil {
		return nil, err
	}
	cfg := cfgDoc.Config
	listRoot := cfg.Root
	if cfg.ValidateRoot() != nil || listRoot == "" {
		listRoot = domain.DefaultConfig().Root
	}

	schemasRaw, err := a.repo.ReadSchemas(ctx, listRoot)
	if err != nil {
		return nil, errors.Join(domain.ErrSchemaMissing, err)
	}
	validator, err := schema.CompileBytes(schemasRaw)
	if err != nil {
		return nil, errors.Join(domain.ErrSchemaMissing, err)
	}

	docs, err := a.repo.List(ctx, listRoot)
	if err != nil {
		return nil, err
	}

	findings := append([]domain.Finding(nil), cfgFindings...)

	if override != nil {
		rel := strings.TrimPrefix(strings.ReplaceAll(override.path, "\\", "/"), "./")
		prefix := strings.TrimSuffix(strings.ReplaceAll(listRoot, "\\", "/"), "/") + "/"
		rel = strings.TrimPrefix(rel, prefix)
		doc, derr := a.repo.Decode(ctx, rel, override.content)
		if doc.Kind == "" {
			findings = append(findings, domain.Finding{
				File: override.path, Code: "UNKNOWN_FILE",
				Message: "file is not a specification document",
			})
		}
		doc.Path = listRoot + "/" + rel
		doc.Raw = override.content
		if derr != nil && doc.DecodeErr == nil {
			doc.DecodeErr = derr
		}
		replaced := false
		for i := range docs {
			if docs[i].Path == doc.Path {
				docs[i] = doc
				replaced = true
				break
			}
		}
		if !replaced && doc.Kind != "" {
			docs = append(docs, doc)
			sort.Slice(docs, func(i, j int) bool { return docs[i].Path < docs[j].Path })
		}
	}

	if cfgValue != nil {
		for _, p := range validator.Validate("config", cfgValue) {
			findings = append(findings, domain.Finding{
				File: ".tropis.yaml", Field: p.Field, Code: "SCHEMA", Message: p.Message,
			})
		}
	}
	for _, k := range cfg.Defaults.Verify {
		if !domain.HasTag(cfg.Tags, k) {
			findings = append(findings, domain.Finding{
				File: ".tropis.yaml", Field: "defaults.verify", Code: "VERIFY_KIND",
				Message: fmt.Sprintf("default verify kind %q is not declared in config tags", k),
			})
		}
	}

	for _, doc := range docs {
		if doc.Kind == "" {
			continue
		}
		hasSchemaProblem := false
		value, yerr := yamlutil.ToJSONValue(doc.Raw)
		if yerr != nil {
			hasSchemaProblem = true
			findings = append(findings, domain.Finding{
				File: doc.Path, Code: "YAML", Message: "invalid YAML: " + yerr.Error(),
			})
		} else {
			for _, p := range validator.Validate(doc.Kind, value) {
				hasSchemaProblem = true
				findings = append(findings, domain.Finding{
					File: doc.Path, Field: p.Field, Code: "SCHEMA", Message: p.Message,
				})
			}
		}
		if doc.DecodeErr != nil && !hasSchemaProblem {
			findings = append(findings, domain.Finding{
				File: doc.Path, Code: "DECODE", Message: doc.DecodeErr.Error(),
			})
		}
	}

	ref := domain.NewReferential(cfg)
	for _, doc := range docs {
		addDecoded(ref, doc)
	}
	ref.Index()

	findings = append(findings, a.crossCheck(ctx, listRoot, cfg, ref, docs)...)

	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].File != findings[j].File {
			return findings[i].File < findings[j].File
		}
		if findings[i].Field != findings[j].Field {
			return findings[i].Field < findings[j].Field
		}
		if findings[i].Code != findings[j].Code {
			return findings[i].Code < findings[j].Code
		}
		return findings[i].Message < findings[j].Message
	})
	warnings := validationWarnings(ref)
	warnings = append(warnings, glossaryTermWarnings(ref)...)
	return &domain.CheckReport{
		OK:       len(findings) == 0,
		Findings: findings,
		Warnings: warnings,
	}, nil
}

func glossaryTermWarnings(ref *domain.Referential) []domain.Finding {
	type domainTermInfo struct {
		known map[string]bool
		terms []string
		lower []string
	}
	byDomain := make(map[string]*domainTermInfo, len(ref.Glossaries))
	for dom, g := range ref.Glossaries {
		if len(g.Terms) == 0 {
			continue
		}
		info := &domainTermInfo{
			known: make(map[string]bool, len(g.Terms)),
			terms: make([]string, 0, len(g.Terms)),
			lower: make([]string, 0, len(g.Terms)),
		}
		for _, t := range g.Terms {
			trimmed := strings.TrimSpace(t.Term)
			if trimmed == "" || info.known[t.Term] {
				continue
			}
			info.known[t.Term] = true
			info.terms = append(info.terms, t.Term)
			info.lower = append(info.lower, strings.ToLower(trimmed))
		}
		byDomain[dom] = info
	}

	var out []domain.Finding
	for _, r := range ref.Rules {
		if r.Status() == domain.RuleDeprecated {
			continue
		}
		info, ok := byDomain[r.Domain()]
		if !ok || len(info.terms) == 0 {
			continue
		}
		declared := make(map[string]bool, len(r.Terms()))
		for _, t := range r.Terms() {
			declared[t] = true
		}
		lowerText := strings.ToLower(ruleNormativeText(r))
		file := ref.Files[string(r.ID())]

		var missing []string
		for i, term := range info.terms {
			if declared[term] {
				continue
			}
			if containsWholeTermLower(lowerText, info.lower[i]) {
				missing = append(missing, term)
			}
		}
		sort.Strings(missing)
		for _, term := range missing {
			out = append(out, domain.Finding{
				File:    file,
				Field:   "terms",
				Code:    "UNDECLARED_TERM",
				Message: fmt.Sprintf("rule %s uses glossary term %q without listing it in terms", r.ID(), term),
			})
		}

		var unused []string
		for _, term := range r.Terms() {
			if !info.known[term] {
				continue
			}
			if !containsWholeTermLower(lowerText, strings.ToLower(strings.TrimSpace(term))) {
				unused = append(unused, term)
			}
		}
		sort.Strings(unused)
		for _, term := range unused {
			out = append(out, domain.Finding{
				File:    file,
				Field:   "terms",
				Code:    "UNUSED_TERM",
				Message: fmt.Sprintf("rule %s lists glossary term %q in terms without using it in the rule text", r.ID(), term),
			})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		if out[i].Code != out[j].Code {
			return out[i].Code < out[j].Code
		}
		return out[i].Message < out[j].Message
	})
	return out
}

func ruleNormativeText(r *domain.Rule) string {
	var b strings.Builder
	b.WriteString(r.Statement())
	for _, inv := range r.Invariants() {
		b.WriteByte('\n')
		b.WriteString(inv.Text)
	}
	for _, sc := range r.Scenarios() {
		b.WriteByte('\n')
		b.WriteString(sc.Given)
		b.WriteByte('\n')
		b.WriteString(sc.When)
		b.WriteByte('\n')
		b.WriteString(sc.Then)
	}
	for _, ec := range r.Errors() {
		b.WriteByte('\n')
		b.WriteString(ec.When)
		b.WriteByte('\n')
		b.WriteString(ec.Response)
	}
	return b.String()
}

func containsWholeTermLower(haystack, needle string) bool {
	if needle == "" {
		return false
	}
	offset := 0
	for offset <= len(haystack)-len(needle) {
		idx := strings.Index(haystack[offset:], needle)
		if idx < 0 {
			return false
		}
		start := offset + idx
		end := start + len(needle)
		leftOK := true
		if start > 0 {
			r, _ := utf8.DecodeLastRuneInString(haystack[:start])
			leftOK = !isTermWordRune(r)
		}
		rightOK := true
		if end < len(haystack) {
			r, _ := utf8.DecodeRuneInString(haystack[end:])
			rightOK = !isTermWordRune(r)
		}
		if leftOK && rightOK {
			return true
		}
		offset = start + 1
	}
	return false
}

func isTermWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func validationWarnings(ref *domain.Referential) []domain.Finding {
	active, draft, extracted, validated := 0, 0, 0, 0
	for _, r := range ref.Rules {
		if r.Status() == domain.RuleDeprecated {
			continue
		}
		active++
		switch r.Status() {
		case domain.RuleDraft:
			draft++
		case domain.RuleExtracted:
			extracted++
		case domain.RuleValidated:
			validated++
		}
	}
	unvalidated := draft + extracted
	if unvalidated == 0 {
		return nil
	}
	code := "DRAFT_RULES"
	if validated == 0 {
		code = "NO_VALIDATED_RULES"
	} else if draft == 0 && extracted > 0 {
		code = "EXTRACTED_RULES"
	}
	msg := fmt.Sprintf("%d of %d active rules are not validated (%d draft, %d validated); run tropis ready before implementation", unvalidated, active, draft, validated)
	if extracted > 0 {
		msg = fmt.Sprintf("%d of %d active rules are not validated (%d draft, %d extracted, %d validated); run tropis ready before implementation", unvalidated, active, draft, extracted, validated)
	}
	return []domain.Finding{{
		Code:    code,
		Message: msg,
	}}
}

func addDecoded(ref *domain.Referential, doc tropisrepo.Document) {
	switch doc.Kind {
	case "domain":
		if doc.Domain != nil {
			ref.Domains = append(ref.Domains, *doc.Domain)
		}
	case "glossary":
		if doc.Glossary != nil {
			ref.Glossaries[doc.Glossary.Domain] = *doc.Glossary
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

type idRef struct {
	path string
	kind string
}

func (a *App) crossCheck(ctx context.Context, root string, cfg domain.Config, ref *domain.Referential, docs []tropisrepo.Document) []domain.Finding {
	var out []domain.Finding
	add := func(file, field, code, msg string) {
		out = append(out, domain.Finding{File: file, Field: field, Code: code, Message: msg})
	}

	// Domains and glossaries.
	domains := map[string]domain.DomainDef{}
	domainPath := map[string]string{}
	for _, doc := range docs {
		if doc.Kind != "domain" || doc.Domain == nil {
			continue
		}
		def := *doc.Domain
		dirDomain := domainDirOf(root, doc.Path)
		if dirDomain != def.Domain {
			add(doc.Path, "domain", "DOMAIN_MISMATCH", fmt.Sprintf("domain %q is declared in directory %q", def.Domain, dirDomain))
		}
		if prev, ok := domainPath[def.Domain]; ok {
			add(doc.Path, "domain", "DUPLICATE_DOMAIN", fmt.Sprintf("domain %s is already declared in %s", def.Domain, prev))
			continue
		}
		domainPath[def.Domain] = doc.Path
		domains[def.Domain] = def
	}
	for name, def := range domains {
		for _, dep := range def.DependsOn {
			if _, ok := domainPath[dep]; !ok {
				add(domainPath[name], "depends_on", "UNKNOWN_DEPENDENCY", fmt.Sprintf("domain %s depends on unknown domain %s", name, dep))
			}
		}
	}

	glossaries := map[string]domain.Glossary{}
	glossaryPaths := map[string]string{}
	glossaryTermSets := map[string]map[string]bool{}
	for _, doc := range docs {
		if doc.Kind != "glossary" || doc.Glossary == nil {
			continue
		}
		g := *doc.Glossary
		dirDomain := domainDirOf(root, doc.Path)
		if dirDomain != g.Domain {
			add(doc.Path, "domain", "DOMAIN_MISMATCH", fmt.Sprintf("glossary %q is declared in directory %q", g.Domain, dirDomain))
		}
		if prev, ok := glossaryPaths[g.Domain]; ok {
			add(doc.Path, "domain", "DUPLICATE_GLOSSARY", fmt.Sprintf("glossary for domain %s is already declared in %s", g.Domain, prev))
		} else {
			glossaryPaths[g.Domain] = doc.Path
			glossaries[g.Domain] = g
		}
		seen := map[string]bool{}
		for _, t := range g.Terms {
			if seen[t.Term] {
				add(doc.Path, "terms", "DUPLICATE_TERM", fmt.Sprintf("domain %s glossary defines term %q two times", g.Domain, t.Term))
			}
			seen[t.Term] = true
		}
		if _, exists := glossaryTermSets[g.Domain]; !exists {
			glossaryTermSets[g.Domain] = seen
		}
	}

	// Document identifiers and known target sets.
	ids := map[string][]idRef{}
	for _, doc := range docs {
		id := documentID(doc)
		if id == "" {
			continue
		}
		ids[id] = append(ids[id], idRef{path: doc.Path, kind: doc.Kind})
	}
	allIDs := map[string]bool{}
	linkTargets := map[string]bool{}
	for id, refs := range ids {
		allIDs[id] = true
		if len(refs) > 1 {
			for i := 1; i < len(refs); i++ {
				add(refs[i].path, "id", "DUPLICATE_ID", fmt.Sprintf("duplicate identifier %s also declared in %s", id, refs[0].path))
			}
		}
		for _, r := range refs {
			if r.kind == "rule" || r.kind == "ingress" || r.kind == "decision" {
				linkTargets[id] = true
			}
		}
	}

	// Rules.
	for _, doc := range docs {
		if doc.Kind != "rule" || doc.Rule == nil {
			continue
		}
		rule := doc.Rule
		path := doc.Path
		id := string(rule.ID())
		dirDomain, stem := rulePathOf(root, path)
		if stem != id {
			add(path, "id", "FILE_NAME", fmt.Sprintf("rule %s is stored in %s", id, stem+".yaml"))
		}
		if dirDomain != rule.Domain() {
			add(path, "domain", "DOMAIN_MISMATCH", fmt.Sprintf("rule %s has domain %q but is in domain directory %q", id, rule.Domain(), dirDomain))
		}
		dom, hasDom := domains[rule.Domain()]
		if !hasDom {
			add(path, "domain", "UNKNOWN_DOMAIN", fmt.Sprintf("rule %s belongs to unknown domain %s", id, rule.Domain()))
		} else if domain.RulePrefix(rule.ID()) != dom.Prefix {
			add(path, "id", "PREFIX_MISMATCH", fmt.Sprintf("rule %s prefix does not match domain %s prefix %s", id, rule.Domain(), dom.Prefix))
		}
		if hasDom {
			for _, l := range rule.Links() {
				if l.Type != domain.LinkDependsOn {
					continue
				}
				target := ref.RuleByID(l.Target)
				if target == nil {
					continue
				}
				if !domainAllows(dom, target.Domain()) {
					add(path, "links", "DOMAIN_DEPENDENCY", fmt.Sprintf("rule %s in domain %s depends on rule %s in domain %s; add %s to depends_on", id, rule.Domain(), l.Target, target.Domain(), target.Domain()))
				}
			}
		}
		g := glossaries[rule.Domain()]
		termSet := glossaryTermSets[rule.Domain()]
		for _, term := range rule.Terms() {
			if !termSet[term] {
				add(path, "terms", "UNKNOWN_TERM", fmt.Sprintf("rule %s lists term %q which is not in the %s glossary", id, term, rule.Domain()))
			}
		}
		for _, l := range rule.Links() {
			if !linkTargets[l.Target] {
				add(path, "links", "SUSPECT_LINK", fmt.Sprintf("rule %s link %s targets unknown document %s", id, l.Type, l.Target))
			}
		}
		seenUnits := map[string]bool{}
		checkDuplicateUnit := func(unitID string) {
			if seenUnits[unitID] {
				add(path, "units", "DUPLICATE_UNIT_ID", fmt.Sprintf("rule %s declares duplicate unit identifier %s", id, unitID))
			}
			seenUnits[unitID] = true
		}
		for _, inv := range rule.Invariants() {
			checkUnitID(add, path, id, inv.ID)
			checkDuplicateUnit(inv.ID)
			checkVerifyKinds(add, cfg, path, inv.ID, inv.Verify)
		}
		for _, sc := range rule.Scenarios() {
			checkUnitID(add, path, id, sc.ID)
			checkDuplicateUnit(sc.ID)
			checkVerifyKinds(add, cfg, path, sc.ID, sc.Verify)
		}
		for _, ec := range rule.Errors() {
			checkUnitID(add, path, id, ec.ID)
			checkDuplicateUnit(ec.ID)
			checkVerifyKinds(add, cfg, path, ec.ID, ec.Verify)
		}
		if rule.Status() == domain.RuleValidated {
			semantic := domain.HashRule(rule)
			switch {
			case rule.ValidatedHash() == "":
				add(path, "validated_hash", "MISSING_VALIDATED_HASH", fmt.Sprintf("validated rule %s has no validated_hash", id))
			case rule.ValidatedHash() != semantic:
				add(path, "validated_hash", "STALE_VALIDATED_HASH", fmt.Sprintf("validated rule %s has validated_hash %s but the current semantic hash is %s", id, rule.ValidatedHash(), semantic))
			}
			switch {
			case rule.GlossaryHash() == "":
				add(path, "glossary_hash", "MISSING_GLOSSARY_HASH", fmt.Sprintf("validated rule %s has no glossary_hash", id))
			default:
				gh, err := domain.GlossaryHash(rule.Terms(), g)
				if err != nil {
					add(path, "glossary_hash", "GLOSSARY_HASH", fmt.Sprintf("validated rule %s: %s", id, err.Error()))
				} else if gh != rule.GlossaryHash() {
					add(path, "glossary_hash", "STALE_GLOSSARY_HASH", fmt.Sprintf("validated rule %s has glossary_hash %s but the current glossary hash is %s", id, rule.GlossaryHash(), gh))
				}
			}
		}
	}

	// Ingress points.
	for _, doc := range docs {
		if doc.Kind != "ingress" || doc.Ingress == nil {
			continue
		}
		ing := doc.Ingress
		path := doc.Path
		id := string(ing.ID())
		dirDomain, stem := ingressPathOf(root, path)
		if stem != id {
			add(path, "id", "FILE_NAME", fmt.Sprintf("ingress %s is stored in %s", id, stem+".yaml"))
		}
		dom, hasDom := domains[dirDomain]
		if dirDomain == "" {
			add(path, "id", "INGRESS_PATH", fmt.Sprintf("ingress %s is not in a domain ingress directory", id))
		} else if !hasDom {
			add(path, "id", "UNKNOWN_DOMAIN", fmt.Sprintf("ingress %s is in unknown domain directory %s", id, dirDomain))
		} else if domain.RulePrefix(domain.RuleID(id)) != dom.Prefix {
			add(path, "id", "PREFIX_MISMATCH", fmt.Sprintf("ingress %s prefix does not match domain %s prefix %s", id, dirDomain, dom.Prefix))
		}
		ruleSet := map[string]bool{}
		for _, r := range ing.Rules() {
			ruleSet[r] = true
			rl := ref.RuleByID(r)
			if rl == nil {
				add(path, "rules", "UNKNOWN_RULE", fmt.Sprintf("ingress %s references unknown rule %s", id, r))
				continue
			}
			if hasDom && !domainAllows(dom, rl.Domain()) {
				add(path, "rules", "DOMAIN_DEPENDENCY", fmt.Sprintf("ingress %s in domain %s references rule %s in domain %s; add %s to depends_on", id, dom.Domain, r, rl.Domain(), rl.Domain()))
			}
		}
		for _, auth := range ing.Authorization() {
			if !ruleSet[auth] {
				add(path, "authorization", "AUTHORIZATION_NOT_IN_RULES", fmt.Sprintf("ingress %s authorization rule %s is not in its rules list", id, auth))
			}
		}
		for _, e := range ing.Errors() {
			i := strings.LastIndex(e, ".")
			if i <= 0 {
				add(path, "errors", "UNKNOWN_ERROR_UNIT", fmt.Sprintf("ingress %s error %s has a bad format", id, e))
				continue
			}
			ruleID := e[:i]
			suffix := e[i+1:]
			rl := ref.RuleByID(ruleID)
			if rl == nil || !ruleSet[ruleID] {
				add(path, "errors", "UNKNOWN_ERROR_UNIT", fmt.Sprintf("ingress %s error %s does not belong to a rule in its rules list", id, e))
				continue
			}
			found := false
			for _, ec := range rl.Errors() {
				if domain.UnitSuffix(ec.ID) == suffix {
					found = true
					break
				}
			}
			if !found {
				add(path, "errors", "UNKNOWN_ERROR_UNIT", fmt.Sprintf("ingress %s error %s does not exist in rule %s", id, e, ruleID))
			}
		}
	}

	// Decision records.
	for _, doc := range docs {
		if doc.Kind != "decision" || doc.Decision == nil {
			continue
		}
		dec := doc.Decision
		path := doc.Path
		id := string(dec.ID())
		stem := fileStemOf(path)
		if stem != id {
			add(path, "id", "FILE_NAME", fmt.Sprintf("decision %s is stored in %s.yaml", id, stem))
		}
		expected := "ADR-"
		if dec.Kind() == "tdr" {
			expected = "TDR-"
		}
		if !strings.HasPrefix(id, expected) {
			add(path, "id", "PREFIX_MISMATCH", fmt.Sprintf("decision %s prefix does not match kind %s", id, dec.Kind()))
		}
		for _, l := range dec.Links() {
			if !linkTargets[l.Target] {
				add(path, "links", "SUSPECT_LINK", fmt.Sprintf("decision %s link %s targets unknown document %s", id, l.Type, l.Target))
			}
		}
		if dec.Supersedes() == id {
			add(path, "supersedes", "SELF_SUPERSEDE", fmt.Sprintf("decision %s cannot supersede itself", id))
		} else if dec.Supersedes() != "" && ref.DecisionByID(dec.Supersedes()) == nil {
			add(path, "supersedes", "UNKNOWN_SUPERSEDES", fmt.Sprintf("decision %s supersedes unknown decision %s", id, dec.Supersedes()))
		}
		if dec.Status() == domain.DecisionAccepted {
			semantic := domain.HashDecision(dec)
			switch {
			case dec.ValidatedHash() == "":
				add(path, "validated_hash", "MISSING_VALIDATED_HASH", fmt.Sprintf("accepted decision %s has no validated_hash", id))
			case dec.ValidatedHash() != semantic:
				add(path, "validated_hash", "STALE_VALIDATED_HASH", fmt.Sprintf("accepted decision %s has validated_hash %s but the current semantic hash is %s", id, dec.ValidatedHash(), semantic))
			}
		}
	}

	// Inbox items.
	for _, doc := range docs {
		if doc.Kind != "inbox" || doc.InboxItem == nil {
			continue
		}
		item := doc.InboxItem
		path := doc.Path
		id := string(item.ID())
		if fileStemOf(path) != id {
			add(path, "id", "FILE_NAME", fmt.Sprintf("inbox item %s is stored in %s.yaml", id, fileStemOf(path)))
		}
		for _, target := range item.Targets() {
			if after, ok := strings.CutPrefix(target, "file:"); ok {
				rel := after
				exists, err := a.repo.FileExists(ctx, rel)
				if err != nil || !exists {
					add(path, "target", "UNKNOWN_TARGET", fmt.Sprintf("inbox item %s targets unknown file %s", id, rel))
				}
			} else if !allIDs[target] {
				add(path, "target", "UNKNOWN_TARGET", fmt.Sprintf("inbox item %s targets unknown document %s", id, target))
			}
		}
		if item.Status() == domain.InboxResolved && item.Resolution() == nil {
			add(path, "resolution", "MISSING_RESOLUTION", fmt.Sprintf("resolved inbox item %s has no resolution", id))
		}
		if res := item.Resolution(); res != nil {
			if res.Action != domain.ActionNone && res.Ref == "" {
				add(path, "resolution", "MISSING_RESOLUTION_REF", fmt.Sprintf("inbox item %s action %s has no reference", id, res.Action))
			}
			if res.Ref != "" {
				if after, ok := strings.CutPrefix(res.Ref, "file:"); ok {
					rel := after
					exists, err := a.repo.FileExists(ctx, rel)
					if err != nil || !exists {
						add(path, "resolution", "UNKNOWN_RESOLUTION_REF", fmt.Sprintf("inbox item %s resolution references unknown file %s", id, rel))
					}
				} else if !allIDs[res.Ref] {
					add(path, "resolution", "UNKNOWN_RESOLUTION_REF", fmt.Sprintf("inbox item %s resolution references unknown document %s", id, res.Ref))
				}
			}
		}
	}

	// Comments.
	for _, doc := range docs {
		if doc.Kind != "comment" || doc.Comment == nil {
			continue
		}
		c := doc.Comment
		path := doc.Path
		id := string(c.ID())
		if fileStemOf(path) != id {
			add(path, "id", "FILE_NAME", fmt.Sprintf("comment %s is stored in %s.yaml", id, fileStemOf(path)))
		}
		target := c.Target()
		if after, ok := strings.CutPrefix(target, "file:"); ok {
			rel := after
			exists, err := a.repo.FileExists(ctx, rel)
			if err != nil || !exists {
				add(path, "target", "UNKNOWN_TARGET", fmt.Sprintf("comment %s targets unknown file %s", id, rel))
			}
		} else if !allIDs[target] {
			add(path, "target", "UNKNOWN_TARGET", fmt.Sprintf("comment %s targets unknown document %s", id, target))
		}
	}

	return out
}

func domainAllows(def domain.DomainDef, other string) bool {
	if other == def.Domain {
		return true
	}
	return slices.Contains(def.DependsOn, other)
}

func checkUnitID(add func(file, field, code, msg string), path, ruleID, unitID string) {
	if !strings.HasPrefix(unitID, ruleID+".") {
		add(path, "units", "UNIT_ID", fmt.Sprintf("unit identifier %s does not belong to rule %s", unitID, ruleID))
	}
}

func checkVerifyKinds(add func(file, field, code, msg string), cfg domain.Config, path, unitID string, verify []string) {
	for _, k := range verify {
		if !domain.HasTag(cfg.Tags, k) {
			add(path, "verify", "VERIFY_KIND", fmt.Sprintf("unit %s declares verify kind %q which is not declared in config tags", unitID, k))
		}
	}
}

func documentID(doc tropisrepo.Document) string {
	switch doc.Kind {
	case "rule":
		if doc.Rule != nil {
			return string(doc.Rule.ID())
		}
	case "ingress":
		if doc.Ingress != nil {
			return string(doc.Ingress.ID())
		}
	case "decision":
		if doc.Decision != nil {
			return string(doc.Decision.ID())
		}
	case "inbox":
		if doc.InboxItem != nil {
			return string(doc.InboxItem.ID())
		}
	case "comment":
		if doc.Comment != nil {
			return string(doc.Comment.ID())
		}
	}
	return ""
}

func relToTropis(root, path string) string {
	path = strings.ReplaceAll(path, "\\", "/")
	prefix := strings.TrimSuffix(root, "/") + "/"
	if after, ok := strings.CutPrefix(path, prefix); ok {
		return after
	}
	return path
}

func splitPath(rel string) []string { return strings.Split(rel, "/") }

func rulePathOf(root, path string) (domainName, stem string) {
	parts := splitPath(relToTropis(root, path))
	if len(parts) != 4 || parts[0] != "domains" || parts[2] != "rules" {
		return "", fileStem(path)
	}
	return parts[1], fileStem(parts[3])
}

func ingressPathOf(root, path string) (domainName, stem string) {
	parts := splitPath(relToTropis(root, path))
	if len(parts) != 4 || parts[0] != "domains" || parts[2] != "ingress" {
		return "", fileStem(path)
	}
	return parts[1], fileStem(parts[3])
}

func domainDirOf(root, path string) string {
	parts := splitPath(relToTropis(root, path))
	if len(parts) == 3 && parts[0] == "domains" && (parts[2] == "domain.yaml" || parts[2] == "glossary.yaml") {
		return parts[1]
	}
	return ""
}

func fileStem(path string) string {
	base := path
	if i := strings.LastIndex(base, "/"); i >= 0 {
		base = base[i+1:]
	}
	if i := strings.LastIndex(base, "."); i >= 0 {
		return base[:i]
	}
	return base
}

func fileStemOf(path string) string { return fileStem(path) }
