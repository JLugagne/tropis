package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/JLugagne/tropis/internal/pkg/reqcache"
	"github.com/JLugagne/tropis/internal/web/domain"
	v1 "github.com/JLugagne/tropis/pkg/web/http/v1"
)

// staticPagesMetaTag marks the generated index.html as a static site document.
const staticPagesMetaTag = `<meta name="tropis-pages" content="static">`

// staticSnapshot is the JSON contract loaded from data.json by the static Web UI.
type staticSnapshot struct {
	Version         int                         `json:"version"`
	Overview        v1.Overview                 `json:"overview"`
	Domains         []v1.DomainSummary          `json:"domains"`
	DomainDetails   map[string]v1.DomainDetail  `json:"domain_details"`
	Rules           []v1.RuleSummary            `json:"rules"`
	RuleDetails     map[string]v1.RuleDetail    `json:"rule_details"`
	Ingresses       []v1.IngressSummary         `json:"ingresses"`
	IngressDetails  map[string]v1.IngressDetail `json:"ingress_details"`
	Inbox           []v1.InboxItem              `json:"inbox"`
	Decisions       []v1.DecisionSummary        `json:"decisions"`
	DecisionDetails map[string]v1.Decision      `json:"decision_details"`
	Comments        []v1.Comment                `json:"comments"`
	Files           v1.FilesResponse            `json:"files"`
	FileContents    map[string]v1.FileContent   `json:"file_contents"`
	Verify          v1.VerificationReport       `json:"verify"`
	Report          v1.MappingReport            `json:"report"`
}

// BuildPages builds the files of a read-only static documentation site from
// the same views and DTOs as the live HTTP API.
// @implements(WEB-PAGES-001#0bda9385)
func BuildPages(ctx context.Context, app App, assets fs.FS) (map[string][]byte, error) {
	snap, err := buildStaticSnapshot(ctx, app)
	if err != nil {
		return nil, err
	}
	data, err := marshalStaticJSON(snap)
	if err != nil {
		return nil, fmt.Errorf("web pages: encode snapshot: %w", err)
	}
	indexBytes, err := fs.ReadFile(assets, "index.html")
	if err != nil {
		return nil, fmt.Errorf("web pages: read index.html: %w", err)
	}
	indexHTML, err := prepareStaticIndex(string(indexBytes))
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{
		"index.html": []byte(indexHTML),
		"data.json":  data,
		".nojekyll":  {},
	}
	entries, err := fs.ReadDir(assets, ".")
	if err != nil {
		return nil, fmt.Errorf("web pages: list assets: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || entry.Name() == "index.html" {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	for _, name := range names {
		content, err := fs.ReadFile(assets, name)
		if err != nil {
			return nil, fmt.Errorf("web pages: read asset %s: %w", name, err)
		}
		out["assets/"+name] = content
	}
	return out, nil
}

func buildStaticSnapshot(ctx context.Context, app App) (*staticSnapshot, error) {
	ctx = reqcache.WithCache(ctx)
	overview, err := app.Overview(ctx)
	if err != nil {
		return nil, fmt.Errorf("web pages: overview: %w", err)
	}
	domains, err := app.ListDomains(ctx)
	if err != nil {
		return nil, fmt.Errorf("web pages: domains: %w", err)
	}
	domainDetails := make(map[string]v1.DomainDetail, len(domains))
	for _, d := range domains {
		detail, err := app.GetDomain(ctx, d.Domain)
		if err != nil {
			return nil, fmt.Errorf("web pages: domain %s: %w", d.Domain, err)
		}
		domainDetails[d.Domain] = toDomainDetail(detail)
	}
	rules, err := app.ListRules(ctx)
	if err != nil {
		return nil, fmt.Errorf("web pages: rules: %w", err)
	}
	ruleDetails := make(map[string]v1.RuleDetail, len(rules))
	for _, r := range rules {
		detail, err := app.GetRule(ctx, r.ID)
		if err != nil {
			return nil, fmt.Errorf("web pages: rule %s: %w", r.ID, err)
		}
		ruleDetails[r.ID] = toRuleDetail(detail)
	}
	ingresses, err := app.ListIngresses(ctx)
	if err != nil {
		return nil, fmt.Errorf("web pages: ingresses: %w", err)
	}
	ingressDetails := make(map[string]v1.IngressDetail, len(ingresses))
	for _, ing := range ingresses {
		detail, err := app.GetIngress(ctx, ing.ID)
		if err != nil {
			return nil, fmt.Errorf("web pages: ingress %s: %w", ing.ID, err)
		}
		ingressDetails[ing.ID] = toIngressDetail(detail)
	}
	inboxItems, err := app.ListInbox(ctx, domain.InboxFilter{})
	if err != nil {
		return nil, fmt.Errorf("web pages: inbox: %w", err)
	}
	inbox := make([]v1.InboxItem, 0, len(inboxItems))
	for i := range inboxItems {
		inbox = append(inbox, toInboxItem(&inboxItems[i]))
	}
	decisions, err := app.ListDecisions(ctx)
	if err != nil {
		return nil, fmt.Errorf("web pages: decisions: %w", err)
	}
	decisionDetails := make(map[string]v1.Decision, len(decisions))
	decisionSummaries := make([]v1.DecisionSummary, 0, len(decisions))
	for _, d := range decisions {
		detail, err := app.GetDecision(ctx, d.ID)
		if err != nil {
			return nil, fmt.Errorf("web pages: decision %s: %w", d.ID, err)
		}
		decisionSummaries = append(decisionSummaries, toDecisionSummary(d))
		decisionDetails[d.ID] = toDecision(detail)
	}
	comments, err := app.ListComments(ctx, domain.CommentFilter{})
	if err != nil {
		return nil, fmt.Errorf("web pages: comments: %w", err)
	}
	files, err := app.ListFiles(ctx)
	if err != nil {
		return nil, fmt.Errorf("web pages: files: %w", err)
	}
	fileEntries := make([]v1.FileEntry, 0, len(files))
	fileContents := make(map[string]v1.FileContent, len(files))
	for _, f := range files {
		entry := toFileEntry(f)
		entry.Editable = false
		fileEntries = append(fileEntries, entry)
		content, err := app.ReadFile(ctx, f.Path)
		if err != nil {
			return nil, fmt.Errorf("web pages: read file %s: %w", f.Path, err)
		}
		fc := toFileContent(content)
		fc.Editable = false
		fileContents[f.Path] = fc
	}
	report, err := app.Verify(ctx)
	if err != nil {
		return nil, fmt.Errorf("web pages: verify: %w", err)
	}
	mapping, err := app.Report(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("web pages: report: %w", err)
	}
	return &staticSnapshot{
		Version:         1,
		Overview:        toOverview(overview),
		Domains:         toDomainSummaries(domains),
		DomainDetails:   domainDetails,
		Rules:           toRuleSummaries(rules),
		RuleDetails:     ruleDetails,
		Ingresses:       toIngressSummaries(ingresses),
		IngressDetails:  ingressDetails,
		Inbox:           inbox,
		Decisions:       decisionSummaries,
		DecisionDetails: decisionDetails,
		Comments:        toComments(comments),
		Files:           v1.FilesResponse{Files: fileEntries},
		FileContents:    fileContents,
		Verify:          toVerificationReport(report),
		Report:          toMappingReport(mapping),
	}, nil
}

func toRuleSummaries(in []domain.RuleSummary) []v1.RuleSummary {
	out := make([]v1.RuleSummary, 0, len(in))
	for _, r := range in {
		out = append(out, toRuleSummary(r))
	}
	return out
}

func toIngressSummaries(in []domain.IngressSummary) []v1.IngressSummary {
	out := make([]v1.IngressSummary, 0, len(in))
	for _, ing := range in {
		out = append(out, toIngressSummary(ing))
	}
	return out
}

func marshalStaticJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

func prepareStaticIndex(indexHTML string) (string, error) {
	if !strings.Contains(indexHTML, `"/assets/`) {
		return "", fmt.Errorf("web pages: index.html has no absolute asset references")
	}
	out := strings.ReplaceAll(indexHTML, `"/assets/`, `"assets/`)
	if !strings.Contains(out, `</head>`) {
		return "", fmt.Errorf("web pages: index.html has no closing head element")
	}
	out = strings.Replace(out, `</head>`, "  "+staticPagesMetaTag+"\n</head>", 1)
	return out, nil
}
