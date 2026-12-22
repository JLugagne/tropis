package domain

// CreateDecisionInput is the input of the CreateDecision use case.
type CreateDecisionInput struct {
	Kind  string
	Title string
}

// OpenInboxInput is the input of the OpenInbox use case.
type OpenInboxInput struct {
	Kind       string
	Targets    []string
	Blocking   bool
	OpenedBy   string
	AssignedTo string
	Title      string
	Text       string
	Severity   string
	Evidence   []string
	Options    []Option
}

// ReplyInboxInput is the input of the ReplyInbox use case.
type ReplyInboxInput struct {
	By       string
	Text     string
	Decision *string
}

// ResolveInboxInput is the input of the ResolveInbox use case.
type ResolveInboxInput struct {
	By       string
	Action   string
	Ref      string
	Text     string
	Decision *string
}

// WontfixInboxInput is the input of the WontfixInbox use case.
type WontfixInboxInput struct {
	By   string
	Text string
}

// AddCommentInput is the input of the AddComment use case.
type AddCommentInput struct {
	Target string
	Author string
	Text   string
}

// ReplyCommentInput is the input of the ReplyComment use case.
type ReplyCommentInput struct {
	By   string
	Text string
}

// ResolveCommentInput is the input of the ResolveComment use case.
type ResolveCommentInput struct {
	By   string
	Text string
}
