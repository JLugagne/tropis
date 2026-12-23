// Package model is the specification model context. init.go is its
// composition root: it builds the YAML repository, the app and exposes the
// context's use-case ports as a Module.
package model

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/JLugagne/tropis/internal/model/app"
	"github.com/JLugagne/tropis/internal/model/domain/repositories/tropisrepo"
	"github.com/JLugagne/tropis/internal/model/domain/usecases/tropisuc"
	"github.com/JLugagne/tropis/internal/model/outbound/yamlrepo"
)

// Deps are the shared resources the model module needs.
type Deps struct {
	RepoRoot string
	Logger   *slog.Logger
	Now      func() time.Time
	// Repo overrides the filesystem repository when set (tests).
	Repo tropisrepo.Repository
}

// Module exposes the model use-case ports to other contexts and the CLI.
type Module struct {
	queries  tropisuc.TropisQueries
	commands tropisuc.TropisCommands
}

// New builds the model context.
func New(d Deps) (*Module, error) {
	repo := d.Repo
	var repoFactory func(string) tropisrepo.Repository
	if repo == nil {
		root := d.RepoRoot
		if root == "" {
			root = "."
		}
		repo = yamlrepo.New(root)
		repoFactory = func(root string) tropisrepo.Repository {
			return yamlrepo.New(root)
		}
	}
	a := app.New(app.Deps{Repo: repo, RepoFactory: repoFactory, Now: d.Now})
	return &Module{queries: a, commands: a}, nil
}

// Queries returns the model read use cases.
func (m *Module) Queries() tropisuc.TropisQueries { return m.queries }

// Commands returns the model write use cases.
func (m *Module) Commands() tropisuc.TropisCommands { return m.commands }

// FindRepoRoot walks up from start to the directory that contains .tropis.yaml.
func FindRepoRoot(start string) (string, error) {
	dir, err := os.Getwd()
	if err == nil && start != "" {
		dir = start
	}
	if err != nil && start == "" {
		return "", err
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(abs + string(os.PathSeparator) + ".tropis.yaml"); err == nil {
			return abs, nil
		}
		parent := parentDir(abs)
		if parent == abs {
			return "", fmt.Errorf(".tropis.yaml not found from %s", dir)
		}
		abs = parent
	}
}

func parentDir(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' {
			if i == 0 {
				return "/"
			}
			return p[:i]
		}
	}
	return p
}
