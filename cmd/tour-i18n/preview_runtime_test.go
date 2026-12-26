package main

import (
	"io"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	website "github.com/shuijingwan/go-tour-i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/tour"
	"golang.org/x/net/html"
)

func restoreTourRuntimeAfterTest(t *testing.T) {
	t.Helper()
	// Runtime initialization selects a process-wide content tree. Restore the
	// embedded source before the test's temporary projection disappears.
	t.Cleanup(func() {
		if _, err := tour.NewPrerenderSource(website.TourOnly(), "zh-CN"); err != nil {
			t.Errorf("restore embedded Tour test runtime: %v", err)
		}
	})
}

func TestFullLocalePreviewSiteComposition(t *testing.T) {
	root, catalog := publishTestCatalog(t)
	projection, err := i18n.BuildLocaleProjection(root, catalog, "zh-CN", filepath.Join(t.TempDir(), "projection"))
	if err != nil {
		t.Fatal(err)
	}
	restoreTourRuntimeAfterTest(t)
	h, err := newFullLocalePreviewHandler(root, projection.ContentDir, projection.Locale)
	if err != nil {
		t.Fatal(err)
	}
	for _, route := range []string{"/", "/translation/", "/learn/", "/doc/tutorial/getting-started", "/tour/", "/tour/basics/1"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
		body := w.Body.String()
		if w.Code != 200 || !strings.Contains(body, `lang="zh-CN"`) {
			t.Fatalf("%s status/lang", route)
		}
		isTour := strings.HasPrefix(route, "/tour/")
		if strings.Contains(body, `ng-app="tour"`) != isTour {
			t.Fatalf("%s wrong renderer", route)
		}
		if !isTour {
			mains := 0
			canonical := false
			z := html.NewTokenizer(strings.NewReader(body))
			for tok := z.Next(); tok != html.ErrorToken; tok = z.Next() {
				if tok != html.StartTagToken && tok != html.SelfClosingTagToken {
					continue
				}
				tag := z.Token()
				switch tag.Data {
				case "main":
					mains++
				case "link":
					var rel, href string
					for _, attr := range tag.Attr {
						if attr.Key == "rel" {
							rel = attr.Val
						}
						if attr.Key == "href" {
							href = attr.Val
						}
					}
					canonical = canonical || rel == "canonical" && href == "https://go-dev.shuijingwanwq.com"+route
				}
			}
			if err := z.Err(); err != io.EOF {
				t.Fatal(err)
			}
			if strings.Contains(body, "site-home") || mains != 1 || !canonical {
				t.Fatalf("%s wrong Site identity: main elements=%d, canonical link=%t", route, mains, canonical)
			}
		}
	}
	for _, route := range []string{"/missing", "/translation/missing", "/tour/missing", "/tour/basics/999", "/socket", "/socket/", "/tour/lesson/missing"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
		if w.Code != 404 || w.Header().Get("Location") != "" {
			t.Fatalf("%s should be true 404: %d", route, w.Code)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/tour/script.js", nil))
	for _, want := range []string{"window.transport = HTTPTransport();", `window.playgroundBaseURL = "";`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatalf("lost Tour transport: %s", want)
		}
	}
	for _, route := range []string{"/_/compile", "/_/fmt"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
		if w.Code != 405 {
			t.Fatalf("transport %s status=%d", route, w.Code)
		}
	}
}
