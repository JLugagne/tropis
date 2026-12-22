package app_test

import (
	"os"
	"path/filepath"
	"testing"
)

func testSchemas(t *testing.T) map[string][]byte {
	t.Helper()
	names := []string{"config", "domain", "glossary", "rule", "ingress", "decision", "inbox", "comment"}
	out := make(map[string][]byte, len(names))
	for _, n := range names {
		data, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "specs", "schema", n+".json"))
		if err != nil {
			t.Fatal(err)
		}
		out[n] = data
	}
	return out
}
