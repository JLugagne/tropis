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
	"github.com/JLugagne/tropis/internal/cli/inbound/commands"
)

func runCLI(t *testing.T, model *modelporttest.MockModel, args ...string) (int, string, string) {
	t.Helper()
	var out, errw bytes.Buffer
	a := app.New(app.Deps{Model: model})
	code := commands.Execute(context.Background(), a, a, &out, &errw, args)
	return code, out.String(), errw.String()
}

func TestUnknownFlagExitsTwo(t *testing.T) {
	code, out, errw := runCLI(t, &modelporttest.MockModel{}, "check", "--bogus")
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want empty", out)
	}
	if errw == "" {
		t.Fatal("expected usage diagnostic on stderr")
	}
}

func TestCheckFailureReportAndExitOne(t *testing.T) {
	model := &modelporttest.MockModel{
		CheckFn: func(ctx context.Context) (*domain.CheckReport, error) {
			return &domain.CheckReport{
				OK: false,
				Findings: []domain.CheckFinding{{
					File: "docs/specs/x.yaml", Field: "id", Code: "MIN_LENGTH", Message: "too short",
				}},
			}, nil
		},
	}
	code, out, errw := runCLI(t, model, "check")
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (stderr %q)", code, errw)
	}
	var got struct {
		OK       bool `json:"ok"`
		Findings []struct {
			File string `json:"file"`
		} `json:"findings"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v (%q)", err, out)
	}
	if got.OK || len(got.Findings) != 1 || got.Findings[0].File != "docs/specs/x.yaml" {
		t.Fatalf("unexpected report %q", out)
	}
}

func TestDescribeDefaultsToMarkdownAndJSONOnRequest(t *testing.T) {
	model := &modelporttest.MockModel{
		DescribeFn: func(ctx context.Context, id string) (*domain.Description, error) {
			return &domain.Description{Kind: "rule", ID: id, Title: "Rule title", Status: "draft", Statement: "Text.", Fresh: false}, nil
		},
	}
	code, out, _ := runCLI(t, model, "describe", "MDL-TEXT-001")
	if code != 0 || !strings.HasPrefix(out, "# MDL-TEXT-001") {
		t.Fatalf("default describe = %d %q", code, out)
	}
	code, out, _ = runCLI(t, model, "describe", "MDL-TEXT-001", "--format", "json")
	if code != 0 {
		t.Fatalf("json describe exit = %d", code)
	}
	if !strings.HasPrefix(strings.TrimSpace(out), "{") {
		t.Fatalf("json describe output = %q", out)
	}
}

func TestUnsupportedFormatExitsTwo(t *testing.T) {
	code, out, errw := runCLI(t, &modelporttest.MockModel{}, "check", "--format", "yaml")
	if code != 2 || out != "" {
		t.Fatalf("exit=%d out=%q", code, out)
	}
	if !strings.Contains(errw, "json") || !strings.Contains(errw, "md") {
		t.Fatalf("diagnostic does not list accepted formats: %q", errw)
	}
}
