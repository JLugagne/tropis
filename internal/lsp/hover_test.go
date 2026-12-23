package lsp_test

import (
	"os"
	"strings"
	"testing"
)

func staleHash(current string) string {
	if current == "00000000" {
		return "11111111"
	}
	return "00000000"
}

// @test(LSP-HOV-001.S1#94d34eb7)
func TestHoverRuleFresh(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	line := "// @implements(" + demoRuleID + "#" + repo.ruleHash + ")"
	text := line + "\n"
	uri := repo.uri("src/rule.go")
	if pub := openDocument(s, uri, text); len(pub.Diagnostics) != 0 {
		t.Fatalf("fresh diagnostics = %+v, want none", pub.Diagnostics)
	}
	h := hover(s, 2, uri, 0, positionAt(t, line, demoRuleID))
	if h == nil {
		t.Fatal("hover = nil, want rule tooltip")
	}
	if h.Contents.Kind != "markdown" {
		t.Fatalf("hover kind = %q, want markdown", h.Contents.Kind)
	}
	for _, want := range []string{"implements", demoRuleID, "Demo rule title", "validated", "The demo rule requires a value.", "Freshness: fresh"} {
		if !strings.Contains(h.Contents.Value, want) {
			t.Fatalf("hover tooltip missing %q:\n%s", want, h.Contents.Value)
		}
	}
	if h.Range == nil || h.Range.Start.Character != positionAt(t, line, demoRuleID) || h.Range.End.Character != positionAt(t, line, demoRuleID)+len(demoRuleID)+1+len(repo.ruleHash) {
		t.Fatalf("hover range = %+v, want target range", h.Range)
	}
	s.exit(0)
}

// @test(LSP-HOV-001.S2#7ef31010)
func TestHoverUnitsFresh(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	lines := []string{
		"// @test(" + demoRuleID + ".S1#" + repo.units["S1"] + ")",
		"// @implements(" + demoRuleID + ".I1#" + repo.units["I1"] + ")",
		"// @integration(" + demoRuleID + ".E1#" + repo.units["E1"] + ")",
	}
	text := strings.Join(lines, "\n") + "\n"
	uri := repo.uri("src/units.go")
	if pub := openDocument(s, uri, text); len(pub.Diagnostics) != 0 {
		t.Fatalf("fresh unit diagnostics = %+v, want none", pub.Diagnostics)
	}

	scenario := hover(s, 2, uri, 0, positionAt(t, lines[0], demoRuleID))
	if scenario == nil {
		t.Fatal("scenario hover = nil")
	}
	for _, want := range []string{demoRuleID + ".S1", "A demo input.", "The demo runs.", "The demo succeeds.", "Freshness: fresh"} {
		if !strings.Contains(scenario.Contents.Value, want) {
			t.Fatalf("scenario tooltip missing %q:\n%s", want, scenario.Contents.Value)
		}
	}

	invariant := hover(s, 3, uri, 1, positionAt(t, lines[1], demoRuleID))
	if invariant == nil {
		t.Fatal("invariant hover = nil")
	}
	for _, want := range []string{demoRuleID + ".I1", "A demo value always exists.", "Freshness: fresh"} {
		if !strings.Contains(invariant.Contents.Value, want) {
			t.Fatalf("invariant tooltip missing %q:\n%s", want, invariant.Contents.Value)
		}
	}

	errCase := hover(s, 4, uri, 2, positionAt(t, lines[2], demoRuleID))
	if errCase == nil {
		t.Fatal("error hover = nil")
	}
	for _, want := range []string{demoRuleID + ".E1", "The demo input is missing.", "The demo returns an error.", "Freshness: fresh"} {
		if !strings.Contains(errCase.Contents.Value, want) {
			t.Fatalf("error tooltip missing %q:\n%s", want, errCase.Contents.Value)
		}
	}
	s.exit(0)
}

// @test(LSP-HOV-001.S3#5128e362)
func TestHoverRuleStale(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	old := staleHash(repo.ruleHash)
	line := "// @test(" + demoRuleID + "#" + old + ")"
	uri := repo.uri("src/stale_rule.go")
	pub := openDocument(s, uri, line+"\n")
	if findDiagnostic(pub.Diagnostics, "stale") == nil {
		t.Fatalf("stale diagnostics = %+v, want stale warning", pub.Diagnostics)
	}
	h := hover(s, 2, uri, 0, positionAt(t, line, demoRuleID))
	if h == nil {
		t.Fatal("hover = nil")
	}
	for _, want := range []string{"Freshness: stale", old, repo.ruleHash} {
		if !strings.Contains(h.Contents.Value, want) {
			t.Fatalf("stale tooltip missing %q:\n%s", want, h.Contents.Value)
		}
	}
	s.exit(0)
}

// @test(LSP-HOV-001.S4#ec990889)
func TestHoverScenarioStaleUsesUnitHash(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	old := staleHash(repo.units["S1"])
	if old == repo.ruleHash {
		old = "abcdef01"
	}
	line := "// @test(" + demoRuleID + ".S1#" + old + ")"
	uri := repo.uri("src/stale_unit.go")
	openDocument(s, uri, line+"\n")
	h := hover(s, 2, uri, 0, positionAt(t, line, demoRuleID))
	if h == nil {
		t.Fatal("hover = nil")
	}
	for _, want := range []string{"Freshness: stale", old, repo.units["S1"]} {
		if !strings.Contains(h.Contents.Value, want) {
			t.Fatalf("stale unit tooltip missing %q:\n%s", want, h.Contents.Value)
		}
	}
	if strings.Contains(h.Contents.Value, "current hash `"+repo.ruleHash+"`") {
		t.Fatalf("stale unit tooltip used rule hash instead of unit hash:\n%s", h.Contents.Value)
	}
	s.exit(0)
}

// @test(LSP-HOV-001.S5#586deb6e)
func TestHoverUnpinned(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	line := "// @test(" + demoRuleID + ")"
	uri := repo.uri("src/unpinned.go")
	openDocument(s, uri, line+"\n")
	h := hover(s, 2, uri, 0, positionAt(t, line, demoRuleID))
	if h == nil || !strings.Contains(h.Contents.Value, "Freshness: unpinned") {
		t.Fatalf("unpinned hover = %+v", h)
	}
	s.exit(0)
}

// @test(LSP-HOV-001.S6#984563dc)
func TestHoverUnknownTargetAndUnit(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	lines := []string{
		"// @test(UNK-AA-001)",
		"// @test(" + demoRuleID + ".S9)",
	}
	uri := repo.uri("src/orphan.go")
	openDocument(s, uri, strings.Join(lines, "\n")+"\n")

	unknownDoc := hover(s, 2, uri, 0, positionAt(t, lines[0], "UNK-AA-001"))
	if unknownDoc == nil {
		t.Fatal("unknown target hover = nil")
	}
	for _, want := range []string{"Unknown target", "UNK-AA-001"} {
		if !strings.Contains(unknownDoc.Contents.Value, want) {
			t.Fatalf("unknown target tooltip missing %q:\n%s", want, unknownDoc.Contents.Value)
		}
	}

	unknownUnit := hover(s, 3, uri, 1, positionAt(t, lines[1], demoRuleID))
	if unknownUnit == nil {
		t.Fatal("unknown unit hover = nil")
	}
	for _, want := range []string{"Unknown unit", demoRuleID + ".S9"} {
		if !strings.Contains(unknownUnit.Contents.Value, want) {
			t.Fatalf("unknown unit tooltip missing %q:\n%s", want, unknownUnit.Contents.Value)
		}
	}
	s.exit(0)
}

// @test(LSP-HOV-001.S7#0a20f9d0)
func TestHoverOnTagKind(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	line := "// @implements(" + demoRuleID + "#" + repo.ruleHash + ")"
	uri := repo.uri("src/kind.go")
	openDocument(s, uri, line+"\n")
	h := hover(s, 2, uri, 0, positionAt(t, line, "@implements"))
	if h == nil {
		t.Fatal("kind hover = nil")
	}
	for _, want := range []string{"Tag kind", "implements", demoRuleID} {
		if !strings.Contains(h.Contents.Value, want) {
			t.Fatalf("kind tooltip missing %q:\n%s", want, h.Contents.Value)
		}
	}
	if h.Range == nil || h.Range.Start.Character != positionAt(t, line, "@implements") || h.Range.End.Character != positionAt(t, line, "@implements")+len("@implements") {
		t.Fatalf("kind hover range = %+v, want @implements span", h.Range)
	}
	s.exit(0)
}

// @test(LSP-HOV-001.S8#4be6eee1)
func TestHoverOutsideTagReturnsNull(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	uri := repo.uri("src/outside.go")
	text := "package outside\n// @test(" + demoRuleID + ")\n"
	openDocument(s, uri, text)
	if h := hover(s, 2, uri, 0, 4); h != nil {
		t.Fatalf("hover outside tag = %+v, want null", h)
	}
	if h := hover(s, 3, uri, 1, 1); h != nil {
		t.Fatalf("hover on comment text outside tag = %+v, want null", h)
	}
	s.exit(0)
}

// @test(LSP-HOV-001.S9#12912ab6)
func TestHoverMultipleTargetsUsesPositionTarget(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	line := "// @test(" + demoRuleID + ", " + demoDepRuleID + ")"
	uri := repo.uri("src/multi.go")
	openDocument(s, uri, line+"\n")
	first := hover(s, 2, uri, 0, positionAt(t, line, demoRuleID))
	if first == nil {
		t.Fatal("hover first target = nil")
	}
	for _, want := range []string{demoRuleID, "Demo rule title", "validated"} {
		if !strings.Contains(first.Contents.Value, want) {
			t.Fatalf("first target tooltip missing %q:\n%s", want, first.Contents.Value)
		}
	}
	if strings.Contains(first.Contents.Value, "Deprecated demo rule") || strings.Contains(first.Contents.Value, demoDepRuleID) {
		t.Fatalf("first target tooltip includes second target details:\n%s", first.Contents.Value)
	}
	second := hover(s, 3, uri, 0, positionAt(t, line, demoDepRuleID))
	if second == nil {
		t.Fatal("hover second target = nil")
	}
	for _, want := range []string{demoDepRuleID, "Deprecated demo rule", "status deprecated"} {
		if !strings.Contains(second.Contents.Value, want) {
			t.Fatalf("second target tooltip missing %q:\n%s", want, second.Contents.Value)
		}
	}
	s.exit(0)
}

// @test(LSP-HOV-001.S10#34aa8816)
func TestHoverReadsTargetFromDiskEachRequest(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	line := "// @implements(" + demoRuleID + "#" + repo.ruleHash + ")"
	uri := repo.uri("src/disk.go")
	openDocument(s, uri, line+"\n")
	first := hover(s, 2, uri, 0, positionAt(t, line, demoRuleID))
	if first == nil || !strings.Contains(first.Contents.Value, "Demo rule title") {
		t.Fatalf("initial hover = %+v, want original title", first)
	}
	data, err := os.ReadFile(repo.rulePath)
	if err != nil {
		t.Fatal(err)
	}
	updated := strings.Replace(string(data), "title: Demo rule title", "title: Updated demo title", 1)
	if updated == string(data) {
		t.Fatal("rule title replacement did not change the YAML")
	}
	if err := os.WriteFile(repo.rulePath, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	second := hover(s, 3, uri, 0, positionAt(t, line, demoRuleID))
	if second == nil || !strings.Contains(second.Contents.Value, "Updated demo title") {
		t.Fatalf("hover after disk change = %+v, want updated title without restart", second)
	}
	s.exit(0)
}

// @test(LSP-HOV-001.S11#3ca993bc)
func TestHoverIngressTarget(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	line := "// @implements(" + demoIngressID + "#" + repo.ingressHash + ")"
	uri := repo.uri("src/ingress.go")
	if pub := openDocument(s, uri, line+"\n"); len(pub.Diagnostics) != 0 {
		t.Fatalf("fresh ingress diagnostics = %+v, want none", pub.Diagnostics)
	}
	h := hover(s, 2, uri, 0, positionAt(t, line, demoIngressID))
	if h == nil {
		t.Fatal("ingress hover = nil")
	}
	for _, want := range []string{"Ingress", demoIngressID, "tropis demo", "demo user", "DMO-EX-001", "Freshness: fresh"} {
		if !strings.Contains(h.Contents.Value, want) {
			t.Fatalf("ingress tooltip missing %q:\n%s", want, h.Contents.Value)
		}
	}
	s.exit(0)
}

// @test(LSP-HOV-001.S12#0f249c6e)
func TestHoverDeprecatedRule(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	line := "// @test(" + demoDepRuleID + ")"
	uri := repo.uri("src/deprecated.go")
	openDocument(s, uri, line+"\n")
	h := hover(s, 2, uri, 0, positionAt(t, line, demoDepRuleID))
	if h == nil {
		t.Fatal("deprecated hover = nil")
	}
	for _, want := range []string{"Deprecated rule", demoDepRuleID, "status deprecated"} {
		if !strings.Contains(h.Contents.Value, want) {
			t.Fatalf("deprecated tooltip missing %q:\n%s", want, h.Contents.Value)
		}
	}
	s.exit(0)
}

// @test(LSP-HOV-001.E1#19f120dd)
func TestHoverUnknownOpenDocumentReturnsNull(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	if h := hover(s, 2, repo.uri("src/never-opened.go"), 0, 0); h != nil {
		t.Fatalf("hover for unopened document = %+v, want null", h)
	}
	s.exit(0)
}

// @test(LSP-HOV-001.E2#df17d587)
func TestHoverFileReadErrorLogsAndReturnsNull(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	line := "// @implements(" + demoRuleID + "#" + repo.ruleHash + ")"
	uri := repo.uri("src/readerror.go")
	openDocument(s, uri, line+"\n")
	if err := os.WriteFile(repo.rulePath, []byte("id: [\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if h := hover(s, 2, uri, 0, positionAt(t, line, demoRuleID)); h != nil {
		t.Fatalf("hover with unreadable referential = %+v, want null", h)
	}
	if got := s.errBuf.String(); !strings.Contains(got, "hover read error") {
		t.Fatalf("stderr = %q, want hover read error diagnostic", got)
	}
	s.exit(0)
}

func TestHoverMalformedTagTooltip(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	line := "// @test(" + demoRuleID + "#1234)"
	uri := repo.uri("src/malformed.go")
	openDocument(s, uri, line+"\n")
	h := hover(s, 2, uri, 0, positionAt(t, line, demoRuleID))
	if h == nil {
		t.Fatal("malformed hover = nil")
	}
	for _, want := range []string{"Malformed tag", "Syntax error", "DOCUMENT[.UNIT][#HASH]"} {
		if !strings.Contains(h.Contents.Value, want) {
			t.Fatalf("malformed tooltip missing %q:\n%s", want, h.Contents.Value)
		}
	}
	s.exit(0)
}
