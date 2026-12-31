package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JLugagne/tropis/internal/web/domain"
	webhttp "github.com/JLugagne/tropis/internal/web/inbound/http"
)

type mermaidPoCApp struct {
	*stubApp
	interaction string
}

func (p *mermaidPoCApp) Overview(context.Context) (*domain.Overview, error) {
	return &domain.Overview{}, nil
}

func (p *mermaidPoCApp) GetRule(context.Context, string) (*domain.RuleDetail, error) {
	return &domain.RuleDetail{
		ID:          "MDL-POC-001",
		Domain:      "model",
		Title:       "POC rule",
		Status:      "draft",
		Rev:         1,
		Fresh:       true,
		Statement:   "POC statement.",
		Interaction: p.interaction,
	}, nil
}

func (p *mermaidPoCApp) ListComments(context.Context, domain.CommentFilter) ([]domain.Comment, error) {
	return nil, nil
}

const mermaidPoCChromeScript = `
const url = process.argv[2];
const port = process.argv[3];
(async () => {
  const target = await (await fetch('http://127.0.0.1:' + port + '/json/new?about:blank', { method: 'PUT' })).json();
  const ws = new WebSocket(target.webSocketDebuggerUrl);
  let id = 0;
  const pending = new Map();
  function send(method, params) {
    return new Promise((resolve, reject) => {
      const i = ++id;
      pending.set(i, { resolve, reject });
      ws.send(JSON.stringify({ id: i, method, params: params || {} }));
    });
  }
  ws.onmessage = (ev) => {
    const msg = JSON.parse(ev.data);
    if (msg.id && pending.has(msg.id)) {
      const p = pending.get(msg.id);
      pending.delete(msg.id);
      if (msg.error) p.reject(new Error(JSON.stringify(msg.error)));
      else p.resolve(msg.result);
    }
  };
  await new Promise((resolve) => { ws.onopen = resolve; });
  await send('Page.enable');
  await send('Runtime.enable');
  await send('Page.addScriptToEvaluateOnNewDocument', {
    source: "window.__pocViolations=[];document.addEventListener('securitypolicyviolation',function(e){window.__pocViolations.push(e.violatedDirective)});"
  });
  await send('Page.navigate', { url: url + '#/rules/MDL-POC-001' });
  await new Promise((r) => setTimeout(r, 4500));
  const result = await send('Runtime.evaluate', {
    expression: "JSON.stringify((function () {\n      var stage = document.querySelector('[data-m-stage=\"rule-interaction\"]');\n      var svg = stage ? stage.querySelector('svg') : null;\n      var sanitized = typeof window.tropisSanitizeMermaidSvg === 'function'\n        ? window.tropisSanitizeMermaidSvg('<svg xmlns=\"http://www.w3.org/2000/svg\"><style>body{background-color:rgb(9,9,9)}</style><foreignObject><div id=\"xss\">x</div></foreignObject><script>window.__xss=1</script><rect id=\"ok\" onload=\"window.__xss=1\" width=\"1\" height=\"1\"/></svg>')\n        : '';\n      return {\n        svgRendered: !!svg,\n        mermaidVersion: svg ? svg.getAttribute('data-mermaid-version') : null,\n        injected: !!document.getElementById('poc-injected'),\n        imgInjected: !!document.getElementById('poc-img'),\n        styleInsideStage: stage ? stage.querySelectorAll('style').length : -1,\n        foreignObjectInsideStage: stage ? stage.querySelectorAll('foreignObject').length : -1,\n        bg: getComputedStyle(document.body).backgroundColor,\n        inlineFired: document.body.dataset.pocXss === 'yes',\n        violations: window.__pocViolations || [],\n        sanitizerRemovedStyle: sanitized.indexOf('<style') === -1,\n        sanitizerRemovedForeignObject: sanitized.indexOf('foreignObject') === -1,\n        sanitizerRemovedScript: sanitized.indexOf('<script') === -1,\n        sanitizerRemovedEventAttr: sanitized.indexOf('onload') === -1,\n        sanitizerKeptSafeRect: sanitized.indexOf('id=\"ok\"') !== -1\n      };\n    })())",
    returnByValue: true
  });
  console.log(result.result.value);
  ws.close();
  process.exit(0);
})().catch((err) => { console.error(err && err.stack ? err.stack : String(err)); process.exit(1); });
`

type mermaidPoCResult struct {
	SVGRendered                bool     `json:"svgRendered"`
	MermaidVersion             string   `json:"mermaidVersion"`
	Injected                   bool     `json:"injected"`
	ImgInjected                bool     `json:"imgInjected"`
	StyleInsideStage           int      `json:"styleInsideStage"`
	ForeignObjectInsideStage   int      `json:"foreignObjectInsideStage"`
	BG                         string   `json:"bg"`
	InlineFired                bool     `json:"inlineFired"`
	Violations                 []string `json:"violations"`
	SanitizerRemovedStyle      bool     `json:"sanitizerRemovedStyle"`
	SanitizerRemovedForeignObj bool     `json:"sanitizerRemovedForeignObject"`
	SanitizerRemovedScript     bool     `json:"sanitizerRemovedScript"`
	SanitizerRemovedEventAttr  bool     `json:"sanitizerRemovedEventAttr"`
	SanitizerKeptSafeRect      bool     `json:"sanitizerKeptSafeRect"`
}

func findChromeForMermaidTest(t *testing.T) string {
	t.Helper()
	for _, name := range []string{"google-chrome", "chromium", "chromium-browser"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	t.Skip("chrome/chromium is required for the Mermaid browser regression test")
	return ""
}

// TestMermaidInteractionDoesNotInjectHTMLOrCSS renders an attacker-controlled
// rule interaction with the bundled Mermaid 13 + DOMPurify assets and confirms
// the label cannot inject HTML elements, CSS rules or event handlers.
func TestMermaidInteractionDoesNotInjectHTMLOrCSS(t *testing.T) {
	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is required for the Mermaid browser regression test")
	}
	chromePath := findChromeForMermaidTest(t)

	_, thisFile, _, _ := runtime.Caller(0)
	assetsDir := filepath.Join(filepath.Dir(thisFile), "..", "..", "assets")

	app := &mermaidPoCApp{
		stubApp: &stubApp{},
		interaction: "sequenceDiagram\n" +
			"    Alice->>Bob: $$x$$<style>body{background-color:rgb(1,2,3)}</style><div id=\"poc-injected\">HTML-INJECTED</div><img src=x id=\"poc-img\" onerror=\"document.body.dataset.pocXss='yes'\">",
	}
	handler := webhttp.SetupRouter(app, os.DirFS(assetsDir), loopbackConfig("tok"))
	srv := httptest.NewServer(handler)
	defer srv.Close()

	profileDir, err := os.MkdirTemp("", "tropis-mermaid-chrome-")
	if err != nil {
		t.Fatalf("create chrome profile directory: %v", err)
	}
	var chromeLog bytes.Buffer
	cmd := exec.Command(chromePath,
		"--headless=new",
		"--no-sandbox",
		"--disable-gpu",
		"--disable-dev-shm-usage",
		"--no-first-run",
		"--no-default-browser-check",
		"--remote-debugging-port=0",
		"--user-data-dir="+profileDir,
		"about:blank",
	)
	cmd.Stdout = &chromeLog
	cmd.Stderr = &chromeLog
	if err := cmd.Start(); err != nil {
		t.Fatalf("start chrome: %v", err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	chromeExited := false
	defer func() {
		_ = cmd.Process.Kill()
		if !chromeExited {
			select {
			case <-exited:
			case <-time.After(5 * time.Second):
			}
		}
		for range 20 {
			if err := os.RemoveAll(profileDir); err == nil {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		_ = os.RemoveAll(profileDir)
	}()

	port := 0
	deadline := time.Now().Add(30 * time.Second)
	for port == 0 {
		data, readErr := os.ReadFile(filepath.Join(profileDir, "DevToolsActivePort"))
		if readErr == nil {
			firstLine, _, _ := strings.Cut(string(data), "\n")
			if parsed, parseErr := strconv.Atoi(strings.TrimSpace(firstLine)); parseErr == nil && parsed > 0 {
				port = parsed
				break
			}
		}
		select {
		case exitErr := <-exited:
			chromeExited = true
			t.Fatalf("chrome exited before devtools started: %v\n%s", exitErr, chromeLog.String())
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("chrome devtools endpoint did not start: %v\n%s", readErr, chromeLog.String())
		}
		time.Sleep(100 * time.Millisecond)
	}

	deadline = time.Now().Add(15 * time.Second)
	for {
		resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/json/version", port))
		if err == nil {
			_ = resp.Body.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("chrome devtools endpoint did not answer: %v\n%s", err, chromeLog.String())
		}
		time.Sleep(100 * time.Millisecond)
	}

	scriptPath := filepath.Join(t.TempDir(), "mermaid-regression.mjs")
	if err := os.WriteFile(scriptPath, []byte(mermaidPoCChromeScript), 0o600); err != nil {
		t.Fatalf("write cdp script: %v", err)
	}
	out, err := exec.Command(nodePath, scriptPath, srv.URL, fmt.Sprintf("%d", port)).CombinedOutput()
	if err != nil {
		t.Fatalf("run browser regression test: %v\n%s", err, out)
	}

	var res mermaidPoCResult
	line := strings.TrimSpace(string(out))
	if err := json.Unmarshal([]byte(line), &res); err != nil {
		t.Fatalf("decode browser result %q: %v", out, err)
	}
	if !res.SVGRendered {
		t.Fatalf("expected Mermaid sequence diagram SVG to render, got %+v", res)
	}
	if res.MermaidVersion != "13.0.0" {
		t.Fatalf("expected bundled Mermaid 13.0.0, got %q", res.MermaidVersion)
	}
	if res.Injected || res.ImgInjected {
		t.Fatalf("interaction payload injected HTML elements into the trusted page: %+v", res)
	}
	if res.StyleInsideStage != 0 || res.ForeignObjectInsideStage != 0 {
		t.Fatalf("interaction payload left style/foreignObject inside rendered stage: %+v", res)
	}
	if res.BG == "rgb(1, 2, 3)" || res.BG == "rgb(9, 9, 9)" {
		t.Fatalf("interaction payload changed page CSS background: %+v", res)
	}
	if res.InlineFired {
		t.Fatalf("inline event handler fired: %+v", res)
	}
	if !res.SanitizerRemovedStyle || !res.SanitizerRemovedForeignObj || !res.SanitizerRemovedScript || !res.SanitizerRemovedEventAttr || !res.SanitizerKeptSafeRect {
		t.Fatalf("DOMPurify SVG sanitizer config did not strip unsafe markup while keeping safe SVG: %+v", res)
	}
}
