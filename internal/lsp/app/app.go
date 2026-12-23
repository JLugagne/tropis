// Package app implements the language server use cases: open document buffers,
// root resolution, hover and diagnostics.
package app

import (
	"context"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/JLugagne/tropis/internal/lsp/domain"
	"github.com/JLugagne/tropis/internal/pkg/reqcache"
)

// Deps are the app's collaborators.
type Deps struct {
	Model  domain.Model
	Parser domain.TagParser
	FS     domain.FileSystem
	Logf   func(format string, args ...any)
}

type openDocument struct {
	uri   string
	path  string
	text  string
	lines []string
	tags  []domain.TagOccurrence
}

func splitLines(text string) []string {
	lines := strings.Split(text, "\n")
	for i := range lines {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	return lines
}

func (d *openDocument) setText(text string) {
	d.text = text
	d.lines = splitLines(text)
}

func (d *openDocument) lineText(line int) string {
	if line < 0 || line >= len(d.lines) {
		return ""
	}
	return d.lines[line]
}

// tagsOnLine returns the occurrences on line. Parser results are sorted by
// line and target start, so the range is found with a binary search.
func (d *openDocument) tagsOnLine(line int) []domain.TagOccurrence {
	start := sort.Search(len(d.tags), func(i int) bool { return d.tags[i].Line >= line })
	end := start
	for end < len(d.tags) && d.tags[end].Line == line {
		end++
	}
	return d.tags[start:end]
}

// App implements the LSP session use cases.
type App struct {
	model  domain.Model
	parser domain.TagParser
	fs     domain.FileSystem
	logf   func(format string, args ...any)

	mu               sync.Mutex
	docs             map[string]*openDocument
	workspaceFolders []string
	rootURI          string
	dynamicWatch     bool
}

// New creates the LSP application.
func New(d Deps) *App {
	logf := d.Logf
	if logf == nil {
		logf = func(string, ...any) {}
	}
	return &App{
		model:  d.Model,
		parser: d.Parser,
		fs:     d.FS,
		logf:   logf,
		docs:   map[string]*openDocument{},
	}
}

func (a *App) log(format string, args ...any) {
	if a.logf != nil {
		a.logf(format, args...)
	}
}

// Initialize records workspace folders and client capabilities and returns
// the server capabilities.
func (a *App) Initialize(params domain.InitializeParams) domain.InitializeResult {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.workspaceFolders = a.workspaceFolders[:0]
	for _, folder := range params.WorkspaceFolders {
		if p, ok := domain.FileURIToPath(folder.URI); ok {
			a.workspaceFolders = append(a.workspaceFolders, p)
		}
	}
	a.rootURI = ""
	if params.RootURI != nil {
		a.rootURI = *params.RootURI
	}
	a.dynamicWatch = params.Capabilities.Workspace != nil &&
		params.Capabilities.Workspace.DidChangeWatchedFiles != nil &&
		params.Capabilities.Workspace.DidChangeWatchedFiles.DynamicRegistration
	return domain.InitializeResult{
		Capabilities: domain.ServerCapabilities{
			TextDocumentSync: domain.TextDocumentSyncOptions{
				OpenClose: true,
				Change:    1,
				Save:      true,
			},
			HoverProvider: true,
		},
		ServerInfo: &domain.ServerInfo{Name: "tropis"},
	}
}

// Initialized registers the dynamic file watcher request when the client
// supports it.
func (a *App) Initialized(ctx context.Context) *domain.RegistrationParams {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.dynamicWatch {
		return nil
	}
	var watchers []domain.FileSystemWatcher
	for _, root := range a.watcherBasesLocked() {
		tropisRoot := "docs/specs"
		if cfg, err := a.model.ConfigAt(ctx, root); err == nil && strings.TrimSpace(cfg.Root) != "" {
			tropisRoot = normalizeWatchRoot(cfg.Root)
		} else if err != nil {
			a.log("tropis lsp: configuration error: %v", err)
		}
		if tropisRoot == "" {
			tropisRoot = "docs/specs"
		}
		baseURI := domain.PathToFileURI(root)
		watchers = append(watchers,
			domain.FileSystemWatcher{GlobPattern: domain.RelativePattern{BaseURI: baseURI, Pattern: "**/.tropis.yaml"}},
			domain.FileSystemWatcher{GlobPattern: domain.RelativePattern{BaseURI: baseURI, Pattern: tropisRoot + "/**/*.yaml"}},
		)
	}
	return &domain.RegistrationParams{
		Registrations: []domain.Registration{{
			ID:              "tropis-watcher",
			Method:          "workspace/didChangeWatchedFiles",
			RegisterOptions: domain.DidChangeWatchedFilesRegistrationOptions{Watchers: watchers},
		}},
	}
}

func normalizeWatchRoot(root string) string {
	root = strings.ReplaceAll(strings.TrimSpace(root), "\\", "/")
	for strings.HasPrefix(root, "./") {
		root = strings.TrimPrefix(root, "./")
	}
	root = strings.TrimSuffix(root, "/")
	if root == "." {
		return ""
	}
	return root
}

func (a *App) watcherBasesLocked() []string {
	var bases []string
	add := func(path string) {
		abs, err := filepath.Abs(path)
		if err != nil {
			abs = path
		}
		abs = filepath.Clean(abs)
		for _, existing := range bases {
			if existing == abs {
				return
			}
		}
		bases = append(bases, abs)
	}
	for _, folder := range a.workspaceFolders {
		if root, ok := a.findRoot(folder); ok {
			add(root)
		}
	}
	if len(bases) == 0 && a.rootURI != "" {
		if p, ok := domain.FileURIToPath(a.rootURI); ok {
			if root, ok := a.findRoot(p); ok {
				add(root)
			}
		}
	}
	if len(bases) == 0 {
		add(a.resolveRootLocked(""))
	}
	return bases
}

func (a *App) findRoot(start string) (string, bool) {
	if strings.TrimSpace(start) == "" {
		return "", false
	}
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", false
	}
	abs = filepath.Clean(abs)
	for {
		if a.fs != nil && a.fs.IsFile(filepath.Join(abs, ".tropis.yaml")) {
			return abs, true
		}
		parent := filepath.Dir(abs)
		if parent == abs {
			return "", false
		}
		abs = parent
	}
}

// resolveRootLocked resolves the tropis root for docPath. The caller holds
// a.mu.
func (a *App) resolveRootLocked(docPath string) string {
	if docPath != "" {
		if root, ok := a.findRoot(filepath.Dir(docPath)); ok {
			return root
		}
	}
	for _, folder := range a.workspaceFolders {
		if root, ok := a.findRoot(folder); ok {
			return root
		}
	}
	if a.rootURI != "" {
		if p, ok := domain.FileURIToPath(a.rootURI); ok {
			if root, ok := a.findRoot(p); ok {
				return root
			}
			if len(a.workspaceFolders) == 0 {
				return filepath.Clean(p)
			}
		}
	}
	if len(a.workspaceFolders) > 0 {
		return filepath.Clean(a.workspaceFolders[0])
	}
	if a.fs != nil {
		if cwd, err := a.fs.Getwd(); err == nil && cwd != "" {
			if root, ok := a.findRoot(cwd); ok {
				return root
			}
			return filepath.Clean(cwd)
		}
	}
	return "."
}

func relativeToRoot(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(rel)
}

func (a *App) configAt(ctx context.Context, root string) (domain.Config, bool) {
	cfg, err := a.model.ConfigAt(ctx, root)
	if err != nil {
		a.log("tropis lsp: configuration error: %v", err)
		return domain.Config{}, false
	}
	return cfg, true
}

// DidOpen stores an open document buffer and publishes its diagnostics.
func (a *App) DidOpen(ctx context.Context, params domain.DidOpenTextDocumentParams) []domain.PublishDiagnosticsParams {
	ctx = reqcache.WithCache(ctx)
	a.mu.Lock()
	defer a.mu.Unlock()
	uri := params.TextDocument.URI
	path, ok := domain.FileURIToPath(uri)
	if !ok {
		return nil
	}
	root := a.resolveRootLocked(path)
	cfg, cfgOK := a.configAt(ctx, root)
	if cfgOK && domain.IsExcluded(relativeToRoot(root, path), cfg.Root, cfg.Exclude) {
		return nil
	}
	doc := &openDocument{
		uri:  uri,
		path: path,
	}
	doc.setText(params.TextDocument.Text)
	if cfgOK {
		doc.tags = a.parser.Parse(doc.text, cfg.Tags)
	}
	a.docs[uri] = doc
	return a.diagnosticsLocked(ctx, root, doc, cfgOK)
}

// DidChange applies full-sync changes to an open document and publishes its
// diagnostics.
func (a *App) DidChange(ctx context.Context, params domain.DidChangeTextDocumentParams) []domain.PublishDiagnosticsParams {
	ctx = reqcache.WithCache(ctx)
	a.mu.Lock()
	defer a.mu.Unlock()
	uri := params.TextDocument.URI
	doc := a.docs[uri]
	if doc == nil {
		return nil
	}
	for _, change := range params.ContentChanges {
		if change.Range == nil {
			doc.setText(change.Text)
		}
	}
	return a.refreshDocumentLocked(ctx, doc)
}

// DidSave refreshes the open document buffer if the save includes text and
// publishes diagnostics.
func (a *App) DidSave(ctx context.Context, params domain.DidSaveTextDocumentParams) []domain.PublishDiagnosticsParams {
	ctx = reqcache.WithCache(ctx)
	a.mu.Lock()
	defer a.mu.Unlock()
	uri := params.TextDocument.URI
	doc := a.docs[uri]
	if doc == nil {
		return nil
	}
	if params.Text != nil {
		doc.setText(*params.Text)
	}
	return a.refreshDocumentLocked(ctx, doc)
}

func (a *App) refreshDocumentLocked(ctx context.Context, doc *openDocument) []domain.PublishDiagnosticsParams {
	root := a.resolveRootLocked(doc.path)
	cfg, cfgOK := a.configAt(ctx, root)
	if cfgOK && domain.IsExcluded(relativeToRoot(root, doc.path), cfg.Root, cfg.Exclude) {
		doc.tags = nil
		return []domain.PublishDiagnosticsParams{{
			URI:         doc.uri,
			Diagnostics: []domain.Diagnostic{},
		}}
	}
	if cfgOK {
		doc.tags = a.parser.Parse(doc.text, cfg.Tags)
	} else {
		doc.tags = nil
	}
	return a.diagnosticsLocked(ctx, root, doc, cfgOK)
}

// DidClose removes an open document and clears its diagnostics.
func (a *App) DidClose(ctx context.Context, params domain.DidCloseTextDocumentParams) []domain.PublishDiagnosticsParams {
	a.mu.Lock()
	defer a.mu.Unlock()
	uri := params.TextDocument.URI
	if _, ok := a.docs[uri]; !ok {
		return nil
	}
	delete(a.docs, uri)
	return []domain.PublishDiagnosticsParams{{
		URI:         uri,
		Diagnostics: []domain.Diagnostic{},
	}}
}

// DidChangeWatchedFiles refreshes diagnostics for each open non-excluded
// document.
func (a *App) DidChangeWatchedFiles(ctx context.Context, _ domain.DidChangeWatchedFilesParams) []domain.PublishDiagnosticsParams {
	ctx = reqcache.WithCache(ctx)
	a.mu.Lock()
	defer a.mu.Unlock()
	uris := make([]string, 0, len(a.docs))
	for uri := range a.docs {
		uris = append(uris, uri)
	}
	sort.Strings(uris)
	var out []domain.PublishDiagnosticsParams
	for _, uri := range uris {
		doc := a.docs[uri]
		if doc == nil {
			continue
		}
		out = append(out, a.refreshDocumentLocked(ctx, doc)...)
	}
	return out
}

func (a *App) diagnosticsLocked(ctx context.Context, root string, doc *openDocument, cfgOK bool) []domain.PublishDiagnosticsParams {
	if !cfgOK || len(doc.tags) == 0 {
		return []domain.PublishDiagnosticsParams{{
			URI:         doc.uri,
			Diagnostics: []domain.Diagnostic{},
		}}
	}
	ref, err := a.model.LoadAt(ctx, root)
	if err != nil {
		a.log("tropis lsp: referential read error: %v", err)
		return []domain.PublishDiagnosticsParams{{
			URI:         doc.uri,
			Diagnostics: []domain.Diagnostic{},
		}}
	}
	return []domain.PublishDiagnosticsParams{{
		URI:         doc.uri,
		Diagnostics: buildDiagnostics(doc, ref),
	}}
}
