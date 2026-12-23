package e2eapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JLugagne/tropis/internal/model"
	"github.com/JLugagne/tropis/internal/review"
	"github.com/JLugagne/tropis/internal/traceability"
	"github.com/JLugagne/tropis/internal/web"
	webdomain "github.com/JLugagne/tropis/internal/web/domain"
	v1 "github.com/JLugagne/tropis/pkg/web/http/v1"
)

type webEnv struct {
	baseURL string
	token   string
	client  *http.Client
	root    string
	cancel  context.CancelFunc
	done    chan error
}

type readyInfo struct {
	url   string
	token string
}

func sourceRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	if _, err := os.Stat(filepath.Join(root, ".tropis.yaml")); err != nil {
		t.Fatalf("source repository root %s: %v", root, err)
	}
	return root
}

func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatalf("copy documentation tree: %v", err)
	}
}

func setupWebEnv(t *testing.T) *webEnv {
	t.Helper()
	src := sourceRoot(t)
	temp := t.TempDir()
	copyTree(t, filepath.Join(src, "docs", "specs"), filepath.Join(temp, "docs", "specs"))
	configData, err := os.ReadFile(filepath.Join(src, ".tropis.yaml"))
	if err != nil {
		t.Fatalf("read .tropis.yaml: %v", err)
	}
	if err := os.WriteFile(filepath.Join(temp, ".tropis.yaml"), configData, 0o644); err != nil {
		t.Fatalf("write .tropis.yaml: %v", err)
	}

	modelMod, err := model.New(model.Deps{RepoRoot: temp})
	if err != nil {
		t.Fatalf("model.New: %v", err)
	}
	reviewMod, err := review.New(review.Deps{
		Model:         modelMod.Queries(),
		ModelCommands: modelMod.Commands(),
	})
	if err != nil {
		t.Fatalf("review.New: %v", err)
	}
	traceMod, err := traceability.New(traceability.Deps{
		RepoRoot: temp,
		Model:    modelMod.Queries(),
	})
	if err != nil {
		t.Fatalf("traceability.New: %v", err)
	}
	webMod, err := web.New(web.Deps{
		RepoRoot:       temp,
		Model:          modelMod.Queries(),
		Review:         reviewMod.Queries(),
		ReviewCommands: reviewMod.Commands(),
		Verify:         traceMod.Queries(),
	})
	if err != nil {
		t.Fatalf("web.New: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	readyCh := make(chan readyInfo, 1)
	done := make(chan error, 1)
	go func() {
		done <- webMod.Serve(ctx, webdomain.ServeInput{
			Addr:  "127.0.0.1:0",
			Token: "e2e-review-secret-token",
			OnReady: func(baseURL, token string) {
				readyCh <- readyInfo{url: baseURL, token: token}
			},
		})
	}()

	var ready readyInfo
	select {
	case ready = <-readyCh:
	case err := <-done:
		cancel()
		t.Fatalf("web server exited before ready: %v", err)
	case <-time.After(10 * time.Second):
		cancel()
		t.Fatal("timeout waiting for web server ready")
	}
	env := &webEnv{
		baseURL: ready.url,
		token:   ready.token,
		client:  &http.Client{Timeout: 10 * time.Second},
		root:    temp,
		cancel:  cancel,
		done:    done,
	}
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("web Serve returned error: %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Errorf("web Serve did not stop after cancel")
		}
	})
	return env
}

func (e *webEnv) sendJSON(t *testing.T, method, path, token string, body any) (*http.Response, []byte) {
	t.Helper()
	var payload io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body for %s %s: %v", method, path, err)
		}
		payload = strings.NewReader(string(data))
	} else if method == http.MethodPost || method == http.MethodPut {
		payload = strings.NewReader("{}")
	}
	req, err := http.NewRequest(method, e.baseURL+path, payload)
	if err != nil {
		t.Fatalf("new request %s %s: %v", method, path, err)
	}
	if method == http.MethodPost || method == http.MethodPut {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return e.do(t, req)
}

func (e *webEnv) sendRaw(t *testing.T, method, path, host, origin, contentType, token, body string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, e.baseURL+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("new request %s %s: %v", method, path, err)
	}
	if host != "" {
		req.Host = host
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return e.do(t, req)
}

func (e *webEnv) do(t *testing.T, req *http.Request) (*http.Response, []byte) {
	t.Helper()
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", req.Method, req.URL.Path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response %s %s: %v", req.Method, req.URL.Path, err)
	}
	return resp, data
}

func expectStatus(t *testing.T, step string, resp *http.Response, body []byte, want int) {
	t.Helper()
	if resp.StatusCode != want {
		t.Fatalf("%s: status = %d, want %d: %s", step, resp.StatusCode, want, body)
	}
}

func decodeBody[T any](t *testing.T, step string, body []byte) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("%s: decode JSON %q: %v", step, body, err)
	}
	return out
}

type apiError struct {
	Error struct {
		Code    string   `json:"code"`
		Message string   `json:"message"`
		Details []string `json:"details"`
	} `json:"error"`
}

func decodeAPIError(t *testing.T, step string, body []byte) apiError {
	t.Helper()
	var env apiError
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("%s: decode error JSON %q: %v", step, body, err)
	}
	if env.Error.Code == "" || env.Error.Message == "" {
		t.Fatalf("%s: error response has no code or message: %s", step, body)
	}
	return env
}

// @e2e(WEB-RULE-001.S1#f0a5e60e, WEB-SEC-001.S1#52a84624)
func TestWebServeEndToEnd(t *testing.T) {
	env := setupWebEnv(t)
	if env.token != "e2e-review-secret-token" {
		t.Fatalf("configured review token = %q, want e2e-review-secret-token", env.token)
	}

	// Static UI assets.
	resp, body := env.sendJSON(t, http.MethodGet, "/", "", nil)
	expectStatus(t, "GET /", resp, body, http.StatusOK)
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("GET / Content-Type = %q", resp.Header.Get("Content-Type"))
	}
	if strings.Contains(string(body), env.token) {
		t.Fatal("index.html contains the review token")
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/assets/styles.css", "", nil)
	expectStatus(t, "GET styles.css", resp, body, http.StatusOK)
	if strings.Contains(string(body), env.token) {
		t.Fatal("styles.css contains the review token")
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/assets/app.js", "", nil)
	expectStatus(t, "GET app.js", resp, body, http.StatusOK)
	if strings.Contains(string(body), env.token) {
		t.Fatal("app.js contains the review token")
	}

	// Security checks over real HTTP.
	resp, body = env.sendRaw(t, http.MethodGet, "/api/overview", "evil.example", "", "", "", "")
	expectStatus(t, "GET overview evil host", resp, body, http.StatusForbidden)
	decodeAPIError(t, "evil host", body)

	resp, body = env.sendRaw(t, http.MethodPost, "/api/comments", "", "http://evil.example", "application/json", "", `{"target":"MDL-HASH-003","text":"x"}`)
	expectStatus(t, "cross-origin comment", resp, body, http.StatusForbidden)
	resp, body = env.sendRaw(t, http.MethodPost, "/api/comments", "", "null", "application/json", "", `{"target":"MDL-HASH-003","text":"x"}`)
	expectStatus(t, "null origin comment", resp, body, http.StatusForbidden)
	resp, body = env.sendRaw(t, http.MethodPost, "/api/comments", "", "", "text/plain", "", `{"target":"MDL-HASH-003","text":"x"}`)
	expectStatus(t, "non-JSON comment", resp, body, http.StatusUnsupportedMediaType)

	// Overview and rules.
	resp, body = env.sendJSON(t, http.MethodGet, "/api/overview", "", nil)
	expectStatus(t, "GET overview", resp, body, http.StatusOK)
	overview := decodeBody[v1.Overview](t, "overview", body)
	if overview.Domains == 0 || overview.Rules.Total == 0 || overview.Ingress == 0 || overview.Inbox.Total == 0 || overview.Decisions.Total == 0 {
		t.Fatalf("overview counts are incomplete: %+v", overview)
	}

	resp, body = env.sendJSON(t, http.MethodGet, "/api/rules", "", nil)
	expectStatus(t, "GET rules", resp, body, http.StatusOK)
	rules := decodeBody[[]v1.RuleSummary](t, "rules", body)
	if len(rules) == 0 {
		t.Fatal("GET /api/rules returned no rules")
	}
	for i := 1; i < len(rules); i++ {
		if rules[i-1].ID > rules[i].ID {
			t.Fatalf("rules are not sorted: %s before %s", rules[i-1].ID, rules[i].ID)
		}
	}
	const validateRule = "MDL-HASH-003"
	const rejectRule = "MDL-VAL-001"
	if !hasRule(rules, validateRule) || !hasRule(rules, rejectRule) {
		t.Fatalf("expected rules %s and %s in the list", validateRule, rejectRule)
	}

	resp, body = env.sendJSON(t, http.MethodGet, "/api/rules/"+validateRule, "", nil)
	expectStatus(t, "GET rule detail", resp, body, http.StatusOK)
	ruleDetail := decodeBody[v1.RuleDetail](t, "rule detail", body)
	if ruleDetail.ID != validateRule || ruleDetail.Statement == "" {
		t.Fatalf("rule detail = %+v", ruleDetail)
	}

	resp, body = env.sendJSON(t, http.MethodPost, "/api/rules/"+rejectRule+"/reject", env.token, map[string]string{"reason": ""})
	expectStatus(t, "reject without reason", resp, body, http.StatusUnprocessableEntity)
	rejectErr := decodeAPIError(t, "reject without reason", body)
	if len(rejectErr.Error.Details) == 0 {
		t.Fatalf("reject without reason has no details: %+v", rejectErr)
	}
	resp, body = env.sendJSON(t, http.MethodPost, "/api/rules/"+rejectRule+"/reject", env.token, map[string]string{"reason": "Needs rework."})
	expectStatus(t, "reject with reason", resp, body, http.StatusOK)
	rejected := decodeBody[v1.RuleDetail](t, "rejected rule", body)
	if rejected.Status != "draft" || rejected.ValidatedHash != "" || rejected.Fresh {
		t.Fatalf("rejected rule = %+v", rejected)
	}
	foundReason := false
	for _, comment := range rejected.Comments {
		if comment.Text == "Needs rework." && comment.Status == "open" && comment.Author == "human" {
			foundReason = true
		}
	}
	if !foundReason {
		t.Fatalf("reject reason not found in comments: %+v", rejected.Comments)
	}

	resp, body = env.sendJSON(t, http.MethodPost, "/api/rules/"+rejectRule+"/validate", "", nil)
	expectStatus(t, "validate without token", resp, body, http.StatusUnauthorized)
	decodeAPIError(t, "validate without token", body)

	resp, body = env.sendJSON(t, http.MethodPost, "/api/rules/"+rejectRule+"/validate", env.token, nil)
	expectStatus(t, "validate with token", resp, body, http.StatusOK)
	validated := decodeBody[v1.RuleDetail](t, "validated rule", body)
	if validated.Status != "validated" || !validated.Fresh || validated.ValidatedHash == "" || validated.GlossaryHash == "" {
		t.Fatalf("validated rule = %+v", validated)
	}

	// Ingress points.
	resp, body = env.sendJSON(t, http.MethodGet, "/api/ingresses", "", nil)
	expectStatus(t, "GET ingresses", resp, body, http.StatusOK)
	ingresses := decodeBody[[]v1.IngressSummary](t, "ingresses", body)
	if len(ingresses) == 0 {
		t.Fatal("GET /api/ingresses returned no ingress points")
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/api/ingresses/WEB-IN-001", "", nil)
	expectStatus(t, "GET ingress detail", resp, body, http.StatusOK)
	ingress := decodeBody[v1.IngressDetail](t, "ingress detail", body)
	if ingress.ID != "WEB-IN-001" || len(ingress.Rules) == 0 {
		t.Fatalf("ingress detail = %+v", ingress)
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/api/ingresses/NOPE-000", "", nil)
	expectStatus(t, "GET unknown ingress", resp, body, http.StatusNotFound)
	decodeAPIError(t, "unknown ingress", body)

	// Decision records.
	resp, body = env.sendJSON(t, http.MethodGet, "/api/decisions", "", nil)
	expectStatus(t, "GET decisions", resp, body, http.StatusOK)
	decisions := decodeBody[[]v1.DecisionSummary](t, "decisions", body)
	if len(decisions) == 0 {
		t.Fatal("GET /api/decisions returned no decisions")
	}
	resp, body = env.sendJSON(t, http.MethodPost, "/api/decisions", "", map[string]string{"kind": "adr", "title": "E2E architecture decision"})
	expectStatus(t, "create decision without token", resp, body, http.StatusUnauthorized)
	resp, body = env.sendJSON(t, http.MethodPost, "/api/decisions", env.token, map[string]string{"kind": "adr", "title": "E2E architecture decision"})
	expectStatus(t, "create decision", resp, body, http.StatusCreated)
	createdDecision := decodeBody[v1.Decision](t, "created decision", body)
	if !strings.HasPrefix(createdDecision.ID, "ADR-") || createdDecision.Status != "proposed" || createdDecision.SemanticHash == "" {
		t.Fatalf("created decision = %+v", createdDecision)
	}
	resp, body = env.sendJSON(t, http.MethodPost, "/api/decisions/"+createdDecision.ID+"/accept", "", nil)
	expectStatus(t, "accept without token", resp, body, http.StatusUnauthorized)
	resp, body = env.sendJSON(t, http.MethodPost, "/api/decisions/"+createdDecision.ID+"/accept", env.token, nil)
	expectStatus(t, "accept decision", resp, body, http.StatusOK)
	acceptedDecision := decodeBody[v1.Decision](t, "accepted decision", body)
	if acceptedDecision.Status != "accepted" || !acceptedDecision.Fresh || acceptedDecision.ValidatedHash != acceptedDecision.SemanticHash {
		t.Fatalf("accepted decision = %+v", acceptedDecision)
	}

	// Files: list, read, save with ETag, conflict.
	resp, body = env.sendJSON(t, http.MethodGet, "/api/files", "", nil)
	expectStatus(t, "GET files", resp, body, http.StatusOK)
	filesResponse := decodeBody[v1.FilesResponse](t, "files", body)
	filePath := "docs/specs/domains/model/rules/MDL-VAL-001.yaml"
	foundFile := false
	for _, entry := range filesResponse.Files {
		if entry.Path == filePath {
			foundFile = true
			if !entry.Editable {
				t.Fatal("tropis file is not editable")
			}
		}
	}
	if !foundFile {
		t.Fatalf("files list does not contain %s", filePath)
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/api/files/content?path="+url.QueryEscape(filePath), "", nil)
	expectStatus(t, "GET file content", resp, body, http.StatusOK)
	fileContent := decodeBody[v1.FileContent](t, "file content", body)
	if fileContent.ETag == "" || !fileContent.Editable || !strings.Contains(fileContent.Content, rejectRule) {
		t.Fatalf("file content = %+v", fileContent)
	}
	oldTitle := "title: Human validation writes mechanical fields only through the CLI"
	if !strings.Contains(fileContent.Content, oldTitle) {
		t.Fatalf("unexpected rule title in %s", filePath)
	}
	edited := strings.Replace(fileContent.Content, oldTitle, oldTitle+" (e2e)", 1)
	resp, body = env.sendJSON(t, http.MethodPut, "/api/files", "", map[string]string{
		"path": filePath, "content": edited, "etag": fileContent.ETag,
	})
	expectStatus(t, "save file without token", resp, body, http.StatusUnauthorized)
	resp, body = env.sendJSON(t, http.MethodPut, "/api/files", env.token, map[string]string{
		"path": filePath, "content": edited, "etag": fileContent.ETag,
	})
	expectStatus(t, "save file", resp, body, http.StatusOK)
	saved := decodeBody[v1.FileSaveResponse](t, "saved file", body)
	if saved.ETag == fileContent.ETag || !strings.Contains(saved.Content, "(e2e)") {
		t.Fatalf("saved file = %+v", saved)
	}
	resp, body = env.sendJSON(t, http.MethodPut, "/api/files", env.token, map[string]string{
		"path": filePath, "content": edited + "\n", "etag": fileContent.ETag,
	})
	expectStatus(t, "save file conflict", resp, body, http.StatusConflict)
	conflict := decodeAPIError(t, "save conflict", body)
	if conflict.Error.Code != "FILE_CONFLICT" {
		t.Fatalf("conflict code = %q", conflict.Error.Code)
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/api/files/content?path="+url.QueryEscape("../../etc/passwd"), "", nil)
	if resp.StatusCode != http.StatusForbidden && resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("traversal status = %d, want 403 or 400: %s", resp.StatusCode, body)
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/api/files/content?path="+url.QueryEscape(filePath), "", nil)
	expectStatus(t, "GET saved file content", resp, body, http.StatusOK)
	persisted := decodeBody[v1.FileContent](t, "persisted file", body)
	if !strings.Contains(persisted.Content, "(e2e)") {
		t.Fatalf("saved edit was not persisted")
	}

	// Inbox.
	resp, body = env.sendJSON(t, http.MethodGet, "/api/inbox", "", nil)
	expectStatus(t, "GET inbox", resp, body, http.StatusOK)
	inbox := decodeBody[[]v1.InboxItem](t, "inbox", body)
	if len(inbox) == 0 {
		t.Fatal("GET /api/inbox returned no items")
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/api/inbox?status=open&blocking=true", "", nil)
	expectStatus(t, "GET filtered inbox", resp, body, http.StatusOK)
	filtered := decodeBody[[]v1.InboxItem](t, "filtered inbox", body)
	for _, item := range filtered {
		if item.Status != "open" || !item.Blocking {
			t.Fatalf("filter returned non-matching item: %+v", item)
		}
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/api/inbox?blocking=maybe", "", nil)
	expectStatus(t, "GET inbox invalid blocking", resp, body, http.StatusBadRequest)
	resp, body = env.sendJSON(t, http.MethodPost, "/api/inbox", env.token, map[string]any{
		"kind": "question", "target": []string{"MDL-HASH-003"}, "blocking": true,
		"title": "E2E question", "text": "What does the rule require?",
	})
	expectStatus(t, "open inbox", resp, body, http.StatusCreated)
	opened := decodeBody[v1.InboxItem](t, "opened inbox", body)
	if opened.ID == "" || opened.Status != "open" || opened.OpenedBy != "human" || opened.AssignedTo != "human" || len(opened.Thread) != 1 {
		t.Fatalf("opened inbox = %+v", opened)
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/api/inbox/"+opened.ID, "", nil)
	expectStatus(t, "GET inbox item", resp, body, http.StatusOK)
	// Unauthenticated reply and resolve on blocking inbox item must be rejected with 401.
	resp, body = env.sendJSON(t, http.MethodPost, "/api/inbox/"+opened.ID+"/reply", "", map[string]string{"text": "Unauthorized answer."})
	expectStatus(t, "reply inbox without token", resp, body, http.StatusUnauthorized)
	resp, body = env.sendJSON(t, http.MethodPost, "/api/inbox/"+opened.ID+"/resolve", "", map[string]string{"action": "none"})
	expectStatus(t, "resolve inbox without token", resp, body, http.StatusUnauthorized)
	resp, body = env.sendJSON(t, http.MethodPost, "/api/inbox/"+opened.ID+"/reply", env.token, map[string]string{"text": "It requires validation."})
	expectStatus(t, "reply inbox", resp, body, http.StatusOK)
	replied := decodeBody[v1.InboxItem](t, "replied inbox", body)
	if replied.Status != "answered" || len(replied.Thread) != 2 || replied.Thread[1].Text != "It requires validation." {
		t.Fatalf("replied inbox = %+v", replied)
	}
	resp, body = env.sendJSON(t, http.MethodPost, "/api/inbox/"+opened.ID+"/resolve", env.token, map[string]string{"action": "none"})
	expectStatus(t, "resolve inbox", resp, body, http.StatusOK)
	resolved := decodeBody[v1.InboxItem](t, "resolved inbox", body)
	if resolved.Status != "resolved" || resolved.Resolution == nil || resolved.Resolution.Action != "none" || resolved.Resolution.Ref != "" {
		t.Fatalf("resolved inbox = %+v", resolved)
	}
	// Resolved inbox YAML with action:none must omit empty ref and pass tropis check.
	inboxYAMLBytes, err := os.ReadFile(filepath.Join(env.root, "docs", "specs", "inbox", opened.ID+".yaml"))
	if err != nil {
		t.Fatalf("read resolved inbox YAML: %v", err)
	}
	if strings.Contains(string(inboxYAMLBytes), "ref:") {
		t.Fatalf("resolved inbox YAML contains empty ref field:\n%s", string(inboxYAMLBytes))
	}
	checkMod, err := model.New(model.Deps{RepoRoot: env.root})
	if err != nil {
		t.Fatalf("model.New for check: %v", err)
	}
	checkRep, err := checkMod.Queries().Check(context.Background())
	if err != nil || !checkRep.OK {
		t.Fatalf("model check after action:none resolve: err=%v findings=%+v", err, checkRep)
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/api/inbox/INB-9999", "", nil)
	expectStatus(t, "GET unknown inbox", resp, body, http.StatusNotFound)

	// Comments.
	resp, body = env.sendJSON(t, http.MethodPost, "/api/comments", env.token, map[string]string{"target": validateRule, "text": "E2E comment"})
	expectStatus(t, "add comment", resp, body, http.StatusCreated)
	comment := decodeBody[v1.Comment](t, "added comment", body)
	if !strings.HasPrefix(comment.ID, "CMT-") || comment.Status != "open" || comment.Author != "human" || comment.Target != validateRule {
		t.Fatalf("comment = %+v", comment)
	}
	resp, body = env.sendJSON(t, http.MethodPost, "/api/comments/"+comment.ID+"/reply", env.token, map[string]string{"text": "E2E reply"})
	expectStatus(t, "reply comment", resp, body, http.StatusOK)
	repliedComment := decodeBody[v1.Comment](t, "replied comment", body)
	if len(repliedComment.Replies) != 1 || repliedComment.Replies[0].Text != "E2E reply" || repliedComment.Replies[0].By != "human" {
		t.Fatalf("replied comment = %+v", repliedComment)
	}
	resp, body = env.sendJSON(t, http.MethodPost, "/api/comments/"+comment.ID+"/resolve", env.token, map[string]string{"text": "Done"})
	expectStatus(t, "resolve comment", resp, body, http.StatusOK)
	resolvedComment := decodeBody[v1.Comment](t, "resolved comment", body)
	if resolvedComment.Status != "resolved" || len(resolvedComment.Replies) != 2 {
		t.Fatalf("resolved comment = %+v", resolvedComment)
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/api/comments?target="+url.QueryEscape(validateRule), "", nil)
	expectStatus(t, "GET comments", resp, body, http.StatusOK)
	_ = decodeBody[[]v1.Comment](t, "comments", body)
	resp, body = env.sendJSON(t, http.MethodPost, "/api/comments", env.token, map[string]string{
		"target": "file:" + filePath, "text": "File comment",
	})
	expectStatus(t, "add file comment", resp, body, http.StatusCreated)

	// Verification report is recomputed on demand.
	resp, body = env.sendJSON(t, http.MethodGet, "/api/verify", "", nil)
	expectStatus(t, "GET verify", resp, body, http.StatusOK)
	report := decodeBody[v1.VerificationReport](t, "verify", body)
	if report.Documents == nil {
		t.Fatalf("verification report documents = nil, want array: %s", body)
	}
	foundValidated := false
	for _, doc := range report.Documents {
		if doc.ID == validateRule {
			foundValidated = true
		}
	}
	if !foundValidated {
		t.Fatalf("verification report does not include validated rule %s", validateRule)
	}

	// Unknown routes return JSON 404.
	resp, body = env.sendJSON(t, http.MethodGet, "/api/does-not-exist", "", nil)
	expectStatus(t, "unknown route", resp, body, http.StatusNotFound)
	decodeAPIError(t, "unknown route", body)

	// Domains, implementation report and offline mermaid bundle work end to end.
	resp, body = env.sendJSON(t, http.MethodGet, "/api/domains", "", nil)
	expectStatus(t, "GET domains", resp, body, http.StatusOK)
	domains := decodeBody[[]v1.DomainSummary](t, "domains", body)
	if len(domains) == 0 {
		t.Fatal("GET /api/domains returned no domains")
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/api/domains/"+url.PathEscape(domains[0].Domain), "", nil)
	expectStatus(t, "GET domain detail", resp, body, http.StatusOK)
	domDetail := decodeBody[v1.DomainDetail](t, "domain detail", body)
	if domDetail.Domain != domains[0].Domain {
		t.Fatalf("domain detail = %+v", domDetail)
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/api/report", "", nil)
	expectStatus(t, "GET report", resp, body, http.StatusOK)
	mapping := decodeBody[v1.MappingReport](t, "mapping report", body)
	if len(mapping.Rules) == 0 {
		t.Fatal("GET /api/report returned no rules")
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/assets/mermaid.min.js", "", nil)
	expectStatus(t, "GET mermaid.min.js", resp, body, http.StatusOK)
	if len(body) < 1000 {
		t.Fatalf("mermaid.min.js unexpectedly small: %d bytes", len(body))
	}
}

func hasRule(rules []v1.RuleSummary, id string) bool {
	for _, rule := range rules {
		if rule.ID == id {
			return true
		}
	}
	return false
}

func TestWebServeNoTokenEndToEnd(t *testing.T) {
	src := sourceRoot(t)
	temp := t.TempDir()
	copyTree(t, filepath.Join(src, "docs", "specs"), filepath.Join(temp, "docs", "specs"))
	configData, err := os.ReadFile(filepath.Join(src, ".tropis.yaml"))
	if err != nil {
		t.Fatalf("read .tropis.yaml: %v", err)
	}
	if err := os.WriteFile(filepath.Join(temp, ".tropis.yaml"), configData, 0o644); err != nil {
		t.Fatalf("write .tropis.yaml: %v", err)
	}

	modelMod, err := model.New(model.Deps{RepoRoot: temp})
	if err != nil {
		t.Fatalf("model.New: %v", err)
	}
	reviewMod, err := review.New(review.Deps{Model: modelMod.Queries(), ModelCommands: modelMod.Commands()})
	if err != nil {
		t.Fatalf("review.New: %v", err)
	}
	traceMod, err := traceability.New(traceability.Deps{RepoRoot: temp, Model: modelMod.Queries()})
	if err != nil {
		t.Fatalf("traceability.New: %v", err)
	}
	webMod, err := web.New(web.Deps{
		RepoRoot:       temp,
		Model:          modelMod.Queries(),
		Review:         reviewMod.Queries(),
		ReviewCommands: reviewMod.Commands(),
		Verify:         traceMod.Queries(),
	})
	if err != nil {
		t.Fatalf("web.New: %v", err)
	}

	// Non-loopback with --no-token and --no-token + --token must fail immediately.
	if err := webMod.Serve(context.Background(), webdomain.ServeInput{Addr: "0.0.0.0:0", NoToken: true}); err == nil {
		t.Fatal("Serve(0.0.0.0:0, NoToken: true) succeeded, want error")
	}
	if err := webMod.Serve(context.Background(), webdomain.ServeInput{Addr: "127.0.0.1:0", Token: "secret", NoToken: true}); err == nil {
		t.Fatal("Serve(127.0.0.1:0, Token + NoToken) succeeded, want error")
	}

	// Default loopback (no --token, no --no-token) allows review mutations without a Bearer token.
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan readyInfo, 1)
	done := make(chan error, 1)
	go func() {
		done <- webMod.Serve(ctx, webdomain.ServeInput{
			Addr:    "127.0.0.1:0",
			OnReady: func(u, tok string) { ready <- readyInfo{url: u, token: tok} },
		})
	}()

	var info readyInfo
	select {
	case info = <-ready:
	case err := <-done:
		t.Fatalf("server exited early: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for --no-token server")
	}
	t.Cleanup(func() {
		cancel()
		<-done
	})
	if info.token != "" {
		t.Fatalf("OnReady token = %q, want empty in --no-token mode", info.token)
	}

	env := &webEnv{baseURL: info.url, client: &http.Client{Timeout: 5 * time.Second}}
	resp, body := env.sendJSON(t, http.MethodGet, "/api/rules", "", nil)
	expectStatus(t, "GET rules", resp, body, http.StatusOK)
	if got := resp.Header.Get("X-Tropis-Review-Auth"); got != "none" {
		t.Fatalf("X-Tropis-Review-Auth = %q, want none", got)
	}
	rules := decodeBody[[]v1.RuleSummary](t, "rules", body)
	if len(rules) == 0 {
		t.Fatal("no rules returned")
	}
	resp, body = env.sendJSON(t, http.MethodPost, "/api/rules/"+rules[0].ID+"/validate", "", map[string]any{})
	expectStatus(t, "validate rule without token", resp, body, http.StatusOK)
	validated := decodeBody[v1.RuleDetail](t, "validated rule", body)
	if validated.Status != "validated" {
		t.Fatalf("status = %q, want validated", validated.Status)
	}
}

// @integration(WEB-SRV-001.S2#ad968288, WEB-ADR-001.S2#f3e5ee50, WEB-ADR-001.S3#bf5c2e57, WEB-CMT-001.S4#f5432174, WEB-FILE-001.S3#4f0f14f7, WEB-FILE-001.S5#977ee727, WEB-INB-001.S3#9af7bebf, WEB-INB-001.E1#17ce08ee, WEB-SEC-004.S1#f31bb7c1, WEB-SEC-004.S2#1579e397)
func TestWebServeExternalEditsAndIntegrationScenarios(t *testing.T) {
	env := setupWebEnv(t)

	// WEB-SRV-001.S2: External edit to a rule YAML file is reflected without restarting the server.
	ruleRel := "docs/specs/domains/model/rules/MDL-VAL-001.yaml"
	ruleDiskPath := filepath.Join(env.root, filepath.FromSlash(ruleRel))
	origBytes, err := os.ReadFile(ruleDiskPath)
	if err != nil {
		t.Fatalf("read rule on disk: %v", err)
	}
	oldTitle := "title: Human validation writes mechanical fields only through the CLI"
	newTitle := "title: Human validation writes mechanical fields only through the CLI (external edit)"
	if !strings.Contains(string(origBytes), oldTitle) {
		t.Fatalf("unexpected title in %s", ruleRel)
	}
	editedBytes := []byte(strings.Replace(string(origBytes), oldTitle, newTitle, 1))
	if err := os.WriteFile(ruleDiskPath, editedBytes, 0o644); err != nil {
		t.Fatalf("write external rule edit: %v", err)
	}
	resp, body := env.sendJSON(t, http.MethodGet, "/api/rules/MDL-VAL-001", "", nil)
	expectStatus(t, "GET externally edited rule", resp, body, http.StatusOK)
	reloadedRule := decodeBody[v1.RuleDetail](t, "reloaded rule", body)
	if !strings.Contains(reloadedRule.Title, "(external edit)") {
		t.Fatalf("external edit not reflected without restart: title = %q", reloadedRule.Title)
	}

	// WEB-FILE-001.S3 & WEB-SEC-001.S2: Removing required statement fails with 422 and keeps file byte-identical.
	resp, body = env.sendJSON(t, http.MethodGet, "/api/files/content?path="+url.QueryEscape(ruleRel), "", nil)
	expectStatus(t, "GET rule file content", resp, body, http.StatusOK)
	fc := decodeBody[v1.FileContent](t, "rule file content", body)
	beforeBadSave, err := os.ReadFile(ruleDiskPath)
	if err != nil {
		t.Fatalf("read before bad save: %v", err)
	}
	withoutStatement := strings.Replace(fc.Content, "statement:", "removed_statement:", 1)
	resp, body = env.sendJSON(t, http.MethodPut, "/api/files", env.token, map[string]string{
		"path": ruleRel, "content": withoutStatement, "etag": fc.ETag,
	})
	expectStatus(t, "save rule without statement", resp, body, http.StatusUnprocessableEntity)
	badErr := decodeAPIError(t, "save without statement", body)
	if len(badErr.Error.Details) == 0 {
		t.Fatalf("422 error has no details: %+v", badErr)
	}
	afterBadSave, err := os.ReadFile(ruleDiskPath)
	if err != nil {
		t.Fatalf("read after bad save: %v", err)
	}
	if !bytes.Equal(beforeBadSave, afterBadSave) {
		t.Fatal("file changed on disk after schema validation failure")
	}

	// WEB-FILE-001.S5: Draft rule save setting status=validated and validated_hash is refused with 422.
	resp, body = env.sendJSON(t, http.MethodPost, "/api/rules/MDL-VAL-001/reject", env.token, map[string]string{"reason": "Draft for mechanical test."})
	expectStatus(t, "reject rule to draft", resp, body, http.StatusOK)
	resp, body = env.sendJSON(t, http.MethodGet, "/api/files/content?path="+url.QueryEscape(ruleRel), "", nil)
	expectStatus(t, "GET draft rule file", resp, body, http.StatusOK)
	draftFC := decodeBody[v1.FileContent](t, "draft rule file", body)
	beforeMech, err := os.ReadFile(ruleDiskPath)
	if err != nil {
		t.Fatalf("read draft rule before mechanical edit: %v", err)
	}
	mechEdit := strings.Replace(draftFC.Content, "status: draft", "status: validated\nvalidated_hash: aaaaaaaa", 1)
	resp, body = env.sendJSON(t, http.MethodPut, "/api/files", env.token, map[string]string{
		"path": ruleRel, "content": mechEdit, "etag": draftFC.ETag,
	})
	expectStatus(t, "save draft rule with mechanical edits", resp, body, http.StatusUnprocessableEntity)
	decodeAPIError(t, "mechanical edit", body)
	afterMech, err := os.ReadFile(ruleDiskPath)
	if err != nil {
		t.Fatalf("read draft rule after mechanical edit: %v", err)
	}
	if !bytes.Equal(beforeMech, afterMech) {
		t.Fatal("draft rule changed on disk after mechanical field refusal")
	}

	// WEB-ADR-001.S2: Rejecting a proposed ADR records status=rejected and adds reason as an open comment.
	resp, body = env.sendJSON(t, http.MethodPost, "/api/decisions", env.token, map[string]string{"kind": "adr", "title": "Decision to reject"})
	expectStatus(t, "create ADR for rejection", resp, body, http.StatusCreated)
	decToReject := decodeBody[v1.Decision](t, "ADR to reject", body)
	resp, body = env.sendJSON(t, http.MethodPost, "/api/decisions/"+decToReject.ID+"/reject", env.token, map[string]string{"reason": "Needs alternatives analysis."})
	expectStatus(t, "reject ADR", resp, body, http.StatusOK)
	rejectedDec := decodeBody[v1.Decision](t, "rejected ADR", body)
	if rejectedDec.Status != "rejected" {
		t.Fatalf("rejected decision status = %q, want rejected", rejectedDec.Status)
	}
	foundADRReason := false
	for _, c := range rejectedDec.Comments {
		if c.Text == "Needs alternatives analysis." && c.Status == "open" && c.Author == "human" {
			foundADRReason = true
		}
	}
	if !foundADRReason {
		t.Fatalf("ADR rejection reason not found as open comment: %+v", rejectedDec.Comments)
	}

	// WEB-ADR-001.S3 & WEB-CMT-001.S4: Accepted ADR edited via file save returns to proposed (fresh=false); comment targets ADR ID.
	resp, body = env.sendJSON(t, http.MethodPost, "/api/decisions", env.token, map[string]string{"kind": "adr", "title": "Decision to accept and edit"})
	expectStatus(t, "create ADR to accept", resp, body, http.StatusCreated)
	decToAccept := decodeBody[v1.Decision](t, "ADR to accept", body)
	resp, body = env.sendJSON(t, http.MethodPost, "/api/decisions/"+decToAccept.ID+"/accept", env.token, nil)
	expectStatus(t, "accept ADR", resp, body, http.StatusOK)

	adrFileRel := "docs/specs/decisions/" + decToAccept.ID + ".yaml"
	resp, body = env.sendJSON(t, http.MethodGet, "/api/files/content?path="+url.QueryEscape(adrFileRel), "", nil)
	expectStatus(t, "GET accepted ADR file", resp, body, http.StatusOK)
	adrFC := decodeBody[v1.FileContent](t, "accepted ADR file", body)
	editedADR := strings.Replace(adrFC.Content, "decision:", "decision: Updated architectural choice.\n#", 1)
	if editedADR == adrFC.Content {
		t.Fatalf("ADR file did not contain decision field: %s", adrFC.Content)
	}
	// Replace the decision value cleanly line-by-line so YAML remains valid.
	lines := strings.Split(adrFC.Content, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "decision:") {
			lines[i] = "decision: Updated architectural decision text."
			break
		}
	}
	editedADR = strings.Join(lines, "\n")
	resp, body = env.sendJSON(t, http.MethodPut, "/api/files", env.token, map[string]string{
		"path": adrFileRel, "content": editedADR, "etag": adrFC.ETag,
	})
	expectStatus(t, "save edited accepted ADR", resp, body, http.StatusOK)

	resp, body = env.sendJSON(t, http.MethodGet, "/api/decisions/"+decToAccept.ID, "", nil)
	expectStatus(t, "GET reopened ADR", resp, body, http.StatusOK)
	reopenedADR := decodeBody[v1.Decision](t, "reopened ADR", body)
	if reopenedADR.Status != "proposed" || reopenedADR.Fresh {
		t.Fatalf("edited accepted ADR = status:%q fresh:%v, want proposed/false", reopenedADR.Status, reopenedADR.Fresh)
	}

	resp, body = env.sendJSON(t, http.MethodPost, "/api/comments", env.token, map[string]string{
		"target": decToAccept.ID, "text": "Comment on decision record",
	})
	expectStatus(t, "add comment on ADR", resp, body, http.StatusCreated)
	resp, body = env.sendJSON(t, http.MethodGet, "/api/decisions/"+decToAccept.ID, "", nil)
	expectStatus(t, "GET ADR with comment", resp, body, http.StatusOK)
	adrWithComment := decodeBody[v1.Decision](t, "ADR with comment", body)
	foundADRComment := false
	for _, c := range adrWithComment.Comments {
		if c.Target == decToAccept.ID && c.Text == "Comment on decision record" {
			foundADRComment = true
		}
	}
	if !foundADRComment {
		t.Fatalf("comment targeting %s not returned in decision view: %+v", decToAccept.ID, adrWithComment.Comments)
	}

	// WEB-INB-001.S3 & WEB-INB-001.E1: Resolve answered inbox item with rule_updated + ref; closed item refuses reply/resolve.
	resp, body = env.sendJSON(t, http.MethodPost, "/api/inbox", env.token, map[string]any{
		"kind": "question", "target": []string{"MDL-HASH-003"}, "blocking": false,
		"title": "Resolve rule_updated test", "text": "Should we update the rule?",
	})
	expectStatus(t, "open inbox for rule_updated", resp, body, http.StatusCreated)
	inb := decodeBody[v1.InboxItem](t, "opened inbox", body)
	resp, body = env.sendJSON(t, http.MethodPost, "/api/inbox/"+inb.ID+"/reply", env.token, map[string]string{"text": "Yes, update MDL-HASH-003."})
	expectStatus(t, "reply inbox", resp, body, http.StatusOK)
	resp, body = env.sendJSON(t, http.MethodPost, "/api/inbox/"+inb.ID+"/resolve", env.token, map[string]string{
		"action": "rule_updated", "ref": "MDL-HASH-003",
	})
	expectStatus(t, "resolve inbox with rule_updated", resp, body, http.StatusOK)
	resolvedInb := decodeBody[v1.InboxItem](t, "resolved inbox", body)
	if resolvedInb.Status != "resolved" || resolvedInb.Resolution == nil ||
		resolvedInb.Resolution.Action != "rule_updated" || resolvedInb.Resolution.Ref != "MDL-HASH-003" {
		t.Fatalf("resolved inbox = %+v", resolvedInb)
	}
	resp, body = env.sendJSON(t, http.MethodPost, "/api/inbox/"+inb.ID+"/reply", env.token, map[string]string{"text": "After close"})
	if resp.StatusCode != http.StatusConflict && resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("reply to resolved inbox status = %d, want 409 or 422: %s", resp.StatusCode, body)
	}
	decodeAPIError(t, "reply resolved inbox", body)

	// WEB-SEC-001.S3: Two concurrent HTTP mutations to the same comment both succeed with neither update lost.
	resp, body = env.sendJSON(t, http.MethodPost, "/api/comments", env.token, map[string]string{
		"target": "MDL-HASH-003", "text": "Concurrent test comment",
	})
	expectStatus(t, "create comment for concurrency test", resp, body, http.StatusCreated)
	concComment := decodeBody[v1.Comment](t, "concurrent comment", body)

	var wg sync.WaitGroup
	errs := make([]error, 2)
	statuses := make([]int, 2)
	for i, text := range []string{"reply-one", "reply-two"} {
		wg.Add(1)
		go func(idx int, msg string) {
			defer wg.Done()
			req, err := http.NewRequest(http.MethodPost, env.baseURL+"/api/comments/"+concComment.ID+"/reply", strings.NewReader(`{"text":"`+msg+`"}`))
			if err != nil {
				errs[idx] = err
				return
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+env.token)
			r, err := env.client.Do(req)
			if err != nil {
				errs[idx] = err
				return
			}
			defer r.Body.Close()
			_, _ = io.ReadAll(r.Body)
			statuses[idx] = r.StatusCode
		}(i, text)
	}
	wg.Wait()
	for i := 0; i < 2; i++ {
		if errs[i] != nil || statuses[i] != http.StatusOK {
			t.Fatalf("concurrent reply %d: status=%d err=%v", i, statuses[i], errs[i])
		}
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/api/comments?target=MDL-HASH-003", "", nil)
	expectStatus(t, "GET comments after concurrent replies", resp, body, http.StatusOK)
	allComments := decodeBody[[]v1.Comment](t, "comments after concurrent replies", body)
	var finalComment *v1.Comment
	for i := range allComments {
		if allComments[i].ID == concComment.ID {
			finalComment = &allComments[i]
			break
		}
	}
	if finalComment == nil || len(finalComment.Replies) != 2 {
		t.Fatalf("expected 2 preserved replies, got %+v", finalComment)
	}
}
