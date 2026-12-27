// Package domain holds the CLI context's view types, errors and use-case
// value objects. It imports no other context.
package domain

// Error is a domain error with a stable machine Code and a human Message,
// optionally filed under a category sentinel.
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
	ErrUsage        = NewError("USAGE", "bad usage")
)

var (
	ErrUnknownDocument = Wrap(ErrNotFound, "UNKNOWN_DOCUMENT", "document does not exist")
	ErrUsageError      = Wrap(ErrUsage, "USAGE", "bad usage")
	ErrMissingFlag     = Wrap(ErrUsage, "MISSING_FLAG", "a required flag is missing")
	ErrInvalidFormat   = Wrap(ErrUsage, "INVALID_FORMAT", "unsupported output format")
	ErrUpgradeFailed   = NewError("UPGRADE_FAILED", "upgrade failed")
	ErrChecksumFailed  = Wrap(ErrUpgradeFailed, "CHECKSUM_MISMATCH", "release archive checksum verification failed")
	ErrReleaseNotFound = Wrap(ErrNotFound, "RELEASE_NOT_FOUND", "release or asset not found")
	ErrInsecureURL     = Wrap(ErrForbidden, "INSECURE_URL", "only HTTPS release URLs are allowed")
)
