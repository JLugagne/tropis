package domain_test

import (
	"reflect"
	"testing"

	"github.com/JLugagne/tropis/internal/traceability/domain"
)

var allKinds = []string{"implements", "test", "integration", "e2e", "contract"}

// @test(TRC-TAG-001.S1#1779568e)
func TestParseCommentLineLanguages(t *testing.T) {
	cases := []struct {
		name string
		line string
	}{
		{name: "go", line: `// @test(MDL-ID-001.S1#7be20411)`},
		{name: "typescript", line: `// @test(MDL-ID-001.S1#7be20411)`},
		{name: "python", line: `# @test(MDL-ID-001.S1#7be20411)`},
		{name: "sql", line: `-- @test(MDL-ID-001.S1#7be20411)`},
		{name: "block start", line: `/* @test(MDL-ID-001.S1#7be20411) */`},
		{name: "block inner", line: ` * @test(MDL-ID-001.S1#7be20411)`},
		{name: "semicolon", line: `; @test(MDL-ID-001.S1#7be20411)`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tags, malformed := domain.ParseCommentLine(allKinds, "src/file.txt", 42, tc.line)
			if len(malformed) != 0 {
				t.Fatalf("unexpected malformed tags: %+v", malformed)
			}
			if len(tags) != 1 {
				t.Fatalf("want 1 tag, got %d: %+v", len(tags), tags)
			}
			want := domain.Tag{
				Kind:     "test",
				Document: "MDL-ID-001",
				Unit:     "S1",
				Hash:     "7be20411",
				File:     "src/file.txt",
				Line:     42,
			}
			if !reflect.DeepEqual(tags[0], want) {
				t.Fatalf("tag = %+v, want %+v", tags[0], want)
			}
		})
	}
}

// @test(TRC-TAG-001.S3#0f98cda3)
func TestParseCommentLineMultipleTargets(t *testing.T) {
	line := `// @e2e(MDL-ID-001.S1, MDL-ID-001.E1#c91d0e2f)`
	tags, malformed := domain.ParseCommentLine(allKinds, "e2e.tropis.ts", 7, line)
	if len(malformed) != 0 {
		t.Fatalf("unexpected malformed tags: %+v", malformed)
	}
	if len(tags) != 2 {
		t.Fatalf("want 2 tags, got %d", len(tags))
	}
	if tags[0].Kind != "e2e" || tags[0].Unit != "S1" || tags[0].Hash != "" || tags[0].Line != 7 {
		t.Fatalf("first tag = %+v", tags[0])
	}
	if tags[1].Kind != "e2e" || tags[1].Document != "MDL-ID-001" || tags[1].Unit != "E1" || tags[1].Hash != "c91d0e2f" || tags[1].Line != 7 {
		t.Fatalf("second tag = %+v", tags[1])
	}
}

// @test(TRC-TAG-001.S2#35556626)
func TestParseCommentLineIgnoresUnknownKindAndNonComment(t *testing.T) {
	tags, malformed := domain.ParseCommentLine(allKinds, "a.go", 1, `// @other(MDL-ID-001.S1)`)
	if len(tags) != 0 || len(malformed) != 0 {
		t.Fatalf("unknown kind must be ignored, got tags=%+v malformed=%+v", tags, malformed)
	}

	tags, malformed = domain.ParseCommentLine(allKinds, "a.go", 2, `x := "// @test(MDL-ID-001.S1)"`)
	if len(tags) != 0 || len(malformed) != 0 {
		t.Fatalf("non-comment line must be ignored, got tags=%+v malformed=%+v", tags, malformed)
	}
}

func TestParseCommentLineMalformed(t *testing.T) {
	// @test(TRC-TAG-001.S5#1fee991a)
	t.Run("six character hash", func(t *testing.T) {
		tags, malformed := domain.ParseCommentLine(allKinds, "a.go", 3, `// @test(MDL-ID-001.S1#7be204)`)
		if len(tags) != 0 {
			t.Fatalf("want no valid tags, got %+v", tags)
		}
		if len(malformed) != 1 {
			t.Fatalf("want 1 malformed tag, got %+v", malformed)
		}
		if malformed[0].File != "a.go" || malformed[0].Line != 3 || malformed[0].Element != "MDL-ID-001.S1#7be204" {
			t.Fatalf("malformed = %+v", malformed[0])
		}
	})

	// @test(TRC-TAG-001.E1#280e558a)
	t.Run("bad target", func(t *testing.T) {
		tags, malformed := domain.ParseCommentLine(allKinds, "a.go", 4, `// @test(not-a-target, MDL-ID-001.S1)`)
		if len(tags) != 1 || tags[0].Unit != "S1" {
			t.Fatalf("want the valid target only, got %+v", tags)
		}
		if len(malformed) != 1 || malformed[0].Element != "not-a-target" || malformed[0].Line != 4 {
			t.Fatalf("malformed = %+v", malformed)
		}
	})

	// @test(TRC-TAG-001.S5#1fee991a)
	t.Run("empty target", func(t *testing.T) {
		tags, malformed := domain.ParseCommentLine(allKinds, "a.go", 5, `// @test()`)
		if len(tags) != 0 {
			t.Fatalf("want no valid tags, got %+v", tags)
		}
		if len(malformed) != 1 {
			t.Fatalf("want 1 malformed tag, got %+v", malformed)
		}
		if malformed[0].Element != "" || malformed[0].Message != "empty tag target" || malformed[0].Line != 5 {
			t.Fatalf("malformed = %+v", malformed[0])
		}
	})

	t.Run("email or identifier before at-sign is ignored", func(t *testing.T) {
		tags, malformed := domain.ParseCommentLine(allKinds, "a.go", 6, `// contact user@test(MDL-ID-001.S1)`)
		if len(tags) != 0 || len(malformed) != 0 {
			t.Fatalf("embedded @test must be ignored, got tags=%+v malformed=%+v", tags, malformed)
		}
	})
}

func TestParseCommentLineNoHash(t *testing.T) {
	tags, malformed := domain.ParseCommentLine(allKinds, "a.py", 9, `  #  @implements(XYZ-AB-123)`)
	if len(malformed) != 0 {
		t.Fatalf("unexpected malformed: %+v", malformed)
	}
	if len(tags) != 1 {
		t.Fatalf("want 1 tag, got %d", len(tags))
	}
	want := domain.Tag{Kind: "implements", Document: "XYZ-AB-123", File: "a.py", Line: 9}
	if !reflect.DeepEqual(tags[0], want) {
		t.Fatalf("tag = %+v, want %+v", tags[0], want)
	}
}

func TestParseCommentLineMatchesHashOffsets(t *testing.T) {
	line := `// @test(MDL-ID-001.S1#7be20411, MDL-ID-001.S2)`
	matches, malformed := domain.ParseCommentLineMatches(allKinds, "a.go", 5, line)
	if len(malformed) != 0 {
		t.Fatalf("unexpected malformed: %+v", malformed)
	}
	if len(matches) != 2 {
		t.Fatalf("want 2 matches, got %d", len(matches))
	}
	m := matches[0]
	if got := line[m.HashStart:m.HashEnd]; got != "7be20411" {
		t.Fatalf("hash slice = %q", got)
	}
	if matches[1].HashStart != -1 || matches[1].HashEnd != -1 {
		t.Fatalf("second match hash offsets = %d,%d", matches[1].HashStart, matches[1].HashEnd)
	}
}

// @test(TRC-TAG-001.S4#a9dc33ae)
func TestParseCommentLineDeclaredContractKind(t *testing.T) {
	declared := []string{"implements", "test", "contract"}
	line := `// @contract(MDL-ID-001.S1)`
	tags, malformed := domain.ParseCommentLine(declared, "contract_test.go", 12, line)
	if len(malformed) != 0 {
		t.Fatalf("unexpected malformed tags: %+v", malformed)
	}
	if len(tags) != 1 {
		t.Fatalf("want 1 tag, got %d: %+v", len(tags), tags)
	}
	want := domain.Tag{
		Kind:     "contract",
		Document: "MDL-ID-001",
		Unit:     "S1",
		File:     "contract_test.go",
		Line:     12,
	}
	if !reflect.DeepEqual(tags[0], want) {
		t.Fatalf("tag = %+v, want %+v", tags[0], want)
	}

	withoutContract := []string{"implements", "test"}
	ignored, malformed := domain.ParseCommentLine(withoutContract, "contract_test.go", 12, line)
	if len(ignored) != 0 || len(malformed) != 0 {
		t.Fatalf("undeclared contract kind must be ignored: tags=%+v malformed=%+v", ignored, malformed)
	}
}
