package app

import (
	"context"
	"slices"
	"sort"

	"github.com/JLugagne/tropis/internal/pkg/reqcache"
	"github.com/JLugagne/tropis/internal/web/domain"
)

// withRequestCache attaches a request-scoped cache so model, review and
// traceability ports share one loaded referential within one read request.
func withRequestCache(ctx context.Context) context.Context {
	return reqcache.WithCache(ctx)
}

func (a *App) snapshotCached(ctx context.Context) (*domain.Snapshot, error) {
	return reqcache.GetOrLoad(ctx, "web.model.snapshot", func() (*domain.Snapshot, error) {
		return a.model.Snapshot(ctx)
	})
}

func ruleFresh(r domain.RuleView) bool {
	return r.Status == "validated" &&
		r.ValidatedHash == r.SemanticHash &&
		r.GlossaryHash == r.CurrentGlossaryHash
}

func decisionFresh(d domain.Decision) bool {
	return d.Status == "accepted" && d.ValidatedHash == d.SemanticHash
}

func blockingItems(items []domain.InboxItem, target string) []domain.InboxReference {
	var out []domain.InboxReference
	for _, item := range items {
		if !item.Blocking || (item.Status != "open" && item.Status != "answered") {
			continue
		}
		if slices.Contains(item.Target, target) {
			out = append(out, domain.InboxReference{
				ID:       item.ID,
				Title:    item.Title,
				Status:   item.Status,
				Blocking: true,
			})
		}
	}
	return out
}

func blockingTargetSet(items []domain.InboxItem) map[string]bool {
	set := make(map[string]bool)
	for _, item := range items {
		if !item.Blocking || (item.Status != "open" && item.Status != "answered") {
			continue
		}
		for _, target := range item.Target {
			set[target] = true
		}
	}
	return set
}

func findVerification(report *domain.VerificationReport, id string) *domain.VerificationDocument {
	if report == nil {
		return nil
	}
	for i := range report.Documents {
		if report.Documents[i].ID == id {
			doc := report.Documents[i]
			return &doc
		}
	}
	return nil
}

func findRuleView(snap *domain.Snapshot, id string) *domain.RuleView {
	if snap == nil {
		return nil
	}
	for i := range snap.Rules {
		if snap.Rules[i].ID == id {
			return &snap.Rules[i]
		}
	}
	return nil
}

func findIngressView(snap *domain.Snapshot, id string) *domain.IngressView {
	if snap == nil {
		return nil
	}
	for i := range snap.Ingresses {
		if snap.Ingresses[i].ID == id {
			return &snap.Ingresses[i]
		}
	}
	return nil
}

// Overview returns the counts of every view.
func (a *App) Overview(ctx context.Context) (*domain.Overview, error) {
	ctx = withRequestCache(ctx)
	snap, err := a.snapshotCached(ctx)
	if err != nil {
		return nil, err
	}
	inbox, err := a.review.ListInbox(ctx, domain.InboxFilter{})
	if err != nil {
		return nil, err
	}
	decisions, err := a.review.ListDecisions(ctx)
	if err != nil {
		return nil, err
	}
	comments, err := a.review.ListComments(ctx, domain.CommentFilter{})
	if err != nil {
		return nil, err
	}
	report, err := a.trace.Verify(ctx)
	if err != nil {
		return nil, err
	}
	out := &domain.Overview{
		Domains: len(snap.Domains),
		Ingress: len(snap.Ingresses),
	}
	for _, r := range snap.Rules {
		out.Rules.Total++
		switch r.Status {
		case "validated":
			out.Rules.Validated++
		case "draft":
			out.Rules.Draft++
		case "extracted":
			out.Rules.Extracted++
		case "deprecated":
			out.Rules.Deprecated++
		}
	}
	for _, item := range inbox {
		out.Inbox.Total++
		switch item.Status {
		case "open":
			out.Inbox.Open++
		case "answered":
			out.Inbox.Answered++
		case "resolved":
			out.Inbox.Resolved++
		case "wontfix":
			out.Inbox.Wontfix++
		}
		if item.Blocking && (item.Status == "open" || item.Status == "answered") {
			out.Inbox.Blocking++
		}
	}
	for _, d := range decisions {
		out.Decisions.Total++
		switch d.Status {
		case "proposed":
			out.Decisions.Proposed++
		case "accepted":
			out.Decisions.Accepted++
		case "rejected":
			out.Decisions.Rejected++
		case "superseded":
			out.Decisions.Superseded++
		case "draft":
			out.Decisions.Draft++
		}
	}
	for _, c := range comments {
		out.Comments.Total++
		switch c.Status {
		case "open":
			out.Comments.Open++
		case "resolved":
			out.Comments.Resolved++
		}
	}
	if report != nil {
		out.Verification.OK = report.OK
		out.Verification.Stale = report.StaleCount
		out.Verification.Missing = report.MissingCount
		out.Verification.Unknown = report.UnknownCount
		out.Verification.Malformed = report.MalformedCount
		out.Verification.Orphans = report.OrphanCount
		out.Verification.Deprecated = report.DeprecatedCount
	}
	return out, nil
}

// ListRules returns every rule summary sorted by identifier.
func (a *App) ListRules(ctx context.Context) ([]domain.RuleSummary, error) {
	ctx = withRequestCache(ctx)
	snap, err := a.snapshotCached(ctx)
	if err != nil {
		return nil, err
	}
	inbox, err := a.review.ListInbox(ctx, domain.InboxFilter{})
	if err != nil {
		return nil, err
	}
	blockingSet := blockingTargetSet(inbox)
	out := make([]domain.RuleSummary, 0, len(snap.Rules))
	for _, r := range snap.Rules {
		out = append(out, domain.RuleSummary{
			ID:            r.ID,
			Domain:        r.Domain,
			Title:         r.Title,
			Status:        r.Status,
			Rev:           r.Rev,
			Fresh:         ruleFresh(r),
			SemanticHash:  r.SemanticHash,
			ValidatedHash: r.ValidatedHash,
			GlossaryHash:  r.GlossaryHash,
			Blocking:      blockingSet[r.ID],
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// GetRule returns the full detail of a rule.
func (a *App) GetRule(ctx context.Context, id string) (*domain.RuleDetail, error) {
	ctx = withRequestCache(ctx)
	snap, err := a.snapshotCached(ctx)
	if err != nil {
		return nil, err
	}
	view := findRuleView(snap, id)
	if view == nil {
		return nil, domain.Wrap(domain.ErrRuleNotFound, "RULE_NOT_FOUND", "rule "+id+" does not exist")
	}
	return a.buildRuleDetail(ctx, snap.Config, *view)
}

func (a *App) buildRuleDetail(ctx context.Context, cfg domain.Config, r domain.RuleView) (*domain.RuleDetail, error) {
	ctx = withRequestCache(ctx)
	comments, err := a.review.ListComments(ctx, domain.CommentFilter{Target: r.ID})
	if err != nil {
		return nil, err
	}
	inbox, err := a.review.ListInbox(ctx, domain.InboxFilter{})
	if err != nil {
		return nil, err
	}
	report, err := a.trace.Verify(ctx)
	if err != nil {
		return nil, err
	}
	return &domain.RuleDetail{
		ID:            r.ID,
		Domain:        r.Domain,
		Title:         r.Title,
		Status:        r.Status,
		Rev:           r.Rev,
		Fresh:         ruleFresh(r),
		SemanticHash:  r.SemanticHash,
		ValidatedHash: r.ValidatedHash,
		GlossaryHash:  r.GlossaryHash,
		Statement:     r.Statement,
		Terms:         r.Terms,
		Invariants:    r.Invariants,
		Scenarios:     r.Scenarios,
		Errors:        r.Errors,
		Links:         r.Links,
		Interaction:   r.Interaction,
		UnitHashes:    r.UnitHashes,
		Verification:  findVerification(report, r.ID),
		Comments:      comments,
		Blocking:      blockingItems(inbox, r.ID),
		ReviewDiff:    a.computeRuleReviewDiff(ctx, cfg, r),
	}, nil
}

// ListIngresses returns every ingress summary sorted by identifier.
func (a *App) ListIngresses(ctx context.Context) ([]domain.IngressSummary, error) {
	ctx = withRequestCache(ctx)
	snap, err := a.snapshotCached(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.IngressSummary, 0, len(snap.Ingresses))
	for _, ing := range snap.Ingresses {
		out = append(out, domain.IngressSummary{
			ID:            ing.ID,
			Domain:        ing.Domain,
			Kind:          ing.Kind,
			Operation:     ing.Operation,
			Actor:         ing.Actor,
			SemanticHash:  ing.SemanticHash,
			Rules:         ing.Rules,
			Authorization: ing.Authorization,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// GetIngress returns the detail of an ingress point.
func (a *App) GetIngress(ctx context.Context, id string) (*domain.IngressDetail, error) {
	ctx = withRequestCache(ctx)
	snap, err := a.snapshotCached(ctx)
	if err != nil {
		return nil, err
	}
	ing := findIngressView(snap, id)
	if ing == nil {
		return nil, domain.Wrap(domain.ErrIngressNotFound, "INGRESS_NOT_FOUND", "ingress point "+id+" does not exist")
	}
	comments, err := a.review.ListComments(ctx, domain.CommentFilter{Target: id})
	if err != nil {
		return nil, err
	}
	inbox, err := a.review.ListInbox(ctx, domain.InboxFilter{})
	if err != nil {
		return nil, err
	}
	report, err := a.trace.Verify(ctx)
	if err != nil {
		return nil, err
	}
	return &domain.IngressDetail{
		ID:            ing.ID,
		Domain:        ing.Domain,
		Kind:          ing.Kind,
		Operation:     ing.Operation,
		Actor:         ing.Actor,
		Rules:         ing.Rules,
		Authorization: ing.Authorization,
		Errors:        ing.Errors,
		SemanticHash:  ing.SemanticHash,
		Verification:  findVerification(report, id),
		Comments:      comments,
		Blocking:      blockingItems(inbox, id),
	}, nil
}

// ListInbox returns the inbox items that match filter.
func (a *App) ListInbox(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
	ctx = withRequestCache(ctx)
	items, err := a.review.ListInbox(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []domain.InboxItem{}
	}
	return items, nil
}

// GetInbox returns one inbox item.
func (a *App) GetInbox(ctx context.Context, id string) (*domain.InboxItem, error) {
	return a.review.GetInbox(withRequestCache(ctx), id)
}

// ListDecisions returns every decision summary sorted by identifier.
func (a *App) ListDecisions(ctx context.Context) ([]domain.DecisionSummary, error) {
	ctx = withRequestCache(ctx)
	decisions, err := a.review.ListDecisions(ctx)
	if err != nil {
		return nil, err
	}
	inbox, err := a.review.ListInbox(ctx, domain.InboxFilter{})
	if err != nil {
		return nil, err
	}
	blockingSet := blockingTargetSet(inbox)
	out := make([]domain.DecisionSummary, 0, len(decisions))
	for _, d := range decisions {
		out = append(out, domain.DecisionSummary{
			ID:            d.ID,
			Kind:          d.Kind,
			Title:         d.Title,
			Status:        d.Status,
			Rev:           d.Rev,
			SemanticHash:  d.SemanticHash,
			ValidatedHash: d.ValidatedHash,
			Fresh:         decisionFresh(d),
			Blocking:      blockingSet[d.ID],
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// GetDecision returns the detail of a decision record.
func (a *App) GetDecision(ctx context.Context, id string) (*domain.Decision, error) {
	ctx = withRequestCache(ctx)
	d, err := a.review.GetDecision(ctx, id)
	if err != nil {
		return nil, err
	}
	return a.buildDecisionDetail(ctx, *d)
}

func (a *App) buildDecisionDetail(ctx context.Context, d domain.Decision) (*domain.Decision, error) {
	ctx = withRequestCache(ctx)
	comments, err := a.review.ListComments(ctx, domain.CommentFilter{Target: d.ID})
	if err != nil {
		return nil, err
	}
	inbox, err := a.review.ListInbox(ctx, domain.InboxFilter{})
	if err != nil {
		return nil, err
	}
	d.Fresh = decisionFresh(d)
	d.Comments = comments
	d.Blocking = blockingItems(inbox, d.ID)
	d.ReviewDiff = a.computeDecisionReviewDiff(ctx, d)
	return &d, nil
}

// ListComments returns the comments that match filter.
func (a *App) ListComments(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) {
	comments, err := a.review.ListComments(withRequestCache(ctx), filter)
	if err != nil {
		return nil, err
	}
	if comments == nil {
		comments = []domain.Comment{}
	}
	return comments, nil
}

// ListFiles lists regular files in the tropis root.
func (a *App) ListFiles(ctx context.Context) ([]domain.FileEntry, error) {
	ctx = withRequestCache(ctx)
	cfg, err := a.model.Config(ctx)
	if err != nil {
		return nil, err
	}
	files, err := a.files.ListTropis(ctx, cfg.Root)
	if err != nil {
		return nil, err
	}
	if files == nil {
		files = []domain.FileEntry{}
	}
	return files, nil
}

// ReadFile reads one repository file with path confinement.
func (a *App) ReadFile(ctx context.Context, path string) (*domain.FileContent, error) {
	ctx = withRequestCache(ctx)
	if path == "" {
		return nil, domain.ErrMissingPath
	}
	cfg, err := a.model.Config(ctx)
	if err != nil {
		return nil, err
	}
	return a.files.Read(ctx, path, cfg.Root, cfg.Exclude)
}

// Verify recomputes and returns the verification report.
func (a *App) Verify(ctx context.Context) (*domain.VerificationReport, error) {
	report, err := a.trace.Verify(withRequestCache(ctx))
	if err != nil {
		return nil, err
	}
	if report == nil {
		report = &domain.VerificationReport{Documents: []domain.VerificationDocument{}}
	}
	if report.Documents == nil {
		report.Documents = []domain.VerificationDocument{}
	}
	return report, nil
}

// ListDomains returns every bounded domain summary sorted by name.
func (a *App) ListDomains(ctx context.Context) ([]domain.DomainSummary, error) {
	ctx = withRequestCache(ctx)
	snap, err := a.snapshotCached(ctx)
	if err != nil {
		return nil, err
	}
	dependedBy := map[string][]string{}
	for _, d := range snap.DomainDefs {
		for _, dep := range d.DependsOn {
			dependedBy[dep] = append(dependedBy[dep], d.Domain)
		}
	}
	type domainCounts struct {
		total, validated, draft, extracted, deprecated, ingress int
	}
	countsByDomain := make(map[string]*domainCounts, len(snap.DomainDefs))
	getCounts := func(dom string) *domainCounts {
		c := countsByDomain[dom]
		if c == nil {
			c = &domainCounts{}
			countsByDomain[dom] = c
		}
		return c
	}
	for _, r := range snap.Rules {
		c := getCounts(r.Domain)
		c.total++
		switch r.Status {
		case "validated":
			c.validated++
		case "draft":
			c.draft++
		case "extracted":
			c.extracted++
		case "deprecated":
			c.deprecated++
		}
	}
	for _, ing := range snap.Ingresses {
		getCounts(ing.Domain).ingress++
	}
	out := make([]domain.DomainSummary, 0, len(snap.DomainDefs))
	for _, d := range snap.DomainDefs {
		c := countsByDomain[d.Domain]
		s := domain.DomainSummary{
			Domain:        d.Domain,
			Prefix:        d.Prefix,
			Title:         d.Title,
			Description:   d.Description,
			DependsOn:     append([]string(nil), d.DependsOn...),
			DependedBy:    append([]string(nil), dependedBy[d.Domain]...),
			GlossaryCount: len(d.Glossary),
		}
		sort.Strings(s.DependedBy)
		if c != nil {
			s.RulesTotal = c.total
			s.RulesValidated = c.validated
			s.RulesDraft = c.draft
			s.RulesExtracted = c.extracted
			s.RulesDeprecated = c.deprecated
			s.IngressCount = c.ingress
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Domain < out[j].Domain })
	return out, nil
}

// GetDomain returns the detail of one bounded domain.
func (a *App) GetDomain(ctx context.Context, name string) (*domain.DomainDetail, error) {
	ctx = withRequestCache(ctx)
	snap, err := a.snapshotCached(ctx)
	if err != nil {
		return nil, err
	}
	inbox, err := a.review.ListInbox(ctx, domain.InboxFilter{})
	if err != nil {
		return nil, err
	}
	var def *domain.DomainDef
	var dependedBy []string
	for i := range snap.DomainDefs {
		d := &snap.DomainDefs[i]
		if d.Domain == name {
			def = d
		}
		for _, dep := range d.DependsOn {
			if dep == name {
				dependedBy = append(dependedBy, d.Domain)
			}
		}
	}
	if def == nil {
		return nil, domain.Wrap(domain.ErrDomainNotFound, "DOMAIN_NOT_FOUND", "domain "+name+" does not exist")
	}
	sort.Strings(dependedBy)
	blockingSet := blockingTargetSet(inbox)
	rules := make([]domain.RuleSummary, 0)
	ruleLinks := make([]domain.DomainRuleLink, 0)
	for _, r := range snap.Rules {
		if r.Domain != name {
			continue
		}
		rules = append(rules, domain.RuleSummary{
			ID:            r.ID,
			Domain:        r.Domain,
			Title:         r.Title,
			Status:        r.Status,
			Rev:           r.Rev,
			Fresh:         ruleFresh(r),
			SemanticHash:  r.SemanticHash,
			ValidatedHash: r.ValidatedHash,
			GlossaryHash:  r.GlossaryHash,
			Blocking:      blockingSet[r.ID],
		})
		for _, l := range r.Links {
			ruleLinks = append(ruleLinks, domain.DomainRuleLink{
				From: r.ID,
				Type: l.Type,
				To:   l.Target,
			})
		}
	}
	sort.Slice(rules, func(i, j int) bool { return rules[i].ID < rules[j].ID })
	ingresses := make([]domain.IngressSummary, 0)
	for _, ing := range snap.Ingresses {
		if ing.Domain != name {
			continue
		}
		ingresses = append(ingresses, domain.IngressSummary{
			ID:            ing.ID,
			Domain:        ing.Domain,
			Kind:          ing.Kind,
			Operation:     ing.Operation,
			Actor:         ing.Actor,
			SemanticHash:  ing.SemanticHash,
			Rules:         ing.Rules,
			Authorization: ing.Authorization,
		})
	}
	sort.Slice(ingresses, func(i, j int) bool { return ingresses[i].ID < ingresses[j].ID })
	return &domain.DomainDetail{
		Domain:      def.Domain,
		Prefix:      def.Prefix,
		Title:       def.Title,
		Description: def.Description,
		DependsOn:   append([]string(nil), def.DependsOn...),
		DependedBy:  dependedBy,
		Glossary:    append([]domain.Term(nil), def.Glossary...),
		Rules:       rules,
		RuleLinks:   ruleLinks,
		Ingresses:   ingresses,
	}, nil
}

// Report returns the live implementation and test mapping report.
func (a *App) Report(ctx context.Context, id string) (*domain.MappingReport, error) {
	ctx = withRequestCache(ctx)
	rep, err := a.trace.Report(ctx, id)
	if err != nil {
		return nil, err
	}
	if rep == nil {
		rep = &domain.MappingReport{}
	}
	if rep.Rules == nil {
		rep.Rules = []domain.RuleMapping{}
	}
	if rep.Ingresses == nil {
		rep.Ingresses = []domain.IngressMapping{}
	}
	if len(rep.Ingresses) > 0 && a.model != nil {
		if snap, serr := a.snapshotCached(ctx); serr == nil && snap != nil {
			domainByID := make(map[string]string, len(snap.Ingresses))
			for _, ing := range snap.Ingresses {
				domainByID[ing.ID] = ing.Domain
			}
			for i := range rep.Ingresses {
				if rep.Ingresses[i].Domain == "" {
					rep.Ingresses[i].Domain = domainByID[rep.Ingresses[i].ID]
				}
			}
		}
	}
	return rep, nil
}
