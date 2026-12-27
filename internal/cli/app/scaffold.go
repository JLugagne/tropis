package app

import (
	"context"
	"path"
	"path/filepath"
	"sort"

	"github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/pkg/atomicfile"
)

const defaultConfigYAML = `root: docs/specs
tags:
  - implements
  - test
  - integration
  - e2e
  - contract
defaults:
  verify:
    - test
    - integration
  verify_mode: any
  rule_implementation: true
scan:
  exclude:
    - .git
    - node_modules
    - vendor
    - dist
    - build
    - public
    - _site
    - docs/specs
`

// Init scaffolds a new specification repository in in.Dir. It skips each path
// that exists and reports what it created and what it skipped.
func (a *App) Init(ctx context.Context, in domain.InitInput) (*domain.InitReport, error) {
	dir := in.Dir
	if dir == "" {
		dir = "."
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	exists, err := a.fs.Exists(abs)
	if err != nil {
		return nil, err
	}
	if exists {
		isFile, err := a.fs.IsFile(abs)
		if err != nil {
			return nil, err
		}
		if isFile {
			return nil, domain.Wrap(domain.ErrUsage, "INIT_TARGET_FILE", "init target is a file, not a directory")
		}
	} else if err := a.fs.EnsureDir(abs); err != nil {
		return nil, err
	}
	abs, err = atomicfile.ResolveRoot(abs)
	if err != nil {
		return nil, err
	}

	report := &domain.InitReport{Root: abs}
	type entry struct {
		rel  string
		data []byte
		dir  bool
	}
	var entries []entry
	entries = append(entries, entry{rel: ".tropis.yaml", data: []byte(defaultConfigYAML)})
	for _, d := range []string{
		"docs/specs",
		"docs/specs/schema",
		"docs/specs/domains",
		"docs/specs/decisions",
		"docs/specs/inbox",
		"docs/specs/comments",
	} {
		entries = append(entries, entry{rel: d, dir: true})
	}
	names := make([]string, 0, len(a.assets.Schemas))
	for name := range a.assets.Schemas {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		entries = append(entries, entry{rel: path.Join("docs/specs/schema", name), data: a.assets.Schemas[name]})
	}
	if len(a.assets.Skill) > 0 {
		entries = append(entries,
			entry{rel: ".claude/skills/tropis/SKILL.md", data: a.assets.Skill},
			entry{rel: ".agents/skills/tropis/SKILL.md", data: a.assets.Skill},
		)
	}

	for _, e := range entries {
		target, err := atomicfile.ResolveWithin(abs, e.rel)
		if err != nil {
			return report, domain.Wrap(domain.ErrUsage, "PATH_OUTSIDE_REPO", "init path must stay inside the target directory")
		}
		if e.dir {
			if exists, err := a.fs.Exists(target); err != nil {
				return report, err
			} else if exists {
				report.Skipped = append(report.Skipped, e.rel+"/")
				continue
			}
			if err := a.fs.EnsureDir(target); err != nil {
				return report, err
			}
			report.Created = append(report.Created, e.rel+"/")
			continue
		}
		written, err := a.fs.WriteFileIfAbsent(target, e.data)
		if err != nil {
			return report, err
		}
		if written {
			report.Created = append(report.Created, e.rel)
		} else {
			report.Skipped = append(report.Skipped, e.rel)
		}
	}
	return report, nil
}

// SkillText returns the embedded agent skill unchanged.
func (a *App) SkillText(_ context.Context) string {
	return string(a.assets.Skill)
}

// InstallSkill writes the embedded agent skill under the target directory
// confined to the repository root. By default it writes both .claude/skills
// and .agents/skills.
func (a *App) InstallSkill(_ context.Context, in domain.InstallSkillInput) (*domain.SkillReport, error) {
	rootReal, err := atomicfile.ResolveRoot(a.repoRoot)
	if err != nil {
		return nil, err
	}
	var baseDirs []string
	if in.Path == "" {
		for _, baseRel := range []string{".claude/skills", ".agents/skills"} {
			base, err := atomicfile.ResolveWithin(rootReal, baseRel)
			if err != nil {
				return nil, domain.Wrap(domain.ErrUsage, "PATH_OUTSIDE_REPO", "skill install path must stay inside the repository root")
			}
			baseDirs = append(baseDirs, base)
		}
	} else if filepath.IsAbs(in.Path) {
		resolved, rerr := atomicfile.ResolveRoot(in.Path)
		if rerr != nil || !atomicfile.Within(rootReal, resolved) {
			return nil, domain.Wrap(domain.ErrUsage, "PATH_OUTSIDE_REPO", "skill install path must stay inside the repository root")
		}
		baseDirs = []string{resolved}
	} else {
		base, err := atomicfile.ResolveWithin(rootReal, in.Path)
		if err != nil {
			return nil, domain.Wrap(domain.ErrUsage, "PATH_OUTSIDE_REPO", "skill install path must stay inside the repository root")
		}
		baseDirs = []string{base}
	}

	dests := make([]string, 0, len(baseDirs))
	for _, base := range baseDirs {
		relDest, err := filepath.Rel(rootReal, filepath.Join(base, "tropis", "SKILL.md"))
		if err != nil {
			return nil, domain.Wrap(domain.ErrUsage, "PATH_OUTSIDE_REPO", "skill install path must stay inside the repository root")
		}
		dest, err := atomicfile.ResolveWithin(rootReal, filepath.ToSlash(relDest))
		if err != nil {
			return nil, domain.Wrap(domain.ErrUsage, "PATH_OUTSIDE_REPO", "skill install path must stay inside the repository root")
		}
		dests = append(dests, dest)
	}

	report := &domain.SkillReport{Path: dests[0], Paths: dests}
	for _, dest := range dests {
		exists, err := a.fs.Exists(dest)
		if err != nil {
			return nil, err
		}
		if exists && !in.Force {
			report.Skipped = true
			continue
		}
		if err := a.fs.EnsureDir(filepath.Dir(dest)); err != nil {
			return nil, err
		}
		if err := a.fs.WriteFile(dest, a.assets.Skill); err != nil {
			return nil, err
		}
		report.Written = true
	}
	return report, nil
}
