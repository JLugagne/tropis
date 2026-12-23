package commands_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/JLugagne/tropis/internal/cli"
	"github.com/JLugagne/tropis/internal/cli/inbound/commands"
	"github.com/JLugagne/tropis/internal/lsp"
	"github.com/JLugagne/tropis/internal/model"
	"github.com/JLugagne/tropis/internal/review"
	"github.com/JLugagne/tropis/internal/traceability"
)

func frameJSON(body string) string {
	return fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(body), body)
}

func newLSPCLI(t *testing.T, root string) func(in, out, errw *bytes.Buffer, args ...string) int {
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
	mod, err := cli.New(cli.Deps{
		RepoRoot:       root,
		Model:          m.Queries(),
		ModelCommands:  m.Commands(),
		Review:         rv.Queries(),
		ReviewCommands: rv.Commands(),
		Trace:          tr.Queries(),
		Ack:            tr.Commands(),
		Web:            fakeServer{},
		LSP:            lm,
	})
	if err != nil {
		t.Fatal(err)
	}
	return func(in, out, errw *bytes.Buffer, args ...string) int {
		return commands.ExecuteWithInput(context.Background(), mod.Queries(), mod.Commands(), in, out, errw, args)
	}
}

// @integration(CLI-IN-017#b03b50b4)
func TestLSPCommandRunsStdioServer(t *testing.T) {
	root := t.TempDir()
	run := newLSPCLI(t, root)

	in := bytes.NewBufferString(frameJSON(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"capabilities":{}}}`) +
		frameJSON(`{"jsonrpc":"2.0","id":2,"method":"shutdown","params":null}`) +
		frameJSON(`{"jsonrpc":"2.0","method":"exit"}`))
	var out, errw bytes.Buffer
	code := run(in, &out, &errw, "lsp")
	if code != 0 {
		t.Fatalf("tropis lsp exit = %d, stderr=%s", code, errw.String())
	}
	got := out.String()
	if !bytes.HasPrefix(out.Bytes(), []byte("Content-Length: ")) || !bytes.Contains(out.Bytes(), []byte(`"hoverProvider":true`)) {
		t.Fatalf("tropis lsp stdout = %q, want framed initialize response", got)
	}
	if errw.Len() != 0 {
		t.Fatalf("tropis lsp stderr = %q, want empty", errw.String())
	}

	in = bytes.NewBufferString(frameJSON(`{"jsonrpc":"2.0","method":"exit"}`))
	out.Reset()
	errw.Reset()
	code = run(in, &out, &errw, "lsp")
	if code != 1 {
		t.Fatalf("tropis lsp exit before shutdown = %d, want 1; stderr=%s", code, errw.String())
	}
	if out.Len() != 0 {
		t.Fatalf("tropis lsp exit before shutdown stdout = %q, want empty", out.String())
	}

	out.Reset()
	errw.Reset()
	code = run(bytes.NewBuffer(nil), &out, &errw, "lsp", "extra")
	if code != 2 {
		t.Fatalf("tropis lsp extra exit = %d, want 2; stderr=%s", code, errw.String())
	}
}

func TestLSPCommandWritesCPUAndMemoryProfiles(t *testing.T) {
	root := t.TempDir()
	run := newLSPCLI(t, root)
	cpuPath := filepath.Join(root, "cpu.prof")
	memPath := filepath.Join(root, "mem.prof")
	in := bytes.NewBufferString(frameJSON(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"capabilities":{}}}`) +
		frameJSON(`{"jsonrpc":"2.0","id":2,"method":"shutdown","params":null}`) +
		frameJSON(`{"jsonrpc":"2.0","method":"exit"}`))
	var out, errw bytes.Buffer
	code := run(in, &out, &errw, "lsp", "--cpuprof", cpuPath, "--memprof", memPath)
	if code != 0 {
		t.Fatalf("tropis lsp --cpuprof/--memprof exit = %d, stderr=%s", code, errw.String())
	}
	for name, path := range map[string]string{"cpu": cpuPath, "memory": memPath} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s profile: %v", name, err)
		}
		if len(data) < 2 || data[0] != 0x1f || data[1] != 0x8b {
			t.Fatalf("%s profile is not a gzip pprof file: %x", name, data[:min(len(data), 8)])
		}
	}
}

func TestLSPCommandRejectsInvalidProfilePath(t *testing.T) {
	root := t.TempDir()
	run := newLSPCLI(t, root)
	badPath := filepath.Join(root, "missing", "cpu.prof")
	var out, errw bytes.Buffer
	code := run(bytes.NewBuffer(nil), &out, &errw, "lsp", "--cpuprof", badPath)
	if code != 1 {
		t.Fatalf("tropis lsp invalid --cpuprof exit = %d, want 1; stderr=%s", code, errw.String())
	}
	if !bytes.Contains(errw.Bytes(), []byte("cpu profile")) {
		t.Fatalf("tropis lsp invalid --cpuprof stderr = %q, want profile error", errw.String())
	}
	if out.Len() != 0 {
		t.Fatalf("tropis lsp invalid --cpuprof stdout = %q, want empty", out.String())
	}
}
