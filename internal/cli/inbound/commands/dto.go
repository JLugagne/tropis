package commands

import (
	"time"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

// DTOs use stable snake_case names and are the documented compact JSON output
// of each command.

type termDTO struct {
	Term       string   `json:"term"`
	Definition string   `json:"definition"`
	Not        []string `json:"not"`
}

type linkDTO struct {
	Type   string `json:"type"`
	Target string `json:"target"`
}

type invariantDTO struct {
	ID     string   `json:"id"`
	Text   string   `json:"text"`
	Verify []string `json:"verify,omitempty"`
}

type scenarioDTO struct {
	ID     string   `json:"id"`
	Given  string   `json:"given"`
	When   string   `json:"when"`
	Then   string   `json:"then"`
	Verify []string `json:"verify"`
}

type errorCaseDTO struct {
	ID       string   `json:"id"`
	When     string   `json:"when"`
	Response string   `json:"response"`
	Verify   []string `json:"verify"`
}

type alternativeDTO struct {
	Option string `json:"option"`
	Reason string `json:"reason"`
}

type descriptionDTO struct {
	Kind              string            `json:"kind"`
	ID                string            `json:"id"`
	Title             string            `json:"title,omitempty"`
	Status            string            `json:"status,omitempty"`
	File              string            `json:"file,omitempty"`
	Fresh             bool              `json:"fresh"`
	Rev               int               `json:"rev,omitempty"`
	Domain            string            `json:"domain,omitempty"`
	DomainPrefix      string            `json:"domain_prefix,omitempty"`
	DomainDescription string            `json:"domain_description,omitempty"`
	DomainDependsOn   []string          `json:"depends_on,omitempty"`
	SemanticHash      string            `json:"semantic_hash"`
	GlossaryHash      string            `json:"glossary_hash,omitempty"`
	ValidatedHash     string            `json:"validated_hash,omitempty"`
	Units             map[string]string `json:"units"`
	Statement         string            `json:"statement,omitempty"`
	Terms             []termDTO         `json:"terms,omitempty"`
	Invariants        []invariantDTO    `json:"invariants,omitempty"`
	Scenarios         []scenarioDTO     `json:"scenarios,omitempty"`
	Errors            []errorCaseDTO    `json:"errors,omitempty"`
	Links             []linkDTO         `json:"links,omitempty"`
	Interaction       string            `json:"interaction,omitempty"`
	IngressKind       string            `json:"ingress_kind,omitempty"`
	Operation         string            `json:"operation,omitempty"`
	Actor             string            `json:"actor,omitempty"`
	Rules             []string          `json:"rules,omitempty"`
	Authorization     []string          `json:"authorization,omitempty"`
	IngressErrors     []string          `json:"ingress_errors,omitempty"`
	DecisionType      string            `json:"decision_kind,omitempty"`
	Date              string            `json:"date,omitempty"`
	Context           string            `json:"context,omitempty"`
	DecisionText      string            `json:"decision,omitempty"`
	Consequences      string            `json:"consequences,omitempty"`
	Alternatives      []alternativeDTO  `json:"alternatives,omitempty"`
	Supersedes        string            `json:"supersedes,omitempty"`
	Inbox             *inboxDTO         `json:"inbox,omitempty"`
}

type listItemDTO struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Title  string `json:"title,omitempty"`
	Status string `json:"status,omitempty"`
	Domain string `json:"domain,omitempty"`
	File   string `json:"file,omitempty"`
}

type glossaryDTO struct {
	Domain       string    `json:"domain"`
	Title        string    `json:"title,omitempty"`
	Description  string    `json:"description,omitempty"`
	File         string    `json:"file,omitempty"`
	GlossaryFile string    `json:"glossary_file,omitempty"`
	Terms        []termDTO `json:"terms"`
}

type checkFindingDTO struct {
	File    string `json:"file"`
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type checkDTO struct {
	OK       bool              `json:"ok"`
	Findings []checkFindingDTO `json:"findings"`
	Warnings []checkFindingDTO `json:"warnings"`
}

type hashDTO struct {
	ID           string            `json:"id"`
	Kind         string            `json:"kind"`
	Hash         string            `json:"hash"`
	GlossaryHash string            `json:"glossary_hash,omitempty"`
	Units        map[string]string `json:"units"`
}

type readyReasonDTO struct {
	Code     string   `json:"code"`
	Message  string   `json:"message"`
	Document string   `json:"document,omitempty"`
	InboxID  string   `json:"inbox_id,omitempty"`
	Targets  []string `json:"targets,omitempty"`
}

type readyDTO struct {
	Ready   bool             `json:"ready"`
	Scope   string           `json:"scope"`
	Rules   []string         `json:"rules"`
	Reasons []readyReasonDTO `json:"reasons"`
}

type locationDTO struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

type verifyRowDTO struct {
	Document    string        `json:"document"`
	Unit        string        `json:"unit"`
	Kind        string        `json:"kind"`
	Status      string        `json:"status"`
	Locations   []locationDTO `json:"locations"`
	OldHash     string        `json:"old_hash"`
	CurrentHash string        `json:"current_hash"`
	Required    bool          `json:"required"`
}

type verifyDocumentDTO struct {
	ID     string         `json:"id"`
	Kind   string         `json:"kind"`
	Status string         `json:"status"`
	Rev    int            `json:"rev"`
	Hash   string         `json:"hash"`
	OK     bool           `json:"ok"`
	Rows   []verifyRowDTO `json:"rows"`
}

type verifyIssueDTO struct {
	Kind        string `json:"kind"`
	Document    string `json:"document"`
	Unit        string `json:"unit"`
	TagKind     string `json:"tag_kind"`
	File        string `json:"file"`
	Line        int    `json:"line"`
	Target      string `json:"target"`
	OldHash     string `json:"old_hash"`
	CurrentHash string `json:"current_hash"`
	Message     string `json:"message"`
}

type verifyDTO struct {
	OK              bool                `json:"ok"`
	Documents       []verifyDocumentDTO `json:"documents"`
	Issues          []verifyIssueDTO    `json:"issues"`
	StaleCount      int                 `json:"stale_count"`
	MissingCount    int                 `json:"missing_count"`
	UnknownCount    int                 `json:"unknown_count"`
	MalformedCount  int                 `json:"malformed_count"`
	OrphanCount     int                 `json:"orphan_count"`
	DeprecatedCount int                 `json:"deprecated_count"`
}

type tagUsageDTO struct {
	Kind        string `json:"kind"`
	File        string `json:"file"`
	Line        int    `json:"line"`
	Status      string `json:"status"`
	Hash        string `json:"hash,omitempty"`
	CurrentHash string `json:"current_hash,omitempty"`
}

type unitMappingDTO struct {
	ID          string        `json:"id"`
	Suffix      string        `json:"suffix"`
	Kind        string        `json:"kind"`
	Description string        `json:"description,omitempty"`
	Verify      []string      `json:"verify"`
	Hash        string        `json:"hash"`
	Tags        []tagUsageDTO `json:"tags"`
}

type ruleMappingDTO struct {
	ID        string           `json:"id"`
	Domain    string           `json:"domain"`
	Title     string           `json:"title"`
	Status    string           `json:"status"`
	Rev       int              `json:"rev"`
	Traceable bool             `json:"traceable"`
	Hash      string           `json:"hash"`
	Ingresses []string         `json:"ingresses"`
	Tags      []tagUsageDTO    `json:"tags"`
	Units     []unitMappingDTO `json:"units"`
}

type ingressMappingDTO struct {
	ID          string        `json:"id"`
	IngressKind string        `json:"ingress_kind"`
	Operation   string        `json:"operation"`
	Actor       string        `json:"actor"`
	Status      string        `json:"status"`
	Hash        string        `json:"hash"`
	Rules       []string      `json:"rules"`
	Tags        []tagUsageDTO `json:"tags"`
}

type mappingReportDTO struct {
	Rules     []ruleMappingDTO    `json:"rules"`
	Ingresses []ingressMappingDTO `json:"ingresses"`
}

type rewrittenDTO struct {
	Line    int    `json:"line"`
	Kind    string `json:"kind"`
	Target  string `json:"target"`
	OldHash string `json:"old_hash"`
	NewHash string `json:"new_hash"`
}

type ackDTO struct {
	Target     string         `json:"target"`
	File       string         `json:"file"`
	Rewritten  []rewrittenDTO `json:"rewritten"`
	AllCurrent bool           `json:"all_current"`
}

type syncDocumentDTO struct {
	ID                  string `json:"id"`
	Kind                string `json:"kind"`
	Status              string `json:"status"`
	Reason              string `json:"reason"`
	SemanticHash        string `json:"semantic_hash"`
	ValidatedHash       string `json:"validated_hash"`
	GlossaryHash        string `json:"glossary_hash"`
	CurrentGlossaryHash string `json:"current_glossary_hash"`
	Path                string `json:"path"`
}

type syncDTO struct {
	Stale        []syncDocumentDTO `json:"stale"`
	Reopened     []syncDocumentDTO `json:"reopened"`
	CreatedInbox []string          `json:"created_inbox"`
}

type validateDTO struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	Status        string `json:"status"`
	Rev           int    `json:"rev"`
	ValidatedHash string `json:"validated_hash"`
	GlossaryHash  string `json:"glossary_hash,omitempty"`
}

type createdDTO struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

type initDTO struct {
	Root    string   `json:"root"`
	Created []string `json:"created"`
	Skipped []string `json:"skipped"`
}

type skillDTO struct {
	Path    string   `json:"path"`
	Paths   []string `json:"paths"`
	Written bool     `json:"written"`
	Skipped bool     `json:"skipped"`
}

type optionDTO struct {
	ID          string `json:"id"`
	Text        string `json:"text"`
	Consequence string `json:"consequence"`
	Recommended bool   `json:"recommended"`
}

type threadEntryDTO struct {
	By   string `json:"by"`
	At   string `json:"at"`
	Text string `json:"text"`
}

type resolutionDTO struct {
	Action string `json:"action"`
	Ref    string `json:"ref"`
}

type inboxDTO struct {
	ID         string           `json:"id"`
	Kind       string           `json:"kind"`
	Targets    []string         `json:"targets"`
	Status     string           `json:"status"`
	Blocking   bool             `json:"blocking"`
	OpenedBy   string           `json:"opened_by"`
	AssignedTo string           `json:"assigned_to"`
	Severity   string           `json:"severity,omitempty"`
	Title      string           `json:"title"`
	Evidence   []string         `json:"evidence"`
	Options    []optionDTO      `json:"options"`
	Decision   *string          `json:"decision,omitempty"`
	Thread     []threadEntryDTO `json:"thread"`
	Resolution *resolutionDTO   `json:"resolution,omitempty"`
}

type replyDTO struct {
	By   string `json:"by"`
	At   string `json:"at"`
	Text string `json:"text"`
}

type commentDTO struct {
	ID      string     `json:"id"`
	Target  string     `json:"target"`
	Author  string     `json:"author"`
	At      string     `json:"at"`
	Text    string     `json:"text"`
	Status  string     `json:"status"`
	Replies []replyDTO `json:"replies"`
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func stringsOrEmpty(in []string) []string {
	if in == nil {
		return []string{}
	}
	return append([]string(nil), in...)
}

func inboxToDTO(it *domain.InboxItem) inboxDTO {
	out := inboxDTO{
		ID:         it.ID,
		Kind:       it.Kind,
		Targets:    stringsOrEmpty(it.Targets),
		Status:     it.Status,
		Blocking:   it.Blocking,
		OpenedBy:   it.OpenedBy,
		AssignedTo: it.AssignedTo,
		Severity:   it.Severity,
		Title:      it.Title,
		Evidence:   stringsOrEmpty(it.Evidence),
		Options:    []optionDTO{},
		Decision:   it.Decision,
		Thread:     []threadEntryDTO{},
	}
	for _, o := range it.Options {
		out.Options = append(out.Options, optionDTO{
			ID: o.ID, Text: o.Text, Consequence: o.Consequence, Recommended: o.Recommended,
		})
	}
	for _, t := range it.Thread {
		out.Thread = append(out.Thread, threadEntryDTO{By: t.By, At: formatTime(t.At), Text: t.Text})
	}
	if it.Resolution != nil {
		out.Resolution = &resolutionDTO{Action: it.Resolution.Action, Ref: it.Resolution.Ref}
	}
	return out
}

func inboxesToDTO(items []domain.InboxItem) []inboxDTO {
	out := make([]inboxDTO, 0, len(items))
	for i := range items {
		out = append(out, inboxToDTO(&items[i]))
	}
	return out
}

func commentToDTO(c *domain.Comment) commentDTO {
	out := commentDTO{
		ID: c.ID, Target: c.Target, Author: c.Author, At: formatTime(c.At),
		Text: c.Text, Status: c.Status, Replies: []replyDTO{},
	}
	for _, r := range c.Replies {
		out.Replies = append(out.Replies, replyDTO{By: r.By, At: formatTime(r.At), Text: r.Text})
	}
	return out
}

func commentsToDTO(items []domain.Comment) []commentDTO {
	out := make([]commentDTO, 0, len(items))
	for i := range items {
		out = append(out, commentToDTO(&items[i]))
	}
	return out
}

type pagesDTO struct {
	Out   string   `json:"out"`
	Files []string `json:"files"`
}

func pagesToDTO(report *domain.PagesReport) pagesDTO {
	files := report.Files
	if files == nil {
		files = []string{}
	}
	return pagesDTO{Out: report.Out, Files: files}
}

type versionDTO struct {
	Version string `json:"version"`
}

func versionToDTO(info domain.VersionInfo) versionDTO {
	return versionDTO{Version: info.Version}
}

type upgradeDTO struct {
	CurrentVersion  string `json:"current_version"`
	TargetVersion   string `json:"target_version"`
	UpdateAvailable bool   `json:"update_available"`
	Upgraded        bool   `json:"upgraded"`
	Path            string `json:"path"`
}

func upgradeToDTO(rep *domain.UpgradeReport) upgradeDTO {
	return upgradeDTO{
		CurrentVersion:  rep.CurrentVersion,
		TargetVersion:   rep.TargetVersion,
		UpdateAvailable: rep.UpdateAvailable,
		Upgraded:        rep.Upgraded,
		Path:            rep.Path,
	}
}
