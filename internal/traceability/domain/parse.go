package domain

import (
	"regexp"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

const targetPattern = `^([A-Z]{3}-[A-Z]{2,}-[0-9]{3})(?:\.([A-Z][0-9]+))?(?:#([0-9a-f]{8}))?$`

var (
	targetRe = regexp.MustCompile(targetPattern)

	commentPrefixes = []string{"//", "#", "--", "/*", "*", ";"}

	tagRegexCache sync.Map
)

// TagMatch is a parsed tag and the byte offsets of its kind, target and hash
// within the parsed line. HashStart and HashEnd are -1 when the tag has no
// hash. KindStart and KindEnd cover the @kind token. TargetStart and TargetEnd
// cover the target text.
type TagMatch struct {
	Tag         Tag
	KindStart   int
	KindEnd     int
	TargetStart int
	TargetEnd   int
	HashStart   int
	HashEnd     int
}

// IsCommentLine reports whether the trimmed line starts with a supported
// comment prefix.
func IsCommentLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	for _, prefix := range commentPrefixes {
		if strings.HasPrefix(trimmed, prefix) {
			return true
		}
	}
	return false
}

// LineParser holds a compiled tag regular expression for a fixed set of tag
// kinds so a repository scan does not rebuild or look up the pattern per line.
type LineParser struct {
	re *regexp.Regexp
}

// NewLineParser returns a reusable parser for kinds. It returns a parser whose
// methods yield no matches when kinds has no non-empty entry.
func NewLineParser(kinds []string) *LineParser {
	return &LineParser{re: tagRegexFor(kinds)}
}

// ParseCommentLine extracts verification tags and malformed targets from one
// source line. It ignores non-comment lines and undeclared kinds.
// @implements(TRC-TAG-001#8d31a908)
func ParseCommentLine(kinds []string, file string, lineNo int, line string) ([]Tag, []MalformedTag) {
	if strings.IndexByte(line, '@') < 0 {
		return nil, nil
	}
	return NewLineParser(kinds).ParseLine(file, lineNo, line)
}

// ParseCommentLineMatches extracts verification tags with byte offsets of their
// hash within line, plus malformed tag targets.
func ParseCommentLineMatches(kinds []string, file string, lineNo int, line string) ([]TagMatch, []MalformedTag) {
	if strings.IndexByte(line, '@') < 0 {
		return nil, nil
	}
	return NewLineParser(kinds).ParseLineMatches(file, lineNo, line)
}

// ParseLine extracts verification tags and malformed targets from one source
// line using the precompiled parser.
func (p *LineParser) ParseLine(file string, lineNo int, line string) ([]Tag, []MalformedTag) {
	matches, malformed := p.ParseLineMatches(file, lineNo, line)
	if len(matches) == 0 {
		return nil, malformed
	}
	tags := make([]Tag, len(matches))
	for i, m := range matches {
		tags[i] = m.Tag
	}
	return tags, malformed
}

// ParseLineMatches extracts verification tags with byte offsets of their hash
// within line, plus malformed tag targets.
func (p *LineParser) ParseLineMatches(file string, lineNo int, line string) ([]TagMatch, []MalformedTag) {
	if p == nil || p.re == nil || strings.IndexByte(line, '@') < 0 {
		return nil, nil
	}
	if !IsCommentLine(line) {
		return nil, nil
	}
	matches := p.re.FindAllStringSubmatchIndex(line, -1)
	if len(matches) == 0 {
		return nil, nil
	}
	var out []TagMatch
	var malformed []MalformedTag
	for _, m := range matches {
		kind := line[m[2]:m[3]]
		kindStart, kindEnd := m[2]-1, m[3]
		targets := line[m[4]:m[5]]
		for _, span := range splitTargets(targets, m[4]) {
			raw := line[span.start:span.end]
			trimmed, lead, trail := trimSpaceRange(raw)
			if trimmed == "" {
				malformed = append(malformed, MalformedTag{
					File:        file,
					Line:        lineNo,
					Element:     trimmed,
					Message:     "empty tag target",
					Kind:        kind,
					KindStart:   kindStart,
					KindEnd:     kindEnd,
					TargetStart: span.start + lead,
					TargetEnd:   span.end - trail,
				})
				continue
			}
			absStart := span.start + lead
			absEnd := span.end - trail
			targetText := line[absStart:absEnd]
			sub := targetRe.FindStringSubmatchIndex(targetText)
			if sub == nil {
				malformed = append(malformed, MalformedTag{
					File:        file,
					Line:        lineNo,
					Element:     trimmed,
					Message:     "target does not match DOCUMENT[.UNIT][#HASH] with an 8-character lowercase hexadecimal hash",
					Kind:        kind,
					KindStart:   kindStart,
					KindEnd:     kindEnd,
					TargetStart: absStart,
					TargetEnd:   absEnd,
				})
				continue
			}
			doc := targetText[sub[2]:sub[3]]
			unit := ""
			if sub[4] >= 0 {
				unit = targetText[sub[4]:sub[5]]
			}
			hash := ""
			hashStart, hashEnd := -1, -1
			if sub[6] >= 0 {
				hash = targetText[sub[6]:sub[7]]
				hashStart = absStart + sub[6]
				hashEnd = absStart + sub[7]
			}
			out = append(out, TagMatch{
				Tag: Tag{
					Kind:     kind,
					Document: doc,
					Unit:     unit,
					Hash:     hash,
					File:     file,
					Line:     lineNo,
				},
				KindStart:   kindStart,
				KindEnd:     kindEnd,
				TargetStart: absStart,
				TargetEnd:   absEnd,
				HashStart:   hashStart,
				HashEnd:     hashEnd,
			})
		}
	}
	return out, malformed
}

func tagRegexFor(kinds []string) *regexp.Regexp {
	var parts []string
	seen := map[string]bool{}
	for _, kind := range kinds {
		if kind == "" || seen[kind] {
			continue
		}
		seen[kind] = true
		parts = append(parts, regexp.QuoteMeta(kind))
	}
	if len(parts) == 0 {
		return nil
	}
	pattern := `(?:^|[^A-Za-z0-9_])@(` + strings.Join(parts, "|") + `)\(([^)]*)\)`
	if cached, ok := tagRegexCache.Load(pattern); ok {
		return cached.(*regexp.Regexp)
	}
	re := regexp.MustCompile(pattern)
	tagRegexCache.Store(pattern, re)
	return re
}

type targetSpan struct {
	start int
	end   int
}

func splitTargets(s string, base int) []targetSpan {
	var spans []targetSpan
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' {
			spans = append(spans, targetSpan{start: base + start, end: base + i})
			start = i + 1
		}
	}
	return spans
}

// trimSpaceRange returns the trimmed text, the number of leading whitespace
// bytes and the number of trailing whitespace bytes.
func trimSpaceRange(raw string) (string, int, int) {
	start := 0
	for start < len(raw) {
		r, size := utf8.DecodeRuneInString(raw[start:])
		if !unicode.IsSpace(r) {
			break
		}
		start += size
	}
	end := len(raw)
	for end > start {
		r, size := utf8.DecodeLastRuneInString(raw[:end])
		if !unicode.IsSpace(r) {
			break
		}
		end -= size
	}
	return raw[start:end], start, len(raw) - end
}
