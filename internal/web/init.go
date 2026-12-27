// Package web is the composition root of the web bounded context: it builds
// the bridges to the model, review and traceability contexts, the confined
// file store and the application, and exposes the HTTP handler and server.
package web

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	nethttp "net/http"
	"strings"
	"time"

	"github.com/JLugagne/tropis/internal/model/domain/usecases/tropisuc"
	"github.com/JLugagne/tropis/internal/review/domain/usecases/reviewuc"
	"github.com/JLugagne/tropis/internal/traceability/domain/usecases/verifyuc"
	"github.com/JLugagne/tropis/internal/web/app"
	"github.com/JLugagne/tropis/internal/web/bridge/modeladapter"
	"github.com/JLugagne/tropis/internal/web/bridge/reviewadapter"
	"github.com/JLugagne/tropis/internal/web/bridge/traceadapter"
	"github.com/JLugagne/tropis/internal/web/domain"
	domainfilestore "github.com/JLugagne/tropis/internal/web/domain/filestore"
	"github.com/JLugagne/tropis/internal/web/domain/sitewriter"
	httpinbound "github.com/JLugagne/tropis/internal/web/inbound/http"
	outboundfilestore "github.com/JLugagne/tropis/internal/web/outbound/filestore"
	outboundpagefs "github.com/JLugagne/tropis/internal/web/outbound/pagefs"
)

//go:embed assets/*
var assetsFS embed.FS

// Deps are the collaborators of the web context.
type Deps struct {
	RepoRoot       string
	Model          tropisuc.TropisQueries
	Review         reviewuc.ReviewQueries
	ReviewCommands reviewuc.ReviewCommands
	Verify         verifyuc.VerifyQueries
	Now            func() time.Time
	Logger         *slog.Logger
	// FileStore overrides the confined filesystem store when set (tests).
	FileStore domainfilestore.FileStore
	// PageWriter overrides the static site writer when set (tests).
	PageWriter sitewriter.Writer
}

// Module exposes the web HTTP handler and local server.
type Module struct {
	app    *app.App
	assets fs.FS
	pages  sitewriter.Writer
}

var (
	_ domain.Server       = (*Module)(nil)
	_ domain.SiteExporter = (*Module)(nil)
)

// New builds the web context.
func New(d Deps) (*Module, error) {
	if d.Model == nil {
		return nil, errors.New("web: model queries are required")
	}
	if d.Review == nil || d.ReviewCommands == nil {
		return nil, errors.New("web: review queries and commands are required")
	}
	if d.Verify == nil {
		return nil, errors.New("web: verify queries are required")
	}
	root := d.RepoRoot
	if root == "" {
		root = "."
	}
	files := d.FileStore
	if files == nil {
		files = outboundfilestore.New(root)
	}
	modelPort := modeladapter.New(d.Model)
	reviewPort := reviewadapter.New(d.Review, d.ReviewCommands)
	tracePort := traceadapter.New(d.Verify)
	application := app.New(app.Deps{
		Model:  modelPort,
		Review: reviewPort,
		Trace:  tracePort,
		Files:  files,
		Now:    d.Now,
	})
	assets, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		return nil, fmt.Errorf("web: embedded assets: %w", err)
	}
	pageWriter := d.PageWriter
	if pageWriter == nil {
		pageWriter = outboundpagefs.New(root)
	}
	return &Module{app: application, assets: assets, pages: pageWriter}, nil
}

// Handler returns the router with the default loopback configuration and no
// review token. Review endpoints reject every request until a token is
// configured through Serve.
func (m *Module) Handler() nethttp.Handler {
	cfg := domain.SecurityConfig{
		Addr:         "127.0.0.1:8080",
		Loopback:     true,
		AllowedHosts: []string{"localhost"},
	}
	return httpinbound.SetupRouter(m.app, m.assets, cfg)
}

// Serve starts the local HTTP server and blocks until ctx is cancelled.
func (m *Module) Serve(ctx context.Context, in domain.ServeInput) error {
	sec, err := domain.ResolveSecurityWithOptions(in.Addr, in.Token, in.NoToken)
	if err != nil {
		return err
	}
	handler := httpinbound.SetupRouter(m.app, m.assets, sec)
	return httpinbound.Serve(ctx, handler, sec.Addr, sec.ReviewToken, in.OnReady)
}

// GeneratePages writes a read-only static documentation site for static hosts.
// @implements(WEB-PAGES-001#0bda9385)
func (m *Module) GeneratePages(ctx context.Context, in domain.PagesInput) (*domain.PagesReport, error) {
	outDir := strings.TrimSpace(in.OutDir)
	if outDir == "" {
		return nil, domain.Wrap(domain.ErrBadRequest, "OUTPUT_DIR_REQUIRED", "output directory is required")
	}
	files, err := httpinbound.BuildPages(ctx, m.app, m.assets)
	if err != nil {
		return nil, err
	}
	written, err := m.pages.WriteSite(ctx, outDir, files)
	if err != nil {
		return nil, err
	}
	return &domain.PagesReport{OutDir: outDir, Files: written}, nil
}
