package domain

// Author values.
const (
	AuthorHuman = "human"
	AuthorAgent = "agent"
)

// ValidAuthor reports whether raw is human or agent.
func ValidAuthor(raw string) bool { return raw == AuthorHuman || raw == AuthorAgent }

// Rule status values.
const (
	RuleStatusDraft      = "draft"
	RuleStatusExtracted  = "extracted"
	RuleStatusValidated  = "validated"
	RuleStatusDeprecated = "deprecated"
)

// Decision status values.
const (
	DecisionStatusDraft      = "draft"
	DecisionStatusProposed   = "proposed"
	DecisionStatusAccepted   = "accepted"
	DecisionStatusRejected   = "rejected"
	DecisionStatusSuperseded = "superseded"
)

// Inbox status values.
const (
	InboxStatusOpen     = "open"
	InboxStatusAnswered = "answered"
	InboxStatusResolved = "resolved"
	InboxStatusWontfix  = "wontfix"
)

// Inbox kind values.
const (
	InboxKindQuestion      = "question"
	InboxKindMissingRule   = "missing_rule"
	InboxKindContradiction = "contradiction"
	InboxKindChangeRequest = "change_request"
	InboxKindSuspectLink   = "suspect_link"
)

// Resolution action values.
const (
	ResolutionActionRuleUpdated = "rule_updated"
	ResolutionActionADRUpdated  = "adr_updated"
	ResolutionActionNewRule     = "new_rule"
	ResolutionActionNone        = "none"
)

// Comment status values.
const (
	CommentStatusOpen     = "open"
	CommentStatusResolved = "resolved"
)

var inboxKinds = map[string]bool{
	InboxKindQuestion:      true,
	InboxKindMissingRule:   true,
	InboxKindContradiction: true,
	InboxKindChangeRequest: true,
	InboxKindSuspectLink:   true,
}

var severities = map[string]bool{
	"critical": true,
	"high":     true,
	"medium":   true,
	"low":      true,
}

var resolutionActions = map[string]bool{
	ResolutionActionRuleUpdated: true,
	ResolutionActionADRUpdated:  true,
	ResolutionActionNewRule:     true,
	ResolutionActionNone:        true,
}

// ValidInboxKind reports whether raw is one of the allowed inbox kinds.
func ValidInboxKind(raw string) bool { return inboxKinds[raw] }

// ValidSeverity reports whether raw is one of the allowed severity values.
func ValidSeverity(raw string) bool { return severities[raw] }

// ValidResolutionAction reports whether raw is one of the allowed resolution
// actions.
func ValidResolutionAction(raw string) bool { return resolutionActions[raw] }
