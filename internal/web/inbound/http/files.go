package http

import (
	"net/http"

	"github.com/JLugagne/tropis/internal/pkg/httpjson"
	"github.com/JLugagne/tropis/internal/web/domain"
	v1 "github.com/JLugagne/tropis/pkg/web/http/v1"
)

// @implements(WEB-FILE-001#956065c5)
func (s *server) handleListFiles(w http.ResponseWriter, r *http.Request) {
	entries, err := s.app.ListFiles(r.Context())
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	out := v1.FilesResponse{Files: make([]v1.FileEntry, 0, len(entries))}
	for _, entry := range entries {
		out.Files = append(out.Files, toFileEntry(entry))
	}
	httpjson.Respond(w, r, http.StatusOK, out)
}

func (s *server) handleGetFileContent(w http.ResponseWriter, r *http.Request) {
	relPath := r.URL.Query().Get("path")
	if relPath == "" {
		WriteDomainError(w, r, domain.ErrMissingPath)
		return
	}
	content, err := s.app.ReadFile(r.Context(), relPath)
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toFileContent(content))
}

// @implements(WEB-IN-007#a1bbfa75)
func (s *server) handleSaveFile(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeBody[v1.FileSaveRequest](w, r)
	if !ok {
		return
	}
	result, err := s.app.SaveFile(r.Context(), domain.FileSaveInput{
		Path:    req.Path,
		Content: req.Content,
		ETag:    req.ETag,
	})
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toFileSaveResponse(result))
}
