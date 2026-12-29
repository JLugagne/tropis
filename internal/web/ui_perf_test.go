package web

import "testing"

func TestUIAvoidsRedundantOverviewCallsOnBootAndNavigation(t *testing.T) {
	runAppJSBehavior(t, `
		const env = bootUI('#/overview', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: { total: 2, validated: 2 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/inbox': () => jsonRes([]),
			'GET /api/rules': () => jsonRes([
				{ id: 'WEB-AA-001', domain: 'web', title: 'One', status: 'validated', rev: 1, fresh: true }
			]),
			'GET /api/decisions': () => jsonRes([]),
			'GET /api/domains': () => jsonRes([]),
			'GET /api/verify': () => jsonRes({ ok: true, stale_count: 0, missing_count: 0, unknown_count: 0, malformed_count: 0, orphan_count: 0, documents: [], issues: [] })
		});
		await flush(20);

		const overviewCallsAfterBoot = env.calls.filter(c => c.pathOnly === '/api/overview').length;
		assert(overviewCallsAfterBoot === 1, 'boot on #/overview should call /api/overview once, got ' + overviewCallsAfterBoot);

		window.location.hash = '#/rules';
		await flush(20);
		window.location.hash = '#/verify';
		await flush(20);

		const overviewCallsAfterNav = env.calls.filter(c => c.pathOnly === '/api/overview').length;
		assert(overviewCallsAfterNav === 1, 'navigating to #/rules and #/verify should not re-call /api/overview, got ' + overviewCallsAfterNav);
		const verifyCalls = env.calls.filter(c => c.pathOnly === '/api/verify').length;
		assert(verifyCalls === 1, '#/verify should call /api/verify once, got ' + verifyCalls);
	`)
}

func TestUIVerifyAndReportPaginateLargeFailureLists(t *testing.T) {
	runAppJSBehavior(t, `
		const docs = [];
		const issues = [];
		const reportRules = [];
		for (let i = 1; i <= 75; i++) {
			const id = 'BIG-TST-' + String(i).padStart(3, '0');
			docs.push({
				id: id, kind: 'rule', status: 'validated', ok: false,
				rows: [{ document: id, unit: 'S1', kind: 'test', status: 'MISSING', required: true, locations: [] }]
			});
			issues.push({ kind: 'stale', document: id, unit: 'S1', tag_kind: 'test', file: 'pkg/f.go', line: i, message: 'stale ' + id });
			reportRules.push({
				id: id, domain: 'big', title: 'Rule ' + i, status: 'validated', hash: 'aaaa1111', traceable: true,
				tags: [{ kind: 'implements', file: 'pkg/f.go', line: i, hash: '00000000', current_hash: 'aaaa1111', status: 'STALE' }],
				units: []
			});
		}
		bootUI('#/verify', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: { total: 75, validated: 75 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: false, stale: 75, missing: 75 } }),
			'GET /api/verify': () => jsonRes({ ok: false, stale_count: 75, missing_count: 75, unknown_count: 0, malformed_count: 0, orphan_count: 75, documents: docs, issues: issues }),
			'GET /api/domains': () => jsonRes([{ domain: 'big', prefix: 'BIG', title: 'Big', rules_total: 75, rules_validated: 75 }]),
			'GET /api/report': () => jsonRes({ rules: reportRules, ingresses: [] })
		});
		await flush(25);

		// Verify view paginates issues and documents to 50 initially, and keeps details collapsed when > 10.
		assert(document.querySelectorAll('#verify-issues-body .issue-item').length === 50, 'verify issues paginated to 50 initially');
		assert(document.getElementById('verify-issues-more'), 'verify issues Show more button shown');
		assert(document.querySelectorAll('#verify-docs .doc-details').length === 50, 'verify docs paginated to 50 initially');
		assert(document.querySelectorAll('#verify-docs .doc-details[open]').length === 0, 'verify docs stay collapsed by default when > 10');

		document.getElementById('verify-docs-more').click();
		await flush(5);
		assert(document.querySelectorAll('#verify-docs .doc-details').length === 75, 'Show more reveals remaining 25 docs');

		// Report view paginates rules to 50 initially and keeps details collapsed when > 10.
		window.location.hash = '#/report';
		await flush(25);
		assert(document.querySelectorAll('#report-matrix .doc-details').length === 50, 'report rules paginated to 50 initially');
		assert(document.querySelectorAll('#report-matrix .doc-details[open]').length === 0, 'report rules stay collapsed when > 10');
		document.getElementById('report-rules-all').click();
		await flush(5);
		assert(document.querySelectorAll('#report-matrix .doc-details').length === 75, 'Show all reveals all 75 report rules');
	`)
}
