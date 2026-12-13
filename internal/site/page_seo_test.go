package site

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func TestPageSEODescriptionInBothSiteLayouts(t *testing.T) {
	for _, name := range []string{"compact", "shared-shell"} {
		t.Run(name, func(t *testing.T) {
			route := "/learn/"
			c := &Content{Data: map[string][]byte{}, Resolver: &Resolver{origin: "https://locale.example", routes: map[string]bool{route: true}}}
			if name == "shared-shell" {
				c.Data["_content/site.tmpl"] = []byte(`{{define "entirepage"}}<html lang="en"><head><title>{{.title}}</title><meta name="description" content="old summary"><meta name="og:description" content="old summary"></head><body><main>{{.Content}}</main></body></html>{{end}}`)
				for _, name := range []string{"menus", "resources", "testimonials"} {
					c.Data["_content/"+name+".yaml"] = []byte("[]\n")
				}
			}
			p := ContentPage{Path: "_content/learn/index.html", Route: route, Format: "html", Description: `正式描述包含 "Go" 与 &，用于两个 HTML 标签。`, Content: []byte("<main><h1>Fixture</h1><p>Original accepted body</p></main>")}
			rendered, err := c.renderPage("zh-CN", p)
			if err != nil {
				t.Fatal(err)
			}
			z := html.NewTokenizer(strings.NewReader(string(rendered)))
			got := map[string][]string{}
			for z.Next() != html.ErrorToken {
				token := z.Token()
				if token.Data != "meta" {
					continue
				}
				var key, content string
				for _, a := range token.Attr {
					switch {
					case a.Key == "name" && a.Val == "description", a.Key == "property" && a.Val == "og:description":
						key = a.Val
					case a.Key == "content":
						content = a.Val
					}
				}
				got[key] = append(got[key], content)
			}
			for _, key := range []string{"description", "og:description"} {
				if len(got[key]) != 1 || got[key][0] != p.Description {
					t.Fatal("missing or mis-escaped formal SEO description", key, got)
				}
			}
			if !strings.Contains(string(rendered), "Original accepted body") {
				t.Fatal("SEO modified accepted body")
			}
		})
	}
}
