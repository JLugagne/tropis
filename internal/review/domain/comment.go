package domain

import (
	"regexp"
	"strings"
	"time"
)

var commentIDRe = regexp.MustCompile(`^CMT-[0-9]{4}$`)

// Reply is one append-only reply in a comment thread.
type Reply struct {
	By   string
	At   time.Time
	Text string
}

// CommentData carries every field of a comment. It is the value transferred
// between the entity and the model port.
type CommentData struct {
	ID      string
	Target  string
	Author  string
	At      time.Time
	Text    string
	Status  string
	Replies []Reply
}

// Comment is a review comment on a document or a tropis file.
type Comment struct {
	id      string
	target  string
	author  string
	at      time.Time
	text    string
	status  string
	replies []Reply
}

// NewComment creates an open comment. It validates the identifier, target,
// author and text.
func NewComment(id, target, author, text string, at time.Time) (*Comment, error) {
	if !commentIDRe.MatchString(id) {
		return nil, Wrap(ErrInvalidID, "INVALID_ID", "invalid comment identifier")
	}
	if target == "" {
		return nil, ErrEmptyTarget
	}
	if !ValidAuthor(author) {
		return nil, ErrInvalidAuthor
	}
	if strings.TrimSpace(text) == "" {
		return nil, ErrEmptyText
	}
	return &Comment{
		id:     id,
		target: target,
		author: author,
		at:     at.UTC(),
		text:   text,
		status: CommentStatusOpen,
	}, nil
}

// ReconstituteComment rebuilds a comment from trusted storage without
// validation.
func ReconstituteComment(d CommentData) *Comment {
	return &Comment{
		id:      d.ID,
		target:  d.Target,
		author:  d.Author,
		at:      d.At,
		text:    d.Text,
		status:  d.Status,
		replies: append([]Reply(nil), d.Replies...),
	}
}

// Data returns a copy of every field of the comment.
func (c *Comment) Data() CommentData {
	return CommentData{
		ID:      c.id,
		Target:  c.target,
		Author:  c.author,
		At:      c.at,
		Text:    c.text,
		Status:  c.status,
		Replies: c.Replies(),
	}
}

func (c *Comment) ID() string       { return c.id }
func (c *Comment) Target() string   { return c.target }
func (c *Comment) Author() string   { return c.author }
func (c *Comment) At() time.Time    { return c.at }
func (c *Comment) Text() string     { return c.text }
func (c *Comment) Status() string   { return c.status }
func (c *Comment) Replies() []Reply { return append([]Reply(nil), c.replies...) }

// IsResolved reports whether the comment is closed.
func (c *Comment) IsResolved() bool { return c.status == CommentStatusResolved }

// Reply appends a timestamped reply to an open comment.
func (c *Comment) Reply(by string, at time.Time, text string) error {
	if !ValidAuthor(by) {
		return ErrInvalidAuthor
	}
	if c.IsResolved() {
		return ErrCommentResolved
	}
	if text == "" {
		return ErrEmptyText
	}
	c.replies = append(c.replies, Reply{By: by, At: at.UTC(), Text: text})
	return nil
}

// Resolve sets the comment status to resolved and appends an optional reply.
func (c *Comment) Resolve(by string, at time.Time, text string) error {
	if !ValidAuthor(by) {
		return ErrInvalidAuthor
	}
	if c.IsResolved() {
		return ErrCommentResolved
	}
	if text != "" {
		c.replies = append(c.replies, Reply{By: by, At: at.UTC(), Text: text})
	}
	c.status = CommentStatusResolved
	return nil
}
