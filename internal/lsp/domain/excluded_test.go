package domain_test

import (
	"testing"

	"github.com/JLugagne/tropis/internal/lsp/domain"
)

// @test(LSP-TAG-001.I8#41518334)
func TestIsExcludedUsesRootRelativeConfiguredPaths(t *testing.T) {
	excludes := []string{"dist", "build", "pkg/output", "README.md"}
	for _, rel := range []string{
		"internal/dist/foo.go",
		"pkg/build/bar.go",
		"docs/build/foo.go",
		"internal/README.md",
	} {
		if domain.IsExcluded(rel, "docs/specs", excludes) {
			t.Fatalf("IsExcluded(%q) = true, want false for nested path", rel)
		}
	}
	for _, rel := range []string{
		"dist/foo.go",
		"dist",
		"build/out/c.go",
		"pkg/output/x.go",
		"README.md",
		".git/config",
		"internal/node_modules/pkg/index.js",
		"docs/specs/rule.yaml",
	} {
		if !domain.IsExcluded(rel, "docs/specs", excludes) {
			t.Fatalf("IsExcluded(%q) = false, want true", rel)
		}
	}
}
