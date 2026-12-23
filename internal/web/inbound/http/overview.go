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

// @implements(WEB-VERIFY-001#9895091c, WEB-IN-008#11c389c9)
func (s *server) handleVerify(w http.ResponseWriter, r *http.Request) {
	report, err := s.app.Verify(r.Context())
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toVerificationReport(report))
}

func (s *server) handleListDomains(w http.ResponseWriter, r *http.Request) {
	domains, err := s.app.ListDomains(r.Context())
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toDomainSummaries(domains))
}

func (s *server) handleGetDomain(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		httpjson.Error(w, r, http.StatusNotFound, "NOT_FOUND", "domain not found")
		return
	}
	detail, err := s.app.GetDomain(r.Context(), name)
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toDomainDetail(detail))
}

func (s *server) handleReport(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	rep, err := s.app.Report(r.Context(), id)
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toMappingReport(rep))
}
