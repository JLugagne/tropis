// Package v1 is the public JSON contract of the local web interface API.
// It contains DTOs only: no logic and no imports of internal packages.
package v1

type Term struct {
	Term       string   `json:"term"`
	Definition string   `json:"definition"`
	Not        []string `json:"not,omitempty"`
}

type Link struct {
	Type   string `json:"type"`
	Target string `json:"target"`
}

type Invariant struct {
	ID     string   `json:"id"`
	Text   string   `json:"text"`
	Verify []string `json:"verify,omitempty"`
}

type Scenario struct {
	ID     string   `json:"id"`
	Given  string   `json:"given"`
	When   string   `json:"when"`
	Then   string   `json:"then"`
	Verify []string `json:"verify,omitempty"`
}

type ErrorCase struct {
	ID       string   `json:"id"`
	When     string   `json:"when"`
	Response string   `json:"response"`
	Verify   []string `json:"verify,omitempty"`
}

type Alternative struct {
	Option string `json:"option"`
	Reason string `json:"reason"`
}

type CommentReply struct {
	By   string `json:"by"`
	At   string `json:"at"`
	Text string `json:"text"`
}

type Comment struct {
	ID      string         `json:"id"`
	Target  string         `json:"target"`
	Author  string         `json:"author"`
	At      string         `json:"at"`
	Text    string         `json:"text"`
	Status  string         `json:"status"`
	Replies []CommentReply `json:"replies,omitempty"`
}

type TagLocation struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

type VerificationRow struct {
	Document    string        `json:"document"`
	Unit        string        `json:"unit,omitempty"`
	Kind        string        `json:"kind"`
	Status      string        `json:"status"`
	Locations   []TagLocation `json:"locations,omitempty"`
	OldHash     string        `json:"old_hash,omitempty"`
	CurrentHash string        `json:"current_hash,omitempty"`
	Required    bool          `json:"required"`
}

type VerificationDocument struct {
	ID     string            `json:"id"`
	Kind   string            `json:"kind"`
	Status string            `json:"status"`
	Rev    int               `json:"rev,omitempty"`
	Hash   string            `json:"hash"`
	Rows   []VerificationRow `json:"rows,omitempty"`
	OK     bool              `json:"ok"`
}

type VerificationIssue struct {
	Kind        string `json:"kind"`
	Document    string `json:"document,omitempty"`
	Unit        string `json:"unit,omitempty"`
	TagKind     string `json:"tag_kind,omitempty"`
	File        string `json:"file,omitempty"`
	Line        int    `json:"line,omitempty"`
	Target      string `json:"target,omitempty"`
	OldHash     string `json:"old_hash,omitempty"`
	CurrentHash string `json:"current_hash,omitempty"`
	Message     string `json:"message"`
}

type VerificationReport struct {
	OK              bool                   `json:"ok"`
	Documents       []VerificationDocument `json:"documents"`
	Issues          []VerificationIssue    `json:"issues,omitempty"`
	StaleCount      int                    `json:"stale_count"`
	MissingCount    int                    `json:"missing_count"`
	UnknownCount    int                    `json:"unknown_count"`
	MalformedCount  int                    `json:"malformed_count"`
	OrphanCount     int                    `json:"orphan_count"`
	DeprecatedCount int                    `json:"deprecated_count"`
}

type InboxOption struct {
	ID          string `json:"id"`
	Text        string `json:"text"`
	Consequence string `json:"consequence,omitempty"`
	Recommended bool   `json:"recommended,omitempty"`
}

type ThreadEntry struct {
	By   string `json:"by"`
	At   string `json:"at"`
	Text string `json:"text"`
}

type Resolution struct {
	Action string `json:"action"`
	Ref    string `json:"ref,omitempty"`
}

type InboxItem struct {
	ID         string        `json:"id"`
	Kind       string        `json:"kind"`
	Target     []string      `json:"target"`
	Status     string        `json:"status"`
	Blocking   bool          `json:"blocking"`
	OpenedBy   string        `json:"opened_by"`
	AssignedTo string        `json:"assigned_to"`
	Severity   string        `json:"severity,omitempty"`
	Title      string        `json:"title"`
	Evidence   []string      `json:"evidence,omitempty"`
	Options    []InboxOption `json:"options,omitempty"`
	Decision   *string       `json:"decision"`
	Thread     []ThreadEntry `json:"thread,omitempty"`
	Resolution *Resolution   `json:"resolution,omitempty"`
}

type InboxReference struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Blocking bool   `json:"blocking"`
}

type TextDiff struct {
	Status string `json:"status"`
	Before string `json:"before,omitempty"`
	After  string `json:"after,omitempty"`
}

type UnitDiff struct {
	ID             string `json:"id"`
	Kind           string `json:"kind"`
	Status         string `json:"status"`
	BeforeText     string `json:"before_text,omitempty"`
	AfterText      string `json:"after_text,omitempty"`
	BeforeGiven    string `json:"before_given,omitempty"`
	AfterGiven     string `json:"after_given,omitempty"`
	BeforeWhen     string `json:"before_when,omitempty"`
	AfterWhen      string `json:"after_when,omitempty"`
	BeforeThen     string `json:"before_then,omitempty"`
	AfterThen      string `json:"after_then,omitempty"`
	BeforeResponse string `json:"before_response,omitempty"`
	AfterResponse  string `json:"after_response,omitempty"`
}

type ReviewDiff struct {
	BaseCommit   string              `json:"base_commit,omitempty"`
	BaseAt       string              `json:"base_at,omitempty"`
	BaseStatus   string              `json:"base_status,omitempty"`
	BaseRev      int                 `json:"base_rev,omitempty"`
	BaseHash     string              `json:"base_hash,omitempty"`
	Fields       map[string]TextDiff `json:"fields,omitempty"`
	Units        []UnitDiff          `json:"units,omitempty"`
	AddedTerms   []string            `json:"added_terms,omitempty"`
	RemovedTerms []string            `json:"removed_terms,omitempty"`
	AddedLinks   []Link              `json:"added_links,omitempty"`
	RemovedLinks []Link              `json:"removed_links,omitempty"`
	UnifiedDiff  string              `json:"unified_diff,omitempty"`
}

type Decision struct {
	ID            string           `json:"id"`
	Kind          string           `json:"kind"`
	Title         string           `json:"title"`
	Status        string           `json:"status"`
	Date          string           `json:"date,omitempty"`
	Rev           int              `json:"rev"`
	ValidatedHash string           `json:"validated_hash,omitempty"`
	Context       string           `json:"context"`
	Decision      string           `json:"decision"`
	Consequences  string           `json:"consequences"`
	Alternatives  []Alternative    `json:"alternatives,omitempty"`
	Links         []Link           `json:"links,omitempty"`
	Supersedes    string           `json:"supersedes,omitempty"`
	SemanticHash  string           `json:"semantic_hash"`
	Fresh         bool             `json:"fresh"`
	Comments      []Comment        `json:"comments"`
	Blocking      []InboxReference `json:"blocking,omitempty"`
	ReviewDiff    *ReviewDiff      `json:"review_diff,omitempty"`
}

type DecisionSummary struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	Title         string `json:"title"`
	Status        string `json:"status"`
	Rev           int    `json:"rev"`
	SemanticHash  string `json:"semantic_hash"`
	ValidatedHash string `json:"validated_hash,omitempty"`
	Fresh         bool   `json:"fresh"`
	Blocking      bool   `json:"blocking,omitempty"`
}

type RuleSummary struct {
	ID            string `json:"id"`
	Domain        string `json:"domain"`
	Title         string `json:"title"`
	Status        string `json:"status"`
	Rev           int    `json:"rev"`
	Fresh         bool   `json:"fresh"`
	SemanticHash  string `json:"semantic_hash"`
	ValidatedHash string `json:"validated_hash,omitempty"`
	GlossaryHash  string `json:"glossary_hash,omitempty"`
	Blocking      bool   `json:"blocking,omitempty"`
}

type RuleDetail struct {
	ID            string                `json:"id"`
	Domain        string                `json:"domain"`
	Title         string                `json:"title"`
	Status        string                `json:"status"`
	Rev           int                   `json:"rev"`
	Fresh         bool                  `json:"fresh"`
	SemanticHash  string                `json:"semantic_hash"`
	ValidatedHash string                `json:"validated_hash,omitempty"`
	GlossaryHash  string                `json:"glossary_hash,omitempty"`
	Statement     string                `json:"statement"`
	Terms         []Term                `json:"terms,omitempty"`
	Invariants    []Invariant           `json:"invariants,omitempty"`
	Scenarios     []Scenario            `json:"scenarios,omitempty"`
	Errors        []ErrorCase           `json:"errors,omitempty"`
	Links         []Link                `json:"links,omitempty"`
	Interaction   string                `json:"interaction,omitempty"`
	UnitHashes    map[string]string     `json:"unit_hashes,omitempty"`
	Verification  *VerificationDocument `json:"verification,omitempty"`
	Comments      []Comment             `json:"comments"`
	Blocking      []InboxReference      `json:"blocking,omitempty"`
	ReviewDiff    *ReviewDiff           `json:"review_diff,omitempty"`
}

type IngressSummary struct {
	ID            string   `json:"id"`
	Domain        string   `json:"domain"`
	Kind          string   `json:"kind"`
	Operation     string   `json:"operation"`
	Actor         string   `json:"actor"`
	SemanticHash  string   `json:"semantic_hash"`
	Rules         []string `json:"rules"`
	Authorization []string `json:"authorization"`
}

type IngressDetail struct {
	ID            string                `json:"id"`
	Domain        string                `json:"domain"`
	Kind          string                `json:"kind"`
	Operation     string                `json:"operation"`
	Actor         string                `json:"actor"`
	Rules         []string              `json:"rules"`
	Authorization []string              `json:"authorization"`
	Errors        []string              `json:"errors,omitempty"`
	SemanticHash  string                `json:"semantic_hash"`
	Verification  *VerificationDocument `json:"verification,omitempty"`
	Comments      []Comment             `json:"comments"`
	Blocking      []InboxReference      `json:"blocking,omitempty"`
}

type RuleCounts struct {
	Total      int `json:"total"`
	Validated  int `json:"validated"`
	Draft      int `json:"draft"`
	Extracted  int `json:"extracted,omitempty"`
	Deprecated int `json:"deprecated"`
}

type InboxCounts struct {
	Total    int `json:"total"`
	Open     int `json:"open"`
	Answered int `json:"answered"`
	Resolved int `json:"resolved"`
	Wontfix  int `json:"wontfix"`
	Blocking int `json:"blocking"`
}

type DecisionCounts struct {
	Total      int `json:"total"`
	Proposed   int `json:"proposed"`
	Accepted   int `json:"accepted"`
	Rejected   int `json:"rejected"`
	Superseded int `json:"superseded"`
	Draft      int `json:"draft"`
}

type VerificationCounts struct {
	OK         bool `json:"ok"`
	Stale      int  `json:"stale"`
	Missing    int  `json:"missing"`
	Unknown    int  `json:"unknown"`
	Malformed  int  `json:"malformed"`
	Orphans    int  `json:"orphans"`
	Deprecated int  `json:"deprecated"`
}

type CommentCounts struct {
	Total    int `json:"total"`
	Open     int `json:"open"`
	Resolved int `json:"resolved"`
}

type Overview struct {
	Domains      int                `json:"domains"`
	Rules        RuleCounts         `json:"rules"`
	Ingress      int                `json:"ingress"`
	Inbox        InboxCounts        `json:"inbox"`
	Decisions    DecisionCounts     `json:"decisions"`
	Verification VerificationCounts `json:"verification"`
	Comments     CommentCounts      `json:"comments"`
}

type FileEntry struct {
	Path     string `json:"path"`
	Kind     string `json:"kind,omitempty"`
	Editable bool   `json:"editable"`
}

type FilesResponse struct {
	Files []FileEntry `json:"files"`
}

type FileContent struct {
	Path     string `json:"path"`
	Content  string `json:"content"`
	ETag     string `json:"etag"`
	Kind     string `json:"kind,omitempty"`
	Editable bool   `json:"editable"`
}

type FileSaveRequest struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	ETag    string `json:"etag"`
}

type FileSaveResponse struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	ETag    string `json:"etag"`
}

type RejectRequest struct {
	Reason string `json:"reason"`
}

type DecisionCreateRequest struct {
	Kind  string `json:"kind"`
	Title string `json:"title"`
}

type InboxOpenRequest struct {
	Kind       string        `json:"kind"`
	Target     []string      `json:"target"`
	Blocking   bool          `json:"blocking"`
	AssignedTo string        `json:"assigned_to,omitempty"`
	OpenedBy   string        `json:"opened_by,omitempty"`
	Title      string        `json:"title"`
	Text       string        `json:"text,omitempty"`
	Severity   string        `json:"severity,omitempty"`
	Evidence   []string      `json:"evidence,omitempty"`
	Options    []InboxOption `json:"options,omitempty"`
}

type InboxReplyRequest struct {
	Text     string  `json:"text"`
	Decision *string `json:"decision,omitempty"`
}

type InboxResolveRequest struct {
	Action   string  `json:"action"`
	Ref      string  `json:"ref,omitempty"`
	Text     string  `json:"text,omitempty"`
	Decision *string `json:"decision,omitempty"`
}

type InboxWontfixRequest struct {
	Text string `json:"text"`
}

type CommentCreateRequest struct {
	Target string `json:"target"`
	Text   string `json:"text"`
	Author string `json:"author,omitempty"`
}

type CommentReplyRequest struct {
	Text   string `json:"text"`
	Author string `json:"author,omitempty"`
}

type CommentResolveRequest struct {
	Text   string `json:"text,omitempty"`
	Author string `json:"author,omitempty"`
}

type DomainSummary struct {
	Domain          string   `json:"domain"`
	Prefix          string   `json:"prefix"`
	Title           string   `json:"title"`
	Description     string   `json:"description,omitempty"`
	DependsOn       []string `json:"depends_on,omitempty"`
	DependedBy      []string `json:"depended_by,omitempty"`
	GlossaryCount   int      `json:"glossary_count"`
	RulesTotal      int      `json:"rules_total"`
	RulesValidated  int      `json:"rules_validated"`
	RulesDraft      int      `json:"rules_draft"`
	RulesExtracted  int      `json:"rules_extracted,omitempty"`
	RulesDeprecated int      `json:"rules_deprecated"`
	IngressCount    int      `json:"ingress_count"`
}

type DomainRuleLink struct {
	From string `json:"from"`
	Type string `json:"type"`
	To   string `json:"to"`
}

type DomainDetail struct {
	Domain      string           `json:"domain"`
	Prefix      string           `json:"prefix"`
	Title       string           `json:"title"`
	Description string           `json:"description,omitempty"`
	DependsOn   []string         `json:"depends_on,omitempty"`
	DependedBy  []string         `json:"depended_by,omitempty"`
	Glossary    []Term           `json:"glossary"`
	Rules       []RuleSummary    `json:"rules"`
	RuleLinks   []DomainRuleLink `json:"rule_links"`
	Ingresses   []IngressSummary `json:"ingresses"`
}

type TagUsage struct {
	Kind        string `json:"kind"`
	File        string `json:"file"`
	Line        int    `json:"line"`
	Status      string `json:"status"`
	Hash        string `json:"hash,omitempty"`
	CurrentHash string `json:"current_hash,omitempty"`
}

type UnitMapping struct {
	ID          string     `json:"id"`
	Suffix      string     `json:"suffix"`
	Kind        string     `json:"kind"`
	Description string     `json:"description,omitempty"`
	Verify      []string   `json:"verify,omitempty"`
	Hash        string     `json:"hash,omitempty"`
	Tags        []TagUsage `json:"tags"`
}

type RuleMapping struct {
	ID        string        `json:"id"`
	Domain    string        `json:"domain"`
	Title     string        `json:"title"`
	Status    string        `json:"status"`
	Rev       int           `json:"rev"`
	Traceable bool          `json:"traceable"`
	Hash      string        `json:"hash"`
	Ingresses []string      `json:"ingresses,omitempty"`
	Tags      []TagUsage    `json:"tags"`
	Units     []UnitMapping `json:"units"`
}

type IngressMapping struct {
	ID          string     `json:"id"`
	Domain      string     `json:"domain,omitempty"`
	IngressKind string     `json:"ingress_kind"`
	Operation   string     `json:"operation"`
	Actor       string     `json:"actor"`
	Status      string     `json:"status"`
	Hash        string     `json:"hash"`
	Rules       []string   `json:"rules,omitempty"`
	Tags        []TagUsage `json:"tags"`
}

type MappingReport struct {
	Rules     []RuleMapping    `json:"rules"`
	Ingresses []IngressMapping `json:"ingresses"`
}
