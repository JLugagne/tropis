package domain

// TagUsage is one verification tag resolved to a document or verification unit.
type TagUsage struct {
	Kind        string
	File        string
	Line        int
	Status      Status
	Hash        string
	CurrentHash string
}

// UnitMapping is one verification unit and the tags that target it.
type UnitMapping struct {
	ID          string
	Suffix      string
	Kind        string // "invariant", "scenario" or "error"
	Description string
	Verify      []string
	Hash        string
	Tags        []TagUsage
}

// RuleMapping is one rule with the ingress points that apply it, its
// implementation tags and its verification units.
type RuleMapping struct {
	ID        string
	Domain    string
	Title     string
	Status    string
	Rev       int
	Traceable bool
	Hash      string
	Ingresses []string
	Tags      []TagUsage
	Units     []UnitMapping
}

// IngressMapping is one ingress point with the tags that target it.
type IngressMapping struct {
	ID          string
	IngressKind string
	Operation   string
	Actor       string
	Status      string
	Hash        string
	Rules       []string
	Tags        []TagUsage
}

// MappingReport lists every rule and ingress point with its tag locations.
type MappingReport struct {
	Rules     []RuleMapping
	Ingresses []IngressMapping
}
