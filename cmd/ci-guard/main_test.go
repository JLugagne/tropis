package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func initTestRepo(t *testing.T) (string, func(...string) string) {
	t.Helper()
	repo := t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Tester",
			"GIT_AUTHOR_EMAIL=tester@example.com",
			"GIT_COMMITTER_NAME=Tester",
			"GIT_COMMITTER_EMAIL=tester@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	runGit("init", "-q")
	writeRepoFile(t, repo, ".tropis.yaml", "root: docs/specs\n")
	writeRepoFile(t, repo, "docs/specs/domains/a/rules/A-A-001.yaml", "id: A-A-001\nstatus: draft\nstatement: Draft rule.\n")
	writeRepoFile(t, repo, "docs/specs/domains/a/rules/A-A-002.yaml", "id: A-A-002\nstatus: validated\nvalidated_hash: aaaaaaaa\nglossary_hash: bbbbbbbb\nstatement: Validated rule.\n")
	runGit("add", ".")
	runGit("commit", "-q", "-m", "base")
	return repo, runGit
}

func writeRepoFile(t *testing.T, repo, rel, content string) {
	t.Helper()
	full := filepath.Join(repo, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func TestEvaluateDiffDetectsYAMLVariantsForValidationFields(t *testing.T) {
	cases := []struct {
		name    string
		content string
	}{
		{
			name:    "quoted key and value",
			content: "id: A-A-001\n\"status\": \"validated\"\nstatement: Draft rule.\n",
		},
		{
			name:    "flow mapping",
			content: "{id: A-A-001, status: validated, statement: Draft rule.}\n",
		},
		{
			name:    "block scalar status",
			content: "id: A-A-001\nstatus: |-\n  validated\nstatement: Draft rule.\n",
		},
		{
			name:    "space before colon on validated_hash",
			content: "id: A-A-001\nstatus: draft\nvalidated_hash : 12345678\nstatement: Draft rule.\n",
		},
		{
			name:    "YAML anchor for accepted decision",
			content: "id: ADR-0001\nkind: adr\nstatus: &st accepted\ntitle: T\n",
		},
		{
			name:    "quoted glossary_hash",
			content: "id: A-A-001\nstatus: draft\n'glossary_hash': 'deadbeef'\nstatement: Draft rule.\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo, runGit := initTestRepo(t)
			base := runGit("rev-parse", "HEAD")

			writeRepoFile(t, repo, "docs/specs/domains/a/rules/A-A-001.yaml", tc.content)
			runGit("add", ".")
			runGit("commit", "-q", "-m", tc.name)
			head := runGit("rev-parse", "HEAD")

			res, err := evaluateDiff(repo, base, head, nil)
			if err != nil {
				t.Fatalf("evaluateDiff: %v", err)
			}
			if !res.NeedsOwner {
				t.Fatalf("expected NeedsOwner=true for %s, got false", tc.name)
			}
		})
	}
}

func TestEvaluateDiffAllowsDraftEditAndReopenWithoutOwner(t *testing.T) {
	repo, runGit := initTestRepo(t)
	base := runGit("rev-parse", "HEAD")

	// Agent edits draft rule and reopens validated rule to draft without changing hashes.
	writeRepoFile(t, repo, "docs/specs/domains/a/rules/A-A-001.yaml", "id: A-A-001\nstatus: draft\nstatement: Updated draft rule.\n")
	writeRepoFile(t, repo, "docs/specs/domains/a/rules/A-A-002.yaml", "id: A-A-002\nstatus: draft\nvalidated_hash: aaaaaaaa\nglossary_hash: bbbbbbbb\nstatement: Reopened rule.\n")
	runGit("add", ".")
	runGit("commit", "-q", "-m", "draft updates")
	head := runGit("rev-parse", "HEAD")

	res, err := evaluateDiff(repo, base, head, nil)
	if err != nil {
		t.Fatalf("evaluateDiff: %v", err)
	}
	if res.NeedsOwner {
		t.Fatalf("expected NeedsOwner=false for draft/reopen edits, got true: %v", res.Reasons)
	}
}

func TestEvaluateDiffGuardsDefaultConfigWorkflowsAndSchemas(t *testing.T) {
	files := []struct {
		path    string
		content string
	}{
		{".tropis.yaml", "root: alt/specs\n"},
		{".github/CODEOWNERS", "* @someone\n"},
		{".github/workflows/other.yml", "name: Other\n"},
		{".claude/settings.json", "{}\n"},
		{"docs/specs/schema/rule.json", "{}\n"},
	}

	for _, f := range files {
		t.Run(f.path, func(t *testing.T) {
			repo, runGit := initTestRepo(t)
			base := runGit("rev-parse", "HEAD")

			writeRepoFile(t, repo, f.path, f.content)
			runGit("add", ".")
			runGit("commit", "-q", "-m", "modify "+f.path)
			head := runGit("rev-parse", "HEAD")

			res, err := evaluateDiff(repo, base, head, nil)
			if err != nil {
				t.Fatalf("evaluateDiff: %v", err)
			}
			if !res.NeedsOwner {
				t.Fatalf("expected NeedsOwner=true when %s changes", f.path)
			}
		})
	}
}

func TestEvaluateDiffGuardsConfiguredExtraPathsOnlyWhenSpecified(t *testing.T) {
	extra := []string{
		"cmd/ci-guard/",
		"internal/model/",
		"go.mod",
		"Makefile",
	}

	t.Run("not guarded by default in external repos", func(t *testing.T) {
		repo, runGit := initTestRepo(t)
		base := runGit("rev-parse", "HEAD")

		writeRepoFile(t, repo, "internal/model/domain/hash.go", "package domain\n")
		writeRepoFile(t, repo, "go.mod", "module example.com/app\n")
		runGit("add", ".")
		runGit("commit", "-q", "-m", "normal code change")
		head := runGit("rev-parse", "HEAD")

		res, err := evaluateDiff(repo, base, head, nil)
		if err != nil {
			t.Fatalf("evaluateDiff: %v", err)
		}
		if res.NeedsOwner {
			t.Fatalf("expected NeedsOwner=false without extra guard paths, got true: %v", res.Reasons)
		}
	})

	for _, path := range []string{"cmd/ci-guard/main.go", "internal/model/domain/hash.go", "go.mod", "Makefile"} {
		t.Run("guarded via extra paths: "+path, func(t *testing.T) {
			repo, runGit := initTestRepo(t)
			base := runGit("rev-parse", "HEAD")

			writeRepoFile(t, repo, path, "changed\n")
			runGit("add", ".")
			runGit("commit", "-q", "-m", "modify "+path)
			head := runGit("rev-parse", "HEAD")

			res, err := evaluateDiff(repo, base, head, extra)
			if err != nil {
				t.Fatalf("evaluateDiff: %v", err)
			}
			if !res.NeedsOwner {
				t.Fatalf("expected NeedsOwner=true when configured guard path %s changes", path)
			}
		})
	}
}

func TestIsGuardedInfraPathNormalizationAndPrefixes(t *testing.T) {
	roots := []string{"docs/specs"}
	extra := []string{"internal/pkg/yamlutil/", "internal/model/", "go.mod", "Makefile"}
	cases := []struct {
		name string
		path string
		want bool
	}{
		{"normalized dot slash", "./internal/pkg/yamlutil/yamlutil.go", true},
		{"windows separators", `internal\pkg\yamlutil\yamlutil.go`, true},
		{"leading slash", "/internal/model/domain/hash.go", true},
		{"prefix boundary rejected", "internal/pkg/yamlutilx/yamlutil.go", false},
		{"model prefix boundary rejected", "internal/modelx/hash.go", false},
		{"schema under root", "docs/specs/schema/rule.json", true},
		{"ordinary rule", "docs/specs/domains/a/rules/A-A-001.yaml", false},
		{"nested schema dir outside root schema", "docs/specs/domains/a/schema/rule.json", false},
		{"github workflow", ".github/workflows/tropis-ci.yml", true},
		{"github dependabot", ".github/dependabot.yml", true},
		{"go mod", "go.mod", true},
		{"go mod prefix boundary rejected", "go.mod.extra", false},
		{"makefile", "Makefile", true},
		{"readme", "README.md", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isGuardedInfraPath(tc.path, roots, extra); got != tc.want {
				t.Fatalf("isGuardedInfraPath(%q) = %v, want %v", tc.path, got, tc.want)
			}
		})
	}

	if !isGuardedInfraPath("specs/custom/schema/rule.json", []string{"specs/custom"}, nil) {
		t.Fatal("expected schema under custom tropis root to be guarded")
	}
}

func TestEvaluateDiffRespectsCustomRootInConfig(t *testing.T) {
	repo, runGit := initTestRepo(t)
	writeRepoFile(t, repo, ".tropis.yaml", "root: specs/custom\n")
	writeRepoFile(t, repo, "specs/custom/domains/a/rules/A-A-001.yaml", "id: A-A-001\nstatus: draft\n")
	runGit("add", ".")
	runGit("commit", "-q", "-m", "custom root")
	base := runGit("rev-parse", "HEAD")

	writeRepoFile(t, repo, "specs/custom/domains/a/rules/A-A-001.yaml", "id: A-A-001\nstatus: validated\nvalidated_hash: 11111111\n")
	runGit("add", ".")
	runGit("commit", "-q", "-m", "validate in custom root")
	head := runGit("rev-parse", "HEAD")

	res, err := evaluateDiff(repo, base, head, nil)
	if err != nil {
		t.Fatalf("evaluateDiff: %v", err)
	}
	if !res.NeedsOwner {
		t.Fatalf("expected NeedsOwner=true in custom tropis root")
	}
}

// @test(REV-VAL-001.S6#709d734f)
func TestEvaluateDiffDetectsSuspectAcksWithoutCodeChange(t *testing.T) {
	repo, runGit := initTestRepo(t)
	writeRepoFile(t, repo, "src/service.go", "package src\n\n// @implements(SHR-ACL-001#11111111)\nfunc Do() int { return 1 }\n")
	writeRepoFile(t, repo, "src/service_test.go", "package src\n\n// @test(SHR-ACL-001.S1#22222222)\nfunc TestDo() { _ = Do() }\n")
	runGit("add", ".")
	runGit("commit", "-q", "-m", "add source files")
	base := runGit("rev-parse", "HEAD")

	// service.go: ONLY the tag hash changed -> suspect ack.
	writeRepoFile(t, repo, "src/service.go", "package src\n\n// @implements(SHR-ACL-001#aaaaaaaa)\nfunc Do() int { return 1 }\n")
	// service_test.go: tag hash changed AND test code changed -> NOT suspect.
	writeRepoFile(t, repo, "src/service_test.go", "package src\n\n// @test(SHR-ACL-001.S1#bbbbbbbb)\nfunc TestDo() { if Do() != 1 { panic(\"bad\") } }\n")
	runGit("add", ".")
	runGit("commit", "-q", "-m", "ack hashes")
	head := runGit("rev-parse", "HEAD")

	res, err := evaluateDiff(repo, base, head, nil)
	if err != nil {
		t.Fatalf("evaluateDiff: %v", err)
	}
	if len(res.SuspectAcks) != 1 || res.SuspectAcks[0] != "src/service.go" {
		t.Fatalf("SuspectAcks = %v, want [src/service.go]", res.SuspectAcks)
	}
}

func TestEvaluateDiffFailsOnInvalidCommitRef(t *testing.T) {
	repo, runGit := initTestRepo(t)
	base := runGit("rev-parse", "HEAD")
	if _, err := evaluateDiff(repo, base, "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef", nil); err == nil {
		t.Fatal("expected error for missing commit SHA, got nil")
	}
}
