// Package traceability is the composition root of the traceability bounded
// context: it wires the model bridge, the repository scanner and the confined
// file store into the app and exposes its use-case ports.
package traceability

import (
	"context"
	"errors"
	"time"

	"github.com/JLugagne/tropis/internal/model/domain/usecases/tropisuc"
	"github.com/JLugagne/tropis/internal/traceability/app"
	"github.com/JLugagne/tropis/internal/traceability/bridge/modeladapter"
	tracdomain "github.com/JLugagne/tropis/internal/traceability/domain"
	"github.com/JLugagne/tropis/internal/traceability/domain/sourcescan"
	"github.com/JLugagne/tropis/internal/traceability/domain/usecases/verifyuc"
	"github.com/JLugagne/tropis/internal/traceability/outbound/repofs"
)

// Deps are the shared resources the traceability module needs.
type Deps struct {
	RepoRoot string
	Model    tropisuc.TropisQueries
	Now      func() time.Time
	// Scanner overrides the filesystem scanner when set (tests).
	Scanner sourcescan.Scanner
	// FileStore overrides the confined tag file store when set (tests).
	FileStore sourcescan.TagFileStore
}

// Module exposes the traceability use-case ports to other contexts and the CLI.
type Module struct {
	app *app.App
}

var (
	_ verifyuc.VerifyQueries = (*Module)(nil)
	_ verifyuc.AckCommands   = (*Module)(nil)
)

// New builds the traceability context.
func New(d Deps) (*Module, error) {
	if d.Model == nil {
		return nil, errors.New("traceability: model queries are required")
	}
	root := d.RepoRoot
	if root == "" {
		root = "."
	}
	scanner := d.Scanner
	if scanner == nil {
		scanner = repofs.NewScanner(root)
	}
	files := d.FileStore
	if files == nil {
		files = repofs.NewFileStore(root)
	}
	modelPort := modeladapter.New(d.Model)
	a := app.New(app.Deps{
		Model:   modelPort,
		Scanner: scanner,
		Files:   files,
		Now:     d.Now,
	})
	return &Module{app: a}, nil
}

// Queries returns the traceability read use cases.
func (m *Module) Queries() verifyuc.VerifyQueries { return m.app }

// Commands returns the traceability write use cases.
func (m *Module) Commands() verifyuc.AckCommands { return m.app }

// Verify implements verifyuc.VerifyQueries.
func (m *Module) Verify(ctx context.Context) (*tracdomain.Report, error) {
	return m.app.Verify(ctx)
}

// Report implements verifyuc.VerifyQueries.
func (m *Module) Report(ctx context.Context, id string) (*tracdomain.MappingReport, error) {
	return m.app.Report(ctx, id)
}

// Ack implements verifyuc.AckCommands.
func (m *Module) Ack(ctx context.Context, target, file string) (*tracdomain.AckResult, error) {
	return m.app.Ack(ctx, target, file)
}
