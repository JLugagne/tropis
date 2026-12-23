package lsp_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JLugagne/tropis/internal/lsp"
	lspdom "github.com/JLugagne/tropis/internal/lsp/domain"
	"github.com/JLugagne/tropis/internal/model"
)

// @test(LSP-DIAG-001.S1#6163d1a1)
func TestDiagnosticsStaleRuleAfterDidChange(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	uri := repo.uri("src/diag_rule.go")
	openDocument(s, uri, "package diag\n")
	old := staleHash(repo.ruleHash)
	line := "// @implements(" + demoRuleID + "#" + old + ")"
	pub := changeDocument(s, uri, "package diag\n"+line+"\n", 2)
	if pub.URI != uri {
		t.Fatalf("publish URI = %q, want %q", pub.URI, uri)
	}
	if len(pub.Diagnostics) != 1 {
		t.Fatalf("diagnostics = %+v, want 1 stale diagnostic", pub.Diagnostics)
	}
	d := pub.Diagnostics[0]
	if d.Severity != lspdom.SeverityWarning {
		t.Fatalf("severity = %d, want Warning", d.Severity)
	}
	for _, want := range []string{old, repo.ruleHash} {
		if !strings.Contains(d.Message, want) {
			t.Fatalf("message %q missing hash %q", d.Message, want)
		}
	}
	targetStart := positionAt(t, line, demoRuleID)
	targetLen := len(demoRuleID) + 1 + len(old)
	wantRange := lspdom.Range{
		Start: lspdom.Position{Line: 1, Character: targetStart},
		End:   lspdom.Position{Line: 1, Character: targetStart + targetLen},
	}
	if d.Range != wantRange {
		t.Fatalf("diagnostic range = %+v, want %+v", d.Range, wantRange)
	}
	s.exit(0)
}

// @test(LSP-DIAG-001.S2#6a0d58ad)
func TestDiagnosticsStaleUnitAfterDidChange(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	uri := repo.uri("src/diag_unit.go")
	openDocument(s, uri, "package diag\n")
	old := staleHash(repo.units["S1"])
	line := "// @test(" + demoRuleID + ".S1#" + old + ")"
	pub := changeDocument(s, uri, line+"\n", 2)
	if len(pub.Diagnostics) != 1 {
		t.Fatalf("diagnostics = %+v, want 1 stale diagnostic", pub.Diagnostics)
	}
	d := pub.Diagnostics[0]
	if d.Severity != lspdom.SeverityWarning {
		t.Fatalf("severity = %d, want Warning", d.Severity)
	}
	for _, want := range []string{old, repo.units["S1"]} {
		if !strings.Contains(d.Message, want) {
			t.Fatalf("message %q missing unit hash %q", d.Message, want)
		}
	}
	if strings.Contains(d.Message, repo.ruleHash) && repo.ruleHash != repo.units["S1"] {
		t.Fatalf("stale unit diagnostic used rule hash %q:\n%s", repo.ruleHash, d.Message)
	}
	s.exit(0)
}

// @test(LSP-DIAG-001.S3#23ac82db)
func TestDiagnosticsUnpinnedHint(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	line := "// @test(" + demoRuleID + ")"
	uri := repo.uri("src/diag_unpinned.go")
	pub := openDocument(s, uri, line+"\n")
	if len(pub.Diagnostics) != 1 {
		t.Fatalf("diagnostics = %+v, want 1 unpinned diagnostic", pub.Diagnostics)
	}
	d := pub.Diagnostics[0]
	if d.Severity != lspdom.SeverityHint {
		t.Fatalf("severity = %d, want Hint", d.Severity)
	}
	if !strings.Contains(strings.ToLower(d.Message), "add a tag hash") {
		t.Fatalf("message = %q, want instruction to add a tag hash", d.Message)
	}
	targetStart := positionAt(t, line, demoRuleID)
	if d.Range.Start.Character != targetStart || d.Range.End.Character != targetStart+len(demoRuleID) {
		t.Fatalf("range = %+v, want target range", d.Range)
	}
	s.exit(0)
}

// @test(LSP-DIAG-001.S4#3bbe6b3f)
func TestDiagnosticsUnknownDocumentError(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	line := "// @test(UNK-AA-001)"
	uri := repo.uri("src/diag_unknown.go")
	pub := openDocument(s, uri, line+"\n")
	if len(pub.Diagnostics) != 1 {
		t.Fatalf("diagnostics = %+v, want 1 orphan diagnostic", pub.Diagnostics)
	}
	d := pub.Diagnostics[0]
	if d.Severity != lspdom.SeverityError || d.Code != "orphan" {
		t.Fatalf("diagnostic = %+v, want orphan Error", d)
	}
	for _, want := range []string{"unknown target", "UNK-AA-001"} {
		if !strings.Contains(d.Message, want) {
			t.Fatalf("message %q missing %q", d.Message, want)
		}
	}
	targetStart := positionAt(t, line, "UNK-AA-001")
	if d.Range.Start.Character != targetStart || d.Range.End.Character != targetStart+len("UNK-AA-001") {
		t.Fatalf("range = %+v, want target range", d.Range)
	}
	s.exit(0)
}

// @test(LSP-DIAG-001.S5#4bfd7a76)
func TestDiagnosticsMalformedFourCharacterHash(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	line := "// @test(" + demoRuleID + "#1234)"
	uri := repo.uri("src/diag_malformed.go")
	pub := openDocument(s, uri, line+"\n")
	if len(pub.Diagnostics) != 1 {
		t.Fatalf("diagnostics = %+v, want 1 malformed diagnostic", pub.Diagnostics)
	}
	d := pub.Diagnostics[0]
	if d.Severity != lspdom.SeverityError || d.Code != "malformed" {
		t.Fatalf("diagnostic = %+v, want malformed Error", d)
	}
	for _, want := range []string{"syntax", "DOCUMENT[.UNIT][#HASH]"} {
		if !strings.Contains(strings.ToLower(d.Message), strings.ToLower(want)) {
			t.Fatalf("message %q missing %q", d.Message, want)
		}
	}
	target := demoRuleID + "#1234"
	targetStart := positionAt(t, line, target)
	if d.Range.Start.Character != targetStart || d.Range.End.Character != targetStart+len(target) {
		t.Fatalf("range = %+v, want target range", d.Range)
	}
	s.exit(0)
}

// @test(LSP-DIAG-001.S6#306dd3f2)
func TestDiagnosticsDeprecatedRuleError(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	line := "// @test(" + demoDepRuleID + ")"
	uri := repo.uri("src/diag_deprecated.go")
	pub := openDocument(s, uri, line+"\n")
	if len(pub.Diagnostics) != 1 {
		t.Fatalf("diagnostics = %+v, want 1 deprecated diagnostic", pub.Diagnostics)
	}
	d := pub.Diagnostics[0]
	if d.Severity != lspdom.SeverityError || d.Code != "deprecated" {
		t.Fatalf("diagnostic = %+v, want deprecated Error", d)
	}
	for _, want := range []string{"deprecated", demoDepRuleID} {
		if !strings.Contains(d.Message, want) {
			t.Fatalf("message %q missing %q", d.Message, want)
		}
	}
	targetStart := positionAt(t, line, demoDepRuleID)
	if d.Range.Start.Character != targetStart || d.Range.End.Character != targetStart+len(demoDepRuleID) {
		t.Fatalf("range = %+v, want target range", d.Range)
	}
	s.exit(0)
}

// @test(LSP-DIAG-001.S7#15cb4851)
func TestDiagnosticsFreshDocumentHasNoDiagnostic(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	uri := repo.uri("src/diag_fresh.go")
	text := strings.Join([]string{
		"// @implements(" + demoRuleID + "#" + repo.ruleHash + ")",
		"// @test(" + demoRuleID + ".S1#" + repo.units["S1"] + ")",
		"// @implements(" + demoIngressID + "#" + repo.ingressHash + ")",
	}, "\n") + "\n"
	if pub := openDocument(s, uri, text); len(pub.Diagnostics) != 0 {
		t.Fatalf("didOpen diagnostics = %+v, want none", pub.Diagnostics)
	}
	changeDocument(s, uri, text, 2)
	s.notify("textDocument/didSave", map[string]any{
		"textDocument": map[string]any{"uri": uri},
	})
	msg := s.readMessage()
	if msg.Method != "textDocument/publishDiagnostics" {
		t.Fatalf("didSave message = %+v, want publishDiagnostics", msg)
	}
	saved := decodeParams[lspdom.PublishDiagnosticsParams](t, msg.Params)
	if saved.URI != uri || len(saved.Diagnostics) != 0 {
		t.Fatalf("didSave diagnostics = %+v, want empty update for %s", saved, uri)
	}
	s.exit(0)
}

// @test(LSP-DIAG-001.S8#abdd3547)
func TestDiagnosticsDidCloseClears(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	line := "// @test(" + demoRuleID + "#" + staleHash(repo.ruleHash) + ")"
	uri := repo.uri("src/diag_close.go")
	pub := openDocument(s, uri, line+"\n")
	if len(pub.Diagnostics) != 1 {
		t.Fatalf("initial diagnostics = %+v, want stale diagnostic", pub.Diagnostics)
	}
	s.notify("textDocument/didClose", map[string]any{
		"textDocument": map[string]any{"uri": uri},
	})
	msg := s.readMessage()
	if msg.Method != "textDocument/publishDiagnostics" {
		t.Fatalf("didClose message = %+v, want publishDiagnostics", msg)
	}
	closed := decodeParams[lspdom.PublishDiagnosticsParams](t, msg.Params)
	if closed.URI != uri || closed.Diagnostics == nil || len(closed.Diagnostics) != 0 {
		t.Fatalf("didClose diagnostics = %+v, want empty list for %s", closed, uri)
	}
	s.exit(0)
}

// @test(LSP-DIAG-001.S9#ebf922ec)
// @test(LSP-DIAG-001.S8#abdd3547)
func TestDiagnosticsDocumentBecomesExcludedClearsAndKeepsBuffer(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	uri := repo.uri("src/excluded_later.go")
	line := "// @implements(" + demoRuleID + "#" + repo.ruleHash + ")"
	text := line + "\n"
	pub := openDocument(s, uri, text)
	if len(pub.Diagnostics) != 0 {
		t.Fatalf("initial diagnostics = %+v, want none", pub.Diagnostics)
	}
	cfgPath := filepath.Join(repo.root, ".tropis.yaml")
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	excluded := strings.Replace(string(data), "    - dist\n", "    - dist\n    - src\n", 1)
	if excluded == string(data) {
		t.Fatal("exclude list replacement did not change configuration")
	}
	if err := os.WriteFile(cfgPath, []byte(excluded), 0o644); err != nil {
		t.Fatal(err)
	}
	pub = changeDocument(s, uri, text, 2)
	if pub.URI != uri || pub.Diagnostics == nil || len(pub.Diagnostics) != 0 {
		t.Fatalf("excluded didChange diagnostics = %+v, want empty non-nil list for %s", pub, uri)
	}
	if h := hover(s, 2, uri, 0, positionAt(t, lspdom.LineText(text, 0), demoRuleID)); h != nil {
		t.Fatalf("hover on excluded document = %+v, want nil", h)
	}

	if err := os.WriteFile(cfgPath, data, 0o644); err != nil {
		t.Fatal(err)
	}
	pub = changeDocument(s, uri, text, 3)
	if len(pub.Diagnostics) != 0 {
		t.Fatalf("unexcluded didChange diagnostics = %+v, want none", pub.Diagnostics)
	}
	if h := hover(s, 3, uri, 0, positionAt(t, lspdom.LineText(text, 0), demoRuleID)); h == nil {
		t.Fatal("hover on unexcluded document = nil, want restored tag tooltip")
	}

	if err := os.WriteFile(cfgPath, []byte(excluded), 0o644); err != nil {
		t.Fatal(err)
	}
	s.notify("workspace/didChangeWatchedFiles", map[string]any{
		"changes": []map[string]any{{"uri": fileURI(cfgPath), "type": 2}},
	})
	msg := s.readMessage()
	if msg.Method != "textDocument/publishDiagnostics" {
		t.Fatalf("watched exclusion message = %+v, want publishDiagnostics", msg)
	}
	watched := decodeParams[lspdom.PublishDiagnosticsParams](t, msg.Params)
	if watched.URI != uri || watched.Diagnostics == nil || len(watched.Diagnostics) != 0 {
		t.Fatalf("watched exclusion diagnostics = %+v, want empty non-nil list for %s", watched, uri)
	}

	s.notify("textDocument/didClose", map[string]any{
		"textDocument": map[string]any{"uri": uri},
	})
	msg = s.readMessage()
	if msg.Method != "textDocument/publishDiagnostics" {
		t.Fatalf("didClose after exclusion message = %+v, want publishDiagnostics", msg)
	}
	closed := decodeParams[lspdom.PublishDiagnosticsParams](t, msg.Params)
	if closed.URI != uri || closed.Diagnostics == nil || len(closed.Diagnostics) != 0 {
		t.Fatalf("didClose diagnostics = %+v, want empty list for %s", closed, uri)
	}
	s.exit(0)
}

// @test(LSP-DIAG-001.S5#4bfd7a76)
// @test(LSP-TAG-001.I6#2ce25450)
func TestDiagnosticsEmptyTagTargetMalformed(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	line := "// @test()"
	uri := repo.uri("src/diag_empty_target.go")
	pub := openDocument(s, uri, line+"\n")
	if len(pub.Diagnostics) != 1 {
		t.Fatalf("diagnostics = %+v, want 1 malformed diagnostic", pub.Diagnostics)
	}
	d := pub.Diagnostics[0]
	if d.Severity != lspdom.SeverityError || d.Code != "malformed" {
		t.Fatalf("diagnostic = %+v, want malformed Error", d)
	}
	if !strings.Contains(d.Message, "empty tag target") {
		t.Fatalf("message = %q, want empty tag target", d.Message)
	}
	emptyAt := lspdom.UTF16Offset(line, strings.Index(line, ")"))
	if d.Range.Start.Character != emptyAt || d.Range.End.Character != emptyAt {
		t.Fatalf("range = %+v, want zero-width range at %d", d.Range, emptyAt)
	}
	h := hover(s, 2, uri, 0, emptyAt)
	if h == nil || !strings.Contains(h.Contents.Value, "Malformed tag") {
		t.Fatalf("hover on empty target = %+v, want malformed tooltip", h)
	}
	s.exit(0)
}

// @test(LSP-DIAG-001.S9#ebf922ec)
func TestDiagnosticsExcludedAndNonFileDocumentsIgnored(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	text := "// @test(" + demoRuleID + ")\n"
	for _, uri := range []string{
		repo.uri("docs/specs/domains/demo/rules/DMO-EX-001.yaml"),
		repo.uri("dist/generated.go"),
		"untitled:Untitled-1",
	} {
		s.notify("textDocument/didOpen", map[string]any{
			"textDocument": map[string]any{
				"uri":        uri,
				"languageId": "go",
				"version":    1,
				"text":       text,
			},
		})
	}
	s.request(9, "shutdown", nil)
	msg := s.readMessage()
	if string(msg.ID) != "9" {
		t.Fatalf("message after ignored documents = %+v, want shutdown response without diagnostics", msg)
	}
	s.notify("exit", nil)
	s.waitExit(0)
}

func expectRegistration(t *testing.T, msg rpcMessage) {
	t.Helper()
	if msg.Method != "client/registerCapability" {
		t.Fatalf("initialized message = %+v, want client/registerCapability", msg)
	}
	var params struct {
		Registrations []struct {
			ID              string `json:"id"`
			Method          string `json:"method"`
			RegisterOptions struct {
				Watchers []struct {
					GlobPattern struct {
						BaseURI string `json:"baseUri"`
						Pattern string `json:"pattern"`
					} `json:"globPattern"`
				} `json:"watchers"`
			} `json:"registerOptions"`
		} `json:"registrations"`
	}
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		t.Fatalf("decode registration params: %v (%s)", err, msg.Params)
	}
	if len(params.Registrations) != 1 || params.Registrations[0].Method != "workspace/didChangeWatchedFiles" {
		t.Fatalf("registrations = %+v, want one workspace/didChangeWatchedFiles", params.Registrations)
	}
	var patterns []string
	for _, w := range params.Registrations[0].RegisterOptions.Watchers {
		if w.GlobPattern.BaseURI == "" {
			t.Fatalf("watcher glob = %+v, want RelativePattern with baseUri", w.GlobPattern)
		}
		patterns = append(patterns, w.GlobPattern.BaseURI+" "+w.GlobPattern.Pattern)
	}
	joined := strings.Join(patterns, " ")
	if !strings.Contains(joined, ".tropis.yaml") || !strings.Contains(joined, "docs/specs/**/*.yaml") {
		t.Fatalf("watcher globs = %v, want .tropis.yaml and docs/specs YAML watcher", patterns)
	}
}

// @test(LSP-DIAG-001.I3#484ca276)
func TestDiagnosticsWatcherRegistersEachWorkspaceFolder(t *testing.T) {
	repoA := newTestRepo(t)
	repoB := newTestRepo(t)
	cfgPath := filepath.Join(repoB.root, ".tropis.yaml")
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	updated := strings.Replace(string(data), "root: docs/specs", "root: custom/specs", 1)
	if updated == string(data) {
		t.Fatal("root replacement did not change configuration")
	}
	if err := os.WriteFile(cfgPath, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}

	s := startSession(t, repoA.module(t))
	s.request(1, "initialize", map[string]any{
		"workspaceFolders": []map[string]any{
			{"uri": fileURI(repoA.root), "name": "repo-a"},
			{"uri": fileURI(repoB.root), "name": "repo-b"},
		},
		"capabilities": map[string]any{
			"workspace": map[string]any{
				"didChangeWatchedFiles": map[string]any{"dynamicRegistration": true},
			},
		},
	})
	resp := s.readMessage()
	if string(resp.ID) != "1" || resp.Error != nil {
		t.Fatalf("initialize response = %+v", resp)
	}
	s.notify("initialized", nil)
	msg := s.readMessage()
	if msg.Method != "client/registerCapability" {
		t.Fatalf("initialized message = %+v, want client/registerCapability", msg)
	}
	var params struct {
		Registrations []struct {
			RegisterOptions struct {
				Watchers []struct {
					GlobPattern struct {
						BaseURI string `json:"baseUri"`
						Pattern string `json:"pattern"`
					} `json:"globPattern"`
				} `json:"watchers"`
			} `json:"registerOptions"`
		} `json:"registrations"`
	}
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		t.Fatalf("decode registration params: %v (%s)", err, msg.Params)
	}
	if len(params.Registrations) != 1 || len(params.Registrations[0].RegisterOptions.Watchers) != 4 {
		t.Fatalf("watchers = %+v, want two patterns for each of two workspace folders", params)
	}
	got := map[string]bool{}
	for _, w := range params.Registrations[0].RegisterOptions.Watchers {
		got[w.GlobPattern.BaseURI+" "+w.GlobPattern.Pattern] = true
	}
	for _, want := range []string{
		fileURI(repoA.root) + " **/.tropis.yaml",
		fileURI(repoA.root) + " docs/specs/**/*.yaml",
		fileURI(repoB.root) + " **/.tropis.yaml",
		fileURI(repoB.root) + " custom/specs/**/*.yaml",
	} {
		if !got[want] {
			t.Fatalf("missing watcher %q in %+v", want, got)
		}
	}
	s.exit(0)
}

// @test(LSP-DIAG-001.S10#f8554446)
func TestDiagnosticsWatchedFilesRefreshesFromDisk(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	s.request(1, "initialize", map[string]any{
		"rootUri": fileURI(repo.root),
		"capabilities": map[string]any{
			"workspace": map[string]any{
				"didChangeWatchedFiles": map[string]any{"dynamicRegistration": true},
			},
		},
	})
	resp := s.readMessage()
	if string(resp.ID) != "1" || resp.Error != nil {
		t.Fatalf("initialize response = %+v", resp)
	}
	s.notify("initialized", nil)
	expectRegistration(t, s.readMessage())

	uri := repo.uri("src/watched.go")
	line := "// @implements(" + demoRuleID + "#" + repo.ruleHash + ")"
	if pub := openDocument(s, uri, line+"\n"); len(pub.Diagnostics) != 0 {
		t.Fatalf("initial fresh diagnostics = %+v, want none", pub.Diagnostics)
	}

	data, err := os.ReadFile(repo.rulePath)
	if err != nil {
		t.Fatal(err)
	}
	updated := strings.Replace(string(data), "statement: The demo rule requires a value.", "statement: The updated demo rule requires a value.", 1)
	if updated == string(data) {
		t.Fatal("statement replacement did not change YAML")
	}
	if err := os.WriteFile(repo.rulePath, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	newHash, err := repo.model.Queries().Hashes(context.Background(), demoRuleID)
	if err != nil {
		t.Fatalf("Hashes after edit: %v", err)
	}
	if newHash.Hash == repo.ruleHash {
		t.Fatal("semantic hash did not change after statement edit")
	}

	s.notify("workspace/didChangeWatchedFiles", map[string]any{
		"changes": []map[string]any{
			{"uri": fileURI(repo.rulePath), "type": 2},
		},
	})
	msg := s.readMessage()
	if msg.Method != "textDocument/publishDiagnostics" {
		t.Fatalf("watched-files message = %+v, want publishDiagnostics", msg)
	}
	pub := decodeParams[lspdom.PublishDiagnosticsParams](t, msg.Params)
	if pub.URI != uri || len(pub.Diagnostics) != 1 {
		t.Fatalf("watched-files diagnostics = %+v, want one stale diagnostic for %s", pub, uri)
	}
	d := pub.Diagnostics[0]
	if d.Severity != lspdom.SeverityWarning {
		t.Fatalf("severity = %d, want Warning", d.Severity)
	}
	for _, want := range []string{repo.ruleHash, newHash.Hash} {
		if !strings.Contains(d.Message, want) {
			t.Fatalf("message %q missing hash %q", d.Message, want)
		}
	}
	s.exit(0)
}

// @test(LSP-DIAG-001.S11#ad2e24b3)
func TestDiagnosticsUnknownNoHashOnlyError(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	line := "// @test(UNKNOWN-001)"
	uri := repo.uri("src/diag_unknown_no_hash.go")
	pub := openDocument(s, uri, line+"\n")
	if len(pub.Diagnostics) != 1 {
		t.Fatalf("diagnostics = %+v, want exactly one Error and no Hint", pub.Diagnostics)
	}
	d := pub.Diagnostics[0]
	if d.Severity != lspdom.SeverityError {
		t.Fatalf("severity = %d, want Error", d.Severity)
	}
	for _, other := range pub.Diagnostics {
		if other.Severity == lspdom.SeverityHint || other.Code == "unpinned" {
			t.Fatalf("unexpected Hint diagnostic for unknown target: %+v", other)
		}
	}
	targetStart := positionAt(t, line, "UNKNOWN-001")
	if d.Range.Start.Character != targetStart || d.Range.End.Character != targetStart+len("UNKNOWN-001") {
		t.Fatalf("range = %+v, want target range", d.Range)
	}
	s.exit(0)
}

// @test(LSP-DIAG-001.E1#59301514)
// @test(LSP-TAG-001.E1#61b5295e)
func TestDiagnosticsConfigAbsentOrInvalid(t *testing.T) {
	cases := []struct {
		name   string
		config string
	}{
		{name: "absent", config: ""},
		{name: "invalid", config: "root: [\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if tc.config != "" {
				writeRepoFile(t, root, ".tropis.yaml", tc.config)
			}
			m, err := model.New(model.Deps{RepoRoot: root})
			if err != nil {
				t.Fatalf("model.New: %v", err)
			}
			mod, err := lsp.New(lsp.Deps{Model: m.Queries()})
			if err != nil {
				t.Fatalf("lsp.New: %v", err)
			}
			s := startSession(t, mod)
			s.request(1, "initialize", map[string]any{
				"rootUri":      fileURI(root),
				"capabilities": map[string]any{},
			})
			resp := s.readMessage()
			if string(resp.ID) != "1" || resp.Error != nil {
				t.Fatalf("initialize response = %+v", resp)
			}
			uri := fileURI(filepath.Join(root, "src", "main.go"))
			text := "// @implements(" + demoRuleID + "#" + "11112222" + ")\n"
			pub := openDocument(s, uri, text)
			if len(pub.Diagnostics) != 0 {
				t.Fatalf("diagnostics with %s config = %+v, want no tag diagnostics", tc.name, pub.Diagnostics)
			}
			if h := hover(s, 2, uri, 0, positionAt(t, textLine(text, 0), demoRuleID)); h != nil {
				t.Fatalf("hover with %s config = %+v, want null because no tag kinds are accepted", tc.name, h)
			}
			if got := s.errBuf.String(); !strings.Contains(got, "configuration error") {
				t.Fatalf("stderr with %s config = %q, want configuration diagnostic", tc.name, got)
			}
			s.exit(0)
		})
	}
}

func TestDiagnosticsPropertyTagOnInvariant(t *testing.T) {
	root := t.TempDir()
	cfg := strings.Replace(defaultConfigYAML(), "  - contract\n", "  - contract\n  - property\n", 1)
	writeRepoFile(t, root, ".tropis.yaml", cfg)
	writeRepoFile(t, root, "docs/specs/domains/demo/domain.yaml", demoDomainYAML)
	writeRepoFile(t, root, "docs/specs/domains/demo/glossary.yaml", demoGlossaryYAML)
	ruleYAML := strings.Replace(demoRuleYAML,
		"  - id: DMO-EX-001.I1\n    text: A demo value always exists.\n",
		"  - id: DMO-EX-001.I1\n    text: A demo value always exists.\n    verify:\n      - property\n",
		1,
	)
	writeRepoFile(t, root, "docs/specs/domains/demo/rules/DMO-EX-001.yaml", ruleYAML)

	m, err := model.New(model.Deps{RepoRoot: root})
	if err != nil {
		t.Fatalf("model.New: %v", err)
	}
	hv, err := m.Queries().Hashes(context.Background(), demoRuleID)
	if err != nil {
		t.Fatalf("Hashes(%s): %v", demoRuleID, err)
	}
	invHash := hv.Units["I1"]
	if invHash == "" {
		t.Fatalf("expected unit hash for I1, got %v", hv.Units)
	}
	mod, err := lsp.New(lsp.Deps{Model: m.Queries()})
	if err != nil {
		t.Fatalf("lsp.New: %v", err)
	}
	s := startSession(t, mod)
	s.request(1, "initialize", map[string]any{
		"rootUri":      fileURI(root),
		"capabilities": map[string]any{},
	})
	resp := s.readMessage()
	if string(resp.ID) != "1" || resp.Error != nil {
		t.Fatalf("initialize response = %+v", resp)
	}
	s.notify("initialized", nil)

	uri := fileURI(filepath.Join(root, "src", "inv_prop_test.go"))

	// Fresh @property tag on invariant produces no diagnostics.
	freshLine := "// @property(" + demoRuleID + ".I1#" + invHash + ")"
	pub := openDocument(s, uri, "package prop\n"+freshLine+"\n")
	if len(pub.Diagnostics) != 0 {
		t.Fatalf("fresh @property diagnostics = %+v, want none", pub.Diagnostics)
	}

	// Stale @property tag on invariant produces a Warning naming old and current hashes.
	old := staleHash(invHash)
	staleLine := "// @property(" + demoRuleID + ".I1#" + old + ")"
	pub = changeDocument(s, uri, "package prop\n"+staleLine+"\n", 2)
	if len(pub.Diagnostics) != 1 {
		t.Fatalf("stale @property diagnostics = %+v, want 1", pub.Diagnostics)
	}
	d := pub.Diagnostics[0]
	if d.Severity != lspdom.SeverityWarning || d.Code != "stale" {
		t.Fatalf("stale diagnostic = %+v, want Warning with code stale", d)
	}
	for _, want := range []string{demoRuleID + ".I1", old, invHash} {
		if !strings.Contains(d.Message, want) {
			t.Fatalf("stale message %q missing %q", d.Message, want)
		}
	}
	staleTarget := demoRuleID + ".I1#" + old
	staleStart := positionAt(t, staleLine, staleTarget)
	wantStaleRange := lspdom.Range{
		Start: lspdom.Position{Line: 1, Character: staleStart},
		End:   lspdom.Position{Line: 1, Character: staleStart + len(staleTarget)},
	}
	if d.Range != wantStaleRange {
		t.Fatalf("stale range = %+v, want %+v", d.Range, wantStaleRange)
	}

	// Unpinned @property tag on invariant produces a Hint.
	unpinnedLine := "// @property(" + demoRuleID + ".I1)"
	pub = changeDocument(s, uri, "package prop\n"+unpinnedLine+"\n", 3)
	if len(pub.Diagnostics) != 1 {
		t.Fatalf("unpinned @property diagnostics = %+v, want 1", pub.Diagnostics)
	}
	d = pub.Diagnostics[0]
	if d.Severity != lspdom.SeverityHint || d.Code != "unpinned" {
		t.Fatalf("unpinned diagnostic = %+v, want Hint with code unpinned", d)
	}
	if !strings.Contains(strings.ToLower(d.Message), "add a tag hash") {
		t.Fatalf("unpinned message = %q, want instruction to add a tag hash", d.Message)
	}
	unpinnedTarget := demoRuleID + ".I1"
	unpinnedStart := positionAt(t, unpinnedLine, unpinnedTarget)
	wantUnpinnedRange := lspdom.Range{
		Start: lspdom.Position{Line: 1, Character: unpinnedStart},
		End:   lspdom.Position{Line: 1, Character: unpinnedStart + len(unpinnedTarget)},
	}
	if d.Range != wantUnpinnedRange {
		t.Fatalf("unpinned range = %+v, want %+v", d.Range, wantUnpinnedRange)
	}

	s.exit(0)
}
