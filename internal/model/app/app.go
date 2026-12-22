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
	Now  func() time.Time
}

// App implements the model use-case ports.
type App struct {
	repo tropisrepo.Repository
	now  func() time.Time
}

// New builds the model app.
func New(d Deps) *App {
	now := d.Now
	if now == nil {
		now = time.Now
	}
	return &App{repo: d.Repo, now: now}
}
