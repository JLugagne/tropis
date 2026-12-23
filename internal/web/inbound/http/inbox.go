package http

import (
	"net/http"
	"strconv"

	"github.com/JLugagne/tropis/internal/pkg/httpjson"
	"github.com/JLugagne/tropis/internal/web/domain"
	v1 "github.com/JLugagne/tropis/pkg/web/http/v1"
)

// @implements(WEB-INB-001#6272bdd2)
func (s *server) handleListInbox(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := domain.InboxFilter{
		Status:   q.Get("status"),
		Assigned: q.Get("assigned"),
	}
	if values, ok := q["blocking"]; ok {
		raw := ""
		if len(values) > 0 {
			raw = values[0]
		}
		b, err := strconv.ParseBool(raw)
		if err != nil {
			WriteDomainError(w, r, domain.Wrap(domain.ErrBadRequest, "INVALID_BLOCKING", "blocking must be true or false"))
			return
		}
		filter.Blocking = &b
	}
	items, err := s.app.ListInbox(r.Context(), filter)
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	out := make([]v1.InboxItem, 0, len(items))
	for i := range items {
		out = append(out, toInboxItem(&items[i]))
	}
	httpjson.Respond(w, r, http.StatusOK, out)
}

func (s *server) handleGetInbox(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	item, err := s.app.GetInbox(r.Context(), id)
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toInboxItem(item))
}

// @implements(WEB-IN-004#09a3f5fa)
func (s *server) handleOpenInbox(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeBody[v1.InboxOpenRequest](w, r)
	if !ok {
		return
	}
	options := make([]domain.InboxOption, 0, len(req.Options))
	for _, option := range req.Options {
		options = append(options, domain.InboxOption{
			ID:          option.ID,
			Text:        option.Text,
			Consequence: option.Consequence,
			Recommended: option.Recommended,
		})
	}
	openedBy := req.OpenedBy
	if openedBy == "" {
		openedBy = "human"
	}
	assignedTo := req.AssignedTo
	if assignedTo == "" {
		assignedTo = "human"
	}
	item, err := s.app.OpenInbox(r.Context(), domain.OpenInboxInput{
		Kind:       req.Kind,
		Targets:    append([]string(nil), req.Target...),
		Blocking:   req.Blocking,
		OpenedBy:   openedBy,
		AssignedTo: assignedTo,
		Title:      req.Title,
		Text:       req.Text,
		Severity:   req.Severity,
		Evidence:   append([]string(nil), req.Evidence...),
		Options:    options,
	})
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusCreated, toInboxItem(item))
}

func (s *server) handleReplyInbox(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	req, ok := decodeBody[v1.InboxReplyRequest](w, r)
	if !ok {
		return
	}
	item, err := s.app.ReplyInbox(r.Context(), id, domain.ReplyInboxInput{
		By:       "human",
		Text:     req.Text,
		Decision: req.Decision,
	})
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toInboxItem(item))
}

func (s *server) handleResolveInbox(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	req, ok := decodeBody[v1.InboxResolveRequest](w, r)
	if !ok {
		return
	}
	item, err := s.app.ResolveInbox(r.Context(), id, domain.ResolveInboxInput{
		By:       "human",
		Action:   req.Action,
		Ref:      req.Ref,
		Text:     req.Text,
		Decision: req.Decision,
	})
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toInboxItem(item))
}

func (s *server) handleWontfixInbox(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	req, ok := decodeBody[v1.InboxWontfixRequest](w, r)
	if !ok {
		return
	}
	item, err := s.app.WontfixInbox(r.Context(), id, domain.WontfixInboxInput{
		By:   "human",
		Text: req.Text,
	})
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toInboxItem(item))
}
