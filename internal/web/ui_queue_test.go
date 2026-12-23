package web

import "testing"

// @test(WEB-QUEUE-001.S1#14cf84fa)
// @e2e(WEB-QUEUE-001.S1#14cf84fa)
func TestUIQueueOverviewStartsRuleQueueAndNavigates(t *testing.T) {
	runAppJSBehavior(t, `
		const env = bootUI('#/overview', {
			'GET /api/overview': () => jsonRes({ domains: 0, rules: { total: 2, validated: 1, draft: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/inbox': () => jsonRes([]),
			'GET /api/rules': () => jsonRes([
				{ id: 'WEB-QA-001', domain: 'web', title: 'Draft rule', status: 'draft', rev: 1, fresh: false },
				{ id: 'WEB-QB-001', domain: 'web', title: 'Changed rule', status: 'validated', rev: 2, fresh: false }
			]),
			'GET /api/decisions': () => jsonRes([]),
			'GET /api/domains': () => jsonRes([]),
			'GET /api/rules/WEB-QA-001': () => jsonRes({
				id: 'WEB-QA-001', domain: 'web', title: 'Draft rule', status: 'draft', rev: 1, fresh: false,
				semantic_hash: 'aaaa1111', statement: 'Draft statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			}),
			'GET /api/rules/WEB-QB-001': () => jsonRes({
				id: 'WEB-QB-001', domain: 'web', title: 'Changed rule', status: 'validated', rev: 2, fresh: false,
				semantic_hash: 'bbbb2222', statement: 'Changed statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			})
		});
		await flush(20);

		const start = document.getElementById('start-rule-queue');
		assert(start && start.textContent.includes('Start review queue (2)'), 'overview shows Start review queue control for 2 reviewable rules');
		start.click();
		await flush(20);

		assert(window.location.hash === '#/rules/WEB-QA-001', 'first reviewable rule opened: ' + window.location.hash);
		assert(document.querySelector('.queue-bar'), 'queue bar is shown');
		assert(document.querySelector('.queue-pos').textContent === '1 / 2', 'queue bar shows position 1 / 2');
		const next = document.getElementById('queue-next');
		assert(next && next.getAttribute('href') === '#/rules/WEB-QB-001', 'Next link targets second rule');

		window.location.hash = next.getAttribute('href');
		await flush(20);
		assert(window.location.hash === '#/rules/WEB-QB-001', 'second rule opened');
		assert(document.querySelector('.queue-pos').textContent === '2 / 2', 'queue bar shows position 2 / 2');
		const prev = document.getElementById('queue-prev');
		assert(prev && prev.getAttribute('href') === '#/rules/WEB-QA-001', 'Prev link targets first rule');

		window.location.hash = prev.getAttribute('href');
		await flush(20);
		assert(window.location.hash === '#/rules/WEB-QA-001', 'Prev returned to first rule');
		assert(document.querySelector('.queue-pos').textContent === '1 / 2', 'queue bar shows position 1 / 2 again');
		assert(env.calls.filter(c => c.url === '/api/rules/WEB-QA-001').length >= 2, 'first rule was reloaded on navigation');
	`)
}

// @test(WEB-QUEUE-001.S2#fbaa363b)
// @e2e(WEB-QUEUE-001.S2#fbaa363b)
func TestUIQueueRulesListFilteredQueue(t *testing.T) {
	runAppJSBehavior(t, `
		bootUI('#/rules', {
			'GET /api/overview': () => jsonRes({ domains: 0, rules: { total: 3, validated: 2, draft: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/rules': () => jsonRes([
				{ id: 'WEB-QA-001', domain: 'web', title: 'Draft rule', status: 'draft', rev: 1, fresh: false },
				{ id: 'WEB-QB-001', domain: 'web', title: 'Changed rule', status: 'validated', rev: 2, fresh: false },
				{ id: 'WEB-QC-001', domain: 'web', title: 'Fresh rule', status: 'validated', rev: 3, fresh: true }
			]),
			'GET /api/rules/WEB-QA-001': () => jsonRes({
				id: 'WEB-QA-001', domain: 'web', title: 'Draft rule', status: 'draft', rev: 1, fresh: false,
				semantic_hash: 'aaaa1111', statement: 'Draft statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			}),
			'GET /api/rules/WEB-QB-001': () => jsonRes({
				id: 'WEB-QB-001', domain: 'web', title: 'Changed rule', status: 'validated', rev: 2, fresh: false,
				semantic_hash: 'bbbb2222', statement: 'Changed statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			})
		});
		await flush(20);

		const reviewTab = document.querySelector('[data-status="review"]');
		assert(reviewTab, 'To review status filter is present');
		reviewTab.click();
		await flush(10);

		const reviewBtn = document.getElementById('rules-start-review');
		assert(reviewBtn && reviewBtn.textContent.includes('Review (2)'), 'Review control counts the two filtered rules');
		assert(document.querySelector('#rules-results caption').textContent.includes('2 of 3'), 'table shows two filtered rows');

		reviewBtn.click();
		await flush(20);
		assert(window.location.hash === '#/rules/WEB-QA-001', 'first filtered rule opened');
		assert(document.querySelector('.queue-bar'), 'queue bar is shown');
		assert(document.querySelector('.queue-pos').textContent === '1 / 2', 'queue bar shows position 1 / 2');
		const next = document.getElementById('queue-next');
		assert(next && next.getAttribute('href') === '#/rules/WEB-QB-001', 'queue only contains the two filtered rules');
	`)
}

// @test(WEB-QUEUE-001.S3#5e41796e)
func TestUIQueueValidateAndNextAdvances(t *testing.T) {
	runAppJSBehavior(t, `
		const env = bootUI('#/rules?status=review', {
			'GET /api/overview': () => jsonRes({ domains: 0, rules: { total: 2, validated: 1, draft: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/rules': () => jsonRes([
				{ id: 'WEB-QA-001', domain: 'web', title: 'Draft rule', status: 'draft', rev: 1, fresh: false },
				{ id: 'WEB-QB-001', domain: 'web', title: 'Changed rule', status: 'validated', rev: 2, fresh: false }
			]),
			'GET /api/rules/WEB-QA-001': () => jsonRes({
				id: 'WEB-QA-001', domain: 'web', title: 'Draft rule', status: 'draft', rev: 1, fresh: false,
				semantic_hash: 'aaaa1111', statement: 'Draft statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			}),
			'GET /api/rules/WEB-QB-001': () => jsonRes({
				id: 'WEB-QB-001', domain: 'web', title: 'Changed rule', status: 'validated', rev: 2, fresh: false,
				semantic_hash: 'bbbb2222', statement: 'Changed statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			}),
			'POST /api/rules/WEB-QA-001/validate': () => jsonRes({
				id: 'WEB-QA-001', domain: 'web', title: 'Draft rule', status: 'validated', rev: 1, fresh: true,
				semantic_hash: 'aaaa1111', validated_hash: 'aaaa1111', statement: 'Draft statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			})
		}, { reviewAuth: 'none' });
		await flush(20);

		document.getElementById('rules-start-review').click();
		await flush(20);
		assert(document.querySelector('.queue-pos').textContent === '1 / 2', 'first rule is at 1 / 2');
		const validateNext = document.getElementById('rule-validate-next');
		assert(validateNext && validateNext.textContent.includes('Validate & Next'), 'Validate & Next action is shown for non-final item');

		validateNext.click();
		await flush(5);
		const modal = document.querySelector('.modal');
		assert(modal && modal.textContent.includes('Validate rule WEB-QA-001'), 'confirmation modal opened');
		modal.querySelector('.button-primary').click();
		await flush(25);

		const posts = env.calls.filter(c => c.method === 'POST' && c.url === '/api/rules/WEB-QA-001/validate');
		assert(posts.length === 1, 'first rule validated once');
		assert(window.location.hash === '#/rules/WEB-QB-001', 'view opened the second rule');
		assert(document.querySelector('.queue-pos').textContent === '2 / 2', 'second rule is at 2 / 2');
		assert(document.getElementById('rule-validate-next').textContent.includes('Validate & Finish'), 'last item shows Validate & Finish');
	`)
}

// @test(WEB-QUEUE-001.S4#23413c62)
func TestUIQueueValidateAndFinishShowsCompletion(t *testing.T) {
	runAppJSBehavior(t, `
		const env = bootUI('#/rules?status=review', {
			'GET /api/overview': () => jsonRes({ domains: 0, rules: { total: 2, validated: 1, draft: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/rules': () => jsonRes([
				{ id: 'WEB-QA-001', domain: 'web', title: 'Draft rule', status: 'draft', rev: 1, fresh: false },
				{ id: 'WEB-QB-001', domain: 'web', title: 'Changed rule', status: 'validated', rev: 2, fresh: false }
			]),
			'GET /api/rules/WEB-QA-001': () => jsonRes({
				id: 'WEB-QA-001', domain: 'web', title: 'Draft rule', status: 'draft', rev: 1, fresh: false,
				semantic_hash: 'aaaa1111', statement: 'Draft statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			}),
			'GET /api/rules/WEB-QB-001': () => jsonRes({
				id: 'WEB-QB-001', domain: 'web', title: 'Changed rule', status: 'validated', rev: 2, fresh: false,
				semantic_hash: 'bbbb2222', statement: 'Changed statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			}),
			'POST /api/rules/WEB-QB-001/validate': () => jsonRes({
				id: 'WEB-QB-001', domain: 'web', title: 'Changed rule', status: 'validated', rev: 2, fresh: true,
				semantic_hash: 'bbbb2222', validated_hash: 'bbbb2222', statement: 'Changed statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			})
		}, { reviewAuth: 'none' });
		await flush(20);

		document.getElementById('rules-start-review').click();
		await flush(20);
		const next = document.getElementById('queue-next');
		window.location.hash = next.getAttribute('href');
		await flush(20);
		assert(document.querySelector('.queue-pos').textContent === '2 / 2', 'last rule is on screen at 2 / 2');

		const validateFinish = document.getElementById('rule-validate-next');
		assert(validateFinish && validateFinish.textContent.includes('Validate & Finish'), 'Validate & Finish action is shown on last item');
		validateFinish.click();
		await flush(5);
		const modal = document.querySelector('.modal');
		assert(modal, 'confirmation modal opened');
		modal.querySelector('.button-primary').click();
		await flush(25);

		const posts = env.calls.filter(c => c.method === 'POST' && c.url === '/api/rules/WEB-QB-001/validate');
		assert(posts.length === 1, 'last rule validated once');
		const appEl = document.getElementById('app');
		assert(appEl.textContent.includes('Review queue complete'), 'completion screen shown');
		assert(appEl.textContent.includes('2 rules'), 'completion screen shows queue item count');
		const chipLinks = appEl.querySelectorAll('a.chip');
		const hrefs = chipLinks.map(function (a) { return a.getAttribute('href'); });
		assert(hrefs.indexOf('#/rules/WEB-QA-001') !== -1 && hrefs.indexOf('#/rules/WEB-QB-001') !== -1, 'completion screen links each queue item');
		assert(appEl.querySelector('a[href="#/overview"]'), 'completion screen provides overview link');
		assert(appEl.querySelector('a[href="#/rules"]'), 'completion screen provides rules list link');
		assert(appEl.querySelector('a[href="#/inbox?status=open"]'), 'completion screen provides open inbox link');
		assert(!document.querySelector('.queue-bar'), 'queue bar cleared after completion');
	`)
}

// @test(WEB-QUEUE-001.S5#102cbf10)
func TestUIQueueOverviewDecisionQueue(t *testing.T) {
	runAppJSBehavior(t, `
		bootUI('#/overview', {
			'GET /api/overview': () => jsonRes({ domains: 0, rules: { total: 1, validated: 1 }, inbox: {}, decisions: { total: 2, proposed: 2 }, comments: {}, verification: { ok: true } }),
			'GET /api/inbox': () => jsonRes([]),
			'GET /api/rules': () => jsonRes([
				{ id: 'WEB-QC-001', domain: 'web', title: 'Fresh rule', status: 'validated', rev: 3, fresh: true }
			]),
			'GET /api/decisions': () => jsonRes([
				{ id: 'ADR-0001', kind: 'adr', title: 'Proposed one', status: 'proposed', rev: 1, fresh: false },
				{ id: 'ADR-0002', kind: 'adr', title: 'Proposed two', status: 'proposed', rev: 1, fresh: false }
			]),
			'GET /api/domains': () => jsonRes([]),
			'GET /api/decisions/ADR-0001': () => jsonRes({
				id: 'ADR-0001', kind: 'adr', title: 'Proposed one', status: 'proposed', rev: 1, fresh: false,
				semantic_hash: 'dec11111', context: 'Context.', decision: 'Decision.', consequences: 'Consequences.',
				alternatives: [], links: [], comments: [], blocking: []
			}),
			'GET /api/decisions/ADR-0002': () => jsonRes({
				id: 'ADR-0002', kind: 'adr', title: 'Proposed two', status: 'proposed', rev: 1, fresh: false,
				semantic_hash: 'dec22222', context: 'Context.', decision: 'Decision.', consequences: 'Consequences.',
				alternatives: [], links: [], comments: [], blocking: []
			})
		});
		await flush(20);

		assert(!document.getElementById('start-rule-queue'), 'no rule queue control when no reviewable rule exists');
		const startDec = document.getElementById('start-decision-queue');
		assert(startDec && startDec.textContent.includes('Review decisions (2)'), 'overview shows Review decisions control');
		startDec.click();
		await flush(20);

		assert(window.location.hash === '#/decisions/ADR-0001', 'first proposed decision opened');
		assert(document.querySelector('.queue-bar'), 'decision detail shows queue bar');
		assert(document.querySelector('.queue-pos').textContent === '1 / 2', 'decision queue starts at 1 / 2');
		const next = document.getElementById('queue-next');
		assert(next && next.getAttribute('href') === '#/decisions/ADR-0002', 'decision queue links to next decision');
	`)
}

// @test(WEB-QUEUE-001.S6#17cce2a1)
func TestUIQueueInboxKeyboardNavigation(t *testing.T) {
	runAppJSBehavior(t, `
		const items = [
			{ id: 'INB-0001', kind: 'question', status: 'open', blocking: false, opened_by: 'human', assigned_to: 'human', title: 'First question', target: ['WEB-QA-001'], thread: [] },
			{ id: 'INB-0002', kind: 'question', status: 'open', blocking: false, opened_by: 'human', assigned_to: 'human', title: 'Second question', target: ['WEB-QA-001'], thread: [] },
			{ id: 'INB-0003', kind: 'question', status: 'open', blocking: false, opened_by: 'human', assigned_to: 'human', title: 'Third question', target: ['WEB-QA-001'], thread: [] }
		];
		const inboxDetail = function (id) {
			return items.find(function (item) { return item.id === id; });
		};
		bootUI('#/inbox', {
			'GET /api/overview': () => jsonRes({ domains: 0, rules: { total: 0 }, inbox: { total: 3, open: 3 }, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/inbox': () => jsonRes(items),
			'GET /api/inbox/INB-0001': () => jsonRes(inboxDetail('INB-0001')),
			'GET /api/inbox/INB-0002': () => jsonRes(inboxDetail('INB-0002')),
			'GET /api/inbox/INB-0003': () => jsonRes(inboxDetail('INB-0003')),
			'GET /api/comments': () => jsonRes([])
		});
		await flush(20);

		document.querySelector('[data-inbox-id="INB-0002"]').click();
		window.location.hash = '#/inbox/INB-0002';
		await flush(20);
		assert(window.location.hash === '#/inbox/INB-0002', 'second inbox item opened');
		assert(document.querySelector('.queue-pos').textContent === '2 / 3', 'inbox queue shows 2 / 3');

		document.dispatchEvent(new Event('keydown', { key: ']', bubbles: true }));
		await flush(20);
		assert(window.location.hash === '#/inbox/INB-0003', '] opened third inbox item: ' + window.location.hash);
		assert(document.querySelector('.queue-pos').textContent === '3 / 3', 'inbox queue shows 3 / 3');

		document.dispatchEvent(new Event('keydown', { key: '[', bubbles: true }));
		await flush(20);
		assert(window.location.hash === '#/inbox/INB-0002', '[ returned to second inbox item: ' + window.location.hash);
		assert(document.querySelector('.queue-pos').textContent === '2 / 3', 'inbox queue shows 2 / 3 again');
	`)
}

// @test(WEB-QUEUE-001.S7#65706316)
func TestUIQueueRejectKeepsQueueActive(t *testing.T) {
	runAppJSBehavior(t, `
		let rejected = false;
		const ruleDetail = function (id, title, status, semantic) {
			return {
				id: id, domain: 'web', title: title, status: status, rev: status === 'draft' ? 1 : 2,
				fresh: false, validated_hash: status === 'draft' ? '' : semantic, semantic_hash: semantic,
				statement: title + ' statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			};
		};
		const env = bootUI('#/rules?status=review', {
			'GET /api/overview': () => jsonRes({ domains: 0, rules: { total: 2, validated: 1, draft: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/rules': () => jsonRes([
				{ id: 'WEB-QA-001', domain: 'web', title: 'Draft rule', status: 'draft', rev: 1, fresh: false },
				{ id: 'WEB-QB-001', domain: 'web', title: 'Changed rule', status: 'validated', rev: 2, fresh: false }
			]),
			'GET /api/rules/WEB-QA-001': () => jsonRes(ruleDetail('WEB-QA-001', 'Draft rule', 'draft', 'aaaa1111')),
			'GET /api/rules/WEB-QB-001': () => jsonRes(ruleDetail('WEB-QB-001', 'Changed rule', rejected ? 'draft' : 'validated', 'bbbb2222')),
			'POST /api/rules/WEB-QB-001/reject': () => {
				rejected = true;
				return jsonRes(ruleDetail('WEB-QB-001', 'Changed rule', 'draft', 'bbbb2222'));
			}
		}, { reviewAuth: 'none' });
		await flush(20);

		document.getElementById('rules-start-review').click();
		await flush(20);
		const next = document.getElementById('queue-next');
		window.location.hash = next.getAttribute('href');
		await flush(20);
		assert(document.querySelector('.queue-pos').textContent === '2 / 2', 'last rule is on screen at 2 / 2');

		document.getElementById('rule-reject-button').click();
		await flush(5);
		const modal = document.querySelector('.modal');
		assert(modal, 'reject reason modal opened');
		modal.querySelector('textarea').value = 'Needs work.';
		modal.querySelector('.button-danger').click();
		await flush(25);

		const rejectPosts = env.calls.filter(c => c.method === 'POST' && c.url === '/api/rules/WEB-QB-001/reject');
		assert(rejectPosts.length === 1, 'rule rejected once');
		assert(String(rejectPosts[0].body).includes('Needs work.'), 'reject body carries reason');
		assert(window.location.hash === '#/rules/WEB-QB-001', 'current rule stays open after rejection');
		assert(document.querySelector('.page-subtitle').textContent.includes('draft'), 'rejected rule reloaded as draft');
		assert(document.querySelector('.queue-bar'), 'queue stays active after rejection');
		assert(document.querySelector('.queue-pos').textContent === '2 / 2', 'queue position is preserved');
	`)
}

// @test(WEB-QUEUE-001.E1#230959bd)
func TestUIQueueReviewErrorsKeepCurrentItem(t *testing.T) {
	runAppJSBehavior(t, `
		const env = bootUI('#/overview', {
			'GET /api/overview': () => jsonRes({ domains: 0, rules: { total: 2, validated: 1, draft: 1 }, inbox: {}, decisions: { total: 2, proposed: 2 }, comments: {}, verification: { ok: true } }),
			'GET /api/inbox': () => jsonRes([]),
			'GET /api/rules': () => jsonRes([
				{ id: 'WEB-QA-001', domain: 'web', title: 'Draft rule', status: 'draft', rev: 1, fresh: false },
				{ id: 'WEB-QB-001', domain: 'web', title: 'Changed rule', status: 'validated', rev: 2, fresh: false }
			]),
			'GET /api/decisions': () => jsonRes([
				{ id: 'ADR-0001', kind: 'adr', title: 'Proposed one', status: 'proposed', rev: 1, fresh: false },
				{ id: 'ADR-0002', kind: 'adr', title: 'Proposed two', status: 'proposed', rev: 1, fresh: false }
			]),
			'GET /api/domains': () => jsonRes([]),
			'GET /api/rules/WEB-QA-001': () => jsonRes({
				id: 'WEB-QA-001', domain: 'web', title: 'Draft rule', status: 'draft', rev: 1, fresh: false,
				semantic_hash: 'aaaa1111', statement: 'Draft statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			}),
			'GET /api/rules/WEB-QB-001': () => jsonRes({
				id: 'WEB-QB-001', domain: 'web', title: 'Changed rule', status: 'validated', rev: 2, fresh: false,
				semantic_hash: 'bbbb2222', statement: 'Changed statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			}),
			'GET /api/decisions/ADR-0001': () => jsonRes({
				id: 'ADR-0001', kind: 'adr', title: 'Proposed one', status: 'proposed', rev: 1, fresh: false,
				semantic_hash: 'dec11111', context: 'Context.', decision: 'Decision.', consequences: 'Consequences.',
				alternatives: [], links: [], comments: [], blocking: []
			}),
			'GET /api/decisions/ADR-0002': () => jsonRes({
				id: 'ADR-0002', kind: 'adr', title: 'Proposed two', status: 'proposed', rev: 1, fresh: false,
				semantic_hash: 'dec22222', context: 'Context.', decision: 'Decision.', consequences: 'Consequences.',
				alternatives: [], links: [], comments: [], blocking: []
			}),
			'POST /api/rules/WEB-QA-001/validate': () => jsonRes({ error: { code: 'CHECK_FAILED', message: 'blocking inbox item open' } }, 422),
			'POST /api/decisions/ADR-0001/accept': () => jsonRes({ error: { code: 'ACCEPT_REFUSED', message: 'decision acceptance refused' } }, 422)
		}, { reviewAuth: 'none' });
		await flush(20);

		document.getElementById('start-rule-queue').click();
		await flush(20);
		assert(document.querySelector('.queue-pos').textContent === '1 / 2', 'rule queue at 1 / 2');
		document.getElementById('rule-validate-next').click();
		await flush(5);
		document.querySelector('.modal .button-primary').click();
		await flush(25);
		assert(document.getElementById('review-feedback').textContent.includes('blocking inbox item open'), 'validate refusal shown in review feedback');
		assert(window.location.hash === '#/rules/WEB-QA-001', 'rule view stays on current item');
		assert(document.querySelector('.queue-bar') && document.querySelector('.queue-pos').textContent === '1 / 2', 'rule queue stays active');
		assert(document.getElementById('rule-validate-next').disabled === false, 'rule validate control re-enabled');

		window.location.hash = '#/decisions';
		await flush(20);
		document.querySelector('[data-dec-id="ADR-0001"]').click();
		window.location.hash = '#/decisions/ADR-0001';
		await flush(20);
		assert(document.querySelector('.queue-pos').textContent === '1 / 2', 'decision queue at 1 / 2');
		document.getElementById('decision-accept-next').click();
		await flush(5);
		document.querySelector('.modal .button-primary').click();
		await flush(25);
		assert(document.getElementById('review-feedback').textContent.includes('decision acceptance refused'), 'accept refusal shown in review feedback');
		assert(window.location.hash === '#/decisions/ADR-0001', 'decision view stays on current item');
		assert(document.querySelector('.queue-bar') && document.querySelector('.queue-pos').textContent === '1 / 2', 'decision queue stays active');
		assert(document.getElementById('decision-accept-next').disabled === false, 'decision accept control re-enabled');
		assert(env.calls.some(c => c.method === 'POST' && c.url === '/api/decisions/ADR-0001/accept'), 'accept request was sent');
	`)
}

// @test(WEB-QUEUE-001.E2#2f16c08c)
func TestUIQueueHidesBarForDocumentOutsideQueue(t *testing.T) {
	runAppJSBehavior(t, `
		bootUI('#/rules?status=review', {
			'GET /api/overview': () => jsonRes({ domains: 0, rules: { total: 3, validated: 2, draft: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/rules': () => jsonRes([
				{ id: 'WEB-QA-001', domain: 'web', title: 'Draft rule', status: 'draft', rev: 1, fresh: false },
				{ id: 'WEB-QB-001', domain: 'web', title: 'Changed rule', status: 'validated', rev: 2, fresh: false },
				{ id: 'WEB-QC-001', domain: 'web', title: 'Fresh rule', status: 'validated', rev: 3, fresh: true }
			]),
			'GET /api/rules/WEB-QA-001': () => jsonRes({
				id: 'WEB-QA-001', domain: 'web', title: 'Draft rule', status: 'draft', rev: 1, fresh: false,
				semantic_hash: 'aaaa1111', statement: 'Draft statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			}),
			'GET /api/rules/WEB-QB-001': () => jsonRes({
				id: 'WEB-QB-001', domain: 'web', title: 'Changed rule', status: 'validated', rev: 2, fresh: false,
				semantic_hash: 'bbbb2222', statement: 'Changed statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			}),
			'GET /api/rules/WEB-QC-001': () => jsonRes({
				id: 'WEB-QC-001', domain: 'web', title: 'Fresh rule', status: 'validated', rev: 3, fresh: true,
				semantic_hash: 'cccc3333', validated_hash: 'cccc3333', statement: 'Fresh statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			})
		});
		await flush(20);

		document.getElementById('rules-start-review').click();
		await flush(20);
		assert(document.querySelector('.queue-pos').textContent === '1 / 2', 'filtered queue active on first rule');

		window.location.hash = '#/rules/WEB-QC-001';
		await flush(20);
		assert(window.location.hash === '#/rules/WEB-QC-001', 'opened rule outside active queue');
		assert(!document.querySelector('.queue-bar'), 'queue bar hidden for document outside queue ids');
		assert(!document.getElementById('queue-prev'), 'no Prev control shown');
		assert(!document.getElementById('queue-next'), 'no Next control shown');
		const crumb = document.querySelector('.breadcrumb');
		assert(crumb && !crumb.textContent.includes('Prev') && !crumb.textContent.includes('Next'), 'breadcrumb shows no Prev or Next controls');
	`)
}

// @test(WEB-QUEUE-001.E3#d09f483c)
func TestUIQueueFilterWithNoMatchDisablesReview(t *testing.T) {
	runAppJSBehavior(t, `
		const env = bootUI('#/rules?status=review', {
			'GET /api/overview': () => jsonRes({ domains: 0, rules: { total: 1, validated: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/rules': () => jsonRes([
				{ id: 'WEB-QC-001', domain: 'web', title: 'Fresh rule', status: 'validated', rev: 3, fresh: true }
			])
		});
		await flush(20);

		const reviewBtn = document.getElementById('rules-start-review');
		assert(reviewBtn && reviewBtn.disabled === true, 'Review control is disabled when active filter matches no rule');
		assert(reviewBtn.textContent.trim() === 'Review', 'disabled Review control has plain label');
		assert(document.getElementById('rules-results').textContent.includes('No rules match the current filters.'), 'empty filtered state shown');

		reviewBtn.click();
		await flush(20);
		assert(window.location.hash === '#/rules?status=review', 'review click did not start a queue');
		assert(!document.querySelector('.queue-bar'), 'no queue bar started');
		assert(env.calls.filter(c => c.url.indexOf('/api/rules/') === 0).length === 0, 'no rule detail fetched');
	`)
}

// @test(WEB-QUEUE-001.S8#eb1bf0ed)
func TestUIQueueDomainTableOfContentsNavigatesDirectly(t *testing.T) {
	runAppJSBehavior(t, `
		bootUI('#/domains/cli', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: { total: 3, validated: 2, draft: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/domains/cli': () => jsonRes({
				domain: 'cli', prefix: 'CLI', title: 'CLI', description: 'CLI domain.',
				depends_on: [], depended_by: [], glossary: [], ingresses: [],
				rules: [
					{ id: 'CLI-AA-001', domain: 'cli', title: 'First CLI rule', status: 'validated', rev: 1, fresh: true },
					{ id: 'CLI-BB-001', domain: 'cli', title: 'Second CLI rule', status: 'draft', rev: 1, fresh: false },
					{ id: 'CLI-CC-001', domain: 'cli', title: 'Third CLI rule', status: 'validated', rev: 2, fresh: false }
				]
			}),
			'GET /api/rules/CLI-AA-001': () => jsonRes({
				id: 'CLI-AA-001', domain: 'cli', title: 'First CLI rule', status: 'validated', rev: 1, fresh: true,
				semantic_hash: 'aaaa1111', validated_hash: 'aaaa1111', statement: 'First statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			}),
			'GET /api/rules/CLI-CC-001': () => jsonRes({
				id: 'CLI-CC-001', domain: 'cli', title: 'Third CLI rule', status: 'validated', rev: 2, fresh: false,
				semantic_hash: 'cccc3333', validated_hash: 'cccc0000', statement: 'Third statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			})
		});
		await flush(20);

		const firstLink = document.querySelector('[data-dom-rule="CLI-AA-001"]');
		assert(firstLink, 'domain view renders first rule link');
		firstLink.click();
		window.location.hash = firstLink.getAttribute('href');
		await flush(20);

		const toc = document.querySelector('.rail-toc');
		assert(toc, 'side rail renders a queue table of contents');
		const items = toc.querySelectorAll('.toc-item');
		assert(items.length === 3, 'TOC lists all 3 domain rules, got ' + items.length);
		assert(items[0].getAttribute('aria-current') === 'page', 'first rule is marked current in TOC');
		assert(items[2].getAttribute('href') === '#/rules/CLI-CC-001', 'third TOC item links directly to CLI-CC-001');

		window.location.hash = items[2].getAttribute('href');
		await flush(20);

		assert(window.location.hash === '#/rules/CLI-CC-001', 'navigated directly to third rule');
		assert(document.querySelector('.queue-pos').textContent === '3 / 3', 'queue position updated to 3 / 3');
		const currentToc = document.querySelector('.rail-toc .toc-item[aria-current="page"]');
		assert(currentToc && currentToc.getAttribute('data-toc-id') === 'CLI-CC-001', 'third rule is marked current in TOC');
	`)
}

func TestUIRuleDirectLoadShowsDomainTableOfContents(t *testing.T) {
	runAppJSBehavior(t, `
		bootUI('#/rules/CLI-BB-001', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: { total: 2, validated: 2 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/rules/CLI-BB-001': () => jsonRes({
				id: 'CLI-BB-001', domain: 'cli', title: 'Second CLI rule', status: 'validated', rev: 1, fresh: true,
				semantic_hash: 'bbbb2222', validated_hash: 'bbbb2222', statement: 'Second statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			}),
			'GET /api/domains/cli': () => jsonRes({
				domain: 'cli', prefix: 'CLI', title: 'CLI', description: 'CLI domain.',
				depends_on: [], depended_by: [], glossary: [], ingresses: [],
				rules: [
					{ id: 'CLI-AA-001', domain: 'cli', title: 'First CLI rule', status: 'validated', rev: 1, fresh: true },
					{ id: 'CLI-BB-001', domain: 'cli', title: 'Second CLI rule', status: 'validated', rev: 1, fresh: true }
				]
			})
		});
		await flush(25);

		const toc = document.querySelector('.rail-toc');
		assert(toc, 'direct rule view loads domain TOC in side rail');
		const items = toc.querySelectorAll('.toc-item');
		assert(items.length === 2, 'domain TOC lists both rules of domain cli');
		const currentToc = toc.querySelector('.toc-item[aria-current="page"]');
		assert(currentToc && currentToc.getAttribute('data-toc-id') === 'CLI-BB-001', 'current rule is highlighted in domain TOC');
	`)
}

func TestUIFreshValidatedItemsHideHumanReviewCardAndKeepReopen(t *testing.T) {
	runAppJSBehavior(t, `
		bootUI('#/rules/CLI-OK-001', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: { total: 2, validated: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/domains/cli': () => jsonRes({
				domain: 'cli', prefix: 'CLI', title: 'CLI', description: 'CLI domain.',
				depends_on: [], depended_by: [], glossary: [], ingresses: [],
				rules: [{ id: 'CLI-OK-001', domain: 'cli', title: 'Fresh rule', status: 'validated', rev: 1, fresh: true }]
			}),
			'GET /api/rules/CLI-OK-001': () => jsonRes({
				id: 'CLI-OK-001', domain: 'cli', title: 'Fresh rule', status: 'validated', rev: 1, fresh: true,
				semantic_hash: 'aaaa1111', validated_hash: 'aaaa1111', statement: 'Fresh statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			}),
			'GET /api/rules/CLI-OLD-001': () => jsonRes({
				id: 'CLI-OLD-001', domain: 'cli', title: 'Deprecated rule', status: 'deprecated', rev: 2, fresh: false,
				semantic_hash: 'bbbb2222', statement: 'Old statement.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			}),
			'GET /api/decisions/ADR-0001': () => jsonRes({
				id: 'ADR-0001', kind: 'adr', title: 'Accepted ADR', status: 'accepted', rev: 1, fresh: true,
				semantic_hash: 'cccc3333', validated_hash: 'cccc3333',
				context: 'C', decision: 'D', consequences: 'E',
				alternatives: [], links: [], comments: [], blocking: []
			})
		}, { reviewAuth: 'none' });
		await flush(25);

		// Validated + fresh rule: no Human review card, no validate buttons, Reopen/Reject still accessible in Quick actions.
		assert(!document.querySelector('.rail-card--review'), 'fresh validated rule hides Human review card');
		assert(!document.getElementById('rule-validate-button'), 'fresh validated rule hides Validate button');
		assert(!document.getElementById('rule-validate-next'), 'fresh validated rule hides Validate & Next button');
		assert(document.getElementById('rule-reject-button'), 'fresh validated rule keeps Reopen/Reject button in Quick actions');

		// Deprecated rule: neither Human review card nor Reject button.
		window.location.hash = '#/rules/CLI-OLD-001';
		await flush(20);
		assert(!document.querySelector('.rail-card--review'), 'deprecated rule hides Human review card');
		assert(!document.getElementById('rule-reject-button'), 'deprecated rule hides Reject button');

		// Accepted + fresh decision: no Human review card, Reopen/Reject kept in Quick actions.
		window.location.hash = '#/decisions/ADR-0001';
		await flush(20);
		assert(!document.querySelector('.rail-card--review'), 'fresh accepted decision hides Human review card');
		assert(!document.getElementById('decision-accept-button'), 'fresh accepted decision hides Accept button');
		assert(document.getElementById('decision-reject-button'), 'fresh accepted decision keeps Reopen/Reject button');
	`)
}

func TestUIExtractedRuleBadgeFilterAndReviewCard(t *testing.T) {
	runAppJSBehavior(t, `
		bootUI('#/rules', {
			'GET /api/overview': () => jsonRes({
				domains: 1,
				rules: { total: 3, validated: 1, draft: 1, extracted: 1 },
				inbox: {}, decisions: {}, comments: {}, verification: { ok: true }
			}),
			'GET /api/domains': () => jsonRes([
				{ domain: 'legacy', prefix: 'LEG', title: 'Legacy', rules_total: 3, rules_validated: 1, rules_draft: 1, rules_extracted: 1, glossary_count: 1, ingress_count: 0 }
			]),
			'GET /api/inbox': () => jsonRes([]),
			'GET /api/decisions': () => jsonRes([]),
			'GET /api/rules': () => jsonRes([
				{ id: 'LEG-AA-001', domain: 'legacy', title: 'Draft rule', status: 'draft', rev: 1, fresh: false },
				{ id: 'LEG-BB-001', domain: 'legacy', title: 'Extracted legacy rule', status: 'extracted', rev: 1, fresh: false },
				{ id: 'LEG-CC-001', domain: 'legacy', title: 'Validated rule', status: 'validated', rev: 2, fresh: true }
			]),
			'GET /api/rules/LEG-BB-001': () => jsonRes({
				id: 'LEG-BB-001', domain: 'legacy', title: 'Extracted legacy rule', status: 'extracted', rev: 1, fresh: false,
				semantic_hash: 'eeee1111', statement: 'Observed legacy behavior.',
				invariants: [], scenarios: [], errors: [], links: [], terms: [], comments: [], blocking: []
			}),
			'GET /api/domains/legacy': () => jsonRes({
				domain: 'legacy', prefix: 'LEG', title: 'Legacy', description: 'Legacy domain.',
				depends_on: [], depended_by: [], glossary: [], ingresses: [],
				rules: [
					{ id: 'LEG-AA-001', domain: 'legacy', title: 'Draft rule', status: 'draft', rev: 1, fresh: false },
					{ id: 'LEG-BB-001', domain: 'legacy', title: 'Extracted legacy rule', status: 'extracted', rev: 1, fresh: false },
					{ id: 'LEG-CC-001', domain: 'legacy', title: 'Validated rule', status: 'validated', rev: 2, fresh: true }
				]
			})
		}, { reviewAuth: 'none' });
		await flush(25);

		// Rules list has a dedicated Extracted tab and counts extracted in To review.
		const extTab = document.querySelector('[data-status="extracted"]');
		assert(extTab && extTab.textContent.includes('Extracted'), 'Extracted status tab is present');
		const reviewTab = document.querySelector('[data-status="review"]');
		assert(reviewTab && reviewTab.textContent.includes('2'), 'To review includes both draft and extracted rules');
		assert(document.querySelector('.badge-extracted'), 'extracted badge is rendered in rules list');

		extTab.click();
		await flush(10);
		assert(document.querySelector('#rules-results caption').textContent.includes('1 of 3'), 'Extracted tab filters down to 1 rule');

		// Open the extracted rule detail view: shows extracted badge, Human review card, and extracted TOC dot.
		window.location.hash = '#/rules/LEG-BB-001';
		await flush(25);
		assert(document.querySelector('.badge-extracted'), 'extracted badge is shown on detail view');
		assert(document.querySelector('.rail-card--review'), 'extracted rule shows Human review card');
		assert(document.getElementById('rule-validate-button'), 'extracted rule allows Validate');
		assert(document.getElementById('rule-reject-button'), 'extracted rule allows Reject');
		assert(document.querySelector('.rail-toc .toc-dot--extracted'), 'extracted rule has dedicated TOC dot class');

		// Overview includes extracted rules in Start review queue (2).
		window.location.hash = '#/overview';
		await flush(25);
		const start = document.getElementById('start-rule-queue');
		assert(start && start.textContent.includes('Start review queue (2)'), 'Overview review queue includes draft + extracted rules');
	`)
}
