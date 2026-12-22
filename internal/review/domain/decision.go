package domain

// Alternative is one alternative considered by a decision record.
type Alternative struct {
	Option string
	Reason string
}

// Link is a typed reference from a decision record to another document.
type Link struct {
	Type   string
	Target string
}

// DecisionData carries every field of a decision record. CurrentHash is
// derived from the content and is never persisted. It is the value transferred
// between the entity and the model port.
type DecisionData struct {
	ID            string
	Kind          string
	Title         string
	Status        string
	Date          string
	Rev           int
	ValidatedHash string
	Context       string
	Decision      string
	Consequences  string
	Alternatives  []Alternative
	Links         []Link
	Supersedes    string
	CurrentHash   string
}

// Decision is an Architecture or Technical Decision Record.
type Decision struct {
	id            string
	kind          string
	title         string
	status        string
	date          string
	rev           int
	validatedHash string
	context       string
	decision      string
	consequences  string
	alternatives  []Alternative
	links         []Link
	supersedes    string
	currentHash   string
}

// ReconstituteDecision rebuilds a decision record from trusted storage without
// validation.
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
		links:         append([]Link(nil), d.Links...),
		supersedes:    d.Supersedes,
		currentHash:   d.CurrentHash,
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
		Alternatives:  d.Alternatives(),
		Links:         d.Links(),
		Supersedes:    d.supersedes,
		CurrentHash:   d.currentHash,
	}
}

func (d *Decision) ID() string                  { return d.id }
func (d *Decision) Kind() string                { return d.kind }
func (d *Decision) Title() string               { return d.title }
func (d *Decision) Status() string              { return d.status }
func (d *Decision) Date() string                { return d.date }
func (d *Decision) Rev() int                    { return d.rev }
func (d *Decision) ValidatedHash() string       { return d.validatedHash }
func (d *Decision) Context() string             { return d.context }
func (d *Decision) Decision() string            { return d.decision }
func (d *Decision) Consequences() string        { return d.consequences }
func (d *Decision) Alternatives() []Alternative { return append([]Alternative(nil), d.alternatives...) }
func (d *Decision) Links() []Link               { return append([]Link(nil), d.links...) }
func (d *Decision) Supersedes() string          { return d.supersedes }
func (d *Decision) CurrentHash() string         { return d.currentHash }

// IsClosed reports whether the decision record needs no review.
func (d *Decision) IsClosed() bool {
	return d.status == DecisionStatusAccepted ||
		d.status == DecisionStatusRejected ||
		d.status == DecisionStatusSuperseded
}

// IsFresh reports whether an accepted record matches the current semantic
// hash.
func (d *Decision) IsFresh() bool {
	return d.status == DecisionStatusAccepted && d.validatedHash == d.currentHash
}

// Accept records a human acceptance of the decision record.
func (d *Decision) Accept(semanticHash string) {
	revChanged := d.validatedHash != semanticHash
	d.status = DecisionStatusAccepted
	d.validatedHash = semanticHash
	if revChanged {
		d.rev++
	}
}

// Reject sets the status to rejected and removes validated_hash.
func (d *Decision) Reject() {
	d.status = DecisionStatusRejected
	d.validatedHash = ""
}

// Supersede marks an older decision record as superseded.
func (d *Decision) Supersede() {
	d.status = DecisionStatusSuperseded
}

// MarkProposed returns the record to proposed and keeps the hashes.
func (d *Decision) MarkProposed() {
	d.status = DecisionStatusProposed
}
