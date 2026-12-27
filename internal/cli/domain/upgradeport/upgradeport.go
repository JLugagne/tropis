// Package upgradeport declares the outbound port used by the CLI upgrade use case.
package upgradeport

import (
	"context"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

// Upgrader fetches GitHub release metadata and artifacts and replaces the local executable.
type Upgrader interface {
	FetchRelease(ctx context.Context, version string) (*domain.Release, error)
	Download(ctx context.Context, url string) ([]byte, error)
	CurrentExecutable() (string, error)
	ReplaceExecutable(execPath string, binary []byte) error
	Platform() (goos, goarch string)
}
