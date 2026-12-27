package commands_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JLugagne/tropis/internal/cli"
	"github.com/JLugagne/tropis/internal/cli/inbound/commands"
	"github.com/JLugagne/tropis/internal/lsp"
	"github.com/JLugagne/tropis/internal/model"
	"github.com/JLugagne/tropis/internal/review"
	"github.com/JLugagne/tropis/internal/traceability"
	"github.com/JLugagne/tropis/internal/web"
	webdom "github.com/JLugagne/tropis/internal/web/domain"
)

type fakeServer struct {
	last *webdom.ServeInput
}

func (f fakeServer) Serve(ctx context.Context, in webdom.ServeInput) error {
	if f.last != nil {
		*f.last = in
	}
	if in.OnReady != nil {
		in.OnReady("http://"+in.Addr, in.Token)
	}
	return nil
}

func newRealCLI(t *testing.T) func(args ...string) (int, string, string) {
	t.Helper()
	root, err := filepath.Abs("../../../..")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".tropis.yaml")); err != nil {
		t.Skip("repository root not found")
	}
	return newCLIAt(t, root)
}

func newCLIAt(t *testing.T, root string) func(args ...string) (int, string, string) {
	t.Helper()
	m, err := model.New(model.Deps{RepoRoot: root})
	if err != nil {
		t.Fatal(err)
	}
	tr, err := traceability.New(traceability.Deps{RepoRoot: root, Model: m.Queries()})
	if err != nil {
		t.Fatal(err)
	}
	rv, err := review.New(review.Deps{Model: m.Queries(), ModelCommands: m.Commands()})
	if err != nil {
		t.Fatal(err)
	}
	lm, err := lsp.New(lsp.Deps{Model: m.Queries()})
	if err != nil {
		t.Fatal(err)
	}
	wm, err := web.New(web.Deps{
		RepoRoot:       root,
		Model:          m.Queries(),
		Review:         rv.Queries(),
		ReviewCommands: rv.Commands(),
		Verify:         tr.Queries(),
	})
	if err != nil {
		t.Fatal(err)
	}
	mod, err := cli.New(cli.Deps{
		RepoRoot:       root,
		Model:          m.Queries(),
		ModelCommands:  m.Commands(),
		Review:         rv.Queries(),
		ReviewCommands: rv.Commands(),
		Trace:          tr.Queries(),
		Ack:            tr.Commands(),
		Web:            fakeServer{},
		Pages:          wm,
		LSP:            lm,
	})
	if err != nil {
		t.Fatal(err)
	}
	return func(args ...string) (int, string, string) {
		var out, errw bytes.Buffer
		code := commands.Execute(context.Background(), mod.Queries(), mod.Commands(), &out, &errw, args)
		return code, out.String(), errw.String()
	}
}

// @test(CLI-HASH-001.S1#e1e29c65)
// @integration(CLI-CHK-001.S1#076c7213, CLI-DESC-001.S1#3ca89867, CLI-DESC-001.S3#2fe2f7c6, CLI-DESC-001.E1#dbf8e27e)
func TestRealRepositoryCheckAndDescribe(t *testing.T) {
	run := newRealCLI(t)
	code, out, errw := run("check")
	if code != 0 {
		t.Fatalf("check exit = %d, stdout=%s stderr=%s", code, out, errw)
	}
	if !strings.Contains(out, `"ok":true`) {
		t.Fatalf("unexpected check output: %s", out)
	}

	code, out, errw = run("describe", "MDL-HASH-001")
	if code != 0 {
		t.Fatalf("describe exit = %d, stderr=%s", code, errw)
	}
	for _, want := range []string{"## Statement", "## Terms", "**Rule**", "Requirement document", "## Invariants", "## Scenarios", "## Errors", "## Links"} {
		if !strings.Contains(out, want) {
			t.Fatalf("describe markdown missing %q:\n%s", want, out)
		}
	}

	code, out, errw = run("hash", "MDL-HASH-001")
	if code != 0 {
		t.Fatalf("hash exit = %d, stderr=%s", code, errw)
	}
	var hv struct {
		ID           string            `json:"id"`
		Hash         string            `json:"hash"`
		GlossaryHash string            `json:"glossary_hash"`
		Units        map[string]string `json:"units"`
	}
	if err := json.Unmarshal([]byte(out), &hv); err != nil {
		t.Fatalf("hash output is not JSON: %v", err)
	}
	if hv.ID != "MDL-HASH-001" || hv.Hash == "" || hv.GlossaryHash == "" || len(hv.Units) == 0 {
		t.Fatalf("unexpected hash view: %s", out)
	}

	code, out, errw = run("describe", "UNKNOWN-999")
	if code != 1 {
		t.Fatalf("unknown describe exit = %d, stdout=%s", code, out)
	}
	if out != "" || !strings.Contains(errw, "UNKNOWN-999") {
		t.Fatalf("diagnostic = %q stdout=%q", errw, out)
	}
}

// @integration(CLI-REP-001.S2#92f73b95)
func TestRealRepositoryReport(t *testing.T) {
	run := newRealCLI(t)
	code, out, errw := run("report")
	if code != 0 {
		t.Fatalf("report exit = %d, stderr = %s", code, errw)
	}
	var report struct {
		Rules     []struct{ ID string } `json:"rules"`
		Ingresses []struct{ ID string } `json:"ingresses"`
	}
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("report output is not JSON: %v (%s)", err, out)
	}
	if len(report.Rules) == 0 || len(report.Ingresses) == 0 {
		t.Fatalf("report is empty: %s", out)
	}

	code, out, errw = run("report", "MDL-HASH-001")
	if code != 0 {
		t.Fatalf("report single rule exit = %d, stderr = %s", code, errw)
	}
	var single struct {
		Rules     []struct{ ID string } `json:"rules"`
		Ingresses []struct{ ID string } `json:"ingresses"`
	}
	if err := json.Unmarshal([]byte(out), &single); err != nil {
		t.Fatalf("single report output is not JSON: %v (%s)", err, out)
	}
	if len(single.Rules) != 1 || single.Rules[0].ID != "MDL-HASH-001" || len(single.Ingresses) != 0 {
		t.Fatalf("unexpected single rule report: %s", out)
	}

	code, out, errw = run("report", "MDL-HASH-001", "--format", "md")
	if code != 0 {
		t.Fatalf("report markdown exit = %d, stderr = %s", code, errw)
	}
	for _, want := range []string{"# Implementation report", "### MDL-HASH-001", "#### Scenario S1"} {
		if !strings.Contains(out, want) {
			t.Fatalf("report markdown missing %q:\n%s", want, out)
		}
	}

	code, out, errw = run("report", "UNKNOWN-999")
	if code != 1 || out != "" || !strings.Contains(errw, "UNKNOWN-999") {
		t.Fatalf("unknown report exit=%d stdout=%q stderr=%q", code, out, errw)
	}
}

// @integration(CLI-SKILL-001.S1#3db79070, CLI-SKILL-001.S2#8d2e0af9)
func TestRealRepositorySkillAndInit(t *testing.T) {
	run := newRealCLI(t)
	code, out, errw := run("skill")
	if code != 0 || !strings.Contains(out, "tropis describe") {
		t.Fatalf("skill exit=%d stderr=%s", code, errw)
	}

	dir := t.TempDir()
	code, out, errw = run("init", dir)
	if code != 0 {
		t.Fatalf("init exit=%d stderr=%s", code, errw)
	}
	var rep struct {
		Root    string   `json:"root"`
		Created []string `json:"created"`
		Skipped []string `json:"skipped"`
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("init output: %v (%s)", err, out)
	}
	if len(rep.Created) == 0 {
		t.Fatalf("init created nothing: %s", out)
	}
	if _, err := os.Stat(filepath.Join(dir, ".tropis.yaml")); err != nil {
		t.Fatal("config not created")
	}
	code, out, _ = run("init", dir)
	if code != 0 || !strings.Contains(out, `"created":[]`) {
		t.Fatalf("second init exit=%d out=%s", code, out)
	}

	// A scaffolded repository passes check and can install the skill.
	runInit := newCLIAt(t, dir)
	code, out, errw = runInit("check")
	if code != 0 {
		t.Fatalf("check in initialized repo exit=%d out=%s stderr=%s", code, out, errw)
	}
	code, out, errw = runInit("skill", "--install")
	if code != 0 {
		t.Fatalf("skill install exit=%d stderr=%s", code, errw)
	}
	if !strings.Contains(out, filepath.Join(dir, ".claude", "skills", "tropis", "SKILL.md")) ||
		!strings.Contains(out, filepath.Join(dir, ".agents", "skills", "tropis", "SKILL.md")) {
		t.Fatalf("skill install output missing paths: %s", out)
	}
	for _, rel := range []string{
		".claude/skills/tropis/SKILL.md",
		".agents/skills/tropis/SKILL.md",
	} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("installed skill missing at %s: %v", rel, err)
		}
	}
}

func TestServeNoTokenFlagWiring(t *testing.T) {
	root, err := filepath.Abs("../../../..")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".tropis.yaml")); err != nil {
		t.Skip("repository root not found")
	}
	var got webdom.ServeInput
	m, err := model.New(model.Deps{RepoRoot: root})
	if err != nil {
		t.Fatal(err)
	}
	tr, err := traceability.New(traceability.Deps{RepoRoot: root, Model: m.Queries()})
	if err != nil {
		t.Fatal(err)
	}
	rv, err := review.New(review.Deps{Model: m.Queries(), ModelCommands: m.Commands()})
	if err != nil {
		t.Fatal(err)
	}
	mod, err := cli.New(cli.Deps{
		RepoRoot:       root,
		Model:          m.Queries(),
		ModelCommands:  m.Commands(),
		Review:         rv.Queries(),
		ReviewCommands: rv.Commands(),
		Trace:          tr.Queries(),
		Ack:            tr.Commands(),
		Web:            fakeServer{last: &got},
	})
	if err != nil {
		t.Fatal(err)
	}
	var out, errw bytes.Buffer
	code := commands.Execute(context.Background(), mod.Queries(), mod.Commands(), &out, &errw, []string{"serve", "--no-token"})
	if code != 0 {
		t.Fatalf("serve --no-token exit=%d stderr=%s", code, errw.String())
	}
	if !got.NoToken {
		t.Fatal("ServeInput.NoToken = false, want true")
	}
	if !strings.Contains(out.String(), "review token: disabled (--no-token)") {
		t.Fatalf("stdout = %q, want disabled notice", out.String())
	}
}
