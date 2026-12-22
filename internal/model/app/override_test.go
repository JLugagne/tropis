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

	valid := []byte("# Editorial comment only\n" + strings.Replace(
		string(raw),
		"title: Rule identifiers are unique and are never reused",
		"title:   \"Renamed title\"",
		1,
	))

	// @test(MDL-HASH-003.S4#3bf11305)
	t.Run("validated rule with title or comment change only stays valid", func(t *testing.T) {
		report, err := a.CheckOverride(ctx, rel, valid)
		if err != nil {
			t.Fatal(err)
		}
		if !report.OK {
			t.Fatalf("title/comment-only change must stay valid: %+v", report.Findings)
		}
	})

	oldHash, err := a.HashesOverride(ctx, rel, raw)
	if err != nil {
		t.Fatal(err)
	}

	// @test(MDL-HASH-001.S1#fd05d1c3)
	t.Run("title comment and YAML format edits keep semantic hash unchanged", func(t *testing.T) {
		newHash, err := a.HashesOverride(ctx, rel, valid)
		if err != nil {
			t.Fatal(err)
		}
		if oldHash.Hash != newHash.Hash {
			t.Fatalf("title/comment/format change must not change the semantic hash: %s != %s", oldHash.Hash, newHash.Hash)
		}
		if oldHash.GlossaryHash != newHash.GlossaryHash {
			t.Fatalf("title/comment/format change must not change the glossary hash: %s != %s", oldHash.GlossaryHash, newHash.GlossaryHash)
		}
	})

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
	report, err := a.CheckOverride(ctx, rel, broken)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("missing statement must fail the check")
	}
}
