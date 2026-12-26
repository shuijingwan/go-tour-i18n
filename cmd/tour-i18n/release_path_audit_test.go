package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/shuijingwan/go-tour-i18n/internal/assets"
	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/releasecontract"
	"github.com/shuijingwan/go-tour-i18n/internal/site"
)

func releaseAuditScope(t *testing.T) (string, string, *site.PreviewBrowserPlan) {
	t.Helper()
	root, e := filepath.Abs(filepath.Join("..", ".."))
	if e != nil {
		t.Fatal(e)
	}
	const locale = "zh-CN"
	plan, e := site.LoadPreviewBrowserPlan(root, locale)
	if e != nil {
		t.Fatal(e)
	}
	return root, locale, plan
}

func TestReleaseAuditCurrentCoverageRuntimeAndAssets(t *testing.T) {
	t.Cleanup(contentidentity.BeginMemoization())
	root, locale, plan := releaseAuditScope(t)
	dir := t.TempDir()
	inputs, e := releaseCompilerInputs(root)
	if e != nil {
		t.Fatal(e)
	}
	a, e := site.ExportRelease(root, dir, locale, inputs)
	if e != nil {
		t.Fatal(e)
	}
	if e = checkReleaseCurrent(root, a); e != nil {
		t.Fatal(e)
	}
	if a.AssetPolicy != releasecontract.SameOriginAssetPolicy || a.AssetOrigin != a.Origin {
		t.Fatal("zh-CN release did not seal same-origin delivery")
	}
	if strings.Join(plan.Routes, "\n") != strings.Join(a.Routes, "\n") {
		t.Fatal("Preview/Production route drift")
	}
	tourCalls := map[string]bool{}
	tourHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tourCalls[r.URL.Path] = true
		// The production composition wraps the renderer's document shell.
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<html lang=%q><head><link rel="canonical" href=%q></head><body ng-app="tour"><div class="top-bar"><div class="right"></div></div><main>Tour</main><footer class="site-footer"></footer></body></html>`, locale, a.Origin+r.URL.Path)
	})
	siteRoutes := map[string]bool{}
	h, e := site.NewReleaseHandler(os.DirFS(dir), locale, tourHandler, false, strings.Repeat("a", 64))
	if e != nil {
		t.Fatal(e)
	}
	for _, route := range a.Routes {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
		if w.Code != 200 {
			t.Fatalf("covered %s status=%d: %s", route, w.Code, w.Body.String())
		}
		if strings.HasPrefix(route, "/tour/") {
			if !tourCalls[route] || !strings.Contains(w.Body.String(), `data-project-host="tour"`) || !strings.Contains(w.Body.String(), `href="`+a.Origin+route+`"`) {
				t.Fatalf("Tour renderer, canonical link, or project chrome missing: %s", route)
			}
		} else {
			siteRoutes[route] = true
			if strings.Contains(w.Body.String(), "site-home") || strings.Contains(w.Body.String(), "ng-app=") {
				t.Fatalf("wrong renderer: %s", route)
			}
			if !strings.Contains(w.Body.String(), a.Origin+route) {
				t.Fatalf("canonical missing: %s", route)
			}
			if strings.Contains(w.Body.String(), assets.BaseURL+"/") ||
				!strings.Contains(w.Body.String(), `href="/css/styles.css"`) ||
				!strings.Contains(w.Body.String(), `src="/images/go-logo-white.svg"`) ||
				!strings.Contains(w.Body.String(), a.Origin+"/doc/gopher/gopher5logo.jpg") {
				t.Fatalf("same-origin Site shell resources missing: %s", route)
			}
		}
	}
	for _, route := range []string{"/", "/learn/", "/doc/tutorial/", "/translation/"} {
		if !siteRoutes[route] {
			t.Fatalf("required Site family missing: %s", route)
		}
	}
	for _, family := range a.Families {
		route := strings.TrimRight(strings.TrimSuffix(family, "**"), "/") + "/__release_missing_route__"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
		if w.Code != 404 || w.Header().Get("Location") != "" {
			t.Fatalf("false404: %s", route)
		}
	}
	for _, route := range []string{"/socket", "/socket/", "/home.html", "/doc/play/missing.go"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
		if w.Code != 404 {
			t.Fatalf("uncovered %s status=%d", route, w.Code)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/doc/play/hello.go", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "package main") {
		t.Fatal("Homepage toy runtime incomplete")
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/sitemap.xml", nil))
	for _, r := range a.Routes {
		if !strings.Contains(w.Body.String(), a.Origin+r+"</loc>") {
			t.Fatalf("sitemap omitted %s", r)
		}
	}
	paths, e := assets.Paths(root)
	if e != nil {
		t.Fatal(e)
	}
	if len(paths) != len(a.SharedAssets) {
		t.Fatal("shared exact inventory drift")
	}
	for _, p := range paths {
		b, e := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
		if e != nil || releasecontract.Digest(b) != a.SharedAssets[p] {
			t.Fatalf("asset dependency %s", p)
		}
	}
	for p := range a.Files {
		if strings.Contains(p, "site-shell/home.html") {
			t.Fatal("retired Homepage in release")
		}
	}
	p := a.Pages["/"]
	if e = os.WriteFile(filepath.Join(dir, p), []byte("stale"), 0644); e != nil {
		t.Fatal(e)
	}
	if _, e = releasecontract.Read(os.DirFS(dir)); e == nil {
		t.Fatal("stale rendered build accepted")
	}
}

func TestReleaseSameOriginSealedInventory(t *testing.T) {
	root, e := filepath.Abs("../..")
	if e != nil {
		t.Fatal(e)
	}
	paths, e := assets.Paths(root)
	if e != nil {
		t.Fatal(e)
	}
	a := releasecontract.Artifact{
		Schema: releasecontract.Schema, Locale: "zh-CN", Origin: "https://go-dev.shuijingwanwq.com",
		CoverageIdentity: releasecontract.Digest([]byte("fixture coverage")),
		Routes:           []string{"/tour/"}, Families: []string{"/tour/**"},
		Aliases: map[string]string{}, Pages: map[string]string{},
		Inputs: map[string]string{"fixture": releasecontract.Digest([]byte("fixture"))},
		Files:  map[string]string{}, SharedAssets: map[string]string{},
	}
	a.AssetPolicy, a.AssetOrigin = releasecontract.ProductionAssetDelivery(a.Locale, a.Origin)
	content := fstest.MapFS{}
	add := func(p string, b []byte) string {
		content[p] = &fstest.MapFile{Data: b}
		a.Files[p] = releasecontract.Digest(b)
		return a.Files[p]
	}
	for _, p := range paths {
		b, e := os.ReadFile(filepath.Join(root, "_content", filepath.FromSlash(p)))
		if e != nil {
			t.Fatal(e)
		}
		a.SharedAssets[p] = add(p, b)
	}
	add("tour/static/lib/codemirror/README", []byte("sealed private file"))
	const partial = "tour/static/partials/editor.html"
	partialBytes, e := os.ReadFile(filepath.Join(root, "_content", partial))
	if e != nil {
		t.Fatal(e)
	}
	add(partial, partialBytes)
	add(releasecontract.BrowserPlanPath, []byte(`{"schema":"go-learning/preview-browser-plan/v1","locale":"zh-CN","canonical_routes":["/tour/"],"families":["/tour/**"],"pages":[]}`))
	a.SharedAssetsIdentity = releasecontract.Identity(a.SharedAssets)
	a.Identity = a.ID()
	manifest, e := json.Marshal(a)
	if e != nil {
		t.Fatal(e)
	}
	content[releasecontract.Path] = &fstest.MapFile{Data: manifest}
	h, e := site.NewReleaseHandler(content, a.Locale, http.FileServer(http.FS(content)), false)
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("sealed static resources=%d identity=%s", len(paths), a.SharedAssetsIdentity)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/"+partial, nil))
	if w.Code != 200 || releasecontract.Digest(w.Body.Bytes()) != a.Files[partial] {
		t.Fatal("existing Tour dynamic partial route did not deliver its sealed bytes")
	}
	for _, route := range []string{"/css/missing.css", "/images/", "/site/release-content.json",
		"/tour/static/lib/codemirror/README", "/tour/static/lib/", "/images/../css/styles.css",
		"/images/%2e%2e/css/styles.css", "/images%2fgo-logo-white.svg"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
		if w.Code != 404 {
			t.Fatalf("uncovered %s status=%d", route, w.Code)
		}
	}
	cssURL := regexp.MustCompile(`url\(\s*['"]?([^\s'")]+)`)
	for _, p := range paths {
		b := content[p].Data
		digest := a.SharedAssets[p]
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/"+p, nil))
		if w.Code != 200 || releasecontract.Digest(w.Body.Bytes()) != digest {
			t.Fatalf("asset dependency/response %s: status=%d", p, w.Code)
		}
		kind := w.Header().Get("Content-Type")
		if kind == "" || strings.Contains(kind, "text/html") || w.Header().Get("ETag") != `"`+digest+`"` ||
			w.Header().Get("Cache-Control") != "public, max-age=3600" {
			t.Fatalf("asset MIME/cache contract %s: %v", p, w.Header())
		}
		switch filepath.Ext(p) {
		case ".js":
			if !strings.HasPrefix(kind, "text/javascript") || strings.Contains(string(b), assets.BaseURL) {
				t.Fatalf("JavaScript MIME/origin policy %s", p)
			}
		case ".woff":
			if kind != "font/woff" {
				t.Fatalf("font MIME %s: %s", p, kind)
			}
		case ".css":
			if !strings.HasPrefix(kind, "text/css") {
				t.Fatalf("CSS MIME %s: %s", p, kind)
			}
			base, _ := url.Parse(a.AssetOrigin + "/" + p)
			for _, match := range cssURL.FindAllSubmatch(b, -1) {
				u, e := base.Parse(string(match[1]))
				if e != nil || u.Host != base.Host || a.SharedAssets[strings.TrimPrefix(u.Path, "/")] == "" {
					t.Fatalf("unbound nested CSS resource in %s: %s", p, match[1])
				}
			}
		}
	}
	assetPath := "/images/go-logo-white.svg"
	for _, request := range []struct {
		method, etag string
		status       int
	}{
		{http.MethodHead, "", http.StatusOK},
		{http.MethodGet, `"` + a.SharedAssets[assetPath[1:]] + `"`, http.StatusNotModified},
		{http.MethodPost, "", http.StatusMethodNotAllowed},
	} {
		q := httptest.NewRequest(request.method, assetPath, nil)
		q.Header.Set("If-None-Match", request.etag)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, q)
		if w.Code != request.status || w.Body.Len() != 0 {
			t.Fatalf("static %s with ETag %q returned %d", request.method, request.etag, w.Code)
		}
	}
	// The allowlist still verifies served bytes after startup.
	content[assetPath[1:]] = &fstest.MapFile{Data: []byte("stale")}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", assetPath, nil))
	if w.Code != 404 {
		t.Fatal("modified sealed asset was served")
	}
}

func TestReleaseCompilerInputExactSetCurrentAndStale(t *testing.T) {
	root, e := filepath.Abs("../..")
	if e != nil {
		t.Fatal(e)
	}
	inputs, e := releaseCompilerInputs(root)
	if e != nil {
		t.Fatal(e)
	}
	if e = checkCompilerInputs(root, inputs); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{"cmd/tour-production/main.go", "cmd/tour-i18n/publish.go", "internal/site/release.go"} {
		original := inputs[p]
		delete(inputs, p)
		if checkCompilerInputs(root, inputs) == nil {
			t.Fatalf("new/missing compiler source accepted: %s", p)
		}
		inputs[p] = strings.Repeat("a", 64)
		if checkCompilerInputs(root, inputs) == nil {
			t.Fatalf("changed compiler source accepted: %s", p)
		}
		inputs[p] = original
	}
}

func TestReleaseSharedHostnameUsesCurrentProductionIdentity(t *testing.T) {
	root, _ := filepath.Abs("../..")
	if e := checkSharedProductionTarget(root, assets.BaseURL); e != nil {
		t.Fatal(e)
	}
	if checkSharedProductionTarget(root, "https://stale-assets.example") == nil {
		t.Fatal("consumer/producer hostname drift accepted")
	}
}

func TestReleaseAuditSearchRejectsUnboundCoverageBeforePOST(t *testing.T) {
	const origin = "https://locale.example"
	posts := 0
	client := indexNowTestClient(func(r *http.Request) (int, string) {
		if r.Method == "POST" {
			posts++
			return 200, ""
		}
		if strings.HasSuffix(r.URL.Path, ".txt") {
			return 200, "index-now-test-key"
		}
		return 200, testIndexNowSitemap(origin+"/", 1)
	})
	profile := indexNowProfile{Locale: "fr-FR", State: "live", Hostname: "locale.example", PublicURL: origin + "/"}
	for _, expected := range [][]string{nil, {origin + "/", origin + "/learn/"}} {
		_, e := bootstrapIndexNow(context.Background(), client, "https://api.indexnow.org/indexnow", profile, "index-now-test-key", expected)
		if e == nil {
			t.Fatal("stale public sitemap submitted")
		}
	}
	if posts != 0 {
		t.Fatal("search mutation before current exact-set proof")
	}
}
