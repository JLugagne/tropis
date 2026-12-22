// Package httpjson provides compact JSON responses, error objects and request
// decoding for HTTP adapters.
package httpjson

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// ErrBadRequest marks a malformed request body or parameter.
var ErrBadRequest = errors.New("bad request")

// ErrorBody is the payload of every JSON error response.
type ErrorBody struct {
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Details []string `json:"details,omitempty"`
}

// ErrorResponse wraps ErrorBody under the "error" key.
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

// Respond writes body as compact JSON with the status code.
func Respond(w http.ResponseWriter, r *http.Request, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if body == nil {
		return
	}
	data, err := json.Marshal(body)
	if err != nil {
		http.Error(w, `{"error":{"code":"INTERNAL_ERROR","message":"encode response"}}`, http.StatusInternalServerError)
		return
	}
	_, _ = w.Write(data)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte("\n"))
	}
}

// Error writes a JSON error object.
func Error(w http.ResponseWriter, r *http.Request, status int, code, msg string) {
	Respond(w, r, status, ErrorResponse{Error: ErrorBody{Code: code, Message: msg}})
}

// ErrorDetails writes a JSON error object with detail messages.
func ErrorDetails(w http.ResponseWriter, r *http.Request, status int, code, msg string, details []string) {
	Respond(w, r, status, ErrorResponse{Error: ErrorBody{Code: code, Message: msg, Details: details}})
}

// Decode decodes a JSON request body into dst. It returns ErrBadRequest for
// invalid JSON or an empty body.
func Decode(r *http.Request, dst any) error {
	if r.Body == nil {
		return ErrBadRequest
	}
	defer func() { _ = r.Body.Close() }()
	dec := json.NewDecoder(io.LimitReader(r.Body, 8<<20))
	if err := dec.Decode(dst); err != nil {
		return errors.Join(ErrBadRequest, err)
	}
	return nil
}
