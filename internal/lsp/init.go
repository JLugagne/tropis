// Package lsp is the composition root of the LSP bounded context: it wires
// the model and tag adapters, the filesystem adapter and the application into
// the stdio JSON-RPC language server.
package lsp

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/JLugagne/tropis/internal/lsp/app"
	"github.com/JLugagne/tropis/internal/lsp/bridge/modeladapter"
	"github.com/JLugagne/tropis/internal/lsp/bridge/tagadapter"
	"github.com/JLugagne/tropis/internal/lsp/domain"
	"github.com/JLugagne/tropis/internal/lsp/inbound/stdio"
	"github.com/JLugagne/tropis/internal/lsp/outbound/osfs"
	"github.com/JLugagne/tropis/internal/model/domain/usecases/tropisuc"
)

// Deps are the collaborators of the LSP context.
type Deps struct {
	Model  tropisuc.TropisQueries
	Parser domain.TagParser
	FS     domain.FileSystem
}

// Module exposes the stdio language server.
type Module struct {
	model  tropisuc.TropisQueries
	parser domain.TagParser
	fs     domain.FileSystem
}

// New builds the LSP context.
func New(d Deps) (*Module, error) {
	if d.Model == nil {
		return nil, errors.New("lsp: model queries are required")
	}
	parser := d.Parser
	if parser == nil {
		parser = tagadapter.New()
	}
	files := d.FS
	if files == nil {
		files = osfs.New()
	}
	return &Module{model: d.Model, parser: parser, fs: files}, nil
}

var _ domain.Runner = (*Module)(nil)

// Serve runs one language server session and returns the process exit code.
func (m *Module) Serve(ctx context.Context, in io.Reader, out, errw io.Writer) int {
	logf := func(format string, args ...any) {
		if errw != nil {
			_, _ = fmt.Fprintf(errw, format+"\n", args...)
		}
	}
	application := app.New(app.Deps{
		Model:  modeladapter.New(m.model),
		Parser: m.parser,
		FS:     m.fs,
		Logf:   logf,
	})
	return stdio.Serve(ctx, application, in, out, errw)
}
