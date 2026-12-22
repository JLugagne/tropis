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
	"github.com/JLugagne/tropis/internal/model"
	"github.com/JLugagne/tropis/internal/review"
	"github.com/JLugagne/tropis/internal/traceability"
	webdom "github.com/JLugagne/tropis/internal/web/domain"
)

type fakeServer struct{}

func (fakeServer) Serve(ctx context.Context, in webdom.ServeInput) error { return nil }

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
	mod, err := cli.New(cli.Deps{
		RepoRoot:       root,
		Model:          m.Queries(),
		ModelCommands:  m.Commands(),
		Review:         rv.Queries(),
		ReviewCommands: rv.Commands(),
		Trace:          tr.Queries(),
		Ack:            tr.Commands(),
		Web:            fakeServer{},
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
	if !strings.Contains(out, "## Statement") {
		t.Fatalf("describe markdown missing statement: %s", out)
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
	code, _, errw = runInit("skill", "--install")
	if code != 0 {
		t.Fatalf("skill install exit=%d stderr=%s", code, errw)
	}
	if _, err := os.Stat(filepath.Join(dir, ".claude", "skills", "tropis", "SKILL.md")); err != nil {
		t.Fatalf("installed skill missing: %v", err)
	}
}
