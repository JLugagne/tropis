package commands

import (
	"fmt"
	"strings"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

func descriptionToDTO(d *domain.Description) descriptionDTO {
	out := descriptionDTO{
		Kind:          d.Kind,
		ID:            d.ID,
		Title:         d.Title,
		Status:        d.Status,
		Fresh:         d.Fresh,
		Rev:           d.Rev,
		Domain:        d.Domain,
		SemanticHash:  d.SemanticHash,
		GlossaryHash:  d.GlossaryHash,
		ValidatedHash: d.ValidatedHash,
		Units:         d.Units,
		Statement:     d.Statement,
		Interaction:   d.Interaction,
	}
	if out.Units == nil {
		out.Units = map[string]string{}
	}
	for _, t := range d.Terms {
		out.Terms = append(out.Terms, termDTO{Term: t.Term, Definition: t.Definition, Not: stringsOrEmpty(t.Not)})
	}
	for _, i := range d.Invariants {
		out.Invariants = append(out.Invariants, invariantDTO{ID: i.ID, Text: i.Text})
	}
	for _, s := range d.Scenarios {
		out.Scenarios = append(out.Scenarios, scenarioDTO{
			ID: s.ID, Given: s.Given, When: s.When, Then: s.Then, Verify: stringsOrEmpty(s.Verify),
		})
	}
	for _, e := range d.Errors {
		out.Errors = append(out.Errors, errorCaseDTO{
			ID: e.ID, When: e.When, Response: e.Response, Verify: stringsOrEmpty(e.Verify),
		})
	}
	for _, l := range d.Links {
		out.Links = append(out.Links, linkDTO{Type: l.Type, Target: l.Target})
	}
	out.IngressKind = d.IngressKind
	out.Operation = d.Operation
	out.Actor = d.Actor
	out.Rules = d.Rules
	out.Authorization = d.Authorization
	out.IngressErrors = d.IngressErrors
	out.DecisionType = d.DecisionType
	out.Date = d.Date
	out.Context = d.Context
	out.DecisionText = d.DecisionText
	out.Consequences = d.Consequences
	out.Supersedes = d.Supersedes
	for _, a := range d.Alternatives {
		out.Alternatives = append(out.Alternatives, alternativeDTO{Option: a.Option, Reason: a.Reason})
	}
	if d.Inbox != nil {
		it := inboxToDTO(d.Inbox)
		out.Inbox = &it
		if out.Title == "" {
			out.Title = d.Inbox.Title
		}
		if out.Status == "" {
			out.Status = d.Inbox.Status
		}
	}
	return out
}

func checkToDTO(r *domain.CheckReport) checkDTO {
	out := checkDTO{OK: r.OK, Findings: []checkFindingDTO{}}
	for _, f := range r.Findings {
		out.Findings = append(out.Findings, checkFindingDTO{
			File: f.File, Field: f.Field, Code: f.Code, Message: f.Message,
		})
	}
	return out
}

func hashToDTO(h *domain.HashView) hashDTO {
	units := h.Units
	if units == nil {
		units = map[string]string{}
	}
	return hashDTO{ID: h.ID, Kind: h.Kind, Hash: h.Hash, GlossaryHash: h.GlossaryHash, Units: units}
}

func readyToDTO(r *domain.ReadyReport) readyDTO {
	out := readyDTO{
		Ready: r.Ready, Scope: r.Scope,
		Rules: stringsOrEmpty(r.Rules), Reasons: []readyReasonDTO{},
	}
	for _, reason := range r.Reasons {
		out.Reasons = append(out.Reasons, readyReasonDTO{
			Code: reason.Code, Message: reason.Message, Document: reason.Document,
			InboxID: reason.InboxID, Targets: reason.Targets,
		})
	}
	return out
}

func verifyToDTO(r *domain.VerifyReport) verifyDTO {
	out := verifyDTO{
		OK:              r.OK,
		Documents:       []verifyDocumentDTO{},
		Issues:          []verifyIssueDTO{},
		StaleCount:      r.StaleCount,
		MissingCount:    r.MissingCount,
		UnknownCount:    r.UnknownCount,
		MalformedCount:  r.MalformedCount,
		OrphanCount:     r.OrphanCount,
		DeprecatedCount: r.DeprecatedCount,
	}
	for _, d := range r.Documents {
		doc := verifyDocumentDTO{
			ID: d.ID, Kind: d.Kind, Status: d.Status, Rev: d.Rev, Hash: d.Hash, OK: d.OK,
			Rows: []verifyRowDTO{},
		}
		for _, row := range d.Rows {
			rw := verifyRowDTO{
				Document: row.Document, Unit: row.Unit, Kind: row.Kind, Status: row.Status,
				Locations: []locationDTO{}, OldHash: row.OldHash, CurrentHash: row.CurrentHash,
				Required: row.Required,
			}
			for _, l := range row.Locations {
				rw.Locations = append(rw.Locations, locationDTO{File: l.File, Line: l.Line})
			}
			doc.Rows = append(doc.Rows, rw)
		}
		out.Documents = append(out.Documents, doc)
	}
	for _, i := range r.Issues {
		out.Issues = append(out.Issues, verifyIssueDTO{
			Kind: i.Kind, Document: i.Document, Unit: i.Unit, TagKind: i.TagKind,
			File: i.File, Line: i.Line, Target: i.Target,
			OldHash: i.OldHash, CurrentHash: i.CurrentHash, Message: i.Message,
		})
	}
	return out
}

func ackToDTO(r *domain.AckResult) ackDTO {
	out := ackDTO{Target: r.Target, File: r.File, Rewritten: []rewrittenDTO{}, AllCurrent: r.AllCurrent}
	for _, t := range r.Rewritten {
		out.Rewritten = append(out.Rewritten, rewrittenDTO{
			Line: t.Line, Kind: t.Kind, Target: t.Target, OldHash: t.OldHash, NewHash: t.NewHash,
		})
	}
	return out
}

func syncToDTO(r *domain.SyncReport) syncDTO {
	out := syncDTO{
		Stale:        []syncDocumentDTO{},
		Reopened:     []syncDocumentDTO{},
		CreatedInbox: stringsOrEmpty(r.CreatedInbox),
	}
	convert := func(in []domain.SyncDocument) []syncDocumentDTO {
		list := make([]syncDocumentDTO, 0, len(in))
		for _, s := range in {
			list = append(list, syncDocumentDTO{
				ID: s.ID, Kind: s.Kind, Status: s.Status, Reason: s.Reason,
				SemanticHash: s.SemanticHash, ValidatedHash: s.ValidatedHash,
				GlossaryHash: s.GlossaryHash, CurrentGlossaryHash: s.CurrentGlossaryHash,
				Path: s.Path,
			})
		}
		return list
	}
	out.Stale = convert(r.Stale)
	out.Reopened = convert(r.Reopened)
	return out
}

func validateToDTO(r *domain.ValidateResult) validateDTO {
	return validateDTO{
		ID: r.ID, Kind: r.Kind, Status: r.Status, Rev: r.Rev,
		ValidatedHash: r.ValidatedHash, GlossaryHash: r.GlossaryHash,
	}
}

func initToDTO(r *domain.InitReport) initDTO {
	return initDTO{Root: r.Root, Created: stringsOrEmpty(r.Created), Skipped: stringsOrEmpty(r.Skipped)}
}

func skillToDTO(r *domain.SkillReport) skillDTO {
	return skillDTO{Path: r.Path, Written: r.Written, Skipped: r.Skipped}
}

// ---- Markdown renderers ----

func renderDescription(d *domain.Description) string {
	var b strings.Builder
	title := d.Title
	if title == "" {
		title = d.ID
	}
	fmt.Fprintf(&b, "# %s — %s\n\n", d.ID, title)
	kind := d.Kind
	if kind == "" {
		kind = "document"
	}
	fmt.Fprintf(&b, "- Kind: %s\n", kind)
	if d.Domain != "" {
		fmt.Fprintf(&b, "- Domain: %s\n", d.Domain)
	}
	if d.Status != "" {
		fmt.Fprintf(&b, "- Status: %s\n", d.Status)
	}
	if d.Rev > 0 {
		fmt.Fprintf(&b, "- Revision: %d\n", d.Rev)
	}
	if d.Kind == "rule" || d.Kind == "decision" || d.Kind == "ingress" {
		freshness := "stale"
		if d.Fresh {
			freshness = "fresh"
		}
		fmt.Fprintf(&b, "- Freshness: %s\n", freshness)
	}
	if d.SemanticHash != "" {
		fmt.Fprintf(&b, "- Semantic hash: `%s`\n", d.SemanticHash)
	}
	if d.GlossaryHash != "" {
		fmt.Fprintf(&b, "- Glossary hash: `%s`\n", d.GlossaryHash)
	}
	if d.ValidatedHash != "" {
		fmt.Fprintf(&b, "- Validated hash: `%s`\n", d.ValidatedHash)
	}
	if d.Kind == "rule" {
		if d.Statement != "" {
			fmt.Fprintf(&b, "\n## Statement\n\n%s\n", d.Statement)
		}
		if len(d.Terms) > 0 {
			b.WriteString("\n## Terms\n\n")
			for _, t := range d.Terms {
				fmt.Fprintf(&b, "- **%s**: %s", t.Term, t.Definition)
				if len(t.Not) > 0 {
					fmt.Fprintf(&b, " (not: %s)", strings.Join(t.Not, ", "))
				}
				b.WriteString("\n")
			}
		}
		if len(d.Invariants) > 0 {
			b.WriteString("\n## Invariants\n\n")
			for _, inv := range d.Invariants {
				fmt.Fprintf(&b, "- `%s` %s\n", inv.ID, inv.Text)
			}
		}
		if len(d.Scenarios) > 0 {
			b.WriteString("\n## Scenarios\n\n")
			for _, s := range d.Scenarios {
				fmt.Fprintf(&b, "### %s\n\n- Given: %s\n- When: %s\n- Then: %s\n", s.ID, s.Given, s.When, s.Then)
				if len(s.Verify) > 0 {
					fmt.Fprintf(&b, "- Verify: %s\n", strings.Join(s.Verify, ", "))
				}
				b.WriteString("\n")
			}
		}
		if len(d.Errors) > 0 {
			b.WriteString("\n## Errors\n\n")
			for _, e := range d.Errors {
				fmt.Fprintf(&b, "### %s\n\n- When: %s\n- Response: %s\n", e.ID, e.When, e.Response)
				if len(e.Verify) > 0 {
					fmt.Fprintf(&b, "- Verify: %s\n", strings.Join(e.Verify, ", "))
				}
				b.WriteString("\n")
			}
		}
		if len(d.Links) > 0 {
			b.WriteString("\n## Links\n\n")
			for _, l := range d.Links {
				fmt.Fprintf(&b, "- %s: %s\n", l.Type, l.Target)
			}
		}
		if d.Interaction != "" {
			fmt.Fprintf(&b, "\n## Interaction\n\n```\n%s\n```\n", d.Interaction)
		}
	}
	if d.Kind == "ingress" {
		fmt.Fprintf(&b, "\n- Ingress kind: %s\n- Operation: %s\n- Actor: %s\n", d.IngressKind, d.Operation, d.Actor)
		if len(d.Rules) > 0 {
			fmt.Fprintf(&b, "- Rules: %s\n", strings.Join(d.Rules, ", "))
		}
		if len(d.Authorization) > 0 {
			fmt.Fprintf(&b, "- Authorization: %s\n", strings.Join(d.Authorization, ", "))
		}
		if len(d.IngressErrors) > 0 {
			fmt.Fprintf(&b, "- Errors: %s\n", strings.Join(d.IngressErrors, ", "))
		}
	}
	if d.Kind == "decision" {
		fmt.Fprintf(&b, "\n- Decision kind: %s\n- Date: %s\n", d.DecisionType, d.Date)
		if d.Context != "" {
			fmt.Fprintf(&b, "\n## Context\n\n%s\n", d.Context)
		}
		if d.DecisionText != "" {
			fmt.Fprintf(&b, "\n## Decision\n\n%s\n", d.DecisionText)
		}
		if d.Consequences != "" {
			fmt.Fprintf(&b, "\n## Consequences\n\n%s\n", d.Consequences)
		}
		if len(d.Alternatives) > 0 {
			b.WriteString("\n## Alternatives\n\n")
			for _, a := range d.Alternatives {
				fmt.Fprintf(&b, "- %s: %s\n", a.Option, a.Reason)
			}
		}
		if len(d.Links) > 0 {
			b.WriteString("\n## Links\n\n")
			for _, l := range d.Links {
				fmt.Fprintf(&b, "- %s: %s\n", l.Type, l.Target)
			}
		}
		if d.Supersedes != "" {
			fmt.Fprintf(&b, "\n- Supersedes: %s\n", d.Supersedes)
		}
	}
	if d.Inbox != nil {
		b.WriteString("\n")
		b.WriteString(renderInboxMarkdown(d.Inbox))
	}
	return b.String()
}

func renderCheck(r *domain.CheckReport) string {
	var b strings.Builder
	b.WriteString("# Specification check\n\n")
	if r.OK {
		b.WriteString("The specification check found no problem.\n")
		return b.String()
	}
	fmt.Fprintf(&b, "The specification check found %d problem(s).\n\n", len(r.Findings))
	for _, f := range r.Findings {
		loc := f.File
		if f.Field != "" {
			loc += " [" + f.Field + "]"
		}
		fmt.Fprintf(&b, "- %s (%s): %s\n", loc, f.Code, f.Message)
	}
	return b.String()
}

func renderReady(r *domain.ReadyReport) string {
	var b strings.Builder
	b.WriteString("# Readiness report\n\n")
	if r.Ready {
		fmt.Fprintf(&b, "The scope %s is ready.\n", r.Scope)
	} else {
		fmt.Fprintf(&b, "The scope %s is not ready.\n", r.Scope)
	}
	if len(r.Rules) > 0 {
		fmt.Fprintf(&b, "\n## Rules\n\n")
		for _, id := range r.Rules {
			fmt.Fprintf(&b, "- %s\n", id)
		}
	}
	if len(r.Reasons) > 0 {
		b.WriteString("\n## Reasons\n\n")
		for _, reason := range r.Reasons {
			fmt.Fprintf(&b, "- (%s)", reason.Code)
			if reason.Document != "" {
				fmt.Fprintf(&b, " %s", reason.Document)
			}
			if reason.InboxID != "" {
				fmt.Fprintf(&b, " %s", reason.InboxID)
			}
			fmt.Fprintf(&b, ": %s\n", reason.Message)
		}
	}
	return b.String()
}

func renderVerify(r *domain.VerifyReport) string {
	var b strings.Builder
	b.WriteString("# Verification report\n\n")
	status := "passed"
	if !r.OK {
		status = "failed"
	}
	fmt.Fprintf(&b, "Verification %s.\n\n", status)
	fmt.Fprintf(&b, "- Stale: %d\n- Missing: %d\n- Unknown: %d\n- Malformed: %d\n- Orphan: %d\n- Deprecated: %d\n",
		r.StaleCount, r.MissingCount, r.UnknownCount, r.MalformedCount, r.OrphanCount, r.DeprecatedCount)
	for _, d := range r.Documents {
		fmt.Fprintf(&b, "\n## %s (%s)\n\n", d.ID, d.Status)
		for _, row := range d.Rows {
			loc := ""
			if len(row.Locations) > 0 {
				loc = fmt.Sprintf(" — %s:%d", row.Locations[0].File, row.Locations[0].Line)
			}
			fmt.Fprintf(&b, "- %s %s: %s%s\n", row.Kind, row.Unit, row.Status, loc)
		}
	}
	if len(r.Issues) > 0 {
		b.WriteString("\n## Issues\n\n")
		for _, i := range r.Issues {
			fmt.Fprintf(&b, "- %s %s %s:%d: %s\n", i.Kind, i.Target, i.File, i.Line, i.Message)
		}
	}
	return b.String()
}

func renderHash(h *domain.HashView) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", h.ID)
	fmt.Fprintf(&b, "- Kind: %s\n- Hash: `%s`\n", h.Kind, h.Hash)
	if h.GlossaryHash != "" {
		fmt.Fprintf(&b, "- Glossary hash: `%s`\n", h.GlossaryHash)
	}
	if len(h.Units) > 0 {
		b.WriteString("\n## Units\n\n")
		keys := make([]string, 0, len(h.Units))
		for k := range h.Units {
			keys = append(keys, k)
		}
		sortStrings(keys)
		for _, k := range keys {
			fmt.Fprintf(&b, "- %s: `%s`\n", k, h.Units[k])
		}
	}
	return b.String()
}

func sortStrings(in []string) {
	for i := 1; i < len(in); i++ {
		for j := i; j > 0 && in[j] < in[j-1]; j-- {
			in[j], in[j-1] = in[j-1], in[j]
		}
	}
}

func renderSync(r *domain.SyncReport) string {
	var b strings.Builder
	b.WriteString("# Synchronization report\n\n")
	if len(r.Stale) == 0 {
		b.WriteString("No stale document.\n")
	}
	if len(r.Stale) > 0 {
		b.WriteString("## Stale documents\n\n")
		for _, s := range r.Stale {
			fmt.Fprintf(&b, "- %s (%s): %s\n", s.ID, s.Kind, s.Reason)
		}
	}
	if len(r.Reopened) > 0 {
		b.WriteString("\n## Reopened documents\n\n")
		for _, s := range r.Reopened {
			fmt.Fprintf(&b, "- %s (%s): status %s\n", s.ID, s.Kind, s.Status)
		}
	}
	if len(r.CreatedInbox) > 0 {
		b.WriteString("\n## Created inbox items\n\n")
		for _, id := range r.CreatedInbox {
			fmt.Fprintf(&b, "- %s\n", id)
		}
	}
	return b.String()
}

func renderInboxMarkdown(it *domain.InboxItem) string {
	var b strings.Builder
	status := it.Status
	if it.Blocking {
		status += ", blocking"
	}
	fmt.Fprintf(&b, "## %s — %s\n\n", it.ID, it.Title)
	fmt.Fprintf(&b, "- Kind: %s\n- Status: %s\n- Targets: %s\n- Opened by: %s\n- Assigned to: %s\n",
		it.Kind, status, strings.Join(it.Targets, ", "), it.OpenedBy, it.AssignedTo)
	if it.Severity != "" {
		fmt.Fprintf(&b, "- Severity: %s\n", it.Severity)
	}
	if it.Decision != nil {
		fmt.Fprintf(&b, "- Decision: %s\n", *it.Decision)
	}
	if len(it.Evidence) > 0 {
		b.WriteString("\n### Evidence\n\n")
		for _, e := range it.Evidence {
			fmt.Fprintf(&b, "- %s\n", e)
		}
	}
	if len(it.Options) > 0 {
		b.WriteString("\n### Options\n\n")
		for _, o := range it.Options {
			fmt.Fprintf(&b, "- **%s**: %s", o.ID, o.Text)
			if o.Consequence != "" {
				fmt.Fprintf(&b, " — %s", o.Consequence)
			}
			if o.Recommended {
				b.WriteString(" (recommended)")
			}
			b.WriteString("\n")
		}
	}
	if len(it.Thread) > 0 {
		b.WriteString("\n### Thread\n\n")
		for _, t := range it.Thread {
			fmt.Fprintf(&b, "- **%s** (%s): %s\n", t.By, formatTime(t.At), t.Text)
		}
	}
	if it.Resolution != nil {
		fmt.Fprintf(&b, "\n- Resolution: %s %s\n", it.Resolution.Action, it.Resolution.Ref)
	}
	return b.String()
}

func renderInboxMarkdownList(items []domain.InboxItem) string {
	if len(items) == 0 {
		return "No inbox item.\n"
	}
	var b strings.Builder
	b.WriteString("# Inbox\n\n")
	for i := range items {
		it := &items[i]
		blocking := ""
		if it.Blocking {
			blocking = " blocking"
		}
		fmt.Fprintf(&b, "- %s [%s%s] %s (assigned to %s)\n", it.ID, it.Status, blocking, it.Title, it.AssignedTo)
	}
	return b.String()
}

func renderCommentMarkdownList(items []domain.Comment) string {
	if len(items) == 0 {
		return "No comment.\n"
	}
	var b strings.Builder
	b.WriteString("# Comments\n\n")
	for i := range items {
		c := &items[i]
		fmt.Fprintf(&b, "## %s — %s\n\n- Status: %s\n- Author: %s\n- At: %s\n\n%s\n",
			c.ID, c.Target, c.Status, c.Author, formatTime(c.At), c.Text)
		for _, r := range c.Replies {
			fmt.Fprintf(&b, "- **%s** (%s): %s\n", r.By, formatTime(r.At), r.Text)
		}
		b.WriteString("\n")
	}
	return b.String()
}
