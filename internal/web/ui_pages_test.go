package web

import "testing"

// @test(WEB-PAGES-001.S2#ab491911, WEB-PAGES-001.S3#132e80c7, WEB-PAGES-001.E2#db8b2946)
func TestUIStaticPagesLoadsSnapshotAndIsReadOnly(t *testing.T) {
	runAppJSBehavior(t, `
		const snapshot = {
			version: 1,
			overview: {
				domains: 1,
				rules: { total: 1, validated: 1 },
				inbox: {},
				decisions: {},
				comments: {},
				verification: { ok: true }
			},
			domains: [
				{ domain: 'sharing', prefix: 'SHR', title: 'Sharing', rules_total: 1, rules_validated: 1, ingress_count: 0, depends_on: [], depended_by: [] }
			],
			domain_details: {
				sharing: {
					domain: 'sharing', prefix: 'SHR', title: 'Sharing', description: 'Sharing context',
					glossary: [],
					rules: [{ id: 'SHR-ACL-001', domain: 'sharing', title: 'Owner rule', status: 'validated', rev: 1, fresh: true }],
					rule_links: [],
					ingresses: []
				}
			},
			rules: [{ id: 'SHR-ACL-001', domain: 'sharing', title: 'Owner rule', status: 'validated', rev: 1, fresh: true }],
			rule_details: {
				'SHR-ACL-001': {
					id: 'SHR-ACL-001', domain: 'sharing', title: 'Owner rule', status: 'validated', rev: 1, fresh: true,
					statement: 'Only the owner creates a share.', invariants: [], scenarios: [], errors: [],
					links: [], terms: [], comments: [], blocking: []
				}
			},
			ingresses: [],
			ingress_details: {},
			inbox: [],
			decisions: [],
			decision_details: {},
			comments: [],
			files: { files: [] },
			file_contents: {},
			verify: { ok: true, documents: [] },
			report: { rules: [], ingresses: [] }
		};
		const env = bootUI('#/overview', {
			'GET data.json': () => jsonRes(snapshot)
		}, { static: true });
		await flush(25);

		assert(document.body.classList.contains('is-static'), 'body marked as static site');
		assert(document.getElementById('token-button').hidden, 'review token control hidden in static mode');
		assert(document.getElementById('sidebar-note').textContent.includes('Static snapshot'), 'sidebar tells that the site is a static snapshot');
		const overviewText = document.getElementById('app').textContent;
		assert(overviewText.includes('Overview') && overviewText.includes('Validation progress'), 'overview rendered from snapshot: ' + overviewText.slice(0, 800));
		assert(env.calls.some(c => c.url === 'data.json'), 'static snapshot data.json loaded');
		assert(!env.calls.some(c => String(c.url).indexOf('/api/') === 0), 'overview made no API request');

		window.location.hash = '#/rules/SHR-ACL-001';
		await flush(25);
		const ruleText = document.getElementById('app').textContent;
		assert(ruleText.includes('Only the owner creates a share.'), 'rule detail rendered from snapshot');
		assert(!env.calls.some(c => String(c.url).indexOf('/api/') === 0), 'rule detail made no API request');

		const form = document.querySelector('form[data-role="add-comment"]');
		assert(form, 'comment form exists in DOM behind static CSS');
		const textarea = form.querySelector('textarea[name="text"]');
		textarea.value = 'Try comment';
		form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
		await flush(20);
		const feedback = form.querySelector('[data-role="feedback"]');
		assert(feedback && feedback.textContent.includes('read-only'), 'write action shows read-only error: ' + (feedback ? feedback.textContent : ''));
		assert(!env.calls.some(c => String(c.url).indexOf('/api/') === 0), 'write action sent no API request');
	`)
}
