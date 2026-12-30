package domain

// Finding is one problem found by the specification check.
type Finding struct {
	File    string
	Field   string
	Code    string
	Message string
}

// CheckReport is the result of the specification check.
type CheckReport struct {
	OK       bool
	Findings []Finding
	Warnings []Finding
}

// HashView is the output of the hash use case.
type HashView struct {
	ID           string
	Kind         string
	Hash         string
	GlossaryHash string // rules only
	Units        map[string]string
}

// TermDefinition is a glossary term with its definition and exclusions.
type TermDefinition struct {
	Term       string
	Definition string
	Not        []string
}

// Description is the resolved view of a document.
type Description struct {
	Kind         string
	ID           string
	File         string
	Rule         *Rule
	Ingress      *Ingress
	Decision     *Decision
	Inbox        *InboxItem
	Domain       *DomainDef
	Terms        []TermDefinition
	SemanticHash string
	GlossaryHash string
	UnitHashes   map[string]string
	Fresh        bool
}

// ListItem is one document entry of the list use case.
type ListItem struct {
	ID     string
	Kind   string
	Title  string
	Status string
	Domain string
	File   string
}

// GlossaryView is one domain glossary with its domain metadata.
type GlossaryView struct {
	Domain       string
	Title        string
	Description  string
	File         string
	GlossaryFile string
	Terms        []TermDefinition
}

// CreatedDocument describes a document created by the new use cases.
type CreatedDocument struct {
	ID   string
	Path string
}

// NewRuleInput holds the arguments of the new rule use case.
type NewRuleInput struct {
	Domain string
	Area   string
	Title  string
	Status RuleStatus
}

// NewIngressInput holds the arguments of the new ingress use case.
type NewIngressInput struct {
	Domain    string
	Kind      string
	Operation string
	Actor     string
	Title     string
}

// NewDecisionInput holds the arguments of the new decision use case.
type NewDecisionInput struct {
	Kind  string
	Title string
}

// RawDocument is one file read from the tropis root with its inferred kind.
type RawDocument struct {
	Kind string
	Path string // repository-relative slash path
	Data []byte
}
