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
	actualDropdowns, descriptions := 0, 0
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
			}
		}
		if n.Data == "a" && shellWithinClass(n, "Hero-footnote") && shellAttribute(n, "href") == "https://proxy.golang.org/" {
			link = true
		}
		if n.Data == "img" && shellWithinClass(n, "WhyGo-reasonShowMoreImgWrapper") && strings.HasSuffix(shellAttribute(n, "src"), "/images/gophers/biplane.svg") {
			if shellAttribute(n, "alt") != planeAlt {
				t.Fatal("wrong plane description")
			}
			plane = true
		}
	}
	if len(desktop) == 0 || len(desktop) != len(mobile) || descriptions != 1 || actualDropdowns == 0 {
		t.Fatal("incomplete navigation", len(desktop), len(mobile), descriptions, actualDropdowns)
	}
	for href, label := range desktop {
		if mobile[href] != label {
			t.Fatal("mobile destination label differs", href)
		}
	}
	if home && (!link || !plane) {
		t.Fatal("Homepage composition repairs missing", link, plane)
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
}
