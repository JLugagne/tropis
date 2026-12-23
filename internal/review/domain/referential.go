package domain

import "sort"

// Referential is the review context's loaded view of the specification
// repository. Paths maps each document identifier to its repository-relative
// path.
type Referential struct {
	Rules      []*RuleState
	Decisions  []*Decision
	InboxItems []*InboxItem
	Comments   []*Comment
	Ingresses  []string
	Paths      map[string]string
}

// RuleByID returns the rule with id or nil.
func (r *Referential) RuleByID(id string) *RuleState {
	for _, rule := range r.Rules {
		if rule.ID == id {
			return rule
		}
	}
	return nil
}

// DecisionByID returns the decision record with id or nil.
func (r *Referential) DecisionByID(id string) *Decision {
	for _, decision := range r.Decisions {
		if decision.ID() == id {
			return decision
		}
	}
	return nil
}

// InboxByID returns the inbox item with id or nil.
func (r *Referential) InboxByID(id string) *InboxItem {
	for _, item := range r.InboxItems {
		if item.ID() == id {
			return item
		}
	}
	return nil
}

// CommentByID returns the comment with id or nil.
func (r *Referential) CommentByID(id string) *Comment {
	for _, comment := range r.Comments {
		if comment.ID() == id {
			return comment
		}
	}
	return nil
}

// HasIngress reports whether id names an ingress point.
func (r *Referential) HasIngress(id string) bool {
	for _, ingress := range r.Ingresses {
		if ingress == id {
			return true
		}
	}
	return false
}

// DocumentExists reports whether id names a rule, ingress point, decision
// record, inbox item or comment.
func (r *Referential) DocumentExists(id string) bool {
	return r.RuleByID(id) != nil ||
		r.HasIngress(id) ||
		r.DecisionByID(id) != nil ||
		r.InboxByID(id) != nil ||
		r.CommentByID(id) != nil
}

// DocumentKind returns the kind of a document identifier or an empty string.
func (r *Referential) DocumentKind(id string) string {
	switch {
	case r.RuleByID(id) != nil:
		return "rule"
	case r.HasIngress(id):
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

// Path returns the repository-relative path of id or an empty string.
func (r *Referential) Path(id string) string { return r.Paths[id] }

// DependsOnClosure returns the named rule and every rule that it reaches
// through depends_on links, sorted. Cycles terminate.
func (r *Referential) DependsOnClosure(start string) []string {
	if r.RuleByID(start) == nil {
		return nil
	}
	visited := map[string]bool{start: true}
	stack := []string{start}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		rule := r.RuleByID(cur)
		if rule == nil {
			continue
		}
		for _, target := range rule.DependsOn {
			if visited[target] {
				continue
			}
			if r.RuleByID(target) == nil && (r.DecisionByID(target) != nil || r.HasIngress(target)) {
				continue
			}
			visited[target] = true
			stack = append(stack, target)
		}
	}
	out := make([]string, 0, len(visited))
	for id := range visited {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}
