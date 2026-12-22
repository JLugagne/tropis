package domain

// Referential is a loaded snapshot of the specification repository.
type Referential struct {
	Config     Config
	Domains    []DomainDef
	Glossaries map[string]Glossary
	Rules      []*Rule
	Ingresses  []*Ingress
	Decisions  []*Decision
	InboxItems []*InboxItem
	Comments   []*Comment
	Files      map[string]string // document identifier -> repository-relative path
}

// NewReferential returns an empty referential with initialized maps.
func NewReferential(cfg Config) *Referential {
	return &Referential{
		Config:     cfg,
		Glossaries: map[string]Glossary{},
		Files:      map[string]string{},
	}
}

// RuleByID returns the rule with id or nil.
func (r *Referential) RuleByID(id string) *Rule {
	for _, x := range r.Rules {
		if string(x.ID()) == id {
			return x
		}
	}
	return nil
}

// IngressByID returns the ingress point with id or nil.
func (r *Referential) IngressByID(id string) *Ingress {
	for _, x := range r.Ingresses {
		if string(x.ID()) == id {
			return x
		}
	}
	return nil
}

// DecisionByID returns the decision record with id or nil.
func (r *Referential) DecisionByID(id string) *Decision {
	for _, x := range r.Decisions {
		if string(x.ID()) == id {
			return x
		}
	}
	return nil
}

// InboxByID returns the inbox item with id or nil.
func (r *Referential) InboxByID(id string) *InboxItem {
	for _, x := range r.InboxItems {
		if string(x.ID()) == id {
			return x
		}
	}
	return nil
}

// CommentByID returns the comment with id or nil.
func (r *Referential) CommentByID(id string) *Comment {
	for _, x := range r.Comments {
		if string(x.ID()) == id {
			return x
		}
	}
	return nil
}

// DomainByName returns the domain definition or nil.
func (r *Referential) DomainByName(name string) *DomainDef {
	for i := range r.Domains {
		if r.Domains[i].Domain == name {
			return &r.Domains[i]
		}
	}
	return nil
}

// GlossaryFor returns the glossary of a domain.
func (r *Referential) GlossaryFor(domainName string) Glossary {
	if g, ok := r.Glossaries[domainName]; ok {
		return g
	}
	return Glossary{Domain: domainName}
}

// HasDocument reports whether id names a rule, ingress point, decision or
// inbox item.
func (r *Referential) HasDocument(id string) bool {
	if r.RuleByID(id) != nil || r.IngressByID(id) != nil || r.DecisionByID(id) != nil {
		return true
	}
	return false
}

// DocumentKind returns the kind of a document identifier or an empty string.
func (r *Referential) DocumentKind(id string) string {
	switch {
	case r.RuleByID(id) != nil:
		return "rule"
	case r.IngressByID(id) != nil:
		return "ingress"
	case r.DecisionByID(id) != nil:
		return "decision"
	case r.InboxByID(id) != nil:
		return "inbox"
	case r.CommentByID(id) != nil:
		return "comment"
	default:
		return ""
	}
}
