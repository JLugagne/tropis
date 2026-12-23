// Package tagadapter implements the LSP tag parser port on top of the
// traceability context's scanner comment-line syntax.
package tagadapter

import (
	"sort"
	"strings"

	"github.com/JLugagne/tropis/internal/lsp/domain"
	tracedomain "github.com/JLugagne/tropis/internal/traceability/domain"
)

// Parser extracts verification tags from document text.
type Parser struct{}

var _ domain.TagParser = (*Parser)(nil)

// New creates the tag parser adapter.
func New() *Parser { return &Parser{} }

// Parse scans text line by line with the scanner comment-line parser.
// @implements(LSP-TAG-001#ecedd0a5)
func (p *Parser) Parse(text string, kinds []string) []domain.TagOccurrence {
	if len(kinds) == 0 {
		return nil
	}
	lines := strings.Split(text, "\n")
	var out []domain.TagOccurrence
	for i, raw := range lines {
		line := strings.TrimSuffix(raw, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		matches, malformed := tracedomain.ParseCommentLineMatches(kinds, "", i+1, line)
		for _, m := range matches {
			out = append(out, domain.TagOccurrence{
				Kind:       m.Tag.Kind,
				Line:       i,
				KindSpan:   domain.Span{Start: clamp(m.KindStart, len(line)), End: clamp(m.KindEnd, len(line))},
				TargetText: slice(line, m.TargetStart, m.TargetEnd),
				Document:   m.Tag.Document,
				Unit:       m.Tag.Unit,
				Hash:       m.Tag.Hash,
				TargetSpan: domain.Span{Start: clamp(m.TargetStart, len(line)), End: clamp(m.TargetEnd, len(line))},
			})
		}
		for _, m := range malformed {
			target := cslice(line, m.TargetStart, m.TargetEnd)
			if target == "" {
				target = m.Element
			}
			out = append(out, domain.TagOccurrence{
				Kind:       m.Kind,
				Line:       i,
				KindSpan:   domain.Span{Start: clamp(m.KindStart, len(line)), End: clamp(m.KindEnd, len(line))},
				TargetText: target,
				TargetSpan: domain.Span{Start: clamp(m.TargetStart, len(line)), End: clamp(m.TargetEnd, len(line))},
				Malformed:  true,
				Message:    m.Message,
			})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Line != out[j].Line {
			return out[i].Line < out[j].Line
		}
		return out[i].TargetSpan.Start < out[j].TargetSpan.Start
	})
	return out
}

func clamp(v, max int) int {
	if v < 0 {
		return 0
	}
	if v > max {
		return max
	}
	return v
}

func slice(s string, start, end int) string {
	start = clamp(start, len(s))
	end = clamp(end, len(s))
	if start > end {
		return ""
	}
	return s[start:end]
}

func cslice(s string, start, end int) string {
	start = clamp(start, len(s))
	end = clamp(end, len(s))
	if start > end {
		return ""
	}
	return s[start:end]
}
