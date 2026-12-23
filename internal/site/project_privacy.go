package site

import (
	"bytes"
	"fmt"
	"net/url"

	"github.com/shuijingwan/go-tour-i18n/internal/assets"
	"golang.org/x/net/html"
)

const projectPrivacySettingsID = "privacy-settings"

// Upstream HaTS writes survey sampling cookies and may load a third-party
// feedback script. Exclude its exact Site resource on the disclosure page,
// before or after shared asset URL projection.
func omitPrivacySurvey(doc *html.Node) bool {
	var scripts []*html.Node
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "script" {
			continue
		}
		u, err := url.Parse(projectAttribute(n, "src"))
		if err == nil && u.User == nil && u.Path == "/js/hats.js" &&
			(u.Host == "" || u.Host == "go.dev" || "https://"+u.Host == assets.BaseURL) {
			scripts = append(scripts, n)
		}
	}
	for _, n := range scripts {
		n.Parent.RemoveChild(n)
	}
	return len(scripts) != 0
}

// The reviewed source supplies both the disclosure and the settings label.
// The disclosure cannot host the CMP, so move its existing control to the
// covered homepage and leave a regular same-origin navigation link in its place.
// This is a delivery projection, independent of the frozen language assets.
func deliverProjectPrivacy(raw []byte, runtimeHead bool) ([]byte, *html.Node, error) {
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, nil, err
	}
	removedSurvey := omitPrivacySurvey(doc)
	if !runtimeHead {
		if !removedSurvey {
			return raw, nil, nil
		}
		var out bytes.Buffer
		err := html.Render(&out, doc)
		return out.Bytes(), nil, err
	}
	var section, button *html.Node
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if projectAttribute(n, "id") == "privacy" {
			if n.Data != "section" || section != nil {
				return nil, nil, fmt.Errorf("ambiguous project privacy section")
			}
			section = n
		}
		for _, attr := range n.Attr {
			if attr.Key == "data-project-privacy-revoke" {
				if n.Data != "button" || button != nil {
					return nil, nil, fmt.Errorf("ambiguous project privacy control")
				}
				button = n
			}
		}
	}
	if section == nil || button == nil || nodeText(button) == "" || projectAttribute(button, "type") != "button" {
		return nil, nil, fmt.Errorf("reviewed project privacy control missing")
	}
	owned := false
	for n := range section.Descendants() {
		owned = owned || n == button
	}
	if !owned {
		return nil, nil, fmt.Errorf("project privacy control outside disclosure")
	}
	// The CMP controller exposes this action only after discovering an
	// applicable, usable consent API, even on an ordinary page.
	hidden := false
	for _, attr := range button.Attr {
		hidden = hidden || attr.Key == "hidden"
	}
	if !hidden {
		return nil, nil, fmt.Errorf("project privacy control must initially be hidden")
	}
	link := projectElement("a", "")
	link.Attr = []html.Attribute{{Key: "href", Val: "/#" + projectPrivacySettingsID}, {Key: "target", Val: "_self"}}
	for child := button.FirstChild; child != nil; child = child.NextSibling {
		link.AppendChild(projectClone(child))
	}
	button.Parent.InsertBefore(link, button)
	button.Parent.RemoveChild(button)
	var out bytes.Buffer
	if err := html.Render(&out, doc); err != nil {
		return nil, nil, err
	}
	return out.Bytes(), button, nil
}

// Keep a concrete fragment destination even before the CMP makes the original
// hidden button available. The existing consent controller owns visibility and
// withdrawal on this ordinary, ad-free Homepage.
func installProjectPrivacyControl(raw []byte, button *html.Node) ([]byte, error) {
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	var legal *html.Node
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if projectAttribute(n, "id") == projectPrivacySettingsID {
			return nil, fmt.Errorf("duplicate project privacy settings destination")
		}
		for _, attr := range n.Attr {
			if attr.Key == "data-project-privacy-revoke" {
				return nil, fmt.Errorf("duplicate project privacy control")
			}
		}
		if projectAttribute(n, "data-project-footer-row") == "legal" {
			if legal != nil || projectAttribute(n, "id") != "" {
				return nil, fmt.Errorf("ambiguous project privacy settings destination")
			}
			legal = n
		}
	}
	if legal == nil {
		return nil, fmt.Errorf("project privacy settings footer missing")
	}
	legal.Attr = append(legal.Attr, html.Attribute{Key: "id", Val: projectPrivacySettingsID})
	legal.AppendChild(&html.Node{Type: html.TextNode, Data: " "})
	legal.AppendChild(button)
	var out bytes.Buffer
	err = html.Render(&out, doc)
	return out.Bytes(), err
}
