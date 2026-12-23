package domain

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
