package domain_test

import (
	"testing"

	"github.com/JLugagne/tropis/internal/lsp/domain"
)

func TestLineMapperMatchesUTF16Offset(t *testing.T) {
	line := "// règle 🚀 @test(LSP-HOV-001#1234), @test(LSP-HOV-002)"
	spans := []domain.Span{
		{Start: 0, End: 5},
		{Start: 3, End: 12},
		{Start: 13, End: 16},
		{Start: 23, End: 40},
		{Start: 42, End: 58},
		{Start: 16, End: 44},
	}
	var mapper domain.LineMapper
	mapper.Reset(line)
	for _, span := range spans {
		rng := mapper.Range(2, span)
		want := domain.ByteRange(2, line, span)
		if rng != want {
			t.Fatalf("span %+v: mapper range = %+v, want %+v", span, rng, want)
		}
	}
}

func TestLineMapperResetChangesLine(t *testing.T) {
	var mapper domain.LineMapper
	mapper.Reset("alpha 🚀 beta")
	first := mapper.Offset(len("alpha 🚀"))
	if first != 8 {
		t.Fatalf("first offset = %d, want 8", first)
	}
	mapper.Reset("plain")
	second := mapper.Offset(3)
	if second != 3 {
		t.Fatalf("second offset = %d, want 3", second)
	}
}
