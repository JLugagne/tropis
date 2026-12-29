package http

import (
	"io/fs"
	nethttp "net/http"
	"sync"

	"github.com/JLugagne/tropis/internal/pkg/httpjson"
	"github.com/JLugagne/tropis/internal/web/domain"
	"github.com/JLugagne/tropis/internal/web/domain/usecases/webuc"
)

// App is the use-case surface the HTTP handlers need.
type App interface {
	webuc.Queries
	webuc.Commands
}

type server struct {
	app        App
	assets     fs.FS
	assetCache sync.Map
}

// SetupRouter mounts the API and the embedded UI with the security policy cfg.
// @implements(WEB-API-001#32819540, WEB-IN-002#40f61b42)
func SetupRouter(app App, assets fs.FS, cfg domain.SecurityConfig) nethttp.Handler {
	s := &server{app: app, assets: assets}
	mux := nethttp.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /assets/{name}", s.handleAsset)

	mux.HandleFunc("GET /api/overview", s.handleOverview)
	mux.HandleFunc("GET /api/domains", s.handleListDomains)
	mux.HandleFunc("GET /api/domains/{name}", s.handleGetDomain)
	mux.HandleFunc("GET /api/rules", s.handleListRules)
	mux.HandleFunc("GET /api/rules/{id}", s.handleGetRule)
	mux.HandleFunc("POST /api/rules/{id}/validate", s.handleValidateRule)
	mux.HandleFunc("POST /api/rules/{id}/reject", s.handleRejectRule)
	mux.HandleFunc("GET /api/ingresses", s.handleListIngresses)
	mux.HandleFunc("GET /api/ingresses/{id}", s.handleGetIngress)

	mux.HandleFunc("GET /api/inbox", s.handleListInbox)
	mux.HandleFunc("POST /api/inbox", s.handleOpenInbox)
	mux.HandleFunc("GET /api/inbox/{id}", s.handleGetInbox)
	mux.HandleFunc("POST /api/inbox/{id}/reply", s.handleReplyInbox)
	mux.HandleFunc("POST /api/inbox/{id}/resolve", s.handleResolveInbox)
	mux.HandleFunc("POST /api/inbox/{id}/wontfix", s.handleWontfixInbox)

	mux.HandleFunc("GET /api/decisions", s.handleListDecisions)
	mux.HandleFunc("POST /api/decisions", s.handleCreateDecision)
	mux.HandleFunc("GET /api/decisions/{id}", s.handleGetDecision)
	mux.HandleFunc("POST /api/decisions/{id}/accept", s.handleAcceptDecision)
	mux.HandleFunc("POST /api/decisions/{id}/reject", s.handleRejectDecision)

	mux.HandleFunc("GET /api/comments", s.handleListComments)
	mux.HandleFunc("POST /api/comments", s.handleAddComment)
	mux.HandleFunc("POST /api/comments/{id}/reply", s.handleReplyComment)
	mux.HandleFunc("POST /api/comments/{id}/resolve", s.handleResolveComment)

	mux.HandleFunc("GET /api/files", s.handleListFiles)
	mux.HandleFunc("GET /api/files/content", s.handleGetFileContent)
	mux.HandleFunc("PUT /api/files", s.handleSaveFile)

	mux.HandleFunc("GET /api/verify", s.handleVerify)
	mux.HandleFunc("GET /api/report", s.handleReport)

	mux.HandleFunc("/", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		httpjson.Error(w, r, nethttp.StatusNotFound, "NOT_FOUND", "route not found")
	})
	return withSecurity(withGzip(mux), cfg)
}

func pathID(w nethttp.ResponseWriter, r *nethttp.Request) (string, bool) {
	id := r.PathValue("id")
	if id == "" {
		WriteDomainError(w, r, domain.Wrap(domain.ErrNotFound, "NOT_FOUND", "resource not found"))
		return "", false
	}
	return id, true
}
