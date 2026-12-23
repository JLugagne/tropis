package yamlrepo

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/pkg/yamlutil"
)

// ---- decode DTOs ----

type ruleYAML struct {
	ID            string          `yaml:"id"`
	Domain        string          `yaml:"domain"`
	Title         string          `yaml:"title"`
	Status        string          `yaml:"status"`
	Rev           int             `yaml:"rev,omitempty"`
	ValidatedHash string          `yaml:"validated_hash,omitempty"`
	GlossaryHash  string          `yaml:"glossary_hash,omitempty"`
	Traceable     *bool           `yaml:"traceable,omitempty"`
	Statement     string          `yaml:"statement"`
	Terms         []string        `yaml:"terms,omitempty"`
	Invariants    []invariantYAML `yaml:"invariants,omitempty"`
	Scenarios     []scenarioYAML  `yaml:"scenarios,omitempty"`
	Errors        []errorYAML     `yaml:"errors,omitempty"`
	Links         []linkYAML      `yaml:"links,omitempty"`
	Interaction   string          `yaml:"interaction,omitempty"`
}

type invariantYAML struct {
	ID     string   `yaml:"id"`
	Text   string   `yaml:"text"`
	Verify []string `yaml:"verify,omitempty"`
}

type scenarioYAML struct {
	ID     string   `yaml:"id"`
	Given  string   `yaml:"given"`
	When   string   `yaml:"when"`
	Then   string   `yaml:"then"`
	Verify []string `yaml:"verify,omitempty"`
}

type errorYAML struct {
	ID       string   `yaml:"id"`
	When     string   `yaml:"when"`
	Response string   `yaml:"response"`
	Verify   []string `yaml:"verify,omitempty"`
}

type linkYAML struct {
	Type   string `yaml:"type"`
	Target string `yaml:"target"`
}

type ingressYAML struct {
	ID            string   `yaml:"id"`
	Kind          string   `yaml:"kind"`
	Operation     string   `yaml:"operation"`
	Actor         string   `yaml:"actor"`
	Rules         []string `yaml:"rules"`
	Authorization []string `yaml:"authorization"`
	Errors        []string `yaml:"errors,omitempty"`
}

type decisionYAML struct {
	ID            string            `yaml:"id"`
	Kind          string            `yaml:"kind"`
	Title         string            `yaml:"title"`
	Status        string            `yaml:"status"`
	Date          string            `yaml:"date,omitempty"`
	Rev           int               `yaml:"rev,omitempty"`
	ValidatedHash string            `yaml:"validated_hash,omitempty"`
	Context       string            `yaml:"context"`
	Decision      string            `yaml:"decision"`
	Consequences  string            `yaml:"consequences"`
	Alternatives  []alternativeYAML `yaml:"alternatives,omitempty"`
	Links         []linkYAML        `yaml:"links,omitempty"`
	Supersedes    string            `yaml:"supersedes,omitempty"`
}

type alternativeYAML struct {
	Option string `yaml:"option"`
	Reason string `yaml:"reason"`
}

type inboxYAML struct {
	ID         string          `yaml:"id"`
	Kind       string          `yaml:"kind"`
	Target     []string        `yaml:"target"`
	Status     string          `yaml:"status"`
	Blocking   bool            `yaml:"blocking"`
	OpenedBy   string          `yaml:"opened_by"`
	AssignedTo string          `yaml:"assigned_to"`
	Severity   string          `yaml:"severity,omitempty"`
	Title      string          `yaml:"title"`
	Evidence   []string        `yaml:"evidence,omitempty"`
	Options    []optionYAML    `yaml:"options,omitempty"`
	Decision   *string         `yaml:"decision,omitempty"`
	Thread     []threadYAML    `yaml:"thread,omitempty"`
	Resolution *resolutionYAML `yaml:"resolution,omitempty"`
}

type optionYAML struct {
	ID          string `yaml:"id"`
	Text        string `yaml:"text"`
	Consequence string `yaml:"consequence,omitempty"`
	Recommended bool   `yaml:"recommended,omitempty"`
}

type threadYAML struct {
	By   string `yaml:"by"`
	At   string `yaml:"at"`
	Text string `yaml:"text"`
}

type resolutionYAML struct {
	Action string `yaml:"action"`
	Ref    string `yaml:"ref,omitempty"`
}

type commentYAML struct {
	ID      string      `yaml:"id"`
	Target  string      `yaml:"target"`
	Author  string      `yaml:"author"`
	At      string      `yaml:"at"`
	Text    string      `yaml:"text"`
	Status  string      `yaml:"status"`
	Replies []replyYAML `yaml:"replies,omitempty"`
}

type replyYAML struct {
	By   string `yaml:"by"`
	At   string `yaml:"at"`
	Text string `yaml:"text"`
}

type domainYAML struct {
	Domain      string   `yaml:"domain"`
	Prefix      string   `yaml:"prefix"`
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	DependsOn   []string `yaml:"depends_on,omitempty"`
}

type glossaryYAML struct {
	Domain string     `yaml:"domain"`
	Terms  []termYAML `yaml:"terms"`
}

type termYAML struct {
	Term       string   `yaml:"term"`
	Definition string   `yaml:"definition"`
	Not        []string `yaml:"not,omitempty"`
}

// ---- decode functions ----

func decodeRule(data []byte) (*domain.Rule, error) {
	var y ruleYAML
	if err := yamlutil.Unmarshal(data, &y); err != nil {
		return nil, err
	}
	id, err := domain.ParseRuleID(y.ID)
	if err != nil {
		return nil, fmt.Errorf("id: %w", err)
	}
	traceable := true
	if y.Traceable != nil {
		traceable = *y.Traceable
	}
	invariants := make([]domain.Invariant, len(y.Invariants))
	for i, inv := range y.Invariants {
		invariants[i] = domain.Invariant{ID: inv.ID, Text: inv.Text, Verify: inv.Verify}
	}
	scenarios := make([]domain.Scenario, len(y.Scenarios))
	for i, sc := range y.Scenarios {
		scenarios[i] = domain.Scenario{ID: sc.ID, Given: sc.Given, When: sc.When, Then: sc.Then, Verify: sc.Verify}
	}
	errors := make([]domain.ErrorCase, len(y.Errors))
	for i, ec := range y.Errors {
		errors[i] = domain.ErrorCase{ID: ec.ID, When: ec.When, Response: ec.Response, Verify: ec.Verify}
	}
	return domain.ReconstituteRule(domain.RuleData{
		ID:            id,
		Domain:        y.Domain,
		Title:         y.Title,
		Status:        domain.RuleStatus(y.Status),
		Rev:           y.Rev,
		ValidatedHash: y.ValidatedHash,
		GlossaryHash:  y.GlossaryHash,
		Traceable:     traceable,
		Statement:     y.Statement,
		Terms:         y.Terms,
		Invariants:    invariants,
		Scenarios:     scenarios,
		Errors:        errors,
		Links:         toLinks(y.Links),
		Interaction:   y.Interaction,
	}), nil
}

func decodeIngress(data []byte) (*domain.Ingress, error) {
	var y ingressYAML
	if err := yamlutil.Unmarshal(data, &y); err != nil {
		return nil, err
	}
	id, err := domain.ParseIngressID(y.ID)
	if err != nil {
		return nil, fmt.Errorf("id: %w", err)
	}
	return domain.ReconstituteIngress(domain.IngressData{
		ID:            id,
		Kind:          y.Kind,
		Operation:     y.Operation,
		Actor:         y.Actor,
		Rules:         y.Rules,
		Authorization: y.Authorization,
		Errors:        y.Errors,
	}), nil
}

func decodeDecision(data []byte) (*domain.Decision, error) {
	var y decisionYAML
	if err := yamlutil.Unmarshal(data, &y); err != nil {
		return nil, err
	}
	id, err := domain.ParseDecisionID(y.ID)
	if err != nil {
		return nil, fmt.Errorf("id: %w", err)
	}
	alts := make([]domain.Alternative, len(y.Alternatives))
	for i, a := range y.Alternatives {
		alts[i] = domain.Alternative{Option: a.Option, Reason: a.Reason}
	}
	return domain.ReconstituteDecision(domain.DecisionData{
		ID:            id,
		Kind:          y.Kind,
		Title:         y.Title,
		Status:        domain.DecisionStatus(y.Status),
		Date:          y.Date,
		Rev:           y.Rev,
		ValidatedHash: y.ValidatedHash,
		Context:       y.Context,
		Decision:      y.Decision,
		Consequences:  y.Consequences,
		Alternatives:  alts,
		Links:         toLinks(y.Links),
		Supersedes:    y.Supersedes,
	}), nil
}

func decodeInboxItem(data []byte) (*domain.InboxItem, error) {
	var y inboxYAML
	if err := yamlutil.Unmarshal(data, &y); err != nil {
		return nil, err
	}
	id, err := domain.ParseInboxID(y.ID)
	if err != nil {
		return nil, fmt.Errorf("id: %w", err)
	}
	thread := make([]domain.ThreadEntry, len(y.Thread))
	for i, t := range y.Thread {
		at, err := ParseTime(t.At)
		if err != nil {
			return nil, fmt.Errorf("thread[%d].at: %w", i, err)
		}
		thread[i] = domain.ThreadEntry{By: t.By, At: at, Text: t.Text}
	}
	options := make([]domain.Option, len(y.Options))
	for i, o := range y.Options {
		options[i] = domain.Option{ID: o.ID, Text: o.Text, Consequence: o.Consequence, Recommended: o.Recommended}
	}
	var res *domain.Resolution
	if y.Resolution != nil {
		res = &domain.Resolution{Action: y.Resolution.Action, Ref: y.Resolution.Ref}
	}
	return domain.ReconstituteInboxItem(domain.InboxData{
		ID:         id,
		Kind:       y.Kind,
		Targets:    y.Target,
		Status:     domain.InboxStatus(y.Status),
		Blocking:   y.Blocking,
		OpenedBy:   y.OpenedBy,
		AssignedTo: y.AssignedTo,
		Severity:   y.Severity,
		Title:      y.Title,
		Evidence:   y.Evidence,
		Options:    options,
		Decision:   y.Decision,
		Thread:     thread,
		Resolution: res,
	}), nil
}

func decodeComment(data []byte) (*domain.Comment, error) {
	var y commentYAML
	if err := yamlutil.Unmarshal(data, &y); err != nil {
		return nil, err
	}
	id, err := domain.ParseCommentID(y.ID)
	if err != nil {
		return nil, fmt.Errorf("id: %w", err)
	}
	at, err := ParseTime(y.At)
	if err != nil {
		return nil, fmt.Errorf("at: %w", err)
	}
	replies := make([]domain.Reply, len(y.Replies))
	for i, r := range y.Replies {
		rat, err := ParseTime(r.At)
		if err != nil {
			return nil, fmt.Errorf("replies[%d].at: %w", i, err)
		}
		replies[i] = domain.Reply{By: r.By, At: rat, Text: r.Text}
	}
	return domain.ReconstituteComment(domain.CommentData{
		ID:      id,
		Target:  y.Target,
		Author:  y.Author,
		At:      at,
		Text:    y.Text,
		Status:  y.Status,
		Replies: replies,
	}), nil
}

func decodeDomain(data []byte) (domain.DomainDef, error) {
	var y domainYAML
	if err := yamlutil.Unmarshal(data, &y); err != nil {
		return domain.DomainDef{}, err
	}
	return domain.DomainDef{
		Domain:      y.Domain,
		Prefix:      y.Prefix,
		Title:       y.Title,
		Description: y.Description,
		DependsOn:   y.DependsOn,
	}, nil
}

func decodeGlossary(data []byte) (domain.Glossary, error) {
	var y glossaryYAML
	if err := yamlutil.Unmarshal(data, &y); err != nil {
		return domain.Glossary{}, err
	}
	terms := make([]domain.Term, len(y.Terms))
	for i, t := range y.Terms {
		terms[i] = domain.Term{Term: t.Term, Definition: t.Definition, Not: t.Not}
	}
	return domain.Glossary{Domain: y.Domain, Terms: terms}, nil
}

// ParseTime parses an RFC 3339 timestamp.
func ParseTime(raw string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

func formatTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func toLinks(in []linkYAML) []domain.Link {
	if len(in) == 0 {
		return nil
	}
	out := make([]domain.Link, len(in))
	for i, l := range in {
		out[i] = domain.Link{Type: l.Type, Target: l.Target}
	}
	return out
}

func fromLinks(in []domain.Link) []linkYAML {
	if len(in) == 0 {
		return nil
	}
	out := make([]linkYAML, len(in))
	for i, l := range in {
		out[i] = linkYAML{Type: l.Type, Target: l.Target}
	}
	return out
}

// ---- encode functions ----

func encodeRule(r *domain.Rule) ([]byte, error) {
	d := r.Data()
	var traceable *bool
	if !d.Traceable {
		b := false
		traceable = &b
	}
	y := ruleYAML{
		ID:            string(d.ID),
		Domain:        d.Domain,
		Title:         d.Title,
		Status:        string(d.Status),
		Rev:           d.Rev,
		ValidatedHash: d.ValidatedHash,
		GlossaryHash:  d.GlossaryHash,
		Traceable:     traceable,
		Statement:     d.Statement,
		Terms:         d.Terms,
		Links:         fromLinks(d.Links),
		Interaction:   d.Interaction,
	}
	for _, inv := range d.Invariants {
		y.Invariants = append(y.Invariants, invariantYAML{ID: inv.ID, Text: inv.Text, Verify: inv.Verify})
	}
	for _, sc := range d.Scenarios {
		y.Scenarios = append(y.Scenarios, scenarioYAML{ID: sc.ID, Given: sc.Given, When: sc.When, Then: sc.Then, Verify: sc.Verify})
	}
	for _, ec := range d.Errors {
		y.Errors = append(y.Errors, errorYAML{ID: ec.ID, When: ec.When, Response: ec.Response, Verify: ec.Verify})
	}
	return yamlutil.Marshal(y)
}

func encodeIngress(i *domain.Ingress) ([]byte, error) {
	d := i.Data()
	return yamlutil.Marshal(ingressYAML{
		ID:            string(d.ID),
		Kind:          d.Kind,
		Operation:     d.Operation,
		Actor:         d.Actor,
		Rules:         d.Rules,
		Authorization: d.Authorization,
		Errors:        d.Errors,
	})
}

func encodeDecision(d *domain.Decision) ([]byte, error) {
	data := d.Data()
	y := decisionYAML{
		ID:            string(data.ID),
		Kind:          data.Kind,
		Title:         data.Title,
		Status:        string(data.Status),
		Date:          data.Date,
		Rev:           data.Rev,
		ValidatedHash: data.ValidatedHash,
		Context:       data.Context,
		Decision:      data.Decision,
		Consequences:  data.Consequences,
		Links:         fromLinks(data.Links),
		Supersedes:    data.Supersedes,
	}
	for _, a := range data.Alternatives {
		y.Alternatives = append(y.Alternatives, alternativeYAML{Option: a.Option, Reason: a.Reason})
	}
	return yamlutil.Marshal(y)
}

func encodeInboxItem(it *domain.InboxItem) ([]byte, error) {
	d := it.Data()
	y := inboxYAML{
		ID:         string(d.ID),
		Kind:       d.Kind,
		Target:     d.Targets,
		Status:     string(d.Status),
		Blocking:   d.Blocking,
		OpenedBy:   d.OpenedBy,
		AssignedTo: d.AssignedTo,
		Severity:   d.Severity,
		Title:      d.Title,
		Evidence:   d.Evidence,
		Decision:   d.Decision,
	}
	for _, o := range d.Options {
		y.Options = append(y.Options, optionYAML{ID: o.ID, Text: o.Text, Consequence: o.Consequence, Recommended: o.Recommended})
	}
	for _, t := range d.Thread {
		y.Thread = append(y.Thread, threadYAML{By: t.By, At: formatTime(t.At), Text: t.Text})
	}
	if d.Resolution != nil {
		y.Resolution = &resolutionYAML{Action: d.Resolution.Action, Ref: d.Resolution.Ref}
	}
	return yamlutil.Marshal(y)
}

func encodeComment(c *domain.Comment) ([]byte, error) {
	d := c.Data()
	y := commentYAML{
		ID:     string(d.ID),
		Target: d.Target,
		Author: d.Author,
		At:     formatTime(d.At),
		Text:   d.Text,
		Status: d.Status,
	}
	for _, r := range d.Replies {
		y.Replies = append(y.Replies, replyYAML{By: r.By, At: formatTime(r.At), Text: r.Text})
	}
	return yamlutil.Marshal(y)
}

func encodeDomain(d domain.DomainDef) ([]byte, error) {
	return yamlutil.Marshal(domainYAML{
		Domain:      d.Domain,
		Prefix:      d.Prefix,
		Title:       d.Title,
		Description: d.Description,
		DependsOn:   d.DependsOn,
	})
}

func encodeGlossary(g domain.Glossary) ([]byte, error) {
	y := glossaryYAML{Domain: g.Domain, Terms: make([]termYAML, 0, len(g.Terms))}
	for _, t := range g.Terms {
		y.Terms = append(y.Terms, termYAML{Term: t.Term, Definition: t.Definition, Not: t.Not})
	}
	return yamlutil.Marshal(y)
}

func classify(relToTropis string) string {
	parts := splitPath(relToTropis)
	switch {
	case len(parts) == 3 && parts[0] == "domains" && parts[2] == "domain.yaml":
		return "domain"
	case len(parts) == 3 && parts[0] == "domains" && parts[2] == "glossary.yaml":
		return "glossary"
	case len(parts) == 4 && parts[0] == "domains" && parts[2] == "rules" && filepath.Ext(parts[3]) == ".yaml":
		return "rule"
	case len(parts) == 4 && parts[0] == "domains" && parts[2] == "ingress" && filepath.Ext(parts[3]) == ".yaml":
		return "ingress"
	case len(parts) == 2 && parts[0] == "decisions" && filepath.Ext(parts[1]) == ".yaml":
		return "decision"
	case len(parts) == 2 && parts[0] == "inbox" && filepath.Ext(parts[1]) == ".yaml":
		return "inbox"
	case len(parts) == 2 && parts[0] == "comments" && filepath.Ext(parts[1]) == ".yaml":
		return "comment"
	default:
		return ""
	}
}

func splitPath(rel string) []string {
	var parts []string
	cur := ""
	for i := 0; i < len(rel); i++ {
		if rel[i] == '/' {
			if cur != "" {
				parts = append(parts, cur)
			}
			cur = ""
			continue
		}
		cur += string(rel[i])
	}
	if cur != "" {
		parts = append(parts, cur)
	}
	return parts
}
