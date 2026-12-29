package http_test

import (
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JLugagne/tropis/internal/web/domain"
	webhttp "github.com/JLugagne/tropis/internal/web/inbound/http"
)

func TestStaticAssetETagAndGzipCompression(t *testing.T) {
	app := &stubApp{
		listRulesFn: func(ctx context.Context) ([]domain.RuleSummary, error) {
			return []domain.RuleSummary{{ID: "WEB-SRV-001", Domain: "web", Title: "Serve", Status: "validated", Rev: 1, Fresh: true}}, nil
		},
	}
	handler := webhttp.SetupRouter(app, testAssets(), loopbackConfig("tok"))

	// Asset GET with Accept-Encoding: gzip returns ETag and compressed body.
	req := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	req.Host = "127.0.0.1:8080"
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip", rec.Header().Get("Content-Encoding"))
	}
	etag := rec.Header().Get("ETag")
	if etag == "" {
		t.Fatal("expected non-empty ETag on embedded asset")
	}
	gr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	body, err := io.ReadAll(gr)
	_ = gr.Close()
	if err != nil {
		t.Fatalf("read gzipped asset: %v", err)
	}
	if len(body) == 0 {
		t.Fatal("empty decompressed asset body")
	}

	// Conditional GET with matching If-None-Match returns 304 without gzip body.
	req304 := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	req304.Host = "127.0.0.1:8080"
	req304.Header.Set("Accept-Encoding", "gzip")
	req304.Header.Set("If-None-Match", etag)
	rec304 := httptest.NewRecorder()
	handler.ServeHTTP(rec304, req304)
	if rec304.Code != http.StatusNotModified {
		t.Fatalf("conditional status = %d, want 304", rec304.Code)
	}
	if rec304.Body.Len() != 0 {
		t.Fatalf("304 body length = %d, want 0", rec304.Body.Len())
	}

	// API GET with Accept-Encoding: gzip compresses JSON responses.
	apiReq := httptest.NewRequest(http.MethodGet, "/api/rules", nil)
	apiReq.Host = "127.0.0.1:8080"
	apiReq.Header.Set("Accept-Encoding", "gzip, deflate")
	apiRec := httptest.NewRecorder()
	handler.ServeHTTP(apiRec, apiReq)
	if apiRec.Code != http.StatusOK {
		t.Fatalf("api status = %d, want 200", apiRec.Code)
	}
	if apiRec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("api Content-Encoding = %q, want gzip", apiRec.Header().Get("Content-Encoding"))
	}
	agr, err := gzip.NewReader(apiRec.Body)
	if err != nil {
		t.Fatalf("api gzip.NewReader: %v", err)
	}
	apiBody, err := io.ReadAll(agr)
	_ = agr.Close()
	if err != nil {
		t.Fatalf("read gzipped api response: %v", err)
	}
	if !strings.Contains(string(apiBody), "WEB-SRV-001") {
		t.Fatalf("unexpected api body: %s", string(apiBody))
	}
}
