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

			res, err := evaluateDiff(repo, base, head)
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

	res, err := evaluateDiff(repo, base, head)
	if err != nil {
		t.Fatalf("evaluateDiff: %v", err)
	}
	if res.NeedsOwner {
		t.Fatalf("expected NeedsOwner=false for draft/reopen edits, got true: %v", res.Reasons)
	}
}

func TestEvaluateDiffGuardsConfigWorkflowsSchemasAndGuardTool(t *testing.T) {
	files := []struct {
		path    string
		content string
	}{
		{".tropis.yaml", "root: alt/specs\n"},
		{".github/CODEOWNERS", "* @someone\n"},
		{".github/workflows/other.yml", "name: Other\n"},
		{".claude/settings.json", "{}\n"},
		{"docs/specs/schema/rule.json", "{}\n"},
		{"cmd/ci-guard/main.go", "package main\n"},
	}

	for _, f := range files {
		t.Run(f.path, func(t *testing.T) {
			repo, runGit := initTestRepo(t)
			base := runGit("rev-parse", "HEAD")

			writeRepoFile(t, repo, f.path, f.content)
			runGit("add", ".")
			runGit("commit", "-q", "-m", "modify "+f.path)
			head := runGit("rev-parse", "HEAD")

			res, err := evaluateDiff(repo, base, head)
			if err != nil {
				t.Fatalf("evaluateDiff: %v", err)
			}
			if !res.NeedsOwner {
				t.Fatalf("expected NeedsOwner=true when %s changes", f.path)
			}
		})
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

	res, err := evaluateDiff(repo, base, head)
	if err != nil {
		t.Fatalf("evaluateDiff: %v", err)
	}
	if !res.NeedsOwner {
		t.Fatalf("expected NeedsOwner=true in custom tropis root")
	}
}

func TestEvaluateDiffFailsOnInvalidCommitRef(t *testing.T) {
	repo, runGit := initTestRepo(t)
	base := runGit("rev-parse", "HEAD")
	if _, err := evaluateDiff(repo, base, "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"); err == nil {
		t.Fatal("expected error for missing commit SHA, got nil")
	}
}
