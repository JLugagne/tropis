package domain_test

import (
	"path/filepath"
	"testing"

	"github.com/JLugagne/tropis/internal/lsp/domain"
)

// @test(LSP-TAG-001.I8#41518334)
func TestFileURIToPath(t *testing.T) {
	valid := []struct {
		uri  string
		want string
	}{
		{uri: "file:///repo/main.go", want: filepath.FromSlash("/repo/main.go")},
		{uri: "file://localhost/repo/main.go", want: filepath.FromSlash("/repo/main.go")},
		{uri: "file:///repo/with%20space.go", want: filepath.FromSlash("/repo/with space.go")},
	}
	for _, tc := range valid {
		got, ok := domain.FileURIToPath(tc.uri)
		if !ok || got != tc.want {
			t.Fatalf("FileURIToPath(%q) = %q, %v; want %q, true", tc.uri, got, ok, tc.want)
		}
	}

	invalid := []string{
		"untitled:Untitled-1",
		"http://example.com/main.go",
		"file://remote/repo/main.go",
		"file://user@localhost/repo/main.go",
		"file:///repo/main.go?x=1",
		"file:///repo/main.go#fragment",
		"file:///repo/a%2Fb.go",
		"file:///repo/a%5Cb.go",
		"file:///repo/%00.go",
		"file:relative.go",
	}
	for _, uri := range invalid {
		if got, ok := domain.FileURIToPath(uri); ok {
			t.Fatalf("FileURIToPath(%q) = %q, true; want false", uri, got)
		}
	}
}
