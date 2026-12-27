package tropis_test

import (
	"testing"

	"github.com/JLugagne/tropis/cmd/tropis"
)

func TestResolveVersion(t *testing.T) {
	if got := tropis.ResolveVersion("v0.2.0"); got != "v0.2.0" {
		t.Fatalf("ResolveVersion(v0.2.0) = %q, want v0.2.0", got)
	}
	if got := tropis.ResolveVersion("  v1.0.0  "); got != "v1.0.0" {
		t.Fatalf("ResolveVersion trimmed = %q, want v1.0.0", got)
	}
	if got := tropis.ResolveVersion(""); got == "" {
		t.Fatal("ResolveVersion(\"\") returned empty string")
	}
}
