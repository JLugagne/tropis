package app

import (
	"context"
	"slices"
	"strings"

	"github.com/JLugagne/tropis/internal/traceability/domain"
	"github.com/JLugagne/tropis/internal/traceability/domain/modelport"
)

// Ack rewrites stale tag hashes for target in file. It preserves every other
// character of the file and writes the file only when a hash changes.
func (a *App) Ack(ctx context.Context, target, file string) (*domain.AckResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	snap, err := a.model.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	docID, unitSuffix, hasUnit := splitAckTarget(target)
	rule, ingress, err := resolveAckTarget(snap, docID, unitSuffix, hasUnit)
	if err != nil {
		return nil, err
	}
	data, err := a.files.Read(ctx, file)
	if err != nil {
		return nil, err
	}

	kinds := snap.Config.Tags
	lines := strings.Split(string(data), "\n")
	rewritten := make([]domain.RewrittenTag, 0)
	changed := false

	type replacement struct {
		start   int
		end     int
		newHash string
	}

	for i := range lines {
		line := lines[i]
		cr := ""
		parseLine := line
		if strings.HasSuffix(parseLine, "\r") {
			parseLine = parseLine[:len(parseLine)-1]
			cr = "\r"
		}
		matches, _ := domain.ParseCommentLineMatches(kinds, file, i+1, parseLine)
		var reps []replacement
		for _, m := range matches {
			t := m.Tag
			if t.Document != docID {
				continue
			}
			if hasUnit && t.Unit != unitSuffix {
				continue
			}
			current, ok := currentHashFor(rule, ingress, t.Unit)
			if !ok {
				continue
			}
			if t.Hash == "" || t.Hash == current {
				continue
			}
			if m.HashStart < 0 || m.HashEnd-m.HashStart != 8 {
				continue
			}
			reps = append(reps, replacement{start: m.HashStart, end: m.HashEnd, newHash: current})
			rewritten = append(rewritten, domain.RewrittenTag{
				Line:    i + 1,
				Kind:    t.Kind,
				Target:  tagTarget(t.Document, t.Unit),
				OldHash: t.Hash,
				NewHash: current,
			})
		}
		if len(reps) == 0 {
			continue
		}
		buf := []byte(parseLine)
		for _, rep := range slices.Backward(reps) {
			copy(buf[rep.start:rep.end], []byte(rep.newHash))
		}
		lines[i] = string(buf) + cr
		changed = true
	}

	result := &domain.AckResult{
		Target:     target,
		File:       file,
		Rewritten:  rewritten,
		AllCurrent: len(rewritten) == 0,
	}
	if changed {
		newData := []byte(strings.Join(lines, "\n"))
		if err := a.files.Write(ctx, file, newData); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func splitAckTarget(target string) (doc, unit string, hasUnit bool) {
	if before, after, ok := strings.Cut(target, "."); ok {
		return before, after, true
	}
	return target, "", false
}

func resolveAckTarget(snap *modelport.Snapshot, docID, unit string, hasUnit bool) (*modelport.RuleView, *modelport.IngressView, error) {
	var rule *modelport.RuleView
	var ingress *modelport.IngressView
	for i := range snap.Rules {
		if snap.Rules[i].ID == docID {
			rule = &snap.Rules[i]
			break
		}
	}
	if rule == nil {
		for i := range snap.Ingresses {
			if snap.Ingresses[i].ID == docID {
				ingress = &snap.Ingresses[i]
				break
			}
		}
	}
	if rule == nil && ingress == nil {
		return nil, nil, domain.ErrUnknownTarget
	}
	if hasUnit {
		if rule == nil || findUnit(rule, unit) == nil {
			return nil, nil, domain.ErrUnknownTarget
		}
	}
	return rule, ingress, nil
}

func findUnit(rule *modelport.RuleView, suffix string) *modelport.UnitView {
	if rule == nil {
		return nil
	}
	for i := range rule.Units {
		u := &rule.Units[i]
		if u.Suffix == suffix {
			return u
		}
		if u.Suffix == "" && unitSuffixOf(u.ID) == suffix {
			return u
		}
	}
	return nil
}

func unitSuffixOf(id string) string {
	if i := strings.LastIndex(id, "."); i >= 0 {
		return id[i+1:]
	}
	return id
}

func currentHashFor(rule *modelport.RuleView, ingress *modelport.IngressView, unit string) (string, bool) {
	if unit == "" {
		if rule != nil {
			return rule.Hash, true
		}
		if ingress != nil {
			return ingress.Hash, true
		}
		return "", false
	}
	if rule == nil {
		return "", false
	}
	u := findUnit(rule, unit)
	if u == nil {
		return "", false
	}
	return u.Hash, true
}
