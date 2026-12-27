// Package upgradeporttest provides a functional mock and contract test suite for upgradeport.Upgrader.
package upgradeporttest

import (
	"context"
	"testing"

	"github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/upgradeport"
)

// MockUpgrader is a function-based mock implementation of upgradeport.Upgrader.
//
// Example usage:
//
//	mock := &upgradeporttest.MockUpgrader{
//		FetchReleaseFunc: func(ctx context.Context, version string) (*domain.Release, error) {
//			return &domain.Release{TagName: "v0.2.0"}, nil
//		},
//	}
type MockUpgrader struct {
	FetchReleaseFunc      func(ctx context.Context, version string) (*domain.Release, error)
	DownloadFunc          func(ctx context.Context, url string) ([]byte, error)
	CurrentExecutableFunc func() (string, error)
	ReplaceExecutableFunc func(execPath string, binary []byte) error
	PlatformFunc          func() (goos, goarch string)
}

func (m *MockUpgrader) FetchRelease(ctx context.Context, version string) (*domain.Release, error) {
	if m.FetchReleaseFunc == nil {
		panic("called not defined FetchReleaseFunc")
	}
	return m.FetchReleaseFunc(ctx, version)
}

func (m *MockUpgrader) Download(ctx context.Context, url string) ([]byte, error) {
	if m.DownloadFunc == nil {
		panic("called not defined DownloadFunc")
	}
	return m.DownloadFunc(ctx, url)
}

func (m *MockUpgrader) CurrentExecutable() (string, error) {
	if m.CurrentExecutableFunc == nil {
		panic("called not defined CurrentExecutableFunc")
	}
	return m.CurrentExecutableFunc()
}

func (m *MockUpgrader) ReplaceExecutable(execPath string, binary []byte) error {
	if m.ReplaceExecutableFunc == nil {
		panic("called not defined ReplaceExecutableFunc")
	}
	return m.ReplaceExecutableFunc(execPath, binary)
}

func (m *MockUpgrader) Platform() (goos, goarch string) {
	if m.PlatformFunc == nil {
		panic("called not defined PlatformFunc")
	}
	return m.PlatformFunc()
}

// UpgraderContractTesting verifies that an upgradeport.Upgrader implementation satisfies
// core contract guarantees: platform reporting, executable resolution, HTTPS enforcement,
// and release fetching.
func UpgraderContractTesting(t *testing.T, u upgradeport.Upgrader, wantTag string) {
	t.Helper()
	ctx := context.Background()

	t.Run("Contract: Platform returns non-empty OS and architecture", func(t *testing.T) {
		goos, goarch := u.Platform()
		if goos == "" || goarch == "" {
			t.Fatalf("Platform() = (%q, %q), want non-empty", goos, goarch)
		}
	})

	t.Run("Contract: CurrentExecutable returns non-empty path", func(t *testing.T) {
		path, err := u.CurrentExecutable()
		if err != nil {
			t.Fatalf("CurrentExecutable() error = %v", err)
		}
		if path == "" {
			t.Fatal("CurrentExecutable() returned empty path")
		}
	})

	t.Run("Contract: FetchRelease returns latest release metadata", func(t *testing.T) {
		rel, err := u.FetchRelease(ctx, "")
		if err != nil {
			t.Fatalf("FetchRelease() error = %v", err)
		}
		if rel == nil || rel.TagName != wantTag {
			t.Fatalf("FetchRelease() = %+v, want TagName %q", rel, wantTag)
		}
	})

	t.Run("Contract: Download rejects non-HTTPS URLs", func(t *testing.T) {
		_, err := u.Download(ctx, "http://github.com/JLugagne/tropis/releases/download/v0.2.0/checksums.txt")
		if err == nil {
			t.Fatal("Download(http://...) succeeded, want error")
		}
	})
}
