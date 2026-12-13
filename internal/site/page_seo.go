package site

import (
	"bytes"
	"fmt"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func applyPageSEODescription(raw []byte, description string) ([]byte, error) {
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	var head *html.Node
	for node := doc.FirstChild; node != nil; node = node.NextSibling {
		if node.DataAtom != atom.Html {
			continue
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if child.DataAtom == atom.Head {
				head = child
				break
			}
		}
	}
	if head == nil {
		return nil, fmt.Errorf("Page SEO requires a rendered HTML head")
	}
	for node := head.FirstChild; node != nil; {
		next := node.NextSibling
		if node.DataAtom == atom.Meta {
			for _, attr := range node.Attr {
				if (attr.Key == "name" || attr.Key == "property") &&
					(strings.EqualFold(attr.Val, "description") || strings.EqualFold(attr.Val, "og:description")) {
					head.RemoveChild(node)
					break
				}
			}
		}
		node = next
	}
	for _, field := range []html.Attribute{{Key: "name", Val: "description"}, {Key: "property", Val: "og:description"}} {
		head.AppendChild(&html.Node{Type: html.ElementNode, Data: "meta", DataAtom: atom.Meta,
			Attr: []html.Attribute{field, {Key: "content", Val: description}}})
	}
	var out bytes.Buffer
	if err := html.Render(&out, doc); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
