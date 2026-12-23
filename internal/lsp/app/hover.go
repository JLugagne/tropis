package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/JLugagne/tropis/internal/lsp/domain"
)

// Hover returns the Markdown tooltip for the tag kind or target at the
// position, or nil when the position is outside a verification tag.
// @implements(LSP-HOV-001#9e83a74d)
func (a *App) Hover(ctx context.Context, params domain.HoverParams) *domain.Hover {
	a.mu.Lock()
	defer a.mu.Unlock()
	doc := a.docs[params.TextDocument.URI]
	if doc == nil {
		return nil
	}
	pos := params.Position
	lineTags := doc.tagsOnLine(pos.Line)
	if len(lineTags) == 0 {
		return nil
	}
	lineText := doc.lineText(pos.Line)
	var mapper domain.LineMapper
	mapper.Reset(lineText)
	var lastKindSpan domain.Span
	var lastKindRange domain.Range
	haveKindRange := false
	for _, occ := range lineTags {
		kindRange := lastKindRange
		if !haveKindRange || occ.KindSpan != lastKindSpan {
			kindRange = mapper.Range(occ.Line, occ.KindSpan)
			lastKindSpan = occ.KindSpan
			lastKindRange = kindRange
			haveKindRange = true
		}
		if positionInRange(pos, kindRange) {
			group := sameKindOccurrences(lineTags, occ)
			value := kindTooltip(occ.Kind, group)
			rangeCopy := kindRange
			return &domain.Hover{
				Contents: domain.MarkupContent{Kind: "markdown", Value: value},
				Range:    &rangeCopy,
			}
		}
	}
	mapper.Reset(lineText)
	for _, occ := range lineTags {
		targetRange := mapper.Range(occ.Line, occ.TargetSpan)
		if !positionInRange(pos, targetRange) {
			continue
		}
		if occ.Malformed {
			rangeCopy := targetRange
			return &domain.Hover{
				Contents: domain.MarkupContent{Kind: "markdown", Value: malformedTooltip(occ)},
				Range:    &rangeCopy,
			}
		}
		root := a.resolveRootLocked(doc.path)
		ref, err := a.model.LoadAt(ctx, root)
		if err != nil {
			a.log("tropis lsp: hover read error: %v", err)
			return nil
		}
		rangeCopy := targetRange
		return &domain.Hover{
			Contents: domain.MarkupContent{Kind: "markdown", Value: targetTooltip(occ, ref)},
			Range:    &rangeCopy,
		}
	}
	return nil
}

func positionInRange(pos domain.Position, rng domain.Range) bool {
	if pos.Line != rng.Start.Line || rng.Start.Line != rng.End.Line {
		return false
	}
	if rng.Start.Character == rng.End.Character {
		return pos.Character == rng.Start.Character
	}
	return pos.Character >= rng.Start.Character && pos.Character < rng.End.Character
}

func sameKindOccurrences(all []domain.TagOccurrence, ref domain.TagOccurrence) []domain.TagOccurrence {
	var out []domain.TagOccurrence
	for _, occ := range all {
		if occ.KindSpan == ref.KindSpan && occ.Kind == ref.Kind {
			out = append(out, occ)
		}
	}
	return out
}

func kindTooltip(kind string, occurrences []domain.TagOccurrence) string {
	var b strings.Builder
	fmt.Fprintf(&b, "**Tag kind** `%s`\n\nTargets:\n", kind)
	for _, occ := range occurrences {
		display := targetID(occ)
		if occ.Malformed {
			fmt.Fprintf(&b, "- `%s` (malformed)\n", display)
			continue
		}
		fmt.Fprintf(&b, "- `%s`\n", display)
	}
	return b.String()
}

func malformedTooltip(occ domain.TagOccurrence) string {
	msg := occ.Message
	if msg == "" {
		msg = "target does not match DOCUMENT[.UNIT][#HASH] with an 8-character lowercase hexadecimal hash"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "**Tag** `%s` target `%s`\n\n", occ.Kind, occ.TargetText)
	fmt.Fprintf(&b, "**Malformed tag**: `%s`\n\n", occ.TargetText)
	fmt.Fprintf(&b, "Syntax error: %s\n\n", msg)
	b.WriteString("Expected form: `DOCUMENT[.UNIT][#HASH]`\n")
	return b.String()
}

func targetTooltip(occ domain.TagOccurrence, ref *domain.Referential) string {
	var b strings.Builder
	fmt.Fprintf(&b, "**Tag** `%s` `%s`\n\n", occ.Kind, targetID(occ))
	rule := ref.Rules[occ.Document]
	ingress := ref.Ingresses[occ.Document]
	if rule == nil && ingress == nil {
		fmt.Fprintf(&b, "Unknown target: `%s` does not exist in the referential.\n", targetID(occ))
		return b.String()
	}
	if rule != nil {
		writeRule(&b, rule)
		if rule.Status == "deprecated" {
			fmt.Fprintf(&b, "\nDeprecated rule: `%s` has status deprecated.\n", rule.ID)
		}
		if occ.Unit != "" {
			unit := rule.Units[occ.Unit]
			if unit == nil {
				fmt.Fprintf(&b, "\nUnknown unit: `%s.%s` does not exist in rule `%s`.\n", rule.ID, occ.Unit, rule.ID)
				return b.String()
			}
			writeUnit(&b, unit)
			b.WriteString("\n")
			b.WriteString(freshness(occ.Hash, ref.UnitHash(rule.ID, occ.Unit)))
			return b.String()
		}
		b.WriteString("\n")
		b.WriteString(freshness(occ.Hash, ref.RuleHash(rule.ID)))
		return b.String()
	}
	writeIngress(&b, ingress)
	if occ.Unit != "" {
		fmt.Fprintf(&b, "\nUnknown unit: `%s.%s` does not exist in ingress `%s`.\n", ingress.ID, occ.Unit, ingress.ID)
		return b.String()
	}
	b.WriteString("\n")
	b.WriteString(freshness(occ.Hash, ref.IngressHash(ingress.ID)))
	return b.String()
}

func writeRule(b *strings.Builder, rule *domain.Rule) {
	fmt.Fprintf(b, "**Rule** `%s`\n", rule.ID)
	fmt.Fprintf(b, "- Title: %s\n", rule.Title)
	fmt.Fprintf(b, "- Status: %s\n", rule.Status)
	fmt.Fprintf(b, "- Statement: %s\n", rule.Statement)
}

func writeIngress(b *strings.Builder, ingress *domain.Ingress) {
	fmt.Fprintf(b, "**Ingress** `%s`\n", ingress.ID)
	fmt.Fprintf(b, "- Kind: %s\n", ingress.Kind)
	fmt.Fprintf(b, "- Operation: %s\n", ingress.Operation)
	fmt.Fprintf(b, "- Actor: %s\n", ingress.Actor)
	fmt.Fprintf(b, "- Rules: %s\n", joinRuleIDs(ingress.Rules))
}

func writeUnit(b *strings.Builder, unit *domain.Unit) {
	switch unit.Kind {
	case "invariant":
		fmt.Fprintf(b, "\n**Unit** `%s` (invariant)\n", unit.ID)
		fmt.Fprintf(b, "- Text: %s\n", unit.Text)
	case "scenario":
		fmt.Fprintf(b, "\n**Unit** `%s` (scenario)\n", unit.ID)
		fmt.Fprintf(b, "- Given: %s\n", unit.Given)
		fmt.Fprintf(b, "- When: %s\n", unit.When)
		fmt.Fprintf(b, "- Then: %s\n", unit.Then)
	case "error":
		fmt.Fprintf(b, "\n**Unit** `%s` (error)\n", unit.ID)
		fmt.Fprintf(b, "- When: %s\n", unit.When)
		fmt.Fprintf(b, "- Response: %s\n", unit.Response)
	default:
		fmt.Fprintf(b, "\n**Unit** `%s`\n", unit.ID)
	}
}

func freshness(tagHash, currentHash string) string {
	switch tagHash {
	case "":
		return "Freshness: unpinned\n"
	case currentHash:
		return "Freshness: fresh\n"
	default:
		return fmt.Sprintf("Freshness: stale (tag hash `%s`, current hash `%s`)\n", tagHash, currentHash)
	}
}
