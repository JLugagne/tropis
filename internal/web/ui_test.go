package web

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// @test(WEB-SRV-001.S3#9933c103)
func TestEmbeddedAssetsRequireNoExternalResources(t *testing.T) {
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		t.Fatalf("fs.Sub(assets): %v", err)
	}

	required := []string{"index.html", "styles.css", "app.js", "favicon.svg", "mermaid.min.js", "purify.min.js"}
	for _, name := range required {
		data, err := fs.ReadFile(sub, name)
		if err != nil {
			t.Fatalf("missing embedded asset %s: %v", name, err)
		}
		if len(data) == 0 {
			t.Fatalf("embedded asset %s is empty", name)
		}
	}

	indexBytes, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	indexHTML := string(indexBytes)

	// Every /assets/... link or script in index.html must resolve inside the embedded FS.
	assetRef := regexp.MustCompile(`(?:href|src)="/assets/([^"]+)"`)
	matches := assetRef.FindAllStringSubmatch(indexHTML, -1)
	if len(matches) < 4 {
		t.Fatalf("expected embedded asset references in index.html, found %d", len(matches))
	}
	for _, m := range matches {
		if _, err := fs.Stat(sub, m[1]); err != nil {
			t.Errorf("index.html references missing embedded asset %q: %v", m[1], err)
		}
	}

	// Ensure index.html and styles.css contain no external CDN URLs.
	externalRef := regexp.MustCompile(`(?i)(?:href|src|url)\s*[=(]\s*["']?https?://`)
	if loc := externalRef.FindString(indexHTML); loc != "" {
		t.Fatalf("index.html references external resource %q", loc)
	}
	cssBytes, err := fs.ReadFile(sub, "styles.css")
	if err != nil {
		t.Fatalf("read styles.css: %v", err)
	}
	if loc := externalRef.FindString(string(cssBytes)); loc != "" {
		t.Fatalf("styles.css references external resource %q", loc)
	}
}

func runAppJSBehavior(t *testing.T, scenarioJS string) {
	t.Helper()
	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Fatalf("node is required to execute embedded UI tests: %v", err)
	}

	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		t.Fatalf("fs.Sub(assets): %v", err)
	}
	indexHTML, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	appJS, err := fs.ReadFile(sub, "app.js")
	if err != nil {
		t.Fatalf("read app.js: %v", err)
	}

	tmpDir := t.TempDir()
	indexPath := filepath.Join(tmpDir, "index.html")
	appPath := filepath.Join(tmpDir, "app.js")
	runnerPath := filepath.Join(tmpDir, "runner.js")
	if err := os.WriteFile(indexPath, indexHTML, 0o600); err != nil {
		t.Fatalf("write index.html: %v", err)
	}
	if err := os.WriteFile(appPath, appJS, 0o600); err != nil {
		t.Fatalf("write app.js: %v", err)
	}

	cfgBytes, err := json.Marshal(struct {
		IndexPath string `json:"indexPath"`
		AppPath   string `json:"appPath"`
	}{IndexPath: indexPath, AppPath: appPath})
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}

	script := "const __CFG = " + string(cfgBytes) + ";\n" + domHarnessJS + "\n(async function () {\n" + scenarioJS + "\n})().then(() => process.exit(0)).catch((err) => { console.error(err && err.stack ? err.stack : String(err)); process.exit(1); });\n"
	if err := os.WriteFile(runnerPath, []byte(script), 0o600); err != nil {
		t.Fatalf("write runner.js: %v", err)
	}

	cmd := exec.Command(nodePath, runnerPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("UI test failed: %v\nOutput:\n%s", err, out.String())
	}
}

// @test(WEB-GRAPH-001.S1#a3d64938)
func TestUIGraphZoomPanFitAndFullscreen(t *testing.T) {
	runAppJSBehavior(t, `
		const env = bootUI('#/domains', {
			'GET /api/overview': () => jsonRes({ domains: 2, rules: { total: 2, validated: 2 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/domains': () => jsonRes([
				{ domain: 'model', prefix: 'MDL', title: 'Model', rules_total: 1, rules_validated: 1, ingress_count: 0, depends_on: [], depended_by: ['web'] },
				{ domain: 'web', prefix: 'WEB', title: 'Web UI', rules_total: 1, rules_validated: 1, ingress_count: 1, depends_on: ['model'], depended_by: [] }
			])
		});
		await flush(15);

		const widget = document.querySelector('[data-mermaid-box="domains-arch"]');
		assert(widget, 'domains-arch mermaid widget rendered');
		const stage = widget.querySelector('[data-m-stage="domains-arch"]');
		const svg = stage.querySelector('svg');
		assert(svg, 'vector SVG rendered');
		assert(svg.style.width === '800px' && svg.style.height === '400px', 'SVG rendered at natural vector size');
		assert(stage._mz, 'pan/zoom controller attached');

		// Fit to viewport.
		widget.querySelector('[data-m-zoom-fit="domains-arch"]').click();
		const fitScale = stage._mz.state.scale;
		assert(fitScale > 0 && fitScale <= 1.12, 'fit scale is valid: ' + fitScale);

		// Reset to 100% (1:1).
		widget.querySelector('[data-m-zoom-reset="domains-arch"]').click();
		assert(Math.abs(stage._mz.state.scale - 1) < 0.001, '1:1 sets scale to 1');
		assert(widget.querySelector('[data-m-zoom-level="domains-arch"]').textContent === '100%', 'zoom readout shows 100%');

		// Zoom in (+25%).
		widget.querySelector('[data-m-zoom-in="domains-arch"]').click();
		assert(Math.abs(stage._mz.state.scale - 1.25) < 0.01, 'zoom in scales to 1.25');
		assert(widget.querySelector('[data-m-zoom-level="domains-arch"]').textContent === '125%', 'zoom readout shows 125%');

		// Drag pan updates translation while keeping diagram interactive.
		const beforeTx = stage._mz.state.tx;
		const beforeTy = stage._mz.state.ty;
		stage.dispatchEvent(new Event('pointerdown', { button: 0, pointerType: 'mouse', pointerId: 1, clientX: 100, clientY: 100 }));
		stage.dispatchEvent(new Event('pointermove', { pointerId: 1, clientX: 160, clientY: 140 }));
		stage.dispatchEvent(new Event('pointerup', { pointerId: 1, clientX: 160, clientY: 140 }));
		assert(Math.abs((stage._mz.state.tx - beforeTx) - 60) < 0.5, 'pan updated tx by +60');
		assert(Math.abs((stage._mz.state.ty - beforeTy) - 40) < 0.5, 'pan updated ty by +40');

		// Fullscreen mode toggle.
		widget.querySelector('[data-m-expand="domains-arch"]').click();
		assert(widget.classList.contains('is-fullscreen'), 'fullscreen class applied');
		assert(document.body.classList.contains('has-mermaid-fullscreen'), 'body marked fullscreen');
	`)
}

// @test(WEB-GRAPH-001.S2#8e7b9b9f)
func TestUIGraphNodeClickOpensInspectorDrawer(t *testing.T) {
	runAppJSBehavior(t, `
		bootUI('#/domains/web', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: { total: 1, validated: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/domains/web': () => jsonRes({
				domain: 'web', prefix: 'WEB', title: 'Web UI', description: 'Web context',
				rules: [{ id: 'WEB-GRAPH-001', title: 'Interactive diagrams', status: 'validated', rev: 2, fresh: true }],
				rule_links: [{ from: 'WEB-GRAPH-001', type: 'relates_to', to: 'WEB-RULE-001' }],
				ingresses: [], glossary: []
			}),
			'GET /api/rules/WEB-GRAPH-001': () => jsonRes({
				id: 'WEB-GRAPH-001', domain: 'web', title: 'Interactive diagrams', status: 'validated', rev: 2, fresh: true,
				semantic_hash: 'aec201d2', statement: 'Renders interactive diagrams with a drawer.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			})
		});
		await flush(15);

		const stage = document.querySelector('[data-m-stage="domain-graph"]');
		assert(stage && stage._mz, 'domain graph rendered');
		stage._mz.zoomBy(1.5);
		const savedScale = stage._mz.state.scale;

		const ruleNode = stage.querySelector('g[id*="flowchart-rule_WEB_GRAPH_001-"]');
		assert(ruleNode, 'rule node found in rendered SVG');
		ruleNode.dispatchEvent(new Event('click', { bubbles: true }));
		await flush(15);

		const drawer = document.getElementById('graph-drawer');
		assert(drawer && drawer.classList.contains('is-open'), 'graph inspector drawer opened');
		assert(drawer.getAttribute('aria-hidden') === 'false', 'drawer aria-hidden is false');
		assert(drawer.querySelector('#gd-id').textContent === 'WEB-GRAPH-001', 'drawer shows clicked rule ID');
		assert(drawer.querySelector('#gd-body').textContent.includes('Renders interactive diagrams with a drawer.'), 'drawer shows live rule statement');
		assert(Math.abs(stage._mz.state.scale - savedScale) < 0.001, 'diagram zoom preserved when drawer opens');
		assert(window.location.hash === '#/domains/web', 'page route did not change');
	`)
}

// @test(WEB-GRAPH-001.S3#70515333)
func TestUIGraphDrawerNavigationBackHistoryAndEscapeKeepsFullscreen(t *testing.T) {
	runAppJSBehavior(t, `
		bootUI('#/domains', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: { total: 1, validated: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/domains': () => jsonRes([
				{ domain: 'web', prefix: 'WEB', title: 'Web UI', rules_total: 1, rules_validated: 1, ingress_count: 0, depends_on: [], depended_by: [] }
			]),
			'GET /api/domains/web': () => jsonRes({
				domain: 'web', prefix: 'WEB', title: 'Web UI', description: 'Web bounded context',
				rules: [{ id: 'WEB-GRAPH-001', title: 'Interactive diagrams', status: 'validated', rev: 2, fresh: true }],
				ingresses: [], glossary: [], depends_on: [], depended_by: []
			}),
			'GET /api/rules/WEB-GRAPH-001': () => jsonRes({
				id: 'WEB-GRAPH-001', domain: 'web', title: 'Interactive diagrams', status: 'validated', rev: 2, fresh: true,
				semantic_hash: 'aec201d2', statement: 'Rule statement inside drawer.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			})
		});
		await flush(15);

		const widget = document.querySelector('[data-mermaid-box="domains-arch"]');
		widget.querySelector('[data-m-expand="domains-arch"]').click();
		assert(widget.classList.contains('is-fullscreen'), 'entered fullscreen');

		const domNode = widget.querySelector('g[id*="flowchart-dom_web-"]');
		assert(domNode, 'domain node found');
		domNode.dispatchEvent(new Event('click', { bubbles: true }));
		await flush(15);

		const drawer = document.getElementById('graph-drawer');
		assert(drawer.classList.contains('is-open'), 'drawer open on domain');
		assert(drawer.querySelector('#gd-id').textContent === 'web', 'drawer shows domain web');
		assert(drawer.querySelector('#gd-back').hidden === true, 'back button hidden on first entry');

		// Select rule inside the drawer.
		const ruleBtn = drawer.querySelector('[data-drawer-route="#/rules/WEB-GRAPH-001"]');
		assert(ruleBtn, 'rule link rendered inside domain drawer');
		ruleBtn.dispatchEvent(new Event('click', { bubbles: true }));
		await flush(15);

		assert(drawer.querySelector('#gd-id').textContent === 'WEB-GRAPH-001', 'drawer navigated to rule');
		assert(drawer.querySelector('#gd-back').hidden === false, 'back button is visible');

		// Press Escape: closes drawer WITHOUT exiting fullscreen.
		document.dispatchEvent(new Event('keydown', { key: 'Escape', bubbles: true }));
		await flush(5);

		assert(!drawer.classList.contains('is-open'), 'Escape closed the drawer');
		assert(widget.classList.contains('is-fullscreen'), 'fullscreen stayed open after Escape closed drawer');
	`)
}

// @test(WEB-GRAPH-001.E1#dcdc0f99)
func TestUIGraphMermaidRenderFailureShowsWarningAndSource(t *testing.T) {
	runAppJSBehavior(t, `
		bootUI('#/domains', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: { total: 1, validated: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/domains': () => jsonRes([
				{ domain: 'web', prefix: 'WEB', title: 'Web UI', rules_total: 1, rules_validated: 1, ingress_count: 0, depends_on: [], depended_by: [] }
			])
		}, {
			mermaidFail: 'syntax error in diagram'
		});
		await flush(15);

		const stage = document.querySelector('[data-m-stage="domains-arch"]');
		assert(stage, 'stage exists');
		const warn = stage.querySelector('.banner-warning');
		assert(warn && warn.textContent.includes('syntax error in diagram'), 'warning banner shown on Mermaid render failure');
		const pre = stage.querySelector('pre.diagram');
		assert(pre && pre.textContent.includes('flowchart LR'), 'raw Mermaid source displayed without crash');
	`)
}

// @test(WEB-GRAPH-001.E2#5253993d)
func TestUIGraphDrawerAPIFailureShowsErrorAndStaysOpen(t *testing.T) {
	runAppJSBehavior(t, `
		bootUI('#/domains', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: { total: 1, validated: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/domains': () => jsonRes([
				{ domain: 'web', prefix: 'WEB', title: 'Web UI', rules_total: 1, rules_validated: 1, ingress_count: 0, depends_on: [], depended_by: [] }
			]),
			'GET /api/domains/web': () => jsonRes({ error: { code: 'DOMAIN_NOT_FOUND', message: 'domain web could not be loaded' } }, 404)
		});
		await flush(15);

		const domNode = document.querySelector('g[id*="flowchart-dom_web-"]');
		assert(domNode, 'domain node found');
		domNode.dispatchEvent(new Event('click', { bubbles: true }));
		await flush(15);

		const drawer = document.getElementById('graph-drawer');
		assert(drawer && drawer.classList.contains('is-open'), 'drawer stays open on API failure');
		const errBanner = drawer.querySelector('.banner-error');
		assert(errBanner && errBanner.textContent.includes('domain web could not be loaded'), 'drawer displays API error message');
	`)
}

// @test(WEB-RULE-001.S4#f1d0c597, WEB-RULE-001.E1#f3698e65, WEB-RULE-001.E2#0d91a355)
func TestUIRuleTermTooltipAndReviewFormErrors(t *testing.T) {
	runAppJSBehavior(t, `
		const env = bootUI('#/rules/MDL-ID-001', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: { total: 1, draft: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/rules/MDL-ID-001': () => jsonRes({
				id: 'MDL-ID-001', domain: 'model', title: 'Stable IDs', status: 'draft', rev: 1, fresh: false,
				semantic_hash: 'abcd1234', statement: 'Each rule has a Rule ID that never changes.',
				terms: [{ term: 'Rule ID', definition: 'Stable uppercase identifier for a rule.', not: ['File path', 'Git commit'] }],
				invariants: [], scenarios: [], errors: [], links: [], comments: [], blocking: []
			}),
			'POST /api/rules/MDL-ID-001/validate': () => jsonRes({ error: { code: 'CHECK_FAILED', message: 'blocking inbox item open' } }, 422)
		}, { reviewAuth: 'none' });
		await flush(15);

		// S4: Hover and keyboard focus show term tooltip with definition and exclusions.
		const termEl = document.querySelector('.statement-prose .term');
		assert(termEl, 'Rule ID term highlighted in rule statement');
		const tooltip = document.getElementById('term-tooltip');
		assert(tooltip.hidden === true, 'tooltip initially hidden');

		termEl.dispatchEvent(new Event('mouseover', { bubbles: true }));
		assert(tooltip.hidden === false, 'tooltip visible on mouseover');
		assert(tooltip.textContent.includes('Rule ID'), 'tooltip shows term name');
		assert(tooltip.textContent.includes('Stable uppercase identifier for a rule.'), 'tooltip shows definition');
		assert(tooltip.textContent.includes('Not: File path; Git commit'), 'tooltip shows exclusions');

		termEl.dispatchEvent(new Event('mouseout', { bubbles: true }));
		assert(tooltip.hidden === true, 'tooltip hidden on mouseout');

		termEl.dispatchEvent(new Event('focusin', { bubbles: true }));
		assert(tooltip.hidden === false, 'tooltip visible on keyboard focusin');

		// E1: Reject with no reason stops submission and shows required message.
		document.getElementById('rule-reject-button').click();
		await flush(5);
		const modal = document.querySelector('.modal');
		assert(modal, 'reject reason modal opened');
		const confirmReject = modal.querySelector('.button-danger');
		confirmReject.click();
		await flush(5);
		assert(modal.querySelector('.banner-error').textContent.includes('A reason is required.'), 'empty reason error shown');
		assert(env.calls.filter(c => c.method === 'POST').length === 0, 'no POST sent when reason is empty');
		modal.querySelector('.button').click(); // Cancel
		await flush(5);

		// E2: Server refusal on validate shows error and keeps draft status on screen.
		document.getElementById('rule-validate-button').click();
		await flush(5);
		const confirmModal = document.querySelector('.modal');
		confirmModal.querySelector('.button-primary').click();
		await flush(15);

		const feedback = document.getElementById('review-feedback');
		assert(feedback.textContent.includes('blocking inbox item open'), 'review error shown on screen');
		assert(document.querySelector('.page-subtitle').textContent.includes('draft'), 'rule status badge stayed draft on screen');
	`)
}

// @test(WEB-CMT-001.E1#17adc7ef, WEB-CMT-001.E2#2695fad5, WEB-CMT-001.S3#c2c77cf1)
func TestUICommentValidationErrorsAndResolvedDisplay(t *testing.T) {
	runAppJSBehavior(t, `
		let commentsData = [
			{ id: 'CMT-0001', target: 'MDL-ID-001', author: 'human', at: '2026-01-01T00:00:00Z', text: 'Original comment text', status: 'open', replies: [] }
		];
		const env = bootUI('#/rules/MDL-ID-001', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: { total: 1, validated: 1 }, inbox: {}, decisions: {}, comments: { total: 1, open: 1 }, verification: { ok: true } }),
			'GET /api/rules/MDL-ID-001': () => jsonRes({
				id: 'MDL-ID-001', domain: 'model', title: 'Stable IDs', status: 'validated', rev: 2, fresh: true,
				semantic_hash: 'abcd1234', statement: 'Rule statement.',
				terms: [], invariants: [], scenarios: [], errors: [], links: [], comments: commentsData, blocking: []
			}),
			'GET /api/comments': () => jsonRes(commentsData),
			'POST /api/comments': () => jsonRes({ error: { code: 'INVALID_COMMENT', message: 'server refused comment' } }, 422),
			'POST /api/comments/CMT-0001/reply': () => jsonRes({ error: { code: 'COMMENT_REFUSED', message: 'server refused reply' } }, 422),
			'POST /api/comments/CMT-0001/resolve': () => {
				commentsData = [{ id: 'CMT-0001', target: 'MDL-ID-001', author: 'human', at: '2026-01-01T00:00:00Z', text: 'Original comment text', status: 'resolved', replies: [] }];
				return jsonRes(commentsData[0]);
			}
		});
		await flush(15);

		// E1: Empty comment text stops submission and shows required message.
		const addForm = document.querySelector('form[data-role="add-comment"]');
		assert(addForm, 'comment add form present');
		addForm.querySelector('textarea[name="text"]').value = '   ';
		addForm.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
		await flush(5);
		assert(addForm.querySelector('[data-role="feedback"]').textContent.includes('Comment text is required.'), 'empty comment feedback shown');
		assert(env.calls.filter(c => c.method === 'POST').length === 0, 'no POST sent for empty comment');

		// E2: Server refusal on add-comment shows error and keeps thread unchanged.
		addForm.querySelector('textarea[name="text"]').value = 'A valid comment';
		addForm.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
		await flush(15);
		assert(addForm.querySelector('[data-role="feedback"]').textContent.includes('server refused comment'), 'add comment refusal shown');
		assert(document.querySelectorAll('.comment').length === 1, 'comment thread unchanged after add refusal');
		assert(document.querySelector('.comment').textContent.includes('Original comment text'), 'original comment preserved');

		// E2 (reply): Server refusal on reply shows error and keeps thread unchanged.
		const replyForm = document.querySelector('form[data-role="reply-comment"]');
		replyForm.querySelector('input[name="text"]').value = 'My reply';
		replyForm.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
		await flush(15);
		assert(document.querySelector('.comment [data-role="feedback"]').textContent.includes('server refused reply'), 'reply refusal shown');
		assert(document.querySelectorAll('.reply').length === 0, 'no reply added after server refusal');

		// S3: Resolving a comment changes display to resolved and keeps original text.
		document.querySelector('button[data-action="resolve-comment"]').click();
		await flush(15);
		const resolvedEl = document.querySelector('.comment.resolved');
		assert(resolvedEl, 'resolved comment class applied');
		assert(resolvedEl.textContent.includes('resolved'), 'resolved badge shown');
		assert(resolvedEl.textContent.includes('Original comment text'), 'original comment text kept');
	`)
}

// @test(WEB-ADR-001.E1#8480837c, WEB-ADR-001.E2#cbceb058, WEB-INB-001.S4#b7a1036d, WEB-INB-001.E1#17ce08ee, WEB-INB-001.E2#f1c36324)
func TestUIDecisionAndInboxFormValidationAndErrors(t *testing.T) {
	runAppJSBehavior(t, `
		const env = bootUI('#/decisions/ADR-0001', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: {}, inbox: {}, decisions: { total: 1, proposed: 1 }, comments: {}, verification: { ok: true } }),
			'GET /api/decisions/ADR-0001': () => jsonRes({
				id: 'ADR-0001', kind: 'adr', title: 'Test ADR', status: 'proposed', rev: 1, fresh: false,
				semantic_hash: 'h1', context: 'C', decision: 'D', consequences: 'E', alternatives: [], links: [], comments: [], blocking: []
			}),
			'POST /api/decisions/ADR-0001/accept': () => jsonRes({ error: { code: 'DECISION_NOT_FOUND', message: 'decision ADR-0001 does not exist' } }, 404),
			'GET /api/inbox': () => jsonRes([]),
			'POST /api/inbox': () => jsonRes({
				id: 'INB-0099', kind: 'question', status: 'open', blocking: true, opened_by: 'human', assigned_to: 'human',
				title: 'New question', target: ['MDL-ID-001'], thread: [{ by: 'human', text: 'Details here' }]
			}, 201),
			'GET /api/inbox/INB-0099': () => jsonRes({
				id: 'INB-0099', kind: 'question', status: 'open', blocking: true, opened_by: 'human', assigned_to: 'human',
				title: 'New question', target: ['MDL-ID-001'], thread: [{ by: 'human', text: 'Details here' }]
			}),
			'POST /api/inbox/INB-0099/reply': () => jsonRes({ error: { code: 'INBOX_CLOSED', message: 'item is already resolved' } }, 409),
			'GET /api/comments': () => jsonRes([])
		}, { reviewAuth: 'none' });
		await flush(15);

		// WEB-ADR-001.E2: Reject decision with empty reason stops submission.
		document.getElementById('decision-reject-button').click();
		await flush(5);
		const rejModal = document.querySelector('.modal');
		rejModal.querySelector('.button-danger').click();
		await flush(5);
		assert(rejModal.querySelector('.banner-error').textContent.includes('A reason is required.'), 'decision empty reason message shown');
		assert(env.calls.filter(c => c.method === 'POST').length === 0, 'no POST sent for empty decision reject reason');
		rejModal.querySelector('.button').click();
		await flush(5);

		// WEB-ADR-001.E1: Accept on non-existent decision (404) shows not-found error and keeps current view.
		document.getElementById('decision-accept-button').click();
		await flush(5);
		document.querySelector('.modal .button-primary').click();
		await flush(15);
		assert(document.getElementById('review-feedback').textContent.includes('decision ADR-0001 does not exist'), 'decision not-found error shown');
		assert(window.location.hash === '#/decisions/ADR-0001', 'current decision view kept');

		// WEB-INB-001.S4: Open a new question from inbox view creates item and opens its detail view.
		window.location.hash = '#/inbox';
		await flush(15);
		document.getElementById('inbox-new-btn').click();
		await flush(5);
		document.getElementById('m-inbox-title').value = 'New question';
		document.getElementById('m-inbox-target').value = 'MDL-ID-001';
		document.getElementById('m-inbox-text').value = 'Details here';
		document.querySelector('.modal .button-primary').click();
		await flush(15);
		assert(window.location.hash === '#/inbox/INB-0099', 'navigated to new inbox detail: ' + window.location.hash);

		// WEB-INB-001.E2: Resolve with empty action stops submission and shows required message.
		const resolveForm = document.getElementById('inbox-resolve-form');
		document.getElementById('inbox-resolve-action').value = '';
		const postsBefore = env.calls.filter(c => c.method === 'POST').length;
		resolveForm.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
		await flush(5);
		assert(document.getElementById('inbox-resolve-feedback').textContent.includes('An action is required.'), 'missing action message shown');
		assert(env.calls.filter(c => c.method === 'POST').length === postsBefore, 'no POST sent for empty resolve action');

		// WEB-INB-001.E1: Server refusal on reply shows error and keeps item display.
		document.getElementById('inbox-reply-text').value = 'Trying to reply';
		document.getElementById('inbox-reply-form').dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
		await flush(15);
		assert(document.getElementById('inbox-reply-feedback').textContent.includes('item is already resolved'), 'server refusal displayed');
		assert(document.querySelector('h1').textContent === 'New question', 'inbox item display kept');
	`)
}

// @test(WEB-VERIFY-001.S1#2134e8e4, WEB-VERIFY-001.S2#2aa18157, WEB-VERIFY-001.S3#48379f70, WEB-VERIFY-001.S4#96e0cccd, WEB-VERIFY-001.S5#26ae484d, WEB-VERIFY-001.E1#18478d75)
func TestUIVerifyAndImplementationReportViews(t *testing.T) {
	runAppJSBehavior(t, `
		let verifyMode = 'clean';
		bootUI('#/verify', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: { total: 1, validated: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: verifyMode === 'clean', stale: verifyMode === 'gaps' ? 1 : 0, missing: verifyMode === 'gaps' ? 1 : 0 } }),
			'GET /api/verify': () => {
				if (verifyMode === 'clean') {
					return jsonRes({
						ok: true, stale_count: 0, missing_count: 0, unknown_count: 0, malformed_count: 0, orphan_count: 0,
						documents: [{ id: 'WEB-API-001', kind: 'rule', status: 'validated', ok: true, rows: [
							{ document: 'WEB-API-001', unit: 'S1', kind: 'test', status: 'ok', locations: [{ file: 'internal/web/inbound/http/http_test.go', line: 3 }] }
						] }],
						issues: []
					});
				}
				if (verifyMode === 'gaps') {
					return jsonRes({
						ok: false, stale_count: 1, missing_count: 1, unknown_count: 0, malformed_count: 0, orphan_count: 0,
						documents: [{ id: 'WEB-API-001', kind: 'rule', status: 'validated', ok: false, rows: [
							{ document: 'WEB-API-001', unit: 'S1', kind: 'test', status: 'STALE', old_hash: '11111111', current_hash: '22222222', locations: [{ file: 'internal/web/inbound/http/http_test.go', line: 3 }] },
							{ document: 'WEB-API-001', unit: 'E1', kind: 'integration', status: 'MISSING', required: true, locations: [] }
						] }],
						issues: []
					});
				}
				return jsonRes({ error: { code: 'UNREADABLE_DOCUMENT', message: 'cannot parse broken.yaml' } }, 422);
			},
			'GET /api/files': () => jsonRes({ files: [{ path: 'docs/specs/domains/web/rules/WEB-API-001.yaml', kind: 'yaml', editable: true }] }),
			'GET /api/files/content': () => jsonRes({
				path: 'internal/web/inbound/http/http_test.go',
				content: 'package http_test\n\n// @test(WEB-API-001.S1#11111111)\nfunc TestX() {}\n',
				etag: 'etag1', kind: 'source', editable: false
			}),
			'GET /api/comments': () => jsonRes([]),
			'GET /api/domains': () => jsonRes([{ domain: 'web', prefix: 'WEB', title: 'Web UI', rules_total: 1, rules_validated: 1 }]),
			'GET /api/report': () => jsonRes({
				rules: [{
					id: 'WEB-API-001', domain: 'web', title: 'JSON API', status: 'validated', hash: 'cur99999', traceable: true,
					tags: [
						{ kind: 'implements', file: 'internal/web/router.go', line: 24, hash: 'old11111', current_hash: 'cur99999', status: 'STALE' },
						{ kind: 'implements', file: 'internal/web/extra.go', line: 10, hash: '', current_hash: 'cur99999', status: 'ok' }
					],
					units: []
				}],
				ingresses: []
			})
		});
		await flush(15);

		// S1: Clean verification view shows Pass and 0 gaps.
		assert(document.getElementById('app').textContent.includes('Pass'), 'S1 shows Pass status');
		assert(document.getElementById('nav-gap-count').textContent === '0', 'S1 nav gap count is 0');

		// S2 & S3: Stale scenario with old/current hash + file:line, and MISSING integration on error case.
		verifyMode = 'gaps';
		window.dispatchEvent(new Event('hashchange'));
		await flush(15);
		const verifyText = document.getElementById('app').textContent;
		assert(verifyText.includes('STALE') && verifyText.includes('11111111') && verifyText.includes('22222222'), 'S2 shows STALE with old and current hash');
		assert(verifyText.includes('MISSING') && verifyText.includes('integration'), 'S3 shows MISSING integration');

		// S4: Selecting the file:line location opens the referenced file at that line.
		const locLink = document.querySelector('a.location-link');
		assert(locLink, 'location link rendered');
		const href = locLink.getAttribute('href');
		assert(href.includes('path=internal%2Fweb%2Finbound%2Fhttp%2Fhttp_test.go') && href.includes('line=3'), 'location href targets file and line: ' + href);
		window.location.hash = href;
		await flush(20);
		const highlighted = document.getElementById('L3');
		assert(highlighted && highlighted.classList.contains('highlight'), 'S4 opened referenced file and highlighted line 3');

		// S5: Implementation report marks outdated tag with old & current hashes and unpinned tag as NOT PINNED.
		window.location.hash = '#/report';
		await flush(20);
		const reportText = document.getElementById('app').textContent;
		assert(reportText.includes('OUTDATED'), 'S5 marks first tag OUTDATED');
		assert(reportText.includes('#old11111') && reportText.includes('#cur99999'), 'S5 displays old and current hashes');
		assert(reportText.includes('NOT PINNED'), 'S5 marks second tag NOT PINNED');

		// E1: Verification error displays diagnostic error without crashing.
		verifyMode = 'error';
		window.location.hash = '#/verify';
		await flush(15);
		assert(document.getElementById('app').textContent.includes('cannot parse broken.yaml'), 'E1 displays verification error diagnostic');
		assert(document.getElementById('error-retry'), 'E1 renders Retry control without crash');
	`)
}

func TestUIRuleReviewDiffAndChangesOnlyToggle(t *testing.T) {
	runAppJSBehavior(t, `
		bootUI('#/rules/CLI-RDY-001', {
			'GET /api/overview': () => jsonRes({
				domains: 1,
				rules: { total: 1, validated: 0, draft: 1, deprecated: 0 },
				ingress: 0,
				inbox: { total: 0, open: 0, answered: 0, resolved: 0, wontfix: 0, blocking: 0 },
				decisions: { total: 0, proposed: 0, accepted: 0, rejected: 0, superseded: 0, draft: 0 },
				verification: { ok: true, stale: 0, missing: 0, unknown: 0, malformed: 0, orphans: 0, deprecated: 0 },
				comments: { total: 0, open: 0, resolved: 0 }
			}),
			'GET /api/rules/CLI-RDY-001': () => jsonRes({
				id: 'CLI-RDY-001',
				domain: 'cli',
				title: 'Ready command',
				status: 'draft',
				rev: 2,
				validated_hash: '0c6e476c',
				fresh: false,
				semantic_hash: '5aefcf9a',
				statement: 'The ready command runs check first and reports readiness.',
				invariants: [
					{ id: 'CLI-RDY-001.I1', text: 'Unchanged invariant.' },
					{ id: 'CLI-RDY-001.I6', text: 'ready exits 0 only when check reports zero errors.' }
				],
				scenarios: [
					{ id: 'CLI-RDY-001.S7', given: 'Check fails.', when: 'tropis ready runs.', then: 'Exit 1.' }
				],
				errors: [],
				links: [],
				comments: [],
				review_diff: {
					base_commit: '2a31fc6',
					base_status: 'validated',
					base_rev: 2,
					base_hash: '0c6e476c',
					fields: {
						statement: {
							status: 'modified',
							before: 'The ready command reports readiness.',
							after: 'The ready command runs check first and reports readiness.'
						}
					},
					units: [
						{
							id: 'CLI-RDY-001.I6',
							kind: 'invariant',
							status: 'modified',
							before_text: 'ready exits 0 only when conditions hold.',
							after_text: 'ready exits 0 only when check reports zero errors.'
						},
						{
							id: 'CLI-RDY-001.S7',
							kind: 'scenario',
							status: 'added',
							after_given: 'Check fails.',
							after_when: 'tropis ready runs.',
							after_then: 'Exit 1.'
						}
					],
					unified_diff: '@@ -1 +1 @@\n-old line\n+new line'
				}
			})
		});
		await flush(15);

		const banner = document.getElementById('review-diff-banner');
		assert(banner, 'review diff banner rendered');
		assert(banner.textContent.includes('2a31fc6') && banner.textContent.includes('#0c6e476c'), 'banner displays baseline commit and hash');

		const appText = document.getElementById('app').textContent;
		assert(appText.includes('draft \u00b7 reopened'), 'reopened draft badge shown for draft with prior validated_hash');
		assert(appText.includes('MODIFIED') && appText.includes('NEW'), 'unit diff badges rendered');
		assert(document.querySelector('ins.diff-ins'), 'inline diff insertion markup rendered');
		assert(document.querySelector('del.diff-del'), 'inline diff deletion markup rendered');

		// Toggle Show changes only
		const changesBtn = document.getElementById('toggle-changes-only');
		assert(changesBtn, 'Show changes only button rendered');
		changesBtn.click();
		assert(document.querySelector('.detail-main').classList.contains('is-changes-only'), 'is-changes-only toggled on');

		// Toggle YAML diff
		const yamlBtn = document.getElementById('toggle-yaml-diff');
		const yamlBox = document.getElementById('review-yaml-diff');
		assert(yamlBtn && yamlBox && yamlBox.hidden, 'YAML diff starts collapsed');
		yamlBtn.click();
		assert(!yamlBox.hidden && yamlBox.textContent.includes('+new line'), 'YAML diff expands on click');
	`)
}

const domHarnessJS = `
const fs = require('fs');

function assert(cond, msg) {
  if (!cond) throw new Error('Assertion failed: ' + (msg || 'condition was false'));
}

function decodeEntities(str) {
  return String(str)
    .replace(/&amp;/g, '&')
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/&nbsp;/g, ' ')
    .replace(/&rarr;/g, '\u2192')
    .replace(/&larr;/g, '\u2190')
    .replace(/&middot;/g, '\u00b7')
    .replace(/&mdash;/g, '\u2014')
    .replace(/&minus;/g, '\u2212');
}

function escapeAttr(str) {
  return String(str).replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
}

class SimpleEvent {
  constructor(type, opts) {
    this.type = type;
    this.bubbles = opts && opts.bubbles !== undefined ? !!opts.bubbles : false;
    this.cancelable = opts && opts.cancelable !== undefined ? !!opts.cancelable : true;
    this.defaultPrevented = false;
    this._stopped = false;
    this.target = null;
    this.currentTarget = null;
    if (opts) {
      for (const k of Object.keys(opts)) {
        if (!(k in this)) this[k] = opts[k];
      }
    }
  }
  preventDefault() { this.defaultPrevented = true; }
  stopPropagation() { this._stopped = true; }
}
global.Event = SimpleEvent;

class TextNode {
  constructor(text) {
    this.nodeType = 3;
    this.data = String(text);
    this.parentNode = null;
  }
  get textContent() { return this.data; }
  set textContent(v) { this.data = String(v == null ? '' : v); }
  remove() {
    if (this.parentNode) this.parentNode.removeChild(this);
  }
}

const VOID_TAGS = new Set(['AREA','BASE','BR','COL','EMBED','HR','IMG','INPUT','LINK','META','PARAM','SOURCE','TRACK','WBR']);

function parseHTML(html, parent) {
  const stack = [parent];
  const re = /<!--[\s\S]*?-->|<\/([a-zA-Z][a-zA-Z0-9-]*)\s*>|<([a-zA-Z][a-zA-Z0-9-]*)((?:\s+(?:[^\s"'=<>/\x60]+(?:\s*=\s*(?:"[^"]*"|'[^']*'|[^\s"'=<>\x60]+))?))*)\s*(\/?)>|([^<]+)/g;
  let m;
  while ((m = re.exec(html)) !== null) {
    const cur = stack[stack.length - 1];
    if (m[0].startsWith('<!--')) continue;
    if (m[1]) {
      const closeTag = m[1].toUpperCase();
      for (let i = stack.length - 1; i >= 1; i--) {
        if (stack[i].tagName === closeTag) {
          stack.length = i;
          break;
        }
      }
    } else if (m[2]) {
      const tag = m[2].toUpperCase();
      const el = new Element(tag);
      const attrStr = m[3] || '';
      const attrRe = /([^\s"'=<>/\x60]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>\x60]+)))?/g;
      let am;
      while ((am = attrRe.exec(attrStr)) !== null) {
        const name = am[1].toLowerCase();
        const raw = am[2] !== undefined ? am[2] : (am[3] !== undefined ? am[3] : (am[4] !== undefined ? am[4] : ''));
        el.setAttribute(name, decodeEntities(raw));
      }
      cur.appendChild(el);
      if (!m[4] && !VOID_TAGS.has(tag)) {
        stack.push(el);
      }
    } else if (m[5]) {
      const text = decodeEntities(m[5]);
      if (cur.tagName === 'TEXTAREA') {
        cur._value = (cur._value || '') + text;
      }
      cur.appendChild(new TextNode(text));
    }
  }
}

function matchSingleSelector(el, sel) {
  if (!el || el.nodeType !== 1) return false;
  sel = sel.trim();
  if (!sel) return false;
  let rest = sel;
  const notRe = /:not\(([^)]+)\)/g;
  let nm;
  while ((nm = notRe.exec(sel)) !== null) {
    if (matchSingleSelector(el, nm[1])) return false;
  }
  rest = rest.replace(/:not\([^)]+\)/g, '');

  const attrRe = /\[([^\s\]=~*^$|]+)(?:([*^$]?=)(?:"([^"]*)"|'([^']*)'|([^\]]*)))?\]/g;
  let am;
  while ((am = attrRe.exec(rest)) !== null) {
    const name = am[1].toLowerCase();
    const op = am[2];
    const want = am[3] !== undefined ? am[3] : (am[4] !== undefined ? am[4] : (am[5] !== undefined ? am[5] : ''));
    const has = el.hasAttribute(name);
    if (!op) {
      if (!has) return false;
    } else {
      if (!has) return false;
      const got = el.getAttribute(name);
      if (op === '=' && got !== want) return false;
      if (op === '*=' && !got.includes(want)) return false;
      if (op === '^=' && !got.startsWith(want)) return false;
      if (op === '$=' && !got.endsWith(want)) return false;
    }
  }
  rest = rest.replace(/\[[^\]]+\]/g, '');

  const idMatch = rest.match(/#([a-zA-Z0-9_-]+)/);
  if (idMatch) {
    if (el.id !== idMatch[1]) return false;
    rest = rest.replace(/#[a-zA-Z0-9_-]+/g, '');
  }

  const classMatches = rest.match(/\.([a-zA-Z0-9_-]+)/g) || [];
  for (const cm of classMatches) {
    if (!el.classList.contains(cm.slice(1))) return false;
  }
  rest = rest.replace(/\.[a-zA-Z0-9_-]+/g, '').trim();

  if (rest && rest !== '*') {
    if (el.tagName !== rest.toUpperCase()) return false;
  }
  return true;
}

function matchSelector(el, selector) {
  const groups = selector.split(',');
  for (const group of groups) {
    const parts = group.trim().split(/\s+/).filter(Boolean);
    if (!parts.length) continue;
    if (!matchSingleSelector(el, parts[parts.length - 1])) continue;
    let cur = el.parentNode;
    let idx = parts.length - 2;
    while (idx >= 0 && cur) {
      if (cur.nodeType === 1 && matchSingleSelector(cur, parts[idx])) {
        idx--;
      }
      cur = cur.parentNode;
    }
    if (idx < 0) return true;
  }
  return false;
}

class Element {
  constructor(tagName) {
    this.nodeType = 1;
    this.tagName = String(tagName).toUpperCase();
    this._attrs = Object.create(null);
    this.children = [];
    this.parentNode = null;
    this.style = {};
    this._listeners = Object.create(null);
    this._value = undefined;
    this._checked = undefined;
    this.scrollTop = 0;
    this.clientHeight = 400;
    const self = this;
    this.classList = {
      add(...cls) {
        const set = new Set((self.className || '').split(/\s+/).filter(Boolean));
        cls.forEach(c => { if (c) set.add(c); });
        self.className = Array.from(set).join(' ');
      },
      remove(...cls) {
        const set = new Set((self.className || '').split(/\s+/).filter(Boolean));
        cls.forEach(c => set.delete(c));
        self.className = Array.from(set).join(' ');
      },
      toggle(c, force) {
        const has = this.contains(c);
        const next = force !== undefined ? !!force : !has;
        if (next) this.add(c); else this.remove(c);
        return next;
      },
      contains(c) {
        return (self.className || '').split(/\s+/).includes(c);
      }
    };
    this.dataset = new Proxy({}, {
      get(_, prop) {
        const k = 'data-' + String(prop).replace(/[A-Z]/g, m => '-' + m.toLowerCase());
        return self.hasAttribute(k) ? self.getAttribute(k) : undefined;
      },
      set(_, prop, val) {
        const k = 'data-' + String(prop).replace(/[A-Z]/g, m => '-' + m.toLowerCase());
        self.setAttribute(k, String(val));
        return true;
      }
    });
  }

  get isConnected() {
    let cur = this;
    while (cur) {
      if (cur === document.documentElement || cur === document) return true;
      cur = cur.parentNode;
    }
    return false;
  }

  get offsetParent() { return this.hidden ? null : document.body; }
  get id() { return this._attrs['id'] || ''; }
  set id(v) { this.setAttribute('id', String(v)); }
  get className() { return this._attrs['class'] || ''; }
  set className(v) { this.setAttribute('class', String(v)); }
  get name() { return this._attrs['name'] || ''; }
  set name(v) { this.setAttribute('name', String(v)); }
  get type() { return this._attrs['type'] || (this.tagName === 'BUTTON' ? 'submit' : 'text'); }
  set type(v) { this.setAttribute('type', String(v)); }
  get href() { return this._attrs['href'] || ''; }
  set href(v) { this.setAttribute('href', String(v)); }
  get title() { return this._attrs['title'] || ''; }
  set title(v) { this.setAttribute('title', String(v)); }
  get hidden() { return this.hasAttribute('hidden'); }
  set hidden(v) { if (v) this.setAttribute('hidden', ''); else this.removeAttribute('hidden'); }
  get disabled() { return this.hasAttribute('disabled'); }
  set disabled(v) { if (v) this.setAttribute('disabled', ''); else this.removeAttribute('disabled'); }
  get checked() { return this._checked !== undefined ? this._checked : this.hasAttribute('checked'); }
  set checked(v) { this._checked = !!v; }
  get value() {
    if (this.tagName === 'SELECT') {
      if (this._value !== undefined) return this._value;
      const opts = this.querySelectorAll('option');
      const sel = opts.find(o => o.hasAttribute('selected')) || opts[0];
      return sel ? (sel.getAttribute('value') !== null ? sel.getAttribute('value') : sel.textContent) : '';
    }
    if (this._value !== undefined) return this._value;
    return this._attrs['value'] || '';
  }
  set value(v) {
    this._value = String(v == null ? '' : v);
    if (this.tagName === 'INPUT') this._attrs['value'] = this._value;
  }

  setAttribute(name, val) {
    const k = String(name).toLowerCase();
    this._attrs[k] = String(val);
    if (k === 'value' && this.tagName === 'INPUT') this._value = String(val);
  }
  getAttribute(name) {
    const k = String(name).toLowerCase();
    return Object.prototype.hasOwnProperty.call(this._attrs, k) ? this._attrs[k] : null;
  }
  hasAttribute(name) {
    return Object.prototype.hasOwnProperty.call(this._attrs, String(name).toLowerCase());
  }
  removeAttribute(name) {
    delete this._attrs[String(name).toLowerCase()];
  }

  appendChild(child) {
    if (child.parentNode) child.parentNode.removeChild(child);
    child.parentNode = this;
    this.children.push(child);
    return child;
  }
  removeChild(child) {
    const i = this.children.indexOf(child);
    if (i >= 0) {
      this.children.splice(i, 1);
      child.parentNode = null;
    }
    return child;
  }
  remove() {
    if (this.parentNode) this.parentNode.removeChild(this);
  }

  get textContent() {
    return this.children.map(c => c.textContent).join('');
  }
  set textContent(v) {
    this.children.forEach(c => { c.parentNode = null; });
    this.children = [];
    const s = String(v == null ? '' : v);
    if (s) this.appendChild(new TextNode(s));
    if (this.tagName === 'TEXTAREA') this._value = s;
  }

  get innerHTML() {
    return this.children.map(c => c.nodeType === 3 ? c.data : c.outerHTML).join('');
  }
  set innerHTML(html) {
    this.children.forEach(c => { c.parentNode = null; });
    this.children = [];
    if (html) parseHTML(String(html), this);
  }
  get outerHTML() {
    const tag = this.tagName.toLowerCase();
    const attrs = Object.keys(this._attrs).map(k => ' ' + k + '="' + escapeAttr(this._attrs[k]) + '"').join('');
    if (VOID_TAGS.has(this.tagName)) return '<' + tag + attrs + '>';
    return '<' + tag + attrs + '>' + this.innerHTML + '</' + tag + '>';
  }

  querySelectorAll(selector) {
    const out = [];
    function walk(node) {
      for (const c of node.children) {
        if (c.nodeType === 1) {
          if (matchSelector(c, selector)) out.push(c);
          walk(c);
        }
      }
    }
    walk(this);
    return out;
  }
  querySelector(selector) {
    return this.querySelectorAll(selector)[0] || null;
  }
  closest(selector) {
    let cur = this;
    while (cur && cur.nodeType === 1) {
      if (matchSelector(cur, selector)) return cur;
      cur = cur.parentNode;
    }
    return null;
  }

  addEventListener(type, fn, capture) {
    if (!this._listeners[type]) this._listeners[type] = [];
    this._listeners[type].push({ fn, capture: !!capture });
  }
  removeEventListener(type, fn, capture) {
    const list = this._listeners[type];
    if (!list) return;
    this._listeners[type] = list.filter(item => !(item.fn === fn && item.capture === !!capture));
  }
  dispatchEvent(ev) {
    if (!ev.target) ev.target = this;
    const path = [];
    let cur = this;
    while (cur) {
      path.push(cur);
      cur = cur.parentNode;
    }
    path.push(document);
    path.push(window);
    // Capture phase
    for (let i = path.length - 1; i >= 0; i--) {
      if (ev._stopped) break;
      const node = path[i];
      const list = (node._listeners && node._listeners[ev.type] || []).slice();
      for (const item of list) {
        if (item.capture) { ev.currentTarget = node; item.fn.call(node, ev); }
      }
    }
    // Target + bubble phase
    for (let i = 0; i < path.length; i++) {
      if (ev._stopped) break;
      if (i > 0 && !ev.bubbles) break;
      const node = path[i];
      const list = (node._listeners && node._listeners[ev.type] || []).slice();
      for (const item of list) {
        if (!item.capture) { ev.currentTarget = node; item.fn.call(node, ev); }
      }
    }
    return !ev.defaultPrevented;
  }

  click() {
    if (this.disabled) return;
    const ev = new SimpleEvent('click', { bubbles: true, cancelable: true });
    this.dispatchEvent(ev);
    if (!ev.defaultPrevented && this.tagName === 'BUTTON' && this.type === 'submit') {
      const form = this.closest('form');
      if (form) form.dispatchEvent(new SimpleEvent('submit', { bubbles: true, cancelable: true }));
    }
  }
  focus() {
    document.activeElement = this;
    this.dispatchEvent(new SimpleEvent('focusin', { bubbles: true }));
  }
  select() {}
  setSelectionRange() {}
  scrollIntoView() {}
  setPointerCapture() {}
  releasePointerCapture() {}
  getBoundingClientRect() { return { left: 20, top: 20, right: 820, bottom: 520, width: 800, height: 500 }; }
  getBBox() { return { x: 0, y: 0, width: 640, height: 360 }; }
}

function makeStorage() {
  const map = Object.create(null);
  return {
    getItem(k) { return Object.prototype.hasOwnProperty.call(map, k) ? map[k] : null; },
    setItem(k, v) { map[k] = String(v); },
    removeItem(k) { delete map[k]; }
  };
}

function jsonRes(body, status, headers) {
  return { status: status || 200, body, headers: headers || {} };
}

function flush(n) {
  let p = Promise.resolve();
  for (let i = 0; i < (n || 10); i++) {
    p = p.then(() => new Promise(r => setImmediate(r)));
  }
  return p;
}

function bootUI(initialHash, routes, opts) {
  opts = opts || {};
  const htmlEl = new Element('html');
  const bodyEl = new Element('body');
  htmlEl.appendChild(bodyEl);
  if (opts.static) {
    const metaEl = new Element('meta');
    metaEl.setAttribute('name', 'tropis-pages');
    metaEl.setAttribute('content', 'static');
    htmlEl.appendChild(metaEl);
  }
  const rawHTML = fs.readFileSync(__CFG.indexPath, 'utf8');
  const bodyMatch = rawHTML.match(/<body[^>]*>([\s\S]*)<\/body>/i);
  bodyEl.innerHTML = bodyMatch ? bodyMatch[1] : rawHTML;

  global.window = global;
  window._listeners = Object.create(null);
  window.addEventListener = Element.prototype.addEventListener.bind(window);
  window.removeEventListener = Element.prototype.removeEventListener.bind(window);
  window.dispatchEvent = function (ev) {
    const list = (window._listeners[ev.type] || []).slice();
    list.forEach(item => item.fn.call(window, ev));
    return !ev.defaultPrevented;
  };
  let currentHash = initialHash || '#/overview';
  window.location = {
    get hash() { return currentHash; },
    set hash(v) {
      const next = String(v || '');
      if (next !== currentHash) {
        currentHash = next;
        setImmediate(() => window.dispatchEvent(new SimpleEvent('hashchange')));
      }
    }
  };
  window.history = {
    replaceState(_s, _t, url) {
      if (url && String(url).startsWith('#')) currentHash = String(url);
    }
  };
  window.DOMPurify = {
    sanitize(html, cfg) {
      let out = String(html == null ? '' : html);
      const forbidden = (cfg && cfg.FORBID_TAGS) || [];
      forbidden.forEach(function (tag) {
        out = out.replace(new RegExp('<' + tag + '\\b[^>]*>[\\s\\S]*?<' + '/' + tag + '>', 'gi'), '');
        out = out.replace(new RegExp('<' + tag + '\\b[^>]*\\/?>', 'gi'), '');
      });
      out = out.replace(/\s+on[a-z]+\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)/gi, '');
      return out;
    }
  };
  window.localStorage = opts.localStorage || makeStorage();
  if (typeof opts.storageInit === 'function') opts.storageInit(window.localStorage);
  window.sessionStorage = makeStorage();
  window.scrollY = 0;
  window.scrollTo = () => {};
  window.innerWidth = 1280;
  window.innerHeight = 800;
  window.requestAnimationFrame = (cb) => { cb(); return 1; };
  window.getComputedStyle = () => ({ lineHeight: '20px', fontSize: '14px' });
  window.matchMedia = () => ({ matches: false });
  if (!global.navigator) {
    Object.defineProperty(global, 'navigator', { value: { platform: 'Linux', clipboard: { writeText: async () => {} } }, configurable: true });
  }
  global.document = {
    documentElement: htmlEl,
    body: bodyEl,
    readyState: 'complete',
    activeElement: null,
    _listeners: Object.create(null),
    createElement(tag) { return new Element(tag); },
    getElementById(id) { return htmlEl.querySelector('#' + id); },
    querySelector(sel) { return htmlEl.querySelector(sel); },
    querySelectorAll(sel) { return htmlEl.querySelectorAll(sel); },
    addEventListener(type, fn, capture) { Element.prototype.addEventListener.call(this, type, fn, capture); },
    removeEventListener(type, fn, capture) { Element.prototype.removeEventListener.call(this, type, fn, capture); },
    dispatchEvent(ev) {
      if (!ev.target) ev.target = document;
      const list = (this._listeners[ev.type] || []).slice();
      for (const item of list) {
        if (item.capture) item.fn.call(this, ev);
      }
      for (const item of list) {
        if (!item.capture) item.fn.call(this, ev);
      }
      return !ev.defaultPrevented;
    }
  };

  window.mermaid = {
    initialize() {},
    async render(id, code) {
      if (opts.mermaidFail) throw new Error(opts.mermaidFail);
      const nodeRe = /^\s+([a-zA-Z0-9_]+)\s*(?:\[|\(\[)/gm;
      let gs = '';
      let nm;
      let idx = 0;
      while ((nm = nodeRe.exec(code)) !== null) {
        gs += '<g id="flowchart-' + nm[1] + '-' + (idx++) + '"><text>' + nm[1] + '</text></g>';
      }
      return { svg: '<svg viewBox="0 0 800 400" width="800" height="400">' + gs + '</svg>' };
    }
  };

  const calls = [];
  global.fetch = async function (url, init) {
    const method = (init && init.method) || 'GET';
    const pathOnly = String(url).split('?')[0];
    calls.push({ method, url, pathOnly, headers: (init && init.headers) || {}, body: init && init.body });
    const keyExact = method + ' ' + url;
    const keyPath = method + ' ' + pathOnly;
    const handler = routes[keyExact] || routes[keyPath];
    if (!handler) {
      throw new Error('Unexpected fetch: ' + method + ' ' + url);
    }
    const res = handler(url, init);
    const hdrs = Object.assign({ 'X-Tropis-Review-Auth': opts.reviewAuth || 'required' }, res.headers || {});
    return {
      ok: res.status >= 200 && res.status < 300,
      status: res.status,
      headers: { get(k) { return hdrs[k] || hdrs[k.toLowerCase()] || null; } },
      async text() { return res.body === undefined || res.body === null ? '' : JSON.stringify(res.body); },
      async json() {
        if (res.body === undefined || res.body === null) throw new Error('empty body');
        return JSON.parse(JSON.stringify(res.body));
      }
    };
  };

  const appCode = fs.readFileSync(__CFG.appPath, 'utf8');
  (new Function(appCode))();
  return { calls };
}
`

func TestBundledMermaidAndSanitizerConfiguration(t *testing.T) {
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		t.Fatalf("fs.Sub(assets): %v", err)
	}
	mermaidJS, err := fs.ReadFile(sub, "mermaid.min.js")
	if err != nil {
		t.Fatalf("read mermaid.min.js: %v", err)
	}
	if !regexp.MustCompile(`"(?:v)?13\.0\.0"|13\.0\.0`).Match(mermaidJS) {
		t.Fatal("bundled mermaid.min.js does not declare pinned version 13.0.0")
	}
	if regexp.MustCompile(`11\.4\.1`).Match(mermaidJS) {
		t.Fatal("bundled mermaid.min.js still contains vulnerable version 11.4.1")
	}
	purifyJS, err := fs.ReadFile(sub, "purify.min.js")
	if err != nil {
		t.Fatalf("read purify.min.js: %v", err)
	}
	if !regexp.MustCompile(`DOMPurify 3\.5\.2`).Match(purifyJS) {
		t.Fatal("bundled purify.min.js does not declare pinned version 3.5.2")
	}
	appJS, err := fs.ReadFile(sub, "app.js")
	if err != nil {
		t.Fatalf("read app.js: %v", err)
	}
	appText := string(appJS)
	for _, want := range []string{"sanitizeMermaidSvg", "FORBID_TAGS", "foreignObject", "window.DOMPurify"} {
		if !strings.Contains(appText, want) {
			t.Fatalf("app.js missing Mermaid sanitizer safeguard %q", want)
		}
	}
	indexHTML, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	indexText := string(indexHTML)
	purifyIdx := strings.Index(indexText, `/assets/purify.min.js`)
	mermaidIdx := strings.Index(indexText, `/assets/mermaid.min.js`)
	appIdx := strings.Index(indexText, `/assets/app.js`)
	if purifyIdx < 0 || mermaidIdx < 0 || appIdx < 0 || !(purifyIdx < mermaidIdx && mermaidIdx < appIdx) {
		t.Fatal("index.html must load purify.min.js before mermaid.min.js and app.js")
	}
}
