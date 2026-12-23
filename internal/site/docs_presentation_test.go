package site

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func TestDocsDirectorySeparatorsPreserveTextAndLinks(t *testing.T) {
	const input = `<article class="Doc Article"><ul>
<li><a href="/doc/tutorial/json">使用 JSON</a>——使用 <a href="/pkg/encoding/json/v2">json</a> 包。</li>
<li><a href="/doc/other">另一个标题</a>——介绍。</li>
<li><a href="/doc/english">Working with JSON</a> - using the package.</li>
<li><a href="/doc/other">其他</a> 文中——破折号。</li>
<li><a href="/doc/other">其他</a>———保留原样。</li>
<li>正文 <a href="/doc/other">链接</a>——补充说明。</li>
</ul><p>正文——保持原样。</p></article>`
	doc, err := html.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	before := nodeText(doc)
	spaceDocsDirectorySeparators(doc)
	if got := nodeText(doc); got != before {
		t.Fatal("directory presentation changed text", got)
	}
	var b bytes.Buffer
	if err := html.Render(&b, doc); err != nil {
		t.Fatal(err)
	}
	if bytes.Count(b.Bytes(), []byte(`class="DocsDirectorySeparator"`)) != 2 || !strings.Contains(b.String(), `href="/pkg/encoding/json/v2">json</a> 包。`) {
		t.Fatal("directory separator scope or description link changed", b.String())
	}
	spaceDocsDirectorySeparators(doc)
	b.Reset()
	if err := html.Render(&b, doc); err != nil || bytes.Count(b.Bytes(), []byte(`class="DocsDirectorySeparator"`)) != 2 {
		t.Fatal("directory separator projection is not idempotent", err)
	}
}

func TestFrozenDocsPresentation(t *testing.T) {
	c := &Content{Resolver: testResolver(t, "site-v2-shell", "learn-docs-v1"), Data: map[string][]byte{}, Pages: map[string]ContentPage{}}
	for _, name := range []string{"site.tmpl", "menus.yaml", "resources.yaml", "testimonials.yaml"} {
		b, err := os.ReadFile("../../_content/" + name)
		if err != nil {
			t.Fatal(err)
		}
		c.Data["_content/"+name] = b
	}
	// The Resolver covers the Docs root and tutorial hub. Both must
	// supply completed metadata, even in this synthetic rendering fixture.
	for route, path := range map[string]string{
		"/doc/":          "_content/doc/index.html",
		"/doc/tutorial/": "_content/doc/tutorial/index.html",
	} {
		b, err := os.ReadFile("../../" + path)
		if err != nil {
			t.Fatal(err)
		}
		c.Pages[route] = ContentPage{Route: route, Path: path, Format: "html", Content: b}
	}
	if err := c.bindBreadcrumbSources("../.."); err != nil {
		t.Fatal(err)
	}
	// The inherited frozen Docs default delegates to this exact shell layout.
	def, err := os.ReadFile("../../_content/doc/default.tmpl")
	if err != nil || !bytes.Contains(def, []byte("{{doclayout .}}")) {
		t.Fatal("frozen Docs layout contract", err)
	}
	for _, name := range []string{"tutorial/getting-started.html", "tutorial/handle-errors.html", "security/index.md", "database/index.md", "modules/managing-dependencies.md"} {
		t.Run(name, func(t *testing.T) {
			b, err := os.ReadFile("../../_content/doc/" + name)
			if err != nil {
				t.Fatal(err)
			}
			format := "md"
			if strings.HasSuffix(name, ".html") {
				format = "html"
			}
			route := "/doc/" + strings.TrimSuffix(strings.TrimSuffix(name, ".html"), ".md")
			if strings.HasSuffix(route, "/index") {
				route = strings.TrimSuffix(route, "index")
			}
			p := ContentPage{Path: "_content/doc/" + name, Route: route, Format: format, Content: b}
			out, err := c.renderPage("zh-CN", p)
			if err != nil {
				t.Fatal(err)
			}
			style, err := c.Resolver.ResolveLink(p.Route, "/css/styles.css")
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{`class="Doc Article"`, `class="SiteContent SiteContent--default"`, `href="` + style + `"`} {
				if !bytes.Contains(out, []byte(want)) {
					t.Fatal("missing frozen shell presentation", want)
				}
			}
			if bytes.Count(out, []byte("<h1>")) != 1 {
				t.Fatal("title duplicated or lost")
			}
			if bytes.Count(out, []byte(`id="docs-mobile-presentation"`)) != 1 || !bytes.Contains(out, []byte(docsMobileCSS)) {
				t.Fatal("missing or duplicate project-owned Docs mobile presentation")
			}
			if name == "tutorial/handle-errors.html" && !bytes.Contains(out, []byte("<pre")) {
				t.Fatal("code block lost")
			}
			if !bytes.Equal(b, p.Content) {
				t.Fatal("completed payload mutated")
			}
		})
	}
	css, err := os.ReadFile("../../_content/css/styles.css")
	if err != nil || !bytes.Contains(css, []byte(".Article pre {\n  background: var(--color-background-accented);")) {
		t.Fatal("frozen code background contract", err)
	}
	// Do not fabricate the missing layout from CSS or fall back to raw prose.
	c.Data["_content/site.tmpl"] = []byte(`{{define "entirepage"}}{{.Content}}{{end}}`)
	if _, err := c.renderPage("zh-CN", ContentPage{Path: "_content/doc/future.md", Route: "/doc/future", Format: "md", Content: []byte("---\ntitle: Fixture\n---\n\nBody\n")}); err == nil {
		t.Fatal("missing Docs layout accepted")
	}
}
