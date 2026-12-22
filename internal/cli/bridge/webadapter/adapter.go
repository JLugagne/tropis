// Package webadapter implements the CLI server port from the web context's
// Server interface.
package webadapter

import (
	"context"

	clidom "github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/serverport"
	webdom "github.com/JLugagne/tropis/internal/web/domain"
)

type adapter struct {
	server webdom.Server
}

// New creates a web bridge for the CLI context.
func New(server webdom.Server) serverport.Server {
	return &adapter{server: server}
}

func (a *adapter) Serve(ctx context.Context, in clidom.ServeInput) error {
	return a.server.Serve(ctx, webdom.ServeInput{
		Addr:    in.Addr,
		Token:   in.Token,
		NoToken: in.NoToken,
		OnReady: in.OnReady,
	})
}
