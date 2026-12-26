package site

import (
	"bytes"
	"fmt"
	"html"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/shuijingwan/go-tour-i18n/internal/tour"
	"github.com/shuijingwan/go-tour-i18n/internal/tour/ui"
	xhtml "golang.org/x/net/html"
)

func checkTranslationProjectPresentation(t *testing.T) {
	body, err := os.ReadFile("../../data/site-shell/translation.html")
	if err != nil {
		t.Fatal(err)
	}
	c := &Content{Resolver: &Resolver{origin: "https://locale.example", routes: map[string]bool{"/": true, "/translation/": true, "/tour/": true, "/tour/welcome/1": true, "/doc/tutorial/": true, "/doc/tutorial/test": true, "/doc/modules/developing": true}}}
	p := ContentPage{Route: "/translation/", Path: "data/site-shell/translation.html", Content: body}
	p.Format = "html"
	c.Data = map[string][]byte{}
	for _, path := range []string{"_content/site.tmpl", "_content/menus.yaml", "_content/resources.yaml", "_content/testimonials.yaml"} {
		b, err := os.ReadFile("../../" + path)
		if err != nil {
			t.Fatal(err)
		}
		c.Data[path] = b
	}
	rendered, err := c.renderPage("zh-CN", p)
	if err != nil || bytes.Count(rendered, []byte(`data-project-section="`)) != 8 {
		t.Fatal("actual current-shell composition", err)
	}
	if !bytes.Contains(rendered, []byte("<title>Go Learning &amp; Documentation Translations - The Go Programming Language</title>")) ||
		!bytes.Contains(rendered, []byte(`name="og:title" content="Go Learning &amp; Documentation Translations - The Go Programming Language"`)) {
		t.Fatal("project heading was not bound to both shell title fields")
	}
	links, err := c.sourceBoundPageLinks("zh-CN", p, rendered)
	if err != nil || !slices.Contains(links, "https://github.com/shuijingwan/go-tour-i18n") ||
		!slices.Contains(links, "/doc/modules/developing") {
		t.Fatalf("project source and presentation links missing: %v %v", links, err)
	}
	for _, locale := range []string{"zh-CN", "fr-FR"} {
		raw := append([]byte(`<html><head><link rel="stylesheet" href="/site.css"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body><header class="Site-header"><div class="Header-rightContent"></div></header>`), body...)
		raw = append(raw, []byte(`<footer class="Site-footer"><div class="Footer-links"></div><div class="Footer-bottom"></div></footer></body></html>`)...)
		result, err := c.applyProjectPresentation(locale, p, raw)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{"introduction", "coverage", "status", "links", "validation", "workflow", "support", "learning"} {
			if bytes.Count(result, []byte(`data-project-section="`+id+`"`)) != 1 {
				t.Fatal("missing/duplicate", id)
			}
		}
		if bytes.Contains(result, []byte(`href="/doc/modules/"`)) || bytes.Contains(result, []byte("PayPal")) {
			t.Fatal("uncovered hub or missing payment authority invented")
		}
		if !bytes.Contains(result, []byte(`href="/doc/modules/developing"`)) {
			t.Fatal("coverage child missing")
		}
		if bytes.Contains(result, []byte("ProjectLanguages")) {
			t.Fatal("duplicate project language list")
		}
		// All five accepted paragraphs survive byte-for-byte in the derived DOM.
		for _, part := range strings.Split(string(body), "<p>")[1:] {
			text := strings.SplitN(part, "</p>", 2)[0]
			if bytes.Count(result, []byte(text)) != 1 {
				t.Fatal("accepted prose changed", text)
			}
		}
		composed, err := tour.ApplySharedChrome(result, locale, c.Resolver.origin)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Count(composed, []byte(`data-project-footer="`)) != 1 || !bytes.Contains(composed, []byte(`class="Site-footer"`)) || !bytes.Contains(composed, []byte(`class="Site-header"`)) {
			t.Fatal("shared upstream chrome lost")
		}
		// Keep the real composition available for the focused browser fixture.
		if dir := os.Getenv("GO_TOUR_PROJECT_PRESENTATION_FIXTURE_DIR"); dir != "" && locale == "zh-CN" {
			if err := os.WriteFile(dir+"/project.html", composed, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := c.applyProjectPresentation("zh-CN", p, []byte("<html><head></head><body><main><h1>changed</h1></main></body></html>")); err == nil {
		t.Fatal("unknown source shape accepted")
	}
	for _, id := range []string{"source-baseline", "applications", "regions", "independent-qc", "revision", "closure", "surface", "activation", "preview-human", "production", "maintenance"} {
		raw := []byte(`<html><head></head><body><main><h1>FORMAL SUCCESSOR</h1><section data-project-section="` + id + `"><h2>FORMAL SECTION</h2><p>ACCEPTED SUCCESSOR TEXT</p></section></main></body></html>`)
		got, err := c.applyProjectPresentation("zh-CN", p, raw)
		if err != nil || !bytes.Contains(got, []byte("ACCEPTED SUCCESSOR TEXT")) {
			t.Fatal(id, err)
		}
	}
	rich := p
	rich.Content = []byte("<main><h1>项目说明</h1><section><h2>发布流程</h2><p>可审核的段落。</p><ul><li>首项</li><li>后续步骤</li></ul></section></main>")
	rendered, err = c.renderPage("zh-CN", rich)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<title>项目说明 - The Go Programming Language</title>", `name="og:title" content="项目说明 - The Go Programming Language"`,
		"ProjectSurface", `class="ProjectPage"`, "<ul><li>首项</li><li>后续步骤</li></ul>"} {
		if !bytes.Contains(rendered, []byte(want)) {
			t.Fatal("rich project projection missing", want)
		}
	}
	if dir := os.Getenv("GO_TOUR_PROJECT_PRESENTATION_FIXTURE_DIR"); dir != "" {
		composed, err := tour.ApplySharedChrome(rendered, "zh-CN", c.Resolver.origin)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dir+"/project-rich.html", composed, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func checkRichProjectStatusAndSupport(t *testing.T) {
	content := &Content{Resolver: &Resolver{origin: "https://locale.example"},
		baselineRepository: "https://github.com/golang/website.git", baselineCommit: tour.FrozenUpstreamCommit}
	page := ContentPage{
		Route: "/translation/", Path: "data/site-shell/translation.html",
		Content: []byte(`<main><h1>Project</h1><section id="support"><h2>Support</h2><p>Reviewed advertising policy.</p></section><section id="project-status"><h2>Status</h2></section></main>`),
	}
	raw := append([]byte(`<html><head><title></title><meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="/css/styles.css"></head><body>`), page.Content...)
	for _, locale := range []string{"zh-CN", "fr-FR"} {
		t.Run(locale, func(t *testing.T) {
			result, err := content.applyProjectPresentation(locale, page, raw)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"Reviewed advertising policy.", `class="site-status"`, "go-dev-" + locale,
				`src="/tour/static/js/support.js"`, tour.FrozenUpstreamCommit} {
				if !bytes.Contains(result, []byte(want)) {
					t.Fatal("missing", want)
				}
			}
			mainland := []string{"wechat-pay", "alipay"}
			international := []string{"usdc-base", "usdt-trc20", "binance-uid", "okx-uid"}
			for _, method := range append(mainland, international...) {
				want := (locale == "zh-CN") == (method == "wechat-pay" || method == "alipay")
				if bytes.Contains(result, []byte(`data-payment-method="`+method+`"`)) != want {
					t.Fatal("wrong audience for", method)
				}
			}
			if bytes.Contains(result, []byte("unionpay")) || bytes.Contains(result, []byte("site.operations_note")) {
				t.Fatal("disabled payment or legacy ad note restored")
			}
			fs := fstest.MapFS{"tour/site-metadata.json": {Data: []byte(fmt.Sprintf(
				`{"locale":%q,"published_at":"2026-12-11T12:00:00Z","upstream_commit":%q,"upstream_commit_time":%q,"pages":103,"articles":7}`,
				locale, tour.FrozenUpstreamCommit, tour.FrozenUpstreamCommitTime))}}
			published, err := publishedProjectStatus(result, locale, fs)
			if err != nil || !bytes.Contains(published, []byte("2026-12-11")) || bytes.Contains(result, []byte("2026-12-11")) {
				t.Fatal("publication timestamp not derived from bundle-only metadata", err)
			}
			catalog, err := ui.Load(locale)
			if err != nil {
				t.Fatal(err)
			}
			label, err := catalog.Plain("site.course_pages")
			if err != nil {
				t.Fatal(err)
			}
			for _, body := range [][]byte{result, published} {
				if bytes.Contains(body, []byte("<dt>"+html.EscapeString(label)+"</dt>")) {
					t.Fatal("Site v2 status restored the legacy Tour-only count")
				}
			}
			if dir := os.Getenv("GO_TOUR_PROJECT_PRESENTATION_FIXTURE_DIR"); dir != "" {
				if err := os.WriteFile(dir+"/support-"+locale+".html", result, 0600); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestProjectStatusUsesAdoptedSourceAndSealedMetadata(t *testing.T) {
	const commit = "fda1870763c2d1c14862ea4943971afb20251f11"
	c := &Content{Resolver: &Resolver{origin: "https://locale.example"},
		baselineRepository: "https://github.com/golang/website.git", baselineCommit: commit}
	p := ContentPage{Route: "/translation/", Path: "data/site-shell/translation.html",
		Content: []byte(`<main><h1>Project</h1><section id="project-status"><h2>Status</h2></section></main>`)}
	raw := append([]byte(`<html><head><title></title></head><body>`), p.Content...)
	preview, err := c.applyProjectPresentation("zh-CN", p, raw)
	if err != nil || !bytes.Contains(preview, []byte("/commit/"+commit)) || !bytes.Contains(preview, []byte("2026-12-17 10:38:56")) {
		t.Fatal("adopted source preview", err, string(preview))
	}
	metadata := func(upstream, timestamp string) fstest.MapFS {
		return fstest.MapFS{"tour/site-metadata.json": {Data: []byte(fmt.Sprintf(
			`{"locale":"zh-CN","published_at":"2026-12-20T12:00:00Z","upstream_commit":%q,"upstream_commit_time":%q,"pages":103,"articles":7}`,
			upstream, timestamp))}}
	}
	published, err := publishedProjectStatus(preview, "zh-CN", metadata(commit, "2026-12-17T02:38:56Z"))
	if err != nil || !bytes.Contains(published, []byte("/commit/"+commit)) || !bytes.Contains(published, []byte("2026-12-20 20:00:00")) {
		t.Fatal("adopted source publication", err)
	}
	if _, err := publishedProjectStatus(preview, "zh-CN", metadata(tour.FrozenUpstreamCommit, tour.FrozenUpstreamCommitTime)); err == nil {
		t.Fatal("publication replaced adopted source with old BASE")
	}
	if _, err := publishedProjectStatus(preview, "zh-CN", metadata(commit, tour.FrozenUpstreamCommitTime)); err == nil {
		t.Fatal("publication accepted wrong commit time")
	}
}

func TestProjectCoverageDirectoryExactSet(t *testing.T) {
	r := &Resolver{routes: map[string]bool{"/": true, "/doc/modules/developing": true, "/doc/install": false, "/tour/welcome/1": true}}
	groups := projectDirectory(r)
	found := map[string]bool{}
	last := ""
	for _, g := range groups {
		if g.Path <= last {
			t.Fatal("unstable groups")
		}
		last = g.Path
		if g.Path == "/doc/modules/" && g.Covered {
			t.Fatal("prefix fabricated root")
		}
		for _, route := range g.Routes {
			if !r.Covered(route) || found[route] {
				t.Fatal(route)
			}
			found[route] = true
		}
	}
	if len(found) != 3 {
		t.Fatal(found)
	}
}

func checkTranslationIntroductionSEO(t *testing.T) {
	c := &Content{Resolver: &Resolver{origin: "https://locale.example", routes: map[string]bool{"/": true, "/translation/": true}}, Data: map[string][]byte{}}
	for _, path := range []string{"_content/site.tmpl", "_content/menus.yaml", "_content/resources.yaml", "_content/testimonials.yaml"} {
		b, err := os.ReadFile("../../" + path)
		if err != nil {
			t.Fatal(err)
		}
		c.Data[path] = b
	}
	legacy, err := os.ReadFile("../../data/site-shell/translation.html")
	if err != nil {
		t.Fatal(err)
	}
	const rich = `<main><section id="introduction"><h1>项目</h1><p>说明包含 <strong>Go</strong> &amp; "文档"。</p></section><section id="other"><h2>其他</h2><p>不应作为描述。</p></section></main>`
	for _, tc := range []struct{ name, locale, source, want string }{
		{"legacy", "fr-FR", string(legacy), "This community project translates the Tour, Learn, and Go documentation. Future formal surfaces follow the same source, glossary, and independent review rules."},
		{"rich", "zh-CN", rich, `说明包含 Go & "文档"。`},
		{"rich-no-intro", "zh-CN", `<main><h1>项目</h1><section id="other"><h2>其他</h2><p>不应作为描述。</p></section></main>`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := ContentPage{Route: "/translation/", Path: "data/site-shell/translation.html", Format: "html", Content: []byte(tc.source)}
			b, err := c.renderPage(tc.locale, p)
			if err != nil {
				t.Fatal(err)
			}
			// Attribute escaping must round trip exactly, including ampersands.
			z := xhtml.NewTokenizer(bytes.NewReader(b))
			got := map[string][]string{}
			for z.Next() != xhtml.ErrorToken {
				token := z.Token()
				if token.Data != "meta" {
					continue
				}
				var field, content string
				for _, a := range token.Attr {
					switch {
					case a.Key == "name" && a.Val == "description", a.Key == "property" && a.Val == "og:description":
						field = a.Val
					case a.Key == "content":
						content = a.Val
					}
				}
				if field != "" {
					got[field] = append(got[field], content)
				}
			}
			for _, field := range []string{"description", "og:description"} {
				if tc.want == "" {
					if len(got[field]) != 0 {
						t.Fatal("guessed description", got)
					}
				} else if len(got[field]) != 1 || got[field][0] != tc.want {
					t.Fatal("wrong project description", field, got)
				}
			}
			if tc.name == "rich" && !bytes.Contains(b, []byte("<strong>Go</strong>")) {
				t.Fatal("accepted body modified")
			}
		})
	}
	for _, raw := range []string{
		`<main><section id="introduction"><p>A</p></section><section id="introduction"><p>B</p></section></main>`,
		`<main><section id="introduction"><p>A</p><p>B</p></section></main>`,
		`<main><section id="introduction"><p> </p></section></main>`,
	} {
		if _, err := projectIntroductionDescription([]byte(raw)); err == nil {
			t.Fatal("ambiguous or empty introduction accepted")
		}
	}
}
