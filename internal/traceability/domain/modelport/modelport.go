// Package modelport declares the port from the traceability context to the
// model context. The model bridge implements it.
package modelport

import "context"

// Config holds the repository configuration needed by traceability.
type Config struct {
	Root               string
	Tags               []string
	Verify             []string
	VerifyMode         string
	RuleImplementation bool
	ScanExclude        []string
}

// UnitView is one invariant, scenario or error case with its current hash.
type UnitView struct {
	ID          string
	Suffix      string
	Kind        string // "invariant", "scenario" or "error"
	Description string
	Verify      []string
	Hash        string
}

// RuleView is one rule with its current hash, status and units.
type RuleView struct {
	ID        string
	Kind      string // "rule"
	Domain    string
	Title     string
	Status    string // "draft", "extracted", "validated" or "deprecated"
	Rev       int
	Traceable bool
	Hash      string
	Units     []UnitView
}

// IngressView is one ingress point with its current hash and rules.
type IngressView struct {
	ID          string
	Kind        string // "ingress"
	IngressKind string // "http", "event", "cli" or "webhook"
	Operation   string
	Actor       string
	Status      string // "validated"
	Hash        string
	Rules       []string
}

// Snapshot is the model view needed by verification and acknowledgment.
type Snapshot struct {
	Config    Config
	Rules     []RuleView
	Ingresses []IngressView
}

// Model provides an immutable snapshot of the referential and its hashes.
type Model interface {
	Snapshot(ctx context.Context) (*Snapshot, error)
}
