package domain

import (
	"path/filepath"
	"strings"
)

var builtinSkipDirs = map[string]bool{
	".git":         true,
	".hg":          true,
	".svn":         true,
	"node_modules": true,
	"vendor":       true,
}

// IsExcluded reports whether relPath is excluded by the scanner rules: the
// tropis root, version control metadata, dependencies or scan.exclude.
func IsExcluded(relPath, tropisRoot string, excludes []string) bool {
	rel := normalizeRel(relPath)
	if tropis := normalizeRel(tropisRoot); tropis != "" && pathWithin(rel, tropis) {
		return true
	}
	if hasBuiltinSkipSegment(rel) {
		return true
	}
	excluded := normalizeExcludes(excludes)
	return matchesExcludes(rel, excluded)
}

func normalizeRel(p string) string {
	p = strings.TrimSpace(filepath.ToSlash(p))
	p = strings.TrimPrefix(p, "./")
	p = strings.TrimSuffix(p, "/")
	return p
}

func normalizeExcludes(entries []string) []string {
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		entry = normalizeRel(entry)
		if entry != "" {
			out = append(out, entry)
		}
	}
	return out
}

func pathWithin(rel, entry string) bool {
	return rel == entry || strings.HasPrefix(rel, entry+"/")
}

func matchesExcludes(rel string, excludes []string) bool {
	for _, entry := range excludes {
		if pathWithin(rel, entry) {
			return true
		}
		for _, seg := range strings.Split(rel, "/") {
			if seg == entry {
				return true
			}
		}
	}
	return false
}

func hasBuiltinSkipSegment(rel string) bool {
	for _, seg := range strings.Split(rel, "/") {
		if builtinSkipDirs[seg] {
			return true
		}
	}
	return false
}
