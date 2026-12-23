package app_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/JLugagne/tropis/internal/cli/app"
	"github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/scaffoldfs/scaffoldfstest"
)

func newFakeFS() (*scaffoldfstest.MockFileSystem, map[string][]byte, map[string]bool) {
	files := map[string][]byte{}
	dirs := map[string]bool{}
	fs := &scaffoldfstest.MockFileSystem{}
	fs.IsFileFn = func(path string) (bool, error) {
		_, ok := files[path]
		return ok, nil
	}
	fs.ExistsFn = func(path string) (bool, error) {
		if dirs[path] {
			return true, nil
		}
		_, ok := files[path]
		return ok, nil
	}
	fs.EnsureDirFn = func(path string) error {
		dirs[path] = true
		return nil
	}
	fs.WriteFileIfAbsentFn = func(path string, data []byte) (bool, error) {
		if _, ok := files[path]; ok {
			return false, nil
		}
		files[path] = append([]byte(nil), data...)
		return true, nil
	}
	fs.WriteFileFn = func(path string, data []byte) error {
		files[path] = append([]byte(nil), data...)
		return nil
	}
	return fs, files, dirs
}

func newApp(fs *scaffoldfstest.MockFileSystem, root string) *app.App {
	return app.New(app.Deps{
		FS:       fs,
		RepoRoot: root,
		Assets: app.Assets{
			Skill:   []byte("# Skill\n"),
			Schemas: map[string][]byte{"rule.json": []byte("{}\n")},
		},
	})
}

// @test(CLI-INIT-001.S1#5000e823, CLI-INIT-001.S3#5c83bc2d)
func TestInitCreatesLayoutAndIsIdempotent(t *testing.T) {
	fs, files, dirs := newFakeFS()
	root := t.TempDir()
	a := newApp(fs, root)
	ctx := context.Background()

	rep, err := a.Init(ctx, domain.InitInput{Dir: root})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	if len(rep.Created) == 0 {
		t.Fatal("expected created paths")
	}
	if len(files[filepath.Join(root, ".tropis.yaml")]) == 0 {
		t.Fatal("expected .tropis.yaml to be written")
	}
	if _, ok := files[filepath.Join(root, "docs/specs/schema/rule.json")]; !ok {
		t.Fatal("expected rule schema to be written")
	}
	if _, ok := files[filepath.Join(root, ".claude/skills/tropis/SKILL.md")]; !ok {
		t.Fatal("expected skill to be written")
	}
	if !dirs[filepath.Join(root, "docs/specs/inbox")] {
		t.Fatal("expected inbox directory")
	}

	second, err := a.Init(ctx, domain.InitInput{Dir: root})
	if err != nil {
		t.Fatalf("second Init: %v", err)
	}
	if len(second.Created) != 0 {
		t.Fatalf("second init created paths: %v", second.Created)
	}
	if len(second.Skipped) == 0 {
		t.Fatal("second init did not report skipped paths")
	}
}

func TestInitRefusesFileTarget(t *testing.T) {
	fs, files, _ := newFakeFS()
	root := t.TempDir()
	target := filepath.Join(root, "file")
	files[target] = []byte("x")
	a := newApp(fs, root)
	if _, err := a.Init(context.Background(), domain.InitInput{Dir: target}); err == nil {
		t.Fatal("expected error for file target")
	}
}

// @test(CLI-SKILL-001.S3#36620fd6)
func TestInstallSkillSkipsExistingUnlessForced(t *testing.T) {
	fs, files, _ := newFakeFS()
	root := t.TempDir()
	dest := filepath.Join(root, ".claude", "skills", "tropis", "SKILL.md")
	files[dest] = []byte("custom")
	a := newApp(fs, root)
	ctx := context.Background()

	rep, err := a.InstallSkill(ctx, domain.InstallSkillInput{})
	if err != nil {
		t.Fatalf("InstallSkill: %v", err)
	}
	if !rep.Skipped || rep.Written {
		t.Fatalf("expected skipped report, got %+v", rep)
	}
	if string(files[dest]) != "custom" {
		t.Fatal("existing skill changed without force")
	}

	rep, err = a.InstallSkill(ctx, domain.InstallSkillInput{Force: true})
	if err != nil {
		t.Fatalf("InstallSkill force: %v", err)
	}
	if !rep.Written {
		t.Fatalf("expected written report, got %+v", rep)
	}
	if string(files[dest]) != "# Skill\n" {
		t.Fatalf("skill not overwritten: %q", files[dest])
	}
}

// @test(CLI-SKILL-001.S4#8e1c7f53)
func TestInstallSkillCustomPath(t *testing.T) {
	fs, files, _ := newFakeFS()
	root := t.TempDir()
	a := newApp(fs, root)
	rep, err := a.InstallSkill(context.Background(), domain.InstallSkillInput{Path: "custom/skills"})
	if err != nil {
		t.Fatalf("InstallSkill: %v", err)
	}
	want := filepath.Join(root, "custom", "skills", "tropis", "SKILL.md")
	if rep.Path != want {
		t.Fatalf("path = %q, want %q", rep.Path, want)
	}
	if _, ok := files[want]; !ok {
		t.Fatal("custom skill path not written")
	}
}

func TestInstallSkillRejectsPathOutsideRepoRoot(t *testing.T) {
	fs, files, _ := newFakeFS()
	root := t.TempDir()
	outside := t.TempDir()
	a := newApp(fs, root)

	for _, badPath := range []string{"../../tmp/pwn", "../escape", outside} {
		if _, err := a.InstallSkill(context.Background(), domain.InstallSkillInput{Path: badPath}); err == nil {
			t.Errorf("InstallSkill(%q) succeeded, want confinement error", badPath)
		}
	}
	if len(files) != 0 {
		t.Fatalf("escaped InstallSkill wrote files: %v", files)
	}
}
