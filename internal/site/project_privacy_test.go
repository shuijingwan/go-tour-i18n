package site

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/shuijingwan/go-tour-i18n/internal/releasecontract"
	"github.com/shuijingwan/go-tour-i18n/internal/tour"
)

const privacyFixtureBody = `<section id="privacy"><h2>Fixture privacy heading</h2><p>Fixture disclosure.</p><button type="button" data-project-privacy-revoke hidden>Fixture settings</button></section>`

func privacyReleaseFixture(t *testing.T, locale, origin string, bodies map[string][]byte, withTour bool, extra fstest.MapFS) fstest.MapFS {
	t.Helper()
	f := fstest.MapFS{"js/site.js": {Data: []byte("// fixture")}}
	for name, file := range extra {
		f[name] = file
	}
	routes := make([]string, 0, len(bodies)+1)
	pages := map[string]string{}
	for route, body := range bodies {
		routes = append(routes, route)
		name := "site/pages/" + releasecontract.Digest([]byte(route)) + ".html"
		pages[route] = name
		f[name] = &fstest.MapFile{Data: body}
	}
	if withTour {
		routes = append(routes, "/tour/welcome/1")
	}
	sort.Strings(routes)
	aliases := map[string]string{}
	if pages["/translation/"] != "" {
		aliases["/translation"] = "/translation/"
	}
	var planPages []map[string]string
	for _, route := range routes {
		if body, ok := bodies[route]; ok {
			planPages = append(planPages, map[string]string{"route": route, "family": route, "format": "html", "source": "fixture.html", "html": string(body)})
		}
	}
	plan, err := json.Marshal(map[string]any{"schema": "go-learning/preview-browser-plan/v1", "locale": locale, "families": routes, "canonical_routes": routes, "pages": planPages})
	if err != nil {
		t.Fatal(err)
	}
	f[releasecontract.BrowserPlanPath] = &fstest.MapFile{Data: plan}
	policy, assetOrigin := releasecontract.ProductionAssetDelivery(locale, origin)
	a := &releasecontract.Artifact{
		Schema: releasecontract.Schema, Locale: locale, Origin: origin, CoverageIdentity: strings.Repeat("1", 64),
		Routes: routes, Families: routes, Pages: pages, Aliases: aliases,
		Inputs: map[string]string{"input": strings.Repeat("2", 64)}, Files: map[string]string{},
		AssetPolicy: policy, AssetOrigin: assetOrigin, SharedAssets: map[string]string{},
	}
	for name, b := range f {
		if name != "tour/site-metadata.json" {
			a.Files[name] = releasecontract.Digest(b.Data)
		}
	}
	a.SharedAssets["js/site.js"] = a.Files["js/site.js"]
	a.SharedAssetsIdentity = releasecontract.Identity(a.SharedAssets)
	a.Identity = a.ID()
	manifest, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	f[releasecontract.Path] = &fstest.MapFile{Data: manifest}
	return f
}

func privacyTestPage(body string) []byte {
	return []byte(`<html><head><meta name="description" content="Fixture SEO"><script src="/_/site-runtime/js/site.js"></script><script src="/js/hats.js"></script></head><body><main>` + body + `</main><footer><div data-project-footer-row="legal"><a href="/translation/#privacy" target="_self">Fixture privacy link</a></div></footer></body></html>`)
}

func TestPrivacyDisclosureReleaseRoutePolicy(t *testing.T) {
	const controller = `<script>fixtureConsentController()</script>`
	const standalone = `<script src="https://fundingchoicesmessages.google.com/fixture"></script>`
	const ads = `<script src="https://pagead2.googlesyndication.com/fixture"></script>`
	t.Setenv("TOUR_ANALYTICS", controller+"<!-- tour-standalone-cmp -->"+standalone+"<!-- /tour-standalone-cmp -->")
	t.Setenv("TOUR_AD_HTML", ads)
	for _, tc := range []struct {
		locale, origin string
		adsAllowed     bool
	}{
		{"zh-CN", "https://go-dev.shuijingwanwq.com", true},
		{"ja-JP", "https://ja-go-dev.shuijingwanwq.com", true},
		{"sw-TZ", "https://sw-go-dev.shuijingwanwq.com", false},
		{"kk-KZ", "https://kk-go-dev.shuijingwanwq.com", false},
		{"fa-IR", "https://fa-go-dev.shuijingwanwq.com", false},
		{"am-ET", "https://am-go-dev.shuijingwanwq.com", false},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			for _, project := range []string{"", "Legacy project", privacyFixtureBody} {
				bodies := map[string][]byte{"/": privacyTestPage("Homepage"), "/doc/tutorial/getting-started": privacyTestPage("Docs"), "/doc/": privacyTestPage("Ordinary docs")}
				if project != "" {
					bodies["/translation/"] = privacyTestPage(project)
				}
				f := privacyReleaseFixture(t, tc.locale, tc.origin, bodies, false, nil)
				for _, runtimeHead := range []bool{false, true} {
					h, err := NewReleaseHandler(f, tc.locale, nil, runtimeHead)
					if err != nil {
						t.Fatal(err)
					}
					for _, route := range []string{"/", "/doc/", "/doc/tutorial/getting-started", "/translation/", "/translation/#privacy", "/translation/?fc=alwaysshow&fctype=gdpr#privacy"} {
						w := httptest.NewRecorder()
						h.ServeHTTP(w, httptest.NewRequest("GET", strings.SplitN(route, "#", 2)[0], nil))
						body := w.Body.String()
						privacy := strings.HasPrefix(route, "/translation/")
						if privacy && project == "" {
							if w.Code != 404 {
								t.Fatal("uncovered privacy route served", route)
							}
							continue
						}
						if w.Code != 200 {
							t.Fatalf("%s status=%d", route, w.Code)
						}
						excluded := privacy && project == privacyFixtureBody
						wantRuntime := runtimeHead && !excluded
						wantAds := wantRuntime && route == "/doc/tutorial/getting-started" && tc.adsAllowed
						if strings.Contains(body, controller) != wantRuntime || strings.Contains(body, ads) != wantAds || strings.Contains(body, standalone) != (wantRuntime && !wantAds) {
							t.Fatalf("%s runtime=%v project=%q unexpected injection: %s", route, runtimeHead, project, body)
						}
						if strings.Contains(body, `src="/js/hats.js"`) {
							t.Fatalf("route %s retained the survey", route)
						}
						if excluded {
							if !strings.Contains(body, "Fixture disclosure.") || !strings.Contains(body, "Fixture privacy heading") || !strings.Contains(body, "Fixture SEO") || !strings.Contains(body, `src="/_/site-runtime/js/site.js"`) {
								t.Fatal("privacy content or functional script lost")
							}
							if strings.Contains(body, `href="/#privacy-settings" target="_self">Fixture settings</a>`) != runtimeHead || strings.Contains(body, `data-project-privacy-revoke`) == runtimeHead {
								t.Fatal("privacy settings link not relocated exactly", body)
							}
						}
						if route == "/" {
							wantControl := runtimeHead && project == privacyFixtureBody
							if strings.Contains(body, `id="privacy-settings"`) != wantControl || strings.Contains(body, `data-project-privacy-revoke="" hidden="">Fixture settings</button>`) != wantControl {
								t.Fatal("Homepage withdrawal control mismatch", body)
							}
						}
					}
				}
			}
		})
	}
}

func TestPrivacyDisclosureControlRejectsInvalidDestinations(t *testing.T) {
	for _, body := range []string{
		`<section id="privacy"><h2>Heading</h2></section>`,
		privacyFixtureBody + `<button type="button" data-project-privacy-revoke hidden>Duplicate</button>`,
		strings.Replace(privacyFixtureBody, " hidden", "", 1),
	} {
		if _, _, err := deliverProjectPrivacy(privacyTestPage(body), true); err == nil {
			t.Fatal("invalid source control accepted", body)
		}
	}
	for _, body := range []string{`<main>No shared footer</main>`, `<div data-project-footer-row="legal"></div><div id="privacy-settings"></div>`} {
		_, button, err := deliverProjectPrivacy(privacyTestPage(privacyFixtureBody), true)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := installProjectPrivacyControl([]byte(body), button); err == nil {
			t.Fatal("invalid Homepage destination accepted", body)
		}
	}
}

func TestPrivacyDisclosureStaticSurveyPolicy(t *testing.T) {
	const scripts = `<script src="/js/hats.js"></script><script src="https://go.dev/js/hats.js?v=1"></script><script src="https://assets-go-dev.shuijingwanwq.com/js/hats.js"></script><script src="/js/site.js"></script><script src="/tour/static/js/support.js"></script>`
	for _, tc := range []struct {
		route, body string
	}{
		{"/translation/", privacyFixtureBody},
		{"/translation/", "Legacy project"},
		{"/", privacyFixtureBody},
		{"/doc/", "Ordinary"},
	} {
		input := []byte(`<html><head>` + scripts + `</head><body><main>` + tc.body + `</main></body></html>`)
		b, err := DeliveryResources(tc.route, input, true)
		if err != nil || bytes.Contains(b, []byte("/js/hats.js")) ||
			!bytes.Contains(b, []byte(`src="/_/site-runtime/js/site.js"`)) || !bytes.Contains(b, []byte(`src="/tour/static/js/support.js"`)) {
			t.Fatal(tc.route, "survey policy / functional resources", string(b), err)
		}
	}
}

func TestSurveyResourceBoundaries(t *testing.T) {
	input := []byte(`<link rel="preload" href="../js/hats.js?v"><script src="//go.dev/js/hats.js"></script><script src="../js/hats.js#test"></script><script src="https://example.org/js/hats.js"></script><script src="/js/hats.js.extra"></script><code>/js/hats.js</code>`)
	for _, project := range []func([]byte, string) ([]byte, error){
		withoutPrivacySurvey, func(b []byte, r string) ([]byte, error) { return DeliveryResources(r, b) },
	} {
		out, err := project(input, "/doc/")
		if err != nil || bytes.Count(out, []byte("hats.js")) != 3 ||
			!bytes.Contains(out, []byte("example.org/js/hats.js")) || !bytes.Contains(out, []byte("hats.js.extra")) || !bytes.Contains(out, []byte("<code>/js/hats.js</code>")) {
			t.Fatal(string(out), err)
		}
	}
}

// Optional isolated real-browser transport. It renders the actual machine-
// verified source target when the engineering caller supplies one, otherwise
// a synthetic disclosure. This never reads or changes a release in Production.
func TestPrivacyDisclosureBrowserFixture(t *testing.T) {
	dir := os.Getenv("GO_TOUR_PRIVACY_BROWSER_FIXTURE_DIR")
	if dir == "" {
		t.Skip("explicit isolated browser fixture")
	}
	const locale, origin = "zh-CN", "https://go-dev.shuijingwanwq.com"
	controller, err := os.ReadFile("../../scripts/analytics-consent.html")
	if err != nil {
		t.Fatal(err)
	}
	const cmp = `<script async src="https://fundingchoicesmessages.google.com/i/pub-12345"></script>`
	const ads = `<script async crossorigin="anonymous" src="https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=ca-pub-12345"></script>`
	analytics := strings.NewReplacer("REPLACE_GA4_ID", "G-TEST123", "<!-- Replace with the complete official independent Funding Choices tag. -->", cmp).Replace(string(controller))
	t.Setenv("TOUR_ANALYTICS", analytics)
	t.Setenv("TOUR_AD_HTML", ads)
	for key, value := range map[string]string{"TOUR_ANALYTICS": analytics, "TOUR_AD_HTML": ads} {
		if err := os.WriteFile(filepath.Join(dir, key), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	routes := []string{"/", "/translation/", "/doc/tutorial/getting-started", "/doc/", "/tour/welcome/1"}
	resolver := &Resolver{origin: origin, routes: map[string]bool{}, canonical: map[string]bool{}, aliases: map[string]string{}}
	for _, route := range routes {
		resolver.routes[route], resolver.canonical[route] = true, true
	}
	ordinary := func(main string) []byte {
		return []byte(`<html><head><script src="/js/hats.js"></script><meta name="viewport" content="width=device-width,initial-scale=1"></head><body><header class="Site-header"><div class="Header-rightContent"></div></header><main>` + main + `</main><footer class="Site-footer"><div class="Footer-links"></div><div class="Footer-bottom"></div></footer></body></html>`)
	}
	projectBody := ordinary(privacyFixtureBody)
	var metadata []byte
	if path := os.Getenv("GO_TOUR_PRIVACY_BROWSER_TARGET"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if releasecontract.Digest(raw) != "86030bec755f987ab63120efe7491110b17424b6a046b34df7fde29d64df9445" {
			t.Fatal("unexpected isolated target SHA")
		}
		c := &Content{Resolver: resolver, Data: map[string][]byte{}, baselineRepository: "https://github.com/golang/website.git", baselineCommit: "fda1870763c2d1c14862ea4943971afb20251f11"}
		for _, name := range []string{"_content/site.tmpl", "_content/menus.yaml", "_content/resources.yaml", "_content/testimonials.yaml"} {
			b, err := os.ReadFile("../../" + name)
			if err != nil {
				t.Fatal(err)
			}
			c.Data[name] = b
		}
		projectBody, err = c.renderPage(locale, ContentPage{Route: "/translation/", Path: "data/site-shell/translation.html", Format: "html", Content: raw})
		if err != nil {
			t.Fatal(err)
		}
		projectBody, err = deliveryResources(locale, origin, "/translation/", projectBody, false)
		if err != nil {
			t.Fatal(err)
		}
		commitTime, err := tour.UpstreamCommitTime(c.baselineCommit)
		if err != nil {
			t.Fatal(err)
		}
		metadata, err = json.Marshal(tour.SiteMetadata{Locale: locale, PublishedAt: "2026-12-21T00:00:00Z", UpstreamCommit: c.baselineCommit, UpstreamCommitTime: commitTime, Pages: 156, Articles: 7})
		if err != nil {
			t.Fatal(err)
		}
		for _, marker := range []string{"googletagmanager.com", "fundingchoicesmessages.google.com", "hm.baidu.com", "adsbygoogle", "/js/hats.js"} {
			if bytes.Contains(projectBody, []byte(marker)) {
				t.Fatal("unexpected static consent script", marker)
			}
		}
	}
	label, err := projectPrivacyHeading(projectBody)
	if err != nil {
		t.Fatal(err)
	}
	projectBody, err = tour.ApplySharedChrome(projectBody, locale, origin, label)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "privacy-static.html"), projectBody, 0600); err != nil {
		t.Fatal(err)
	}
	bodies := map[string][]byte{"/translation/": projectBody}
	for _, route := range routes {
		if route == "/translation/" || strings.HasPrefix(route, "/tour/") {
			continue
		}
		b, err := tour.ApplySharedChrome(ordinary("<h1>"+route+"</h1>"), locale, origin, label)
		if err != nil {
			t.Fatal(err)
		}
		bodies[route] = b
	}
	// Use the existing Angular route/navigation implementation in a small
	// fixture, including the shared chrome's target=_self About link.
	tourAnalytics, err := tour.AnalyticsHTMLForPage(analytics, "")
	if err != nil {
		t.Fatal(err)
	}
	tourBody := `<html><head>` + tourAnalytics + `</head><body><header class="top-bar"><div class="right"></div></header><main>Tour fixture</main><footer class="site-footer"></footer><script src="/angular.min.js"></script><script>angular.module('privacyFixture',[]).config(['$locationProvider',function(p){p.html5Mode({enabled:true,requireBase:false});}]);angular.bootstrap(document.documentElement,['privacyFixture']);window.__tourFixtureReady=true;</script></body></html>`
	tourHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, tourBody)
	})
	extra := fstest.MapFS{}
	if metadata != nil {
		extra["tour/site-metadata.json"] = &fstest.MapFile{Data: metadata}
	}
	js, err := os.ReadFile("../../_content/js/site.js")
	if err != nil {
		t.Fatal(err)
	}
	extra["js/site.js"] = &fstest.MapFile{Data: js}
	f := privacyReleaseFixture(t, locale, origin, bodies, true, extra)
	h, err := NewReleaseHandler(f, locale, tourHandler, true)
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]string{"/": "home.html", "/translation/": "privacy.html", "/doc/tutorial/getting-started": "ads.html", "/doc/": "ordinary.html", "/tour/welcome/1": "tour.html", "/_/site-runtime/js/site.js": "site-runtime.js"}
	for route, name := range paths {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", strings.SplitN(route, "#", 2)[0], nil))
		if w.Code != 200 {
			t.Fatalf("fixture %s status=%d", route, w.Code)
		}
		if err := os.WriteFile(filepath.Join(dir, name), w.Body.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

// Use the actual activated non-Tour route sets with sealed, synthetic page
// bodies. Tour's prerender registration is exercised in the tour package.
func TestAnalyticsSiteCoverage(t *testing.T) {
	template, err := os.ReadFile("../../scripts/analytics-consent.html")
	if err != nil {
		t.Fatal(err)
	}
	const cmp = "<script>standaloneCMP()</script>"
	const ad = "<script>nativeCMP()</script>"
	t.Setenv("TOUR_ANALYTICS", strings.NewReplacer("REPLACE_GA4_ID", "G-TEST123", "<!-- Replace with the complete official independent Funding Choices tag. -->", cmp).Replace(string(template)))
	t.Setenv("TOUR_AD_HTML", ad)
	for _, tc := range []struct{ locale, origin string }{
		{"en-GB", "https://en-gb-go-dev.shuijingwanwq.com"},
		{"zh-CN", "https://go-dev.shuijingwanwq.com"},
	} {
		raw, err := os.ReadFile("../../locales/" + tc.locale + "/content-scope.json")
		if err != nil {
			t.Fatal(err)
		}
		var scope struct {
			Packages []struct {
				Routes []string `json:"local_canonical_routes"`
			}
		}
		if err := json.Unmarshal(raw, &scope); err != nil {
			t.Fatal(err)
		}
		bodies := map[string][]byte{}
		for _, pkg := range scope.Packages {
			for _, route := range pkg.Routes {
				if strings.HasPrefix(route, "/tour/") {
					continue
				}
				page := route
				if route == "/translation/" {
					page = privacyFixtureBody
				}
				bodies[route] = privacyTestPage(page)
			}
		}
		if bodies["/"] == nil || bodies["/translation/"] == nil {
			t.Fatal("unexpected site scope", len(bodies))
		}
		h, err := NewReleaseHandler(privacyReleaseFixture(t, tc.locale, tc.origin, bodies, false, nil), tc.locale, nil, true)
		if err != nil {
			t.Fatal(err)
		}
		ads := 0
		for route := range bodies {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
			body := w.Body.String()
			if w.Code != 200 || strings.Contains(body, "hats.js") {
				t.Fatal(tc.locale, route, w.Code)
			}
			want, native := 1, 0
			if route == "/translation/" {
				want = 0
			} else if (AdPolicy{}).Enabled(tc.locale, route, true) {
				native = 1
				ads++
			}
			if strings.Count(body, "const gaID = 'G-TEST123';") != want || strings.Contains(body, "hm.baidu.com") || strings.Contains(body, "_hmt") ||
				strings.Count(body, ad) != native || strings.Count(body, cmp) != want-native {
				t.Fatal(tc.locale, route, "injection")
			}
		}
		t.Logf("%s Site=%d controllers=%d native=%d standalone=%d excluded=1", tc.locale, len(bodies), len(bodies)-1, ads, len(bodies)-1-ads)
	}
}
