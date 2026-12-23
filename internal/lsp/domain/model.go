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
