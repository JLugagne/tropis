// Package domain holds the review context's entities, value objects, pure
// services and errors.
package domain

// Error is a domain error with a stable machine Code and a human Message,
// optionally filed under a category sentinel so adapters can map a whole family
// to one transport status with errors.Is.
type Error struct {
	Code    string
	Message string
	parent  error
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }
func (e *Error) Unwrap() error { return e.parent }

// NewError creates a category sentinel.
func NewError(code, message string) *Error { return &Error{Code: code, Message: message} }

// Wrap creates a concrete error filed under category.
func Wrap(category *Error, code, message string) *Error {
	return &Error{Code: code, Message: message, parent: category}
}

var (
	ErrNotFound     = NewError("NOT_FOUND", "resource not found")
	ErrValidation   = NewError("VALIDATION_FAILED", "validation failed")
	ErrConflict     = NewError("CONFLICT", "conflicting state")
	ErrForbidden    = NewError("FORBIDDEN", "operation not permitted")
	ErrUnauthorized = NewError("UNAUTHORIZED", "authentication required")
)

var (
	ErrInvalidID = Wrap(ErrValidation, "INVALID_ID", "invalid identifier")

	ErrUnknownDocument = Wrap(ErrNotFound, "UNKNOWN_DOCUMENT", "document does not exist")
	ErrUnknownRule     = Wrap(ErrUnknownDocument, "UNKNOWN_RULE", "rule does not exist")
	ErrUnknownDecision = Wrap(ErrUnknownDocument, "UNKNOWN_DECISION", "decision record does not exist")
	ErrUnknownInbox    = Wrap(ErrUnknownDocument, "UNKNOWN_INBOX", "inbox item does not exist")
	ErrUnknownComment  = Wrap(ErrUnknownDocument, "UNKNOWN_COMMENT", "comment does not exist")
	ErrUnknownTarget   = Wrap(ErrUnknownDocument, "UNKNOWN_TARGET", "target does not exist")

	ErrInvalidTransition = Wrap(ErrConflict, "INVALID_TRANSITION", "transition is not allowed")
	ErrRuleDeprecated    = Wrap(ErrInvalidTransition, "RULE_DEPRECATED", "rule is deprecated")
	ErrClosedItem        = Wrap(ErrConflict, "ITEM_CLOSED", "inbox item is closed")
	ErrCommentResolved   = Wrap(ErrClosedItem, "COMMENT_RESOLVED", "comment is resolved")

	ErrReasonRequired   = Wrap(ErrValidation, "REASON_REQUIRED", "reason must not be empty")
	ErrInvalidAction    = Wrap(ErrValidation, "INVALID_ACTION", "resolution action is required or invalid")
	ErrInvalidReference = Wrap(ErrValidation, "INVALID_REFERENCE", "resolution reference is missing or does not exist")
	ErrInvalidAuthor    = Wrap(ErrValidation, "INVALID_AUTHOR", "author must be human or agent")
	ErrEmptyText        = Wrap(ErrValidation, "EMPTY_TEXT", "text must not be empty")
	ErrInvalidKind      = Wrap(ErrValidation, "INVALID_KIND", "invalid kind")
	ErrMissingTitle     = Wrap(ErrValidation, "MISSING_TITLE", "title must not be empty")
	ErrMissingTarget    = Wrap(ErrValidation, "MISSING_TARGET", "targets must not be empty")
	ErrEmptyTarget      = Wrap(ErrValidation, "EMPTY_TARGET", "target must not be empty")
	ErrInvalidSeverity  = Wrap(ErrValidation, "INVALID_SEVERITY", "severity must be critical, high, medium or low")
	ErrInvalidOption    = Wrap(ErrValidation, "INVALID_OPTION", "option requires an identifier and text")
	ErrInvalidEvidence  = Wrap(ErrValidation, "INVALID_EVIDENCE", "evidence must contain non-empty text")
)
