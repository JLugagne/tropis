package schema_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JLugagne/tropis/internal/pkg/schema"
)

func minimalSchemaFiles() map[string][]byte {
	files := make(map[string][]byte, len(schema.Names))
	for _, name := range schema.Names {
		files[name] = []byte(`{"type":"object"}`)
	}
	return files
}

func TestCompileBytesAllowsRegisteredSchemaRefs(t *testing.T) {
	files := minimalSchemaFiles()
	files["rule"] = []byte(`{
		"type": "object",
		"properties": {
			"absolute": {"$ref": "https://tropis.local/schema/decision.json"},
			"relative": {"$ref": "decision.json"}
		}
	}`)
	validator, err := schema.CompileBytes(files)
	if err != nil {
		t.Fatalf("CompileBytes: %v", err)
	}
	if problems := validator.Validate("rule", map[string]any{
		"absolute": map[string]any{"id": "ADR-0001"},
		"relative": map[string]any{"id": "ADR-0002"},
	}); len(problems) != 0 {
		t.Fatalf("expected valid document, got %+v", problems)
	}
	if problems := validator.Validate("rule", map[string]any{
		"absolute": "not an object",
	}); len(problems) == 0 {
		t.Fatal("expected referenced schema to reject non-object")
	}
}

func TestCompileBytesRejectsFileRef(t *testing.T) {
	outside := t.TempDir()
	secretPath := filepath.Join(outside, "secret.json")
	if err := os.WriteFile(secretPath, []byte(`{"const":"LOCAL-FILE-SECRET"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	files := minimalSchemaFiles()
	files["rule"] = []byte(`{
		"type": "object",
		"properties": {"title": {"$ref": "file://` + secretPath + `"}}
	}`)
	_, err := schema.CompileBytes(files)
	if err == nil {
		t.Fatal("expected file:// schema ref to be rejected")
	}
	if strings.Contains(err.Error(), "LOCAL-FILE-SECRET") {
		t.Fatalf("error leaked local file contents: %v", err)
	}
}

func TestCompileBytesRejectsExternalURLRefs(t *testing.T) {
	for _, ref := range []string{
		"http://example.invalid/schema.json",
		"https://example.invalid/schema.json",
		"ftp://example.invalid/schema.json",
	} {
		t.Run(ref, func(t *testing.T) {
			files := minimalSchemaFiles()
			files["rule"] = []byte(`{
				"type": "object",
				"properties": {"title": {"$ref": "` + ref + `"}}
			}`)
			if _, err := schema.CompileBytes(files); err == nil {
				t.Fatalf("expected external ref %s to be rejected", ref)
			}
		})
	}
}
