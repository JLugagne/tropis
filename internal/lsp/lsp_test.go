package lsp_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JLugagne/tropis/internal/lsp"
	lspdom "github.com/JLugagne/tropis/internal/lsp/domain"
	"github.com/JLugagne/tropis/internal/model"
)

const (
	demoRuleID     = "DMO-EX-001"
	demoDepRuleID  = "DMO-DEP-001"
	demoIngressID  = "DMO-IN-001"
	demoDomainYAML = `domain: demo
prefix: DMO
title: Demo domain
description: Minimal domain for language server tests.
`
	demoGlossaryYAML = `domain: demo
terms:
  - term: Demo value
    definition: A value used by the demo rule.
`
	demoRuleYAML = `id: DMO-EX-001
domain: demo
title: Demo rule title
status: validated
rev: 1
statement: The demo rule requires a value.
invariants:
  - id: DMO-EX-001.I1
    text: A demo value always exists.
scenarios:
  - id: DMO-EX-001.S1
    given: A demo input.
    when: The demo runs.
    then: The demo succeeds.
errors:
  - id: DMO-EX-001.E1
    when: The demo input is missing.
    response: The demo returns an error.
`
	demoDeprecatedRuleYAML = `id: DMO-DEP-001
domain: demo
title: Deprecated demo rule
status: deprecated
rev: 1
statement: The old demo rule is deprecated.
`
	demoIngressYAML = `id: DMO-IN-001
kind: cli
operation: tropis demo
actor: demo user
rules:
  - DMO-EX-001
authorization:
  - DMO-EX-001
errors:
  - DMO-EX-001.E1
`
)

type testRepo struct {
	root        string
	model       *model.Module
	ruleHash    string
	units       map[string]string
	depHash     string
	ingressHash string
	rulePath    string
}

func writeRepoFile(t *testing.T, root, rel, content string) string {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
	return p
}

func defaultConfigYAML() string {
	return `root: docs/specs
tags:
  - implements
  - test
  - integration
  - e2e
  - contract
defaults:
  verify:
    - test
    - integration
  verify_mode: any
  rule_implementation: true
scan:
  exclude:
    - .git
    - node_modules
    - vendor
    - docs/specs
    - dist
`
}

func newTestRepo(t *testing.T) *testRepo {
	t.Helper()
	root := t.TempDir()
	writeRepoFile(t, root, ".tropis.yaml", defaultConfigYAML())
	writeRepoFile(t, root, "docs/specs/domains/demo/domain.yaml", demoDomainYAML)
	writeRepoFile(t, root, "docs/specs/domains/demo/glossary.yaml", demoGlossaryYAML)
	rulePath := writeRepoFile(t, root, "docs/specs/domains/demo/rules/DMO-EX-001.yaml", demoRuleYAML)
	writeRepoFile(t, root, "docs/specs/domains/demo/rules/DMO-DEP-001.yaml", demoDeprecatedRuleYAML)
	writeRepoFile(t, root, "docs/specs/domains/demo/ingress/DMO-IN-001.yaml", demoIngressYAML)

	m, err := model.New(model.Deps{RepoRoot: root})
	if err != nil {
		t.Fatalf("model.New: %v", err)
	}
	ctx := context.Background()
	rv, err := m.Queries().Hashes(ctx, demoRuleID)
	if err != nil {
		t.Fatalf("Hashes(%s): %v", demoRuleID, err)
	}
	dep, err := m.Queries().Hashes(ctx, demoDepRuleID)
	if err != nil {
		t.Fatalf("Hashes(%s): %v", demoDepRuleID, err)
	}
	ing, err := m.Queries().Hashes(ctx, demoIngressID)
	if err != nil {
		t.Fatalf("Hashes(%s): %v", demoIngressID, err)
	}
	return &testRepo{
		root:        root,
		model:       m,
		ruleHash:    rv.Hash,
		units:       rv.Units,
		depHash:     dep.Hash,
		ingressHash: ing.Hash,
		rulePath:    rulePath,
	}
}

func (r *testRepo) module(t *testing.T, opts ...func(*lsp.Deps)) *lsp.Module {
	t.Helper()
	deps := lsp.Deps{Model: r.model.Queries()}
	for _, opt := range opts {
		opt(&deps)
	}
	mod, err := lsp.New(deps)
	if err != nil {
		t.Fatalf("lsp.New: %v", err)
	}
	return mod
}

func (r *testRepo) uri(rel string) string {
	return fileURI(filepath.Join(r.root, filepath.FromSlash(rel)))
}

func fileURI(path string) string {
	return (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String()
}

type safeBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *safeBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *safeBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type session struct {
	t      *testing.T
	module *lsp.Module
	inW    *io.PipeWriter
	outR   *bufio.Reader
	errBuf *safeBuffer
	done   chan int
	cancel context.CancelFunc
}

func startSession(t *testing.T, module *lsp.Module) *session {
	t.Helper()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	errBuf := &safeBuffer{}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() {
		code := module.Serve(ctx, inR, outW, errBuf)
		_ = outW.Close()
		done <- code
		close(done)
	}()
	s := &session{
		t:      t,
		module: module,
		inW:    inW,
		outR:   bufio.NewReader(outR),
		errBuf: errBuf,
		done:   done,
		cancel: cancel,
	}
	t.Cleanup(func() {
		cancel()
		_ = inW.Close()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
	})
	return s
}

func (s *session) writeRaw(body []byte) {
	s.t.Helper()
	if _, err := fmt.Fprintf(s.inW, "Content-Length: %d\r\n\r\n", len(body)); err != nil {
		s.t.Fatalf("write header: %v", err)
	}
	if _, err := s.inW.Write(body); err != nil {
		s.t.Fatalf("write body: %v", err)
	}
}

func (s *session) notify(method string, params any) {
	s.t.Helper()
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"method":  method,
		"params":  params,
	})
	if err != nil {
		s.t.Fatalf("marshal notification: %v", err)
	}
	s.writeRaw(body)
}

func (s *session) request(id any, method string, params any) {
	s.t.Helper()
	msg := map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
	}
	if params != nil {
		msg["params"] = params
	}
	body, err := json.Marshal(msg)
	if err != nil {
		s.t.Fatalf("marshal request: %v", err)
	}
	s.writeRaw(body)
}

type rpcMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	Result  json.RawMessage `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type rawFrame struct {
	headers map[string]string
	body    []byte
}

func (s *session) readFrame() (rawFrame, error) {
	headers := map[string]string{}
	contentLength := -1
	for {
		line, err := s.outR.ReadString('\n')
		if err != nil {
			return rawFrame{}, err
		}
		trimmed := strings.TrimRight(line, "\r\n")
		if trimmed == "" {
			if contentLength >= 0 {
				break
			}
			continue
		}
		colon := strings.IndexByte(trimmed, ':')
		if colon <= 0 {
			return rawFrame{}, fmt.Errorf("frame line has no header separator: %q", line)
		}
		name := strings.TrimSpace(trimmed[:colon])
		value := strings.TrimSpace(trimmed[colon+1:])
		headers[strings.ToLower(name)] = value
		if strings.EqualFold(name, "Content-Length") {
			n, err := strconv.Atoi(value)
			if err != nil || n < 0 {
				return rawFrame{}, fmt.Errorf("invalid Content-Length %q", value)
			}
			contentLength = n
		}
	}
	body := make([]byte, contentLength)
	if _, err := io.ReadFull(s.outR, body); err != nil {
		return rawFrame{}, err
	}
	return rawFrame{headers: headers, body: body}, nil
}

func (s *session) readMessage() rpcMessage {
	s.t.Helper()
	frame, err := s.readFrame()
	if err != nil {
		s.t.Fatalf("read frame: %v (stderr=%s)", err, s.errBuf.String())
	}
	if got := frame.headers["content-length"]; got != strconv.Itoa(len(frame.body)) {
		s.t.Fatalf("Content-Length header = %q, body length = %d", got, len(frame.body))
	}
	var msg rpcMessage
	if err := json.Unmarshal(frame.body, &msg); err != nil {
		s.t.Fatalf("unmarshal LSP message: %v (%s)", err, frame.body)
	}
	if msg.JSONRPC != "2.0" {
		s.t.Fatalf("jsonrpc = %q, want 2.0 (%s)", msg.JSONRPC, frame.body)
	}
	return msg
}

func (s *session) exit(code int) {
	s.t.Helper()
	s.request(1, "shutdown", nil)
	msg := s.readMessage()
	if string(msg.ID) != "1" || msg.Error != nil {
		s.t.Fatalf("shutdown response = %+v", msg)
	}
	s.notify("exit", nil)
	s.waitExit(code)
}

func (s *session) waitExit(code int) {
	s.t.Helper()
	select {
	case got, ok := <-s.done:
		if !ok {
			s.t.Fatalf("exit code already consumed")
		}
		if got != code {
			s.t.Fatalf("exit code = %d, want %d", got, code)
		}
	case <-time.After(5 * time.Second):
		s.t.Fatalf("server did not exit")
	}
}

func decodeParams[T any](t *testing.T, raw json.RawMessage) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("decode params: %v (%s)", err, raw)
	}
	return v
}

func decodeResult[T any](t *testing.T, raw json.RawMessage) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("decode result: %v (%s)", err, raw)
	}
	return v
}

func initialize(s *session) lspdom.InitializeResult {
	s.t.Helper()
	s.request(1, "initialize", map[string]any{"capabilities": map[string]any{}})
	msg := s.readMessage()
	if string(msg.ID) != "1" || msg.Error != nil {
		s.t.Fatalf("initialize response = %+v", msg)
	}
	return decodeResult[lspdom.InitializeResult](s.t, msg.Result)
}

func openDocument(s *session, uri, text string) lspdom.PublishDiagnosticsParams {
	s.t.Helper()
	s.notify("textDocument/didOpen", map[string]any{
		"textDocument": map[string]any{
			"uri":        uri,
			"languageId": "go",
			"version":    1,
			"text":       text,
		},
	})
	msg := s.readMessage()
	if msg.Method != "textDocument/publishDiagnostics" {
		s.t.Fatalf("didOpen message = %+v, want publishDiagnostics", msg)
	}
	return decodeParams[lspdom.PublishDiagnosticsParams](s.t, msg.Params)
}

func changeDocument(s *session, uri, text string, version int) lspdom.PublishDiagnosticsParams {
	s.t.Helper()
	s.notify("textDocument/didChange", map[string]any{
		"textDocument": map[string]any{"uri": uri, "version": version},
		"contentChanges": []map[string]any{
			{"text": text},
		},
	})
	msg := s.readMessage()
	if msg.Method != "textDocument/publishDiagnostics" {
		s.t.Fatalf("didChange message = %+v, want publishDiagnostics", msg)
	}
	return decodeParams[lspdom.PublishDiagnosticsParams](s.t, msg.Params)
}

func hover(s *session, id int, uri string, line, char int) *lspdom.Hover {
	s.t.Helper()
	s.request(id, "textDocument/hover", map[string]any{
		"textDocument": map[string]any{"uri": uri},
		"position":     map[string]any{"line": line, "character": char},
	})
	msg := s.readMessage()
	if string(msg.ID) != strconv.Itoa(id) {
		s.t.Fatalf("hover response id = %s, want %d (%+v)", msg.ID, id, msg)
	}
	if msg.Error != nil {
		s.t.Fatalf("hover returned JSON-RPC error: %+v", msg.Error)
	}
	if len(msg.Result) == 0 || string(msg.Result) == "null" {
		return nil
	}
	var h lspdom.Hover
	if err := json.Unmarshal(msg.Result, &h); err != nil {
		s.t.Fatalf("decode hover: %v (%s)", err, msg.Result)
	}
	return &h
}

func positionAt(t *testing.T, line, substring string) int {
	t.Helper()
	idx := strings.Index(line, substring)
	if idx < 0 {
		t.Fatalf("substring %q not found in %q", substring, line)
	}
	return lspdom.UTF16Offset(line, idx)
}

func findDiagnostic(diags []lspdom.Diagnostic, code string) *lspdom.Diagnostic {
	for i := range diags {
		if diags[i].Code == code {
			return &diags[i]
		}
	}
	return nil
}

type fakeFS struct {
	getwd string
}

func (f fakeFS) IsFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func (f fakeFS) Getwd() (string, error) { return f.getwd, nil }

// @test(LSP-SRV-001.S1#4a1f7e38)
func TestLSPInitializeCapabilities(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	s.request(1, "initialize", map[string]any{"capabilities": map[string]any{}})
	msg := s.readMessage()
	if string(msg.ID) != "1" || msg.Error != nil {
		t.Fatalf("initialize response = %+v", msg)
	}
	var raw map[string]any
	if err := json.Unmarshal(msg.Result, &raw); err != nil {
		t.Fatalf("decode initialize result: %v", err)
	}
	if _, ok := raw["positionEncoding"]; ok {
		t.Fatalf("initialize result must not announce positionEncoding: %s", msg.Result)
	}
	caps, ok := raw["capabilities"].(map[string]any)
	if !ok {
		t.Fatalf("initialize result capabilities = %T, want object: %s", raw["capabilities"], msg.Result)
	}
	if _, ok := caps["positionEncoding"]; ok {
		t.Fatalf("server capabilities must not announce positionEncoding: %s", msg.Result)
	}
	result := decodeResult[lspdom.InitializeResult](t, msg.Result)
	if !result.Capabilities.TextDocumentSync.OpenClose || result.Capabilities.TextDocumentSync.Change != 1 || !result.Capabilities.TextDocumentSync.Save {
		t.Fatalf("textDocumentSync = %+v, want openClose true, change 1, save true", result.Capabilities.TextDocumentSync)
	}
	if !result.Capabilities.HoverProvider {
		t.Fatal("hoverProvider = false, want true")
	}
	s.exit(0)
}

// @test(LSP-SRV-001.S2#d3ee29c5)
func TestLSPDidOpenStoresDocumentBuffer(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	uri := repo.uri("src/widget.go")
	text := "package widget\n// @implements(" + demoRuleID + "#" + repo.ruleHash + ")\n"
	pub := openDocument(s, uri, text)
	if len(pub.Diagnostics) != 0 {
		t.Fatalf("fresh didOpen diagnostics = %+v, want none", pub.Diagnostics)
	}
	h := hover(s, 2, uri, 0, 0)
	if h != nil {
		t.Fatalf("hover outside tag = %+v, want nil", h)
	}
	h = hover(s, 3, uri, 1, positionAt(t, textLine(text, 1), demoRuleID))
	if h == nil || !strings.Contains(h.Contents.Value, "Demo rule title") {
		t.Fatalf("hover from didOpen buffer = %+v, want stored rule title", h)
	}
	s.exit(0)
}

func textLine(text string, n int) string {
	return lspdom.LineText(text, n)
}

// @test(LSP-SRV-001.S3#8e2d84a4)
// @test(LSP-SRV-001.S4#5094c2f9)
func TestLSPStdoutFramingAndShutdownExit(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	s.request(1, "initialize", map[string]any{"capabilities": map[string]any{}})
	frame, err := s.readFrame()
	if err != nil {
		t.Fatalf("read initialize frame: %v", err)
	}
	if frame.headers["content-length"] == "" {
		t.Fatalf("frame headers = %+v, want Content-Length", frame.headers)
	}
	var msg map[string]any
	if err := json.Unmarshal(frame.body, &msg); err != nil {
		t.Fatalf("stdout is not an LSP message body: %v (%s)", err, frame.body)
	}
	if msg["jsonrpc"] != "2.0" || msg["id"] != float64(1) {
		t.Fatalf("startup stdout frame = %s, want initialize response only", frame.body)
	}
	s.exit(0)
	if got := s.errBuf.String(); got != "" {
		t.Fatalf("stderr on clean startup/exit = %q, want empty", got)
	}
}

// @test(LSP-SRV-001.S5#2bbf71d3)
func TestLSPExitWithoutShutdownReturnsOne(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	s.notify("exit", nil)
	s.waitExit(1)
}

// @test(LSP-SRV-001.S6#619c2ba0)
func TestLSPRootResolutionFromRootURI(t *testing.T) {
	repo := newTestRepo(t)
	unrelatedCwd := t.TempDir()
	outsideDir := t.TempDir()
	outsideURI := fileURI(filepath.Join(outsideDir, "main.go"))

	s := startSession(t, repo.module(t, func(d *lsp.Deps) {
		d.FS = fakeFS{getwd: unrelatedCwd}
	}))
	s.request(1, "initialize", map[string]any{
		"rootUri":      fileURI(repo.root),
		"capabilities": map[string]any{},
	})
	msg := s.readMessage()
	if string(msg.ID) != "1" || msg.Error != nil {
		t.Fatalf("initialize response = %+v", msg)
	}
	text := "// @implements(" + demoRuleID + "#" + repo.ruleHash + ")\n"
	pub := openDocument(s, outsideURI, text)
	if len(pub.Diagnostics) != 0 {
		t.Fatalf("rootUri diagnostics = %+v, want fresh tag accepted", pub.Diagnostics)
	}
	h := hover(s, 2, outsideURI, 0, positionAt(t, textLine(text, 0), demoRuleID))
	if h == nil || !strings.Contains(h.Contents.Value, "Demo rule title") {
		t.Fatalf("hover using rootUri = %+v, want fixture rule details", h)
	}
	if got := s.errBuf.String(); got != "" {
		t.Fatalf("stderr = %q, want empty", got)
	}
	s.exit(0)
}

// @test(LSP-SRV-001.I3#20b58584)
func TestLSPRootResolutionPrefersDocumentURIRepo(t *testing.T) {
	repoA := newTestRepo(t)
	repoB := newTestRepo(t)
	repoBPath := filepath.Join(repoB.root, "docs/specs/domains/demo/rules/DMO-EX-001.yaml")
	data, err := os.ReadFile(repoBPath)
	if err != nil {
		t.Fatal(err)
	}
	updated := strings.Replace(string(data), "title: Demo rule title", "title: Second repository title", 1)
	updated = strings.Replace(updated, "statement: The demo rule requires a value.", "statement: The second repository rule requires a value.", 1)
	if updated == string(data) {
		t.Fatal("rule replacement did not change YAML")
	}
	if err := os.WriteFile(repoBPath, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	hashes, err := repoB.model.Queries().Hashes(context.Background(), demoRuleID)
	if err != nil {
		t.Fatalf("Hashes for second repo: %v", err)
	}
	if hashes.Hash == repoA.ruleHash {
		t.Fatal("second repository rule hash did not change")
	}

	s := startSession(t, repoA.module(t))
	s.request(1, "initialize", map[string]any{
		"workspaceFolders": []map[string]any{
			{"uri": fileURI(repoA.root), "name": "repo-a"},
		},
		"rootUri":      fileURI(repoA.root),
		"capabilities": map[string]any{},
	})
	msg := s.readMessage()
	if string(msg.ID) != "1" || msg.Error != nil {
		t.Fatalf("initialize response = %+v", msg)
	}
	text := "// @implements(" + demoRuleID + "#" + hashes.Hash + ")\n"
	pub := openDocument(s, repoB.uri("src/doc_uri_priority.go"), text)
	if len(pub.Diagnostics) != 0 {
		t.Fatalf("document repo diagnostics = %+v, want fresh tag from second repository", pub.Diagnostics)
	}
	h := hover(s, 2, repoB.uri("src/doc_uri_priority.go"), 0, positionAt(t, textLine(text, 0), demoRuleID))
	if h == nil || !strings.Contains(h.Contents.Value, "Second repository title") {
		t.Fatalf("hover using document URI repo = %+v, want second repository title", h)
	}
	s.exit(0)
}

// @test(LSP-SRV-001.S4#5094c2f9)
func TestLSPRejectsOversizedContentLength(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	if _, err := fmt.Fprintf(s.inW, "Content-Length: 999999999999\r\n\r\n"); err != nil {
		t.Fatalf("write oversized header: %v", err)
	}
	s.waitExit(1)
	if !strings.Contains(s.errBuf.String(), "Content-Length") {
		t.Fatalf("stderr = %q, want Content-Length limit error", s.errBuf.String())
	}
}

// @test(LSP-SRV-001.E1#3a3c0ae2)
func TestLSPInvalidRequestErrorsAndResponsesIgnored(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	cases := []struct {
		body string
		id   string
	}{
		{body: `{"jsonrpc":"2.0","id":1}`, id: "1"},
		{body: `{"jsonrpc":"1.0","id":2,"method":"shutdown"}`, id: "2"},
		{body: `{"jsonrpc":"2.0","id":3,"method":123}`, id: "3"},
		{body: `null`, id: "null"},
		{body: `[]`, id: "null"},
	}
	for _, tc := range cases {
		s.writeRaw([]byte(tc.body))
		msg := s.readMessage()
		if msg.Error == nil || msg.Error.Code != -32600 {
			t.Fatalf("response to %s = %+v, want -32600 Invalid Request", tc.body, msg)
		}
		if string(msg.ID) != tc.id {
			t.Fatalf("response id to %s = %s, want %s", tc.body, msg.ID, tc.id)
		}
	}
	// A valid response to the server registration request is ignored.
	s.writeRaw([]byte(`{"jsonrpc":"2.0","id":"tropis-register-watchers","result":null}`))
	// The invalid shutdown request above must not count as shutdown.
	s.notify("exit", nil)
	s.waitExit(1)
}

// @test(LSP-SRV-001.S6#619c2ba0)
func TestLSPRootResolutionFromRootURIFallthrough(t *testing.T) {
	repo := newTestRepo(t)
	emptyWorkspace := t.TempDir()
	outsideDir := t.TempDir()
	outsideURI := fileURI(filepath.Join(outsideDir, "main.go"))

	s := startSession(t, repo.module(t))
	s.request(1, "initialize", map[string]any{
		"workspaceFolders": []map[string]any{
			{"uri": fileURI(emptyWorkspace), "name": "empty"},
		},
		"rootUri":      fileURI(repo.root),
		"capabilities": map[string]any{},
	})
	msg := s.readMessage()
	if string(msg.ID) != "1" || msg.Error != nil {
		t.Fatalf("initialize response = %+v", msg)
	}
	text := "// @implements(" + demoRuleID + "#" + repo.ruleHash + ")\n"
	pub := openDocument(s, outsideURI, text)
	if len(pub.Diagnostics) != 0 {
		t.Fatalf("rootUri fallthrough diagnostics = %+v, want fresh tag accepted", pub.Diagnostics)
	}
	h := hover(s, 2, outsideURI, 0, positionAt(t, textLine(text, 0), demoRuleID))
	if h == nil || !strings.Contains(h.Contents.Value, "Demo rule title") {
		t.Fatalf("hover using rootUri fallthrough = %+v, want fixture rule details", h)
	}
	s.exit(0)
}

// @test(LSP-SRV-001.S7#ac2a9718)
// @test(LSP-SRV-001.E3#e5b662ad)
func TestLSPUnknownNotificationIgnored(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	s.notify("custom/unknown", map[string]any{"value": 1})
	s.request(9, "shutdown", nil)
	msg := s.readMessage()
	if string(msg.ID) != "9" || msg.Error != nil {
		t.Fatalf("next response after unknown notification = %+v, want shutdown response", msg)
	}
	s.notify("exit", nil)
	s.waitExit(0)
}

// @test(LSP-SRV-001.E1#3a3c0ae2)
// @test(LSP-SRV-001.E2#61eef014)
func TestLSPParseErrorAndMethodNotFound(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	s.writeRaw([]byte(`{"jsonrpc":"2.0","id":1,"method":`))
	parseErr := s.readMessage()
	if parseErr.Error == nil || parseErr.Error.Code != -32700 {
		t.Fatalf("parse error response = %+v, want -32700", parseErr)
	}
	if string(parseErr.ID) != "null" {
		t.Fatalf("parse error id = %s, want null", parseErr.ID)
	}
	s.request(2, "workspace/unknownMethod", map[string]any{})
	methodErr := s.readMessage()
	if string(methodErr.ID) != "2" || methodErr.Error == nil || methodErr.Error.Code != -32601 {
		t.Fatalf("unknown method response = %+v, want -32601", methodErr)
	}
	// The server remains active after both errors.
	initialize(s)
	s.exit(0)
}

// @test(LSP-TAG-001.S2#a42ae546)
func TestLSPConfigContractTagKind(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	uri := repo.uri("src/contract.go")
	text := "// @contract(" + demoRuleID + ")\n"
	pub := openDocument(s, uri, text)
	if len(pub.Diagnostics) != 1 || pub.Diagnostics[0].Code != "unpinned" {
		t.Fatalf("contract diagnostics = %+v, want one unpinned tag diagnostic", pub.Diagnostics)
	}
	h := hover(s, 2, uri, 0, positionAt(t, textLine(text, 0), demoRuleID))
	if h == nil || !strings.Contains(h.Contents.Value, "contract") || !strings.Contains(h.Contents.Value, demoRuleID) {
		t.Fatalf("contract hover = %+v, want contract kind and target", h)
	}
	s.exit(0)
}

// @test(LSP-TAG-001.S3#0a87a7c2)
func TestLSPDidChangeAddsTagBeforeSave(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	uri := repo.uri("src/unsaved.go")
	pub := openDocument(s, uri, "package unsaved\n")
	if len(pub.Diagnostics) != 0 {
		t.Fatalf("initial diagnostics = %+v, want none", pub.Diagnostics)
	}
	text := "package unsaved\n\n// @implements(" + demoRuleID + "#" + repo.ruleHash + ")\n"
	pub = changeDocument(s, uri, text, 2)
	if len(pub.Diagnostics) != 0 {
		t.Fatalf("didChange diagnostics = %+v, want fresh tag accepted", pub.Diagnostics)
	}
	h := hover(s, 2, uri, 2, positionAt(t, lspdom.LineText(text, 2), demoRuleID))
	if h == nil || !strings.Contains(h.Contents.Value, "implements") || !strings.Contains(h.Contents.Value, demoRuleID) {
		t.Fatalf("didChange hover = %+v, want implements tag", h)
	}
	if _, err := os.Stat(filepath.Join(repo.root, "src", "unsaved.go")); !os.IsNotExist(err) {
		t.Fatalf("didChange must not write the file, stat err = %v", err)
	}
	s.exit(0)
}

// @test(LSP-TAG-001.S6#d98fb2a6)
func TestLSPOpenDocumentUnderTropisRootIgnored(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	uri := repo.uri("docs/specs/domains/demo/rules/DMO-EX-001.yaml")
	s.notify("textDocument/didOpen", map[string]any{
		"textDocument": map[string]any{
			"uri":        uri,
			"languageId": "yaml",
			"version":    1,
			"text":       "# @test(" + demoRuleID + ")\n",
		},
	})
	s.request(2, "textDocument/hover", map[string]any{
		"textDocument": map[string]any{"uri": uri},
		"position":     map[string]any{"line": 0, "character": 10},
	})
	msg := s.readMessage()
	if string(msg.ID) != "2" {
		t.Fatalf("message after ignored didOpen = %+v, want hover response (no diagnostics)", msg)
	}
	if len(msg.Result) != 0 && string(msg.Result) != "null" {
		t.Fatalf("hover result for ignored document = %s, want null", msg.Result)
	}
	s.exit(0)
}

// @test(LSP-TAG-001.S7#70ae61fb)
func TestLSPUTF16RangeForAccentedAndEmojiPrefix(t *testing.T) {
	repo := newTestRepo(t)
	s := startSession(t, repo.module(t))
	initialize(s)
	uri := repo.uri("src/unicode.go")
	target := demoRuleID + "#" + repo.ruleHash
	line := "// règle 🚀 @test(" + target + ")"
	text := line + "\n"
	pub := openDocument(s, uri, text)
	if len(pub.Diagnostics) != 0 {
		t.Fatalf("fresh unicode tag diagnostics = %+v, want none", pub.Diagnostics)
	}
	// UTF-16 offset: 17 code points before the target, plus one extra unit
	// for the emoji, gives character 18 (UTF-8 bytes would give 21).
	h := hover(s, 2, uri, 0, 18)
	if h == nil || h.Range == nil {
		t.Fatalf("hover on unicode tag = %+v, want range", h)
	}
	if h.Range.Start.Line != 0 || h.Range.Start.Character != 18 {
		t.Fatalf("target range start = %+v, want line 0 character 18", h.Range.Start)
	}
	if h.Range.End.Line != 0 || h.Range.End.Character != 18+len(target) {
		t.Fatalf("target range end = %+v, want line 0 character %d", h.Range.End, 18+len(target))
	}
	s.exit(0)
}
