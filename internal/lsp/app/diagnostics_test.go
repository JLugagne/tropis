package app_test

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	lspapp "github.com/JLugagne/tropis/internal/lsp/app"
	"github.com/JLugagne/tropis/internal/lsp/bridge/tagadapter"
	lspdom "github.com/JLugagne/tropis/internal/lsp/domain"
	"github.com/JLugagne/tropis/internal/lsp/outbound/osfs"
)

type countingModel struct {
	loads int
}

func (m *countingModel) ConfigAt(ctx context.Context, repoRoot string) (lspdom.Config, error) {
	return lspdom.Config{Root: "docs/specs", Tags: []string{"test"}}, nil
}

func (m *countingModel) LoadAt(ctx context.Context, repoRoot string) (*lspdom.Referential, error) {
	m.loads++
	return &lspdom.Referential{
		Rules:     map[string]*lspdom.Rule{},
		Ingresses: map[string]*lspdom.Ingress{},
	}, nil
}

func TestDocumentWithoutTagsSkipsReferentialLoad(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".tropis.yaml"), []byte("root: docs/specs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	model := &countingModel{}
	a := lspapp.New(lspapp.Deps{Model: model, Parser: tagadapter.New(), FS: osfs.New()})
	docPath := filepath.Join(root, "src", "plain.go")
	uri := (&url.URL{Scheme: "file", Path: filepath.ToSlash(docPath)}).String()

	open := lspdom.DidOpenTextDocumentParams{TextDocument: lspdom.TextDocumentItem{
		URI: uri, LanguageID: "go", Version: 1, Text: "package plain\nfunc f() {}\n",
	}}
	pub := a.DidOpen(context.Background(), open)
	if len(pub) != 1 || len(pub[0].Diagnostics) != 0 {
		t.Fatalf("DidOpen diagnostics = %+v, want one empty result", pub)
	}
	change := lspdom.DidChangeTextDocumentParams{
		TextDocument:   lspdom.VersionedTextDocumentIdentifier{URI: uri, Version: 2},
		ContentChanges: []lspdom.TextDocumentContentChangeEvent{{Text: "package plain\nfunc g() {}\n"}},
	}
	pub = a.DidChange(context.Background(), change)
	if len(pub) != 1 || len(pub[0].Diagnostics) != 0 {
		t.Fatalf("DidChange diagnostics = %+v, want one empty result", pub)
	}
	if model.loads != 0 {
		t.Fatalf("LoadAt calls for document without tags = %d, want 0", model.loads)
	}
	open.TextDocument.Text = "// @test(ABC-DEF-001#12345678)\n"
	pub = a.DidOpen(context.Background(), open)
	if len(pub) != 1 || len(pub[0].Diagnostics) != 1 {
		t.Fatalf("DidOpen diagnostics = %+v, want one orphan diagnostic", pub)
	}
	if model.loads != 1 {
		t.Fatalf("LoadAt calls for tagged document = %d, want 1", model.loads)
	}
}
