package tropis

import (
	"runtime/debug"
	"strings"
)

// Version is set at build time via:
// -ldflags "-X github.com/JLugagne/tropis/cmd/tropis.Version=vX.Y.Z"
var Version = ""

// ResolveVersion returns the injected build version, falling back to Go module
// build info (for `go install ...@vX.Y.Z`) and finally "dev".
func ResolveVersion(injected string) string {
	if v := strings.TrimSpace(injected); v != "" {
		return v
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := strings.TrimSpace(info.Main.Version); v != "" && v != "(devel)" {
			return v
		}
	}
	return "dev"
}
