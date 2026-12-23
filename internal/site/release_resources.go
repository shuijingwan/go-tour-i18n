package site

import (
	"bytes"
	"fmt"
	"net/url"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/assets"
	"golang.org/x/net/html"
)

// DeliveryResources is a downstream execution adapter. It leaves the frozen
// language renderer/source-adoption contract intact; both Preview composition
// and publication consume the same resource policy after language rendering.
func DeliveryResources(route string, body []byte, development ...bool) ([]byte, error) {
	return deliveryResources("", "", route, body, len(development) == 1 && development[0])
}

func deliveryResources(locale, origin, route string, body []byte, preview bool) ([]byte, error) {
	doc, e := html.Parse(bytes.NewReader(body))
	if e != nil {
		return nil, e
	}
	if e := omitSourceTelemetry(doc); e != nil {
		return nil, e
	}
	if e := omitSourceCookieNotice(doc); e != nil {
		return nil, e
	}
	if route == "/translation/" {
		privacy, err := projectPrivacyHeading(body)
		if err != nil {
			return nil, err
		}
		if privacy != "" {
			omitPrivacySurvey(doc)
		}
	}
	if route == "/" {
		if e := omitHomepageShare(doc); e != nil {
			return nil, e
		}
	}
	base, e := url.Parse("https://go.dev" + route)
	if e != nil {
		return nil, e
	}
	shared, e := url.Parse(assets.BaseURL)
	if e != nil {
		return nil, e
	}
	var playgroundRuntime *html.Node
	var walk func(*html.Node) error
	walk = func(n *html.Node) error {
		if n.Type == html.ElementNode {
			// Social previews also refer to project-owned images from the shell.
			localImageMetadata := false
			if assets.SameOrigin(locale) && n.Data == "meta" {
				for _, a := range n.Attr {
					if (a.Key == "name" || a.Key == "property") && (a.Val == "og:image" || a.Val == "twitter:image") {
						localImageMetadata = true
					}
				}
			}
			for i, a := range n.Attr {
				if a.Key != "src" && !(n.Data == "link" && a.Key == "href") && !(localImageMetadata && a.Key == "content") {
					continue
				}
				u, e := url.Parse(a.Val)
				if e != nil {
					return e
				}
				if u.Host != "" && u.Host != "go.dev" && u.Host != shared.Host {
					continue
				}
				u = base.ResolveReference(u)
				p := strings.TrimPrefix(u.Path, "/")
				if n.Data == "link" && a.Key == "href" && n.Parent != nil && n.Parent.Data == "head" {
					p = projectFavicon(n, p)
				}
				if n.Data == "script" && a.Key == "src" && p == "js/playground.js" && playgroundRuntime == nil {
					playgroundRuntime = n
				}
				if !assets.StaticPath(p) {
					continue
				}
				target, adapted := runtimeScriptURL(p)
				if !adapted || n.Data != "script" {
					target, e = assets.URL(locale, preview, p)
					if localImageMetadata && a.Key == "content" {
						target = origin + target
					}
				}
				if e != nil {
					return e
				}
				if u.RawQuery != "" {
					target += "?" + u.RawQuery
				}
				if u.Fragment != "" {
					target += "#" + u.EscapedFragment()
				}
				n.Attr[i].Val = target
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if e := walk(c); e != nil {
				return e
			}
		}
		return nil
	}
	if e = walk(doc); e != nil {
		return nil, e
	}
	if e = bindPlaygroundUI(doc, playgroundRuntime, preview); e != nil {
		return nil, e
	}
	var out bytes.Buffer
	e = html.Render(&out, doc)
	return out.Bytes(), e
}

// The frozen Site shell uses the upstream gopher favicon. Publish the same
// project-owned icons already used by Tour, through the normal asset policy.
func projectFavicon(link *html.Node, logicalPath string) string {
	rel := ""
	for _, attr := range link.Attr {
		if attr.Key == "rel" {
			rel = attr.Val
		}
	}
	var icon, size string
	switch {
	case rel == "icon" && logicalPath == "images/favicon-gopher.png":
		icon, size = "images/site-logo-32.png", "32x32"
	case rel == "icon" && logicalPath == "images/favicon-gopher.svg":
		icon, size = "images/site-logo.png", "512x512"
	case rel == "apple-touch-icon" && logicalPath == "images/favicon-gopher-plain.png":
		icon, size = "images/site-logo.png", "512x512"
	default:
		return logicalPath
	}
	for _, attr := range []html.Attribute{{Key: "type", Val: "image/png"}, {Key: "sizes", Val: size}} {
		found := false
		for i := range link.Attr {
			if link.Attr[i].Key == attr.Key {
				link.Attr[i].Val, found = attr.Val, true
			}
		}
		if !found {
			link.Attr = append(link.Attr, attr)
		}
	}
	return icon
}

// Preview and Production omit GTM embedded in the frozen upstream shell.
// This runs on rendered source, before the project-owned runtime injection
// of TOUR_ANALYTICS and TOUR_AD_HTML. The template engine removes HTML
// comments, so match complete loader/fallback roles or retained source markers.
// Unknown marked content fails closed; functional scripts remain untouched.
func omitSourceTelemetry(parent *html.Node) error {
	for n := parent.FirstChild; n != nil; {
		next := n.NextSibling
		if n.Type == html.ElementNode && sourceGTMNode(n) {
			parent.RemoveChild(n)
		} else if n.Type == html.CommentNode && (strings.TrimSpace(n.Data) == "Google Tag Manager" || strings.TrimSpace(n.Data) == "Google Tag Manager (noscript)") {
			end := n.NextSibling
			for end != nil && !(end.Type == html.CommentNode && strings.TrimSpace(end.Data) == "End "+strings.TrimSpace(n.Data)) {
				if !sourceGTMNode(end) {
					return fmt.Errorf("unexpected content inside source GTM block")
				}
				end = end.NextSibling
			}
			if end == nil {
				return fmt.Errorf("unclosed source GTM block")
			}
			next = end.NextSibling
			for node := n; node != next; {
				following := node.NextSibling
				parent.RemoveChild(node)
				node = following
			}
		} else if err := omitSourceTelemetry(n); err != nil {
			return err
		}
		n = next
	}
	return nil
}

func sourceGTMNode(n *html.Node) bool {
	if n.Type == html.TextNode {
		return strings.TrimSpace(n.Data) == ""
	}
	if n.Type != html.ElementNode {
		return false
	}
	attrs := map[string]string{}
	for _, a := range n.Attr {
		attrs[a.Key] = a.Val
	}
	switch n.Data {
	case "link":
		return len(attrs) == 2 && attrs["rel"] == "preconnect" && attrs["href"] == "https://www.googletagmanager.com"
	case "script":
		// Match the whole standard bootstrap, allowing whitespace/container
		// identity to vary. A script on a similar host, or a script containing
		// GTM text plus functional code, must never be silently discarded.
		const prefix = `(function(w,d,s,l,i){w[l]=w[l]||[];w[l].push({'gtm.start':newDate().getTime(),event:'gtm.js'});varf=d.getElementsByTagName(s)[0],j=d.createElement(s),dl=l!='dataLayer'?'&l='+l:'';j.async=true;j.src='https://www.googletagmanager.com/gtm.js?id='+i+dl;f.parentNode.insertBefore(j,f);})(window,document,'script','dataLayer','`
		const suffix = `');`
		code := strings.Join(strings.Fields(nodeText(n)), "")
		container := strings.TrimSuffix(strings.TrimPrefix(code, prefix), suffix)
		if len(attrs) != 0 || !strings.HasPrefix(code, prefix) || !strings.HasSuffix(code, suffix) || !strings.HasPrefix(container, "GTM-") || len(container) <= 4 {
			return false
		}
		for _, c := range container[4:] {
			if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
				return false
			}
		}
		return true
	case "noscript":
		if len(attrs) != 0 {
			return false
		}
		// With scripting enabled the HTML parser keeps noscript as raw text.
		// Parse that fragment to verify an actual GTM fallback iframe.
		doc, err := html.Parse(strings.NewReader(nodeText(n)))
		if err != nil {
			return false
		}
		frames := 0
		var valid func(*html.Node) bool
		valid = func(node *html.Node) bool {
			if node.Type == html.ElementNode {
				switch node.Data {
				case "html", "head", "body":
				case "iframe":
					frames++
					frame := map[string]string{}
					for _, a := range node.Attr {
						frame[a.Key] = a.Val
					}
					if len(frame) != 4 || frame["height"] != "0" || frame["width"] != "0" || strings.Join(strings.Fields(frame["style"]), "") != "display:none;visibility:hidden" {
						return false
					}
					u, err := url.Parse(frame["src"])
					if err != nil || u.Scheme != "https" || u.Host != "www.googletagmanager.com" || u.Path != "/ns.html" || u.User != nil || u.Query().Get("id") == "" {
						return false
					}
				default:
					return false
				}
			} else if node.Type == html.TextNode && strings.TrimSpace(node.Data) != "" {
				return false
			}
			for child := node.FirstChild; child != nil; child = child.NextSibling {
				if !valid(child) {
					return false
				}
			}
			return true
		}
		return valid(doc) && frames == 1
	}
	return false
}

// omitSourceCookieNotice removes only the inherited shared-shell notice,
// before project-owned runtime injections. Its acknowledgement does not
// collect or transmit consent for the project's actual services.
func omitSourceCookieNotice(parent *html.Node) error {
	for n := parent.FirstChild; n != nil; {
		next := n.NextSibling
		if n.Type == html.ElementNode && hasSourceCookieHook(n) {
			if !sourceCookieNoticeShape(n) {
				return fmt.Errorf("unsupported source Cookie notice structure")
			}
			parent.RemoveChild(n)
		} else if err := omitSourceCookieNotice(n); err != nil {
			return err
		}
		n = next
	}
	return nil
}

func hasSourceCookieHook(n *html.Node) bool {
	for _, a := range n.Attr {
		if a.Key == "class" {
			for _, class := range strings.Fields(a.Val) {
				if class == "js-cookieNotice" {
					return true
				}
			}
		}
	}
	return false
}

// Text is localized; the frozen element, class, link and button roles are not.
func sourceCookieNoticeShape(n *html.Node) bool {
	if n.Data != "section" || len(n.Attr) != 1 || n.Attr[0].Key != "class" ||
		n.Attr[0].Val != "Cookie-notice js-cookieNotice" {
		return false
	}
	children := func(parent *html.Node) ([]*html.Node, bool) {
		var nodes []*html.Node
		for c := parent.FirstChild; c != nil; c = c.NextSibling {
			switch c.Type {
			case html.TextNode:
			case html.ElementNode:
				nodes = append(nodes, c)
			default:
				return nil, false
			}
		}
		return nodes, true
	}
	divs, ok := children(n)
	if !ok || len(divs) != 2 || divs[0].Data != "div" || divs[1].Data != "div" ||
		len(divs[0].Attr) != 0 || len(divs[1].Attr) != 0 {
		return false
	}
	link, ok := children(divs[0])
	if !ok || len(link) != 1 || link[0].Data != "a" || len(link[0].Attr) != 2 {
		return false
	}
	attrs := map[string]string{}
	for _, a := range link[0].Attr {
		attrs[a.Key] = a.Val
	}
	if attrs["href"] != "https://policies.google.com/technologies/cookies" || attrs["target"] != "_blank" {
		return false
	}
	button, ok := children(divs[1])
	if !ok || len(button) != 1 || button[0].Data != "button" || len(button[0].Attr) != 1 ||
		button[0].Attr[0].Key != "class" || button[0].Attr[0].Val != "go-Button" {
		return false
	}
	for _, el := range []*html.Node{link[0], button[0]} {
		nodes, ok := children(el)
		if !ok || len(nodes) != 0 || strings.TrimSpace(nodeText(el)) == "" {
			return false
		}
	}
	return true
}

// The local Homepage supports compilation/formatting, not snippet storage.
// Frozen index.js registers Share on this selector and does not enable the
// share-and-save keyboard shortcut. Keep the language renderer and runtime
// assets intact; remove only the known unavailable control in delivery.
func omitHomepageShare(doc *html.Node) error {
	var button *html.Node
	var visit func(*html.Node) error
	visit = func(n *html.Node) error {
		if n.Type == html.ElementNode {
			attrs := map[string]string{}
			for _, a := range n.Attr {
				attrs[a.Key] = a.Val
			}
			for _, class := range strings.Fields(attrs["class"]) {
				if class != "js-playgroundShareEl" {
					continue
				}
				if button != nil || n.Data != "button" || len(n.Attr) != 2 ||
					attrs["class"] != "Button js-playgroundShareEl Playground-button" ||
					strings.TrimSpace(attrs["title"]) == "" || n.Parent == nil {
					return fmt.Errorf("unsupported Homepage Playground share control")
				}
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					if c.Type != html.TextNode {
						return fmt.Errorf("unsupported Homepage Playground share content")
					}
				}
				button = n
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if err := visit(c); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(doc); err != nil {
		return err
	}
	if button != nil {
		button.Parent.RemoveChild(button)
	}
	return nil
}
