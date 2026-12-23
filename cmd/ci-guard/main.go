// Command ci-guard inspects the Git diff between a pull request base and head
// commit using full YAML parsing so syntactic YAML variants cannot bypass the
// REV-VAL-001 human validation guard.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path"
	"reflect"
	"regexp"
	"strings"

	"github.com/JLugagne/tropis/internal/pkg/yamlutil"
)

type guardResult struct {
	NeedsOwner  bool     `json:"needs_owner"`
	Reasons     []string `json:"reasons"`
	SuspectAcks []string `json:"suspect_acks"`
}

func main() {
	var repoDir, baseSHA, headSHA, guardPathsRaw string
	flag.StringVar(&repoDir, "repo", ".", "path to git repository")
	flag.StringVar(&baseSHA, "base", "", "base commit SHA")
	flag.StringVar(&headSHA, "head", "", "head commit SHA")
	flag.StringVar(&guardPathsRaw, "guard-paths", "", "comma-separated extra files or directory prefixes (ending with /) to guard")
	flag.Parse()

	if strings.TrimSpace(baseSHA) == "" || strings.TrimSpace(headSHA) == "" {
		fmt.Fprintln(os.Stderr, "ci-guard: --base and --head are required")
		os.Exit(2)
	}

	res, err := evaluateDiff(repoDir, baseSHA, headSHA, splitCSV(guardPathsRaw))
	if err != nil {
		fmt.Fprintf(os.Stderr, "ci-guard: %v\n", err)
		os.Exit(1)
	}
	enc := json.NewEncoder(os.Stdout)
	if err := enc.Encode(res); err != nil {
		fmt.Fprintf(os.Stderr, "ci-guard: encode output: %v\n", err)
		os.Exit(1)
	}
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func evaluateDiff(repoDir, baseSHA, headSHA string, extraGuardPaths []string) (guardResult, error) {
	changed, err := gitChangedFiles(repoDir, baseSHA, headSHA)
	if err != nil {
		return guardResult{}, err
	}

	roots := collectTropisRoots(repoDir, baseSHA, headSHA)
	res := guardResult{
		Reasons:     []string{},
		SuspectAcks: []string{},
	}

	for _, rel := range changed {
		clean := normalizeRepoPath(rel)
		if isGuardedInfraPath(clean, roots, extraGuardPaths) {
			res.NeedsOwner = true
			res.Reasons = append(res.Reasons, "modified guardrail file "+clean)
			continue
		}
		if !isUnderAnyRoot(clean, roots) {
			baseRaw, baseExists, err := gitShowFile(repoDir, baseSHA, clean)
			if err != nil {
				return guardResult{}, err
			}
			headRaw, headExists, err := gitShowFile(repoDir, headSHA, clean)
			if err != nil {
				return guardResult{}, err
			}
			if baseExists && headExists && isHashOnlyAckChange(baseRaw, headRaw) {
				res.SuspectAcks = append(res.SuspectAcks, clean)
			}
			continue
		}
		if !isYAMLFile(clean) {
			continue
		}
		baseRaw, baseExists, err := gitShowFile(repoDir, baseSHA, clean)
		if err != nil {
			return guardResult{}, err
		}
		headRaw, headExists, err := gitShowFile(repoDir, headSHA, clean)
		if err != nil {
			return guardResult{}, err
		}

		var baseMap, headMap map[string]any
		if baseExists && len(bytes.TrimSpace(baseRaw)) > 0 {
			m, derr := yamlutil.DecodeMapping(baseRaw)
			if derr == nil {
				baseMap = m
			}
		}
		if headExists && len(bytes.TrimSpace(headRaw)) > 0 {
			m, derr := yamlutil.DecodeMapping(headRaw)
			if derr != nil {
				// Fail closed on unparseable YAML under the tropis root.
				res.NeedsOwner = true
				res.Reasons = append(res.Reasons, "unparseable YAML in "+clean)
				continue
			}
			headMap = m
		}

		if fieldChanged(baseMap, headMap, "validated_hash") {
			res.NeedsOwner = true
			res.Reasons = append(res.Reasons, "validated_hash changed in "+clean)
		}
		if fieldChanged(baseMap, headMap, "glossary_hash") {
			res.NeedsOwner = true
			res.Reasons = append(res.Reasons, "glossary_hash changed in "+clean)
		}
		baseStatus := stringField(baseMap, "status")
		headStatus := stringField(headMap, "status")
		if isProtectedStatus(headStatus) && headStatus != baseStatus {
			res.NeedsOwner = true
			res.Reasons = append(res.Reasons, "status set to "+headStatus+" in "+clean)
		}
	}

	return res, nil
}

func gitChangedFiles(repoDir, baseSHA, headSHA string) ([]string, error) {
	cmd := exec.CommandContext(context.Background(), "git", "-C", repoDir, "diff", "--name-only", "-z", baseSHA, headSHA, "--") //nolint:gosec // fixed git flags
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git diff --name-only %s %s: %w (%s)", baseSHA, headSHA, err, strings.TrimSpace(stderr.String()))
	}
	var files []string
	for _, entry := range strings.Split(stdout.String(), "\x00") {
		if entry != "" {
			files = append(files, entry)
		}
	}
	return files, nil
}

func gitShowFile(repoDir, rev, rel string) ([]byte, bool, error) {
	// Verify object exists at rev via cat-file -e before reading.
	check := exec.CommandContext(context.Background(), "git", "-C", repoDir, "cat-file", "-e", rev+":"+rel) //nolint:gosec // fixed git flags
	if err := check.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, false, nil
		}
		return nil, false, err
	}
	cmd := exec.CommandContext(context.Background(), "git", "-C", repoDir, "show", rev+":"+rel) //nolint:gosec // fixed git flags
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, false, fmt.Errorf("git show %s:%s: %w (%s)", rev, rel, err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), true, nil
}

func collectTropisRoots(repoDir, baseSHA, headSHA string) []string {
	seen := map[string]bool{}
	var roots []string
	add := func(r string) {
		r = strings.Trim(path.Clean(strings.ReplaceAll(strings.TrimSpace(r), "\\", "/")), "/")
		if r == "" || r == "." {
			r = "docs/specs"
		}
		if !seen[r] {
			seen[r] = true
			roots = append(roots, r)
		}
	}
	for _, sha := range []string{baseSHA, headSHA} {
		raw, ok, err := gitShowFile(repoDir, sha, ".tropis.yaml")
		if err == nil && ok {
			if m, derr := yamlutil.DecodeMapping(raw); derr == nil {
				if r, ok := m["root"].(string); ok && strings.TrimSpace(r) != "" {
					add(r)
					continue
				}
			}
		}
		add("docs/specs")
	}
	return roots
}

func isGuardedInfraPath(clean string, roots, extra []string) bool {
	clean = normalizeRepoPath(clean)
	if clean == "" || clean == "." {
		return false
	}

	switch clean {
	case ".tropis.yaml",
		".claude/settings.json":
		return true
	}

	if strings.HasPrefix(clean, ".github/") {
		return true
	}

	for _, root := range roots {
		root = normalizeRepoPath(root)
		if root != "" && root != "." && strings.HasPrefix(clean, root+"/schema/") {
			return true
		}
	}

	for _, raw := range extra {
		trimmed := strings.ReplaceAll(strings.TrimSpace(raw), "\\", "/")
		if trimmed == "" {
			continue
		}
		isPrefix := strings.HasSuffix(trimmed, "/")
		norm := normalizeRepoPath(trimmed)
		if norm == "" || norm == "." {
			continue
		}
		if isPrefix {
			if strings.HasPrefix(clean, norm+"/") {
				return true
			}
		} else if clean == norm {
			return true
		}
	}
	return false
}

var (
	ackCommentPrefixes = []string{"//", "#", "--", "/*", "*", ";"}
	ackTagCallRe       = regexp.MustCompile(`@[a-z][a-z0-9_-]*\([^)]*\)`)
	ackHashRe          = regexp.MustCompile(`#[0-9a-f]{8}\b`)
)

func isCommentLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	for _, p := range ackCommentPrefixes {
		if strings.HasPrefix(trimmed, p) {
			return true
		}
	}
	return false
}

func maskTagHashes(line string) (string, bool) {
	found := false
	masked := ackTagCallRe.ReplaceAllStringFunc(line, func(call string) string {
		if ackHashRe.MatchString(call) {
			found = true
			return ackHashRe.ReplaceAllString(call, "#00000000")
		}
		return call
	})
	return masked, found
}

// isHashOnlyAckChange reports whether every changed line between baseRaw and
// headRaw is a comment line that only rewrites verification tag hashes.
func isHashOnlyAckChange(baseRaw, headRaw []byte) bool {
	baseLines := strings.Split(strings.ReplaceAll(string(baseRaw), "\r\n", "\n"), "\n")
	headLines := strings.Split(strings.ReplaceAll(string(headRaw), "\r\n", "\n"), "\n")
	if len(baseLines) != len(headLines) {
		return false
	}
	changed := 0
	for i := range baseLines {
		if baseLines[i] == headLines[i] {
			continue
		}
		changed++
		if !isCommentLine(baseLines[i]) || !isCommentLine(headLines[i]) {
			return false
		}
		baseMasked, baseHasHash := maskTagHashes(baseLines[i])
		headMasked, headHasHash := maskTagHashes(headLines[i])
		if !baseHasHash || !headHasHash || baseMasked != headMasked {
			return false
		}
	}
	return changed > 0
}

func normalizeRepoPath(p string) string {
	p = strings.ReplaceAll(strings.TrimSpace(p), "\\", "/")
	p = path.Clean(p)
	p = strings.TrimPrefix(p, "./")
	p = strings.TrimLeft(p, "/")
	return p
}

func isUnderAnyRoot(clean string, roots []string) bool {
	clean = normalizeRepoPath(clean)
	for _, root := range roots {
		root = normalizeRepoPath(root)
		if root != "" && root != "." && strings.HasPrefix(clean, root+"/") {
			return true
		}
	}
	return false
}

func isYAMLFile(clean string) bool {
	lower := strings.ToLower(clean)
	return strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml")
}

func fieldChanged(baseMap, headMap map[string]any, key string) bool {
	bv, bok := baseMap[key]
	hv, hok := headMap[key]
	if bok != hok {
		return true
	}
	if !bok {
		return false
	}
	return !reflect.DeepEqual(bv, hv)
}

func stringField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	s, _ := m[key].(string)
	return strings.TrimSpace(s)
}

func isProtectedStatus(status string) bool {
	return status == "validated" || status == "accepted"
}
