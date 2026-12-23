package domain

// Link is a typed reference from one document to another.
type Link struct {
	Type   string
	Target string
}

const (
	LinkDependsOn   = "depends_on"
	LinkRelatesTo   = "relates_to"
	LinkRefines     = "refines"
	LinkSupersedes  = "supersedes"
	LinkContradicts = "contradicts"
	LinkImplements  = "implements"
)

// Invariant is a property that must always hold for a rule.
type Invariant struct {
	ID     string
	Text   string
	Verify []string
}

// Scenario is a given-when-then behavior of a rule.
type Scenario struct {
	ID     string
	Given  string
	When   string
	Then   string
	Verify []string
}

// ErrorCase is a failure condition and the response that the system gives.
type ErrorCase struct {
	ID       string
	When     string
	Response string
	Verify   []string
}

// Term is one glossary entry.
type Term struct {
	Term       string
	Definition string
	Not        []string
}

// DomainDef is a bounded context declaration.
type DomainDef struct {
	Domain      string
	Prefix      string
	Title       string
	Description string
	DependsOn   []string
}

// Glossary holds the terms of one domain.
type Glossary struct {
	Domain string
	Terms  []Term
}

// Alternative is one alternative considered by a decision record.
type Alternative struct {
	Option string
	Reason string
}

// Author values.
const (
	AuthorHuman = "human"
	AuthorAgent = "agent"
)

// ValidAuthor reports whether raw is human or agent.
func ValidAuthor(raw string) bool { return raw == AuthorHuman || raw == AuthorAgent }
