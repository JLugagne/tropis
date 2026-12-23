package domain

import (
	"context"
	"io"
)

// Config is the repository configuration subset needed by the language
// server.
type Config struct {
	Root    string
	Tags    []string
	Exclude []string
}

// Referential is the specification data needed to resolve hover details and
// diagnostics from disk.
type Referential struct {
	Rules     map[string]*Rule
	Ingresses map[string]*Ingress
	Hashes    HashSource
}

// HashSource computes semantic hashes on demand for a loaded referential.
type HashSource interface {
	RuleHash(id string) string
	UnitHash(ruleID, unit string) string
	IngressHash(id string) string
}

// RuleHash returns the current semantic hash of rule id.
func (r *Referential) RuleHash(id string) string {
	if r == nil {
		return ""
	}
	if r.Hashes != nil {
		return r.Hashes.RuleHash(id)
	}
	if rule := r.Rules[id]; rule != nil {
		return rule.Hash
	}
	return ""
}

// UnitHash returns the current hash of unit suffix in rule ruleID.
func (r *Referential) UnitHash(ruleID, unit string) string {
	if r == nil {
		return ""
	}
	if r.Hashes != nil {
		return r.Hashes.UnitHash(ruleID, unit)
	}
	if rule := r.Rules[ruleID]; rule != nil {
		if u := rule.Units[unit]; u != nil {
			return u.Hash
		}
	}
	return ""
}

// IngressHash returns the current semantic hash of ingress id.
func (r *Referential) IngressHash(id string) string {
	if r == nil {
		return ""
	}
	if r.Hashes != nil {
		return r.Hashes.IngressHash(id)
	}
	if ingress := r.Ingresses[id]; ingress != nil {
		return ingress.Hash
	}
	return ""
}

// Rule is the hover and diagnostic view of one rule.
type Rule struct {
	ID        string
	Title     string
	Status    string
	Statement string
	Hash      string
	Units     map[string]*Unit
}

// Unit is one invariant, scenario or error case keyed by its short suffix.
type Unit struct {
	ID       string
	Kind     string
	Hash     string
	Text     string
	Given    string
	When     string
	Then     string
	Response string
}

// Ingress is the hover and diagnostic view of one ingress point.
type Ingress struct {
	ID        string
	Kind      string
	Operation string
	Actor     string
	Rules     []string
	Hash      string
}

// Model loads configuration and referential data from a repository root.
type Model interface {
	ConfigAt(ctx context.Context, repoRoot string) (Config, error)
	LoadAt(ctx context.Context, repoRoot string) (*Referential, error)
}

// TagParser extracts verification tags from one document buffer.
type TagParser interface {
	Parse(text string, kinds []string) []TagOccurrence
}

// FileSystem reads filesystem metadata needed to resolve the tropis root.
type FileSystem interface {
	IsFile(path string) bool
	Getwd() (string, error)
}

// Runner runs one language server session over the given streams.
type Runner interface {
	Serve(ctx context.Context, in io.Reader, out, errw io.Writer) int
}
