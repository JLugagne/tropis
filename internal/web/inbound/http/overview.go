package http

import (
	"net/http"

	"github.com/JLugagne/tropis/internal/pkg/httpjson"
)

func (s *server) handleOverview(w http.ResponseWriter, r *http.Request) {
	overview, err := s.app.Overview(r.Context())
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toOverview(overview))
}

func (s *server) handleVerify(w http.ResponseWriter, r *http.Request) {
	report, err := s.app.Verify(r.Context())
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toVerificationReport(report))
}
