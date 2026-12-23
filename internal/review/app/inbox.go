package app

import (
	"context"
	"sort"
	"strings"

	"github.com/JLugagne/tropis/internal/review/domain"
)

// ListInbox returns the inbox items that match filter sorted by identifier.
func (a *App) ListInbox(ctx context.Context, filter domain.InboxFilter) ([]*domain.InboxItem, error) {
	ref, err := a.loadCached(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*domain.InboxItem, 0, len(ref.InboxItems))
	for _, item := range ref.InboxItems {
		if filter.Status != "" && item.Status() != filter.Status {
			continue
		}
		if filter.Assigned != "" && item.AssignedTo() != filter.Assigned {
			continue
		}
		if filter.Blocking != nil && item.Blocking() != *filter.Blocking {
			continue
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID() < out[j].ID() })
	return out, nil
}

// GetInbox returns the inbox item with id.
func (a *App) GetInbox(ctx context.Context, id string) (*domain.InboxItem, error) {
	ref, err := a.loadCached(ctx)
	if err != nil {
		return nil, err
	}
	item := ref.InboxByID(id)
	if item == nil {
		return nil, unknownInbox(id)
	}
	return item, nil
}

// OpenInbox creates an open inbox item with the next INB identifier.
// @implements(REV-INB-001#f4862724, REV-INB-003#2aaae470, REV-INB-004#53262c8b)
func (a *App) OpenInbox(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error) {
	if !domain.ValidInboxKind(in.Kind) {
		return nil, domain.Wrap(domain.ErrInvalidKind, "INVALID_INBOX_KIND", "unknown inbox kind")
	}
	if len(in.Targets) == 0 {
		return nil, domain.ErrMissingTarget
	}
	if strings.TrimSpace(in.Title) == "" {
		return nil, domain.ErrMissingTitle
	}
	openedBy := in.OpenedBy
	if openedBy == "" {
		openedBy = domain.AuthorHuman
	}
	assignedTo := in.AssignedTo
	if assignedTo == "" {
		assignedTo = domain.AuthorHuman
	}
	if !domain.ValidAuthor(openedBy) || !domain.ValidAuthor(assignedTo) {
		return nil, domain.ErrInvalidAuthor
	}
	if in.Severity != "" && !domain.ValidSeverity(in.Severity) {
		return nil, domain.Wrap(domain.ErrInvalidSeverity, "INVALID_SEVERITY", "invalid severity "+in.Severity)
	}
	for _, entry := range in.Evidence {
		if strings.TrimSpace(entry) == "" {
			return nil, domain.ErrInvalidEvidence
		}
	}
	for _, option := range in.Options {
		if option.ID == "" || option.Text == "" {
			return nil, domain.ErrInvalidOption
		}
	}
	ref, err := a.load(ctx)
	if err != nil {
		return nil, err
	}
	for _, target := range in.Targets {
		if target == "" || target == "file:" {
			return nil, domain.ErrEmptyTarget
		}
		exists, err := a.targetExists(ctx, ref, target)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, unknownTarget(target)
		}
	}
	item, err := domain.NewInboxItem(domain.InboxData{
		ID:         nextInboxID(ref),
		Kind:       in.Kind,
		Targets:    in.Targets,
		Blocking:   in.Blocking,
		OpenedBy:   openedBy,
		AssignedTo: assignedTo,
		Severity:   in.Severity,
		Title:      in.Title,
		Evidence:   in.Evidence,
		Options:    in.Options,
	}, in.Text, a.now())
	if err != nil {
		return nil, err
	}
	if err := a.port.SaveInboxItem(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

// ReplyInbox appends a thread entry to an open or answered inbox item and sets
// an optional decision.
func (a *App) ReplyInbox(ctx context.Context, id string, in domain.ReplyInboxInput) (*domain.InboxItem, error) {
	ref, err := a.load(ctx)
	if err != nil {
		return nil, err
	}
	item := ref.InboxByID(id)
	if item == nil {
		return nil, unknownInbox(id)
	}
	if err := item.Reply(in.By, a.now(), in.Text, in.Decision); err != nil {
		return nil, err
	}
	if err := a.port.SaveInboxItem(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

// ResolveInbox closes an open or answered inbox item with an action and an
// optional resolution reference.
func (a *App) ResolveInbox(ctx context.Context, id string, in domain.ResolveInboxInput) (*domain.InboxItem, error) {
	ref, err := a.load(ctx)
	if err != nil {
		return nil, err
	}
	item := ref.InboxByID(id)
	if item == nil {
		return nil, unknownInbox(id)
	}
	if !domain.ValidAuthor(in.By) {
		return nil, domain.ErrInvalidAuthor
	}
	if item.IsClosed() {
		return nil, domain.ErrClosedItem
	}
	if in.By == domain.AuthorAgent && item.IsSubstantive() {
		return nil, domain.Wrap(domain.ErrForbidden, "AGENT_RESOLVE_FORBIDDEN", "only a human can resolve substantive or blocking inbox items")
	}
	if !domain.ValidResolutionAction(in.Action) {
		return nil, domain.Wrap(domain.ErrInvalidAction, "INVALID_ACTION", "resolution action is required or invalid")
	}
	if in.Action != domain.ResolutionActionNone && in.Ref == "" {
		return nil, domain.Wrap(domain.ErrInvalidReference, "MISSING_RESOLUTION_REF", "a resolution reference is required for action "+in.Action)
	}
	if in.Ref != "" {
		exists, err := a.targetExists(ctx, ref, in.Ref)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, domain.Wrap(domain.ErrInvalidReference, "INVALID_REFERENCE", "resolution reference "+in.Ref+" does not exist")
		}
	}
	if err := item.Resolve(in.Action, in.Ref, in.By, a.now(), in.Text, in.Decision); err != nil {
		return nil, err
	}
	if err := a.port.SaveInboxItem(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

// WontfixInbox closes an open or answered inbox item as wontfix with a reason.
func (a *App) WontfixInbox(ctx context.Context, id string, in domain.WontfixInboxInput) (*domain.InboxItem, error) {
	ref, err := a.load(ctx)
	if err != nil {
		return nil, err
	}
	item := ref.InboxByID(id)
	if item == nil {
		return nil, unknownInbox(id)
	}
	if err := item.Wontfix(in.By, a.now(), in.Text); err != nil {
		return nil, err
	}
	if err := a.port.SaveInboxItem(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}
