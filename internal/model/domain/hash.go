package domain

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"sort"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// NormalizeText applies the semantic hash text normalization: Unicode NFC,
// LF line endings, tabs and runs of horizontal spaces become one space,
// trailing spaces are stripped and outer newlines are trimmed.
func NormalizeText(s string) string {
	s = norm.NFC.String(s)
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		line = strings.ReplaceAll(line, "\t", " ")
		var b strings.Builder
		prevSpace := false
		for _, r := range line {
			if r == ' ' {
				if !prevSpace {
					b.WriteRune(' ')
				}
				prevSpace = true
				continue
			}
			prevSpace = false
			b.WriteRune(r)
		}
		lines[i] = strings.TrimRight(b.String(), " ")
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

func normalizeStringList(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = NormalizeText(s)
	}
	return out
}

func sortedCopy(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

// CanonicalHash serializes v to compact JSON without HTML escapes and returns
// the first 8 lowercase hexadecimal characters of its SHA-256 digest.
func CanonicalHash(v any) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		panic("model: canonical json: " + err.Error())
	}
	data := bytes.TrimRight(buf.Bytes(), "\n")
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])[:8]
}

// RuleCanonical returns the canonical JSON value of a rule's normative
// content.
func RuleCanonical(r *Rule) any {
	m := map[string]any{
		"statement": NormalizeText(r.statement),
	}
	if len(r.invariants) > 0 {
		arr := make([]any, 0, len(r.invariants))
		for _, inv := range r.invariants {
			entry := map[string]any{
				"id":   inv.ID,
				"text": NormalizeText(inv.Text),
			}
			if len(inv.Verify) > 0 {
				entry["verify"] = normalizeStringList(inv.Verify)
			}
			arr = append(arr, entry)
		}
		m["invariants"] = arr
	}
	if len(r.scenarios) > 0 {
		arr := make([]any, 0, len(r.scenarios))
		for _, sc := range r.scenarios {
			entry := map[string]any{
				"id":    sc.ID,
				"given": NormalizeText(sc.Given),
				"when":  NormalizeText(sc.When),
				"then":  NormalizeText(sc.Then),
			}
			if len(sc.Verify) > 0 {
				entry["verify"] = normalizeStringList(sc.Verify)
			}
			arr = append(arr, entry)
		}
		m["scenarios"] = arr
	}
	if len(r.errors) > 0 {
		arr := make([]any, 0, len(r.errors))
		for _, ec := range r.errors {
			entry := map[string]any{
				"id":       ec.ID,
				"when":     NormalizeText(ec.When),
				"response": NormalizeText(ec.Response),
			}
			if len(ec.Verify) > 0 {
				entry["verify"] = normalizeStringList(ec.Verify)
			}
			arr = append(arr, entry)
		}
		m["errors"] = arr
	}
	if r.interaction != "" {
		m["interaction"] = NormalizeText(r.interaction)
	}
	var depends []string
	for _, l := range r.links {
		if l.Type == LinkDependsOn {
			depends = append(depends, l.Target)
		}
	}
	if len(depends) > 0 {
		sort.Strings(depends)
		m["depends_on"] = depends
	}
	if !r.traceable {
		m["traceable"] = false
	}
	return m
}

func computeRuleHashCache(r *Rule) *ruleHashCache {
	if c := r.hashCache.Load(); c != nil {
		return c
	}
	units := make(map[string]string, len(r.invariants)+len(r.scenarios)+len(r.errors))
	for _, u := range r.invariants {
		units[shortSuffix(u.ID)] = HashInvariant(u.Text)
	}
	for _, u := range r.scenarios {
		units[shortSuffix(u.ID)] = HashScenario(u)
	}
	for _, u := range r.errors {
		units[shortSuffix(u.ID)] = HashErrorCase(u)
	}
	c := &ruleHashCache{
		semantic: CanonicalHash(RuleCanonical(r)),
		units:    units,
	}
	r.hashCache.Store(c)
	return c
}

// HashRule returns the semantic hash of a rule.
// @implements(MDL-HASH-001#5b90b869)
func HashRule(r *Rule) string { return computeRuleHashCache(r).semantic }

// HashInvariant returns the unit hash of an invariant text.
func HashInvariant(text string) string {
	return CanonicalHash(map[string]any{"text": NormalizeText(text)})
}

// HashScenario returns the unit hash of a scenario.
func HashScenario(sc Scenario) string {
	return CanonicalHash(map[string]any{
		"given": NormalizeText(sc.Given),
		"when":  NormalizeText(sc.When),
		"then":  NormalizeText(sc.Then),
	})
}

// HashErrorCase returns the unit hash of an error case.
func HashErrorCase(ec ErrorCase) string {
	return CanonicalHash(map[string]any{
		"when":     NormalizeText(ec.When),
		"response": NormalizeText(ec.Response),
	})
}

// UnitHashes returns the hash of each invariant, scenario and error case
// keyed by its short suffix such as I1, S1 or E1.
// @implements(MDL-HASH-002#c5fb3b42)
func UnitHashes(r *Rule) map[string]string {
	cached := computeRuleHashCache(r).units
	if len(cached) == 0 {
		return map[string]string{}
	}
	return maps.Clone(cached)
}

// UnitHashFor returns the current unit hash for suffix of rule r.
func UnitHashFor(r *Rule, suffix string) (string, bool) {
	h, ok := computeRuleHashCache(r).units[suffix]
	return h, ok
}

func shortSuffix(unitID string) string {
	if i := strings.LastIndex(unitID, "."); i >= 0 {
		return unitID[i+1:]
	}
	return unitID
}

// UnitSuffix returns the short suffix of a unit identifier.
func UnitSuffix(unitID string) string { return shortSuffix(unitID) }

// GlossaryCanonical returns the canonical JSON value of the glossary terms
// listed by a rule.
func GlossaryCanonical(terms []string, g Glossary) (any, error) {
	byName := make(map[string]Term, len(g.Terms))
	for _, t := range g.Terms {
		byName[t.Term] = t
	}
	entries := make([]map[string]any, 0, len(terms))
	for _, name := range terms {
		t, ok := byName[name]
		if !ok {
			return nil, Wrap(ErrUnknownTerm, "UNKNOWN_TERM", "term "+name+" is not in the glossary")
		}
		entry := map[string]any{
			"term":       NormalizeText(t.Term),
			"definition": NormalizeText(t.Definition),
		}
		if len(t.Not) > 0 {
			not := normalizeStringList(t.Not)
			sort.Strings(not)
			entry["not"] = not
		}
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i]["term"].(string) < entries[j]["term"].(string)
	})
	if len(entries) == 0 {
		return []any{}, nil
	}
	out := make([]any, len(entries))
	for i, e := range entries {
		out[i] = e
	}
	return out, nil
}

// GlossaryHash returns the glossary hash of the terms listed by a rule.
// @implements(MDL-HASH-004#599a9df4)
func GlossaryHash(terms []string, g Glossary) (string, error) {
	canonical, err := GlossaryCanonical(terms, g)
	if err != nil {
		return "", err
	}
	return CanonicalHash(canonical), nil
}

// IngressCanonical returns the canonical JSON value of an ingress point.
func IngressCanonical(i *Ingress) any {
	m := map[string]any{
		"kind":          NormalizeText(i.kind),
		"operation":     NormalizeText(i.operation),
		"actor":         NormalizeText(i.actor),
		"rules":         sortedCopy(i.rules),
		"authorization": sortedCopy(i.authorization),
	}
	if len(i.errors) > 0 {
		m["errors"] = sortedCopy(i.errors)
	}
	return m
}

// HashIngress returns the semantic hash of an ingress point.
func HashIngress(i *Ingress) string {
	if c := i.hashCache.Load(); c != nil {
		return *c
	}
	h := CanonicalHash(IngressCanonical(i))
	i.hashCache.Store(&h)
	return h
}

// DecisionCanonical returns the canonical JSON value of a decision record.
func DecisionCanonical(d *Decision) any {
	m := map[string]any{
		"title":        NormalizeText(d.title),
		"context":      NormalizeText(d.context),
		"decision":     NormalizeText(d.decision),
		"consequences": NormalizeText(d.consequences),
	}
	if len(d.alternatives) > 0 {
		arr := make([]any, 0, len(d.alternatives))
		for _, a := range d.alternatives {
			arr = append(arr, map[string]any{
				"option": NormalizeText(a.Option),
				"reason": NormalizeText(a.Reason),
			})
		}
		m["alternatives"] = arr
	}
	if len(d.links) > 0 {
		arr := make([]any, 0, len(d.links))
		for _, l := range d.links {
			arr = append(arr, map[string]any{"type": l.Type, "target": l.Target})
		}
		m["links"] = arr
	}
	return m
}

// HashDecision returns the semantic hash of a decision record.
func HashDecision(d *Decision) string {
	if c := d.hashCache.Load(); c != nil {
		return *c
	}
	h := CanonicalHash(DecisionCanonical(d))
	d.hashCache.Store(&h)
	return h
}
