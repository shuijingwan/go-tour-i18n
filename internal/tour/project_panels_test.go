package tour

import (
	"bytes"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/shuijingwan/go-tour-i18n/internal/tour/ui"
	"golang.org/x/net/html"
)

func checkProjectPanelsOmitLegacyCourseCount(t *testing.T) {
	rows := func(t *testing.T, status *html.Node) []string {
		t.Helper()
		if status == nil {
			t.Fatal("status panel missing")
		}
		var result []string
		for n := status.FirstChild; n != nil; n = n.NextSibling {
			if n.Type != html.ElementNode {
				continue
			}
			var out strings.Builder
			if err := html.Render(&out, n); err != nil {
				t.Fatal(err)
			}
			result = append(result, out.String())
		}
		return result
	}
	for _, locale := range []string{"zh-CN", "fr-FR", "ar"} {
		t.Run(locale, func(t *testing.T) {
			catalog, err := ui.Load(locale)
			if err != nil {
				t.Fatal(err)
			}
			label, err := catalog.Plain("site.course_pages")
			if err != nil {
				t.Fatal(err)
			}
			m, err := loadSiteMetadata(contentTour)
			if err != nil {
				t.Fatal(err)
			}
			m.Locale = locale
			for _, production := range []bool{false, true} {
				t.Run(strconv.FormatBool(production), func(t *testing.T) {
					var source fstest.MapFS
					if production {
						m.Development = false
						m.PublishedAt = "2026-12-11T12:00:00Z"
						b, err := json.Marshal(m)
						if err != nil {
							t.Fatal(err)
						}
						source = fstest.MapFS{"tour/site-metadata.json": {Data: b}}
					}
					legacy, err := renderHome(catalog, m)
					if err != nil {
						t.Fatal(err)
					}
					doc, err := html.Parse(bytes.NewReader(legacy))
					if err != nil {
						t.Fatal(err)
					}
					old := chromeByClass(doc, "site-status")
					before := rows(t, old)
					var start = -1
					i := 0
					for n := old.FirstChild; n != nil; n = n.NextSibling {
						if n.Type != html.ElementNode {
							continue
						}
						if n.Data == "dt" && n.FirstChild != nil && n.FirstChild.Data == label {
							if start != -1 {
								t.Fatal("duplicate legacy course label")
							}
							start = i
						}
						i++
					}
					if start < 0 || start+1 >= len(before) || before[start+1] != "<dd>"+strconv.Itoa(m.Pages)+"</dd>" {
						t.Fatal("legacy homepage course count must remain", before)
					}
					var status, support *html.Node
					if production {
						status, support, err = ProjectPanels(locale, source)
					} else {
						status, support, err = ProjectPanels(locale, nil)
					}
					if err != nil || support == nil {
						t.Fatal("Site v2 panels", err)
					}
					want := slices.Delete(slices.Clone(before), start, start+2)
					if got := rows(t, status); !slices.Equal(got, want) {
						t.Fatalf("status changed beyond the course-count pair: got %v want %v", got, want)
					}
				})
			}
		})
	}
}
