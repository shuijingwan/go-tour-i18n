package site

import (
	"bytes"
	"fmt"
	"html/template"
	"mime"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/shuijingwan/go-tour-i18n/internal/releasecontract"
	"github.com/shuijingwan/go-tour-i18n/internal/site/tmplfunc"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
	"github.com/shuijingwan/go-tour-i18n/internal/tour"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"golang.org/x/net/html"
)

// Compose binds exact completed Site pages and Tour canonical routes to the
// shared resolver. Auxiliary Tour endpoints are transport/assets, not coverage.
// It is independent of preview/publish and does not activate a release.
func (c *Content) Compose(locale string, tourHandler http.Handler) (http.Handler, error) {
	if c.locale != "" && c.locale != locale {
		return nil, fmt.Errorf("renderer locale differs from completed content")
	}
	privacyLabel, err := c.projectPrivacyLabel()
	if err != nil {
		return nil, err
	}
	pages := map[string]http.Handler{}
	for route := range c.Resolver.routes {
		if strings.HasPrefix(route, "/tour/") {
			if tourHandler == nil {
				return nil, fmt.Errorf("Tour handler required")
			}
			pages[route] = tour.WithSharedChrome(tourHandler, locale, c.Resolver.origin, privacyLabel)
			continue
		}
		p, ok := c.Pages[route]
		if !ok || p.Route != route {
			return nil, fmt.Errorf("covered route missing completed page: %s", route)
		}
		body, err := c.renderPage(locale, p)
		if err != nil {
			return nil, fmt.Errorf("render %s: %w", route, err)
		}
		body, err = DeliveryResources(route, body, true)
		if err != nil {
			return nil, err
		}
		body, err = tour.ApplySharedChrome(body, locale, c.Resolver.origin, privacyLabel)
		if err != nil {
			return nil, err
		}
		pages[route] = http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(body)
		})
	}
	routed, err := c.Resolver.Handler(pages)
	if err != nil {
		return nil, err
	}
	return http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if source, ok := runtimeScriptSource(q.URL.Path); ok {
			b, exists := c.Resources["/"+source]
			if !exists {
				http.NotFound(w, q)
				return
			}
			serveRuntimeScript(w, q, c.Resolver, source, b)
			return
		}
		if b, ok := c.Resources[q.URL.Path]; ok {
			kind := mime.TypeByExtension(path.Ext(q.URL.Path))
			if kind == "" {
				kind = http.DetectContentType(b)
			}
			w.Header().Set("Content-Type", kind)
			_, _ = w.Write(b)
			return
		}
		if b, ok := c.Auxiliary[q.URL.Path]; ok {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = w.Write(b)
			return
		}
		if q.URL.Path == "/robots.txt" {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			fmt.Fprintf(w, "User-agent: *\nAllow: /\nSitemap: %s/sitemap.xml\n", c.Resolver.origin)
			return
		}
		if c.Resolver.Covered("/tour/") && tourAuxiliary(q.URL.Path) {
			tourHandler.ServeHTTP(w, q)
			return
		}
		routed.ServeHTTP(w, q)
	}), nil
}

func tourAuxiliary(route string) bool {
	if !releasecontract.ValidRoute(route) {
		return false
	}
	return route == "/tour/script.js" || route == "/tour/footer.html" ||
		strings.HasPrefix(route, "/tour/static/") || strings.HasPrefix(route, "/tour/lesson/") ||
		route == "/_/compile" || route == "/_/fmt" || route == "/favicon.ico" || strings.HasPrefix(route, "/images/")
}

func (c *Content) renderPage(locale string, p ContentPage) ([]byte, error) {
	raw, err := c.renderPageLayout(locale, p)
	if err != nil {
		return nil, err
	}
	raw, err = c.applyMarkdownHeadingIDs(p, raw)
	if err != nil {
		return nil, err
	}
	description := p.Description
	if description == "" && p.Route == "/translation/" && p.Path == "data/site-shell/translation.html" {
		if _, current := c.Data["_content/site.tmpl"]; current {
			description, err = projectIntroductionDescription(raw)
			if err != nil {
				return nil, err
			}
		}
	}
	if description == "" {
		return raw, nil
	}
	return applyPageSEODescription(raw, description)
}

func (c *Content) renderPageLayout(locale string, p ContentPage) ([]byte, error) {
	if _, current := c.Data["_content/site.tmpl"]; current {
		raw, err := c.renderCurrentShellPage(locale, p)
		if err != nil {
			return raw, err
		}
		if p.Route == "/translation/" {
			raw, err = c.applyProjectPresentation(locale, p, raw)
		} else if strings.HasPrefix(p.Path, "_content/doc/") {
			raw, err = c.applyDocsPresentation(p, raw)
		} else {
			raw, err = c.applyBreadcrumbPresentation(p, raw)
		}
		if err != nil {
			return nil, err
		}
		// Layout may introduce additional links from the same frozen shell;
		// repair the complete composed document once.
		return c.repairRenderedShellComposition(p, raw)
	}
	body, title, templated, err := sitecontent.PageRenderInput(p.Content)
	if err != nil {
		return nil, err
	}
	if templated {
		funcs := template.FuncMap{
			"breadcrumbs": func(any) template.HTML { return "" },
			"raw":         func(s string) template.HTML { return template.HTML(s) },
			"first": func(n int, rows []map[string]string) []map[string]string {
				if n < len(rows) {
					return rows[:n]
				}
				return rows
			},
			"data": func(name string) ([]map[string]string, error) {
				b, ok := c.Data[path.Join(path.Dir(p.Path), name)]
				if !ok {
					return nil, fmt.Errorf("completed template data missing: %s", name)
				}
				return sitecontent.LearnRenderData(b)
			},
		}
		t, err := template.New(p.Path).Funcs(funcs).Parse(string(body))
		if err != nil {
			return nil, err
		}
		var out bytes.Buffer
		if err := t.Execute(&out, nil); err != nil {
			return nil, err
		}
		body = out.Bytes()
	}
	switch p.Format {
	case "md":
		// Match frozen web Markdown's headings, raw HTML and block extensions.
		md := goldmark.New(goldmark.WithParserOptions(parser.WithHeadingAttribute(), parser.WithAutoHeadingID()),
			goldmark.WithRendererOptions(gmhtml.WithUnsafe()),
			goldmark.WithExtensions(extension.Typographer, extension.Linkify, extension.DefinitionList, extension.Table))
		var out bytes.Buffer
		if err := md.Convert(body, &out); err != nil {
			return nil, err
		}
		body = out.Bytes()
	case "html":
	default:
		return nil, fmt.Errorf("unsupported completed page format: %s", p.Format)
	}
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	var walk func(*html.Node) error
	mains := 0
	walk = func(n *html.Node) error {
		if n.Type == html.ElementNode {
			if n.Data == "main" {
				mains++
			}
			if title == "" && n.Data == "h1" {
				title = nodeText(n)
			}
			for i, a := range n.Attr {
				if a.Key != "href" && a.Key != "src" {
					continue
				}
				u, err := url.Parse(a.Val)
				if err != nil {
					return err
				}
				if u.Scheme == "" && u.Host == "" && u.Path == "" {
					continue
				}
				target, err := c.Resolver.ResolveLink(p.Route, a.Val)
				if err != nil {
					return err
				}
				// Local navigation stays on the serving origin (also in preview).
				if strings.HasPrefix(target, c.Resolver.origin+"/") {
					target = strings.TrimPrefix(target, c.Resolver.origin)
				}
				n.Attr[i].Val = target
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			if err := walk(child); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(doc); err != nil {
		return nil, err
	}
	if title == "" || mains > 1 {
		return nil, fmt.Errorf("completed page requires title and at most one main")
	}
	var fragment bytes.Buffer
	var bodyNode *html.Node
	var findBody func(*html.Node)
	findBody = func(n *html.Node) {
		if n.Data == "body" {
			bodyNode = n
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			findBody(ch)
		}
	}
	findBody(doc)
	for ch := bodyNode.FirstChild; ch != nil; ch = ch.NextSibling {
		if err := html.Render(&fragment, ch); err != nil {
			return nil, err
		}
	}
	content := fragment.String()
	if mains == 0 {
		content = "<main><h1>" + template.HTMLEscapeString(title) + "</h1>" + content + "</main>"
	}
	canonical, err := c.Resolver.Canonical(p.Route)
	if err != nil {
		return nil, err
	}
	languages := tour.LanguageRegistry()
	for i := range languages {
		languages[i].Current = languages[i].Locale == locale
	}
	t, err := template.New("site-page").Parse(sitePageTemplate)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	err = t.Execute(&out, struct {
		Locale, Title, Canonical string
		Body                     template.HTML
		Languages                []tour.LanguageLink
	}{locale, title, canonical, template.HTML(content), languages})
	return out.Bytes(), err
}

func nodeText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		b.WriteString(nodeText(child))
	}
	return strings.TrimSpace(b.String())
}

// Chrome uses existing technical identity and registry labels only. Pending
// Homepage successor/shared-language assets are never renderer inputs.
const sitePageTemplate = `<!doctype html>
<html lang="{{.Locale}}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>{{.Title}}</title><link rel="canonical" href="{{.Canonical}}">
<style>body{margin:0;font-family:system-ui,sans-serif;line-height:1.6;color:#20252b}header,main,footer{padding:1rem max(1rem,calc((100% - 70rem)/2))}header{background:#007d9c}header a{color:white}a{overflow-wrap:anywhere}pre{overflow:auto;padding:1rem;background:#f3f5f7}img{max-width:100%;height:auto}table{display:block;overflow:auto}.site-language-list{display:flex;flex-wrap:wrap;gap:.5rem 1.5rem;padding:0;list-style:none}footer{border-top:1px solid #ddd}main{overflow-wrap:anywhere}</style></head>
<body><header class="top-bar"><a href="/">Go</a></header>{{.Body}}
<footer class="site-footer"><ul class="site-language-list">{{range .Languages}}<li>{{if .Current}}<span aria-current="page">{{.EnglishName}} — {{.Autonym}}</span>{{else}}<a href="{{.URL}}">{{.EnglishName}} — {{.Autonym}}</a>{{end}}</li>{{end}}</ul></footer></body></html>
`

func shellAttribute(n *html.Node, name string) string {
	for _, attr := range n.Attr {
		if attr.Key == name {
			return attr.Val
		}
	}
	return ""
}

func shellHasClass(n *html.Node, class string) bool {
	return n != nil && slices.Contains(strings.Fields(shellAttribute(n, "class")), class)
}

func shellWithinClass(n *html.Node, class string) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if shellHasClass(p, class) {
			return true
		}
	}
	return false
}

func shellSetAttribute(n *html.Node, key, value string) {
	for i := range n.Attr {
		if n.Attr[i].Key == key {
			n.Attr[i].Val = value
			return
		}
	}
	n.Attr = append(n.Attr, html.Attribute{Key: key, Val: value})
}

// Repair composition at the actual render boundary, retaining the frozen
// upstream template and language inputs. Use the existing translated gopher
// partial and desktop social labels as the language authority.
func (c *Content) repairRenderedShellComposition(page ContentPage, raw []byte) ([]byte, error) {
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	if page.Route == "/" && page.Path == "_content/index.md" {
		t := template.New("site.tmpl").Funcs(c.shellFuncs(page))
		if err := tmplfunc.Parse(t, string(c.Data["_content/site.tmpl"])); err != nil {
			return nil, err
		}
		if err := repairHomepageDestinations(doc, t); err != nil {
			return nil, err
		}
	}
	if err := repairShellNavigation(doc); err != nil {
		return nil, err
	}
	repairLinkOpeningSemantics(doc)
	var out bytes.Buffer
	err = html.Render(&out, doc)
	return out.Bytes(), err
}

func repairHomepageDestinations(doc *html.Node, t *template.Template) error {
	const plane = "/images/gophers/biplane.svg"
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		// The paired light/dark topic icons are decorative beside the visible
		// card title and description, including the DevOps gear.
		if n.Data == "img" && shellHasClass(n.Parent, "WhyGo-reasonIcon") && shellAttribute(n.Parent, "role") == "presentation" {
			shellSetAttribute(n, "alt", "")
		}
		if n.Data == "img" && (shellAttribute(n, "src") == plane || shellAttribute(n, "src") == "https://go.dev"+plane) && shellWithinClass(n, "WhyGo-reasonShowMoreImgWrapper") {
			var out bytes.Buffer
			if err := t.ExecuteTemplate(&out, "gopher info", map[string]any{"info": "color: plane"}); err != nil {
				return err
			}
			fragment, err := html.Parse(&out)
			if err != nil {
				return err
			}
			var alt string
			for img := range fragment.Descendants() {
				if img.Type == html.ElementNode && img.Data == "img" && shellAttribute(img, "src") == plane {
					if alt != "" {
						return fmt.Errorf("ambiguous plane illustration description")
					}
					alt = shellAttribute(img, "alt")
				}
			}
			if strings.TrimSpace(alt) == "" {
				return fmt.Errorf("plane illustration lacks its shared localized description")
			}
			shellSetAttribute(n, "alt", alt)
		}
		if n.Data != "p" || !shellWithinClass(n, "Hero-footnote") {
			continue
		}
		var command bool
		var download *html.Node
		for child := range n.Descendants() {
			if child.Type != html.ElementNode {
				continue
			}
			if child.Data == "code" && nodeText(child) == "go" {
				command = true
			}
			if child.Data == "a" && (shellAttribute(child, "href") == "/dl" || shellAttribute(child, "href") == "https://go.dev/dl") {
				if download != nil {
					return fmt.Errorf("ambiguous Homepage module service link")
				}
				download = child
			}
		}
		if command && download != nil {
			shellSetAttribute(download, "href", "https://proxy.golang.org/")
		}
	}
	return nil
}

func repairShellNavigation(doc *html.Node) error {
	const descriptionID = "dropdown-description"
	var menu *html.Node
	var descriptions []*html.Node
	type socialLink struct{ label, src string }
	desktop := map[string]socialLink{}
	var mobile []*html.Node
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if n.Data == "ul" && shellHasClass(n, "Header-menu") {
			if menu != nil {
				return fmt.Errorf("ambiguous desktop navigation menu")
			}
			menu = n
		}
		if shellAttribute(n, "id") == descriptionID {
			descriptions = append(descriptions, n)
		}
		// The frozen mobile drawer uses fragment-only anchors as submenu
		// controls. Resolving an empty fragment as a page URL causes its
		// native activation to reload the page after site.js opens the drawer.
		if n.Data == "a" && shellHasClass(n.Parent, "js-mobile-subnav-trigger") {
			for child := n.Parent.FirstChild; child != nil; child = child.NextSibling {
				if shellHasClass(child, "NavigationDrawer-submenuItem") {
					shellSetAttribute(n, "href", "#")
					break
				}
			}
		} else if n.Data == "a" && shellHasClass(n.Parent, "NavigationDrawer-header") && shellWithinClass(n, "NavigationDrawer-submenuItem") {
			shellSetAttribute(n, "href", "#")
		}
		if n.Data != "a" || !shellHasClass(n, "Header-socialIcon") {
			continue
		}
		if shellWithinClass(n, "NavigationDrawer") {
			mobile = append(mobile, n)
			continue
		}
		if !shellWithinClass(n, "Header-menu") {
			continue
		}
		img := projectFind(n, "img")
		if img == nil {
			return fmt.Errorf("desktop social link missing its icon")
		}
		href := shellAttribute(n, "href")
		item := socialLink{shellAttribute(n, "aria-label"), shellAttribute(img, "src")}
		if href == "" || item.label == "" || item.src == "" {
			return fmt.Errorf("desktop social link identity incomplete")
		}
		if old, ok := desktop[href]; ok && old != item {
			return fmt.Errorf("ambiguous social destination name")
		}
		desktop[href] = item
	}
	for _, n := range mobile {
		if strings.TrimSpace(shellAttribute(n, "aria-label")) != "" {
			continue
		}
		img := projectFind(n, "img")
		item, ok := desktop[shellAttribute(n, "href")]
		if !ok || img == nil || shellAttribute(img, "src") != item.src {
			return fmt.Errorf("mobile social link lacks its exact desktop name")
		}
		shellSetAttribute(n, "aria-label", item.label)
		shellSetAttribute(img, "alt", "")
	}
	if menu == nil || len(descriptions) == 0 {
		return nil
	}
	for _, d := range descriptions {
		if d.Data != "div" || !shellHasClass(d, "screen-reader-only") || nodeText(d) != nodeText(descriptions[0]) || !shellWithinClass(d, "Header-menu") && len(descriptions) > 1 {
			return fmt.Errorf("ambiguous dropdown description")
		}
	}
	for item := menu.FirstChild; item != nil; item = item.NextSibling {
		if item.Type != html.ElementNode || item.Data != "li" {
			continue
		}
		var control *html.Node
		submenu := false
		for n := item.FirstChild; n != nil; n = n.NextSibling {
			if n.Type != html.ElementNode {
				continue
			}
			if n.Data == "a" {
				control = n
			}
			if n.Data == "ul" && shellHasClass(n, "Header-submenu") {
				submenu = true
			}
		}
		if control == nil {
			continue
		}
		if submenu {
			// This source-owned control also uses an empty same-document
			// fragment to open the submenu, rather than navigate to a page.
			shellSetAttribute(control, "href", "#")
			continue
		}
		removeShellDescriptionRefs(control, func(ref string) bool { return ref == descriptionID })
	}
	if len(descriptions) > 1 {
		for _, d := range descriptions {
			d.Parent.RemoveChild(d)
		}
		menu.Parent.InsertBefore(descriptions[0], menu.NextSibling)
	}
	return nil
}

// Remove only the selected IDREFs, preserving every other description.
func removeShellDescriptionRefs(n *html.Node, remove func(string) bool) {
	for i := len(n.Attr) - 1; i >= 0; i-- {
		if n.Attr[i].Key != "aria-describedby" {
			continue
		}
		refs := strings.Fields(n.Attr[i].Val)
		count := len(refs)
		refs = slices.DeleteFunc(refs, remove)
		if len(refs) == count {
			continue
		}
		if len(refs) == 0 {
			n.Attr = append(n.Attr[:i], n.Attr[i+1:]...)
		} else {
			n.Attr[i].Val = strings.Join(refs, " ")
		}
	}
}

// These IDs identify the frozen shell/Homepage/Docs new-window announcements.
// The hidden description shape matters: the installation page also uses
// download-description for its visible download control.
func shellWindowDescription(n *html.Node) bool {
	if n.Type != html.ElementNode || n.Data != "div" || !shellHasClass(n, "screen-reader-only") || !slices.ContainsFunc(n.Attr, func(a html.Attribute) bool { return a.Key == "hidden" }) {
		return false
	}
	switch shellAttribute(n, "id") {
	case "footer-description", "newwindow-description", "getStarted-description", "download-description", "index-description":
		return true
	}
	return false
}

func windowHintText(s string) string {
	s = strings.TrimFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsPunct(r) })
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// The upstream social/case-study labels append the opening behavior in a
// parenthetical. Match that annotation against the existing localized message
// before removing it, leaving the destination name and other wording intact.
func removeWindowLabelHint(label string, hints map[string]bool) string {
	trimmed := strings.TrimSpace(label)
	last, _ := utf8.DecodeLastRuneInString(trimmed)
	start := strings.LastIndexFunc(trimmed, func(r rune) bool { return unicode.Is(unicode.Ps, r) })
	if start <= 0 || !unicode.Is(unicode.Pe, last) || !hints[windowHintText(trimmed[start:])] {
		return label
	}
	return strings.TrimRightFunc(trimmed[:start], func(r rune) bool { return unicode.IsSpace(r) || r == ',' || r == '，' })
}

// Both shared chrome and page content have the same native link behavior.
// Remove a new-window announcement only when the effective target stays in
// the existing browsing context. Preserve new-window/named targets and all
// independent ARIA descriptions. This never changes destinations or targets.
func repairLinkOpeningSemantics(doc *html.Node) {
	descriptions := map[string]bool{}
	hints := map[string]bool{}
	baseTarget := ""
	for n := range doc.Descendants() {
		if shellWindowDescription(n) {
			descriptions[shellAttribute(n, "id")] = true
			if hint := windowHintText(nodeText(n)); hint != "" {
				hints[hint] = true
			}
		}
		if n.Type == html.ElementNode && n.Data == "base" && baseTarget == "" {
			baseTarget = shellAttribute(n, "target")
		}
	}
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "a" {
			continue
		}
		target := shellAttribute(n, "target")
		if target == "" {
			target = baseTarget
		}
		switch strings.ToLower(target) {
		case "", "_self", "_parent", "_top":
		default:
			continue
		}
		removeShellDescriptionRefs(n, func(ref string) bool { return descriptions[ref] })
		if shellHasClass(n, "Header-socialIcon") || shellHasClass(n, "WhoUsesCaseStudyList-caseStudyLink") {
			label := shellAttribute(n, "aria-label")
			if name := removeWindowLabelHint(label, hints); name != label && name != "" {
				shellSetAttribute(n, "aria-label", name)
			}
		}
	}
}
