// Package app implements the CLI context use cases.
package app

import (
	"github.com/JLugagne/tropis/internal/cli/domain/lspport"
	"github.com/JLugagne/tropis/internal/cli/domain/modelport"
	"github.com/JLugagne/tropis/internal/cli/domain/pagesport"
	"github.com/JLugagne/tropis/internal/cli/domain/reportport"
	"github.com/JLugagne/tropis/internal/cli/domain/scaffoldfs"
	"github.com/JLugagne/tropis/internal/cli/domain/serverport"
	"github.com/JLugagne/tropis/internal/cli/domain/traceport"
	"github.com/JLugagne/tropis/internal/cli/domain/upgradeport"
)

// Assets holds the embedded files that the CLI ships in its binary.
type Assets struct {
	Skill   []byte
	Schemas map[string][]byte
}

// Deps are the dependencies of the CLI use cases.
type Deps struct {
	Model    modelport.Model
	Review   reportport.Review
	Trace    traceport.Trace
	Server   serverport.Server
	Pages    pagesport.Pages
	LSP      lspport.Server
	FS       scaffoldfs.FileSystem
	Upgrader upgradeport.Upgrader
	Version  string
	RepoRoot string
	Assets   Assets
}

// App implements every CLI use-case port.
type App struct {
	model    modelport.Model
	review   reportport.Review
	trace    traceport.Trace
	server   serverport.Server
	pages    pagesport.Pages
	lsp      lspport.Server
	fs       scaffoldfs.FileSystem
	upgrader upgradeport.Upgrader
	version  string
	repoRoot string
	assets   Assets
}

// New creates the CLI application.
func New(deps Deps) *App {
	ver := deps.Version
	if ver == "" {
		ver = "dev"
	}
	return &App{
		model:    deps.Model,
		review:   deps.Review,
		trace:    deps.Trace,
		server:   deps.Server,
		pages:    deps.Pages,
		lsp:      deps.LSP,
		fs:       deps.FS,
		upgrader: deps.Upgrader,
		version:  ver,
		repoRoot: deps.RepoRoot,
		assets:   deps.Assets,
	}
}
