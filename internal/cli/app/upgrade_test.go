package app_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"testing"

	"github.com/JLugagne/tropis/internal/cli/app"
	"github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/upgradeport/upgradeporttest"
)

func makeTarGz(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	for name, content := range files {
		hdr := &tar.Header{
			Name: name,
			Mode: 0o755,
			Size: int64(len(content)),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("write tar header: %v", err)
		}
		if _, err := tw.Write(content); err != nil {
			t.Fatalf("write tar body: %v", err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := gw.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}
	return buf.Bytes()
}

func makeZip(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("create zip entry: %v", err)
		}
		if _, err := w.Write(content); err != nil {
			t.Fatalf("write zip entry: %v", err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	return buf.Bytes()
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestVersionReturnsConfiguredOrDev(t *testing.T) {
	a := app.New(app.Deps{Version: "v0.1.0"})
	if got := a.Version(context.Background()).Version; got != "v0.1.0" {
		t.Fatalf("Version = %q, want v0.1.0", got)
	}
	dev := app.New(app.Deps{})
	if got := dev.Version(context.Background()).Version; got != "dev" {
		t.Fatalf("default Version = %q, want dev", got)
	}
}

// @test(CLI-UPGRADE-001.S1#282375e0)
func TestUpgradeDownloadsVerifiesAndReplacesTarGzBinary(t *testing.T) {
	newBin := []byte("#!/bin/sh\necho tropis-v0.2.0\n")
	archive := makeTarGz(t, map[string][]byte{"tropis": newBin, "LICENSE": []byte("MIT")})
	archiveName := "tropis_0.2.0_linux_amd64.tar.gz"
	checksums := fmt.Sprintf("%s  %s\n", sha256Hex(archive), archiveName)

	var replacedPath string
	var replacedBytes []byte

	mock := &upgradeporttest.MockUpgrader{
		PlatformFunc: func() (string, string) { return "linux", "amd64" },
		FetchReleaseFunc: func(ctx context.Context, version string) (*domain.Release, error) {
			if version != "" {
				t.Fatalf("version = %q, want empty for latest", version)
			}
			return &domain.Release{
				TagName: "v0.2.0",
				Assets: []domain.ReleaseAsset{
					{Name: archiveName, DownloadURL: "https://github.com/JLugagne/tropis/releases/download/v0.2.0/" + archiveName},
					{Name: "checksums.txt", DownloadURL: "https://github.com/JLugagne/tropis/releases/download/v0.2.0/checksums.txt"},
				},
			}, nil
		},
		DownloadFunc: func(ctx context.Context, url string) ([]byte, error) {
			switch url {
			case "https://github.com/JLugagne/tropis/releases/download/v0.2.0/checksums.txt":
				return []byte(checksums), nil
			case "https://github.com/JLugagne/tropis/releases/download/v0.2.0/" + archiveName:
				return archive, nil
			default:
				return nil, fmt.Errorf("unexpected download URL %q", url)
			}
		},
		CurrentExecutableFunc: func() (string, error) { return "/usr/local/bin/tropis", nil },
		ReplaceExecutableFunc: func(execPath string, binary []byte) error {
			replacedPath = execPath
			replacedBytes = append([]byte(nil), binary...)
			return nil
		},
	}

	a := app.New(app.Deps{Version: "v0.1.0", Upgrader: mock})
	rep, err := a.Upgrade(context.Background(), domain.UpgradeInput{})
	if err != nil {
		t.Fatalf("Upgrade error = %v", err)
	}
	if !rep.UpdateAvailable || !rep.Upgraded {
		t.Fatalf("unexpected report: %+v", rep)
	}
	if rep.CurrentVersion != "v0.1.0" || rep.TargetVersion != "v0.2.0" || rep.Path != "/usr/local/bin/tropis" {
		t.Fatalf("unexpected report fields: %+v", rep)
	}
	if replacedPath != "/usr/local/bin/tropis" || !bytes.Equal(replacedBytes, newBin) {
		t.Fatalf("replaced (%q, %q), want (%q, %q)", replacedPath, replacedBytes, "/usr/local/bin/tropis", newBin)
	}
}

func TestUpgradeSupportsWindowsZipArchive(t *testing.T) {
	newBin := []byte("MZ-tropis-exe")
	archive := makeZip(t, map[string][]byte{"tropis.exe": newBin})
	archiveName := "tropis_0.2.0_windows_amd64.zip"
	checksums := fmt.Sprintf("%s  %s\n", sha256Hex(archive), archiveName)

	var replacedBytes []byte
	mock := &upgradeporttest.MockUpgrader{
		PlatformFunc: func() (string, string) { return "windows", "amd64" },
		FetchReleaseFunc: func(ctx context.Context, version string) (*domain.Release, error) {
			return &domain.Release{
				TagName: "v0.2.0",
				Assets: []domain.ReleaseAsset{
					{Name: archiveName, DownloadURL: "https://github.com/JLugagne/tropis/releases/download/v0.2.0/" + archiveName},
					{Name: "checksums.txt", DownloadURL: "https://github.com/JLugagne/tropis/releases/download/v0.2.0/checksums.txt"},
				},
			}, nil
		},
		DownloadFunc: func(ctx context.Context, url string) ([]byte, error) {
			if url == "https://github.com/JLugagne/tropis/releases/download/v0.2.0/checksums.txt" {
				return []byte(checksums), nil
			}
			return archive, nil
		},
		CurrentExecutableFunc: func() (string, error) { return `C:\bin\tropis.exe`, nil },
		ReplaceExecutableFunc: func(execPath string, binary []byte) error {
			replacedBytes = append([]byte(nil), binary...)
			return nil
		},
	}

	a := app.New(app.Deps{Version: "v0.1.0", Upgrader: mock})
	rep, err := a.Upgrade(context.Background(), domain.UpgradeInput{})
	if err != nil {
		t.Fatalf("Upgrade error = %v", err)
	}
	if !rep.Upgraded || !bytes.Equal(replacedBytes, newBin) {
		t.Fatalf("expected windows zip upgrade, got rep=%+v bytes=%q", rep, replacedBytes)
	}
}

// @test(CLI-UPGRADE-001.S2#9fd0e90e)
func TestUpgradeSkipsWhenAlreadyCurrentUnlessForced(t *testing.T) {
	newBin := []byte("tropis-v0.2.0")
	archive := makeTarGz(t, map[string][]byte{"tropis": newBin})
	archiveName := "tropis_0.2.0_linux_amd64.tar.gz"
	checksums := fmt.Sprintf("%s  %s\n", sha256Hex(archive), archiveName)

	downloads := 0
	replacements := 0
	mock := &upgradeporttest.MockUpgrader{
		PlatformFunc: func() (string, string) { return "linux", "amd64" },
		FetchReleaseFunc: func(ctx context.Context, version string) (*domain.Release, error) {
			return &domain.Release{
				TagName: "v0.2.0",
				Assets: []domain.ReleaseAsset{
					{Name: archiveName, DownloadURL: "https://github.com/JLugagne/tropis/releases/download/v0.2.0/" + archiveName},
					{Name: "checksums.txt", DownloadURL: "https://github.com/JLugagne/tropis/releases/download/v0.2.0/checksums.txt"},
				},
			}, nil
		},
		DownloadFunc: func(ctx context.Context, url string) ([]byte, error) {
			downloads++
			if url == "https://github.com/JLugagne/tropis/releases/download/v0.2.0/checksums.txt" {
				return []byte(checksums), nil
			}
			return archive, nil
		},
		CurrentExecutableFunc: func() (string, error) { return "/usr/local/bin/tropis", nil },
		ReplaceExecutableFunc: func(execPath string, binary []byte) error {
			replacements++
			return nil
		},
	}

	a := app.New(app.Deps{Version: "v0.2.0", Upgrader: mock})
	rep, err := a.Upgrade(context.Background(), domain.UpgradeInput{})
	if err != nil {
		t.Fatalf("Upgrade error = %v", err)
	}
	if rep.UpdateAvailable || rep.Upgraded || downloads != 0 || replacements != 0 {
		t.Fatalf("expected no-op upgrade, got rep=%+v downloads=%d replacements=%d", rep, downloads, replacements)
	}

	rep, err = a.Upgrade(context.Background(), domain.UpgradeInput{Force: true})
	if err != nil {
		t.Fatalf("forced Upgrade error = %v", err)
	}
	if !rep.Upgraded || replacements != 1 {
		t.Fatalf("expected forced reinstall, got rep=%+v replacements=%d", rep, replacements)
	}
}

// @test(CLI-UPGRADE-001.S3#82493b8c)
func TestUpgradeCheckOnlyDoesNotDownloadOrReplace(t *testing.T) {
	mock := &upgradeporttest.MockUpgrader{
		PlatformFunc: func() (string, string) { return "linux", "amd64" },
		FetchReleaseFunc: func(ctx context.Context, version string) (*domain.Release, error) {
			return &domain.Release{TagName: "v0.2.0"}, nil
		},
		CurrentExecutableFunc: func() (string, error) { return "/usr/local/bin/tropis", nil },
	}

	a := app.New(app.Deps{Version: "v0.1.0", Upgrader: mock})
	rep, err := a.Upgrade(context.Background(), domain.UpgradeInput{Check: true})
	if err != nil {
		t.Fatalf("Upgrade --check error = %v", err)
	}
	if !rep.UpdateAvailable || rep.Upgraded || rep.TargetVersion != "v0.2.0" {
		t.Fatalf("unexpected check report: %+v", rep)
	}
}

// @test(CLI-UPGRADE-001.E1#e5368e04)
func TestUpgradeRejectsChecksumMismatchOrMissingChecksums(t *testing.T) {
	archive := makeTarGz(t, map[string][]byte{"tropis": []byte("bin")})
	archiveName := "tropis_0.2.0_linux_amd64.tar.gz"
	replaced := false

	t.Run("checksum mismatch", func(t *testing.T) {
		mock := &upgradeporttest.MockUpgrader{
			PlatformFunc: func() (string, string) { return "linux", "amd64" },
			FetchReleaseFunc: func(ctx context.Context, version string) (*domain.Release, error) {
				return &domain.Release{
					TagName: "v0.2.0",
					Assets: []domain.ReleaseAsset{
						{Name: archiveName, DownloadURL: "https://github.com/JLugagne/tropis/releases/download/v0.2.0/" + archiveName},
						{Name: "checksums.txt", DownloadURL: "https://github.com/JLugagne/tropis/releases/download/v0.2.0/checksums.txt"},
					},
				}, nil
			},
			DownloadFunc: func(ctx context.Context, url string) ([]byte, error) {
				if url == "https://github.com/JLugagne/tropis/releases/download/v0.2.0/checksums.txt" {
					return []byte("0000000000000000000000000000000000000000000000000000000000000000  " + archiveName + "\n"), nil
				}
				return archive, nil
			},
			CurrentExecutableFunc: func() (string, error) { return "/usr/local/bin/tropis", nil },
			ReplaceExecutableFunc: func(execPath string, binary []byte) error {
				replaced = true
				return nil
			},
		}
		a := app.New(app.Deps{Version: "v0.1.0", Upgrader: mock})
		_, err := a.Upgrade(context.Background(), domain.UpgradeInput{})
		if !errors.Is(err, domain.ErrChecksumFailed) {
			t.Fatalf("error = %v, want ErrChecksumFailed", err)
		}
		if replaced {
			t.Fatal("executable must not be replaced on checksum mismatch")
		}
	})

	t.Run("missing checksums asset", func(t *testing.T) {
		mock := &upgradeporttest.MockUpgrader{
			PlatformFunc: func() (string, string) { return "linux", "amd64" },
			FetchReleaseFunc: func(ctx context.Context, version string) (*domain.Release, error) {
				return &domain.Release{
					TagName: "v0.2.0",
					Assets: []domain.ReleaseAsset{
						{Name: archiveName, DownloadURL: "https://github.com/JLugagne/tropis/releases/download/v0.2.0/" + archiveName},
					},
				}, nil
			},
			CurrentExecutableFunc: func() (string, error) { return "/usr/local/bin/tropis", nil },
		}
		a := app.New(app.Deps{Version: "v0.1.0", Upgrader: mock})
		_, err := a.Upgrade(context.Background(), domain.UpgradeInput{})
		if !errors.Is(err, domain.ErrChecksumFailed) {
			t.Fatalf("error = %v, want ErrChecksumFailed", err)
		}
	})
}

func TestUpgradeExplicitVersionNormalizesTagPrefix(t *testing.T) {
	var requested string
	mock := &upgradeporttest.MockUpgrader{
		PlatformFunc: func() (string, string) { return "linux", "amd64" },
		FetchReleaseFunc: func(ctx context.Context, version string) (*domain.Release, error) {
			requested = version
			return &domain.Release{TagName: "v0.1.5"}, nil
		},
		CurrentExecutableFunc: func() (string, error) { return "/usr/local/bin/tropis", nil },
	}
	a := app.New(app.Deps{Version: "v0.2.0", Upgrader: mock})
	rep, err := a.Upgrade(context.Background(), domain.UpgradeInput{Version: "0.1.5", Check: true})
	if err != nil {
		t.Fatalf("Upgrade error = %v", err)
	}
	if requested != "v0.1.5" {
		t.Fatalf("requested tag = %q, want v0.1.5", requested)
	}
	if !rep.UpdateAvailable {
		t.Fatal("explicit version different from current should report UpdateAvailable=true")
	}
}
