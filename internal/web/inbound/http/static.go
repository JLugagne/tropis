package http

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"strings"

	"github.com/JLugagne/tropis/internal/pkg/httpjson"
)

type cachedAsset struct {
	data []byte
	etag string
}

func (s *server) loadAsset(name string) (cachedAsset, error) {
	if v, ok := s.assetCache.Load(name); ok {
		return v.(cachedAsset), nil
	}
	data, err := fs.ReadFile(s.assets, name)
	if err != nil {
		return cachedAsset{}, err
	}
	sum := sha256.Sum256(data)
	entry := cachedAsset{
		data: data,
		etag: `"` + hex.EncodeToString(sum[:8]) + `"`,
	}
	actual, _ := s.assetCache.LoadOrStore(name, entry)
	return actual.(cachedAsset), nil
}

// @implements(WEB-IN-001#32a4cd2b)
func (s *server) handleIndex(w http.ResponseWriter, r *http.Request) {
	entry, err := s.loadAsset("index.html")
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(entry.data) //nolint:gosec // asset content is embedded in the binary and served with a fixed content type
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
	entry, err := s.loadAsset(name)
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("ETag", entry.etag)
	w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
	if etagMatches(r.Header.Get("If-None-Match"), entry.etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(entry.data) //nolint:gosec // asset content is embedded in the binary and served with a fixed content type
}

func etagMatches(header, etag string) bool {
	if header == "" {
		return false
	}
	for part := range strings.SplitSeq(header, ",") {
		p := strings.TrimSpace(part)
		p = strings.TrimPrefix(p, "W/")
		if p == "*" || p == etag {
			return true
		}
	}
	return false
}
