// Package app implements the model context's use-case ports by orchestrating
// the repository, domain entities and pure services. Dependencies are injected
// through New.
package app

import (
	"time"

	"github.com/JLugagne/tropis/internal/model/domain/repositories/tropisrepo"
)

// Deps are the app's collaborators; Now defaults to time.Now.
type Deps struct {
	Repo tropisrepo.Repository
	// RepoFactory opens a repository for a given repository root. When nil,
	// root-scoped operations fall back to Repo.
	RepoFactory func(repoRoot string) tropisrepo.Repository
	Now         func() time.Time
}

// App implements the model use-case ports.
type App struct {
	repo        tropisrepo.Repository
	repoFactory func(repoRoot string) tropisrepo.Repository
	now         func() time.Time
}

// New builds the model app.
func New(d Deps) *App {
	now := d.Now
	if now == nil {
		now = time.Now
	}
	return &App{repo: d.Repo, repoFactory: d.RepoFactory, now: now}
}

func (a *App) repoFor(root string) tropisrepo.Repository {
	if root == "" || a.repoFactory == nil {
		return a.repo
	}
	return a.repoFactory(root)
}
