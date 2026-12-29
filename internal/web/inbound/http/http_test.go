package http_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/JLugagne/tropis/internal/web/domain"
	"github.com/JLugagne/tropis/internal/web/domain/usecases/webuc"
	webhttp "github.com/JLugagne/tropis/internal/web/inbound/http"
	v1 "github.com/JLugagne/tropis/pkg/web/http/v1"
)

type stubApp struct {
	webuc.Queries
	webuc.Commands
	listRulesFn      func(ctx context.Context) ([]domain.RuleSummary, error)
	validateRuleFn   func(ctx context.Context, id string) (*domain.RuleDetail, error)
	rejectRuleFn     func(ctx context.Context, id, reason string) (*domain.RuleDetail, error)
	getRuleFn        func(ctx context.Context, id string) (*domain.RuleDetail, error)
	acceptDecisionFn func(ctx context.Context, id string) (*domain.Decision, error)
	rejectDecisionFn func(ctx context.Context, id, reason string) (*domain.Decision, error)
	listCommentsFn   func(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error)
	addCommentFn     func(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error)
	listInboxFn      func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error)
	openInboxFn      func(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error)
	replyInboxFn     func(ctx context.Context, id string, in domain.ReplyInboxInput) (*domain.InboxItem, error)
	resolveInboxFn   func(ctx context.Context, id string, in domain.ResolveInboxInput) (*domain.InboxItem, error)
	wontfixInboxFn   func(ctx context.Context, id string, in domain.WontfixInboxInput) (*domain.InboxItem, error)
	createDecisionFn func(ctx context.Context, kind, title string) (*domain.Decision, error)
	readFileFn       func(ctx context.Context, path string) (*domain.FileContent, error)
	saveFileFn       func(ctx context.Context, in domain.FileSaveInput) (*domain.FileSaveResult, error)
	listDomainsFn    func(ctx context.Context) ([]domain.DomainSummary, error)
	getDomainFn      func(ctx context.Context, name string) (*domain.DomainDetail, error)
	verifyFn         func(ctx context.Context) (*domain.VerificationReport, error)
	reportFn         func(ctx context.Context, id string) (*domain.MappingReport, error)
}

var _ webhttp.App = (*stubApp)(nil)

func (s *stubApp) ListRules(ctx context.Context) ([]domain.RuleSummary, error) {
	if s.listRulesFn == nil {
		panic("unexpected ListRules call")
	}
	return s.listRulesFn(ctx)
}

func (s *stubApp) AcceptDecision(ctx context.Context, id string) (*domain.Decision, error) {
	if s.acceptDecisionFn == nil {
		panic("unexpected AcceptDecision call")
	}
	return s.acceptDecisionFn(ctx, id)
}

func (s *stubApp) CreateDecision(ctx context.Context, kind, title string) (*domain.Decision, error) {
	if s.createDecisionFn == nil {
		panic("unexpected CreateDecision call")
	}
	return s.createDecisionFn(ctx, kind, title)
}

func (s *stubApp) WontfixInbox(ctx context.Context, id string, in domain.WontfixInboxInput) (*domain.InboxItem, error) {
	if s.wontfixInboxFn == nil {
		panic("unexpected WontfixInbox call")
	}
	return s.wontfixInboxFn(ctx, id, in)
}

func (s *stubApp) RejectDecision(ctx context.Context, id, reason string) (*domain.Decision, error) {
	if s.rejectDecisionFn == nil {
		panic("unexpected RejectDecision call")
	}
	return s.rejectDecisionFn(ctx, id, reason)
}

func (s *stubApp) ListComments(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) {
	if s.listCommentsFn == nil {
		panic("unexpected ListComments call")
	}
	return s.listCommentsFn(ctx, filter)
}

func (s *stubApp) ListInbox(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
	if s.listInboxFn == nil {
		panic("unexpected ListInbox call")
	}
	return s.listInboxFn(ctx, filter)
}

func (s *stubApp) OpenInbox(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error) {
	if s.openInboxFn == nil {
		panic("unexpected OpenInbox call")
	}
	return s.openInboxFn(ctx, in)
}

func (s *stubApp) ReplyInbox(ctx context.Context, id string, in domain.ReplyInboxInput) (*domain.InboxItem, error) {
	if s.replyInboxFn == nil {
		panic("unexpected ReplyInbox call")
	}
	return s.replyInboxFn(ctx, id, in)
}

func (s *stubApp) ResolveInbox(ctx context.Context, id string, in domain.ResolveInboxInput) (*domain.InboxItem, error) {
	if s.resolveInboxFn == nil {
		panic("unexpected ResolveInbox call")
	}
	return s.resolveInboxFn(ctx, id, in)
}

func (s *stubApp) ReadFile(ctx context.Context, path string) (*domain.FileContent, error) {
	if s.readFileFn == nil {
		panic("unexpected ReadFile call")
	}
	return s.readFileFn(ctx, path)
}

func (s *stubApp) Verify(ctx context.Context) (*domain.VerificationReport, error) {
	if s.verifyFn == nil {
		panic("unexpected Verify call")
	}
	return s.verifyFn(ctx)
}

func (s *stubApp) ValidateRule(ctx context.Context, id string) (*domain.RuleDetail, error) {
	if s.validateRuleFn == nil {
		panic("unexpected ValidateRule call")
	}
	return s.validateRuleFn(ctx, id)
}

func (s *stubApp) RejectRule(ctx context.Context, id, reason string) (*domain.RuleDetail, error) {
	if s.rejectRuleFn == nil {
		panic("unexpected RejectRule call")
	}
	return s.rejectRuleFn(ctx, id, reason)
}

func (s *stubApp) GetRule(ctx context.Context, id string) (*domain.RuleDetail, error) {
	if s.getRuleFn == nil {
		panic("unexpected GetRule call")
	}
	return s.getRuleFn(ctx, id)
}

func (s *stubApp) AddComment(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error) {
	if s.addCommentFn == nil {
		panic("unexpected AddComment call")
	}
	return s.addCommentFn(ctx, in)
}

func (s *stubApp) SaveFile(ctx context.Context, in domain.FileSaveInput) (*domain.FileSaveResult, error) {
	if s.saveFileFn == nil {
		panic("unexpected SaveFile call")
	}
	return s.saveFileFn(ctx, in)
}

func (s *stubApp) ListDomains(ctx context.Context) ([]domain.DomainSummary, error) {
	if s.listDomainsFn == nil {
		panic("unexpected ListDomains call")
	}
	return s.listDomainsFn(ctx)
}

func (s *stubApp) GetDomain(ctx context.Context, name string) (*domain.DomainDetail, error) {
	if s.getDomainFn == nil {
		panic("unexpected GetDomain call")
	}
	return s.getDomainFn(ctx, name)
}

func (s *stubApp) Report(ctx context.Context, id string) (*domain.MappingReport, error) {
	if s.reportFn == nil {
		panic("unexpected Report call")
	}
	return s.reportFn(ctx, id)
}

func testAssets() fs.FS {
	return fstest.MapFS{
		"index.html":     {Data: []byte("<!doctype html><title>Tropis UI</title>")},
		"styles.css":     {Data: []byte("body { margin: 0; }")},
		"app.js":         {Data: []byte("console.log('tropis ui');")},
		"favicon.svg":    {Data: []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"></svg>")},
		"mermaid.min.js": {Data: []byte("window.mermaid={};")},
	}
}

func loopbackConfig(token string) domain.SecurityConfig {
	return domain.SecurityConfig{
		Addr:         "127.0.0.1:8080",
		Loopback:     true,
		ReviewToken:  token,
		AllowedHosts: []string{"localhost"},
	}
}

func doRequest(t *testing.T, handler http.Handler, method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Host = "127.0.0.1:8080"
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

type errorEnvelope struct {
	Error struct {
		Code    string   `json:"code"`
		Message string   `json:"message"`
		Details []string `json:"details"`
	} `json:"error"`
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) errorEnvelope {
	t.Helper()
	var env errorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode error body %q: %v", rec.Body.String(), err)
	}
	if env.Error.Code == "" || env.Error.Message == "" {
		t.Fatalf("error body = %q, want code and message", rec.Body.String())
	}
	return env
}

// @test(WEB-SRV-001.S3#9933c103)
func TestStaticAssetsAndNoTokenLeak(t *testing.T) {
	const token = "super-secret-review-token"
	handler := webhttp.SetupRouter(&stubApp{}, testAssets(), loopbackConfig(token))

	rec := doRequest(t, handler, http.MethodGet, "/", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("GET / Content-Type = %q", ct)
	}
	if !strings.Contains(rec.Body.String(), "Tropis UI") {
		t.Fatalf("GET / body = %q", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), token) {
		t.Fatal("index.html leaked the review token")
	}

	rec = doRequest(t, handler, http.MethodGet, "/assets/styles.css", "", nil)
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/css") {
		t.Fatalf("GET styles.css = %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if strings.Contains(rec.Body.String(), token) {
		t.Fatal("styles.css leaked the review token")
	}

	rec = doRequest(t, handler, http.MethodGet, "/assets/app.js", "", nil)
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/javascript") {
		t.Fatalf("GET app.js = %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if strings.Contains(rec.Body.String(), token) {
		t.Fatal("app.js leaked the review token")
	}

	rec = doRequest(t, handler, http.MethodGet, "/assets/favicon.svg", "", nil)
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "image/svg+xml") {
		t.Fatalf("GET favicon.svg = %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if strings.Contains(rec.Body.String(), token) {
		t.Fatal("favicon.svg leaked the review token")
	}

	rec = doRequest(t, handler, http.MethodGet, "/assets/mermaid.min.js", "", nil)
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/javascript") {
		t.Fatalf("GET mermaid.min.js = %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}

	rec = doRequest(t, handler, http.MethodGet, "/assets/missing.js", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET missing asset status = %d, want 404", rec.Code)
	}
	decodeError(t, rec)

	rec = doRequest(t, handler, http.MethodGet, "/unknown", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET unknown status = %d, want 404", rec.Code)
	}
	decodeError(t, rec)
}

// @test(WEB-SEC-002.S4#82eb17ec, WEB-SEC-002.E1#1901c66b)
func TestHostHeaderAllowedAndRejected(t *testing.T) {
	handler := webhttp.SetupRouter(&stubApp{}, testAssets(), loopbackConfig("tok"))

	req := httptest.NewRequest(http.MethodGet, "/api/overview", nil)
	req.Host = "evil.example:8080"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("evil host status = %d, want 403", rec.Code)
	}
	env := decodeError(t, rec)
	if env.Error.Code != "FORBIDDEN" {
		t.Fatalf("evil host code = %q", env.Error.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Host = "evil.example:8080"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || strings.Contains(rec.Body.String(), "Tropis UI") {
		t.Fatalf("evil host static = %d %q", rec.Code, rec.Body.String())
	}

	for _, host := range []string{"localhost:8080", "127.0.0.1:8080", "[::1]:8080"} {
		req = httptest.NewRequest(http.MethodGet, "/", nil)
		req.Host = host
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("host %q status = %d, want 200", host, rec.Code)
		}
	}
}

// @test(WEB-SEC-001.S1#52a84624, WEB-SEC-002.S2#a7611863, WEB-SEC-002.S3#d695b8c1, WEB-SEC-002.S5#69ffbbd6, WEB-SEC-002.E1#1901c66b)
func TestOriginChecksOnMutations(t *testing.T) {
	calls := 0
	app := &stubApp{
		validateRuleFn: func(ctx context.Context, id string) (*domain.RuleDetail, error) {
			calls++
			return &domain.RuleDetail{ID: id, Status: "validated", Fresh: true}, nil
		},
	}
	handler := webhttp.SetupRouter(app, testAssets(), loopbackConfig("tok"))
	headers := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer tok",
	}

	for _, origin := range []string{"http://evil.example", "null", "http://localhost:9999"} {
		h := map[string]string{
			"Content-Type":  headers["Content-Type"],
			"Authorization": headers["Authorization"],
			"Origin":        origin,
		}
		rec := doRequest(t, handler, http.MethodPost, "/api/rules/X-A-001/validate", "{}", h)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("Origin %q status = %d, want 403", origin, rec.Code)
		}
		env := decodeError(t, rec)
		if env.Error.Code != "FORBIDDEN" {
			t.Errorf("Origin %q code = %q", origin, env.Error.Code)
		}
	}
	if calls != 0 {
		t.Fatalf("app called %d times for rejected origins", calls)
	}

	h := map[string]string{
		"Content-Type":  headers["Content-Type"],
		"Authorization": headers["Authorization"],
		"Origin":        "http://127.0.0.1:8080",
	}
	rec := doRequest(t, handler, http.MethodPost, "/api/rules/X-A-001/validate", "{}", h)
	if rec.Code != http.StatusOK {
		t.Fatalf("same Origin status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	rec = doRequest(t, handler, http.MethodPost, "/api/rules/X-A-001/validate", "{}", headers)
	if rec.Code != http.StatusOK {
		t.Fatalf("no Origin status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if calls != 2 {
		t.Fatalf("app calls = %d, want 2", calls)
	}
}

// @test(WEB-SEC-002.S5#69ffbbd6, WEB-SEC-002.E1#1901c66b)
func TestContentTypeChecks(t *testing.T) {
	app := &stubApp{
		addCommentFn: func(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error) {
			return &domain.Comment{ID: "CMT-0001", Target: in.Target, Author: in.Author, Text: in.Text, Status: "open"}, nil
		},
	}
	handler := webhttp.SetupRouter(app, testAssets(), loopbackConfig("tok"))

	rec := doRequest(t, handler, http.MethodPost, "/api/comments", `{"target":"X-A-001","text":"hi"}`, map[string]string{"Content-Type": "text/plain"})
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("text/plain status = %d, want 415", rec.Code)
	}
	env := decodeError(t, rec)
	if env.Error.Code != "UNSUPPORTED_MEDIA_TYPE" {
		t.Fatalf("code = %q", env.Error.Code)
	}

	rec = doRequest(t, handler, http.MethodPost, "/api/comments", `{"target":"X-A-001","text":"hi"}`, nil)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("missing Content-Type status = %d, want 415", rec.Code)
	}

	rec = doRequest(t, handler, http.MethodPost, "/api/comments", `{"target":"X-A-001","text":"hi"}`, map[string]string{
		"Content-Type": "application/json; charset=utf-8", "Authorization": "Bearer tok",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("json with charset status = %d, want 201: %s", rec.Code, rec.Body.String())
	}

	rec = doRequest(t, handler, http.MethodPut, "/api/files", `{"path":"a","content":"b","etag":"e"}`, map[string]string{"Content-Type": "text/plain"})
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("PUT text/plain status = %d, want 415", rec.Code)
	}
}

// @test(WEB-SEC-003.S1#e3b71969, WEB-SEC-003.E1#cf3ea9bd)
func TestReviewEndpointsRequireTokenOnLoopback(t *testing.T) {
	app := &stubApp{
		validateRuleFn: func(ctx context.Context, id string) (*domain.RuleDetail, error) {
			return &domain.RuleDetail{ID: id, Status: "validated", Fresh: true, Statement: "S"}, nil
		},
	}
	handler := webhttp.SetupRouter(app, testAssets(), loopbackConfig("tok"))

	rec := doRequest(t, handler, http.MethodPost, "/api/rules/X-A-001/validate", "{}", map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("validate without token status = %d, want 401", rec.Code)
	}
	decodeError(t, rec)

	rec = doRequest(t, handler, http.MethodPost, "/api/rules/X-A-001/validate", "{}", map[string]string{
		"Content-Type": "application/json", "Authorization": "Bearer wrong",
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("validate wrong token status = %d, want 401", rec.Code)
	}

	rec = doRequest(t, handler, http.MethodPost, "/api/decisions/ADR-0001/accept", "{}", map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("accept without token status = %d, want 401", rec.Code)
	}

	rec = doRequest(t, handler, http.MethodPost, "/api/rules/X-A-001/validate", "{}", map[string]string{
		"Content-Type": "application/json", "Authorization": "Bearer tok",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("validate with token status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var detail v1.RuleDetail
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
		t.Fatalf("decode detail: %v", err)
	}
	if detail.ID != "X-A-001" || detail.Status != "validated" || !detail.Fresh || detail.Statement != "S" {
		t.Fatalf("detail = %+v", detail)
	}
}

func TestAllMutationsRequireTokenOnLoopback(t *testing.T) {
	app := &stubApp{
		openInboxFn: func(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error) {
			return &domain.InboxItem{ID: "INB-0001", Status: "open"}, nil
		},
		replyInboxFn: func(ctx context.Context, id string, in domain.ReplyInboxInput) (*domain.InboxItem, error) {
			return &domain.InboxItem{ID: id, Status: "answered"}, nil
		},
		resolveInboxFn: func(ctx context.Context, id string, in domain.ResolveInboxInput) (*domain.InboxItem, error) {
			return &domain.InboxItem{ID: id, Status: "resolved"}, nil
		},
		wontfixInboxFn: func(ctx context.Context, id string, in domain.WontfixInboxInput) (*domain.InboxItem, error) {
			return &domain.InboxItem{ID: id, Status: "wontfix"}, nil
		},
		createDecisionFn: func(ctx context.Context, kind, title string) (*domain.Decision, error) {
			return &domain.Decision{ID: "ADR-0009", Kind: kind, Title: title, Status: "proposed"}, nil
		},
		addCommentFn: func(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error) {
			return &domain.Comment{ID: "CMT-0001", Target: in.Target, Text: in.Text, Status: "open"}, nil
		},
		saveFileFn: func(ctx context.Context, in domain.FileSaveInput) (*domain.FileSaveResult, error) {
			return &domain.FileSaveResult{Path: in.Path, Content: in.Content, ETag: "v2"}, nil
		},
	}
	handler := webhttp.SetupRouter(app, testAssets(), loopbackConfig("tok"))
	noAuth := map[string]string{"Content-Type": "application/json"}
	withAuth := map[string]string{"Content-Type": "application/json", "Authorization": "Bearer tok"}

	mutations := []struct {
		method string
		path   string
		body   string
		wantOK int
	}{
		{http.MethodPost, "/api/inbox", `{"kind":"question","target":["X-A-001"],"blocking":true,"title":"Q","text":"T"}`, http.StatusCreated},
		{http.MethodPost, "/api/inbox/INB-0001/reply", `{"text":"Answer"}`, http.StatusOK},
		{http.MethodPost, "/api/inbox/INB-0001/resolve", `{"action":"none"}`, http.StatusOK},
		{http.MethodPost, "/api/inbox/INB-0001/wontfix", `{"text":"No"}`, http.StatusOK},
		{http.MethodPost, "/api/decisions", `{"kind":"adr","title":"New ADR"}`, http.StatusCreated},
		{http.MethodPost, "/api/comments", `{"target":"X-A-001","text":"hi"}`, http.StatusCreated},
		{http.MethodPut, "/api/files", `{"path":"docs/specs/domains/x/domain.yaml","content":"x","etag":"v1"}`, http.StatusOK},
	}

	for _, m := range mutations {
		rec := doRequest(t, handler, m.method, m.path, m.body, noAuth)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s without token status = %d, want 401", m.method, m.path, rec.Code)
		}
		rec = doRequest(t, handler, m.method, m.path, m.body, withAuth)
		if rec.Code != m.wantOK {
			t.Fatalf("%s %s with token status = %d, want %d: %s", m.method, m.path, rec.Code, m.wantOK, rec.Body.String())
		}
	}
}

func TestDefaultHandlerRejectsReviewWithEmptyToken(t *testing.T) {
	handler := webhttp.SetupRouter(&stubApp{}, testAssets(), domain.SecurityConfig{
		Addr: "127.0.0.1:8080", Loopback: true,
	})
	rec := doRequest(t, handler, http.MethodPost, "/api/rules/X-A-001/validate", "{}", map[string]string{
		"Content-Type": "application/json", "Authorization": "Bearer anything",
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

// @test(WEB-SEC-003.S2#a843ba7d)
func TestLoopbackNoTokenAllowsReviewAndEnforcesHostAndOrigin(t *testing.T) {
	app := &stubApp{
		validateRuleFn: func(ctx context.Context, id string) (*domain.RuleDetail, error) {
			return &domain.RuleDetail{ID: id, Status: "validated", Fresh: true, Statement: "S"}, nil
		},
	}
	cfg, err := domain.ResolveSecurity("", "")
	if err != nil {
		t.Fatalf("ResolveSecurity default loopback: %v", err)
	}
	handler := webhttp.SetupRouter(app, testAssets(), cfg)

	rec := doRequest(t, handler, http.MethodPost, "/api/rules/MDL-ID-001/validate", "{}", map[string]string{
		"Content-Type": "application/json",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("validate without token on default loopback status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-Tropis-Review-Auth"); got != "none" {
		t.Fatalf("X-Tropis-Review-Auth = %q, want none", got)
	}

	// Cross-origin, invalid Host and non-JSON mutations must still be rejected.
	rec = doRequest(t, handler, http.MethodPost, "/api/rules/MDL-ID-001/validate", "{}", map[string]string{
		"Content-Type": "application/json",
		"Origin":       "http://evil.example",
	})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin on default loopback status = %d, want 403", rec.Code)
	}

	evilReq := httptest.NewRequest(http.MethodPost, "/api/rules/MDL-ID-001/validate", strings.NewReader("{}"))
	evilReq.Host = "evil.example:8080"
	evilReq.Header.Set("Content-Type", "application/json")
	evilRec := httptest.NewRecorder()
	handler.ServeHTTP(evilRec, evilReq)
	if evilRec.Code != http.StatusForbidden {
		t.Fatalf("invalid Host on default loopback status = %d, want 403", evilRec.Code)
	}

	rec = doRequest(t, handler, http.MethodPost, "/api/rules/MDL-ID-001/validate", "{}", map[string]string{
		"Content-Type": "text/plain",
	})
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("non-JSON on default loopback status = %d, want 415", rec.Code)
	}

	// Explicit --token loopback config exposes X-Tropis-Review-Auth: required.
	tokenHandler := webhttp.SetupRouter(app, testAssets(), loopbackConfig("tok"))
	rec = doRequest(t, tokenHandler, http.MethodGet, "/assets/styles.css", "", nil)
	if got := rec.Header().Get("X-Tropis-Review-Auth"); got != "required" {
		t.Fatalf("explicit token X-Tropis-Review-Auth = %q, want required", got)
	}
}

// @test(WEB-SEC-003.S3#d2647979, WEB-SEC-003.E1#cf3ea9bd)
func TestRequireAllAuthOutsideLoopback(t *testing.T) {
	calls := 0
	app := &stubApp{
		addCommentFn: func(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error) {
			calls++
			return &domain.Comment{ID: "CMT-0001", Target: in.Target, Text: in.Text, Status: "open"}, nil
		},
		listRulesFn: func(ctx context.Context) ([]domain.RuleSummary, error) {
			return []domain.RuleSummary{}, nil
		},
	}
	cfg, err := domain.ResolveSecurity("0.0.0.0:8080", "secret")
	if err != nil {
		t.Fatalf("ResolveSecurity(0.0.0.0:8080, secret): %v", err)
	}
	handler := webhttp.SetupRouter(app, testAssets(), cfg)
	body := `{"target":"X-A-001","text":"hi"}`

	// Unauthenticated GET /api/* must also be rejected on non-loopback binds.
	getReq := httptest.NewRequest(http.MethodGet, "/api/rules", nil)
	getReq.Host = "10.0.0.5:8080"
	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/rules without token on non-loopback status = %d, want 401", getRec.Code)
	}

	// Authenticated GET /api/* succeeds with real remote Host on wildcard bind.
	getAuthReq := httptest.NewRequest(http.MethodGet, "/api/rules", nil)
	getAuthReq.Host = "10.0.0.5:8080"
	getAuthReq.Header.Set("Authorization", "Bearer secret")
	getAuthRec := httptest.NewRecorder()
	handler.ServeHTTP(getAuthRec, getAuthReq)
	if getAuthRec.Code != http.StatusOK {
		t.Fatalf("GET /api/rules with token on non-loopback status = %d, want 200: %s", getAuthRec.Code, getAuthRec.Body.String())
	}

	// Embedded SPA shell remains accessible so browser can prompt for token.
	shellReq := httptest.NewRequest(http.MethodGet, "/", nil)
	shellReq.Host = "10.0.0.5:8080"
	shellRec := httptest.NewRecorder()
	handler.ServeHTTP(shellRec, shellReq)
	if shellRec.Code != http.StatusOK {
		t.Fatalf("GET / on non-loopback status = %d, want 200", shellRec.Code)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/comments", strings.NewReader(body))
	req.Host = "10.0.0.5:8080"
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("mutation without token status = %d, want 401", rec.Code)
	}
	if calls != 0 {
		t.Fatalf("app called %d times for unauthenticated mutation", calls)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/comments", strings.NewReader(body))
	req.Host = "10.0.0.5:8080"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer secret")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("authenticated mutation status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
}

func TestSecurityHeadersAndStrictOriginParsing(t *testing.T) {
	handler := webhttp.SetupRouter(&stubApp{}, testAssets(), loopbackConfig("tok"))

	// Security headers are present on HTML and asset responses.
	rec := doRequest(t, handler, http.MethodGet, "/", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := rec.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("X-Frame-Options = %q, want DENY", got)
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") || !strings.Contains(csp, "frame-ancestors 'none'") {
		t.Errorf("Content-Security-Policy = %q, want strict script-src and frame-ancestors", csp)
	}

	// Malformed/non-http origins sharing the host string must be rejected.
	for _, badOrigin := range []string{
		"javascript://127.0.0.1:8080",
		"http://user@127.0.0.1:8080",
		"http://127.0.0.1:8080/path",
		"http://127.0.0.1:8080?x=1",
		"http://127.0.0.1:8080#frag",
		"file://127.0.0.1:8080",
	} {
		rec := doRequest(t, handler, http.MethodPost, "/api/comments", `{"target":"X-A-001","text":"hi"}`, map[string]string{
			"Content-Type":  "application/json",
			"Authorization": "Bearer tok",
			"Origin":        badOrigin,
		})
		if rec.Code != http.StatusForbidden {
			t.Errorf("Origin %q status = %d, want 403", badOrigin, rec.Code)
		}
	}
}

// @test(WEB-API-001.S4#2c5d068a, WEB-API-001.E1#2c758edf)
func TestUnknownRouteAndIdentifier(t *testing.T) {
	app := &stubApp{
		getRuleFn: func(ctx context.Context, id string) (*domain.RuleDetail, error) {
			return nil, domain.Wrap(domain.ErrRuleNotFound, "RULE_NOT_FOUND", "rule "+id+" does not exist")
		},
	}
	handler := webhttp.SetupRouter(app, testAssets(), loopbackConfig("tok"))

	rec := doRequest(t, handler, http.MethodGet, "/api/unknown", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown route status = %d, want 404", rec.Code)
	}
	env := decodeError(t, rec)
	if env.Error.Code != "NOT_FOUND" {
		t.Errorf("unknown route code = %q", env.Error.Code)
	}

	rec = doRequest(t, handler, http.MethodGet, "/api/rules/UNKNOWN-000", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown rule status = %d, want 404", rec.Code)
	}
	env = decodeError(t, rec)
	if env.Error.Code != "RULE_NOT_FOUND" || !strings.Contains(env.Error.Message, "UNKNOWN-000") {
		t.Errorf("unknown rule error = %+v", env.Error)
	}

	rec = doRequest(t, handler, http.MethodGet, "/api/rules/", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("trailing slash rule status = %d, want 404", rec.Code)
	}
}

func TestDomainsAndReportEndpoints(t *testing.T) {
	app := &stubApp{
		listDomainsFn: func(ctx context.Context) ([]domain.DomainSummary, error) {
			return []domain.DomainSummary{{Domain: "model", Prefix: "MDL", Title: "Model", RulesTotal: 3}}, nil
		},
		getDomainFn: func(ctx context.Context, name string) (*domain.DomainDetail, error) {
			if name != "model" {
				return nil, domain.Wrap(domain.ErrDomainNotFound, "DOMAIN_NOT_FOUND", "domain "+name+" does not exist")
			}
			return &domain.DomainDetail{Domain: "model", Prefix: "MDL", Title: "Model"}, nil
		},
		reportFn: func(ctx context.Context, id string) (*domain.MappingReport, error) {
			return &domain.MappingReport{
				Rules:     []domain.RuleMapping{{ID: "MDL-ID-001", Domain: "model", Traceable: true}},
				Ingresses: []domain.IngressMapping{},
			}, nil
		},
	}
	handler := webhttp.SetupRouter(app, testAssets(), loopbackConfig("tok"))

	rec := doRequest(t, handler, http.MethodGet, "/api/domains", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/domains = %d: %s", rec.Code, rec.Body.String())
	}
	var domains []v1.DomainSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &domains); err != nil || len(domains) != 1 || domains[0].Domain != "model" {
		t.Fatalf("domains = %+v, err=%v", domains, err)
	}

	rec = doRequest(t, handler, http.MethodGet, "/api/domains/model", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/domains/model = %d: %s", rec.Code, rec.Body.String())
	}
	rec = doRequest(t, handler, http.MethodGet, "/api/domains/unknown", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /api/domains/unknown = %d, want 404", rec.Code)
	}

	rec = doRequest(t, handler, http.MethodGet, "/api/report?id=MDL-ID-001", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/report = %d: %s", rec.Code, rec.Body.String())
	}
	var rep v1.MappingReport
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil || len(rep.Rules) != 1 {
		t.Fatalf("report = %+v, err=%v", rep, err)
	}
}

// @test(WEB-API-001.S3#0693454e, WEB-SEC-004.E2#59f0259f)
func TestValidationDetailsAndConflictErrors(t *testing.T) {
	app := &stubApp{
		rejectRuleFn: func(ctx context.Context, id, reason string) (*domain.RuleDetail, error) {
			return nil, domain.NewValidationError("REASON_REQUIRED", "reason must not be empty", "reason must not be empty")
		},
		saveFileFn: func(ctx context.Context, in domain.FileSaveInput) (*domain.FileSaveResult, error) {
			return nil, domain.Wrap(domain.ErrFileConflict, "FILE_CONFLICT", "file changed since load")
		},
	}
	handler := webhttp.SetupRouter(app, testAssets(), loopbackConfig("tok"))

	rec := doRequest(t, handler, http.MethodPost, "/api/rules/X-A-001/reject", `{"reason":""}`, map[string]string{
		"Content-Type": "application/json", "Authorization": "Bearer tok",
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("reject empty reason status = %d, want 422", rec.Code)
	}
	env := decodeError(t, rec)
	if env.Error.Code != "REASON_REQUIRED" || len(env.Error.Details) != 1 || env.Error.Details[0] != "reason must not be empty" {
		t.Fatalf("reject error = %+v", env.Error)
	}

	rec = doRequest(t, handler, http.MethodPut, "/api/files", `{"path":"a","content":"b","etag":"old"}`, map[string]string{
		"Content-Type": "application/json", "Authorization": "Bearer tok",
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("conflict status = %d, want 409", rec.Code)
	}
	env = decodeError(t, rec)
	if env.Error.Code != "FILE_CONFLICT" {
		t.Fatalf("conflict code = %q", env.Error.Code)
	}
}

// @test(WEB-API-001.E2#d05b3389)
func TestBadRequestsAndOptionalBody(t *testing.T) {
	calls := 0
	app := &stubApp{
		validateRuleFn: func(ctx context.Context, id string) (*domain.RuleDetail, error) {
			calls++
			return &domain.RuleDetail{ID: id, Status: "validated"}, nil
		},
	}
	handler := webhttp.SetupRouter(app, testAssets(), loopbackConfig("tok"))
	auth := map[string]string{"Content-Type": "application/json", "Authorization": "Bearer tok"}

	rec := doRequest(t, handler, http.MethodPost, "/api/rules/X-A-001/validate", "{bad", auth)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad JSON status = %d, want 400", rec.Code)
	}
	decodeError(t, rec)
	if calls != 0 {
		t.Fatalf("app called %d times for bad JSON", calls)
	}

	rec = doRequest(t, handler, http.MethodPost, "/api/rules/X-A-001/validate", "", auth)
	if rec.Code != http.StatusOK {
		t.Fatalf("empty optional body status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	rec = doRequest(t, handler, http.MethodGet, "/api/files/content", "", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing file path status = %d, want 400", rec.Code)
	}
	decodeError(t, rec)

	rec = doRequest(t, handler, http.MethodGet, "/api/inbox?blocking=maybe", "", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid blocking status = %d, want 400", rec.Code)
	}
	decodeError(t, rec)
}

// @test(WEB-API-001.S1#e6d5ec5a, WEB-API-001.S2#f7fde481)
func TestRulesListAndDetailEndpoints(t *testing.T) {
	app := &stubApp{
		listRulesFn: func(ctx context.Context) ([]domain.RuleSummary, error) {
			return []domain.RuleSummary{
				{ID: "MDL-ID-001", Domain: "model", Title: "Stable IDs", Status: "validated", Rev: 2, Fresh: true},
				{ID: "WEB-API-001", Domain: "web", Title: "JSON API", Status: "draft", Rev: 1, Fresh: false},
			}, nil
		},
		getRuleFn: func(ctx context.Context, id string) (*domain.RuleDetail, error) {
			if id != "MDL-ID-001" {
				return nil, domain.Wrap(domain.ErrRuleNotFound, "RULE_NOT_FOUND", "rule "+id+" does not exist")
			}
			return &domain.RuleDetail{
				ID:        "MDL-ID-001",
				Domain:    "model",
				Title:     "Stable IDs",
				Status:    "validated",
				Rev:       2,
				Fresh:     true,
				Statement: "Each rule has a stable identifier.",
				Terms:     []domain.Term{{Term: "Rule ID", Definition: "Stable rule identifier.", Not: []string{"File name"}}},
				Invariants: []domain.Invariant{
					{ID: "MDL-ID-001.I1", Text: "IDs are unique.", Verify: []string{"property"}},
					{ID: "MDL-ID-001.I2", Text: "IDs are stable."},
				},
				Links:        []domain.Link{{Type: "relates_to", Target: "MDL-HASH-001"}},
				Comments:     []domain.Comment{{ID: "CMT-0001", Target: "MDL-ID-001", Author: "human", Text: "Looks good", Status: "open"}},
				Verification: &domain.VerificationDocument{ID: "MDL-ID-001", Kind: "rule", Status: "validated", OK: true},
			}, nil
		},
	}
	handler := webhttp.SetupRouter(app, testAssets(), loopbackConfig("tok"))

	rec := doRequest(t, handler, http.MethodGet, "/api/rules", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/rules status = %d: %s", rec.Code, rec.Body.String())
	}
	var list []v1.RuleSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode /api/rules: %v", err)
	}
	if len(list) != 2 || list[0].ID != "MDL-ID-001" || list[0].Domain != "model" || list[0].Title != "Stable IDs" ||
		list[0].Status != "validated" || list[0].Rev != 2 || !list[0].Fresh {
		t.Fatalf("list[0] = %+v", list)
	}

	rec = doRequest(t, handler, http.MethodGet, "/api/rules/MDL-ID-001", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/rules/MDL-ID-001 status = %d: %s", rec.Code, rec.Body.String())
	}
	var detail v1.RuleDetail
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
		t.Fatalf("decode rule detail: %v", err)
	}
	if detail.ID != "MDL-ID-001" || len(detail.Terms) != 1 || detail.Terms[0].Definition != "Stable rule identifier." ||
		len(detail.Links) != 1 || len(detail.Comments) != 1 || detail.Verification == nil || !detail.Verification.OK {
		t.Fatalf("detail = %+v", detail)
	}
	if len(detail.Invariants) != 2 || len(detail.Invariants[0].Verify) != 1 || detail.Invariants[0].Verify[0] != "property" || len(detail.Invariants[1].Verify) != 0 {
		t.Fatalf("detail.Invariants = %+v, want I1 with [property] and I2 without verify", detail.Invariants)
	}
	var raw map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode raw rule detail: %v", err)
	}
	rawInvs := raw["invariants"].([]any)
	if _, hasVerify := rawInvs[1].(map[string]any)["verify"]; hasVerify {
		t.Fatalf("invariant without verify must omit verify key in JSON, got %v", rawInvs[1])
	}
}

// @test(WEB-ADR-001.E1#8480837c, WEB-ADR-001.E2#cbceb058)
func TestDecisionReviewErrorResponses(t *testing.T) {
	app := &stubApp{
		acceptDecisionFn: func(ctx context.Context, id string) (*domain.Decision, error) {
			return nil, domain.Wrap(domain.ErrDecisionNotFound, "DECISION_NOT_FOUND", "decision "+id+" does not exist")
		},
		rejectDecisionFn: func(ctx context.Context, id, reason string) (*domain.Decision, error) {
			if id == "ADR-9999" {
				return nil, domain.Wrap(domain.ErrDecisionNotFound, "DECISION_NOT_FOUND", "decision "+id+" does not exist")
			}
			if strings.TrimSpace(reason) == "" {
				return nil, domain.NewValidationError("REASON_REQUIRED", "reason is required", "reason must not be empty")
			}
			return &domain.Decision{ID: id, Status: "rejected"}, nil
		},
	}
	handler := webhttp.SetupRouter(app, testAssets(), loopbackConfig("tok"))
	auth := map[string]string{"Content-Type": "application/json", "Authorization": "Bearer tok"}

	rec := doRequest(t, handler, http.MethodPost, "/api/decisions/ADR-9999/accept", "{}", auth)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("accept missing decision status = %d, want 404", rec.Code)
	}
	env := decodeError(t, rec)
	if env.Error.Code != "DECISION_NOT_FOUND" {
		t.Fatalf("accept missing decision code = %q", env.Error.Code)
	}

	rec = doRequest(t, handler, http.MethodPost, "/api/decisions/ADR-9999/reject", `{"reason":"no"}`, auth)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("reject missing decision status = %d, want 404", rec.Code)
	}
	decodeError(t, rec)

	rec = doRequest(t, handler, http.MethodPost, "/api/decisions/ADR-0001/reject", `{"reason":""}`, auth)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("reject empty reason status = %d, want 422", rec.Code)
	}
	env = decodeError(t, rec)
	if env.Error.Code != "REASON_REQUIRED" || len(env.Error.Details) == 0 {
		t.Fatalf("reject empty reason error = %+v", env.Error)
	}
}

// @test(WEB-FILE-001.S4#f4feeafe, WEB-FILE-001.S5#977ee727, WEB-FILE-001.E1#ceea3655, WEB-FILE-001.E2#0f2049a6, WEB-SEC-001.E1#74cd44a2, WEB-SEC-004.E1#ce74feac)
func TestFileEndpointsAndErrors(t *testing.T) {
	fileTarget := "file:docs/specs/domains/web/rules/WEB-FILE-001.yaml"
	storedComments := []domain.Comment{}
	app := &stubApp{
		readFileFn: func(ctx context.Context, path string) (*domain.FileContent, error) {
			return nil, domain.Wrap(domain.ErrFileOutsideRoot, "PATH_OUTSIDE_ROOT", "path escapes repository root")
		},
		saveFileFn: func(ctx context.Context, in domain.FileSaveInput) (*domain.FileSaveResult, error) {
			switch in.Path {
			case "docs/specs/domains/web/rules/WEB-FILE-001.yaml":
				return nil, domain.NewValidationError("MECHANICAL_FIELD", "mechanical fields cannot be changed by file save", "status cannot be changed", "validated_hash cannot be changed")
			case "docs/specs/io-fail.yaml":
				return nil, errors.New("atomic rename failed: disk full")
			default:
				return nil, domain.Wrap(domain.ErrFileOutsideRoot, "WRITE_OUTSIDE_TROPIS_ROOT", "writes are limited to the tropis root")
			}
		},
		addCommentFn: func(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error) {
			c := domain.Comment{ID: "CMT-0010", Target: in.Target, Author: in.Author, Text: in.Text, Status: "open"}
			storedComments = append(storedComments, c)
			return &c, nil
		},
		listCommentsFn: func(ctx context.Context, filter domain.CommentFilter) ([]domain.Comment, error) {
			var out []domain.Comment
			for _, c := range storedComments {
				if filter.Target == "" || c.Target == filter.Target {
					out = append(out, c)
				}
			}
			return out, nil
		},
	}
	handler := webhttp.SetupRouter(app, testAssets(), loopbackConfig("tok"))
	jsonHeaders := map[string]string{"Content-Type": "application/json", "Authorization": "Bearer tok"}

	// Path outside root returns 403 JSON error with no file content.
	rec := doRequest(t, handler, http.MethodGet, "/api/files/content?path=../../etc/passwd", "", nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("read outside root status = %d, want 403", rec.Code)
	}
	decodeError(t, rec)
	if strings.Contains(rec.Body.String(), `"content"`) {
		t.Fatalf("error response unexpectedly includes content field: %s", rec.Body.String())
	}

	// Write outside tropis root returns 403 JSON error.
	rec = doRequest(t, handler, http.MethodPut, "/api/files", `{"path":"README.md","content":"x","etag":"e1"}`, jsonHeaders)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("write outside tropis root status = %d, want 403", rec.Code)
	}
	decodeError(t, rec)

	// Mechanical field edit returns 422 with list of validation errors.
	rec = doRequest(t, handler, http.MethodPut, "/api/files", `{"path":"docs/specs/domains/web/rules/WEB-FILE-001.yaml","content":"status: validated\nvalidated_hash: abcdef01\n","etag":"e1"}`, jsonHeaders)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("mechanical edit status = %d, want 422", rec.Code)
	}
	env := decodeError(t, rec)
	if env.Error.Code != "MECHANICAL_FIELD" || len(env.Error.Details) != 2 {
		t.Fatalf("mechanical edit error = %+v", env.Error)
	}

	// Atomic write failure returns 500 JSON error without leaking internal details.
	rec = doRequest(t, handler, http.MethodPut, "/api/files", `{"path":"docs/specs/io-fail.yaml","content":"x","etag":"e1"}`, jsonHeaders)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("write failure status = %d, want 500", rec.Code)
	}
	env = decodeError(t, rec)
	if env.Error.Code != "INTERNAL_ERROR" || strings.Contains(rec.Body.String(), "disk full") {
		t.Fatalf("write failure error leaked internals: %s", rec.Body.String())
	}

	// File comment uses target file:PATH and appears in the file thread.
	rec = doRequest(t, handler, http.MethodPost, "/api/comments", `{"target":"`+fileTarget+`","text":"Check formatting"}`, jsonHeaders)
	if rec.Code != http.StatusCreated {
		t.Fatalf("add file comment status = %d: %s", rec.Code, rec.Body.String())
	}
	rec = doRequest(t, handler, http.MethodGet, "/api/comments?target="+fileTarget, "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list file comments status = %d: %s", rec.Code, rec.Body.String())
	}
	var comments []v1.Comment
	if err := json.Unmarshal(rec.Body.Bytes(), &comments); err != nil {
		t.Fatalf("decode comments: %v", err)
	}
	if len(comments) != 1 || comments[0].Target != fileTarget || comments[0].Text != "Check formatting" {
		t.Fatalf("file comments = %+v", comments)
	}
}

// @test(WEB-INB-001.S1#f041a5ff, WEB-INB-001.E1#17ce08ee, WEB-INB-001.E2#f1c36324)
func TestInboxEndpointsAndClosedRefusal(t *testing.T) {
	app := &stubApp{
		listInboxFn: func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
			if filter.Status != "open" || filter.Assigned != "human" || filter.Blocking == nil || !*filter.Blocking {
				t.Fatalf("ListInbox filter = %+v, want status=open assigned=human blocking=true", filter)
			}
			return []domain.InboxItem{{ID: "INB-0001", Status: "open", AssignedTo: "human", Blocking: true, Title: "Blocker"}}, nil
		},
		replyInboxFn: func(ctx context.Context, id string, in domain.ReplyInboxInput) (*domain.InboxItem, error) {
			return nil, domain.Wrap(domain.ErrConflict, "INBOX_CLOSED", "cannot reply to closed inbox item "+id)
		},
		resolveInboxFn: func(ctx context.Context, id string, in domain.ResolveInboxInput) (*domain.InboxItem, error) {
			if in.Action == "" {
				return nil, domain.NewValidationError("ACTION_REQUIRED", "an action is required", "action is required")
			}
			return nil, domain.Wrap(domain.ErrConflict, "INBOX_CLOSED", "cannot resolve closed inbox item "+id)
		},
	}
	handler := webhttp.SetupRouter(app, testAssets(), loopbackConfig("tok"))
	jsonHeaders := map[string]string{"Content-Type": "application/json", "Authorization": "Bearer tok"}

	rec := doRequest(t, handler, http.MethodGet, "/api/inbox?status=open&assigned=human&blocking=true", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET filtered inbox status = %d: %s", rec.Code, rec.Body.String())
	}
	var items []v1.InboxItem
	if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil || len(items) != 1 || items[0].ID != "INB-0001" {
		t.Fatalf("filtered inbox = %+v, err=%v", items, err)
	}

	rec = doRequest(t, handler, http.MethodPost, "/api/inbox/INB-0002/reply", `{"text":"too late"}`, jsonHeaders)
	if rec.Code != http.StatusConflict {
		t.Fatalf("reply closed inbox status = %d, want 409", rec.Code)
	}
	decodeError(t, rec)

	rec = doRequest(t, handler, http.MethodPost, "/api/inbox/INB-0002/resolve", `{"action":"none"}`, jsonHeaders)
	if rec.Code != http.StatusConflict {
		t.Fatalf("resolve closed inbox status = %d, want 409", rec.Code)
	}
	decodeError(t, rec)

	rec = doRequest(t, handler, http.MethodPost, "/api/inbox/INB-0001/resolve", `{"action":""}`, jsonHeaders)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("resolve missing action status = %d, want 422", rec.Code)
	}
	env := decodeError(t, rec)
	if env.Error.Code != "ACTION_REQUIRED" {
		t.Fatalf("resolve missing action code = %q", env.Error.Code)
	}
}

// @test(WEB-VERIFY-001.S1#2134e8e4, WEB-VERIFY-001.S2#2aa18157, WEB-VERIFY-001.S3#48379f70, WEB-VERIFY-001.S5#26ae484d, WEB-VERIFY-001.E1#18478d75)
func TestVerifyAndReportEndpoints(t *testing.T) {
	var verifyResult *domain.VerificationReport
	var verifyErr error
	app := &stubApp{
		verifyFn: func(ctx context.Context) (*domain.VerificationReport, error) {
			return verifyResult, verifyErr
		},
		reportFn: func(ctx context.Context, id string) (*domain.MappingReport, error) {
			return &domain.MappingReport{
				Rules: []domain.RuleMapping{{
					ID:        "WEB-API-001",
					Domain:    "web",
					Title:     "JSON API",
					Status:    "validated",
					Hash:      "new12345",
					Traceable: true,
					Tags: []domain.TagUsage{
						{Kind: "implements", File: "internal/web/router.go", Line: 24, Hash: "old12345", CurrentHash: "new12345", Status: "STALE"},
						{Kind: "implements", File: "internal/web/extra.go", Line: 10, Hash: "", CurrentHash: "new12345", Status: "ok"},
					},
				}},
				Ingresses: []domain.IngressMapping{},
			}, nil
		},
	}
	handler := webhttp.SetupRouter(app, testAssets(), loopbackConfig("tok"))

	// S1: All fresh, no gaps.
	verifyResult = &domain.VerificationReport{
		OK: true,
		Documents: []domain.VerificationDocument{{
			ID: "WEB-API-001", Kind: "rule", Status: "validated", OK: true,
			Rows: []domain.VerificationRow{{
				Document: "WEB-API-001", Unit: "S1", Kind: "test", Status: "ok",
				Locations: []domain.TagLocation{{File: "internal/web/inbound/http/http_test.go", Line: 10}},
			}},
		}},
	}
	rec := doRequest(t, handler, http.MethodGet, "/api/verify", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/verify clean status = %d", rec.Code)
	}
	var clean v1.VerificationReport
	if err := json.Unmarshal(rec.Body.Bytes(), &clean); err != nil || !clean.OK || clean.StaleCount != 0 || clean.MissingCount != 0 || len(clean.Documents) != 1 {
		t.Fatalf("clean verify = %+v, err=%v", clean, err)
	}

	// S2 & S3: Stale scenario tag with hashes/file/line and missing integration on error case.
	verifyResult = &domain.VerificationReport{
		OK: false, StaleCount: 1, MissingCount: 1,
		Documents: []domain.VerificationDocument{{
			ID: "WEB-API-001", Kind: "rule", Status: "validated", OK: false,
			Rows: []domain.VerificationRow{
				{
					Document: "WEB-API-001", Unit: "S1", Kind: "test", Status: "STALE",
					OldHash: "aaaaaaaa", CurrentHash: "bbbbbbbb",
					Locations: []domain.TagLocation{{File: "internal/web/inbound/http/http_test.go", Line: 42}},
				},
				{
					Document: "WEB-API-001", Unit: "E1", Kind: "integration", Status: "MISSING", Required: true,
				},
			},
		}},
	}
	rec = doRequest(t, handler, http.MethodGet, "/api/verify", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/verify gaps status = %d", rec.Code)
	}
	var gaps v1.VerificationReport
	if err := json.Unmarshal(rec.Body.Bytes(), &gaps); err != nil || gaps.OK || gaps.StaleCount != 1 || gaps.MissingCount != 1 {
		t.Fatalf("gaps verify = %+v, err=%v", gaps, err)
	}
	rows := gaps.Documents[0].Rows
	if rows[0].Status != "STALE" || rows[0].OldHash != "aaaaaaaa" || rows[0].CurrentHash != "bbbbbbbb" ||
		len(rows[0].Locations) != 1 || rows[0].Locations[0].Line != 42 {
		t.Fatalf("stale row = %+v", rows[0])
	}
	if rows[1].Unit != "E1" || rows[1].Status != "MISSING" || rows[1].Kind != "integration" {
		t.Fatalf("missing integration row = %+v", rows[1])
	}

	// S5: Report distinguishes outdated (old/current hash) and unpinned (empty hash) tags.
	rec = doRequest(t, handler, http.MethodGet, "/api/report", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/report status = %d", rec.Code)
	}
	var rep v1.MappingReport
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil || len(rep.Rules) != 1 || len(rep.Rules[0].Tags) != 2 {
		t.Fatalf("report = %+v, err=%v", rep, err)
	}
	if rep.Rules[0].Tags[0].Status != "STALE" || rep.Rules[0].Tags[0].Hash != "old12345" || rep.Rules[0].Tags[0].CurrentHash != "new12345" {
		t.Fatalf("outdated tag = %+v", rep.Rules[0].Tags[0])
	}
	if rep.Rules[0].Tags[1].Hash != "" || rep.Rules[0].Tags[1].CurrentHash != "new12345" {
		t.Fatalf("unpinned tag = %+v", rep.Rules[0].Tags[1])
	}

	// E1: Unreadable document returns diagnostic error without crashing.
	verifyResult = nil
	verifyErr = domain.NewValidationError("UNREADABLE_DOCUMENT", "cannot read YAML", "bad.yaml: parse error")
	rec = doRequest(t, handler, http.MethodGet, "/api/verify", "", nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("verify unreadable status = %d, want 422", rec.Code)
	}
	env := decodeError(t, rec)
	if env.Error.Code != "UNREADABLE_DOCUMENT" {
		t.Fatalf("verify unreadable code = %q", env.Error.Code)
	}
}

// @test(WEB-SRV-001.S1#f84dd305, WEB-SRV-001.E1#a0187edf)
func TestServeBindsAddressAndRejectsAddressInUse(t *testing.T) {
	app := &stubApp{
		listRulesFn: func(ctx context.Context) ([]domain.RuleSummary, error) {
			return []domain.RuleSummary{{ID: "WEB-SRV-001", Domain: "web", Title: "Serve", Status: "validated", Rev: 2, Fresh: true}}, nil
		},
	}
	const reviewToken = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	handler := webhttp.SetupRouter(app, testAssets(), loopbackConfig(reviewToken))

	// S1: Start server on a loopback address, verify onReady receives URL & token, serve UI + API.
	ctx, cancel := context.WithCancel(context.Background())
	readyCh := make(chan [2]string, 1)
	done := make(chan error, 1)
	go func() {
		done <- webhttp.Serve(ctx, handler, "127.0.0.1:0", reviewToken, func(url, tok string) {
			readyCh <- [2]string{url, tok}
		})
	}()

	var ready [2]string
	select {
	case ready = <-readyCh:
	case err := <-done:
		cancel()
		t.Fatalf("Serve failed early: %v", err)
	case <-time.After(5 * time.Second):
		cancel()
		t.Fatal("timeout waiting for Serve ready")
	}
	if !strings.HasPrefix(ready[0], "http://127.0.0.1:") || ready[1] != reviewToken {
		cancel()
		t.Fatalf("onReady = %v, want http://127.0.0.1:<port> and review token", ready)
	}

	client := &http.Client{
		Timeout:   5 * time.Second,
		Transport: &http.Transport{},
	}
	defer client.CloseIdleConnections()
	resp, err := client.Get(ready[0] + "/")
	if err != nil {
		cancel()
		t.Fatalf("GET /: %v", err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		cancel()
		t.Fatalf("GET / status = %d, want 200", resp.StatusCode)
	}

	resp, err = client.Get(ready[0] + "/api/rules")
	if err != nil {
		cancel()
		t.Fatalf("GET /api/rules: %v", err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		cancel()
		t.Fatalf("GET /api/rules status = %d, want 200", resp.StatusCode)
	}
	client.CloseIdleConnections()

	// E1: Listen address already in use returns an error immediately without calling onReady.
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		cancel()
		t.Fatalf("net.Listen: %v", err)
	}
	defer occupied.Close()

	onReadyCalled := false
	err = webhttp.Serve(context.Background(), handler, occupied.Addr().String(), reviewToken, func(url, tok string) {
		onReadyCalled = true
	})
	if err == nil {
		cancel()
		t.Fatal("Serve on occupied port succeeded, want error")
	}
	if onReadyCalled {
		cancel()
		t.Fatal("onReady called despite address in use")
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Serve shutdown error: %v", err)
	}
}
