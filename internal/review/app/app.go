// Package app implements the review use-case ports by orchestrating the model
// port and the review domain. Dependencies are injected through New.
package app

import (
	"time"

	"github.com/JLugagne/tropis/internal/review/domain/modelport"
)

// Deps are the app's collaborators; Now defaults to time.Now.
type Deps struct {
	Port modelport.ModelPort
	Now  func() time.Time
}

// App implements every review use-case port.
type App struct {
	port modelport.ModelPort
	now  func() time.Time
}

// New builds the review app.
func New(d Deps) *App {
	now := d.Now
	if now == nil {
		now = time.Now
	}
	return &App{port: d.Port, now: now}
}
