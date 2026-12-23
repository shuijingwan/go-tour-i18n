package site

import (
	"bytes"
	"fmt"
	"io/fs"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/tour"
	"golang.org/x/net/html"
)

func (c *Content) addProjectPanels(doc, main *html.Node, locale string) error {
	var status, support *html.Node
	for n := main.FirstChild; n != nil; n = n.NextSibling {
		if n.Type != html.ElementNode || n.Data != "section" {
			continue
		}
		for _, attr := range n.Attr {
			if (attr.Key == "id" && attr.Val == "project-status") || (attr.Key == "data-project-section" && attr.Val == "status") {
				status = n
			}
			if (attr.Key == "id" && attr.Val == "support") || (attr.Key == "data-project-section" && attr.Val == "support") {
				support = n
			}
		}
	}
	if status == nil && support == nil {
		return nil
	}
	statusPanel, supportPanel, err := tour.SourceProjectPanels(locale, c.baselineCommit)
	if err != nil {
		return err
	}
	if status != nil {
		if c.baselineCommit != "" {
			link := projectFind(statusPanel, "a")
			expected := strings.TrimSuffix(c.baselineRepository, ".git") + "/commit/" + c.baselineCommit
			if link == nil || projectAttribute(link, "href") != expected {
				return fmt.Errorf("project status upstream baseline differs from site coverage")
			}
		}
		status.AppendChild(statusPanel)
	}
	if support != nil {
		for n := range supportPanel.Descendants() {
			if n.Data != "img" {
				continue
			}
			for _, a := range n.Attr {
				if a.Key == "alt" && a.Val != "" {
					frame := n.Parent
					frame.Parent.InsertBefore(projectText("h3", a.Val), frame)
				}
			}
		}
		support.AppendChild(supportPanel)
		script := projectElement("script", "")
		script.Attr = []html.Attribute{{Key: "src", Val: "/tour/static/js/support.js"}}
		projectFind(doc, "body").AppendChild(script)
	}
	return nil
}

// Publication metadata is written after the immutable release build. Only the
// existing status panel is updated using the verified bundle's own metadata.
func publishedProjectStatus(raw []byte, locale string, content fs.FS) ([]byte, error) {
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	var status *html.Node
	for n := range doc.Descendants() {
		for _, a := range n.Attr {
			if n.Data == "dl" && a.Key == "class" && a.Val == "site-status" {
				status = n
				break
			}
		}
		if status != nil {
			break
		}
	}
	if status == nil {
		return raw, nil
	}
	panel, _, err := tour.ProjectPanels(locale, content)
	if err != nil {
		return nil, err
	}
	// Publication only replaces the timestamp and other release metadata. The
	// already rendered upstream link must match the sealed metadata's source.
	oldLink, newLink := projectFind(status, "a"), projectFind(panel, "a")
	if oldLink == nil || newLink == nil || projectAttribute(oldLink, "href") != projectAttribute(newLink, "href") {
		return nil, fmt.Errorf("release project status upstream baseline differs from rendered source")
	}
	status.Parent.InsertBefore(panel, status)
	status.Parent.RemoveChild(status)
	var out bytes.Buffer
	err = html.Render(&out, doc)
	return out.Bytes(), err
}

func projectAttribute(node *html.Node, name string) string {
	for _, a := range node.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}
