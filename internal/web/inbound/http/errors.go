// Package http is the web context's HTTP inbound adapter: it mounts the JSON
// API and serves the embedded single-page UI.
package http

import (
	"errors"
	"net/http"

	"github.com/JLugagne/tropis/internal/pkg/httpjson"
	"github.com/JLugagne/tropis/internal/pkg/logger"
	"github.com/JLugagne/tropis/internal/web/domain"
)

// WriteDomainError maps a domain error family to an HTTP status and a JSON
// error object. Unknown errors become a generic 500 so internals never leak.
func WriteDomainError(w http.ResponseWriter, r *http.Request, err error) {
	if err == nil {
		return
	}
	if errors.Is(err, httpjson.ErrBadRequest) {
		httpjson.Error(w, r, http.StatusBadRequest, "BAD_REQUEST", "malformed request body")
		return
	}
	if verr, ok := errors.AsType[*domain.ValidationError](err); ok {
		code := "VALIDATION_FAILED"
		message := "validation failed"
		if verr.Err != nil {
			if verr.Err.Code != "" {
				code = verr.Err.Code
			}
			if verr.Err.Message != "" {
				message = verr.Err.Message
			}
		}
		httpjson.ErrorDetails(w, r, http.StatusUnprocessableEntity, code, message, verr.Details)
		return
	}
	status := http.StatusInternalServerError
	defaultCode := "INTERNAL_ERROR"
	defaultMessage := "internal server error"
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
		defaultCode = "NOT_FOUND"
		defaultMessage = "resource not found"
	case errors.Is(err, domain.ErrValidation):
		status = http.StatusUnprocessableEntity
		defaultCode = "VALIDATION_FAILED"
		defaultMessage = "validation failed"
	case errors.Is(err, domain.ErrConflict):
		status = http.StatusConflict
		defaultCode = "CONFLICT"
		defaultMessage = "conflicting state"
	case errors.Is(err, domain.ErrUnauthorized):
		status = http.StatusUnauthorized
		defaultCode = "UNAUTHORIZED"
		defaultMessage = "authentication required"
	case errors.Is(err, domain.ErrForbidden):
		status = http.StatusForbidden
		defaultCode = "FORBIDDEN"
		defaultMessage = "operation not permitted"
	case errors.Is(err, domain.ErrBadRequest):
		status = http.StatusBadRequest
		defaultCode = "BAD_REQUEST"
		defaultMessage = "bad request"
	case errors.Is(err, domain.ErrUnsupportedMediaType):
		status = http.StatusUnsupportedMediaType
		defaultCode = "UNSUPPORTED_MEDIA_TYPE"
		defaultMessage = "unsupported media type"
	}
	if status == http.StatusInternalServerError {
		logger.FromContext(r.Context()).Error("web: unexpected error", "error", err)
		httpjson.Error(w, r, status, defaultCode, defaultMessage)
		return
	}
	code, message := defaultCode, defaultMessage
	if derr, ok := errors.AsType[*domain.Error](err); ok {
		if derr.Code != "" {
			code = derr.Code
		}
		if derr.Message != "" {
			message = derr.Message
		}
	}
	httpjson.Error(w, r, status, code, message)
}
