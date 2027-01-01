package site

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/assets"
)

func checkSiteDeliveryOmitsFrozenGTM(t *testing.T) {
	root, _ := filepath.Abs("../..")
	c := &Content{Resolver: &Resolver{origin: "https://locale.example", routes: map[string]bool{"/": true, "/translation/": true}, canonical: map[string]bool{}, aliases: map[string]string{}}, Pages: map[string]ContentPage{}, Data: map[string][]byte{}}
	for _, name := range []string{"site.tmpl", "menus.yaml", "resources.yaml", "testimonials.yaml"} {
		b, err := os.ReadFile(filepath.Join(root, "_content", name))
		if err != nil {
			t.Fatal(err)
		}
		c.Data["_content/"+name] = b
	}
	for _, route := range []string{"/", "/translation/"} {
		c.Pages[route] = ContentPage{Route: route, Path: "fixture.md", Format: "md", Content: []byte("---\ntitle: Fixture\n---\n\nMeaningful Site preview fixture.\n")}
	}
	// The project route now requires its actual accepted source shape.
	// Use the same frozen body as TestTranslationProjectPresentation.
	projectBody, err := os.ReadFile(filepath.Join(root, "data/site-shell/translation.html"))
	if err != nil {
		t.Fatal(err)
	}
	c.Pages["/translation/"] = ContentPage{Route: "/translation/", Path: "data/site-shell/translation.html", Format: "html", Content: projectBody}
	for _, locale := range []string{"zh-CN", "fr-FR"} {
		h, err := c.Compose(locale, nil)
		if err != nil {
			t.Fatal(err)
		}
		for route, page := range c.Pages {
			raw, err := c.renderPage(locale, page)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Count(string(raw), "'gtm.start'") != 2 || !strings.Contains(string(raw), "/ns.html?") {
				t.Fatal("fixture did not reproduce the real frozen shell telemetry")
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
			if w.Code != 200 || strings.Contains(w.Body.String(), "googletagmanager") || strings.Contains(w.Body.String(), "gtm.start") {
				t.Fatal("Preview leaked source GTM", locale, route, w.Code)
			}
			if !strings.Contains(w.Body.String(), `src="/_/site-runtime/js/site.js"`) {
				t.Fatal("download runtime delivery fix lost")
			}
			production, err := DeliveryResources(route, raw)
			if err != nil || strings.Contains(string(production), "googletagmanager") || strings.Contains(string(production), "gtm.start") {
				t.Fatal("Production leaked source GTM", locale, route, err)
			}
			for _, body := range []string{w.Body.String(), string(production)} {
				if strings.Contains(body, "js-cookieNotice") || strings.Contains(body, "policies.google.com/technologies/cookies") {
					t.Fatal("inherited Cookie notice survived", locale, route)
				}
			}
		}
	}
}

func TestSiteTelemetryRemovalIsSourceBound(t *testing.T) {
	for _, development := range []bool{true, false} {
		// Similar domains, ordinary scripts and advertising hooks are not source
		// GTM blocks. Delivery leaves them to the existing browser/ads contracts.
		const outside = `<script src="https://www.googletagmanager.com/unexpected.js"></script><script src="https://example.invalid/required.js"></script><script data-runtime="project-analytics">projectAnalytics()</script><div class="course-ad"></div>`
		got, err := DeliveryResources("/", []byte(outside), development)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"unexpected.js", "required.js", "projectAnalytics()", `class="course-ad"`} {
			if !strings.Contains(string(got), want) {
				t.Fatal("non-source telemetry or functional/advertising content removed", want)
			}
		}
		root, _ := filepath.Abs("../..")
		frozen, err := os.ReadFile(filepath.Join(root, "_content/site.tmpl"))
		if err != nil {
			t.Fatal(err)
		}
		_, tail, opened := strings.Cut(string(frozen), "<script")
		code, _, closed := strings.Cut(tail, "</script>")
		if !opened || !closed {
			t.Fatal("missing frozen bootstrap fixture")
		}
		bootstrap := "<script" + code + "</script>"
		combined := strings.Replace(bootstrap, "</script>", "functionalRuntime();</script>", 1)
		got, err = DeliveryResources("/", []byte(combined), development)
		if err != nil || !strings.Contains(string(got), "functionalRuntime()") || !strings.Contains(string(got), "gtm.start") {
			t.Fatal("script with additional functional code silently removed", err)
		}
		combined = strings.Replace(bootstrap, "<script", `<script onload="functionalRuntime()"`, 1)
		got, err = DeliveryResources("/", []byte(combined), development)
		if err != nil || !strings.Contains(string(got), "functionalRuntime()") {
			t.Fatal("script with functional attributes silently removed", err)
		}
		for _, body := range []string{
			`<!-- Google Tag Manager --><script src="https://example.invalid/required.js"></script><!-- End Google Tag Manager -->`,
			`<!-- Google Tag Manager --><script>functionalRuntime()</script><!-- End Google Tag Manager -->`,
			`<!-- Google Tag Manager -->`,
			`<!-- Google Tag Manager (noscript) --><noscript><iframe src="https://www.googletagmanager.com/functional.html"></iframe></noscript><!-- End Google Tag Manager (noscript) -->`,
		} {
			if _, err := DeliveryResources("/", []byte(body), development); err == nil {
				t.Fatal("unknown or malformed marked content silently removed")
			}
		}
	}
}

func checkReleaseDeliveryResourcesSharedPolicyAcrossSiteFamilies(t *testing.T) {
	const origin = "https://go-dev.shuijingwanwq.com"
	for _, test := range []struct{ locale, prefix string }{{"zh-CN", ""}, {"ja-JP", assets.BaseURL}} {
		for _, route := range []string{"/", "/translation/", "/learn/", "/doc/tutorial/", "/doc/security/"} {
			body := []byte(`<html lang="` + test.locale + `"><head><link rel="stylesheet" href="https://go.dev/css/styles.css?v=current"><meta name="og:image" content="https://go.dev/doc/gopher/gopher5logo.jpg"></head><body><img src="` + assets.BaseURL + `/images/go-logo-white.svg"><script src="https://go.dev/js/index.js"></script><script src="/js/playground.js"></script><script src="/js/site.js"></script><script src="https://external.example/vendor.js"></script><a href="https://go.dev/doc/not-local">external navigation</a></body></html>`)
			got, e := deliveryResources(test.locale, origin, route, body, false)
			if e != nil {
				t.Fatal(e)
			}
			for _, p := range []string{"css/styles.css?v=current", "images/go-logo-white.svg", "js/index.js", "js/playground.js"} {
				if !strings.Contains(string(got), test.prefix+"/"+p) {
					t.Fatalf("%s %s resource omitted: %s", test.locale, route, p)
				}
			}
			for _, want := range []string{`href="https://go.dev/doc/not-local"`, `src="/_/site-runtime/js/site.js"`,
				`src="https://external.example/vendor.js"`, `window.playgroundBaseURL = "https://play.go-dev.shuijingwanwq.com:8443"`} {
				if !strings.Contains(string(got), want) {
					t.Fatalf("%s %s lost delivery dependency: %s", test.locale, route, want)
				}
			}
			if test.locale == "zh-CN" && (strings.Contains(string(got), assets.BaseURL) ||
				!strings.Contains(string(got), origin+"/doc/gopher/gopher5logo.jpg")) {
				t.Fatalf("%s has a cross-origin project resource", route)
			}
		}
	}
}

func TestReleasePreviewResourcesUseFrozenLocalBytes(t *testing.T) {
	body := []byte(`<html><link rel="stylesheet" href="https://go.dev/css/styles.css"><img src="` + assets.BaseURL + `/images/go-logo-white.svg"></html>`)
	got, e := DeliveryResources("/", body, true)
	if e != nil {
		t.Fatal(e)
	}
	if strings.Contains(string(got), assets.BaseURL) || strings.Contains(string(got), "https://go.dev/css/") {
		t.Fatal("Preview requires undeployed production assets")
	}
	c := &Content{locale: "test", Resolver: &Resolver{origin: "https://locale.example", routes: map[string]bool{"/tour/list": true}, canonical: map[string]bool{"/tour/list": true}, aliases: map[string]string{}}, Resources: map[string][]byte{"/css/styles.css": []byte("frozen exact CSS")}}
	h, e := c.Compose("test", http.NotFoundHandler())
	if e != nil {
		t.Fatal(e)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/css/styles.css", nil))
	if w.Code != 200 || w.Body.String() != "frozen exact CSS" || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/css") {
		t.Fatal("Preview static current payload missing")
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/css/missing.css", nil))
	if w.Code != 404 {
		t.Fatal("missing resource fallback")
	}
}

func TestSiteProjectFaviconUsesSharedDeliveryPolicy(t *testing.T) {
	const body = `<html><head><link rel="icon" href="/images/favicon-gopher.png" sizes="any"><link rel="apple-touch-icon" href="/images/favicon-gopher-plain.png"><link rel="icon" href="/images/favicon-gopher.svg" type="image/svg+xml"><link rel="icon" href="https://example.invalid/images/favicon-gopher.png"><link rel="stylesheet" href="/css/styles.css"></head><body><img src="/images/favicon-gopher.png"></body></html>`
	for _, tc := range []struct {
		locale, prefix string
		preview        bool
	}{{"zh-CN", "", false}, {"ja-JP", assets.BaseURL, false}, {"ja-JP", "", true}} {
		for _, route := range []string{"/", "/learn/", "/doc/", "/translation/"} {
			got, err := deliveryResources(tc.locale, "https://locale.example", route, []byte(body), tc.preview)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{
				`rel="icon" href="` + tc.prefix + `/images/site-logo-32.png" sizes="32x32" type="image/png"`,
				`rel="apple-touch-icon" href="` + tc.prefix + `/images/site-logo.png" type="image/png" sizes="512x512"`,
				`rel="icon" href="` + tc.prefix + `/images/site-logo.png" type="image/png" sizes="512x512"`,
				`href="https://example.invalid/images/favicon-gopher.png"`,
				`src="` + tc.prefix + `/images/favicon-gopher.png"`,
			} {
				if !strings.Contains(string(got), want) {
					t.Errorf("%s %s missing %s", tc.locale, route, want)
				}
			}
			if strings.Contains(string(got), `rel="icon" href="`+tc.prefix+`/images/favicon-gopher.`) || strings.Contains(string(got), `rel="apple-touch-icon" href="`+tc.prefix+`/images/favicon-gopher-plain.png"`) {
				t.Fatalf("%s %s inherited favicon retained", tc.locale, route)
			}
		}
	}
}

func TestReleaseAuxiliaryNeverDelegatesUncoveredTraversal(t *testing.T) {
	for _, p := range []string{"/tour/static/../../doc/missing", "/tour/lesson/../missing", "/images/../doc/missing"} {
		if tourAuxiliary(p) {
			t.Fatalf("unsafe route delegated to legacy mux: %s", p)
		}
	}
	for _, p := range []string{"/tour/static/js/app.js", "/tour/lesson/basics", "/_/compile", "/_/fmt"} {
		if !tourAuxiliary(p) {
			t.Fatalf("Tour auxiliary lost: %s", p)
		}
	}
}

func TestReleaseResourceQueryAndFragmentRemainExact(t *testing.T) {
	for _, dev := range []bool{false, true} {
		got, e := DeliveryResources("/", []byte(`<img src="https://go.dev/images/go-logo-white.svg?v=current#mark">`), dev)
		if e != nil || !strings.Contains(string(got), "images/go-logo-white.svg?v=current#mark") {
			t.Fatal("resource identity lost query/fragment")
		}
	}
}

func TestSiteCookieNoticeRemovalIsSourceBound(t *testing.T) {
	const notice = `<section class="Cookie-notice js-cookieNotice"><div>Localized text <a target="_blank" href="https://policies.google.com/technologies/cookies">Details</a></div><div><button class="go-Button">Okay</button></div></section>`
	const other = `<section class="project-cmp"><button>Reject</button></section><script data-runtime="project-analytics">projectAnalytics()</script><div class="course-ad"></div>`
	for _, dev := range []bool{false, true} {
		got, err := DeliveryResources("/", []byte(notice+other), dev)
		if err != nil || strings.Contains(string(got), "js-cookieNotice") {
			t.Fatal("source notice not removed", err)
		}
		for _, want := range []string{"project-cmp", "Reject", "projectAnalytics()", "course-ad"} {
			if !strings.Contains(string(got), want) {
				t.Fatal("unrelated content changed", want)
			}
		}
		for _, invalid := range []string{
			strings.Replace(notice, "policies.google.com/technologies/cookies", "example.invalid/privacy", 1),
			strings.Replace(notice, "</div></section>", "</div><script>other()</script></section>", 1),
		} {
			if _, err := DeliveryResources("/", []byte(invalid), dev); err == nil {
				t.Fatal("unknown notice structure accepted")
			}
		}
	}
}
