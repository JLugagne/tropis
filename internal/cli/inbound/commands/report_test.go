package commands_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/JLugagne/tropis/internal/cli/app"
	"github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/modelport/modelporttest"
	"github.com/JLugagne/tropis/internal/cli/domain/traceport/traceporttest"
	"github.com/JLugagne/tropis/internal/cli/inbound/commands"
)

func runReportCLI(t *testing.T, trace *traceporttest.MockTrace, args ...string) (int, string, string) {
	t.Helper()
	var out, errw bytes.Buffer
	a := app.New(app.Deps{Model: &modelporttest.MockModel{}, Trace: trace})
	code := commands.Execute(context.Background(), a, a, &out, &errw, args)
	return code, out.String(), errw.String()
}

func sampleMappingReport() *domain.MappingReport {
	return &domain.MappingReport{
		Rules: []domain.RuleMapping{{
			ID: "AAA-X-001", Domain: "alpha", Title: "First rule", Status: "draft", Rev: 1,
			Traceable: true, Hash: "aaaa1111", Ingresses: []string{"AAA-IN-001"},
			Tags: []domain.TagUsage{{
				Kind: "implements", File: "src/service.go", Line: 10, Status: "ok",
				Hash: "aaaa1111", CurrentHash: "aaaa1111",
			}},
			Units: []domain.UnitMapping{{
				ID: "AAA-X-001.S1", Suffix: "S1", Kind: "scenario", Description: "Given a; when b; then c.",
				Verify: []string{"test"}, Hash: "2222aaaa",
				Tags: []domain.TagUsage{{
					Kind: "test", File: "src/service_test.go", Line: 20, Status: "STALE",
					Hash: "00000000", CurrentHash: "2222aaaa",
				}},
			}},
		}},
		Ingresses: []domain.IngressMapping{{
			ID: "AAA-IN-001", IngressKind: "http", Operation: "GET /things", Actor: "member",
			Status: "validated", Hash: "cccc3333", Rules: []string{"AAA-X-001"},
			Tags: []domain.TagUsage{{
				Kind: "implements", File: "src/handler.go", Line: 30, Status: "ok",
				Hash: "cccc3333", CurrentHash: "cccc3333",
			}},
		}},
	}
}

// @test(CLI-REP-001.S1#c2b6802d)
func TestReportJSONOutputAndFilter(t *testing.T) {
	var gotID string
	trace := &traceporttest.MockTrace{
		ReportFn: func(ctx context.Context, id string) (*domain.MappingReport, error) {
			gotID = id
			return sampleMappingReport(), nil
		},
	}
	code, out, errw := runReportCLI(t, trace, "report", "AAA-X-001")
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %q", code, errw)
	}
	if gotID != "AAA-X-001" {
		t.Fatalf("report id = %q", gotID)
	}
	var got struct {
		Rules []struct {
			ID        string   `json:"id"`
			Ingresses []string `json:"ingresses"`
			Tags      []struct {
				Kind   string `json:"kind"`
				File   string `json:"file"`
				Line   int    `json:"line"`
				Status string `json:"status"`
			} `json:"tags"`
			Units []struct {
				ID     string `json:"id"`
				Suffix string `json:"suffix"`
				Tags   []struct {
					Status      string `json:"status"`
					CurrentHash string `json:"current_hash"`
				} `json:"tags"`
			} `json:"units"`
		} `json:"rules"`
		Ingresses []struct {
			ID          string `json:"id"`
			IngressKind string `json:"ingress_kind"`
			Operation   string `json:"operation"`
			Tags        []struct {
				File string `json:"file"`
			} `json:"tags"`
		} `json:"ingresses"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v (%q)", err, out)
	}
	if len(got.Rules) != 1 || got.Rules[0].ID != "AAA-X-001" || len(got.Rules[0].Ingresses) != 1 || got.Rules[0].Ingresses[0] != "AAA-IN-001" {
		t.Fatalf("rules = %+v", got.Rules)
	}
	if got.Rules[0].Tags[0].Kind != "implements" || got.Rules[0].Tags[0].File != "src/service.go" || got.Rules[0].Tags[0].Line != 10 || got.Rules[0].Tags[0].Status != "ok" {
		t.Fatalf("rule tags = %+v", got.Rules[0].Tags)
	}
	if len(got.Rules[0].Units) != 1 || got.Rules[0].Units[0].Suffix != "S1" || got.Rules[0].Units[0].Tags[0].Status != "STALE" || got.Rules[0].Units[0].Tags[0].CurrentHash != "2222aaaa" {
		t.Fatalf("units = %+v", got.Rules[0].Units)
	}
	if len(got.Ingresses) != 1 || got.Ingresses[0].IngressKind != "http" || got.Ingresses[0].Operation != "GET /things" || got.Ingresses[0].Tags[0].File != "src/handler.go" {
		t.Fatalf("ingresses = %+v", got.Ingresses)
	}
}

// @test(CLI-REP-001.S3#2356ccb2)
func TestReportMarkdownOutput(t *testing.T) {
	trace := &traceporttest.MockTrace{
		ReportFn: func(ctx context.Context, id string) (*domain.MappingReport, error) {
			if id != "" {
				t.Errorf("id = %q, want empty", id)
			}
			return sampleMappingReport(), nil
		},
	}
	code, out, errw := runReportCLI(t, trace, "report", "--format", "md")
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %q", code, errw)
	}
	for _, want := range []string{
		"# Implementation report",
		"### AAA-X-001 — First rule",
		"- Applied in: AAA-IN-001",
		"#### Scenario S1",
		"src/service.go:10",
		"STALE (00000000 -> 2222aaaa)",
		"### AAA-IN-001 — GET /things",
		"src/handler.go:30",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("markdown missing %q:\n%s", want, out)
		}
	}
}

// @test(CLI-REP-001.E2#ecc79cec)
func TestReportErrorExitsOne(t *testing.T) {
	trace := &traceporttest.MockTrace{
		ReportFn: func(ctx context.Context, id string) (*domain.MappingReport, error) {
			return nil, &domain.Error{Code: "UNKNOWN_DOCUMENT", Message: "unknown document " + id}
		},
	}
	code, out, errw := runReportCLI(t, trace, "report", "UNKNOWN-999")
	if code != 1 || out != "" || !strings.Contains(errw, "UNKNOWN-999") {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, out, errw)
	}
}
