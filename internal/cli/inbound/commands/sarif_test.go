package commands_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/JLugagne/tropis/internal/cli/app"
	"github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/modelport/modelporttest"
	"github.com/JLugagne/tropis/internal/cli/domain/traceport/traceporttest"
	"github.com/JLugagne/tropis/internal/cli/inbound/commands"
)

func runVerifyCLI(t *testing.T, trace *traceporttest.MockTrace, args ...string) (int, string, string) {
	t.Helper()
	var out, errw bytes.Buffer
	a := app.New(app.Deps{Model: &modelporttest.MockModel{}, Trace: trace})
	code := commands.Execute(context.Background(), a, a, &out, &errw, args)
	return code, out.String(), errw.String()
}

type sarifResponse struct {
	Schema  string `json:"$schema"`
	Version string `json:"version"`
	Runs    []struct {
		Tool struct {
			Driver struct {
				Name  string `json:"name"`
				Rules []struct {
					ID string `json:"id"`
				} `json:"rules"`
			} `json:"driver"`
		} `json:"tool"`
		Results []struct {
			RuleID  string `json:"ruleId"`
			Level   string `json:"level"`
			Message struct {
				Text string `json:"text"`
			} `json:"message"`
			Locations []struct {
				PhysicalLocation struct {
					ArtifactLocation struct {
						URI string `json:"uri"`
					} `json:"artifactLocation"`
					Region struct {
						StartLine int `json:"startLine"`
					} `json:"region"`
				} `json:"physicalLocation"`
			} `json:"locations"`
		} `json:"results"`
	} `json:"runs"`
}

func parseSARIF(t *testing.T, out string) sarifResponse {
	t.Helper()
	var got sarifResponse
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not SARIF JSON: %v (%q)", err, out)
	}
	if got.Schema != "https://json.schemastore.org/sarif-2.1.0.json" {
		t.Fatalf("schema = %q", got.Schema)
	}
	if got.Version != "2.1.0" {
		t.Fatalf("version = %q", got.Version)
	}
	if len(got.Runs) != 1 {
		t.Fatalf("runs = %d, want 1", len(got.Runs))
	}
	if got.Runs[0].Tool.Driver.Name != "tropis" {
		t.Fatalf("driver name = %q", got.Runs[0].Tool.Driver.Name)
	}
	return got
}

// @test(TRC-SARIF-001.S1#8be0ad1d)
func TestVerifySARIFStaleResult(t *testing.T) {
	trace := &traceporttest.MockTrace{
		VerifyFn: func(ctx context.Context) (*domain.VerifyReport, error) {
			return &domain.VerifyReport{
				OK: false,
				Documents: []domain.VerifyDocument{{
					ID: "AAA-X-001",
					Rows: []domain.VerifyRow{{
						Document: "AAA-X-001", Unit: "S1", Kind: "test", Status: "STALE",
						Locations: []domain.Location{{File: "src/a_test.go", Line: 12}},
						OldHash:   "11111111", CurrentHash: "22222222",
					}},
				}},
			}, nil
		},
	}
	code, out, errw := runVerifyCLI(t, trace, "verify", "--format", "sarif")
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (stderr=%q)", code, errw)
	}
	if errw != "" {
		t.Fatalf("stderr = %q, want empty", errw)
	}
	got := parseSARIF(t, out)
	if len(got.Runs[0].Tool.Driver.Rules) != 1 || got.Runs[0].Tool.Driver.Rules[0].ID != "TROPIS-STALE" {
		t.Fatalf("rules = %+v", got.Runs[0].Tool.Driver.Rules)
	}
	if len(got.Runs[0].Results) != 1 {
		t.Fatalf("results = %d, want 1", len(got.Runs[0].Results))
	}
	res := got.Runs[0].Results[0]
	if res.RuleID != "TROPIS-STALE" || res.Level != "error" {
		t.Fatalf("result = %+v", res)
	}
	if !strings.Contains(res.Message.Text, "AAA-X-001.S1") || !strings.Contains(res.Message.Text, "11111111") || !strings.Contains(res.Message.Text, "22222222") {
		t.Fatalf("message = %q", res.Message.Text)
	}
	if len(res.Locations) != 1 ||
		res.Locations[0].PhysicalLocation.ArtifactLocation.URI != "src/a_test.go" ||
		res.Locations[0].PhysicalLocation.Region.StartLine != 12 {
		t.Fatalf("locations = %+v", res.Locations)
	}
}

// @test(TRC-SARIF-001.S2#310e819d)
func TestVerifySARIFMissingResultHasNoLocation(t *testing.T) {
	trace := &traceporttest.MockTrace{
		VerifyFn: func(ctx context.Context) (*domain.VerifyReport, error) {
			return &domain.VerifyReport{
				OK: false,
				Documents: []domain.VerifyDocument{{
					ID: "AAA-X-001",
					Rows: []domain.VerifyRow{{
						Document: "AAA-X-001", Unit: "S1", Kind: "test", Status: "MISSING",
					}},
				}},
			}, nil
		},
	}
	code, out, errw := runVerifyCLI(t, trace, "verify", "--format", "sarif")
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (stderr=%q)", code, errw)
	}
	got := parseSARIF(t, out)
	res := got.Runs[0].Results[0]
	if res.RuleID != "TROPIS-MISSING" {
		t.Fatalf("ruleId = %q", res.RuleID)
	}
	if !strings.Contains(res.Message.Text, "AAA-X-001") || !strings.Contains(res.Message.Text, "S1") || !strings.Contains(res.Message.Text, "test") {
		t.Fatalf("message = %q", res.Message.Text)
	}
	if strings.Contains(out, `"locations"`) {
		t.Fatalf("missing result has a locations property: %s", out)
	}
}

// @test(TRC-SARIF-001.S3#2b726425)
func TestVerifySARIFMalformedIssue(t *testing.T) {
	trace := &traceporttest.MockTrace{
		VerifyFn: func(ctx context.Context) (*domain.VerifyReport, error) {
			return &domain.VerifyReport{
				OK: false,
				Issues: []domain.VerifyIssue{{
					Kind: "malformed", File: "src/bad.go", Line: 44, Target: "BAD",
					Message: "bad tag target",
				}},
			}, nil
		},
	}
	code, out, errw := runVerifyCLI(t, trace, "verify", "--format", "sarif")
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (stderr=%q)", code, errw)
	}
	got := parseSARIF(t, out)
	res := got.Runs[0].Results[0]
	if res.RuleID != "TROPIS-MALFORMED" {
		t.Fatalf("ruleId = %q", res.RuleID)
	}
	if len(res.Locations) != 1 ||
		res.Locations[0].PhysicalLocation.ArtifactLocation.URI != "src/bad.go" ||
		res.Locations[0].PhysicalLocation.Region.StartLine != 44 {
		t.Fatalf("locations = %+v", res.Locations)
	}
}

// @test(TRC-SARIF-001.S4#7cec1564)
func TestVerifySARIFCleanReportHasEmptyResults(t *testing.T) {
	trace := &traceporttest.MockTrace{
		VerifyFn: func(ctx context.Context) (*domain.VerifyReport, error) {
			return &domain.VerifyReport{
				OK: true,
				Documents: []domain.VerifyDocument{{
					ID: "AAA-X-001",
					OK: true,
					Rows: []domain.VerifyRow{{
						Document: "AAA-X-001", Unit: "S1", Kind: "test", Status: "ok",
						Locations: []domain.Location{{File: "src/a_test.go", Line: 12}},
					}},
				}},
			}, nil
		},
	}
	code, out, errw := runVerifyCLI(t, trace, "verify", "--format", "sarif")
	if code != 0 {
		t.Fatalf("exit = %d, want 0 (stderr=%q)", code, errw)
	}
	got := parseSARIF(t, out)
	if len(got.Runs[0].Results) != 0 {
		t.Fatalf("results = %+v, want empty", got.Runs[0].Results)
	}
	if len(got.Runs[0].Tool.Driver.Rules) != 0 {
		t.Fatalf("rules = %+v, want empty", got.Runs[0].Tool.Driver.Rules)
	}
	if !strings.Contains(out, `"results":[]`) {
		t.Fatalf("results is not an empty array: %s", out)
	}
}

// @test(TRC-SARIF-001.S5#f1df82d6)
func TestVerifySARIFOrphanIssue(t *testing.T) {
	trace := &traceporttest.MockTrace{
		VerifyFn: func(ctx context.Context) (*domain.VerifyReport, error) {
			return &domain.VerifyReport{
				OK: false,
				Issues: []domain.VerifyIssue{{
					Kind: "orphan", Document: "AAA-X-999", Target: "AAA-X-999",
					File: "src/orphan.go", Line: 7, Message: "unknown document AAA-X-999",
				}},
			}, nil
		},
	}
	code, out, errw := runVerifyCLI(t, trace, "verify", "--format", "sarif")
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (stderr=%q)", code, errw)
	}
	got := parseSARIF(t, out)
	res := got.Runs[0].Results[0]
	if res.RuleID != "TROPIS-ORPHAN" {
		t.Fatalf("ruleId = %q", res.RuleID)
	}
	if len(res.Locations) != 1 ||
		res.Locations[0].PhysicalLocation.ArtifactLocation.URI != "src/orphan.go" ||
		res.Locations[0].PhysicalLocation.Region.StartLine != 7 {
		t.Fatalf("locations = %+v", res.Locations)
	}
}

// @test(TRC-SARIF-001.E1#961c4869)
func TestVerifySARIFUnsupportedFormatExitsTwo(t *testing.T) {
	trace := &traceporttest.MockTrace{}
	code, out, errw := runVerifyCLI(t, trace, "verify", "--format", "yaml")
	if code != 2 || out != "" {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, out, errw)
	}
	for _, want := range []string{"json", "md", "sarif"} {
		if !strings.Contains(errw, want) {
			t.Fatalf("diagnostic missing %q: %q", want, errw)
		}
	}
}

// @test(TRC-SARIF-001.E2#1b788b51)
func TestVerifySARIFMapsAllFindingKinds(t *testing.T) {
	trace := &traceporttest.MockTrace{
		VerifyFn: func(ctx context.Context) (*domain.VerifyReport, error) {
			return &domain.VerifyReport{
				OK: false,
				Documents: []domain.VerifyDocument{{
					ID: "AAA-X-001",
					Rows: []domain.VerifyRow{
						{Document: "AAA-X-001", Unit: "S1", Kind: "test", Status: "STALE", OldHash: "11111111", CurrentHash: "22222222", Locations: []domain.Location{{File: "src/a.go", Line: 2}}},
						{Document: "AAA-X-001", Unit: "S2", Kind: "test", Status: "MISSING"},
						{Document: "AAA-X-001", Unit: "S3", Kind: "test", Status: "UNKNOWN", Locations: []domain.Location{{File: "src/a.go", Line: 3}}},
						{Document: "AAA-X-001", Unit: "S4", Kind: "test", Status: "ok", Locations: []domain.Location{{File: "src/a.go", Line: 4}}},
					},
				}},
				Issues: []domain.VerifyIssue{
					{Kind: "malformed", File: "src/a.go", Line: 5, Target: "BAD", Message: "bad tag"},
					{Kind: "orphan", File: "src/a.go", Line: 6, Target: "AAA-X-999", Message: "unknown document"},
					{Kind: "deprecated", File: "src/a.go", Line: 7, Target: "AAA-X-001", Message: "deprecated rule"},
				},
			}, nil
		},
	}
	code, out, errw := runVerifyCLI(t, trace, "verify", "--format", "sarif")
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (stderr=%q)", code, errw)
	}
	got := parseSARIF(t, out)
	if len(got.Runs[0].Results) != 6 {
		t.Fatalf("results = %d, want 6 (%s)", len(got.Runs[0].Results), out)
	}
	wantIDs := []string{
		"TROPIS-STALE", "TROPIS-MISSING", "TROPIS-UNKNOWN",
		"TROPIS-MALFORMED", "TROPIS-ORPHAN", "TROPIS-DEPRECATED",
	}
	for i, want := range wantIDs {
		res := got.Runs[0].Results[i]
		if res.RuleID != want {
			t.Fatalf("result[%d] ruleId = %q, want %q", i, res.RuleID, want)
		}
		if res.Level != "error" || res.Message.Text == "" {
			t.Fatalf("result[%d] = %+v", i, res)
		}
	}
	wantDescriptors := []string{
		"TROPIS-DEPRECATED", "TROPIS-MALFORMED", "TROPIS-MISSING",
		"TROPIS-ORPHAN", "TROPIS-STALE", "TROPIS-UNKNOWN",
	}
	if len(got.Runs[0].Tool.Driver.Rules) != len(wantDescriptors) {
		t.Fatalf("rule descriptors = %+v", got.Runs[0].Tool.Driver.Rules)
	}
	for i, want := range wantDescriptors {
		if got.Runs[0].Tool.Driver.Rules[i].ID != want {
			t.Fatalf("descriptor[%d] = %q, want %q", i, got.Runs[0].Tool.Driver.Rules[i].ID, want)
		}
	}
}

// @test(TRC-SARIF-001.S1#8be0ad1d)
func TestVerifySARIFStaleAndUnknownIssues(t *testing.T) {
	trace := &traceporttest.MockTrace{
		VerifyFn: func(ctx context.Context) (*domain.VerifyReport, error) {
			return &domain.VerifyReport{
				OK: false,
				Issues: []domain.VerifyIssue{
					{
						Kind: "stale", Document: "AAA-X-001", Unit: "I1",
						Target: "AAA-X-001.I1", File: "src/stale_test.go", Line: 9,
						OldHash: "33333333", CurrentHash: "44444444",
					},
					{
						Kind: "unknown", Target: "AAA-X-999",
						File: "src/unknown.go", Line: 3, Message: "unknown target",
					},
				},
			}, nil
		},
	}
	code, out, errw := runVerifyCLI(t, trace, "verify", "--format", "sarif")
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (stderr=%q)", code, errw)
	}
	got := parseSARIF(t, out)
	if len(got.Runs[0].Results) != 2 {
		t.Fatalf("results = %+v, want 2", got.Runs[0].Results)
	}
	stale := got.Runs[0].Results[0]
	if stale.RuleID != "TROPIS-STALE" {
		t.Fatalf("stale ruleId = %q", stale.RuleID)
	}
	for _, want := range []string{"AAA-X-001.I1", "33333333", "44444444"} {
		if !strings.Contains(stale.Message.Text, want) {
			t.Fatalf("stale message %q missing %q", stale.Message.Text, want)
		}
	}
	unknown := got.Runs[0].Results[1]
	if unknown.RuleID != "TROPIS-UNKNOWN" {
		t.Fatalf("unknown ruleId = %q", unknown.RuleID)
	}
	if !strings.Contains(unknown.Message.Text, "AAA-X-999") {
		t.Fatalf("unknown message = %q", unknown.Message.Text)
	}
}

// @test(TRC-SARIF-001.S1#8be0ad1d)
func TestVerifySARIFRowWithMultipleLocations(t *testing.T) {
	trace := &traceporttest.MockTrace{
		VerifyFn: func(ctx context.Context) (*domain.VerifyReport, error) {
			return &domain.VerifyReport{
				OK: false,
				Documents: []domain.VerifyDocument{{
					ID: "AAA-X-001",
					Rows: []domain.VerifyRow{{
						Document: "AAA-X-001", Unit: "S1", Kind: "test", Status: "STALE",
						OldHash: "11111111", CurrentHash: "22222222",
						Locations: []domain.Location{
							{File: "src/a_test.go", Line: 4},
							{File: "src/b_test.go", Line: 8},
						},
					}},
				}},
			}, nil
		},
	}
	code, out, errw := runVerifyCLI(t, trace, "verify", "--format", "sarif")
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (stderr=%q)", code, errw)
	}
	got := parseSARIF(t, out)
	locations := got.Runs[0].Results[0].Locations
	if len(locations) != 2 ||
		locations[0].PhysicalLocation.ArtifactLocation.URI != "src/a_test.go" ||
		locations[0].PhysicalLocation.Region.StartLine != 4 ||
		locations[1].PhysicalLocation.ArtifactLocation.URI != "src/b_test.go" ||
		locations[1].PhysicalLocation.Region.StartLine != 8 {
		t.Fatalf("locations = %+v", locations)
	}
}

// @test(TRC-SARIF-001.S3#2b726425)
func TestVerifySARIFEncodesURIs(t *testing.T) {
	trace := &traceporttest.MockTrace{
		VerifyFn: func(ctx context.Context) (*domain.VerifyReport, error) {
			return &domain.VerifyReport{
				OK: false,
				Issues: []domain.VerifyIssue{{
					Kind: "malformed", Target: "BAD",
					File: "src dir/a#b.go", Line: 2, Message: "bad tag",
				}},
			}, nil
		},
	}
	code, out, errw := runVerifyCLI(t, trace, "verify", "--format", "sarif")
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (stderr=%q)", code, errw)
	}
	got := parseSARIF(t, out)
	uri := got.Runs[0].Results[0].Locations[0].PhysicalLocation.ArtifactLocation.URI
	if uri != "src%20dir/a%23b.go" {
		t.Fatalf("uri = %q, want encoded path", uri)
	}
}

// @test(TRC-SARIF-001.S3#2b726425)
func TestVerifySARIFMalformedEmptyTarget(t *testing.T) {
	trace := &traceporttest.MockTrace{
		VerifyFn: func(ctx context.Context) (*domain.VerifyReport, error) {
			return &domain.VerifyReport{
				OK: false,
				Issues: []domain.VerifyIssue{{
					Kind: "malformed", File: "src/bad.go", Line: 2,
					Message: "empty tag target",
				}},
			}, nil
		},
	}
	code, out, errw := runVerifyCLI(t, trace, "verify", "--format", "sarif")
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (stderr=%q)", code, errw)
	}
	got := parseSARIF(t, out)
	text := got.Runs[0].Results[0].Message.Text
	if !strings.Contains(text, "malformed") || !strings.Contains(text, "(empty target)") {
		t.Fatalf("message = %q", text)
	}
}

// @test(TRC-SARIF-001.E1#961c4869)
func TestVerifySARIFVerifyErrorWritesNoLog(t *testing.T) {
	trace := &traceporttest.MockTrace{
		VerifyFn: func(ctx context.Context) (*domain.VerifyReport, error) {
			return nil, errors.New("boom")
		},
	}
	code, out, errw := runVerifyCLI(t, trace, "verify", "--format", "sarif")
	if code != 1 || out != "" || !strings.Contains(errw, "boom") {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, out, errw)
	}
}
