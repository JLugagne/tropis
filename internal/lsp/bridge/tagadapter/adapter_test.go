package tagadapter

import (
	"testing"

	"github.com/JLugagne/tropis/internal/lsp/domain"
)

// @test(LSP-TAG-001.S1#18c6e57c)
func TestParseTagTargetAndHash(t *testing.T) {
	p := New()
	out := p.Parse("// @test(TRC-COV-002.S1#7be20411)\n", []string{"implements", "test", "integration"})
	if len(out) != 1 {
		t.Fatalf("occurrences = %+v, want 1", out)
	}
	got := out[0]
	if got.Kind != "test" || got.Document != "TRC-COV-002" || got.Unit != "S1" || got.Hash != "7be20411" || got.Malformed {
		t.Fatalf("occurrence = %+v, want test TRC-COV-002.S1#7be20411", got)
	}
	if got.TargetText != "TRC-COV-002.S1#7be20411" {
		t.Fatalf("target text = %q", got.TargetText)
	}
}

// @test(LSP-TAG-001.S4#fa782d9c)
func TestParseIgnoresStringLiteralLine(t *testing.T) {
	p := New()
	out := p.Parse("s := \"// @test(LSP-HOV-001)\"\n", []string{"test"})
	if len(out) != 0 {
		t.Fatalf("string literal occurrences = %+v, want none", out)
	}
}

// @test(LSP-TAG-001.S5#5f9a3f4e)
func TestParseMalformedFourCharacterHash(t *testing.T) {
	p := New()
	out := p.Parse("// @test(LSP-HOV-001#1234)\n", []string{"test"})
	if len(out) != 1 || !out[0].Malformed {
		t.Fatalf("occurrences = %+v, want one malformed tag", out)
	}
	if out[0].TargetText != "LSP-HOV-001#1234" {
		t.Fatalf("malformed target = %q", out[0].TargetText)
	}
	if out[0].Message == "" {
		t.Fatal("malformed message is empty")
	}
}

func TestParseKeepsValidTargetWhenAnotherTargetMalformed(t *testing.T) {
	p := New()
	out := p.Parse("// @test(LSP-HOV-001, BAD#1234)\n", []string{"test"})
	if len(out) != 2 {
		t.Fatalf("occurrences = %+v, want valid and malformed", out)
	}
	if out[0].Document != "LSP-HOV-001" || out[0].Malformed {
		t.Fatalf("valid occurrence = %+v", out[0])
	}
	if !out[1].Malformed {
		t.Fatalf("second occurrence = %+v, want malformed", out[1])
	}
}

func TestParseOnlyDeclaredKinds(t *testing.T) {
	p := New()
	out := p.Parse("// @contract(LSP-HOV-001)\n// @test(LSP-HOV-001)\n", []string{"contract"})
	if len(out) != 1 || out[0].Kind != "contract" {
		t.Fatalf("occurrences = %+v, want only contract", out)
	}
}

func TestByteRangeUTF16PreservesTarget(t *testing.T) {
	line := "// règle 🚀 @test(LSP-HOV-001#1234)"
	p := New()
	out := p.Parse(line+"\n", []string{"test"})
	if len(out) != 1 {
		t.Fatalf("occurrences = %+v, want 1", out)
	}
	rng := domain.ByteRange(out[0].Line, line, out[0].TargetSpan)
	if rng.Start.Character != 18 || rng.End.Character != 34 {
		t.Fatalf("UTF-16 range = %+v, want 18..34 (target %q)", rng, out[0].TargetText)
	}
}
