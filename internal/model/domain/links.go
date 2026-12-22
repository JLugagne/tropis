package domain

import "sort"

// PathStep is one node and the link type that reaches it.
type PathStep struct {
	ID   string
	Type string
}

// LinkGraph maps a document identifier to its outgoing links.
type LinkGraph map[string][]Link

// BuildLinkGraph builds a graph from the rules of the referential.
// @implements(MDL-LINK-001#625278c9)
func BuildLinkGraph(r *Referential) LinkGraph {
	g := LinkGraph{}
	for _, rule := range r.Rules {
		g[string(rule.ID())] = rule.Links()
	}
	for _, dec := range r.Decisions {
		g[string(dec.ID())] = dec.Links()
	}
	return g
}

// WalkLinks returns each reachable document with the link path from start.
// Cycles terminate because each node is visited once.
func WalkLinks(g LinkGraph, start string) []PathStep {
	visited := map[string]bool{start: true}
	queue := []string{start}
	var out []PathStep
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, link := range g[cur] {
			if visited[link.Target] {
				continue
			}
			visited[link.Target] = true
			out = append(out, PathStep{ID: link.Target, Type: link.Type})
			queue = append(queue, link.Target)
		}
	}
	return out
}

// DependsOnClosure returns the named rule and every rule that it reaches
// through depends_on links, sorted. Cycles terminate.
func DependsOnClosure(r *Referential, start string) []string {
	startRule := r.RuleByID(start)
	if startRule == nil {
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
		for _, target := range rule.DependsOn() {
			if visited[target] {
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

// TransitiveDependents returns the documents that depend on target through
// depends_on links, directly or transitively, sorted and cycle-safe.
func TransitiveDependents(r *Referential, target string) []string {
	visited := map[string]bool{}
	stack := []string{target}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, rule := range r.Rules {
			id := string(rule.ID())
			if visited[id] {
				continue
			}
			for _, dep := range rule.DependsOn() {
				if dep == cur {
					visited[id] = true
					stack = append(stack, id)
					break
				}
			}
		}
	}
	out := make([]string, 0, len(visited))
	for id := range visited {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}
