package commands_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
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

func newLSPCLI(t *testing.T, root string) func(out, errw *bytes.Buffer, args ...string) int {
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
	return func(out, errw *bytes.Buffer, args ...string) int {
		return commands.Execute(context.Background(), mod.Queries(), mod.Commands(), out, errw, args)
	}
}

func setStdinFromString(t *testing.T, contents string) {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "stdin-*")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(contents); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = f
	t.Cleanup(func() {
		os.Stdin = old
		_ = f.Close()
	})
}

// @integration(CLI-IN-017#b03b50b4)
func TestLSPCommandRunsStdioServer(t *testing.T) {
	root := t.TempDir()
	run := newLSPCLI(t, root)

	setStdinFromString(t, frameJSON(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"capabilities":{}}}`)+
		frameJSON(`{"jsonrpc":"2.0","id":2,"method":"shutdown","params":null}`)+
		frameJSON(`{"jsonrpc":"2.0","method":"exit"}`))
	var out, errw bytes.Buffer
	code := run(&out, &errw, "lsp")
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

	setStdinFromString(t, frameJSON(`{"jsonrpc":"2.0","method":"exit"}`))
	out.Reset()
	errw.Reset()
	code = run(&out, &errw, "lsp")
	if code != 1 {
		t.Fatalf("tropis lsp exit before shutdown = %d, want 1; stderr=%s", code, errw.String())
	}
	if out.Len() != 0 {
		t.Fatalf("tropis lsp exit before shutdown stdout = %q, want empty", out.String())
	}

	out.Reset()
	errw.Reset()
	code = run(&out, &errw, "lsp", "extra")
	if code != 2 {
		t.Fatalf("tropis lsp extra exit = %d, want 2; stderr=%s", code, errw.String())
	}
}
