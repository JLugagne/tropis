// Package domain holds the specification model: document entities, value
// objects, pure services, errors and the read models shared by the model
// context.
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
	ErrInvalidID         = Wrap(ErrValidation, "INVALID_ID", "invalid identifier")
	ErrInvalidKind       = Wrap(ErrValidation, "INVALID_KIND", "invalid document kind")
	ErrInvalidStatus     = Wrap(ErrValidation, "INVALID_STATUS", "invalid status transition")
	ErrInvalidAuthor     = Wrap(ErrValidation, "INVALID_AUTHOR", "author must be human or agent")
	ErrEmptyText         = Wrap(ErrValidation, "EMPTY_TEXT", "text must not be empty")
	ErrInvalidReason     = Wrap(ErrValidation, "INVALID_REASON", "reason must not be empty")
	ErrInvalidAction     = Wrap(ErrValidation, "INVALID_ACTION", "resolution action is required or invalid")
	ErrInvalidDecisionID = Wrap(ErrValidation, "INVALID_DECISION_ID", "invalid decision identifier")
	ErrUnknownSchema     = Wrap(ErrValidation, "UNKNOWN_SCHEMA", "unknown schema")
	ErrUnknownDocument   = Wrap(ErrNotFound, "UNKNOWN_DOCUMENT", "document does not exist")
	ErrUnknownDomain     = Wrap(ErrNotFound, "UNKNOWN_DOMAIN", "domain does not exist")
	ErrUnknownTerm       = Wrap(ErrValidation, "UNKNOWN_TERM", "term is not in the domain glossary")
	ErrTermDuplicate     = Wrap(ErrConflict, "DUPLICATE_TERM", "term occurs two times in the glossary")
	ErrDuplicateID       = Wrap(ErrConflict, "DUPLICATE_ID", "duplicate document identifier")
	ErrVersionConflict   = Wrap(ErrConflict, "VERSION_CONFLICT", "document changed since load")
	ErrDocumentExists    = Wrap(ErrConflict, "DOCUMENT_EXISTS", "document already exists")
	ErrClosedItem        = Wrap(ErrConflict, "ITEM_CLOSED", "inbox item is closed")
	ErrCommentResolved   = Wrap(ErrConflict, "COMMENT_RESOLVED", "comment is resolved")
	ErrConfigMissing     = Wrap(ErrValidation, "CONFIG_MISSING", "configuration file is absent or unreadable")
	ErrSchemaMissing     = Wrap(ErrValidation, "SCHEMA_MISSING", "schema file is absent or unreadable")
	ErrCheckFailed       = Wrap(ErrValidation, "CHECK_FAILED", "specification check failed")
)
