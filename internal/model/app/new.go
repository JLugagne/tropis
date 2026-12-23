package app

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/JLugagne/tropis/internal/model/domain"
)

var areaRe = regexp.MustCompile(`^[A-Z]{2,}$`)

// NewRule creates a draft or extracted rule skeleton with the next free identifier.
func (a *App) NewRule(ctx context.Context, in domain.NewRuleInput) (*domain.CreatedDocument, error) {
	ref, err := a.Load(ctx)
	if err != nil {
		return nil, err
	}
	dom := ref.DomainByName(in.Domain)
	if dom == nil {
		return nil, domain.Wrap(domain.ErrUnknownDomain, "UNKNOWN_DOMAIN", fmt.Sprintf("unknown domain %q; valid domains: %s", in.Domain, domainList(ref)))
	}
	area := in.Area
	if area == "" {
		area = "GEN"
	}
	if !areaRe.MatchString(area) {
		return nil, domain.Wrap(domain.ErrValidation, "INVALID_AREA", fmt.Sprintf("area %q must match [A-Z]{2,}", in.Area))
	}
	if in.Title == "" {
		return nil, domain.Wrap(domain.ErrValidation, "MISSING_TITLE", "title is required")
	}
	status := in.Status
	if status == "" {
		status = domain.RuleDraft
	}
	if status != domain.RuleDraft && status != domain.RuleExtracted {
		return nil, domain.Wrap(domain.ErrValidation, "INVALID_STATUS", fmt.Sprintf("initial status %q must be draft or extracted", in.Status))
	}
	prefix := dom.Prefix + "-" + area + "-"
	highest := 0
	for _, r := range ref.Rules {
		id := string(r.ID())
		if !strings.HasPrefix(id, prefix) {
			continue
		}
		n, err := strconv.Atoi(strings.TrimPrefix(id, prefix))
		if err == nil && n > highest {
			highest = n
		}
	}
	next := highest + 1
	if next > 999 {
		return nil, domain.Wrap(domain.ErrConflict, "ID_EXHAUSTED", "no free identifier in area "+area)
	}
	id := domain.RuleID(fmt.Sprintf("%s%03d", prefix, next))
	rule, err := domain.NewRuleWithStatus(id, in.Domain, in.Title, "To be written.", status, a.now())
	if err != nil {
		return nil, err
	}
	rel := ref.Config.Root + "/domains/" + in.Domain + "/rules/" + string(id) + ".yaml"
	exists, err := a.repo.FileExists(ctx, rel)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrDocumentExists
	}
	if err := a.repo.SaveRule(ctx, ref.Config.Root, rule); err != nil {
		return nil, err
	}
	return &domain.CreatedDocument{ID: string(id), Path: rel}, nil
}

// NewIngress creates an ingress skeleton with the next free identifier.
func (a *App) NewIngress(ctx context.Context, in domain.NewIngressInput) (*domain.CreatedDocument, error) {
	ref, err := a.Load(ctx)
	if err != nil {
		return nil, err
	}
	dom := ref.DomainByName(in.Domain)
	if dom == nil {
		return nil, domain.Wrap(domain.ErrUnknownDomain, "UNKNOWN_DOMAIN", fmt.Sprintf("unknown domain %q; valid domains: %s", in.Domain, domainList(ref)))
	}
	if in.Operation == "" || in.Actor == "" {
		return nil, domain.Wrap(domain.ErrValidation, "MISSING_FIELD", "operation and actor are required")
	}
	var ruleID string
	for _, r := range ref.Rules {
		if r.Domain() == in.Domain && r.Status() != domain.RuleDeprecated {
			ruleID = string(r.ID())
			break
		}
	}
	if ruleID == "" {
		return nil, domain.Wrap(domain.ErrValidation, "DOMAIN_HAS_NO_RULE", "domain "+in.Domain+" has no rule for the ingress skeleton; create a rule first")
	}
	prefix := dom.Prefix + "-IN-"
	highest := 0
	for _, i := range ref.Ingresses {
		id := string(i.ID())
		if !strings.HasPrefix(id, prefix) {
			continue
		}
		n, err := strconv.Atoi(strings.TrimPrefix(id, prefix))
		if err == nil && n > highest {
			highest = n
		}
	}
	next := highest + 1
	if next > 999 {
		return nil, domain.Wrap(domain.ErrConflict, "ID_EXHAUSTED", "no free ingress identifier")
	}
	id := domain.IngressID(fmt.Sprintf("%s%03d", prefix, next))
	ing, err := domain.NewIngress(domain.IngressData{
		ID:            id,
		Kind:          in.Kind,
		Operation:     in.Operation,
		Actor:         in.Actor,
		Rules:         []string{ruleID},
		Authorization: []string{ruleID},
	}, a.now())
	if err != nil {
		return nil, err
	}
	rel := ref.Config.Root + "/domains/" + in.Domain + "/ingress/" + string(id) + ".yaml"
	exists, err := a.repo.FileExists(ctx, rel)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrDocumentExists
	}
	if err := a.repo.SaveIngress(ctx, ref.Config.Root, in.Domain, ing); err != nil {
		return nil, err
	}
	return &domain.CreatedDocument{ID: string(id), Path: rel}, nil
}

// NewDecision creates a proposed decision record with the next free identifier.
func (a *App) NewDecision(ctx context.Context, in domain.NewDecisionInput) (*domain.CreatedDocument, error) {
	ref, err := a.Load(ctx)
	if err != nil {
		return nil, err
	}
	kind := strings.ToLower(in.Kind)
	prefix := ""
	switch kind {
	case "adr":
		prefix = "ADR-"
	case "tdr":
		prefix = "TDR-"
	default:
		return nil, domain.Wrap(domain.ErrInvalidKind, "INVALID_KIND", "decision kind must be adr or tdr")
	}
	if in.Title == "" {
		return nil, domain.Wrap(domain.ErrValidation, "MISSING_TITLE", "title is required")
	}
	highest := 0
	for _, d := range ref.Decisions {
		id := string(d.ID())
		if !strings.HasPrefix(id, prefix) {
			continue
		}
		n, err := strconv.Atoi(strings.TrimPrefix(id, prefix))
		if err == nil && n > highest {
			highest = n
		}
	}
	id := domain.DecisionID(fmt.Sprintf("%s%04d", prefix, highest+1))
	dec, err := domain.NewDecision(id, kind, in.Title, a.now().UTC().Format("2006-01-02"), a.now())
	if err != nil {
		return nil, err
	}
	rel := ref.Config.Root + "/decisions/" + string(id) + ".yaml"
	exists, err := a.repo.FileExists(ctx, rel)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrDocumentExists
	}
	if err := a.repo.SaveDecision(ctx, ref.Config.Root, dec); err != nil {
		return nil, err
	}
	return &domain.CreatedDocument{ID: string(id), Path: rel}, nil
}

func domainList(ref *domain.Referential) string {
	if len(ref.Domains) == 0 {
		return "(none)"
	}
	names := make([]string, 0, len(ref.Domains))
	for _, d := range ref.Domains {
		names = append(names, d.Domain)
	}
	return strings.Join(names, ", ")
}
