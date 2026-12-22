package http_test

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/JLugagne/tropis/internal/web/domain"
	"github.com/JLugagne/tropis/internal/web/domain/usecases/webuc"
	webhttp "github.com/JLugagne/tropis/internal/web/inbound/http"
	v1 "github.com/JLugagne/tropis/pkg/web/http/v1"
)

type stubApp struct {
	webuc.Queries
	webuc.Commands
	validateRuleFn func(ctx context.Context, id string) (*domain.RuleDetail, error)
	rejectRuleFn   func(ctx context.Context, id, reason string) (*domain.RuleDetail, error)
	getRuleFn      func(ctx context.Context, id string) (*domain.RuleDetail, error)
	addCommentFn   func(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error)
	saveFileFn     func(ctx context.Context, in domain.FileSaveInput) (*domain.FileSaveResult, error)
}

var _ webhttp.App = (*stubApp)(nil)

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

func testAssets() fs.FS {
	return fstest.MapFS{
		"index.html": {Data: []byte("<!doctype html><title>Tropis UI</title>")},
		"styles.css": {Data: []byte("body { margin: 0; }")},
		"app.js":     {Data: []byte("console.log('tropis ui');")},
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

	rec = doRequest(t, handler, http.MethodPost, "/api/comments", `{"target":"X-A-001","text":"hi"}`, map[string]string{"Content-Type": "application/json; charset=utf-8"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("json with charset status = %d, want 201: %s", rec.Code, rec.Body.String())
	}

	rec = doRequest(t, handler, http.MethodPut, "/api/files", `{"path":"a","content":"b","etag":"e"}`, map[string]string{"Content-Type": "text/plain"})
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("PUT text/plain status = %d, want 415", rec.Code)
	}
}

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

func TestRequireAllAuthOutsideLoopback(t *testing.T) {
	calls := 0
	app := &stubApp{
		addCommentFn: func(ctx context.Context, in domain.AddCommentInput) (*domain.Comment, error) {
			calls++
			return &domain.Comment{ID: "CMT-0001", Target: in.Target, Text: in.Text, Status: "open"}, nil
		},
	}
	cfg := domain.SecurityConfig{
		Addr: "192.168.1.5:8080", Loopback: false, ReviewToken: "secret", RequireAllAuth: true,
		AllowedHosts: []string{"192.168.1.5"},
	}
	handler := webhttp.SetupRouter(app, testAssets(), cfg)
	body := `{"target":"X-A-001","text":"hi"}`

	req := httptest.NewRequest(http.MethodPost, "/api/comments", strings.NewReader(body))
	req.Host = "192.168.1.5:8080"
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
	req.Host = "192.168.1.5:8080"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer secret")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("authenticated mutation status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
}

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

	rec = doRequest(t, handler, http.MethodGet, "/api/rules/X-A-999", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown rule status = %d, want 404", rec.Code)
	}
	env = decodeError(t, rec)
	if env.Error.Code != "RULE_NOT_FOUND" || !strings.Contains(env.Error.Message, "X-A-999") {
		t.Errorf("unknown rule error = %+v", env.Error)
	}

	rec = doRequest(t, handler, http.MethodGet, "/api/rules/", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("trailing slash rule status = %d, want 404", rec.Code)
	}
}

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
		"Content-Type": "application/json",
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("conflict status = %d, want 409", rec.Code)
	}
	env = decodeError(t, rec)
	if env.Error.Code != "FILE_CONFLICT" {
		t.Fatalf("conflict code = %q", env.Error.Code)
	}
}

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
