// Package app implements the traceability use-case ports by orchestrating the
// model port, the repository scanner and the confined tag file store.
package app

import (
	"time"

	"github.com/JLugagne/tropis/internal/traceability/domain/modelport"
	"github.com/JLugagne/tropis/internal/traceability/domain/sourcescan"
)

// Deps are the app's collaborators; Now defaults to time.Now.
type Deps struct {
	Model   modelport.Model
	Scanner sourcescan.Scanner
	Files   sourcescan.TagFileStore
	Now     func() time.Time
}

// App implements every traceability use-case port.
type App struct {
	model   modelport.Model
	scanner sourcescan.Scanner
	files   sourcescan.TagFileStore
	now     func() time.Time
}

// New builds the traceability app.
func New(d Deps) *App {
	now := d.Now
	if now == nil {
		now = time.Now
	}
	return &App{
		model:   d.Model,
		scanner: d.Scanner,
		files:   d.Files,
		now:     now,
	}
}
