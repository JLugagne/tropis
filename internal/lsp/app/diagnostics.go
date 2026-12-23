package app

import (
	"fmt"
	"strings"

	"github.com/JLugagne/tropis/internal/lsp/domain"
)

func targetID(occ domain.TagOccurrence) string {
	if occ.Document == "" {
		return occ.TargetText
	}
	if occ.Unit != "" {
		return occ.Document + "." + occ.Unit
	}
	return occ.Document
}

// @implements(LSP-DIAG-001#98b60eac)
func buildDiagnostics(doc *openDocument, ref *domain.Referential) []domain.Diagnostic {
	diags := make([]domain.Diagnostic, 0)
	var mapper domain.LineMapper
	mappedLine := -1
	rangeFor := func(occ domain.TagOccurrence) domain.Range {
		if occ.Line != mappedLine {
			mappedLine = occ.Line
			mapper.Reset(doc.lineText(occ.Line))
		}
		return mapper.Range(occ.Line, occ.TargetSpan)
	}
	for _, occ := range doc.tags {
		if occ.Malformed {
			msg := occ.Message
			if msg == "" {
				msg = "target does not match DOCUMENT[.UNIT][#HASH] with an 8-character lowercase hexadecimal hash"
			}
			diags = append(diags, domain.Diagnostic{
				Range:    rangeFor(occ),
				Severity: domain.SeverityError,
				Code:     "malformed",
				Source:   "tropis",
				Message:  fmt.Sprintf("malformed tag `%s`: syntax error: %s", occ.TargetText, msg),
			})
			continue
		}
		rule := ref.Rules[occ.Document]
		ingress := ref.Ingresses[occ.Document]
		if rule == nil && ingress == nil {
			diags = append(diags, domain.Diagnostic{
				Range:    rangeFor(occ),
				Severity: domain.SeverityError,
				Code:     "orphan",
				Source:   "tropis",
				Message:  fmt.Sprintf("unknown target: unknown document %s", targetID(occ)),
			})
			continue
		}
		if rule != nil && rule.Status == "deprecated" {
			diags = append(diags, domain.Diagnostic{
				Range:    rangeFor(occ),
				Severity: domain.SeverityError,
				Code:     "deprecated",
				Source:   "tropis",
				Message:  fmt.Sprintf("deprecated rule: tag targets deprecated rule %s", occ.Document),
			})
			continue
		}
		var current string
		if rule != nil {
			if occ.Unit != "" {
				unit := rule.Units[occ.Unit]
				if unit == nil {
					diags = append(diags, unknownUnitDiagnostic(occ, rangeFor(occ)))
					continue
				}
				current = ref.UnitHash(occ.Document, occ.Unit)
			} else {
				current = ref.RuleHash(occ.Document)
			}
		} else {
			if occ.Unit != "" {
				diags = append(diags, unknownUnitDiagnostic(occ, rangeFor(occ)))
				continue
			}
			current = ref.IngressHash(occ.Document)
		}
		switch {
		case occ.Hash == "":
			diags = append(diags, domain.Diagnostic{
				Range:    rangeFor(occ),
				Severity: domain.SeverityHint,
				Code:     "unpinned",
				Source:   "tropis",
				Message:  fmt.Sprintf("unpinned tag for %s: add a tag hash", targetID(occ)),
			})
		case occ.Hash != current:
			diags = append(diags, domain.Diagnostic{
				Range:    rangeFor(occ),
				Severity: domain.SeverityWarning,
				Code:     "stale",
				Source:   "tropis",
				Message:  fmt.Sprintf("stale tag for %s: tag hash %s differs from current hash %s", targetID(occ), occ.Hash, current),
			})
		}
	}
	return diags
}

func unknownUnitDiagnostic(occ domain.TagOccurrence, rng domain.Range) domain.Diagnostic {
	return domain.Diagnostic{
		Range:    rng,
		Severity: domain.SeverityError,
		Code:     "orphan",
		Source:   "tropis",
		Message:  fmt.Sprintf("unknown target: unknown unit %s.%s", occ.Document, occ.Unit),
	}
}

func joinRuleIDs(rules []string) string {
	if len(rules) == 0 {
		return "none"
	}
	return strings.Join(rules, ", ")
}
