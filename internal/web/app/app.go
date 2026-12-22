// Package app implements the web use-case ports by orchestrating the model,
// review and traceability ports and the confined file store. Dependencies are
// injected through New.
package app

import (
	"sync"
	"time"

	"github.com/JLugagne/tropis/internal/web/domain/filestore"
	"github.com/JLugagne/tropis/internal/web/domain/modelport"
	"github.com/JLugagne/tropis/internal/web/domain/reviewport"
	"github.com/JLugagne/tropis/internal/web/domain/traceport"
)

// Deps are the app's collaborators; Now defaults to time.Now.
type Deps struct {
	Model  modelport.Model
	Review reviewport.Review
	Trace  traceport.Verify
	Files  filestore.FileStore
	Now    func() time.Time
}

// App implements every web use-case port. Mutations are serialized with a
// mutex so concurrent writes never lose updates.
type App struct {
	model  modelport.Model
	review reviewport.Review
	trace  traceport.Verify
	files  filestore.FileStore
	now    func() time.Time
	mu     sync.Mutex
}

// New builds the web app.
func New(d Deps) *App {
	now := d.Now
	if now == nil {
		now = time.Now
	}
	return &App{
		model:  d.Model,
		review: d.Review,
		trace:  d.Trace,
		files:  d.Files,
		now:    now,
	}
}
