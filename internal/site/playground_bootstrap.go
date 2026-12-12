package site

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/tour"
	"golang.org/x/net/html"
)

const playgroundUIBootstrapID = "site-playground-ui"

var playgroundAssignment = regexp.MustCompile(`window\s*(?:\.\s*(?:__tourUIMessages|playgroundBaseURL)|\[\s*['"](?:__tourUIMessages|playgroundBaseURL)['"]\s*\])\s*=`)

// The frozen Site shell intentionally shares playground.js across its pages.
// Bind its message dependency whenever that runtime is loaded, without adding
// state to standalone static pages that do not load the shared runtime.
func bindPlaygroundUI(doc, runtime *html.Node, preview bool) error {
	if runtime == nil {
		return nil
	}
	locale := ""
	var existing *html.Node
	seenRuntime, existingBeforeRuntime := false, false
	var walk func(*html.Node) error
	walk = func(n *html.Node) error {
		if n == runtime {
			seenRuntime = true
		}
		if n.Type == html.ElementNode {
			id := ""
			for _, a := range n.Attr {
				if n.Data == "html" && a.Key == "lang" {
					locale = a.Val
				}
				if a.Key == "id" {
					id = a.Val
				}
			}
			if id == playgroundUIBootstrapID {
				if existing != nil || n.Data != "script" || len(n.Attr) != 1 {
					return fmt.Errorf("duplicate or invalid Site Playground bootstrap")
				}
				existing, existingBeforeRuntime = n, !seenRuntime
			} else if n.Data == "script" && playgroundAssignment.MatchString(nodeText(n)) {
				return fmt.Errorf("conflicting Site Playground bootstrap")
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
		return err
	}
	bootstrap, err := tour.UIMessagesBootstrap(locale)
	if err != nil {
		return err
	}
	script := string(bootstrap)
	if !preview {
		endpoint, err := json.Marshal(tour.ProductionPlaygroundBaseURL)
		if err != nil {
			return err
		}
		script += "\nwindow.playgroundBaseURL = " + string(endpoint) + ";"
	}
	if existing != nil {
		current := nodeText(existing)
		// Publication also projects the carried Preview plan's HTML. Only the
		// exact locale bootstrap may be promoted to the production transport.
		if !existingBeforeRuntime || (current != strings.TrimSpace(script) &&
			(preview || current != strings.TrimSpace(string(bootstrap)))) {
			return fmt.Errorf("stale or misordered Site Playground bootstrap")
		}
		if current != strings.TrimSpace(script) {
			for existing.FirstChild != nil {
				existing.RemoveChild(existing.FirstChild)
			}
			existing.AppendChild(&html.Node{Type: html.TextNode, Data: script})
		}
		return nil
	}
	n := &html.Node{Type: html.ElementNode, Data: "script", Attr: []html.Attribute{{Key: "id", Val: playgroundUIBootstrapID}}}
	n.AppendChild(&html.Node{Type: html.TextNode, Data: script})
	runtime.Parent.InsertBefore(n, runtime)
	return nil
}
