package http

import (
	"net/http"

	"github.com/JLugagne/tropis/internal/pkg/httpjson"
	v1 "github.com/JLugagne/tropis/pkg/web/http/v1"
)

// @implements(WEB-ADR-001#84aede7e)
func (s *server) handleListDecisions(w http.ResponseWriter, r *http.Request) {
	decisions, err := s.app.ListDecisions(r.Context())
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	out := make([]v1.DecisionSummary, 0, len(decisions))
	for _, decision := range decisions {
		out = append(out, toDecisionSummary(decision))
	}
	httpjson.Respond(w, r, http.StatusOK, out)
}

// @implements(WEB-IN-005#140a708c)
func (s *server) handleCreateDecision(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeBody[v1.DecisionCreateRequest](w, r)
	if !ok {
		return
	}
	decision, err := s.app.CreateDecision(r.Context(), req.Kind, req.Title)
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusCreated, toDecision(decision))
}

func (s *server) handleGetDecision(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	decision, err := s.app.GetDecision(r.Context(), id)
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toDecision(decision))
}

func (s *server) handleAcceptDecision(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, ok := decodeOptional[struct{}](w, r); !ok {
		return
	}
	decision, err := s.app.AcceptDecision(r.Context(), id)
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toDecision(decision))
}

func (s *server) handleRejectDecision(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	req, ok := decodeBody[v1.RejectRequest](w, r)
	if !ok {
		return
	}
	decision, err := s.app.RejectDecision(r.Context(), id, req.Reason)
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toDecision(decision))
}
