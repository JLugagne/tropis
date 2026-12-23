// Package modeladapter is the anti-corruption layer between the review context
// and the model context. It implements review's model port on top of the model
// use-case ports, translating types and errors in both directions.
package modeladapter

import (
	"context"
	"errors"

	modeldomain "github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/model/domain/usecases/tropisuc"
	"github.com/JLugagne/tropis/internal/review/domain"
	"github.com/JLugagne/tropis/internal/review/domain/modelport"
)

// Adapter is safe for concurrent use.
type Adapter struct {
	queries  tropisuc.TropisQueries
	commands tropisuc.TropisCommands
}

var _ modelport.ModelPort = (*Adapter)(nil)

// New builds the model adapter from the model use-case ports.
func New(queries tropisuc.TropisQueries, commands tropisuc.TropisCommands) *Adapter {
	return &Adapter{queries: queries, commands: commands}
}

// Load returns the review view of the model referential with derived semantic
// and glossary hashes.
func (a *Adapter) Load(ctx context.Context) (*domain.Referential, error) {
	ref, err := a.queries.Load(ctx)
	if err != nil {
		return nil, translateError(err)
	}
	out := &domain.Referential{Paths: map[string]string{}}
	if ref == nil {
		return out, nil
	}
	for id, path := range ref.Files {
		out.Paths[id] = path
	}
	for _, ingress := range ref.Ingresses {
		out.Ingresses = append(out.Ingresses, string(ingress.ID()))
	}
	for _, rule := range ref.Rules {
		glossaryHash, gerr := modeldomain.GlossaryHash(rule.Terms(), ref.GlossaryFor(rule.Domain()))
		glossaryErr := ""
		if gerr != nil {
			glossaryErr = gerr.Error()
		}
		out.Rules = append(out.Rules, &domain.RuleState{
			ID:                  string(rule.ID()),
			Domain:              rule.Domain(),
			Title:               rule.Title(),
			Status:              string(rule.Status()),
			Rev:                 rule.Rev(),
			ValidatedHash:       rule.ValidatedHash(),
			GlossaryHash:        rule.GlossaryHash(),
			SemanticHash:        modeldomain.HashRule(rule),
			CurrentGlossaryHash: glossaryHash,
			GlossaryError:       glossaryErr,
			Traceable:           rule.Traceable(),
			DependsOn:           rule.DependsOn(),
		})
	}
	for _, decision := range ref.Decisions {
		out.Decisions = append(out.Decisions, convertDecision(decision))
	}
	for _, item := range ref.InboxItems {
		out.InboxItems = append(out.InboxItems, convertInboxItem(item))
	}
	for _, comment := range ref.Comments {
		out.Comments = append(out.Comments, convertComment(comment))
	}
	return out, nil
}

func convertDecision(in *modeldomain.Decision) *domain.Decision {
	data := in.Data()
	alternatives := make([]domain.Alternative, len(data.Alternatives))
	for i, alternative := range data.Alternatives {
		alternatives[i] = domain.Alternative{Option: alternative.Option, Reason: alternative.Reason}
	}
	links := make([]domain.Link, len(data.Links))
	for i, link := range data.Links {
		links[i] = domain.Link{Type: link.Type, Target: link.Target}
	}
	return domain.ReconstituteDecision(domain.DecisionData{
		ID:            string(data.ID),
		Kind:          data.Kind,
		Title:         data.Title,
		Status:        string(data.Status),
		Date:          data.Date,
		Rev:           data.Rev,
		ValidatedHash: data.ValidatedHash,
		Context:       data.Context,
		Decision:      data.Decision,
		Consequences:  data.Consequences,
		Alternatives:  alternatives,
		Links:         links,
		Supersedes:    data.Supersedes,
		CurrentHash:   modeldomain.HashDecision(in),
	})
}

func convertInboxItem(in *modeldomain.InboxItem) *domain.InboxItem {
	data := in.Data()
	options := make([]domain.Option, len(data.Options))
	for i, option := range data.Options {
		options[i] = domain.Option{
			ID:          option.ID,
			Text:        option.Text,
			Consequence: option.Consequence,
			Recommended: option.Recommended,
		}
	}
	thread := make([]domain.ThreadEntry, len(data.Thread))
	for i, entry := range data.Thread {
		thread[i] = domain.ThreadEntry{By: entry.By, At: entry.At, Text: entry.Text}
	}
	var resolution *domain.Resolution
	if data.Resolution != nil {
		resolution = &domain.Resolution{Action: data.Resolution.Action, Ref: data.Resolution.Ref}
	}
	return domain.ReconstituteInboxItem(domain.InboxData{
		ID:         string(data.ID),
		Kind:       data.Kind,
		Targets:    data.Targets,
		Status:     string(data.Status),
		Blocking:   data.Blocking,
		OpenedBy:   data.OpenedBy,
		AssignedTo: data.AssignedTo,
		Severity:   data.Severity,
		Title:      data.Title,
		Evidence:   data.Evidence,
		Options:    options,
		Decision:   data.Decision,
		Thread:     thread,
		Resolution: resolution,
	})
}

func convertComment(in *modeldomain.Comment) *domain.Comment {
	data := in.Data()
	replies := make([]domain.Reply, len(data.Replies))
	for i, reply := range data.Replies {
		replies[i] = domain.Reply{By: reply.By, At: reply.At, Text: reply.Text}
	}
	return domain.ReconstituteComment(domain.CommentData{
		ID:      string(data.ID),
		Target:  data.Target,
		Author:  data.Author,
		At:      data.At,
		Text:    data.Text,
		Status:  data.Status,
		Replies: replies,
	})
}

// SaveRuleState writes only the status, rev, validated_hash and glossary_hash
// of an existing rule. It keeps the normative content of the rule.
func (a *Adapter) SaveRuleState(ctx context.Context, state domain.RuleState) error {
	ref, err := a.queries.Load(ctx)
	if err != nil {
		return translateError(err)
	}
	rule := ref.RuleByID(state.ID)
	if rule == nil {
		return domain.ErrUnknownRule
	}
	if state.Status == domain.RuleStatusValidated && state.SemanticHash != "" && modeldomain.HashRule(rule) != state.SemanticHash {
		return domain.Wrap(domain.ErrConflict, "RULE_CHANGED", "rule "+state.ID+" changed before validation could be saved")
	}
	data := rule.Data()
	data.Status = modeldomain.RuleStatus(state.Status)
	data.Rev = state.Rev
	data.ValidatedHash = state.ValidatedHash
	data.GlossaryHash = state.GlossaryHash
	if err := a.commands.SaveRule(ctx, modeldomain.ReconstituteRule(data)); err != nil {
		return translateError(err)
	}
	return nil
}

// SaveDecision writes a decision record through the model context.
func (a *Adapter) SaveDecision(ctx context.Context, d *domain.Decision) error {
	if d == nil {
		return domain.ErrUnknownDecision
	}
	alternatives := d.Alternatives()
	modelAlternatives := make([]modeldomain.Alternative, len(alternatives))
	for i, alternative := range alternatives {
		modelAlternatives[i] = modeldomain.Alternative{Option: alternative.Option, Reason: alternative.Reason}
	}
	links := d.Links()
	modelLinks := make([]modeldomain.Link, len(links))
	for i, link := range links {
		modelLinks[i] = modeldomain.Link{Type: link.Type, Target: link.Target}
	}
	modelDecision := modeldomain.ReconstituteDecision(modeldomain.DecisionData{
		ID:            modeldomain.DecisionID(d.ID()),
		Kind:          d.Kind(),
		Title:         d.Title(),
		Status:        modeldomain.DecisionStatus(d.Status()),
		Date:          d.Date(),
		Rev:           d.Rev(),
		ValidatedHash: d.ValidatedHash(),
		Context:       d.Context(),
		Decision:      d.Decision(),
		Consequences:  d.Consequences(),
		Alternatives:  modelAlternatives,
		Links:         modelLinks,
		Supersedes:    d.Supersedes(),
	})
	if err := a.commands.SaveDecision(ctx, modelDecision); err != nil {
		return translateError(err)
	}
	return nil
}

// SaveInboxItem writes an inbox item through the model context.
func (a *Adapter) SaveInboxItem(ctx context.Context, it *domain.InboxItem) error {
	if it == nil {
		return domain.ErrUnknownInbox
	}
	data := it.Data()
	options := make([]modeldomain.Option, len(data.Options))
	for i, option := range data.Options {
		options[i] = modeldomain.Option{
			ID:          option.ID,
			Text:        option.Text,
			Consequence: option.Consequence,
			Recommended: option.Recommended,
		}
	}
	thread := make([]modeldomain.ThreadEntry, len(data.Thread))
	for i, entry := range data.Thread {
		thread[i] = modeldomain.ThreadEntry{By: entry.By, At: entry.At, Text: entry.Text}
	}
	var resolution *modeldomain.Resolution
	if data.Resolution != nil {
		resolution = &modeldomain.Resolution{Action: data.Resolution.Action, Ref: data.Resolution.Ref}
	}
	modelItem := modeldomain.ReconstituteInboxItem(modeldomain.InboxData{
		ID:         modeldomain.InboxID(data.ID),
		Kind:       data.Kind,
		Targets:    data.Targets,
		Status:     modeldomain.InboxStatus(data.Status),
		Blocking:   data.Blocking,
		OpenedBy:   data.OpenedBy,
		AssignedTo: data.AssignedTo,
		Severity:   data.Severity,
		Title:      data.Title,
		Evidence:   data.Evidence,
		Options:    options,
		Decision:   data.Decision,
		Thread:     thread,
		Resolution: resolution,
	})
	if err := a.commands.SaveInboxItem(ctx, modelItem); err != nil {
		return translateError(err)
	}
	return nil
}

// SaveComment writes a comment through the model context.
func (a *Adapter) SaveComment(ctx context.Context, c *domain.Comment) error {
	if c == nil {
		return domain.ErrUnknownComment
	}
	data := c.Data()
	replies := make([]modeldomain.Reply, len(data.Replies))
	for i, reply := range data.Replies {
		replies[i] = modeldomain.Reply{By: reply.By, At: reply.At, Text: reply.Text}
	}
	modelComment := modeldomain.ReconstituteComment(modeldomain.CommentData{
		ID:      modeldomain.CommentID(data.ID),
		Target:  data.Target,
		Author:  data.Author,
		At:      data.At,
		Text:    data.Text,
		Status:  data.Status,
		Replies: replies,
	})
	if err := a.commands.SaveComment(ctx, modelComment); err != nil {
		return translateError(err)
	}
	return nil
}

// CreateDecision delegates decision record creation to the model context and
// returns the loaded review view.
func (a *Adapter) CreateDecision(ctx context.Context, kind, title string) (*domain.Decision, error) {
	created, err := a.commands.NewDecision(ctx, modeldomain.NewDecisionInput{Kind: kind, Title: title})
	if err != nil {
		return nil, translateError(err)
	}
	ref, err := a.Load(ctx)
	if err != nil {
		return nil, err
	}
	decision := ref.DecisionByID(created.ID)
	if decision == nil {
		return nil, domain.ErrUnknownDecision
	}
	return decision, nil
}

// FileExists reports whether a repository-relative file exists.
func (a *Adapter) FileExists(ctx context.Context, relPath string) (bool, error) {
	exists, err := a.queries.FileExists(ctx, relPath)
	if err != nil {
		return false, translateError(err)
	}
	return exists, nil
}

// CheckErrors runs the model check and returns every error finding.
func (a *Adapter) CheckErrors(ctx context.Context) ([]domain.CheckError, error) {
	rep, err := a.queries.Check(ctx)
	if err != nil {
		return nil, translateError(err)
	}
	if rep == nil || len(rep.Findings) == 0 {
		return nil, nil
	}
	out := make([]domain.CheckError, 0, len(rep.Findings))
	for _, f := range rep.Findings {
		out = append(out, domain.CheckError{
			Code:    f.Code,
			File:    f.File,
			Field:   f.Field,
			Message: f.Message,
		})
	}
	return out, nil
}

func translateError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, modeldomain.ErrNotFound):
		return domain.ErrUnknownDocument
	case errors.Is(err, modeldomain.ErrInvalidAuthor):
		return domain.ErrInvalidAuthor
	case errors.Is(err, modeldomain.ErrEmptyText):
		return domain.ErrEmptyText
	case errors.Is(err, modeldomain.ErrInvalidReason):
		return domain.ErrReasonRequired
	case errors.Is(err, modeldomain.ErrInvalidAction):
		return domain.ErrInvalidAction
	case errors.Is(err, modeldomain.ErrInvalidKind):
		return domain.Wrap(domain.ErrInvalidKind, "INVALID_KIND", err.Error())
	case errors.Is(err, modeldomain.ErrClosedItem):
		return domain.ErrClosedItem
	case errors.Is(err, modeldomain.ErrCommentResolved):
		return domain.ErrCommentResolved
	case errors.Is(err, modeldomain.ErrConflict):
		return domain.Wrap(domain.ErrConflict, "MODEL_CONFLICT", err.Error())
	case errors.Is(err, modeldomain.ErrValidation):
		return domain.Wrap(domain.ErrValidation, "MODEL_VALIDATION", err.Error())
	case errors.Is(err, modeldomain.ErrForbidden):
		return domain.ErrForbidden
	case errors.Is(err, modeldomain.ErrUnauthorized):
		return domain.ErrUnauthorized
	default:
		return err
	}
}
