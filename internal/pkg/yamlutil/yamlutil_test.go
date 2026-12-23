package yamlutil_test

import (
	"testing"

	"github.com/JLugagne/tropis/internal/pkg/yamlutil"
)

func TestToJSONValuePreservesUnquotedDateAndTimestamp(t *testing.T) {
	raw := []byte("date: 2026-04-20\nat: 2026-01-01T00:00:00Z\ncount: 42\nflag: true\n")
	val, err := yamlutil.ToJSONValue(raw)
	if err != nil {
		t.Fatalf("ToJSONValue: %v", err)
	}
	m, ok := val.(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", val)
	}
	if got, ok := m["date"].(string); !ok || got != "2026-04-20" {
		t.Fatalf("date = %#v, want string \"2026-04-20\"", m["date"])
	}
	if got, ok := m["at"].(string); !ok || got != "2026-01-01T00:00:00Z" {
		t.Fatalf("at = %#v, want string \"2026-01-01T00:00:00Z\"", m["at"])
	}
}
