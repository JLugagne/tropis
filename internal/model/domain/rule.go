package domain

import (
	"sync/atomic"
	"time"
)

// RuleStatus is the review state of a rule.
// @implements(MDL-STAT-001#bad10385, MDL-HASH-003#053fa1b5)
type RuleStatus string

const (
	RuleDraft      RuleStatus = "draft"
	RuleExtracted  RuleStatus = "extracted"
	RuleValidated  RuleStatus = "validated"
	RuleDeprecated RuleStatus = "deprecated"
)

// RuleData carries every field of a rule. It is the value transferred between
// the entity and its persistence adapter.
type RuleData struct {
	ID            RuleID
	Domain        string
	Title         string
	Status        RuleStatus
	Rev           int
	ValidatedHash string
	GlossaryHash  string
	Traceable     bool
	Statement     string
	Terms         []string
	Invariants    []Invariant
	Scenarios     []Scenario
	Errors        []ErrorCase
	Links         []Link
	Interaction   string
}

type ruleHashCache struct {
	semantic string
	units    map[string]string
}

// Rule is a normative statement of the referential.
type Rule struct {
	id            RuleID
	domain        string
	title         string
	status        RuleStatus
	rev           int
	validatedHash string
	glossaryHash  string
	traceable     bool
	statement     string
	terms         []string
	invariants    []Invariant
	scenarios     []Scenario
	errors        []ErrorCase
	links         []Link
	interaction   string

	hashCache atomic.Pointer[ruleHashCache]
}

// NewRule creates a draft rule with rev 1 and traceable defaulting to true.
func NewRule(id RuleID, domainName, title, statement string, now time.Time) (*Rule, error) {
	return NewRuleWithStatus(id, domainName, title, statement, RuleDraft, now)
}

// NewRuleWithStatus creates a draft or extracted rule with rev 1 and traceable defaulting to true.
func NewRuleWithStatus(id RuleID, domainName, title, statement string, status RuleStatus, now time.Time) (*Rule, error) {
	if _, err := ParseRuleID(string(id)); err != nil {
		return nil, err
	}
	if !ValidDomainName(domainName) {
		return nil, Wrap(ErrValidation, "INVALID_DOMAIN", "invalid domain name")
	}
	if title == "" || statement == "" {
		return nil, Wrap(ErrValidation, "INVALID_RULE", "title and statement must not be empty")
	}
	if status == "" {
		status = RuleDraft
	}
	if status != RuleDraft && status != RuleExtracted {
		return nil, Wrap(ErrValidation, "INVALID_STATUS", "initial rule status must be draft or extracted")
	}
	return &Rule{
		id:        id,
		domain:    domainName,
		title:     title,
		status:    status,
		rev:       1,
		traceable: true,
		statement: statement,
	}, nil
}

// ReconstituteRule rebuilds a rule from trusted storage without validation.
func ReconstituteRule(d RuleData) *Rule {
	return &Rule{
		id:            d.ID,
		domain:        d.Domain,
		title:         d.Title,
		status:        d.Status,
		rev:           d.Rev,
		validatedHash: d.ValidatedHash,
		glossaryHash:  d.GlossaryHash,
		traceable:     d.Traceable,
		statement:     d.Statement,
		terms:         cloneStrings(d.Terms),
		invariants:    cloneInvariants(d.Invariants),
		scenarios:     cloneScenarios(d.Scenarios),
		errors:        cloneErrors(d.Errors),
		links:         cloneLinks(d.Links),
		interaction:   d.Interaction,
	}
}

// Data returns a copy of every field of the rule.
func (r *Rule) Data() RuleData {
	return RuleData{
		ID:            r.id,
		Domain:        r.Domain(),
		Title:         r.Title(),
		Status:        r.Status(),
		Rev:           r.Rev(),
		ValidatedHash: r.ValidatedHash(),
		GlossaryHash:  r.GlossaryHash(),
		Traceable:     r.Traceable(),
		Statement:     r.Statement(),
		Terms:         r.Terms(),
		Invariants:    r.Invariants(),
		Scenarios:     r.Scenarios(),
		Errors:        r.Errors(),
		Links:         r.Links(),
		Interaction:   r.Interaction(),
	}
}

func (r *Rule) ID() RuleID              { return r.id }
func (r *Rule) Domain() string          { return r.domain }
func (r *Rule) Title() string           { return r.title }
func (r *Rule) Status() RuleStatus      { return r.status }
func (r *Rule) Rev() int                { return r.rev }
func (r *Rule) ValidatedHash() string   { return r.validatedHash }
func (r *Rule) GlossaryHash() string    { return r.glossaryHash }
func (r *Rule) Traceable() bool         { return r.traceable }
func (r *Rule) Statement() string       { return r.statement }
func (r *Rule) Terms() []string         { return cloneStrings(r.terms) }
func (r *Rule) Invariants() []Invariant { return cloneInvariants(r.invariants) }
func (r *Rule) Scenarios() []Scenario   { return cloneScenarios(r.scenarios) }
func (r *Rule) Errors() []ErrorCase     { return cloneErrors(r.errors) }
func (r *Rule) Links() []Link           { return cloneLinks(r.links) }
func (r *Rule) Interaction() string     { return r.interaction }
func (r *Rule) IsDeprecated() bool      { return r.status == RuleDeprecated }
func (r *Rule) IsValidated() bool       { return r.status == RuleValidated }

// DependsOn returns the targets of the rule depends_on links.
func (r *Rule) DependsOn() []string {
	var out []string
	for _, l := range r.links {
		if l.Type == LinkDependsOn {
			out = append(out, l.Target)
		}
	}
	return out
}

// UnitIDs returns every invariant, scenario and error identifier of the rule.
func (r *Rule) UnitIDs() []string {
	var out []string
	for _, u := range r.invariants {
		out = append(out, u.ID)
	}
	for _, u := range r.scenarios {
		out = append(out, u.ID)
	}
	for _, u := range r.errors {
		out = append(out, u.ID)
	}
	return out
}

// Validate records a human validation with the current hashes.
func (r *Rule) Validate(semanticHash, glossaryHash string) {
	revChanged := r.validatedHash != semanticHash || r.glossaryHash != glossaryHash
	r.status = RuleValidated
	r.validatedHash = semanticHash
	r.glossaryHash = glossaryHash
	if revChanged {
		r.rev++
	}
}

// Reject reopens the rule for review and removes the validation hashes.
func (r *Rule) Reject() {
	r.status = RuleDraft
	r.validatedHash = ""
	r.glossaryHash = ""
}

// MarkDraft changes the status to draft and keeps every other field.
func (r *Rule) MarkDraft() {
	r.status = RuleDraft
}

// IsFresh reports whether the validated hashes equal currentSemantic and
// currentGlossary. Only validated rules are fresh.
func (r *Rule) IsFresh(currentSemantic, currentGlossary string) bool {
	return r.status == RuleValidated &&
		r.validatedHash == currentSemantic &&
		r.glossaryHash == currentGlossary
}

func cloneStrings(in []string) []string {
	if in == nil {
		return nil
	}
	return append([]string(nil), in...)
}

func cloneInvariants(in []Invariant) []Invariant {
	if in == nil {
		return nil
	}
	out := make([]Invariant, len(in))
	for i, inv := range in {
		inv.Verify = cloneStrings(inv.Verify)
		out[i] = inv
	}
	return out
}

func cloneScenarios(in []Scenario) []Scenario {
	if in == nil {
		return nil
	}
	out := make([]Scenario, len(in))
	for i, s := range in {
		s.Verify = cloneStrings(s.Verify)
		out[i] = s
	}
	return out
}

func cloneErrors(in []ErrorCase) []ErrorCase {
	if in == nil {
		return nil
	}
	out := make([]ErrorCase, len(in))
	for i, e := range in {
		e.Verify = cloneStrings(e.Verify)
		out[i] = e
	}
	return out
}

func cloneLinks(in []Link) []Link {
	if in == nil {
		return nil
	}
	return append([]Link(nil), in...)
}
