package http

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// Serve listens on addr and serves handler until ctx is cancelled or the
// server fails. OnReady is called after the listener succeeds.
// @implements(WEB-SRV-001#f7ec2190)
func Serve(ctx context.Context, handler http.Handler, addr, reviewToken string, onReady func(url, token string)) error {
	var listenConfig net.ListenConfig
	ln, err := listenConfig.Listen(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	if onReady != nil {
		onReady("http://"+ln.Addr().String(), reviewToken)
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ln)
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			_ = srv.Close()
			return err
		}
		serveErr := <-errCh
		if errors.Is(serveErr, http.ErrServerClosed) {
			return nil
		}
		return serveErr
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
