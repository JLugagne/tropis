package http

import (
	"time"

	"github.com/JLugagne/tropis/internal/web/domain"
	v1 "github.com/JLugagne/tropis/pkg/web/http/v1"
)

func ts(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func toTerms(in []domain.Term) []v1.Term {
	if len(in) == 0 {
		return nil
	}
	out := make([]v1.Term, 0, len(in))
	for _, term := range in {
		out = append(out, v1.Term{
			Term:       term.Term,
			Definition: term.Definition,
			Not:        append([]string(nil), term.Not...),
		})
	}
	return out
}

func toLinks(in []domain.Link) []v1.Link {
	if len(in) == 0 {
		return nil
	}
	out := make([]v1.Link, 0, len(in))
	for _, link := range in {
		out = append(out, v1.Link{Type: link.Type, Target: link.Target})
	}
	return out
}

func toInvariants(in []domain.Invariant) []v1.Invariant {
	if len(in) == 0 {
		return nil
	}
	out := make([]v1.Invariant, 0, len(in))
	for _, inv := range in {
		out = append(out, v1.Invariant{
			ID: inv.ID, Text: inv.Text,
			Verify: append([]string(nil), inv.Verify...),
		})
	}
	return out
}

func toScenarios(in []domain.Scenario) []v1.Scenario {
	if len(in) == 0 {
		return nil
	}
	out := make([]v1.Scenario, 0, len(in))
	for _, sc := range in {
		out = append(out, v1.Scenario{
			ID: sc.ID, Given: sc.Given, When: sc.When, Then: sc.Then,
			Verify: append([]string(nil), sc.Verify...),
		})
	}
	return out
}

func toErrorCases(in []domain.ErrorCase) []v1.ErrorCase {
	if len(in) == 0 {
		return nil
	}
	out := make([]v1.ErrorCase, 0, len(in))
	for _, ec := range in {
		out = append(out, v1.ErrorCase{
			ID: ec.ID, When: ec.When, Response: ec.Response,
			Verify: append([]string(nil), ec.Verify...),
		})
	}
	return out
}

func toAlternatives(in []domain.Alternative) []v1.Alternative {
	if len(in) == 0 {
		return nil
	}
	out := make([]v1.Alternative, 0, len(in))
	for _, alt := range in {
		out = append(out, v1.Alternative{Option: alt.Option, Reason: alt.Reason})
	}
	return out
}

func toComments(in []domain.Comment) []v1.Comment {
	out := make([]v1.Comment, 0, len(in))
	for _, c := range in {
		out = append(out, toComment(c))
	}
	return out
}

func toComment(c domain.Comment) v1.Comment {
	var replies []v1.CommentReply
	if len(c.Replies) > 0 {
		replies = make([]v1.CommentReply, 0, len(c.Replies))
		for _, reply := range c.Replies {
			replies = append(replies, v1.CommentReply{
				By: reply.By, At: ts(reply.At), Text: reply.Text,
			})
		}
	}
	return v1.Comment{
		ID:      c.ID,
		Target:  c.Target,
		Author:  c.Author,
		At:      ts(c.At),
		Text:    c.Text,
		Status:  c.Status,
		Replies: replies,
	}
}

func toReviewDiff(in *domain.ReviewDiff) *v1.ReviewDiff {
	if in == nil {
		return nil
	}
	out := &v1.ReviewDiff{
		BaseCommit:   in.BaseCommit,
		BaseAt:       in.BaseAt,
		BaseStatus:   in.BaseStatus,
		BaseRev:      in.BaseRev,
		BaseHash:     in.BaseHash,
		AddedTerms:   append([]string(nil), in.AddedTerms...),
		RemovedTerms: append([]string(nil), in.RemovedTerms...),
		AddedLinks:   toLinks(in.AddedLinks),
		RemovedLinks: toLinks(in.RemovedLinks),
		UnifiedDiff:  in.UnifiedDiff,
	}
	if len(in.Fields) > 0 {
		out.Fields = make(map[string]v1.TextDiff, len(in.Fields))
		for k, f := range in.Fields {
			out.Fields[k] = v1.TextDiff{
				Status: f.Status,
				Before: f.Before,
				After:  f.After,
			}
		}
	}
	if len(in.Units) > 0 {
		out.Units = make([]v1.UnitDiff, 0, len(in.Units))
		for _, u := range in.Units {
			out.Units = append(out.Units, v1.UnitDiff{
				ID:             u.ID,
				Kind:           u.Kind,
				Status:         u.Status,
				BeforeText:     u.BeforeText,
				AfterText:      u.AfterText,
				BeforeGiven:    u.BeforeGiven,
				AfterGiven:     u.AfterGiven,
				BeforeWhen:     u.BeforeWhen,
				AfterWhen:      u.AfterWhen,
				BeforeThen:     u.BeforeThen,
				AfterThen:      u.AfterThen,
				BeforeResponse: u.BeforeResponse,
				AfterResponse:  u.AfterResponse,
			})
		}
	}
	return out
}

func toBlocking(in []domain.InboxReference) []v1.InboxReference {
	if len(in) == 0 {
		return nil
	}
	out := make([]v1.InboxReference, 0, len(in))
	for _, ref := range in {
		out = append(out, v1.InboxReference{
			ID: ref.ID, Title: ref.Title, Status: ref.Status, Blocking: ref.Blocking,
		})
	}
	return out
}

func toVerificationDocument(doc *domain.VerificationDocument) *v1.VerificationDocument {
	if doc == nil {
		return nil
	}
	var rows []v1.VerificationRow
	if len(doc.Rows) > 0 {
		rows = make([]v1.VerificationRow, 0, len(doc.Rows))
		for _, row := range doc.Rows {
			var locations []v1.TagLocation
			if len(row.Locations) > 0 {
				locations = make([]v1.TagLocation, 0, len(row.Locations))
				for _, loc := range row.Locations {
					locations = append(locations, v1.TagLocation{File: loc.File, Line: loc.Line})
				}
			}
			rows = append(rows, v1.VerificationRow{
				Document:    row.Document,
				Unit:        row.Unit,
				Kind:        row.Kind,
				Status:      row.Status,
				Locations:   locations,
				OldHash:     row.OldHash,
				CurrentHash: row.CurrentHash,
				Required:    row.Required,
			})
		}
	}
	return &v1.VerificationDocument{
		ID:     doc.ID,
		Kind:   doc.Kind,
		Status: doc.Status,
		Rev:    doc.Rev,
		Hash:   doc.Hash,
		Rows:   rows,
		OK:     doc.OK,
	}
}

func toVerificationReport(report *domain.VerificationReport) v1.VerificationReport {
	out := v1.VerificationReport{
		OK:              report.OK,
		Documents:       make([]v1.VerificationDocument, 0, len(report.Documents)),
		StaleCount:      report.StaleCount,
		MissingCount:    report.MissingCount,
		UnknownCount:    report.UnknownCount,
		MalformedCount:  report.MalformedCount,
		OrphanCount:     report.OrphanCount,
		DeprecatedCount: report.DeprecatedCount,
	}
	for i := range report.Documents {
		out.Documents = append(out.Documents, *toVerificationDocument(&report.Documents[i]))
	}
	if len(report.Issues) > 0 {
		out.Issues = make([]v1.VerificationIssue, 0, len(report.Issues))
		for _, issue := range report.Issues {
			out.Issues = append(out.Issues, v1.VerificationIssue{
				Kind:        issue.Kind,
				Document:    issue.Document,
				Unit:        issue.Unit,
				TagKind:     issue.TagKind,
				File:        issue.File,
				Line:        issue.Line,
				Target:      issue.Target,
				OldHash:     issue.OldHash,
				CurrentHash: issue.CurrentHash,
				Message:     issue.Message,
			})
		}
	}
	return out
}

func toRuleSummary(r domain.RuleSummary) v1.RuleSummary {
	return v1.RuleSummary{
		ID:            r.ID,
		Domain:        r.Domain,
		Title:         r.Title,
		Status:        r.Status,
		Rev:           r.Rev,
		Fresh:         r.Fresh,
		SemanticHash:  r.SemanticHash,
		ValidatedHash: r.ValidatedHash,
		GlossaryHash:  r.GlossaryHash,
		Blocking:      r.Blocking,
	}
}

func toRuleDetail(r *domain.RuleDetail) v1.RuleDetail {
	return v1.RuleDetail{
		ID:            r.ID,
		Domain:        r.Domain,
		Title:         r.Title,
		Status:        r.Status,
		Rev:           r.Rev,
		Fresh:         r.Fresh,
		SemanticHash:  r.SemanticHash,
		ValidatedHash: r.ValidatedHash,
		GlossaryHash:  r.GlossaryHash,
		Statement:     r.Statement,
		Terms:         toTerms(r.Terms),
		Invariants:    toInvariants(r.Invariants),
		Scenarios:     toScenarios(r.Scenarios),
		Errors:        toErrorCases(r.Errors),
		Links:         toLinks(r.Links),
		Interaction:   r.Interaction,
		UnitHashes:    r.UnitHashes,
		Verification:  toVerificationDocument(r.Verification),
		Comments:      toComments(r.Comments),
		Blocking:      toBlocking(r.Blocking),
		ReviewDiff:    toReviewDiff(r.ReviewDiff),
	}
}

func toIngressSummary(in domain.IngressSummary) v1.IngressSummary {
	return v1.IngressSummary{
		ID:            in.ID,
		Domain:        in.Domain,
		Kind:          in.Kind,
		Operation:     in.Operation,
		Actor:         in.Actor,
		SemanticHash:  in.SemanticHash,
		Rules:         append([]string(nil), in.Rules...),
		Authorization: append([]string(nil), in.Authorization...),
	}
}

func toIngressDetail(in *domain.IngressDetail) v1.IngressDetail {
	return v1.IngressDetail{
		ID:            in.ID,
		Domain:        in.Domain,
		Kind:          in.Kind,
		Operation:     in.Operation,
		Actor:         in.Actor,
		Rules:         append([]string(nil), in.Rules...),
		Authorization: append([]string(nil), in.Authorization...),
		Errors:        append([]string(nil), in.Errors...),
		SemanticHash:  in.SemanticHash,
		Verification:  toVerificationDocument(in.Verification),
		Comments:      toComments(in.Comments),
		Blocking:      toBlocking(in.Blocking),
	}
}

func toDecisionSummary(d domain.DecisionSummary) v1.DecisionSummary {
	return v1.DecisionSummary{
		ID:            d.ID,
		Kind:          d.Kind,
		Title:         d.Title,
		Status:        d.Status,
		Rev:           d.Rev,
		SemanticHash:  d.SemanticHash,
		ValidatedHash: d.ValidatedHash,
		Fresh:         d.Fresh,
		Blocking:      d.Blocking,
	}
}

func toDecision(d *domain.Decision) v1.Decision {
	return v1.Decision{
		ID:            d.ID,
		Kind:          d.Kind,
		Title:         d.Title,
		Status:        d.Status,
		Date:          d.Date,
		Rev:           d.Rev,
		ValidatedHash: d.ValidatedHash,
		Context:       d.Context,
		Decision:      d.Decision,
		Consequences:  d.Consequences,
		Alternatives:  toAlternatives(d.Alternatives),
		Links:         toLinks(d.Links),
		Supersedes:    d.Supersedes,
		SemanticHash:  d.SemanticHash,
		Fresh:         d.Fresh,
		Comments:      toComments(d.Comments),
		Blocking:      toBlocking(d.Blocking),
		ReviewDiff:    toReviewDiff(d.ReviewDiff),
	}
}

func toInboxItem(item *domain.InboxItem) v1.InboxItem {
	out := v1.InboxItem{
		ID:         item.ID,
		Kind:       item.Kind,
		Target:     make([]string, 0, len(item.Target)),
		Status:     item.Status,
		Blocking:   item.Blocking,
		OpenedBy:   item.OpenedBy,
		AssignedTo: item.AssignedTo,
		Severity:   item.Severity,
		Title:      item.Title,
		Evidence:   append([]string(nil), item.Evidence...),
	}
	out.Target = append(out.Target, item.Target...)
	if item.Decision != nil {
		v := *item.Decision
		out.Decision = &v
	}
	if len(item.Options) > 0 {
		out.Options = make([]v1.InboxOption, 0, len(item.Options))
		for _, option := range item.Options {
			out.Options = append(out.Options, v1.InboxOption{
				ID: option.ID, Text: option.Text, Consequence: option.Consequence, Recommended: option.Recommended,
			})
		}
	}
	if len(item.Thread) > 0 {
		out.Thread = make([]v1.ThreadEntry, 0, len(item.Thread))
		for _, entry := range item.Thread {
			out.Thread = append(out.Thread, v1.ThreadEntry{
				By: entry.By, At: ts(entry.At), Text: entry.Text,
			})
		}
	}
	if item.Resolution != nil {
		out.Resolution = &v1.Resolution{Action: item.Resolution.Action, Ref: item.Resolution.Ref}
	}
	return out
}

func toFileEntry(entry domain.FileEntry) v1.FileEntry {
	return v1.FileEntry{Path: entry.Path, Kind: entry.Kind, Editable: entry.Editable}
}

func toFileContent(c *domain.FileContent) v1.FileContent {
	return v1.FileContent{
		Path:     c.Path,
		Content:  c.Content,
		ETag:     c.ETag,
		Kind:     c.Kind,
		Editable: c.Editable,
	}
}

func toFileSaveResponse(r *domain.FileSaveResult) v1.FileSaveResponse {
	return v1.FileSaveResponse{Path: r.Path, Content: r.Content, ETag: r.ETag}
}

func toOverview(o *domain.Overview) v1.Overview {
	return v1.Overview{
		Domains: o.Domains,
		Rules: v1.RuleCounts{
			Total:      o.Rules.Total,
			Validated:  o.Rules.Validated,
			Draft:      o.Rules.Draft,
			Extracted:  o.Rules.Extracted,
			Deprecated: o.Rules.Deprecated,
		},
		Ingress: o.Ingress,
		Inbox: v1.InboxCounts{
			Total:    o.Inbox.Total,
			Open:     o.Inbox.Open,
			Answered: o.Inbox.Answered,
			Resolved: o.Inbox.Resolved,
			Wontfix:  o.Inbox.Wontfix,
			Blocking: o.Inbox.Blocking,
		},
		Decisions: v1.DecisionCounts{
			Total:      o.Decisions.Total,
			Proposed:   o.Decisions.Proposed,
			Accepted:   o.Decisions.Accepted,
			Rejected:   o.Decisions.Rejected,
			Superseded: o.Decisions.Superseded,
			Draft:      o.Decisions.Draft,
		},
		Verification: v1.VerificationCounts{
			OK:         o.Verification.OK,
			Stale:      o.Verification.Stale,
			Missing:    o.Verification.Missing,
			Unknown:    o.Verification.Unknown,
			Malformed:  o.Verification.Malformed,
			Orphans:    o.Verification.Orphans,
			Deprecated: o.Verification.Deprecated,
		},
		Comments: v1.CommentCounts{
			Total:    o.Comments.Total,
			Open:     o.Comments.Open,
			Resolved: o.Comments.Resolved,
		},
	}
}

func toDomainSummaries(in []domain.DomainSummary) []v1.DomainSummary {
	out := make([]v1.DomainSummary, 0, len(in))
	for _, d := range in {
		out = append(out, v1.DomainSummary{
			Domain:          d.Domain,
			Prefix:          d.Prefix,
			Title:           d.Title,
			Description:     d.Description,
			DependsOn:       append([]string(nil), d.DependsOn...),
			DependedBy:      append([]string(nil), d.DependedBy...),
			GlossaryCount:   d.GlossaryCount,
			RulesTotal:      d.RulesTotal,
			RulesValidated:  d.RulesValidated,
			RulesDraft:      d.RulesDraft,
			RulesExtracted:  d.RulesExtracted,
			RulesDeprecated: d.RulesDeprecated,
			IngressCount:    d.IngressCount,
		})
	}
	return out
}

func toDomainDetail(d *domain.DomainDetail) v1.DomainDetail {
	glossary := toTerms(d.Glossary)
	if glossary == nil {
		glossary = []v1.Term{}
	}
	rules := make([]v1.RuleSummary, 0, len(d.Rules))
	for _, r := range d.Rules {
		rules = append(rules, toRuleSummary(r))
	}
	ruleLinks := make([]v1.DomainRuleLink, 0, len(d.RuleLinks))
	for _, l := range d.RuleLinks {
		ruleLinks = append(ruleLinks, v1.DomainRuleLink{From: l.From, Type: l.Type, To: l.To})
	}
	ingresses := make([]v1.IngressSummary, 0, len(d.Ingresses))
	for _, ing := range d.Ingresses {
		ingresses = append(ingresses, toIngressSummary(ing))
	}
	return v1.DomainDetail{
		Domain:      d.Domain,
		Prefix:      d.Prefix,
		Title:       d.Title,
		Description: d.Description,
		DependsOn:   append([]string(nil), d.DependsOn...),
		DependedBy:  append([]string(nil), d.DependedBy...),
		Glossary:    glossary,
		Rules:       rules,
		RuleLinks:   ruleLinks,
		Ingresses:   ingresses,
	}
}

func toTagUsages(in []domain.TagUsage) []v1.TagUsage {
	out := make([]v1.TagUsage, 0, len(in))
	for _, t := range in {
		out = append(out, v1.TagUsage{
			Kind:        t.Kind,
			File:        t.File,
			Line:        t.Line,
			Status:      t.Status,
			Hash:        t.Hash,
			CurrentHash: t.CurrentHash,
		})
	}
	return out
}

func toMappingReport(rep *domain.MappingReport) v1.MappingReport {
	rules := make([]v1.RuleMapping, 0, len(rep.Rules))
	for _, r := range rep.Rules {
		units := make([]v1.UnitMapping, 0, len(r.Units))
		for _, u := range r.Units {
			units = append(units, v1.UnitMapping{
				ID:          u.ID,
				Suffix:      u.Suffix,
				Kind:        u.Kind,
				Description: u.Description,
				Verify:      append([]string(nil), u.Verify...),
				Hash:        u.Hash,
				Tags:        toTagUsages(u.Tags),
			})
		}
		rules = append(rules, v1.RuleMapping{
			ID:        r.ID,
			Domain:    r.Domain,
			Title:     r.Title,
			Status:    r.Status,
			Rev:       r.Rev,
			Traceable: r.Traceable,
			Hash:      r.Hash,
			Ingresses: append([]string(nil), r.Ingresses...),
			Tags:      toTagUsages(r.Tags),
			Units:     units,
		})
	}
	ingresses := make([]v1.IngressMapping, 0, len(rep.Ingresses))
	for _, ing := range rep.Ingresses {
		ingresses = append(ingresses, v1.IngressMapping{
			ID:          ing.ID,
			Domain:      ing.Domain,
			IngressKind: ing.IngressKind,
			Operation:   ing.Operation,
			Actor:       ing.Actor,
			Status:      ing.Status,
			Hash:        ing.Hash,
			Rules:       append([]string(nil), ing.Rules...),
			Tags:        toTagUsages(ing.Tags),
		})
	}
	return v1.MappingReport{Rules: rules, Ingresses: ingresses}
}
