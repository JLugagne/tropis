package domain

// Status is the verification status of one coverage row.
type Status string

const (
	StatusOK      Status = "ok"
	StatusStale   Status = "STALE"
	StatusMissing Status = "MISSING"
	StatusUnknown Status = "UNKNOWN"
)

// Location is a one-based tag location in a repository-relative file.
type Location struct {
	File string
	Line int
}

// Row is one coverage row of a document report.
type Row struct {
	Document    string
	Unit        string
	Kind        string
	Status      Status
	Locations   []Location
	OldHash     string
	CurrentHash string
	Required    bool
}

// DocumentReport is the verification view of one rule or ingress point.
type DocumentReport struct {
	ID     string
	Kind   string
	Status string
	Rev    int
	Hash   string
	Rows   []Row
	OK     bool
}

// Issue is one verification finding that is not a coverage row.
type Issue struct {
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

// Report is the result of a verification run.
type Report struct {
	OK              bool
	Documents       []DocumentReport
	Issues          []Issue
	Warnings        []Warning
	StaleCount      int
	MissingCount    int
	UnknownCount    int
	MalformedCount  int
	OrphanCount     int
	DeprecatedCount int
}

// RewrittenTag describes one ack hash replacement.
type RewrittenTag struct {
	Line    int
	Kind    string
	Target  string
	OldHash string
	NewHash string
}

// AckResult is the result of an ack command.
type AckResult struct {
	Target     string
	File       string
	Rewritten  []RewrittenTag
	AllCurrent bool
}

// Tag is a parsed verification tag.
type Tag struct {
	Kind     string
	Document string
	Unit     string
	Hash     string
	File     string
	Line     int
}

// MalformedTag is a tag target that does not follow the target format.
type MalformedTag struct {
	File        string
	Line        int
	Element     string
	Message     string
	Kind        string
	KindStart   int
	KindEnd     int
	TargetStart int
	TargetEnd   int
}

// Warning is a non-fatal scanner diagnostic.
type Warning struct {
	File    string
	Message string
}
