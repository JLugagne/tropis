package domain

import "unicode/utf8"

// Span is a half-open byte offset range within one document line.
type Span struct {
	Start int
	End   int
}

// TagOccurrence is one target of a verification tag in a document buffer.
type TagOccurrence struct {
	Kind       string
	Line       int
	KindSpan   Span
	TargetText string
	Document   string
	Unit       string
	Hash       string
	TargetSpan Span
	Malformed  bool
	Message    string
}

// ByteRange converts byte offsets on a line to an LSP range using UTF-16 code
// units for characters.
func ByteRange(lineIndex int, lineText string, span Span) Range {
	start := UTF16Offset(lineText, span.Start)
	end := UTF16Offset(lineText, span.End)
	return Range{
		Start: Position{Line: lineIndex, Character: start},
		End:   Position{Line: lineIndex, Character: end},
	}
}

// UTF16Offset counts UTF-16 code units in lineText before byteOffset.
func UTF16Offset(lineText string, byteOffset int) int {
	if byteOffset < 0 {
		return 0
	}
	if byteOffset > len(lineText) {
		byteOffset = len(lineText)
	}
	units := 0
	for i, r := range lineText {
		if i >= byteOffset {
			break
		}
		if r > 0xFFFF {
			units += 2
		} else {
			units++
		}
	}
	return units
}

// LineMapper converts byte offsets in one line to UTF-16 offsets. Callers
// query offsets on the same line in non-decreasing order to scan the line
// once; a lower offset restarts the scan from the beginning.
type LineMapper struct {
	line    string
	bytePos int
	unitPos int
}

// Reset selects a new line and restarts the scan.
func (m *LineMapper) Reset(lineText string) {
	m.line = lineText
	m.bytePos = 0
	m.unitPos = 0
}

// Offset returns the UTF-16 code unit offset for byteOffset.
func (m *LineMapper) Offset(byteOffset int) int {
	if byteOffset < 0 {
		return 0
	}
	if byteOffset > len(m.line) {
		byteOffset = len(m.line)
	}
	if byteOffset < m.bytePos {
		m.bytePos = 0
		m.unitPos = 0
	}
	for m.bytePos < byteOffset && m.bytePos < len(m.line) {
		r, size := utf8.DecodeRuneInString(m.line[m.bytePos:])
		m.bytePos += size
		if r > 0xFFFF {
			m.unitPos += 2
		} else {
			m.unitPos++
		}
	}
	return m.unitPos
}

// Range converts a byte span on the current line to an LSP range.
func (m *LineMapper) Range(lineIndex int, span Span) Range {
	return Range{
		Start: Position{Line: lineIndex, Character: m.Offset(span.Start)},
		End:   Position{Line: lineIndex, Character: m.Offset(span.End)},
	}
}

// LineText returns the zero-based line text without a trailing carriage return.
func LineText(text string, line int) string {
	if line < 0 {
		return ""
	}
	start := 0
	current := 0
	for i := 0; i <= len(text); i++ {
		if i == len(text) || text[i] == '\n' {
			if current == line {
				end := i
				if end > start && text[end-1] == '\r' {
					end--
				}
				return text[start:end]
			}
			current++
			start = i + 1
		}
	}
	return ""
}
