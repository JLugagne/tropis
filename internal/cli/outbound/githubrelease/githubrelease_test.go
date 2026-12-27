package githubrelease_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/upgradeport/upgradeporttest"
	"github.com/JLugagne/tropis/internal/cli/outbound/githubrelease"
)

func hostOf(t *testing.T, rawURL string) string {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parse url %q: %v", rawURL, err)
	}
	return u.Hostname()
}

func TestUpgraderContract(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/JLugagne/tropis/releases/latest" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name": "v0.2.0",
			"assets": []map[string]any{
				{"name": "checksums.txt", "browser_download_url": "https://" + r.Host + "/checksums.txt"},
			},
		})
	}))
	defer srv.Close()

	u := githubrelease.New(githubrelease.Options{
		APIBaseURL:   srv.URL,
		Owner:        "JLugagne",
		Repo:         "tropis",
		HTTPClient:   srv.Client(),
		AllowedHosts: []string{hostOf(t, srv.URL)},
	})

	upgradeporttest.UpgraderContractTesting(t, u, "v0.2.0")
}

// @test(CLI-UPGRADE-001.E2#56662cde)
func TestFetchReleaseAndDownloadSecurity(t *testing.T) {
	var seenAuthAPI string
	var seenAuthAsset string

	assetSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuthAsset = r.Header.Get("Authorization")
		_, _ = w.Write([]byte("asset-bytes"))
	}))
	defer assetSrv.Close()

	apiSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuthAPI = r.Header.Get("Authorization")
		switch r.URL.Path {
		case "/repos/JLugagne/tropis/releases/tags/v0.2.0":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name": "v0.2.0",
				"assets": []map[string]any{
					{"name": "archive.tar.gz", "browser_download_url": assetSrv.URL + "/archive.tar.gz"},
				},
			})
		case "/redirect-to-http":
			http.Redirect(w, r, "http://example.com/evil", http.StatusFound)
		case "/redirect-to-untrusted":
			http.Redirect(w, r, "https://evil.example/file", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer apiSrv.Close()

	// Share TLS roots for both test servers via a combined client transport using apiSrv's test client?
	// Instead, test API and asset server with their own clients cleanly.
	uAPI := githubrelease.New(githubrelease.Options{
		APIBaseURL:   apiSrv.URL,
		Owner:        "JLugagne",
		Repo:         "tropis",
		Token:        "ghp_test_token",
		HTTPClient:   apiSrv.Client(),
		AllowedHosts: []string{hostOf(t, apiSrv.URL)},
	})

	rel, err := uAPI.FetchRelease(context.Background(), "v0.2.0")
	if err != nil {
		t.Fatalf("FetchRelease(v0.2.0) error = %v", err)
	}
	if rel.TagName != "v0.2.0" || len(rel.Assets) != 1 {
		t.Fatalf("unexpected release: %+v", rel)
	}
	if seenAuthAPI != "Bearer ghp_test_token" {
		t.Fatalf("API Authorization = %q, want Bearer token", seenAuthAPI)
	}

	if _, err := uAPI.FetchRelease(context.Background(), "v9.9.9"); !errors.Is(err, domain.ErrReleaseNotFound) {
		t.Fatalf("missing release error = %v, want ErrReleaseNotFound", err)
	}

	if _, err := uAPI.Download(context.Background(), "http://github.com/a"); !errors.Is(err, domain.ErrInsecureURL) {
		t.Fatalf("http download error = %v, want ErrInsecureURL", err)
	}

	if _, err := uAPI.Download(context.Background(), apiSrv.URL+"/redirect-to-http"); !errors.Is(err, domain.ErrInsecureURL) {
		t.Fatalf("redirect to http error = %v, want ErrInsecureURL", err)
	}

	if _, err := uAPI.Download(context.Background(), apiSrv.URL+"/redirect-to-untrusted"); !errors.Is(err, domain.ErrInsecureURL) {
		t.Fatalf("redirect to untrusted host error = %v, want ErrInsecureURL", err)
	}

	// Verify Download to a non-API asset host succeeds without leaking Authorization.
	uAsset := githubrelease.New(githubrelease.Options{
		APIBaseURL:   "https://api.github.com",
		Owner:        "JLugagne",
		Repo:         "tropis",
		Token:        "ghp_test_token",
		HTTPClient:   assetSrv.Client(),
		AllowedHosts: []string{hostOf(t, assetSrv.URL)},
	})
	data, err := uAsset.Download(context.Background(), assetSrv.URL+"/archive.tar.gz")
	if err != nil {
		t.Fatalf("asset Download error = %v", err)
	}
	if !bytes.Equal(data, []byte("asset-bytes")) {
		t.Fatalf("asset bytes = %q, want asset-bytes", data)
	}
	if seenAuthAsset != "" {
		t.Fatalf("asset host received Authorization header %q, must not leak token", seenAuthAsset)
	}
}

func TestReplaceExecutableAtomicAndPermissions(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "tropis")
	if err := os.WriteFile(binPath, []byte("old-binary"), 0o755); err != nil {
		t.Fatal(err)
	}

	u := githubrelease.New(githubrelease.Options{})
	if err := u.ReplaceExecutable(binPath, []byte("new-binary")); err != nil {
		t.Fatalf("ReplaceExecutable error = %v", err)
	}

	got, err := os.ReadFile(binPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, []byte("new-binary")) {
		t.Fatalf("binary content = %q, want new-binary", got)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(binPath)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0o111 == 0 {
			t.Fatalf("binary mode = %o, want executable", info.Mode().Perm())
		}
	}

	// Verify read-only directory fails cleanly without modifying the original binary.
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		roDir := filepath.Join(t.TempDir(), "ro")
		if err := os.MkdirAll(roDir, 0o755); err != nil {
			t.Fatal(err)
		}
		roBin := filepath.Join(roDir, "tropis")
		if err := os.WriteFile(roBin, []byte("keep-me"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(roDir, 0o555); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.Chmod(roDir, 0o755) }()

		if err := u.ReplaceExecutable(roBin, []byte("new")); err == nil {
			t.Fatal("ReplaceExecutable in read-only dir succeeded, want error")
		}
		still, err := os.ReadFile(roBin)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(still, []byte("keep-me")) {
			t.Fatalf("original binary changed after failed replace: %q", still)
		}
	}
}
