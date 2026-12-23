package http

import (
	"net/http"

	"github.com/JLugagne/tropis/internal/pkg/httpjson"
	"github.com/JLugagne/tropis/internal/web/domain"
	v1 "github.com/JLugagne/tropis/pkg/web/http/v1"
)

// @implements(WEB-CMT-001#ef895f3a)
func (s *server) handleListComments(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := domain.CommentFilter{
		Target: q.Get("target"),
		Status: q.Get("status"),
	}
	comments, err := s.app.ListComments(r.Context(), filter)
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	out := make([]v1.Comment, 0, len(comments))
	for _, comment := range comments {
		out = append(out, toComment(comment))
	}
	httpjson.Respond(w, r, http.StatusOK, out)
}

// @implements(WEB-IN-006#86678836)
func (s *server) handleAddComment(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeBody[v1.CommentCreateRequest](w, r)
	if !ok {
		return
	}
	author := req.Author
	if author == "" {
		author = "human"
	}
	comment, err := s.app.AddComment(r.Context(), domain.AddCommentInput{
		Target: req.Target,
		Author: author,
		Text:   req.Text,
	})
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusCreated, toComment(*comment))
}

func (s *server) handleReplyComment(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	req, ok := decodeBody[v1.CommentReplyRequest](w, r)
	if !ok {
		return
	}
	by := req.Author
	if by == "" {
		by = "human"
	}
	comment, err := s.app.ReplyComment(r.Context(), id, domain.ReplyCommentInput{
		By:   by,
		Text: req.Text,
	})
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toComment(*comment))
}

func (s *server) handleResolveComment(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	req, ok := decodeOptional[v1.CommentResolveRequest](w, r)
	if !ok {
		return
	}
	by := req.Author
	if by == "" {
		by = "human"
	}
	comment, err := s.app.ResolveComment(r.Context(), id, domain.ResolveCommentInput{
		By:   by,
		Text: req.Text,
	})
	if err != nil {
		WriteDomainError(w, r, err)
		return
	}
	httpjson.Respond(w, r, http.StatusOK, toComment(*comment))
}
