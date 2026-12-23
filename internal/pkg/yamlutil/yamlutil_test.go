package yamlutil_test

import (
	"fmt"
	"strings"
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

func TestToJSONValueAllowsSmallAliases(t *testing.T) {
	raw := []byte("base: &base\n  a: 1\n  b: two\nfirst: *base\nsecond: *base\n")
	val, err := yamlutil.ToJSONValue(raw)
	if err != nil {
		t.Fatalf("ToJSONValue: %v", err)
	}
	m := val.(map[string]any)
	first, ok := m["first"].(map[string]any)
	if !ok || fmt.Sprint(first["a"]) != "1" || first["b"] != "two" {
		t.Fatalf("first alias = %#v", m["first"])
	}
	if second, ok := m["second"].(map[string]any); !ok || second["b"] != "two" {
		t.Fatalf("second alias = %#v", m["second"])
	}
}

func buildAliasBomb(depth int) string {
	var b strings.Builder
	b.WriteString("a: &a [lol, lol, lol, lol, lol, lol, lol, lol, lol]\n")
	prev := "a"
	for i := 0; i < depth; i++ {
		name := fmt.Sprintf("b%d", i)
		b.WriteString(name + ": &" + name + " [")
		for j := 0; j < 9; j++ {
			if j > 0 {
				b.WriteString(", ")
			}
			b.WriteString("*" + prev)
		}
		b.WriteString("]\n")
		prev = name
	}
	return b.String()
}

func TestToJSONValueRejectsAliasExpansionBomb(t *testing.T) {
	bomb := buildAliasBomb(5)
	if len(bomb) > 400 {
		t.Fatalf("test setup: bomb unexpectedly large: %d bytes", len(bomb))
	}
	if _, err := yamlutil.ToJSONValue([]byte(bomb)); err == nil {
		t.Fatal("expected alias expansion bomb to be rejected")
	} else if !strings.Contains(err.Error(), "alias expansion") && !strings.Contains(err.Error(), "expanded document") {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := yamlutil.DecodeMapping([]byte(bomb)); err == nil {
		t.Fatal("expected DecodeMapping to reject alias expansion bomb")
	}
}

func TestToJSONValueRejectsAliasCycle(t *testing.T) {
	raw := []byte("a: &a [*a]\n")
	if _, err := yamlutil.ToJSONValue(raw); err == nil {
		t.Fatal("expected alias cycle to be rejected")
	}
	if _, err := yamlutil.DecodeMapping(raw); err == nil {
		t.Fatal("expected DecodeMapping to reject alias cycle")
	}
}
