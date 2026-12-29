package domain

import (
	"sync/atomic"
	"time"
)

// DecisionStatus is the review state of a decision record.
type DecisionStatus string

const (
	DecisionDraft      DecisionStatus = "draft"
	DecisionProposed   DecisionStatus = "proposed"
	DecisionAccepted   DecisionStatus = "accepted"
	DecisionRejected   DecisionStatus = "rejected"
	DecisionSuperseded DecisionStatus = "superseded"
)

// DecisionData carries every field of a decision record.
type DecisionData struct {
	ID            DecisionID
	Kind          string
	Title         string
	Status        DecisionStatus
	Date          string
	Rev           int
	ValidatedHash string
	Context       string
	Decision      string
	Consequences  string
	Alternatives  []Alternative
	Links         []Link
	Supersedes    string
}

// Decision is an Architecture or Technical Decision Record.
type Decision struct {
	id            DecisionID
	kind          string
	title         string
	status        DecisionStatus
	date          string
	rev           int
	validatedHash string
	context       string
	decision      string
	consequences  string
	alternatives  []Alternative
	links         []Link
	supersedes    string

	hashCache atomic.Pointer[string]
}

var decisionKinds = map[string]string{"adr": "ADR", "tdr": "TDR"}

// NewDecision creates a proposed decision record with rev 1.
func NewDecision(id DecisionID, kind, title, date string, now time.Time) (*Decision, error) {
	prefix, ok := decisionKinds[kind]
	if !ok {
		return nil, Wrap(ErrInvalidKind, "INVALID_DECISION_KIND", "decision kind must be adr or tdr")
	}
	parsed, err := ParseDecisionID(string(id))
	if err != nil {
		return nil, err
	}
	if string(parsed)[:3] != prefix {
		return nil, Wrap(ErrInvalidDecisionID, "INVALID_DECISION_ID", "decision identifier prefix does not match kind "+kind)
	}
	if title == "" {
		return nil, Wrap(ErrValidation, "INVALID_DECISION", "title must not be empty")
	}
	if date == "" {
		date = now.UTC().Format("2006-01-02")
	}
	return &Decision{
		id:           parsed,
		kind:         kind,
		title:        title,
		status:       DecisionProposed,
		date:         date,
		rev:          1,
		context:      "To be written.",
		decision:     "To be written.",
		consequences: "To be written.",
	}, nil
}

// ReconstituteDecision rebuilds a decision record from storage.
func ReconstituteDecision(d DecisionData) *Decision {
	return &Decision{
		id:            d.ID,
		kind:          d.Kind,
		title:         d.Title,
		status:        d.Status,
		date:          d.Date,
		rev:           d.Rev,
		validatedHash: d.ValidatedHash,
		context:       d.Context,
		decision:      d.Decision,
		consequences:  d.Consequences,
		alternatives:  append([]Alternative(nil), d.Alternatives...),
		links:         cloneLinks(d.Links),
		supersedes:    d.Supersedes,
	}
}

// Data returns a copy of every field of the decision record.
func (d *Decision) Data() DecisionData {
	return DecisionData{
		ID:            d.id,
		Kind:          d.kind,
		Title:         d.title,
		Status:        d.status,
		Date:          d.date,
		Rev:           d.rev,
		ValidatedHash: d.validatedHash,
		Context:       d.context,
		Decision:      d.decision,
		Consequences:  d.consequences,
		Alternatives:  append([]Alternative(nil), d.alternatives...),
		Links:         cloneLinks(d.links),
		Supersedes:    d.supersedes,
	}
}

func (d *Decision) ID() DecisionID              { return d.id }
func (d *Decision) Kind() string                { return d.kind }
func (d *Decision) Title() string               { return d.title }
func (d *Decision) Status() DecisionStatus      { return d.status }
func (d *Decision) Date() string                { return d.date }
func (d *Decision) Rev() int                    { return d.rev }
func (d *Decision) ValidatedHash() string       { return d.validatedHash }
func (d *Decision) Context() string             { return d.context }
func (d *Decision) DecisionText() string        { return d.decision }
func (d *Decision) Consequences() string        { return d.consequences }
func (d *Decision) Alternatives() []Alternative { return append([]Alternative(nil), d.alternatives...) }
func (d *Decision) Links() []Link               { return cloneLinks(d.links) }
func (d *Decision) Supersedes() string          { return d.supersedes }

// SetFields replaces editable content fields.
func (d *Decision) SetFields(title, context, decision, consequences string, alternatives []Alternative, links []Link, supersedes string) {
	d.title = title
	d.context = context
	d.decision = decision
	d.consequences = consequences
	d.alternatives = append([]Alternative(nil), alternatives...)
	d.links = cloneLinks(links)
	d.supersedes = supersedes
	d.hashCache.Store(nil)
}

// Accept records a human acceptance of the decision record.
func (d *Decision) Accept(semanticHash string) {
	revChanged := d.validatedHash != semanticHash
	d.status = DecisionAccepted
	d.validatedHash = semanticHash
	if revChanged {
		d.rev++
	}
}

// Reject sets the status to rejected and removes validated_hash.
func (d *Decision) Reject() {
	d.status = DecisionRejected
	d.validatedHash = ""
}

// MarkProposed returns the record to proposed and keeps the hashes.
func (d *Decision) MarkProposed() {
	d.status = DecisionProposed
}

// Supersede marks an older decision record as superseded.
func (d *Decision) Supersede() {
	d.status = DecisionSuperseded
}

// IsFresh reports whether an accepted record matches the current hash.
func (d *Decision) IsFresh(currentSemantic string) bool {
	return d.status == DecisionAccepted && d.validatedHash == currentSemantic
}

// IsClosed reports whether the decision record needs no review.
func (d *Decision) IsClosed() bool {
	return d.status == DecisionAccepted || d.status == DecisionRejected || d.status == DecisionSuperseded
}
