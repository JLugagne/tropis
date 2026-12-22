package domain

import "context"

// ServeInput configures the local HTTP server started by Serve.
type ServeInput struct {
	// Addr is the listen address. An empty value means 127.0.0.1:8080.
	Addr string
	// Token is the review token. A non-loopback address requires it.
	Token string
	// NoToken disables review token authentication on loopback addresses only.
	NoToken bool
	// OnReady is called after the listener succeeds with the base URL and the
	// effective review token.
	OnReady func(url, token string)
}

// Server starts the local HTTP server and blocks until ctx is cancelled or the
// server fails.
type Server interface {
	Serve(ctx context.Context, in ServeInput) error
}
