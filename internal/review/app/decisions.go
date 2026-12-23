package app

import (
	"context"
	"sort"
	"strings"

	"github.com/JLugagne/tropis/internal/review/domain"
)

func sortDecisions(decisions []*domain.Decision) {
	sort.Slice(decisions, func(i, j int) bool { return decisions[i].ID() < decisions[j].ID() })
}

// ListDecisions returns every decision record sorted by identifier.
func (a *App) ListDecisions(ctx context.Context) ([]*domain.Decision, error) {
	ref, err := a.loadCached(ctx)
	if err != nil {
		return nil, err
	}
	out := append([]*domain.Decision(nil), ref.Decisions...)
	sortDecisions(out)
	return out, nil
}

// GetDecision returns the decision record with id.
func (a *App) GetDecision(ctx context.Context, id string) (*domain.Decision, error) {
	ref, err := a.loadCached(ctx)
	if err != nil {
		return nil, err
	}
	decision := ref.DecisionByID(id)
	if decision == nil {
		return nil, unknownDecision(id)
	}
	return decision, nil
}

// CreateDecision delegates the creation of a proposed decision record to the
// model context.
// @implements(REV-ADR-001#56d5add5)
func (a *App) CreateDecision(ctx context.Context, in domain.CreateDecisionInput) (*domain.Decision, error) {
	kind := strings.ToLower(in.Kind)
	if kind != "adr" && kind != "tdr" {
		return nil, domain.Wrap(domain.ErrInvalidKind, "INVALID_DECISION_KIND", "decision kind must be adr or tdr")
	}
	if strings.TrimSpace(in.Title) == "" {
		return nil, domain.ErrMissingTitle
	}
	return a.port.CreateDecision(ctx, kind, in.Title)
}

// AcceptDecision records a human acceptance of a decision record. When the
// record declares supersedes, the older record becomes superseded.
// @implements(REV-ADR-002#172af9d1)
func (a *App) AcceptDecision(ctx context.Context, id string) (*domain.Decision, error) {
	ref, err := a.load(ctx)
	if err != nil {
		return nil, err
	}
	decision := ref.DecisionByID(id)
	if decision == nil {
		return nil, unknownDecision(id)
	}
	var older *domain.Decision
	if supersedes := decision.Supersedes(); supersedes != "" {
		if supersedes == id {
			return nil, domain.Wrap(domain.ErrInvalidReference, "INVALID_REFERENCE", "decision "+id+" cannot supersede itself")
		}
		older = ref.DecisionByID(supersedes)
		if older == nil {
			return nil, domain.Wrap(domain.ErrInvalidReference, "INVALID_REFERENCE", "decision "+id+" supersedes unknown decision "+supersedes)
		}
	}
	decision.Accept(decision.CurrentHash())
	if err := a.port.SaveDecision(ctx, decision); err != nil {
		return nil, err
	}
	if older != nil {
		older.Supersede()
		if err := a.port.SaveDecision(ctx, older); err != nil {
			return nil, err
		}
	}
	a.resolveReopenChangeRequests(ctx, ref, decision.ID(), domain.ResolutionActionADRUpdated, "Decision accepted.")
	return decision, nil
}

// RejectDecision sets the decision record status to rejected, removes
// validated_hash and records the reason as an open human comment.
func (a *App) RejectDecision(ctx context.Context, id, reason string) (*domain.Decision, error) {
	if strings.TrimSpace(reason) == "" {
		return nil, domain.ErrReasonRequired
	}
	ref, err := a.load(ctx)
	if err != nil {
		return nil, err
	}
	decision := ref.DecisionByID(id)
	if decision == nil {
		return nil, unknownDecision(id)
	}
	decision.Reject()
	if err := a.port.SaveDecision(ctx, decision); err != nil {
		return nil, err
	}
	comment, err := domain.NewComment(nextCommentID(ref), decision.ID(), domain.AuthorHuman, reason, a.now())
	if err != nil {
		return nil, err
	}
	if err := a.port.SaveComment(ctx, comment); err != nil {
		return nil, err
	}
	return decision, nil
}
