package domain

import (
	"io"
	"time"
)

// Config is the repository configuration subset the CLI needs.
type Config struct {
	Root string
}

type Term struct {
	Term       string
	Definition string
	Not        []string
}

type Link struct {
	Type   string
	Target string
}

type Invariant struct {
	ID     string
	Text   string
	Verify []string
}

type Scenario struct {
	ID     string
	Given  string
	When   string
	Then   string
	Verify []string
}

type ErrorCase struct {
	ID       string
	When     string
	Response string
	Verify   []string
}

type Alternative struct {
	Option string
	Reason string
}

type Option struct {
	ID          string
	Text        string
	Consequence string
	Recommended bool
}

type ThreadEntry struct {
	By   string
	At   time.Time
	Text string
}

type Resolution struct {
	Action string
	Ref    string
}

type InboxItem struct {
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

type Reply struct {
	By   string
	At   time.Time
	Text string
}

type Comment struct {
	ID      string
	Target  string
	Author  string
	At      time.Time
	Text    string
	Status  string
	Replies []Reply
}

// Description is the resolved view of one document for describe.
type Description struct {
	Kind         string
	ID           string
	Title        string
	Status       string
	File         string
	Fresh        bool
	Rev          int
	Domain       string
	SemanticHash string
	GlossaryHash string
	Units        map[string]string
	Statement    string
	Terms        []Term
	Invariants   []Invariant
	Scenarios    []Scenario
	Errors       []ErrorCase
	Links        []Link
	Interaction  string
	// Domain fields.
	DomainPrefix      string
	DomainDescription string
	DomainDependsOn   []string
	// Ingress fields.
	IngressKind   string
	Operation     string
	Actor         string
	Rules         []string
	Authorization []string
	IngressErrors []string
	// Decision fields.
	DecisionType  string
	Date          string
	Context       string
	DecisionText  string
	Consequences  string
	Alternatives  []Alternative
	Supersedes    string
	ValidatedHash string
	// Inbox field.
	Inbox *InboxItem
}

// ListItem is one document entry of the list command.
type ListItem struct {
	ID     string
	Kind   string
	Title  string
	Status string
	Domain string
	File   string
}

// GlossaryView is one domain glossary with its domain metadata.
type GlossaryView struct {
	Domain       string
	Title        string
	Description  string
	File         string
	GlossaryFile string
	Terms        []Term
}

type HashView struct {
	ID           string
	Kind         string
	Hash         string
	GlossaryHash string
	Units        map[string]string
}

type CheckFinding struct {
	File    string
	Field   string
	Code    string
	Message string
}

type CheckReport struct {
	OK       bool
	Findings []CheckFinding
	Warnings []CheckFinding
}

type ReadyReason struct {
	Code     string
	Message  string
	Document string
	InboxID  string
	Targets  []string
}

type ReadyReport struct {
	Ready   bool
	Scope   string
	Rules   []string
	Reasons []ReadyReason
}

type Location struct {
	File string
	Line int
}

type VerifyRow struct {
	Document    string
	Unit        string
	Kind        string
	Status      string
	Locations   []Location
	OldHash     string
	CurrentHash string
	Required    bool
}

type VerifyDocument struct {
	ID     string
	Kind   string
	Status string
	Rev    int
	Hash   string
	Rows   []VerifyRow
	OK     bool
}

type VerifyIssue struct {
	Kind        string
	Document    string
	Unit        string
	TagKind     string
	File        string
	Line        int
	Target      string
	OldHash     string
	CurrentHash string
	Message     string
}

type VerifyWarning struct {
	File    string
	Message string
}

type VerifyReport struct {
	OK              bool
	Documents       []VerifyDocument
	Issues          []VerifyIssue
	Warnings        []VerifyWarning
	StaleCount      int
	MissingCount    int
	UnknownCount    int
	MalformedCount  int
	OrphanCount     int
	DeprecatedCount int
}

type TagUsage struct {
	Kind        string
	File        string
	Line        int
	Status      string
	Hash        string
	CurrentHash string
}

type UnitMapping struct {
	ID          string
	Suffix      string
	Kind        string
	Description string
	Verify      []string
	Hash        string
	Tags        []TagUsage
}

type RuleMapping struct {
	ID        string
	Domain    string
	Title     string
	Status    string
	Rev       int
	Traceable bool
	Hash      string
	Ingresses []string
	Tags      []TagUsage
	Units     []UnitMapping
}

type IngressMapping struct {
	ID          string
	IngressKind string
	Operation   string
	Actor       string
	Status      string
	Hash        string
	Rules       []string
	Tags        []TagUsage
}

type MappingReport struct {
	Rules     []RuleMapping
	Ingresses []IngressMapping
}

type RewrittenTag struct {
	Line    int
	Kind    string
	Target  string
	OldHash string
	NewHash string
}

type AckResult struct {
	Target     string
	File       string
	Rewritten  []RewrittenTag
	AllCurrent bool
}

type SyncDocument struct {
	ID                  string
	Kind                string
	Status              string
	Reason              string
	SemanticHash        string
	ValidatedHash       string
	GlossaryHash        string
	CurrentGlossaryHash string
	Path                string
}

type SyncReport struct {
	Stale        []SyncDocument
	Reopened     []SyncDocument
	CreatedInbox []string
}

type ValidateResult struct {
	ID            string
	Kind          string
	Status        string
	Rev           int
	ValidatedHash string
	GlossaryHash  string
}

// ---- Inputs ----

type InitInput struct {
	Dir string
}

type InitReport struct {
	Root    string
	Created []string
	Skipped []string
}

type InstallSkillInput struct {
	Path  string
	Force bool
}

type SkillReport struct {
	Path    string
	Paths   []string
	Written bool
	Skipped bool
}

type NewRuleInput struct {
	Domain string
	Area   string
	Title  string
	Status string
}

type NewIngressInput struct {
	Domain    string
	Kind      string
	Operation string
	Actor     string
	Title     string
}

type NewDecisionInput struct {
	Kind  string
	Title string
}

type Created struct {
	ID   string
	Path string
}

type InboxFilter struct {
	Status   string
	Assigned string
	Blocking *bool
}

type CommentFilter struct {
	Target string
	Status string
}

type InboxOpenInput struct {
	Kind       string
	Targets    []string
	Blocking   bool
	OpenedBy   string
	AssignedTo string
	Title      string
	Text       string
	Severity   string
	Evidence   []string
}

type InboxReplyInput struct {
	By       string
	Text     string
	Decision *string
}

type InboxResolveInput struct {
	By       string
	Action   string
	Ref      string
	Text     string
	Decision *string
}

type InboxWontfixInput struct {
	By   string
	Text string
}

type CommentAddInput struct {
	Target string
	Author string
	Text   string
}

type CommentReplyInput struct {
	By   string
	Text string
}

type CommentResolveInput struct {
	By   string
	Text string
}

type ServeInput struct {
	Addr    string
	Token   string
	NoToken bool
	OnReady func(url, token string)
}

// LspInput carries the standard streams of the tropis lsp command.
type LspInput struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer
}

// PagesInput configures the static documentation site generated by pages.
type PagesInput struct {
	Out string
}

// PagesReport lists the files written by pages.
type PagesReport struct {
	Out   string
	Files []string
}

// VersionInfo describes the running tropis binary version.
type VersionInfo struct {
	Version string
}

// UpgradeInput configures the tropis upgrade command.
type UpgradeInput struct {
	Check   bool
	Version string
	Force   bool
}

// UpgradeReport describes the result of a tropis upgrade or check operation.
type UpgradeReport struct {
	CurrentVersion  string
	TargetVersion   string
	UpdateAvailable bool
	Upgraded        bool
	Path            string
}

// ReleaseAsset describes one downloadable file attached to a GitHub release.
type ReleaseAsset struct {
	Name        string
	DownloadURL string
}

// Release describes a GitHub release metadata record.
type Release struct {
	TagName string
	Assets  []ReleaseAsset
}
