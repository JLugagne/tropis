package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JLugagne/tropis/internal/model/app"
	"github.com/JLugagne/tropis/internal/model/outbound/yamlrepo"
)

func TestCheckOverrideAndHashesOverride(t *testing.T) {
	repoRoot := filepath.Join("..", "..", "..")
	a := app.New(app.Deps{Repo: yamlrepo.New(repoRoot)})
	ctx := context.Background()
	rel := "docs/specs/domains/model/rules/MDL-ID-001.yaml"
	raw, err := os.ReadFile(filepath.Join(repoRoot, rel))
	if err != nil {
		t.Fatal(err)
	}

	valid := []byte(strings.Replace(string(raw), "title: Rule identifiers are unique and are never reused", "title: Renamed title", 1))
	report, err := a.CheckOverride(ctx, rel, valid)
	if err != nil {
		t.Fatal(err)
	}
	if !report.OK {
		t.Fatalf("title-only change must stay valid: %+v", report.Findings)
	}
	oldHash, err := a.HashesOverride(ctx, rel, raw)
	if err != nil {
		t.Fatal(err)
	}
	newHash, err := a.HashesOverride(ctx, rel, valid)
	if err != nil {
		t.Fatal(err)
	}
	if oldHash.Hash != newHash.Hash {
		t.Fatalf("title change must not change the semantic hash: %s != %s", oldHash.Hash, newHash.Hash)
	}

	changed := []byte(strings.Replace(string(raw), "Each document has a stable identifier.", "Each document has a changed identifier.", 1))
	newHash2, err := a.HashesOverride(ctx, rel, changed)
	if err != nil {
		t.Fatal(err)
	}
	if newHash2.Hash == oldHash.Hash {
		t.Fatal("statement change must change the semantic hash")
	}
	if newHash2.GlossaryHash != oldHash.GlossaryHash {
		t.Fatal("statement change must not change the glossary hash")
	}

	broken := []byte(strings.Replace(string(raw), "title: Rule identifiers are unique and are never reused", "title: \"\"", 1))
	report, err = a.CheckOverride(ctx, rel, broken)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("missing statement must fail the check")
	}
}
