// Package domain holds the traceability context's report models, tag parser,
// value objects and errors.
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
	ErrNotFound   = NewError("NOT_FOUND", "resource not found")
	ErrValidation = NewError("VALIDATION_FAILED", "validation failed")
	ErrConflict   = NewError("CONFLICT", "conflicting state")
	ErrForbidden  = NewError("FORBIDDEN", "operation not permitted")
)

var (
	ErrUnknownTarget   = Wrap(ErrNotFound, "UNKNOWN_TARGET", "target document or unit does not exist")
	ErrFileOutsideRoot = Wrap(ErrValidation, "FILE_OUTSIDE_ROOT", "file path is outside the repository root")
	ErrFileUnreadable  = Wrap(ErrValidation, "FILE_UNREADABLE", "file cannot be read or written")
	ErrMalformedTag    = Wrap(ErrValidation, "MALFORMED_TAG", "verification tag is malformed")
)
