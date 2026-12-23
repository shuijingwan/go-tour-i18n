package site

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
	"golang.org/x/net/html"
)

func checkSurfaceCompositionRepairs(t *testing.T, raw []byte, planeAlt string, home bool) {
	t.Helper()
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	desktop := map[string]string{}
	mobile := map[string]string{}
	actualDropdowns, mobileControls, descriptions, decorativeIcons := 0, 0, 0, 0
	link, plane := false, false
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if shellAttribute(n, "id") == "dropdown-description" {
			descriptions++
		}
		if n.Data == "a" && shellHasClass(n, "Header-socialIcon") {
			label := strings.TrimSpace(shellAttribute(n, "aria-label"))
			if label == "" {
				t.Fatal("unnamed social link", shellAttribute(n, "href"))
			}
			if shellWithinClass(n, "NavigationDrawer") {
				mobile[shellAttribute(n, "href")] = label
				if img := projectFind(n, "img"); img == nil || shellAttribute(img, "alt") != "" {
					t.Fatal("mobile image is not decorative")
				}
			} else if shellWithinClass(n, "Header-menu") {
				desktop[shellAttribute(n, "href")] = label
			}
		}
		if n.Data == "a" && shellWithinClass(n, "Header-menu") && shellHasClass(n.Parent, "Header-menuItem") {
			actual := false
			for ch := n.Parent.FirstChild; ch != nil; ch = ch.NextSibling {
				actual = actual || ch.Data == "ul" && shellHasClass(ch, "Header-submenu")
			}
			described := strings.Contains(shellAttribute(n, "aria-describedby"), "dropdown-description")
			if actual != described {
				t.Fatal("dropdown description does not match actual submenu", shellAttribute(n, "href"))
			}
			if actual {
				actualDropdowns++
				if shellAttribute(n, "href") != "#" {
					t.Fatal("actual desktop submenu control reloads its page")
				}
			}
		}
		if n.Data == "a" && (shellHasClass(n.Parent, "js-mobile-subnav-trigger") || shellHasClass(n.Parent, "NavigationDrawer-header") && shellWithinClass(n, "NavigationDrawer-submenuItem")) {
			mobileControls++
			if shellAttribute(n, "href") != "#" {
				t.Fatal("mobile submenu control reloads its page")
			}
		}
		if n.Data == "a" && shellWithinClass(n, "Hero-footnote") && shellAttribute(n, "href") == "https://proxy.golang.org/" {
			link = true
		}
		if n.Data == "img" && shellHasClass(n.Parent, "WhyGo-reasonIcon") {
			if shellAttribute(n, "alt") != "" {
				t.Fatal("topic icon must be decorative", shellAttribute(n, "src"))
			}
			decorativeIcons++
		}
		if n.Data == "img" && shellWithinClass(n, "WhyGo-reasonShowMoreImgWrapper") && strings.HasSuffix(shellAttribute(n, "src"), "/images/gophers/biplane.svg") {
			if shellAttribute(n, "alt") != planeAlt {
				t.Fatal("wrong plane description")
			}
			plane = true
		}
	}
	if len(desktop) == 0 || len(desktop) != len(mobile) || descriptions != 1 || actualDropdowns == 0 || mobileControls != 2*actualDropdowns {
		t.Fatal("incomplete navigation", len(desktop), len(mobile), descriptions, actualDropdowns)
	}
	for href, label := range desktop {
		if mobile[href] != label {
			t.Fatal("mobile destination label differs", href)
		}
	}
	if home && (!link || !plane || decorativeIcons != 8) {
		t.Fatal("Homepage composition repairs missing", link, plane, decorativeIcons)
	}
}

func TestSurfaceCompositionRepairs(t *testing.T) {
	root, _ := filepath.Abs("../..")
	c := &Content{Resolver: testResolver(t, "site-v2-shell", "learn-docs-v1", "tour-v1"), Data: map[string][]byte{}}
	for _, name := range []string{"_content/site.tmpl", "_content/menus.yaml", "_content/resources.yaml", "_content/testimonials.yaml", "_content/learn/training.yaml"} {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		c.Data[name] = b
	}
	body, err := os.ReadFile(filepath.Join(root, "_content/index.md"))
	if err != nil {
		t.Fatal(err)
	}
	c.Companies, err = sitecontent.FrozenHomepageCompanies(root)
	if err != nil {
		t.Fatal(err)
	}
	page := ContentPage{Route: "/", Path: "_content/index.md", Format: "md", Content: body}
	raw, err := c.renderPage("en", page)
	if err != nil {
		t.Fatal(err)
	}
	checkSurfaceCompositionRepairs(t, raw, "Go gopher in a plane", true)
	if !bytes.Contains(raw, []byte("https://go.dev/dl")) {
		t.Fatal("normal download link removed")
	}
	// The Docs layout itself inserts links after the base shell is rendered.
	// Verify the shared behavior correction reaches those links as well.
	c.Pages = map[string]ContentPage{"/": page}
	for route, name := range map[string]string{"/doc/": "_content/doc/index.html", "/doc/install": "_content/doc/install.html"} {
		body, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		c.Pages[route] = ContentPage{Route: route, Path: name, Format: "html", Content: body}
	}
	if err := c.bindBreadcrumbSources(root); err != nil {
		t.Fatal(err)
	}
	for _, route := range []string{"/doc/", "/doc/install"} {
		raw, err := c.renderPage("en", c.Pages[route])
		if err != nil {
			t.Fatal(err)
		}
		checkSurfaceCompositionRepairs(t, raw, "", false)
		doc, err := html.Parse(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		feedback, download := false, false
		for n := range doc.Descendants() {
			if n.Type != html.ElementNode {
				continue
			}
			if n.Data == "span" && shellAttribute(n, "id") == "download-description" {
				download = nodeText(n) != ""
			}
			if n.Data == "a" && shellAttribute(n, "href") == "https://github.com/golang/go/issues" && shellHasClass(n, "btn") {
				feedback = true
				if strings.Contains(shellAttribute(n, "aria-describedby"), "footer-description") {
					t.Fatal("Docs layout feedback still advertises a new window")
				}
			}
		}
		if route == "/doc/install" && (!feedback || !download) {
			t.Fatal("composed Docs feedback or legitimate download label missing", feedback, download)
		}
	}
}

func TestLinkOpeningSemantics(t *testing.T) {
	const input = `<html><body>
<div class="screen-reader-only" id="footer-description" hidden>Opens in new window.</div>
<div class="screen-reader-only" id="newwindow-description" hidden>在新窗口中打开。</div>
<div class="screen-reader-only" id="getStarted-description" hidden>Opens a new window with the Get Started guide.</div>
<div class="screen-reader-only" id="index-description" hidden>Opens in new window.</div>
<span id="download-description">Download</span><span id="independent">Other information</span>
<a id="ordinary" href="/doc/" aria-describedby="independent footer-description download-description index-description">Docs</a>
<a id="start" href="/learn/" target="_self" aria-describedby="getStarted-description">Start</a>
<a id="blank" href="https://example.org" target="_blank" aria-describedby="footer-description independent">External</a>
<a id="named" href="/doc/" target="help" aria-describedby="index-description">Help</a>
<a id="social-en" class="Header-socialIcon" href="https://github.com/golang" aria-label="Get connected with github (Opens in new window)"><img alt=""></a>
<a id="social-zh" class="Header-socialIcon" href="https://github.com/golang" aria-label="通过 github 加入交流（在新窗口中打开）"><img alt=""></a>
<a id="case-local" class="WhoUsesCaseStudyList-caseStudyLink" href="/solutions/example" aria-label="View CaseStudy of Example, (opens in new window)">Example</a>
<a id="case-blank" class="WhoUsesCaseStudyList-caseStudyLink" href="https://example.org" target="_blank" aria-label="View CaseStudy of Example, (opens in new window)">Example</a>
<a id="other-label" class="Header-socialIcon" href="/help" aria-label="Community (support)">Help</a>
<button id="action" aria-describedby="footer-description independent">Action</button>
</body></html>`
	doc, err := html.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	repairLinkOpeningSemantics(doc)
	want := map[string]struct{ description, name, href, target string }{
		"ordinary":    {"independent download-description", "", "/doc/", ""},
		"start":       {"", "", "/learn/", "_self"},
		"blank":       {"footer-description independent", "", "https://example.org", "_blank"},
		"named":       {"index-description", "", "/doc/", "help"},
		"social-en":   {"", "Get connected with github", "https://github.com/golang", ""},
		"social-zh":   {"", "通过 github 加入交流", "https://github.com/golang", ""},
		"case-local":  {"", "View CaseStudy of Example", "/solutions/example", ""},
		"case-blank":  {"", "View CaseStudy of Example, (opens in new window)", "https://example.org", "_blank"},
		"other-label": {"", "Community (support)", "/help", ""},
		"action":      {"footer-description independent", "", "", ""},
	}
	for n := range doc.Descendants() {
		id := shellAttribute(n, "id")
		if expected, ok := want[id]; ok {
			got := struct{ description, name, href, target string }{shellAttribute(n, "aria-describedby"), shellAttribute(n, "aria-label"), shellAttribute(n, "href"), shellAttribute(n, "target")}
			if got != expected {
				t.Errorf("%s: got %+v, want %+v", id, got, expected)
			}
			delete(want, id)
		}
	}
	if len(want) != 0 {
		t.Fatal("missing tested links", want)
	}
}
