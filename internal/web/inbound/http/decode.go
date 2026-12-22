package http

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/JLugagne/tropis/internal/pkg/httpjson"
)

func decodeBody[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	var req T
	if err := httpjson.Decode(r, &req); err != nil {
		WriteDomainError(w, r, err)
		return req, false
	}
	return req, true
}

// decodeOptional decodes a JSON body when present. An empty body is accepted
// and leaves the zero value unchanged.
func decodeOptional[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	var req T
	if r.Body == nil {
		return req, true
	}
	defer func() { _ = r.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		WriteDomainError(w, r, errors.Join(httpjson.ErrBadRequest, err))
		return req, false
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return req, true
	}
	if err := json.Unmarshal(data, &req); err != nil {
		WriteDomainError(w, r, errors.Join(httpjson.ErrBadRequest, err))
		return req, false
	}
	return req, true
}
