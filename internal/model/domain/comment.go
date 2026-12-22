package domain

import "time"

// Reply is one append-only reply in a comment thread.
type Reply struct {
	By   string
	At   time.Time
	Text string
}

// CommentData carries every field of a comment.
type CommentData struct {
	ID      CommentID
	Target  string
	Author  string
	At      time.Time
	Text    string
	Status  string
	Replies []Reply
}

// Comment status values.
const (
	CommentOpen     = "open"
	CommentResolved = "resolved"
)

// Comment is a comment on a document or a tropis file.
type Comment struct {
	id      CommentID
	target  string
	author  string
	at      time.Time
	text    string
	status  string
	replies []Reply
}

// NewComment creates an open comment.
func NewComment(id CommentID, target, author, text string, at time.Time) (*Comment, error) {
	if _, err := ParseCommentID(string(id)); err != nil {
		return nil, err
	}
	if target == "" {
		return nil, Wrap(ErrValidation, "INVALID_COMMENT_TARGET", "target must not be empty")
	}
	if !ValidAuthor(author) {
		return nil, ErrInvalidAuthor
	}
	if text == "" {
		return nil, ErrEmptyText
	}
	return &Comment{id: id, target: target, author: author, at: at.UTC(), text: text, status: CommentOpen}, nil
}

// ReconstituteComment rebuilds a comment from storage.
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
		Replies: append([]Reply(nil), c.replies...),
	}
}

func (c *Comment) ID() CommentID    { return c.id }
func (c *Comment) Target() string   { return c.target }
func (c *Comment) Author() string   { return c.author }
func (c *Comment) At() time.Time    { return c.at }
func (c *Comment) Text() string     { return c.text }
func (c *Comment) Status() string   { return c.status }
func (c *Comment) Replies() []Reply { return append([]Reply(nil), c.replies...) }

// Reply appends a reply to an open comment.
func (c *Comment) Reply(by string, at time.Time, text string) error {
	if !ValidAuthor(by) {
		return ErrInvalidAuthor
	}
	if c.status == CommentResolved {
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
	if c.status == CommentResolved {
		return ErrCommentResolved
	}
	if text != "" {
		c.replies = append(c.replies, Reply{By: by, At: at.UTC(), Text: text})
	}
	c.status = CommentResolved
	return nil
}
