package domain

import "time"

// InboxStatus is the life-cycle state of an inbox item.
type InboxStatus string

const (
	InboxOpen     InboxStatus = "open"
	InboxAnswered InboxStatus = "answered"
	InboxResolved InboxStatus = "resolved"
	InboxWontfix  InboxStatus = "wontfix"
)

// InboxKind values.
const (
	InboxQuestion      = "question"
	InboxMissingRule   = "missing_rule"
	InboxContradiction = "contradiction"
	InboxChangeRequest = "change_request"
	InboxSuspectLink   = "suspect_link"
)

// ResolutionAction values.
const (
	ActionRuleUpdated = "rule_updated"
	ActionADRUpdated  = "adr_updated"
	ActionNewRule     = "new_rule"
	ActionNone        = "none"
)

// ThreadEntry is one append-only entry in an inbox thread.
type ThreadEntry struct {
	By   string
	At   time.Time
	Text string
}

// Option is one possible answer of an inbox question.
type Option struct {
	ID          string
	Text        string
	Consequence string
	Recommended bool
}

// Resolution records the action that closes an inbox item.
type Resolution struct {
	Action string
	Ref    string
}

// InboxData carries every field of an inbox item.
type InboxData struct {
	ID         InboxID
	Kind       string
	Targets    []string
	Status     InboxStatus
	Blocking   bool
	OpenedBy   string
	AssignedTo string
	Severity   string
	Title      string
	Evidence   []string
	Options    []Option
	Decision   *string
	Thread     []ThreadEntry
	Resolution *Resolution
}

// InboxItem is a question, contradiction or change request.
type InboxItem struct {
	id         InboxID
	kind       string
	targets    []string
	status     InboxStatus
	blocking   bool
	openedBy   string
	assignedTo string
	severity   string
	title      string
	evidence   []string
	options    []Option
	decision   *string
	thread     []ThreadEntry
	resolution *Resolution
}

var inboxKinds = map[string]bool{
	InboxQuestion: true, InboxMissingRule: true, InboxContradiction: true,
	InboxChangeRequest: true, InboxSuspectLink: true,
}

var resolutionActions = map[string]bool{
	ActionRuleUpdated: true, ActionADRUpdated: true, ActionNewRule: true, ActionNone: true,
}

// NewInboxItem creates an open inbox item and appends the first thread entry
// when text is not empty.
func NewInboxItem(d InboxData, text string, now time.Time) (*InboxItem, error) {
	if _, err := ParseInboxID(string(d.ID)); err != nil {
		return nil, err
	}
	if !inboxKinds[d.Kind] {
		return nil, Wrap(ErrInvalidKind, "INVALID_INBOX_KIND", "unknown inbox kind")
	}
	if len(d.Targets) == 0 {
		return nil, Wrap(ErrValidation, "INVALID_INBOX", "targets must not be empty")
	}
	if d.Title == "" {
		return nil, Wrap(ErrValidation, "INVALID_INBOX", "title must not be empty")
	}
	if !ValidAuthor(d.OpenedBy) || !ValidAuthor(d.AssignedTo) {
		return nil, ErrInvalidAuthor
	}
	it := &InboxItem{
		id:         d.ID,
		kind:       d.Kind,
		targets:    cloneStrings(d.Targets),
		status:     InboxOpen,
		blocking:   d.Blocking,
		openedBy:   d.OpenedBy,
		assignedTo: d.AssignedTo,
		severity:   d.Severity,
		title:      d.Title,
		evidence:   cloneStrings(d.Evidence),
		options:    append([]Option(nil), d.Options...),
		decision:   clonePointer(d.Decision),
	}
	if text != "" {
		it.thread = append(it.thread, ThreadEntry{By: d.OpenedBy, At: now.UTC(), Text: text})
	}
	return it, nil
}

// ReconstituteInboxItem rebuilds an inbox item from storage.
func ReconstituteInboxItem(d InboxData) *InboxItem {
	out := &InboxItem{
		id:         d.ID,
		kind:       d.Kind,
		targets:    cloneStrings(d.Targets),
		status:     d.Status,
		blocking:   d.Blocking,
		openedBy:   d.OpenedBy,
		assignedTo: d.AssignedTo,
		severity:   d.Severity,
		title:      d.Title,
		evidence:   cloneStrings(d.Evidence),
		options:    append([]Option(nil), d.Options...),
		decision:   clonePointer(d.Decision),
		thread:     append([]ThreadEntry(nil), d.Thread...),
	}
	if d.Resolution != nil {
		r := *d.Resolution
		out.resolution = &r
	}
	return out
}

// Data returns a copy of every field of the inbox item.
func (i *InboxItem) Data() InboxData {
	out := InboxData{
		ID:         i.id,
		Kind:       i.kind,
		Targets:    i.Targets(),
		Status:     i.Status(),
		Blocking:   i.Blocking(),
		OpenedBy:   i.OpenedBy(),
		AssignedTo: i.AssignedTo(),
		Severity:   i.Severity(),
		Title:      i.Title(),
		Evidence:   i.Evidence(),
		Options:    i.Options(),
		Decision:   i.Decision(),
		Thread:     i.Thread(),
	}
	if i.resolution != nil {
		r := *i.resolution
		out.Resolution = &r
	}
	return out
}

func (i *InboxItem) ID() InboxID           { return i.id }
func (i *InboxItem) Kind() string          { return i.kind }
func (i *InboxItem) Targets() []string     { return cloneStrings(i.targets) }
func (i *InboxItem) Status() InboxStatus   { return i.status }
func (i *InboxItem) Blocking() bool        { return i.blocking }
func (i *InboxItem) OpenedBy() string      { return i.openedBy }
func (i *InboxItem) AssignedTo() string    { return i.assignedTo }
func (i *InboxItem) Severity() string      { return i.severity }
func (i *InboxItem) Title() string         { return i.title }
func (i *InboxItem) Evidence() []string    { return cloneStrings(i.evidence) }
func (i *InboxItem) Options() []Option     { return append([]Option(nil), i.options...) }
func (i *InboxItem) Decision() *string     { return clonePointer(i.decision) }
func (i *InboxItem) Thread() []ThreadEntry { return append([]ThreadEntry(nil), i.thread...) }
func (i *InboxItem) Resolution() *Resolution {
	if i.resolution == nil {
		return nil
	}
	r := *i.resolution
	return &r
}

// IsOpen reports whether the item is open or answered.
func (i *InboxItem) IsOpen() bool { return i.status == InboxOpen || i.status == InboxAnswered }

// IsClosed reports whether the item is resolved or wontfix.
func (i *InboxItem) IsClosed() bool { return i.status == InboxResolved || i.status == InboxWontfix }

// IsBlockingOpen reports whether the item currently blocks its targets.
func (i *InboxItem) IsBlockingOpen() bool { return i.blocking && i.IsOpen() }

// Reply appends a thread entry and moves an open item to answered.
func (i *InboxItem) Reply(by string, at time.Time, text string, decision *string) error {
	if !ValidAuthor(by) {
		return ErrInvalidAuthor
	}
	if i.IsClosed() {
		return ErrClosedItem
	}
	if text == "" {
		return ErrEmptyText
	}
	i.thread = append(i.thread, ThreadEntry{By: by, At: at.UTC(), Text: text})
	if decision != nil && *decision != "" {
		i.decision = clonePointer(decision)
	}
	if i.status == InboxOpen {
		i.status = InboxAnswered
	}
	return nil
}

// Resolve closes an open or answered item with a resolution.
func (i *InboxItem) Resolve(action, ref string, by string, at time.Time, text string, decision *string) error {
	if !ValidAuthor(by) {
		return ErrInvalidAuthor
	}
	if i.IsClosed() {
		return ErrClosedItem
	}
	if !resolutionActions[action] {
		return ErrInvalidAction
	}
	if action != ActionNone && ref == "" {
		return Wrap(ErrValidation, "MISSING_RESOLUTION_REF", "a resolution reference is required for action "+action)
	}
	if decision != nil && *decision != "" {
		i.decision = clonePointer(decision)
	}
	if text != "" {
		i.thread = append(i.thread, ThreadEntry{By: by, At: at.UTC(), Text: text})
	}
	i.resolution = &Resolution{Action: action, Ref: ref}
	i.status = InboxResolved
	return nil
}

// Wontfix closes an open or answered item as wontfix with a reason.
func (i *InboxItem) Wontfix(by string, at time.Time, reason string) error {
	if !ValidAuthor(by) {
		return ErrInvalidAuthor
	}
	if i.IsClosed() {
		return ErrClosedItem
	}
	if reason == "" {
		return ErrInvalidReason
	}
	i.thread = append(i.thread, ThreadEntry{By: by, At: at.UTC(), Text: reason})
	i.status = InboxWontfix
	return nil
}

// SetDecision stores an answered decision on the item.
func (i *InboxItem) SetDecision(decision string) error {
	if decision == "" {
		return ErrEmptyText
	}
	i.decision = &decision
	return nil
}

func clonePointer(p *string) *string {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
