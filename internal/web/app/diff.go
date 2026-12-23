package app

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/JLugagne/tropis/internal/pkg/yamlutil"
	"github.com/JLugagne/tropis/internal/web/domain"
)

type ruleDiffDoc struct {
	Status        string `yaml:"status"`
	Rev           int    `yaml:"rev"`
	ValidatedHash string `yaml:"validated_hash"`
	Traceable     *bool  `yaml:"traceable"`
	Title         string `yaml:"title"`
	Statement     string `yaml:"statement"`
	Interaction   string `yaml:"interaction"`
	Terms         []string
	Invariants    []struct {
		ID     string   `yaml:"id"`
		Text   string   `yaml:"text"`
		Verify []string `yaml:"verify"`
	} `yaml:"invariants"`
	Scenarios []struct {
		ID     string   `yaml:"id"`
		Given  string   `yaml:"given"`
		When   string   `yaml:"when"`
		Then   string   `yaml:"then"`
		Verify []string `yaml:"verify"`
	} `yaml:"scenarios"`
	Errors []struct {
		ID       string   `yaml:"id"`
		When     string   `yaml:"when"`
		Response string   `yaml:"response"`
		Verify   []string `yaml:"verify"`
	} `yaml:"errors"`
	Links []struct {
		Type   string `yaml:"type"`
		Target string `yaml:"target"`
	} `yaml:"links"`
}

type decisionDiffDoc struct {
	Status        string `yaml:"status"`
	Rev           int    `yaml:"rev"`
	ValidatedHash string `yaml:"validated_hash"`
	Title         string `yaml:"title"`
	Context       string `yaml:"context"`
	Decision      string `yaml:"decision"`
	Consequences  string `yaml:"consequences"`
	Supersedes    string `yaml:"supersedes"`
	Alternatives  []struct {
		Option string `yaml:"option"`
		Reason string `yaml:"reason"`
	} `yaml:"alternatives"`
	Links []struct {
		Type   string `yaml:"type"`
		Target string `yaml:"target"`
	} `yaml:"links"`
}

func (a *App) computeRuleReviewDiff(ctx context.Context, cfg domain.Config, r domain.RuleView) *domain.ReviewDiff {
	if ruleFresh(r) || a.files == nil || cfg.Root == "" || r.Domain == "" || r.ID == "" {
		return nil
	}
	relPath := path.Join(cfg.Root, "domains", r.Domain, "rules", r.ID+".yaml")
	revs, err := a.files.ReadHistory(ctx, relPath, 20)
	if err != nil || len(revs) == 0 {
		return nil
	}

	var curRaw string
	if fc, err := a.files.Read(ctx, relPath, cfg.Root, cfg.Exclude); err == nil && fc != nil {
		curRaw = fc.Content
	}

	var baseRev *domain.FileRevision
	var baseDoc ruleDiffDoc
	for i := range revs {
		var parsed ruleDiffDoc
		if err := yamlutil.Unmarshal([]byte(revs[i].Content), &parsed); err != nil {
			continue
		}
		if parsed.Status == "validated" && parsed.ValidatedHash != "" {
			if a.isStaleRevision(ctx, relPath, revs[i].Content, parsed.ValidatedHash) {
				continue
			}
			baseRev = &revs[i]
			baseDoc = parsed
			break
		}
	}
	if baseRev == nil {
		if curRaw == "" || strings.TrimSpace(curRaw) == strings.TrimSpace(revs[0].Content) {
			return nil
		}
		var parsed ruleDiffDoc
		if err := yamlutil.Unmarshal([]byte(revs[0].Content), &parsed); err != nil {
			return nil
		}
		baseRev = &revs[0]
		baseDoc = parsed
	}

	diff := &domain.ReviewDiff{
		BaseCommit: baseRev.Commit,
		BaseAt:     baseRev.At,
		BaseStatus: baseDoc.Status,
		BaseRev:    baseDoc.Rev,
		BaseHash:   baseDoc.ValidatedHash,
		Fields:     map[string]domain.TextDiff{},
	}

	diffTextField(diff.Fields, "title", baseDoc.Title, r.Title)
	diffTextField(diff.Fields, "statement", baseDoc.Statement, r.Statement)
	diffTextField(diff.Fields, "interaction", baseDoc.Interaction, r.Interaction)
	if curRaw != "" {
		var curDoc ruleDiffDoc
		if err := yamlutil.Unmarshal([]byte(curRaw), &curDoc); err == nil {
			baseTr := true
			if baseDoc.Traceable != nil {
				baseTr = *baseDoc.Traceable
			}
			curTr := true
			if curDoc.Traceable != nil {
				curTr = *curDoc.Traceable
			}
			if baseTr != curTr {
				diffTextField(diff.Fields, "traceable", fmt.Sprintf("%t", baseTr), fmt.Sprintf("%t", curTr))
			}
		}
	}

	// Invariants
	type invItem struct {
		text   string
		verify string
	}
	baseInv := make(map[string]invItem, len(baseDoc.Invariants))
	for _, inv := range baseDoc.Invariants {
		baseInv[inv.ID] = invItem{inv.Text, strings.Join(inv.Verify, ",")}
	}
	curInv := make(map[string]bool, len(r.Invariants))
	for _, inv := range r.Invariants {
		curInv[inv.ID] = true
		old, existed := baseInv[inv.ID]
		if !existed {
			diff.Units = append(diff.Units, domain.UnitDiff{
				ID: inv.ID, Kind: "invariant", Status: "added", AfterText: inv.Text,
			})
		} else if normText(old.text) != normText(inv.Text) || old.verify != strings.Join(inv.Verify, ",") {
			diff.Units = append(diff.Units, domain.UnitDiff{
				ID: inv.ID, Kind: "invariant", Status: "modified", BeforeText: old.text, AfterText: inv.Text,
			})
		}
	}
	for _, inv := range baseDoc.Invariants {
		if !curInv[inv.ID] {
			diff.Units = append(diff.Units, domain.UnitDiff{
				ID: inv.ID, Kind: "invariant", Status: "removed", BeforeText: inv.Text,
			})
		}
	}

	// Scenarios
	type scen struct {
		given, when, then string
		verify            string
	}
	baseScen := make(map[string]scen, len(baseDoc.Scenarios))
	for _, sc := range baseDoc.Scenarios {
		baseScen[sc.ID] = scen{sc.Given, sc.When, sc.Then, strings.Join(sc.Verify, ",")}
	}
	curScen := make(map[string]bool, len(r.Scenarios))
	for _, sc := range r.Scenarios {
		curScen[sc.ID] = true
		old, existed := baseScen[sc.ID]
		if !existed {
			diff.Units = append(diff.Units, domain.UnitDiff{
				ID: sc.ID, Kind: "scenario", Status: "added",
				AfterGiven: sc.Given, AfterWhen: sc.When, AfterThen: sc.Then,
			})
		} else if normText(old.given) != normText(sc.Given) || normText(old.when) != normText(sc.When) || normText(old.then) != normText(sc.Then) || old.verify != strings.Join(sc.Verify, ",") {
			diff.Units = append(diff.Units, domain.UnitDiff{
				ID: sc.ID, Kind: "scenario", Status: "modified",
				BeforeGiven: old.given, AfterGiven: sc.Given,
				BeforeWhen: old.when, AfterWhen: sc.When,
				BeforeThen: old.then, AfterThen: sc.Then,
			})
		}
	}
	for _, sc := range baseDoc.Scenarios {
		if !curScen[sc.ID] {
			diff.Units = append(diff.Units, domain.UnitDiff{
				ID: sc.ID, Kind: "scenario", Status: "removed",
				BeforeGiven: sc.Given, BeforeWhen: sc.When, BeforeThen: sc.Then,
			})
		}
	}

	// Errors
	type errc struct {
		when, response string
		verify         string
	}
	baseErr := make(map[string]errc, len(baseDoc.Errors))
	for _, ec := range baseDoc.Errors {
		baseErr[ec.ID] = errc{ec.When, ec.Response, strings.Join(ec.Verify, ",")}
	}
	curErr := make(map[string]bool, len(r.Errors))
	for _, ec := range r.Errors {
		curErr[ec.ID] = true
		old, existed := baseErr[ec.ID]
		if !existed {
			diff.Units = append(diff.Units, domain.UnitDiff{
				ID: ec.ID, Kind: "error", Status: "added",
				AfterWhen: ec.When, AfterResponse: ec.Response,
			})
		} else if normText(old.when) != normText(ec.When) || normText(old.response) != normText(ec.Response) || old.verify != strings.Join(ec.Verify, ",") {
			diff.Units = append(diff.Units, domain.UnitDiff{
				ID: ec.ID, Kind: "error", Status: "modified",
				BeforeWhen: old.when, AfterWhen: ec.When,
				BeforeResponse: old.response, AfterResponse: ec.Response,
			})
		}
	}
	for _, ec := range baseDoc.Errors {
		if !curErr[ec.ID] {
			diff.Units = append(diff.Units, domain.UnitDiff{
				ID: ec.ID, Kind: "error", Status: "removed",
				BeforeWhen: ec.When, BeforeResponse: ec.Response,
			})
		}
	}

	// Terms
	curTermNames := make([]string, 0, len(r.Terms))
	for _, t := range r.Terms {
		curTermNames = append(curTermNames, t.Term)
	}
	diff.AddedTerms, diff.RemovedTerms = diffStringSets(baseDoc.Terms, curTermNames)

	// Links
	baseLinks := make([]domain.Link, 0, len(baseDoc.Links))
	for _, l := range baseDoc.Links {
		baseLinks = append(baseLinks, domain.Link{Type: l.Type, Target: l.Target})
	}
	diff.AddedLinks, diff.RemovedLinks = diffLinks(baseLinks, r.Links)

	if curRaw != "" {
		diff.UnifiedDiff = buildUnifiedDiff(baseRev.Content, curRaw)
	}

	if len(diff.Fields) == 0 && len(diff.Units) == 0 && len(diff.AddedTerms) == 0 && len(diff.RemovedTerms) == 0 &&
		len(diff.AddedLinks) == 0 && len(diff.RemovedLinks) == 0 && diff.UnifiedDiff == "" {
		return nil
	}
	if len(diff.Fields) == 0 {
		diff.Fields = nil
	}
	return diff
}

func (a *App) computeDecisionReviewDiff(ctx context.Context, d domain.Decision) *domain.ReviewDiff {
	if decisionFresh(d) || a.files == nil || a.model == nil || d.ID == "" {
		return nil
	}
	cfg, err := a.model.Config(ctx)
	if err != nil || cfg.Root == "" {
		return nil
	}
	relPath := path.Join(cfg.Root, "decisions", d.ID+".yaml")
	revs, err := a.files.ReadHistory(ctx, relPath, 20)
	if err != nil || len(revs) == 0 {
		return nil
	}

	var curRaw string
	if fc, err := a.files.Read(ctx, relPath, cfg.Root, cfg.Exclude); err == nil && fc != nil {
		curRaw = fc.Content
	}

	var baseRev *domain.FileRevision
	var baseDoc decisionDiffDoc
	for i := range revs {
		var parsed decisionDiffDoc
		if err := yamlutil.Unmarshal([]byte(revs[i].Content), &parsed); err != nil {
			continue
		}
		if parsed.Status == "accepted" && parsed.ValidatedHash != "" {
			if a.isStaleRevision(ctx, relPath, revs[i].Content, parsed.ValidatedHash) {
				continue
			}
			baseRev = &revs[i]
			baseDoc = parsed
			break
		}
	}
	if baseRev == nil {
		if curRaw == "" || strings.TrimSpace(curRaw) == strings.TrimSpace(revs[0].Content) {
			return nil
		}
		var parsed decisionDiffDoc
		if err := yamlutil.Unmarshal([]byte(revs[0].Content), &parsed); err != nil {
			return nil
		}
		baseRev = &revs[0]
		baseDoc = parsed
	}

	diff := &domain.ReviewDiff{
		BaseCommit: baseRev.Commit,
		BaseAt:     baseRev.At,
		BaseStatus: baseDoc.Status,
		BaseRev:    baseDoc.Rev,
		BaseHash:   baseDoc.ValidatedHash,
		Fields:     map[string]domain.TextDiff{},
	}

	diffTextField(diff.Fields, "title", baseDoc.Title, d.Title)
	diffTextField(diff.Fields, "context", baseDoc.Context, d.Context)
	diffTextField(diff.Fields, "decision", baseDoc.Decision, d.Decision)
	diffTextField(diff.Fields, "consequences", baseDoc.Consequences, d.Consequences)
	diffTextField(diff.Fields, "supersedes", baseDoc.Supersedes, d.Supersedes)
	var baseAlts, curAlts []string
	for _, alt := range baseDoc.Alternatives {
		baseAlts = append(baseAlts, alt.Option+" — "+alt.Reason)
	}
	for _, alt := range d.Alternatives {
		curAlts = append(curAlts, alt.Option+" — "+alt.Reason)
	}
	diffTextField(diff.Fields, "alternatives", strings.Join(baseAlts, "\n"), strings.Join(curAlts, "\n"))

	baseLinks := make([]domain.Link, 0, len(baseDoc.Links))
	for _, l := range baseDoc.Links {
		baseLinks = append(baseLinks, domain.Link{Type: l.Type, Target: l.Target})
	}
	diff.AddedLinks, diff.RemovedLinks = diffLinks(baseLinks, d.Links)

	if curRaw != "" {
		diff.UnifiedDiff = buildUnifiedDiff(baseRev.Content, curRaw)
	}

	if len(diff.Fields) == 0 && len(diff.AddedLinks) == 0 && len(diff.RemovedLinks) == 0 && diff.UnifiedDiff == "" {
		return nil
	}
	if len(diff.Fields) == 0 {
		diff.Fields = nil
	}
	return diff
}

func normText(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func diffTextField(out map[string]domain.TextDiff, name, before, after string) {
	nb, na := normText(before), normText(after)
	if nb == na {
		return
	}
	status := "modified"
	if nb == "" {
		status = "added"
	} else if na == "" {
		status = "removed"
	}
	out[name] = domain.TextDiff{Status: status, Before: before, After: after}
}

func diffStringSets(before, after []string) (added, removed []string) {
	bSet := make(map[string]bool, len(before))
	for _, s := range before {
		bSet[s] = true
	}
	aSet := make(map[string]bool, len(after))
	for _, s := range after {
		aSet[s] = true
		if !bSet[s] {
			added = append(added, s)
		}
	}
	for _, s := range before {
		if !aSet[s] {
			removed = append(removed, s)
		}
	}
	return added, removed
}

func diffLinks(before, after []domain.Link) (added, removed []domain.Link) {
	key := func(l domain.Link) string { return l.Type + ":" + l.Target }
	bSet := make(map[string]bool, len(before))
	for _, l := range before {
		bSet[key(l)] = true
	}
	aSet := make(map[string]bool, len(after))
	for _, l := range after {
		k := key(l)
		aSet[k] = true
		if !bSet[k] {
			added = append(added, l)
		}
	}
	for _, l := range before {
		if !aSet[key(l)] {
			removed = append(removed, l)
		}
	}
	return added, removed
}

type diffOp struct {
	kind byte // ' ', '-', '+'
	line string
}

func (a *App) isStaleRevision(ctx context.Context, relPath, content, recordedHash string) bool {
	if a.model == nil || recordedHash == "" {
		return false
	}
	hv, err := a.model.HashesOverride(ctx, relPath, []byte(content))
	if err != nil || hv == nil || hv.Hash == "" {
		return false
	}
	return hv.Hash != recordedHash
}

// buildUnifiedDiff produces a compact unified diff with 3 context lines.
func buildUnifiedDiff(before, after string) string {
	aLines := splitLines(before)
	bLines := splitLines(after)
	n, m := len(aLines), len(bLines)
	if n == m {
		same := true
		for i := range aLines {
			if aLines[i] != bLines[i] {
				same = false
				break
			}
		}
		if same {
			return ""
		}
	}

	// Trim common prefix and suffix before running DP to keep memory and CPU bounded.
	prefix := 0
	for prefix < n && prefix < m && aLines[prefix] == bLines[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < n-prefix && suffix < m-prefix && aLines[n-1-suffix] == bLines[m-1-suffix] {
		suffix++
	}

	aMid := aLines[prefix : n-suffix]
	bMid := bLines[prefix : m-suffix]
	midN, midM := len(aMid), len(bMid)

	var ops []diffOp
	for k := 0; k < prefix; k++ {
		ops = append(ops, diffOp{kind: ' ', line: aLines[k]})
	}

	const maxLCSCells = 250000
	if midN*midM <= maxLCSCells {
		dp := make([][]int, midN+1)
		for i := range dp {
			dp[i] = make([]int, midM+1)
		}
		for i := midN - 1; i >= 0; i-- {
			for j := midM - 1; j >= 0; j-- {
				if aMid[i] == bMid[j] {
					dp[i][j] = dp[i+1][j+1] + 1
				} else if dp[i+1][j] >= dp[i][j+1] {
					dp[i][j] = dp[i+1][j]
				} else {
					dp[i][j] = dp[i][j+1]
				}
			}
		}
		i, j := 0, 0
		for i < midN || j < midM {
			if i < midN && j < midM && aMid[i] == bMid[j] {
				ops = append(ops, diffOp{kind: ' ', line: aMid[i]})
				i++
				j++
			} else if i < midN && (j == midM || dp[i+1][j] >= dp[i][j+1]) {
				ops = append(ops, diffOp{kind: '-', line: aMid[i]})
				i++
			} else {
				ops = append(ops, diffOp{kind: '+', line: bMid[j]})
				j++
			}
		}
	} else {
		for _, line := range aMid {
			ops = append(ops, diffOp{kind: '-', line: line})
		}
		for _, line := range bMid {
			ops = append(ops, diffOp{kind: '+', line: line})
		}
	}

	for k := n - suffix; k < n; k++ {
		ops = append(ops, diffOp{kind: ' ', line: aLines[k]})
	}

	const ctxLines = 3
	keep := make([]bool, len(ops))
	hasChange := false
	for idx, op := range ops {
		if op.kind != ' ' {
			hasChange = true
			lo := idx - ctxLines
			if lo < 0 {
				lo = 0
			}
			hi := idx + ctxLines
			if hi >= len(ops) {
				hi = len(ops) - 1
			}
			for k := lo; k <= hi; k++ {
				keep[k] = true
			}
		}
	}
	if !hasChange {
		return ""
	}

	var b strings.Builder
	inHunk := false
	oldLine, newLine := 1, 1
	for idx, op := range ops {
		if keep[idx] {
			if !inHunk {
				fmt.Fprintf(&b, "@@ -%d +%d @@\n", oldLine, newLine)
				inHunk = true
			}
			b.WriteByte(op.kind)
			b.WriteString(op.line)
			b.WriteByte('\n')
		} else {
			inHunk = false
		}
		if op.kind != '+' {
			oldLine++
		}
		if op.kind != '-' {
			newLine++
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}
