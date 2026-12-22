package domain

// InboxFilter narrows ListInbox. An empty field does not filter.
type InboxFilter struct {
	Status   string
	Assigned string
	Blocking *bool
}

// CommentFilter narrows ListComments. An empty field does not filter.
type CommentFilter struct {
	Target string
	Status string
}
