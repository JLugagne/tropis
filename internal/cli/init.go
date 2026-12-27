// Package cli is the composition root of the CLI bounded context: it embeds
// the schema and skill assets, builds the bridges to the other contexts and
// exposes the CLI use-case ports.
package cli

import (
	"context"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"

	"github.com/JLugagne/tropis/internal/cli/app"
	"github.com/JLugagne/tropis/internal/cli/bridge/lspadapter"
	"github.com/JLugagne/tropis/internal/cli/bridge/modeladapter"
	"github.com/JLugagne/tropis/internal/cli/bridge/reviewadapter"
	"github.com/JLugagne/tropis/internal/cli/bridge/traceadapter"
	"github.com/JLugagne/tropis/internal/cli/bridge/webadapter"
	"github.com/JLugagne/tropis/internal/cli/domain/pagesport"
	"github.com/JLugagne/tropis/internal/cli/domain/scaffoldfs"
	"github.com/JLugagne/tropis/internal/cli/domain/upgradeport"
	"github.com/JLugagne/tropis/internal/cli/domain/usecases/cliuc"
	"github.com/JLugagne/tropis/internal/cli/inbound/commands"
	"github.com/JLugagne/tropis/internal/cli/outbound/githubrelease"
	"github.com/JLugagne/tropis/internal/cli/outbound/osfs"
	lspdom "github.com/JLugagne/tropis/internal/lsp/domain"
	"github.com/JLugagne/tropis/internal/model/domain/usecases/tropisuc"
	"github.com/JLugagne/tropis/internal/review/domain/usecases/reviewuc"
	"github.com/JLugagne/tropis/internal/traceability/domain/usecases/verifyuc"
	webdom "github.com/JLugagne/tropis/internal/web/domain"
)

//go:embed assets/SKILL.md assets/schema/*.json
var embedded embed.FS

// Deps are the collaborators of the CLI context.
type Deps struct {
	RepoRoot       string
	Model          tropisuc.TropisQueries
	ModelCommands  tropisuc.TropisCommands
	Review         reviewuc.ReviewQueries
	ReviewCommands reviewuc.ReviewCommands
	Trace          verifyuc.VerifyQueries
	Ack            verifyuc.AckCommands
	Web            webdom.Server
	Pages          webdom.SiteExporter
	LSP            lspdom.Runner
	FS             scaffoldfs.FileSystem
	Upgrader       upgradeport.Upgrader
	Version        string
}

// Module exposes the CLI use-case ports.
type Module struct {
	application *app.App
}

// New builds the CLI context.
func New(d Deps) (*Module, error) {
	if d.Model == nil || d.ModelCommands == nil {
		return nil, fmt.Errorf("cli: model queries and commands are required")
	}
	if d.Review == nil || d.ReviewCommands == nil {
		return nil, fmt.Errorf("cli: review queries and commands are required")
	}
	if d.Trace == nil || d.Ack == nil {
		return nil, fmt.Errorf("cli: traceability queries and commands are required")
	}
	fileSystem := d.FS
	if fileSystem == nil {
		fileSystem = osfs.New()
	}
	assets, err := loadAssets()
	if err != nil {
		return nil, err
	}
	var pages pagesport.Pages
	if d.Pages != nil {
		pages = webadapter.NewPages(d.Pages)
	}
	version := d.Version
	if version == "" {
		version = "dev"
	}
	upgrader := d.Upgrader
	if upgrader == nil {
		upgrader = githubrelease.New(githubrelease.Options{
			Token:     os.Getenv("GITHUB_TOKEN"),
			UserAgent: "tropis/" + version,
		})
	}
	application := app.New(app.Deps{
		Model:    modeladapter.New(d.Model, d.ModelCommands),
		Review:   reviewadapter.New(d.Review, d.ReviewCommands),
		Trace:    traceadapter.New(d.Trace, d.Ack),
		Server:   webadapter.New(d.Web),
		Pages:    pages,
		LSP:      lspadapter.New(d.LSP),
		FS:       fileSystem,
		Upgrader: upgrader,
		Version:  version,
		RepoRoot: d.RepoRoot,
		Assets:   assets,
	})
	return &Module{application: application}, nil
}

func loadAssets() (app.Assets, error) {
	skill, err := embedded.ReadFile("assets/SKILL.md")
	if err != nil {
		return app.Assets{}, fmt.Errorf("cli: read embedded skill: %w", err)
	}
	entries, err := fs.ReadDir(embedded, "assets/schema")
	if err != nil {
		return app.Assets{}, fmt.Errorf("cli: read embedded schemas: %w", err)
	}
	schemas := make(map[string][]byte, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		p := path.Join("assets/schema", e.Name())
		data, err := embedded.ReadFile(p)
		if err != nil {
			return app.Assets{}, fmt.Errorf("cli: read embedded schema %s: %w", e.Name(), err)
		}
		schemas[e.Name()] = data
	}
	return app.Assets{Skill: skill, Schemas: schemas}, nil
}

// Queries returns the CLI read use cases.
func (m *Module) Queries() cliuc.Queries { return m.application }

// Commands returns the CLI write use cases.
func (m *Module) Commands() cliuc.Commands { return m.application }

// Execute runs the CLI command tree with args and returns the exit code.
func (m *Module) Execute(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	return commands.Execute(ctx, m.application, m.application, stdout, stderr, args)
}
