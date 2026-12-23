package http

import (
	"io/fs"
	"net/http"

	"github.com/JLugagne/tropis/internal/pkg/httpjson"
)

// @implements(WEB-IN-001#32a4cd2b)
func (s *server) handleIndex(w http.ResponseWriter, r *http.Request) {
	data, err := fs.ReadFile(s.assets, "index.html")
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data) //nolint:gosec // asset content is embedded in the binary and served with a fixed content type
}

func (s *server) handleAsset(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	var contentType string
	switch name {
	case "styles.css":
		contentType = "text/css; charset=utf-8"
	case "app.js", "mermaid.min.js", "purify.min.js":
		contentType = "text/javascript; charset=utf-8"
	case "favicon.svg":
		contentType = "image/svg+xml"
	default:
		httpjson.Error(w, r, http.StatusNotFound, "NOT_FOUND", "asset not found")
		return
	}
	data, err := fs.ReadFile(s.assets, name)
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data) //nolint:gosec // asset content is embedded in the binary and served with a fixed content type
}
