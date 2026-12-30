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

// @test(CLI-OUT-001.S3#44624219, CLI-OUT-001.E1#71836e6b)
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
	code, out, errw = runCLI(t, &modelporttest.MockModel{}, "bogus-subcommand")
	if code != 2 || out != "" || errw == "" {
		t.Fatalf("unknown subcommand: exit=%d out=%q err=%q", code, out, errw)
	}
}

// @test(CLI-OUT-001.S1#2f1b8e63)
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

// @test(CLI-OUT-001.S2#542bfff5, CLI-DESC-001.S2#519230f0)
func TestDescribeDefaultsToMarkdownAndJSONOnRequest(t *testing.T) {
	model := &modelporttest.MockModel{
		DescribeFn: func(ctx context.Context, id string) (*domain.Description, error) {
			return &domain.Description{
				Kind: "rule", ID: id, Title: "Rule title", Status: "draft", File: "docs/specs/domains/x/rules/MDL-TEXT-001.yaml",
				Statement: "Text.", Fresh: false,
				Rev: 3, SemanticHash: "abc12345", GlossaryHash: "def67890", ValidatedHash: "0123abcd",
			}, nil
		},
	}
	code, out, _ := runCLI(t, model, "describe", "MDL-TEXT-001")
	if code != 0 || !strings.HasPrefix(out, "# MDL-TEXT-001") {
		t.Fatalf("default describe = %d %q", code, out)
	}
	for _, want := range []string{"- Kind: rule", "- Status: draft", "- File: `docs/specs/domains/x/rules/MDL-TEXT-001.yaml`"} {
		if !strings.Contains(out, want) {
			t.Fatalf("describe markdown missing %q:\n%s", want, out)
		}
	}
	for _, unwanted := range []string{"Freshness", "Revision", "Semantic hash", "Glossary hash", "Validated hash"} {
		if strings.Contains(out, unwanted) {
			t.Fatalf("describe markdown must not contain %q:\n%s", unwanted, out)
		}
	}
	code, out, _ = runCLI(t, model, "describe", "MDL-TEXT-001", "--with-hashes")
	if code != 0 {
		t.Fatalf("describe with hashes exit = %d", code)
	}
	for _, want := range []string{"- Semantic hash: `abc12345`", "- Glossary hash: `def67890`", "- Validated hash: `0123abcd`"} {
		if !strings.Contains(out, want) {
			t.Fatalf("describe --with-hashes missing %q:\n%s", want, out)
		}
	}
	code, out, _ = runCLI(t, model, "describe", "MDL-TEXT-001", "--format", "json")
	if code != 0 {
		t.Fatalf("json describe exit = %d", code)
	}
	if !strings.HasPrefix(strings.TrimSpace(out), "{") {
		t.Fatalf("json describe output = %q", out)
	}
	var desc struct {
		Kind      string `json:"kind"`
		ID        string `json:"id"`
		Title     string `json:"title"`
		Status    string `json:"status"`
		Statement string `json:"statement"`
	}
	if err := json.Unmarshal([]byte(out), &desc); err != nil {
		t.Fatalf("unmarshal json describe: %v", err)
	}
	if desc.Kind != "rule" || desc.ID != "MDL-TEXT-001" || desc.Title != "Rule title" || desc.Status != "draft" || desc.Statement != "Text." {
		t.Fatalf("unexpected json describe: %+v", desc)
	}
}

// @test(CLI-CHK-001.S6#a6aa9675)
func TestCheckWarningsDoNotFail(t *testing.T) {
	model := &modelporttest.MockModel{
		CheckFn: func(ctx context.Context) (*domain.CheckReport, error) {
			return &domain.CheckReport{
				OK: true,
				Warnings: []domain.CheckFinding{{
					Code: "NO_VALIDATED_RULES", Message: "2 of 2 active rules are not validated (2 draft, 0 validated); run tropis ready before implementation",
				}},
			}, nil
		},
	}
	code, out, errw := runCLI(t, model, "check")
	if code != 0 {
		t.Fatalf("exit = %d, want 0 (stderr %q)", code, errw)
	}
	var got struct {
		OK       bool `json:"ok"`
		Findings []struct {
			Code string `json:"code"`
		} `json:"findings"`
		Warnings []struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v (%q)", err, out)
	}
	if !got.OK || len(got.Findings) != 0 || len(got.Warnings) != 1 || got.Warnings[0].Code != "NO_VALIDATED_RULES" || got.Warnings[0].Message == "" {
		t.Fatalf("unexpected check output %q", out)
	}
	code, out, errw = runCLI(t, model, "check", "--format", "md")
	if code != 0 || !strings.Contains(out, "## Warnings") || !strings.Contains(out, "NO_VALIDATED_RULES") {
		t.Fatalf("markdown check exit=%d stderr=%q output=%q", code, errw, out)
	}
}

// @test(CLI-OUT-001.E2#36c20a63)
func TestUnsupportedFormatExitsTwo(t *testing.T) {
	code, out, errw := runCLI(t, &modelporttest.MockModel{}, "check", "--format", "yaml")
	if code != 2 || out != "" {
		t.Fatalf("exit=%d out=%q", code, out)
	}
	if !strings.Contains(errw, "json") || !strings.Contains(errw, "md") {
		t.Fatalf("diagnostic does not list accepted formats: %q", errw)
	}
}
