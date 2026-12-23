package tour

import (
	"bytes"
	"fmt"
	"io/fs"
	"strconv"

	"github.com/shuijingwan/go-tour-i18n/internal/tour/ui"
	"golang.org/x/net/html"
)

// ProjectPanels reuses the existing homepage's status and support views.
// The Site page owns its reviewed advertising explanation.
func ProjectPanels(locale string, content fs.FS) (status, support *html.Node, err error) {
	return projectPanels(locale, content, "")
}

// SourceProjectPanels renders development panels for the selected Site scope.
// Production panels continue to read the sealed release's own metadata.
func SourceProjectPanels(locale, commit string) (status, support *html.Node, err error) {
	return projectPanels(locale, nil, commit)
}

func projectPanels(locale string, content fs.FS, commit string) (status, support *html.Node, err error) {
	source := content
	if source == nil {
		source = contentTour
	}
	m, err := loadSiteMetadata(source)
	if err != nil {
		return nil, nil, err
	}
	if content == nil {
		if !m.Development {
			return nil, nil, fmt.Errorf("project preview requires development metadata")
		}
		m.Locale = locale
		if commit != "" {
			m.UpstreamCommitTime, err = UpstreamCommitTime(commit)
			if err != nil {
				return nil, nil, err
			}
			m.UpstreamCommit = commit
		}
	} else if m.Locale != locale || m.Development {
		return nil, nil, fmt.Errorf("project release metadata mismatch")
	}
	catalog, err := ui.Load(locale)
	if err != nil {
		return nil, nil, err
	}
	raw, err := renderHome(catalog, m)
	if err != nil {
		return nil, nil, err
	}
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, nil, err
	}
	status = chromeByClass(doc, "site-status")
	section := chromeByClass(doc, "site-support")
	if status == nil || section == nil {
		return nil, nil, fmt.Errorf("legacy project panels missing")
	}
	// Site v2 has its own coverage directory; the Tour-only count is
	// redundant here. Preserve the legacy homepage and metadata contract.
	courseLabel, err := catalog.Plain("site.course_pages")
	if err != nil {
		return nil, nil, err
	}
	var courseRow *html.Node
	for n := status.FirstChild; n != nil; n = n.NextSibling {
		if n.Data != "dt" || n.FirstChild == nil || n.FirstChild.Data != courseLabel {
			continue
		}
		if courseRow != nil || n.FirstChild.Type != html.TextNode || n.FirstChild.NextSibling != nil {
			return nil, nil, fmt.Errorf("ambiguous legacy course count label")
		}
		courseRow = n
	}
	if courseRow == nil {
		return nil, nil, fmt.Errorf("legacy course count row missing")
	}
	count := courseRow.NextSibling
	if count == nil || count.Type != html.ElementNode || count.Data != "dd" ||
		count.FirstChild == nil || count.FirstChild.Type != html.TextNode ||
		count.FirstChild.NextSibling != nil || count.FirstChild.Data != strconv.Itoa(m.Pages) {
		return nil, nil, fmt.Errorf("legacy course count value mismatch")
	}
	status.RemoveChild(count)
	status.RemoveChild(courseRow)
	status.Parent.RemoveChild(status)
	support = &html.Node{Type: html.ElementNode, Data: "div"}
	// Reuse the payment content after the heading and legacy advertising
	// paragraph. Identify the first support heading by its approved label.
	label, err := catalog.Plain("support.translation_title")
	if err != nil {
		return nil, nil, err
	}
	for n := section.FirstChild; n != nil; n = n.NextSibling {
		if n.Data != "h3" || n.FirstChild == nil || n.FirstChild.Data != label {
			continue
		}
		for n != nil {
			next := n.NextSibling
			section.RemoveChild(n)
			support.AppendChild(n)
			n = next
		}
		return status, support, nil
	}
	return nil, nil, fmt.Errorf("legacy support content missing")
}
