package domain

import (
	"regexp"
	"strings"
	"time"
)

var (
	inboxIDRe  = regexp.MustCompile(`^INB-[0-9]{4}$`)
	optionIDRe = regexp.MustCompile(`^[A-Z][A-Z0-9_-]*$`)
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

// InboxData carries every field of an inbox item. It is the value transferred
// between the entity and the model port.
type InboxData struct {
	ID         string
	Kind       string
	Targets    []string
	Status     string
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

// InboxItem is a question, contradiction or change request in the review inbox.
type InboxItem struct {
	id         string
	kind       string
	targets    []string
	status     string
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

// NewInboxItem creates an open inbox item with the next identifier. It
// validates the required fields and appends the first thread entry when text
// is not empty.
func NewInboxItem(d InboxData, text string, now time.Time) (*InboxItem, error) {
	if !inboxIDRe.MatchString(d.ID) {
		return nil, Wrap(ErrInvalidID, "INVALID_ID", "invalid inbox identifier")
	}
	if !ValidInboxKind(d.Kind) {
		return nil, Wrap(ErrInvalidKind, "INVALID_INBOX_KIND", "unknown inbox kind")
	}
	if len(d.Targets) == 0 {
		return nil, ErrMissingTarget
	}
	seenTargets := make(map[string]bool, len(d.Targets))
	for _, target := range d.Targets {
		if target == "" {
			return nil, ErrEmptyTarget
		}
		if seenTargets[target] {
			return nil, Wrap(ErrValidation, "DUPLICATE_TARGET", "duplicate inbox target "+target)
		}
		seenTargets[target] = true
	}
	if strings.TrimSpace(d.Title) == "" {
		return nil, ErrMissingTitle
	}
	if !ValidAuthor(d.OpenedBy) || !ValidAuthor(d.AssignedTo) {
		return nil, ErrInvalidAuthor
	}
	if d.Severity != "" && !ValidSeverity(d.Severity) {
		return nil, Wrap(ErrInvalidSeverity, "INVALID_SEVERITY", "invalid severity "+d.Severity)
	}
	if len(d.Evidence) > 0 {
		for _, entry := range d.Evidence {
			if strings.TrimSpace(entry) == "" {
				return nil, ErrInvalidEvidence
			}
		}
	}
	if len(d.Options) > 0 {
		seenOpt := make(map[string]bool, len(d.Options))
		for _, option := range d.Options {
			if option.ID == "" || option.Text == "" || !optionIDRe.MatchString(option.ID) || seenOpt[option.ID] {
				return nil, ErrInvalidOption
			}
			seenOpt[option.ID] = true
		}
	}
	it := &InboxItem{
		id:         d.ID,
		kind:       d.Kind,
		targets:    append([]string(nil), d.Targets...),
		status:     InboxStatusOpen,
		blocking:   d.Blocking,
		openedBy:   d.OpenedBy,
		assignedTo: d.AssignedTo,
		severity:   d.Severity,
		title:      d.Title,
		evidence:   append([]string(nil), d.Evidence...),
		options:    append([]Option(nil), d.Options...),
	}
	if text != "" {
		it.thread = append(it.thread, ThreadEntry{By: d.OpenedBy, At: now.UTC(), Text: text})
	}
	return it, nil
}

// ReconstituteInboxItem rebuilds an inbox item from trusted storage without
// validation.
func ReconstituteInboxItem(d InboxData) *InboxItem {
	out := &InboxItem{
		id:         d.ID,
		kind:       d.Kind,
		targets:    append([]string(nil), d.Targets...),
		status:     d.Status,
		blocking:   d.Blocking,
		openedBy:   d.OpenedBy,
		assignedTo: d.AssignedTo,
		severity:   d.Severity,
		title:      d.Title,
		evidence:   append([]string(nil), d.Evidence...),
		options:    append([]Option(nil), d.Options...),
		decision:   cloneString(d.Decision),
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
		Status:     i.status,
		Blocking:   i.blocking,
		OpenedBy:   i.openedBy,
		AssignedTo: i.assignedTo,
		Severity:   i.severity,
		Title:      i.title,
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

func (i *InboxItem) ID() string            { return i.id }
func (i *InboxItem) Kind() string          { return i.kind }
func (i *InboxItem) Targets() []string     { return append([]string(nil), i.targets...) }
func (i *InboxItem) Status() string        { return i.status }
func (i *InboxItem) Blocking() bool        { return i.blocking }
func (i *InboxItem) OpenedBy() string      { return i.openedBy }
func (i *InboxItem) AssignedTo() string    { return i.assignedTo }
func (i *InboxItem) Severity() string      { return i.severity }
func (i *InboxItem) Title() string         { return i.title }
func (i *InboxItem) Evidence() []string    { return append([]string(nil), i.evidence...) }
func (i *InboxItem) Options() []Option     { return append([]Option(nil), i.options...) }
func (i *InboxItem) Decision() *string     { return cloneString(i.decision) }
func (i *InboxItem) Thread() []ThreadEntry { return append([]ThreadEntry(nil), i.thread...) }
func (i *InboxItem) Resolution() *Resolution {
	if i.resolution == nil {
		return nil
	}
	r := *i.resolution
	return &r
}

// IsOpen reports whether the item is open or answered.
func (i *InboxItem) IsOpen() bool {
	return i.status == InboxStatusOpen || i.status == InboxStatusAnswered
}

// IsClosed reports whether the item is resolved or wontfix.
func (i *InboxItem) IsClosed() bool {
	return i.status == InboxStatusResolved || i.status == InboxStatusWontfix
}

// IsBlockingOpen reports whether the item currently blocks its targets.
func (i *InboxItem) IsBlockingOpen() bool { return i.blocking && i.IsOpen() }

// IsSubstantive reports whether the item requires human resolution rather than
// a mechanical agent fix.
func (i *InboxItem) IsSubstantive() bool {
	if i.blocking {
		return true
	}
	switch i.kind {
	case InboxKindQuestion, InboxKindContradiction, InboxKindMissingRule:
		return true
	case InboxKindChangeRequest:
		return i.assignedTo == AuthorHuman
	default:
		return false
	}
}

// Reply appends a thread entry and moves an open item to answered when the
// responder is authorized to answer it.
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
	if by == AuthorAgent && decision != nil && *decision != "" && i.IsSubstantive() {
		return Wrap(ErrForbidden, "AGENT_DECISION_FORBIDDEN", "only a human can record a decision on substantive or blocking inbox items")
	}
	i.thread = append(i.thread, ThreadEntry{By: by, At: at.UTC(), Text: text})
	if decision != nil && *decision != "" {
		i.decision = cloneString(decision)
	}
	if i.status == InboxStatusOpen && (by != AuthorAgent || i.assignedTo != AuthorHuman) {
		i.status = InboxStatusAnswered
	}
	return nil
}

// Resolve closes an open or answered item with a resolution.
func (i *InboxItem) Resolve(action, ref, by string, at time.Time, text string, decision *string) error {
	if !ValidAuthor(by) {
		return ErrInvalidAuthor
	}
	if i.IsClosed() {
		return ErrClosedItem
	}
	if by == AuthorAgent && i.IsSubstantive() {
		return Wrap(ErrForbidden, "AGENT_RESOLVE_FORBIDDEN", "only a human can resolve substantive or blocking inbox items")
	}
	if by == AuthorAgent && strings.TrimSpace(text) == "" {
		return ErrEmptyText
	}
	if !ValidResolutionAction(action) {
		return Wrap(ErrInvalidAction, "INVALID_ACTION", "resolution action is required or invalid")
	}
	if action != ResolutionActionNone && ref == "" {
		return Wrap(ErrInvalidReference, "MISSING_RESOLUTION_REF", "a resolution reference is required for action "+action)
	}
	if decision != nil && *decision != "" {
		i.decision = cloneString(decision)
	}
	entryText := text
	if strings.TrimSpace(entryText) == "" {
		if ref != "" {
			entryText = "Resolved (" + action + ": " + ref + ")."
		} else {
			entryText = "Resolved (" + action + ")."
		}
	}
	i.thread = append(i.thread, ThreadEntry{By: by, At: at.UTC(), Text: entryText})
	i.resolution = &Resolution{Action: action, Ref: ref}
	i.status = InboxStatusResolved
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
	if by == AuthorAgent && i.IsSubstantive() {
		return Wrap(ErrForbidden, "AGENT_WONTFIX_FORBIDDEN", "only a human can close substantive or blocking inbox items as wontfix")
	}
	if strings.TrimSpace(reason) == "" {
		return ErrReasonRequired
	}
	i.thread = append(i.thread, ThreadEntry{By: by, At: at.UTC(), Text: reason})
	i.status = InboxStatusWontfix
	return nil
}

func cloneString(p *string) *string {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
