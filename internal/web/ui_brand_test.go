package web

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// @test(WEB-BRAND-001.S1#3f16f29a)
func TestUIBrandTopBarLinkOpensOverview(t *testing.T) {
	runAppJSBehavior(t, `
		bootUI('#/domains', {
			'GET /api/overview': () => jsonRes({
				domains: 1,
				rules: { total: 1, validated: 1 },
				inbox: {},
				decisions: {},
				comments: {},
				verification: { ok: true }
			}),
			'GET /api/domains': () => jsonRes([
				{ domain: 'web', prefix: 'WEB', title: 'Web', rules_total: 1, rules_validated: 1, ingress_count: 0, depends_on: [], depended_by: [] }
			]),
			'GET /api/inbox': () => jsonRes([]),
			'GET /api/rules': () => jsonRes([]),
			'GET /api/decisions': () => jsonRes([])
		});
		await flush(15);

		const brand = document.querySelector('header.topbar a.brand');
		assert(brand, 'top bar brand link exists');
		assert(brand.getAttribute('href') === '#/overview', 'brand link targets the overview view: ' + brand.getAttribute('href'));
		assert(brand.getAttribute('aria-label') === 'tropis overview', 'brand link has accessible label');

		const mark = brand.querySelector('svg.brand-mark');
		assert(mark, 'brand link contains inline SVG mark');
		assert(mark.querySelectorAll('path.brand-mark-hull').length === 2, 'brand mark has two hull paths');
		assert(mark.querySelectorAll('path.brand-mark-keel').length === 1, 'brand mark has one keel path');

		const name = brand.querySelector('.brand-name');
		const greek = brand.querySelector('.brand-greek');
		assert(name && name.textContent === 'tropis', 'brand link shows name tropis');
		assert(greek && greek.textContent === 'τρόπις', 'brand link shows Greek subtitle τρόπις');

		// Selecting the brand link navigates to the overview view.
		brand.click();
		window.location.hash = brand.getAttribute('href');
		await flush(20);

		assert(window.location.hash === '#/overview', 'brand selection changed route to overview: ' + window.location.hash);
		const appText = document.getElementById('app').textContent;
		assert(appText.includes('Overview') && appText.includes('Validation progress'), 'overview view rendered after brand selection');
	`)
}

// @test(WEB-BRAND-001.S2#0326044a)
func TestUIThemeControlCyclesFromAutoToDarkAndStores(t *testing.T) {
	runAppJSBehavior(t, `
		bootUI('#/domains', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: { total: 1, validated: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/domains': () => jsonRes([])
		});
		await flush(15);

		const html = document.documentElement;
		const button = document.getElementById('theme-button');
		assert(html.getAttribute('data-theme') === null, 'starts in auto theme without data-theme');
		assert(button.textContent.includes('Theme: auto'), 'theme control starts at auto');

		button.click();
		assert(html.getAttribute('data-theme') === 'light', 'first selection sets data-theme to light');
		assert(window.localStorage.getItem('tropis_theme') === 'light', 'first selection stores light');

		button.click();
		assert(html.getAttribute('data-theme') === 'dark', 'second selection sets data-theme to dark');
		assert(window.localStorage.getItem('tropis_theme') === 'dark', 'second selection stores dark in local storage');
		assert(button.textContent.includes('Theme: dark'), 'theme control shows dark');
	`)
}

// @test(WEB-BRAND-001.S3#7f493adf)
func TestUIThemeRestoresStoredLightBeforeInit(t *testing.T) {
	runAppJSBehavior(t, `
		bootUI('#/domains', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: { total: 1, validated: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/domains': () => jsonRes([])
		}, {
			storageInit(storage) {
				storage.setItem('tropis_theme', 'light');
			}
		});
		await flush(15);

		const html = document.documentElement;
		const button = document.getElementById('theme-button');
		assert(html.getAttribute('data-theme') === 'light', 'reload starts in light mode from stored value');
		assert(button.textContent.includes('Theme: light'), 'theme control shows restored light mode');
		assert(window.localStorage.getItem('tropis_theme') === 'light', 'stored light value is kept on reload');
	`)
}

// @test(WEB-BRAND-001.S4#fe3960bf)
func TestBrandRepositoryAssetsAndServedFavicon(t *testing.T) {
	docsDir := filepath.Join("..", "..", "docs", "assets")
	expected := []string{
		"tropis-favicon.svg",
		"tropis-icon.svg",
		"tropis-icon-dark.svg",
		"tropis-icon-mono.svg",
		"tropis-logo-light.svg",
		"tropis-logo-dark.svg",
		"tropis-logo-stacked.svg",
	}
	ariaLabel := regexp.MustCompile(`aria-label="[^"]+"`)

	for _, name := range expected {
		path := filepath.Join(docsDir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("missing repository brand asset %s: %v", name, err)
			continue
		}
		svg := string(data)
		if !strings.Contains(svg, "<svg") {
			t.Errorf("%s is not an SVG document", name)
		}
		if !strings.Contains(svg, `role="img"`) {
			t.Errorf("%s lacks role=\"img\"", name)
		}
		if !ariaLabel.MatchString(svg) {
			t.Errorf("%s lacks a non-empty aria-label", name)
		}
	}

	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		t.Fatalf("fs.Sub(assets): %v", err)
	}
	faviconBytes, err := fs.ReadFile(sub, "favicon.svg")
	if err != nil {
		t.Fatalf("read served favicon.svg: %v", err)
	}
	favicon := string(faviconBytes)

	hullPaths := []string{
		`d="M19 25 L36 16 C36 51 43 69 54.5 86 V110 C32 87 19 63 19 25 Z"`,
		`d="M101 25 L84 16 C84 51 77 69 65.5 86 V110 C88 87 101 63 101 25 Z"`,
	}
	for _, path := range hullPaths {
		if !strings.Contains(favicon, path) {
			t.Errorf("served favicon.svg missing brand hull path %s", path)
		}
	}
	keelPath := `d="M45 18 H75 L65.5 33 V77 L60 88 L54.5 77 V33 Z"`
	if !strings.Contains(favicon, keelPath) {
		t.Errorf("served favicon.svg missing brand keel path %s", keelPath)
	}
	if !strings.Contains(favicon, "prefers-color-scheme") {
		t.Error("served favicon.svg does not adapt its colors with prefers-color-scheme")
	}
}

// @test(WEB-BRAND-001.S5#21736429)
func TestBrandReadmeBannerUsesDarkAndLightSources(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}
	readme := string(data)

	pictureRe := regexp.MustCompile(`(?s)<picture>.*?</picture>`)
	picture := pictureRe.FindString(readme)
	if picture == "" {
		t.Fatal("README.md banner does not use a <picture> element")
	}

	sourceRe := regexp.MustCompile(`<source\b[^>]*>`)
	sources := sourceRe.FindAllString(picture, -1)
	darkFound := false
	lightFound := false
	for _, source := range sources {
		if strings.Contains(source, `media="(prefers-color-scheme: dark)"`) &&
			strings.Contains(source, `srcset="docs/assets/tropis-logo-dark.svg"`) {
			darkFound = true
		}
		if strings.Contains(source, `media="(prefers-color-scheme: light)"`) &&
			strings.Contains(source, `srcset="docs/assets/tropis-logo-light.svg"`) {
			lightFound = true
		}
	}
	if !darkFound {
		t.Error("README.md banner lacks a dark media source for docs/assets/tropis-logo-dark.svg")
	}
	if !lightFound {
		t.Error("README.md banner lacks a light media source for docs/assets/tropis-logo-light.svg")
	}
}

// @test(WEB-BRAND-001.E1#7b2b5297)
func TestUIThemeWithBlockedStorageFallsBackToAutoAndWorksInMemory(t *testing.T) {
	runAppJSBehavior(t, `
		const blockedStorage = {
			getItem() { throw new Error('local storage blocked'); },
			setItem() { throw new Error('local storage blocked'); },
			removeItem() { throw new Error('local storage blocked'); }
		};
		const env = bootUI('#/domains', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: { total: 1, validated: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/domains': () => jsonRes([])
		}, { localStorage: blockedStorage });
		await flush(15);

		const html = document.documentElement;
		const button = document.getElementById('theme-button');
		assert(html.getAttribute('data-theme') === null, 'blocked storage read falls back to auto');
		assert(button.textContent.includes('Theme: auto'), 'theme control shows auto when storage is blocked');

		button.click();
		assert(html.getAttribute('data-theme') === 'light', 'theme switch works in memory while storage is blocked');
		button.click();
		assert(html.getAttribute('data-theme') === 'dark', 'second theme switch reaches dark while storage is blocked');
		assert(button.textContent.includes('Theme: dark'), 'theme control shows in-memory dark mode');
		assert(env.calls.length > 0, 'app rendered without throwing despite blocked storage');
	`)
}

// @test(WEB-BRAND-001.E2#dbba467b)
func TestUIThemeInvalidStoredValueFallsBackToAuto(t *testing.T) {
	runAppJSBehavior(t, `
		bootUI('#/domains', {
			'GET /api/overview': () => jsonRes({ domains: 1, rules: { total: 1, validated: 1 }, inbox: {}, decisions: {}, comments: {}, verification: { ok: true } }),
			'GET /api/domains': () => jsonRes([])
		}, {
			storageInit(storage) {
				storage.setItem('tropis_theme', 'purple');
			}
		});
		await flush(15);

		const html = document.documentElement;
		const button = document.getElementById('theme-button');
		assert(html.getAttribute('data-theme') === null, 'invalid stored theme falls back to auto without data-theme');
		assert(button.textContent.includes('Theme: auto'), 'invalid stored theme shows auto on theme control');
	`)
}

func TestStylesheetTermTooltipReadableInAutoDarkMode(t *testing.T) {
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		t.Fatalf("fs.Sub(assets): %v", err)
	}
	cssBytes, err := fs.ReadFile(sub, "styles.css")
	if err != nil {
		t.Fatalf("read styles.css: %v", err)
	}
	css := string(cssBytes)

	// Extract the .term-tooltip rule block.
	tooltipBlockRe := regexp.MustCompile(`(?s)\.term-tooltip\s*\{[^}]*\}`)
	tooltipBlock := tooltipBlockRe.FindString(css)
	if tooltipBlock == "" {
		t.Fatal("missing .term-tooltip CSS rule")
	}

	// In auto dark mode (@media prefers-color-scheme: dark), --brand-hull flips to #f8fafc.
	// .term-tooltip uses light text (#f8fafc), so its background must never resolve to var(--brand-hull)
	// without an explicit prefers-color-scheme: dark override.
	if strings.Contains(tooltipBlock, "var(--brand-hull)") {
		re := regexp.MustCompile(`(?s)@media\s*\(prefers-color-scheme:\s*dark\)\s*\{[^}]*\.term-tooltip\b`)
		if !re.MatchString(css) {
			t.Fatal(".term-tooltip uses var(--brand-hull) (white in auto dark mode) without a prefers-color-scheme: dark background override")
		}
	}
	if !strings.Contains(tooltipBlock, "var(--tooltip-bg)") {
		t.Fatalf("expected .term-tooltip to use var(--tooltip-bg), got:\n%s", tooltipBlock)
	}
	mediaRe := regexp.MustCompile(`(?s)@media\s*\(prefers-color-scheme:\s*dark\)\s*\{.*?--tooltip-bg:\s*#1a2942`)
	darkRe := regexp.MustCompile(`(?s):root\[data-theme="dark"\]\s*\{[^}]*--tooltip-bg:\s*#1a2942`)
	if !mediaRe.MatchString(css) || !darkRe.MatchString(css) {
		t.Fatal("--tooltip-bg must be set to a dark surface in both prefers-color-scheme: dark and [data-theme=dark]")
	}
}
