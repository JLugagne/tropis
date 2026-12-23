package domain

import "time"

// ---- shared document views ----

// Term is a glossary term with its definition and exclusions.
type Term struct {
	Term       string
	Definition string
	Not        []string
}

// Link is a typed reference from a document to another document.
type Link struct {
	Type   string
	Target string
}

// Invariant is one invariant of a rule.
type Invariant struct {
	ID     string
	Text   string
	Verify []string
}

// Scenario is one given-when-then scenario of a rule.
type Scenario struct {
	ID     string
	Given  string
	When   string
	Then   string
	Verify []string
}

// ErrorCase is one error case of a rule.
type ErrorCase struct {
	ID       string
	When     string
	Response string
	Verify   []string
}

// Alternative is one alternative of a decision record.
type Alternative struct {
	Option string
	Reason string
}

// InboxReference is a summary of a blocking inbox item.
type InboxReference struct {
	ID       string
	Title    string
	Status   string
	Blocking bool
}

// ---- model port views ----

// Config is the repository configuration needed by the web context.
type Config struct {
	Root    string
	Exclude []string
}

// Finding is one problem found by the specification check.
type Finding struct {
	File    string
	Field   string
	Code    string
	Message string
}

// CheckReport is the result of a specification check.
type CheckReport struct {
	OK       bool
	Findings []Finding
}

// HashView holds the derived hashes of a document.
type HashView struct {
	ID           string
	Kind         string
	Hash         string
	GlossaryHash string
	Units        map[string]string
}

// RuleView is the full content of a rule with derived hashes.
type RuleView struct {
	ID                  string
	Domain              string
	Title               string
	Status              string
	Rev                 int
	ValidatedHash       string
	GlossaryHash        string
	Statement           string
	Terms               []Term
	Invariants          []Invariant
	Scenarios           []Scenario
	Errors              []ErrorCase
	Links               []Link
	Interaction         string
	SemanticHash        string
	CurrentGlossaryHash string
	UnitHashes          map[string]string
}

// IngressView is the full content of an ingress point with its semantic hash.
type IngressView struct {
	ID            string
	Domain        string
	Kind          string
	Operation     string
	Actor         string
	Rules         []string
	Authorization []string
	Errors        []string
	SemanticHash  string
}

// DomainDef is the metadata and glossary of one bounded domain.
type DomainDef struct {
	Domain      string
	Prefix      string
	Title       string
	Description string
	DependsOn   []string
	Glossary    []Term
}

// Snapshot is the model view of the specification repository.
type Snapshot struct {
	Config     Config
	Domains    []string
	DomainDefs []DomainDef
	Rules      []RuleView
	Ingresses  []IngressView
}

// DomainSummary is the list item of a bounded domain.
type DomainSummary struct {
	Domain          string
	Prefix          string
	Title           string
	Description     string
	DependsOn       []string
	DependedBy      []string
	GlossaryCount   int
	RulesTotal      int
	RulesValidated  int
	RulesDraft      int
	RulesExtracted  int
	RulesDeprecated int
	IngressCount    int
}

// DomainRuleLink represents a directed link from a rule in a domain.
type DomainRuleLink struct {
	From string
	Type string
	To   string
}

// DomainDetail is the full detail view of a bounded domain.
type DomainDetail struct {
	Domain      string
	Prefix      string
	Title       string
	Description string
	DependsOn   []string
	DependedBy  []string
	Glossary    []Term
	Rules       []RuleSummary
	RuleLinks   []DomainRuleLink
	Ingresses   []IngressSummary
}

// TagUsage is one verification tag resolved to a document or verification unit.
type TagUsage struct {
	Kind        string
	File        string
	Line        int
	Status      string
	Hash        string
	CurrentHash string
}

// UnitMapping is one verification unit and the tags that target it.
type UnitMapping struct {
	ID          string
	Suffix      string
	Kind        string
	Description string
	Verify      []string
	Hash        string
	Tags        []TagUsage
}

// RuleMapping is one rule with its ingress points, implementation tags and units.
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

// IngressMapping is one ingress point with the tags that target it.
type IngressMapping struct {
	ID          string
	Domain      string
	IngressKind string
	Operation   string
	Actor       string
	Status      string
	Hash        string
	Rules       []string
	Tags        []TagUsage
}

// MappingReport lists every rule and ingress point with its tag locations.
type MappingReport struct {
	Rules     []RuleMapping
	Ingresses []IngressMapping
}

// ---- read views ----

// RuleSummary is the list item of a rule.
type RuleSummary struct {
	ID            string
	Domain        string
	Title         string
	Status        string
	Rev           int
	Fresh         bool
	SemanticHash  string
	ValidatedHash string
	GlossaryHash  string
	Blocking      bool
}

// FileRevision is one committed revision of a repository file.
type FileRevision struct {
	Commit  string
	At      string
	Content string
}

// TextDiff captures a changed top-level prose field between a baseline and the
// current version.
type TextDiff struct {
	Status string // "modified", "added", "removed"
	Before string
	After  string
}

// UnitDiff captures an added, modified or removed verification unit.
type UnitDiff struct {
	ID             string
	Kind           string // "invariant", "scenario", "error"
	Status         string // "added", "modified", "removed"
	BeforeText     string
	AfterText      string
	BeforeGiven    string
	AfterGiven     string
	BeforeWhen     string
	AfterWhen      string
	BeforeThen     string
	AfterThen      string
	BeforeResponse string
	AfterResponse  string
}

// ReviewDiff describes what changed in a rule or decision since its previous
// validated/accepted revision (or HEAD commit).
type ReviewDiff struct {
	BaseCommit   string
	BaseAt       string
	BaseStatus   string
	BaseRev      int
	BaseHash     string
	Fields       map[string]TextDiff
	Units        []UnitDiff
	AddedTerms   []string
	RemovedTerms []string
	AddedLinks   []Link
	RemovedLinks []Link
	UnifiedDiff  string
}

// RuleDetail is the full detail view of a rule.
type RuleDetail struct {
	ID            string
	Domain        string
	Title         string
	Status        string
	Rev           int
	Fresh         bool
	SemanticHash  string
	ValidatedHash string
	GlossaryHash  string
	Statement     string
	Terms         []Term
	Invariants    []Invariant
	Scenarios     []Scenario
	Errors        []ErrorCase
	Links         []Link
	Interaction   string
	UnitHashes    map[string]string
	Verification  *VerificationDocument
	Comments      []Comment
	Blocking      []InboxReference
	ReviewDiff    *ReviewDiff
}

// IngressSummary is the list item of an ingress point.
type IngressSummary struct {
	ID            string
	Domain        string
	Kind          string
	Operation     string
	Actor         string
	SemanticHash  string
	Rules         []string
	Authorization []string
}

// IngressDetail is the detail view of an ingress point.
type IngressDetail struct {
	ID            string
	Domain        string
	Kind          string
	Operation     string
	Actor         string
	Rules         []string
	Authorization []string
	Errors        []string
	SemanticHash  string
	Verification  *VerificationDocument
	Comments      []Comment
	Blocking      []InboxReference
}

// DecisionSummary is the list item of a decision record.
type DecisionSummary struct {
	ID            string
	Kind          string
	Title         string
	Status        string
	Rev           int
	SemanticHash  string
	ValidatedHash string
	Fresh         bool
	Blocking      bool
}

// Decision is the full detail view of a decision record.
type Decision struct {
	ID            string
	Kind          string
	Title         string
	Status        string
	Date          string
	Rev           int
	ValidatedHash string
	Context       string
	Decision      string
	Consequences  string
	Alternatives  []Alternative
	Links         []Link
	Supersedes    string
	SemanticHash  string
	Fresh         bool
	Comments      []Comment
	Blocking      []InboxReference
	ReviewDiff    *ReviewDiff
}

// InboxOption is one option of an inbox item.
type InboxOption struct {
	ID          string
	Text        string
	Consequence string
	Recommended bool
}

// ThreadEntry is one entry of an inbox thread.
type ThreadEntry struct {
	By   string
	At   time.Time
	Text string
}

// Resolution is the resolution of an inbox item.
type Resolution struct {
	Action string
	Ref    string
}

// InboxItem is an inbox item with its full thread.
type InboxItem struct {
	ID         string
	Kind       string
	Target     []string
	Status     string
	Blocking   bool
	OpenedBy   string
	AssignedTo string
	Severity   string
	Title      string
	Evidence   []string
	Options    []InboxOption
	Decision   *string
	Thread     []ThreadEntry
	Resolution *Resolution
}

// InboxFilter narrows the inbox list. An empty field does not filter.
type InboxFilter struct {
	Status   string
	Assigned string
	Blocking *bool
}

// CommentReply is one reply of a comment thread.
type CommentReply struct {
	By   string
	At   time.Time
	Text string
}

// Comment is a review comment on a document or a file.
type Comment struct {
	ID      string
	Target  string
	Author  string
	At      time.Time
	Text    string
	Status  string
	Replies []CommentReply
}

// CommentFilter narrows the comment list. An empty field does not filter.
type CommentFilter struct {
	Target string
	Status string
}

// TagLocation is a one-based tag location in a repository-relative file.
type TagLocation struct {
	File string
	Line int
}

// VerificationRow is one coverage row of a document report.
type VerificationRow struct {
	Document    string
	Unit        string
	Kind        string
	Status      string
	Locations   []TagLocation
	OldHash     string
	CurrentHash string
	Required    bool
}

// VerificationDocument is the verification view of one rule or ingress point.
type VerificationDocument struct {
	ID     string
	Kind   string
	Status string
	Rev    int
	Hash   string
	Rows   []VerificationRow
	OK     bool
}

// VerificationIssue is one verification finding that is not a coverage row.
type VerificationIssue struct {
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

// VerificationReport is the result of a verification run.
type VerificationReport struct {
	OK              bool
	Documents       []VerificationDocument
	Issues          []VerificationIssue
	StaleCount      int
	MissingCount    int
	UnknownCount    int
	MalformedCount  int
	OrphanCount     int
	DeprecatedCount int
}

// RuleCounts are the rule counts of the overview.
type RuleCounts struct {
	Total      int
	Validated  int
	Draft      int
	Extracted  int
	Deprecated int
}

// InboxCounts are the inbox counts of the overview.
type InboxCounts struct {
	Total    int
	Open     int
	Answered int
	Resolved int
	Wontfix  int
	Blocking int
}

// DecisionCounts are the decision counts of the overview.
type DecisionCounts struct {
	Total      int
	Proposed   int
	Accepted   int
	Rejected   int
	Superseded int
	Draft      int
}

// VerificationCounts are the verification counts of the overview.
type VerificationCounts struct {
	OK         bool
	Stale      int
	Missing    int
	Unknown    int
	Malformed  int
	Orphans    int
	Deprecated int
}

// CommentCounts are the comment counts of the overview.
type CommentCounts struct {
	Total    int
	Open     int
	Resolved int
}

// Overview is the overview view.
type Overview struct {
	Domains      int
	Rules        RuleCounts
	Ingress      int
	Inbox        InboxCounts
	Decisions    DecisionCounts
	Verification VerificationCounts
	Comments     CommentCounts
}

// FileEntry is one file in the tropis root.
type FileEntry struct {
	Path     string
	Kind     string
	Editable bool
}

// FileContent is the content of one repository file with its ETag.
type FileContent struct {
	Path     string
	Content  string
	ETag     string
	Kind     string
	Editable bool
}

// ---- input types ----

// OpenInboxInput is the input of the inbox open use case.
type OpenInboxInput struct {
	Kind       string
	Targets    []string
	Blocking   bool
	OpenedBy   string
	AssignedTo string
	Title      string
	Text       string
	Severity   string
	Evidence   []string
	Options    []InboxOption
}

// ReplyInboxInput is the input of the inbox reply use case.
type ReplyInboxInput struct {
	By       string
	Text     string
	Decision *string
}

// ResolveInboxInput is the input of the inbox resolve use case.
type ResolveInboxInput struct {
	By       string
	Action   string
	Ref      string
	Text     string
	Decision *string
}

// WontfixInboxInput is the input of the inbox wontfix use case.
type WontfixInboxInput struct {
	By   string
	Text string
}

// AddCommentInput is the input of the comment create use case.
type AddCommentInput struct {
	Target string
	Author string
	Text   string
}

// ReplyCommentInput is the input of the comment reply use case.
type ReplyCommentInput struct {
	By   string
	Text string
}

// ResolveCommentInput is the input of the comment resolve use case.
type ResolveCommentInput struct {
	By   string
	Text string
}

// FileSaveInput is the input of the file save use case.
type FileSaveInput struct {
	Path    string
	Content string
	ETag    string
}

// FileSaveResult is the result of a file save.
type FileSaveResult struct {
	Path    string
	Content string
	ETag    string
}

// RuleReview is the result of a rule review action.
type RuleReview struct {
	ID            string
	Status        string
	Rev           int
	ValidatedHash string
	GlossaryHash  string
}
