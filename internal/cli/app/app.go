// Package app implements the CLI context use cases.
package app

import (
	"github.com/JLugagne/tropis/internal/cli/domain/lspport"
	"github.com/JLugagne/tropis/internal/cli/domain/modelport"
	"github.com/JLugagne/tropis/internal/cli/domain/reportport"
	"github.com/JLugagne/tropis/internal/cli/domain/scaffoldfs"
	"github.com/JLugagne/tropis/internal/cli/domain/serverport"
	"github.com/JLugagne/tropis/internal/cli/domain/traceport"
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
	LSP      lspport.Server
	FS       scaffoldfs.FileSystem
	RepoRoot string
	Assets   Assets
}

// App implements every CLI use-case port.
type App struct {
	model    modelport.Model
	review   reportport.Review
	trace    traceport.Trace
	server   serverport.Server
	lsp      lspport.Server
	fs       scaffoldfs.FileSystem
	repoRoot string
	assets   Assets
}

// New creates the CLI application.
func New(deps Deps) *App {
	return &App{
		model:    deps.Model,
		review:   deps.Review,
		trace:    deps.Trace,
		server:   deps.Server,
		lsp:      deps.LSP,
		fs:       deps.FS,
		repoRoot: deps.RepoRoot,
		assets:   deps.Assets,
	}
}
