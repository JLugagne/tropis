// Package domain holds the web context's errors, security configuration,
// view models, input types and outbound port declarations.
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
	ErrNotFound             = NewError("NOT_FOUND", "resource not found")
	ErrValidation           = NewError("VALIDATION_FAILED", "validation failed")
	ErrConflict             = NewError("CONFLICT", "conflicting state")
	ErrForbidden            = NewError("FORBIDDEN", "operation not permitted")
	ErrUnauthorized         = NewError("UNAUTHORIZED", "authentication required")
	ErrBadRequest           = NewError("BAD_REQUEST", "bad request")
	ErrUnsupportedMediaType = NewError("UNSUPPORTED_MEDIA_TYPE", "unsupported media type")
)

var (
	ErrRuleNotFound      = Wrap(ErrNotFound, "RULE_NOT_FOUND", "rule does not exist")
	ErrDomainNotFound    = Wrap(ErrNotFound, "DOMAIN_NOT_FOUND", "domain does not exist")
	ErrIngressNotFound   = Wrap(ErrNotFound, "INGRESS_NOT_FOUND", "ingress point does not exist")
	ErrInboxNotFound     = Wrap(ErrNotFound, "INBOX_NOT_FOUND", "inbox item does not exist")
	ErrDecisionNotFound  = Wrap(ErrNotFound, "DECISION_NOT_FOUND", "decision record does not exist")
	ErrCommentNotFound   = Wrap(ErrNotFound, "COMMENT_NOT_FOUND", "comment does not exist")
	ErrFileNotFound      = Wrap(ErrNotFound, "FILE_NOT_FOUND", "file does not exist")
	ErrFileConflict      = Wrap(ErrConflict, "FILE_CONFLICT", "file changed since load")
	ErrFileOutsideRoot   = Wrap(ErrForbidden, "FILE_OUTSIDE_ROOT", "file path is outside the allowed root")
	ErrFileExcluded      = Wrap(ErrForbidden, "FILE_EXCLUDED", "file path is excluded or protected")
	ErrMechanicalField   = Wrap(ErrValidation, "MECHANICAL_FIELD", "mechanical field cannot be edited")
	ErrCheckFailed       = Wrap(ErrValidation, "CHECK_FAILED", "specification check failed")
	ErrInvalidYAML       = Wrap(ErrValidation, "INVALID_YAML", "invalid YAML document")
	ErrInvalidJSON       = Wrap(ErrValidation, "INVALID_JSON", "invalid JSON document")
	ErrMissingPath       = Wrap(ErrBadRequest, "MISSING_PATH", "path query parameter is required")
	ErrETagRequired      = Wrap(ErrBadRequest, "ETAG_REQUIRED", "etag is required")
	ErrEmptyPath         = Wrap(ErrBadRequest, "EMPTY_PATH", "path must not be empty")
	ErrUnsupportedChange = Wrap(ErrValidation, "UNSUPPORTED_CHANGE", "change is not supported")
)

// ValidationError is a validation failure that carries a list of human-readable
// detail messages.
type ValidationError struct {
	Err     *Error
	Details []string
}

// NewValidationError builds a validation error filed under ErrValidation.
func NewValidationError(code, message string, details ...string) *ValidationError {
	if code == "" {
		code = ErrValidation.Code
	}
	if message == "" {
		message = ErrValidation.Message
	}
	return &ValidationError{
		Err:     Wrap(ErrValidation, code, message),
		Details: details,
	}
}

func (v *ValidationError) Error() string { return v.Err.Error() }

// Unwrap exposes the concrete error so errors.Is finds the category and
// errors.As finds the concrete Error.
func (v *ValidationError) Unwrap() error { return v.Err }
