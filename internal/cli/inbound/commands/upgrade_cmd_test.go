package commands_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JLugagne/tropis/internal/cli/app"
	"github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/upgradeport"
	"github.com/JLugagne/tropis/internal/cli/domain/upgradeport/upgradeporttest"
	"github.com/JLugagne/tropis/internal/cli/inbound/commands"
	"github.com/JLugagne/tropis/internal/cli/outbound/githubrelease"
)

func runUpgradeCLI(t *testing.T, version string, upgrader upgradeport.Upgrader, args ...string) (int, string, string) {
	t.Helper()
	var out, errw bytes.Buffer
	a := app.New(app.Deps{Version: version, Upgrader: upgrader})
	code := commands.Execute(context.Background(), a, a, &out, &errw, args)
	return code, out.String(), errw.String()
}

// @test(CLI-UPGRADE-001.S4#7525d335)
func TestVersionCommandAndRootFlag(t *testing.T) {
	code, out, errw := runUpgradeCLI(t, "v0.1.0", nil, "version")
	if code != 0 || errw != "" {
		t.Fatalf("version exit=%d out=%q err=%q", code, out, errw)
	}
	var got struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("version JSON decode: %v (%q)", err, out)
	}
	if got.Version != "v0.1.0" {
		t.Fatalf("version = %q, want v0.1.0", got.Version)
	}

	code, out, errw = runUpgradeCLI(t, "v0.1.0", nil, "version", "--format", "md")
	if code != 0 || errw != "" || strings.TrimSpace(out) != "v0.1.0" {
		t.Fatalf("version --format md: exit=%d out=%q err=%q", code, out, errw)
	}

	code, out, errw = runUpgradeCLI(t, "v0.1.0", nil, "--version")
	if code != 0 || errw != "" || strings.TrimSpace(out) != "v0.1.0" {
		t.Fatalf("--version: exit=%d out=%q err=%q", code, out, errw)
	}
}

// @test(CLI-UPGRADE-001.E3#81a05b60)
func TestUpgradeAndVersionUsageErrors(t *testing.T) {
	code, out, errw := runUpgradeCLI(t, "v0.1.0", nil, "upgrade", "--version", "")
	if code != 2 || out != "" || !strings.Contains(errw, "--version") {
		t.Fatalf("empty --version: exit=%d out=%q err=%q", code, out, errw)
	}

	code, out, errw = runUpgradeCLI(t, "v0.1.0", nil, "upgrade", "--format", "yaml")
	if code != 2 || out != "" || !strings.Contains(errw, "json") {
		t.Fatalf("bad upgrade format: exit=%d out=%q err=%q", code, out, errw)
	}

	code, out, errw = runUpgradeCLI(t, "v0.1.0", nil, "version", "--format", "yaml")
	if code != 2 || out != "" || !strings.Contains(errw, "json") {
		t.Fatalf("bad version format: exit=%d out=%q err=%q", code, out, errw)
	}
}

func TestUpgradeCommandJSONAndMarkdownOutput(t *testing.T) {
	mock := &upgradeporttest.MockUpgrader{
		PlatformFunc: func() (string, string) { return "linux", "amd64" },
		FetchReleaseFunc: func(ctx context.Context, version string) (*domain.Release, error) {
			return &domain.Release{TagName: "v0.2.0"}, nil
		},
		CurrentExecutableFunc: func() (string, error) { return "/usr/local/bin/tropis", nil },
	}

	code, out, errw := runUpgradeCLI(t, "v0.1.0", mock, "upgrade", "--check")
	if code != 0 || errw != "" {
		t.Fatalf("upgrade --check exit=%d out=%q err=%q", code, out, errw)
	}
	var dto struct {
		CurrentVersion  string `json:"current_version"`
		TargetVersion   string `json:"target_version"`
		UpdateAvailable bool   `json:"update_available"`
		Upgraded        bool   `json:"upgraded"`
		Path            string `json:"path"`
	}
	if err := json.Unmarshal([]byte(out), &dto); err != nil {
		t.Fatalf("upgrade JSON decode: %v (%q)", err, out)
	}
	if dto.CurrentVersion != "v0.1.0" || dto.TargetVersion != "v0.2.0" || !dto.UpdateAvailable || dto.Upgraded || dto.Path != "/usr/local/bin/tropis" {
		t.Fatalf("unexpected upgrade dto: %+v", dto)
	}

	code, out, errw = runUpgradeCLI(t, "v0.1.0", mock, "upgrade", "--check", "--format", "md")
	if code != 0 || errw != "" || !strings.Contains(out, "v0.2.0") || !strings.Contains(out, "Update available") {
		t.Fatalf("upgrade --check --format md: exit=%d out=%q err=%q", code, out, errw)
	}
}

func TestUpgradeCommandEndToEndWithTLSServer(t *testing.T) {
	newBin := []byte("#!/bin/sh\necho upgraded\n")
	var tarBuf bytes.Buffer
	gw := gzip.NewWriter(&tarBuf)
	tw := tar.NewWriter(gw)
	if err := tw.WriteHeader(&tar.Header{Name: "tropis", Mode: 0o755, Size: int64(len(newBin))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(newBin); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gw.Close(); err != nil {
		t.Fatal(err)
	}
	archive := tarBuf.Bytes()
	sum := sha256.Sum256(archive)
	archiveName := "tropis_0.2.0_linux_amd64.tar.gz"
	checksums := fmt.Sprintf("%s  %s\n", hex.EncodeToString(sum[:]), archiveName)

	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/JLugagne/tropis/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name": "v0.2.0",
				"assets": []map[string]any{
					{"name": archiveName, "browser_download_url": srv.URL + "/download/" + archiveName},
					{"name": "checksums.txt", "browser_download_url": srv.URL + "/download/checksums.txt"},
				},
			})
		case "/download/checksums.txt":
			_, _ = w.Write([]byte(checksums))
		case "/download/" + archiveName:
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	parsed, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	targetBin := filepath.Join(t.TempDir(), "tropis")
	if err := os.WriteFile(targetBin, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}

	realUpgrader := githubrelease.New(githubrelease.Options{
		APIBaseURL:   srv.URL,
		Owner:        "JLugagne",
		Repo:         "tropis",
		HTTPClient:   srv.Client(),
		AllowedHosts: []string{parsed.Hostname()},
	})
	wrapped := &upgradeporttest.MockUpgrader{
		FetchReleaseFunc:      realUpgrader.FetchRelease,
		DownloadFunc:          realUpgrader.Download,
		CurrentExecutableFunc: func() (string, error) { return targetBin, nil },
		ReplaceExecutableFunc: realUpgrader.ReplaceExecutable,
		PlatformFunc:          func() (string, string) { return "linux", "amd64" },
	}

	code, out, errw := runUpgradeCLI(t, "v0.1.0", wrapped, "upgrade")
	if code != 0 || errw != "" {
		t.Fatalf("e2e upgrade exit=%d out=%q err=%q", code, out, errw)
	}
	got, err := os.ReadFile(targetBin)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, newBin) {
		t.Fatalf("replaced binary = %q, want %q", got, newBin)
	}
}
