package http

import (
	"net/http"

	"github.com/JLugagne/tropis/internal/pkg/httpjson"
	v1 "github.com/JLugagne/tropis/pkg/web/http/v1"
)

func (s *server) handleListRules(w http.ResponseWriter, r *http.Request) {
	rules, err := s.app.ListRules(r.Context())
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	out := make([]v1.RuleSummary, 0, len(rules))
	for _, rule := range rules {
		out = append(out, toRuleSummary(rule))
	}
	httpjson.Respond(w, r, http.StatusOK, out)
}

// @implements(WEB-RULE-001#6580198c)
func (s *server) handleGetRule(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	rule, err := s.app.GetRule(r.Context(), id)
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toRuleDetail(rule))
}

// @implements(WEB-IN-003#a2a312fd)
func (s *server) handleValidateRule(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, ok := decodeOptional[struct{}](w, r); !ok {
		return
	}
	rule, err := s.app.ValidateRule(r.Context(), id)
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toRuleDetail(rule))
}

func (s *server) handleRejectRule(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	req, ok := decodeBody[v1.RejectRequest](w, r)
	if !ok {
		return
	}
	rule, err := s.app.RejectRule(r.Context(), id, req.Reason)
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toRuleDetail(rule))
}

func (s *server) handleListIngresses(w http.ResponseWriter, r *http.Request) {
	ingresses, err := s.app.ListIngresses(r.Context())
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	out := make([]v1.IngressSummary, 0, len(ingresses))
	for _, ingress := range ingresses {
		out = append(out, toIngressSummary(ingress))
	}
	httpjson.Respond(w, r, http.StatusOK, out)
}

func (s *server) handleGetIngress(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	ingress, err := s.app.GetIngress(r.Context(), id)
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toIngressDetail(ingress))
}
