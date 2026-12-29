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

	domainByName map[string]int
	ruleByID     map[string]*Rule
	ingressByID  map[string]*Ingress
	decisionByID map[string]*Decision
	inboxByID    map[string]*InboxItem
	commentByID  map[string]*Comment
	indexedLens  [6]int
}

// NewReferential returns an empty referential with initialized maps.
func NewReferential(cfg Config) *Referential {
	return &Referential{
		Config:     cfg,
		Glossaries: map[string]Glossary{},
		Files:      map[string]string{},
	}
}

// Index builds O(1) lookup maps for the current slices so repeated *ByID
// lookups do not scan linearly. Callers that mutate the slices after Index
// should call Index again; stale index lengths fall back to linear scans.
func (r *Referential) Index() {
	r.domainByName = make(map[string]int, len(r.Domains))
	for i := range r.Domains {
		if _, exists := r.domainByName[r.Domains[i].Domain]; !exists {
			r.domainByName[r.Domains[i].Domain] = i
		}
	}
	r.ruleByID = make(map[string]*Rule, len(r.Rules))
	for _, x := range r.Rules {
		id := string(x.ID())
		if _, exists := r.ruleByID[id]; !exists {
			r.ruleByID[id] = x
		}
	}
	r.ingressByID = make(map[string]*Ingress, len(r.Ingresses))
	for _, x := range r.Ingresses {
		id := string(x.ID())
		if _, exists := r.ingressByID[id]; !exists {
			r.ingressByID[id] = x
		}
	}
	r.decisionByID = make(map[string]*Decision, len(r.Decisions))
	for _, x := range r.Decisions {
		id := string(x.ID())
		if _, exists := r.decisionByID[id]; !exists {
			r.decisionByID[id] = x
		}
	}
	r.inboxByID = make(map[string]*InboxItem, len(r.InboxItems))
	for _, x := range r.InboxItems {
		id := string(x.ID())
		if _, exists := r.inboxByID[id]; !exists {
			r.inboxByID[id] = x
		}
	}
	r.commentByID = make(map[string]*Comment, len(r.Comments))
	for _, x := range r.Comments {
		id := string(x.ID())
		if _, exists := r.commentByID[id]; !exists {
			r.commentByID[id] = x
		}
	}
	r.indexedLens = [6]int{
		len(r.Domains),
		len(r.Rules),
		len(r.Ingresses),
		len(r.Decisions),
		len(r.InboxItems),
		len(r.Comments),
	}
}

// RuleByID returns the rule with id or nil.
func (r *Referential) RuleByID(id string) *Rule {
	if r.ruleByID != nil && r.indexedLens[1] == len(r.Rules) {
		return r.ruleByID[id]
	}
	for _, x := range r.Rules {
		if string(x.ID()) == id {
			return x
		}
	}
	return nil
}

// IngressByID returns the ingress point with id or nil.
func (r *Referential) IngressByID(id string) *Ingress {
	if r.ingressByID != nil && r.indexedLens[2] == len(r.Ingresses) {
		return r.ingressByID[id]
	}
	for _, x := range r.Ingresses {
		if string(x.ID()) == id {
			return x
		}
	}
	return nil
}

// DecisionByID returns the decision record with id or nil.
func (r *Referential) DecisionByID(id string) *Decision {
	if r.decisionByID != nil && r.indexedLens[3] == len(r.Decisions) {
		return r.decisionByID[id]
	}
	for _, x := range r.Decisions {
		if string(x.ID()) == id {
			return x
		}
	}
	return nil
}

// InboxByID returns the inbox item with id or nil.
func (r *Referential) InboxByID(id string) *InboxItem {
	if r.inboxByID != nil && r.indexedLens[4] == len(r.InboxItems) {
		return r.inboxByID[id]
	}
	for _, x := range r.InboxItems {
		if string(x.ID()) == id {
			return x
		}
	}
	return nil
}

// CommentByID returns the comment with id or nil.
func (r *Referential) CommentByID(id string) *Comment {
	if r.commentByID != nil && r.indexedLens[5] == len(r.Comments) {
		return r.commentByID[id]
	}
	for _, x := range r.Comments {
		if string(x.ID()) == id {
			return x
		}
	}
	return nil
}

// DomainByName returns the domain definition or nil.
func (r *Referential) DomainByName(name string) *DomainDef {
	if r.domainByName != nil && r.indexedLens[0] == len(r.Domains) {
		if idx, ok := r.domainByName[name]; ok {
			return &r.Domains[idx]
		}
		return nil
	}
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
