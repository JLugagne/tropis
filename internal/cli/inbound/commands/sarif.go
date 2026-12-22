package commands

import (
	"fmt"
	"net/url"
	"sort"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

const sarifSchema = "https://json.schemastore.org/sarif-2.1.0.json"

type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool    sarifTool     `json:"tool"`
	Results []sarifResult `json:"results"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name  string      `json:"name"`
	Rules []sarifRule `json:"rules"`
}

type sarifRule struct {
	ID string `json:"id"`
}

type sarifResult struct {
	RuleID    string          `json:"ruleId"`
	Level     string          `json:"level"`
	Message   sarifMessage    `json:"message"`
	Locations []sarifLocation `json:"locations,omitempty"`
}

type sarifMessage struct {
	Text string `json:"text"`
}

type sarifLocation struct {
	PhysicalLocation sarifPhysicalLocation `json:"physicalLocation"`
}

type sarifPhysicalLocation struct {
	ArtifactLocation sarifArtifactLocation `json:"artifactLocation"`
	Region           sarifRegion           `json:"region"`
}

type sarifArtifactLocation struct {
	URI string `json:"uri"`
}

type sarifRegion struct {
	StartLine int `json:"startLine"`
}

// @implements(TRC-SARIF-001#9f05523e)
func sarifLogFromReport(report *domain.VerifyReport) sarifLog {
	results := make([]sarifResult, 0)
	for _, doc := range report.Documents {
		for _, row := range doc.Rows {
			if row.Status == "" || row.Status == "ok" {
				continue
			}
			ruleID := sarifRuleForRowStatus(row.Status)
			target := row.Document
			if target == "" {
				target = doc.ID
			}
			if row.Unit != "" {
				target += "." + row.Unit
			}
			text := fmt.Sprintf("%s coverage for %s (%s)", row.Status, target, row.Kind)
			if row.Status == "STALE" {
				text = fmt.Sprintf("%s coverage for %s (%s): old hash %s, current hash %s",
					row.Status, target, row.Kind, row.OldHash, row.CurrentHash)
			}
			results = append(results, sarifResult{
				RuleID:    ruleID,
				Level:     "error",
				Message:   sarifMessage{Text: text},
				Locations: sarifLocations(row.Locations),
			})
		}
	}
	for _, issue := range report.Issues {
		target := issue.Target
		if target == "" {
			target = issue.Document
			if issue.Unit != "" {
				target += "." + issue.Unit
			}
		}
		if target == "" {
			target = "(empty target)"
		}
		text := fmt.Sprintf("%s verification finding for %s", issue.Kind, target)
		if issue.Kind == "stale" {
			text = fmt.Sprintf("%s verification finding for %s: old hash %s, current hash %s",
				issue.Kind, target, issue.OldHash, issue.CurrentHash)
		} else if issue.Message != "" {
			text += ": " + issue.Message
		}
		results = append(results, sarifResult{
			RuleID:  sarifRuleForIssueKind(issue.Kind),
			Level:   "error",
			Message: sarifMessage{Text: text},
			Locations: []sarifLocation{{
				PhysicalLocation: sarifPhysicalLocation{
					ArtifactLocation: sarifArtifactLocation{URI: sarifURI(issue.File)},
					Region:           sarifRegion{StartLine: issue.Line},
				},
			}},
		})
	}

	rules := make([]sarifRule, 0)
	seen := make(map[string]bool)
	for _, result := range results {
		if seen[result.RuleID] {
			continue
		}
		seen[result.RuleID] = true
		rules = append(rules, sarifRule{ID: result.RuleID})
	}
	sort.Slice(rules, func(i, j int) bool { return rules[i].ID < rules[j].ID })

	return sarifLog{
		Schema:  sarifSchema,
		Version: "2.1.0",
		Runs: []sarifRun{{
			Tool: sarifTool{
				Driver: sarifDriver{
					Name:  "tropis",
					Rules: rules,
				},
			},
			Results: results,
		}},
	}
}

func sarifRuleForRowStatus(status string) string {
	switch status {
	case "STALE":
		return "TROPIS-STALE"
	case "MISSING":
		return "TROPIS-MISSING"
	case "UNKNOWN":
		return "TROPIS-UNKNOWN"
	default:
		return "TROPIS-UNKNOWN"
	}
}

func sarifRuleForIssueKind(kind string) string {
	switch kind {
	case "stale":
		return "TROPIS-STALE"
	case "malformed":
		return "TROPIS-MALFORMED"
	case "orphan":
		return "TROPIS-ORPHAN"
	case "deprecated":
		return "TROPIS-DEPRECATED"
	case "unknown":
		return "TROPIS-UNKNOWN"
	default:
		return "TROPIS-UNKNOWN"
	}
}

func sarifLocations(locations []domain.Location) []sarifLocation {
	if len(locations) == 0 {
		return nil
	}
	out := make([]sarifLocation, 0, len(locations))
	for _, loc := range locations {
		out = append(out, sarifLocation{
			PhysicalLocation: sarifPhysicalLocation{
				ArtifactLocation: sarifArtifactLocation{URI: sarifURI(loc.File)},
				Region:           sarifRegion{StartLine: loc.Line},
			},
		})
	}
	return out
}

func sarifURI(file string) string {
	return (&url.URL{Path: file}).EscapedPath()
}
