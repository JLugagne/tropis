// Package review is the composition root of the review bounded context: it
// builds the model adapter, injects it into the app and exposes the review
// use-case ports.
package review

import (
	"fmt"
	"time"

	"github.com/JLugagne/tropis/internal/model/domain/usecases/tropisuc"
	"github.com/JLugagne/tropis/internal/review/app"
	"github.com/JLugagne/tropis/internal/review/bridge/modeladapter"
	"github.com/JLugagne/tropis/internal/review/domain/modelport"
	"github.com/JLugagne/tropis/internal/review/domain/usecases/reviewuc"
)

// Deps are the collaborators of the review context. Model and ModelCommands
// are the upstream model use-case ports. Port overrides the bridge for tests.
type Deps struct {
	Model         tropisuc.TropisQueries
	ModelCommands tropisuc.TropisCommands
	Now           func() time.Time
	Port          modelport.ModelPort
}

// Module exposes the review use-case ports to other contexts and the CLI.
type Module struct {
	application *app.App
}

// New wires the review context.
func New(d Deps) (*Module, error) {
	port := d.Port
	if port == nil {
		if d.Model == nil || d.ModelCommands == nil {
			return nil, fmt.Errorf("review: Model queries and ModelCommands are required")
		}
		port = modeladapter.New(d.Model, d.ModelCommands)
	}
	application := app.New(app.Deps{Port: port, Now: d.Now})
	return &Module{application: application}, nil
}

// Queries returns the review read use cases.
func (m *Module) Queries() reviewuc.ReviewQueries { return m.application }

// Commands returns the review write use cases.
func (m *Module) Commands() reviewuc.ReviewCommands { return m.application }
