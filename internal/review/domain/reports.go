package domain

// CheckError is one error finding returned by a referential check.
type CheckError struct {
	Code    string
	File    string
	Field   string
	Message string
}

// ReadyReason is one unmet condition of the ready command.
type ReadyReason struct {
	Code     string
	Message  string
	Document string
	InboxID  string
	Targets  []string
}

// ReadyReport is the result of the ready use case.
type ReadyReport struct {
	Ready   bool
	Scope   string
	Rules   []string
	Reasons []ReadyReason
}

// StaleDocument describes a stale validated rule or accepted decision record.
type StaleDocument struct {
	ID                  string
	Kind                string
	Status              string
	Reason              string
	SemanticHash        string
	ValidatedHash       string
	GlossaryHash        string
	CurrentGlossaryHash string
	Path                string
}

// SyncReport is the result of the sync and sync check use cases. SyncCheck
// leaves Reopened and CreatedInbox empty. Sync lists in Stale every stale
// document that it checked.
type SyncReport struct {
	Stale        []StaleDocument
	Reopened     []StaleDocument
	CreatedInbox []string
}
