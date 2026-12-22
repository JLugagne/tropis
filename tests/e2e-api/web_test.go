package e2eapi_test

import (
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
			Addr: "127.0.0.1:0",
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

func TestWebServeEndToEnd(t *testing.T) {
	env := setupWebEnv(t)
	if len(env.token) != 64 {
		t.Fatalf("generated review token length = %d, want 64", len(env.token))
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
	if ruleDetail.ID != validateRule || ruleDetail.Statement == "" || ruleDetail.Status != "draft" {
		t.Fatalf("rule detail = %+v", ruleDetail)
	}

	resp, body = env.sendJSON(t, http.MethodPost, "/api/rules/"+validateRule+"/validate", "", nil)
	expectStatus(t, "validate without token", resp, body, http.StatusUnauthorized)
	decodeAPIError(t, "validate without token", body)

	resp, body = env.sendJSON(t, http.MethodPost, "/api/rules/"+validateRule+"/validate", env.token, nil)
	expectStatus(t, "validate with token", resp, body, http.StatusOK)
	validated := decodeBody[v1.RuleDetail](t, "validated rule", body)
	if validated.Status != "validated" || !validated.Fresh || validated.ValidatedHash == "" || validated.GlossaryHash == "" {
		t.Fatalf("validated rule = %+v", validated)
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
	expectStatus(t, "save file", resp, body, http.StatusOK)
	saved := decodeBody[v1.FileSaveResponse](t, "saved file", body)
	if saved.ETag == fileContent.ETag || !strings.Contains(saved.Content, "(e2e)") {
		t.Fatalf("saved file = %+v", saved)
	}
	resp, body = env.sendJSON(t, http.MethodPut, "/api/files", "", map[string]string{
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
	resp, body = env.sendJSON(t, http.MethodPost, "/api/inbox", "", map[string]any{
		"kind": "question", "target": []string{"MDL-HASH-003"}, "blocking": false,
		"title": "E2E question", "text": "What does the rule require?",
	})
	expectStatus(t, "open inbox", resp, body, http.StatusCreated)
	opened := decodeBody[v1.InboxItem](t, "opened inbox", body)
	if opened.ID == "" || opened.Status != "open" || opened.OpenedBy != "human" || opened.AssignedTo != "human" || len(opened.Thread) != 1 {
		t.Fatalf("opened inbox = %+v", opened)
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/api/inbox/"+opened.ID, "", nil)
	expectStatus(t, "GET inbox item", resp, body, http.StatusOK)
	resp, body = env.sendJSON(t, http.MethodPost, "/api/inbox/"+opened.ID+"/reply", "", map[string]string{"text": "It requires validation."})
	expectStatus(t, "reply inbox", resp, body, http.StatusOK)
	replied := decodeBody[v1.InboxItem](t, "replied inbox", body)
	if replied.Status != "answered" || len(replied.Thread) != 2 || replied.Thread[1].Text != "It requires validation." {
		t.Fatalf("replied inbox = %+v", replied)
	}
	resp, body = env.sendJSON(t, http.MethodPost, "/api/inbox/"+opened.ID+"/resolve", "", map[string]string{"action": "none"})
	expectStatus(t, "resolve inbox", resp, body, http.StatusOK)
	resolved := decodeBody[v1.InboxItem](t, "resolved inbox", body)
	if resolved.Status != "resolved" || resolved.Resolution == nil || resolved.Resolution.Action != "none" {
		t.Fatalf("resolved inbox = %+v", resolved)
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/api/inbox/INB-9999", "", nil)
	expectStatus(t, "GET unknown inbox", resp, body, http.StatusNotFound)

	// Comments.
	resp, body = env.sendJSON(t, http.MethodPost, "/api/comments", "", map[string]string{"target": validateRule, "text": "E2E comment"})
	expectStatus(t, "add comment", resp, body, http.StatusCreated)
	comment := decodeBody[v1.Comment](t, "added comment", body)
	if !strings.HasPrefix(comment.ID, "CMT-") || comment.Status != "open" || comment.Author != "human" || comment.Target != validateRule {
		t.Fatalf("comment = %+v", comment)
	}
	resp, body = env.sendJSON(t, http.MethodPost, "/api/comments/"+comment.ID+"/reply", "", map[string]string{"text": "E2E reply"})
	expectStatus(t, "reply comment", resp, body, http.StatusOK)
	repliedComment := decodeBody[v1.Comment](t, "replied comment", body)
	if len(repliedComment.Replies) != 1 || repliedComment.Replies[0].Text != "E2E reply" || repliedComment.Replies[0].By != "human" {
		t.Fatalf("replied comment = %+v", repliedComment)
	}
	resp, body = env.sendJSON(t, http.MethodPost, "/api/comments/"+comment.ID+"/resolve", "", map[string]string{"text": "Done"})
	expectStatus(t, "resolve comment", resp, body, http.StatusOK)
	resolvedComment := decodeBody[v1.Comment](t, "resolved comment", body)
	if resolvedComment.Status != "resolved" || len(resolvedComment.Replies) != 2 {
		t.Fatalf("resolved comment = %+v", resolvedComment)
	}
	resp, body = env.sendJSON(t, http.MethodGet, "/api/comments?target="+url.QueryEscape(validateRule), "", nil)
	expectStatus(t, "GET comments", resp, body, http.StatusOK)
	_ = decodeBody[[]v1.Comment](t, "comments", body)
	resp, body = env.sendJSON(t, http.MethodPost, "/api/comments", "", map[string]string{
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
}

func hasRule(rules []v1.RuleSummary, id string) bool {
	for _, rule := range rules {
		if rule.ID == id {
			return true
		}
	}
	return false
}
