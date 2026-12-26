// Copyright 2026 The go-tour-i18n Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	website "github.com/shuijingwan/go-tour-i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/tour"
	"golang.org/x/net/html"
)

func TestProductionPrerenderChromeDefaults(t *testing.T) {
	if prerenderChromeWorkerLimit != 2 {
		t.Fatalf("prerender Chrome worker limit = %d, want 2", prerenderChromeWorkerLimit)
	}
	if prerenderChromeRouteTimeout != 60*time.Second {
		t.Fatalf("prerender Chrome route timeout = %s, want 60s", prerenderChromeRouteTimeout)
	}
	if prerenderChromeRouteAttempts != 3 {
		t.Fatalf("prerender Chrome route attempts = %d, want 3", prerenderChromeRouteAttempts)
	}
	if prerenderChromeRetryBackoff != time.Second {
		t.Fatalf("prerender Chrome retry backoff = %s, want 1s", prerenderChromeRetryBackoff)
	}
}

func TestPrerenderCourseRouteRetriesDeadlineThenIncompleteThenSucceeds(t *testing.T) {
	route := testPrerenderExampleRoute()
	attempts := 0
	var profiles []string
	var backoffs []time.Duration
	var logs bytes.Buffer
	err := prerenderRouteWithChromeAttempt(t.Context(), filepath.Join(t.TempDir(), "profiles"), t.TempDir(), route,
		func(_ context.Context, profile string) ([]byte, error) {
			attempts++
			profiles = append(profiles, profile)
			switch attempts {
			case 1:
				return nil, fmt.Errorf("Chrome %s: %w", route.Path, context.DeadlineExceeded)
			case 2:
				return testPrerenderCourseHTML(route), nil
			}
			return testPrerenderExampleHTML(route), nil
		},
		func(_ context.Context, delay time.Duration) error {
			backoffs = append(backoffs, delay)
			return nil
		}, &logs)
	if err != nil {
		t.Fatal(err)
	}
	if attempts != 3 || len(profiles) != 3 || profiles[0] == profiles[1] || profiles[1] == profiles[2] || profiles[0] == profiles[2] {
		t.Fatalf("attempts=%d profiles=%v, want three isolated attempts", attempts, profiles)
	}
	if len(backoffs) != 2 || backoffs[0] != time.Second || backoffs[1] != 2*time.Second {
		t.Fatalf("backoffs=%v, want [1s 2s]", backoffs)
	}
	for _, want := range []string{route.Path, "attempt=1/3", "context deadline exceeded", "next_attempt=2/3", "backoff=1s", "attempt=2/3", "incomplete render: missing ui-codemirror textarea", "next_attempt=3/3", "backoff=2s"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("retry log missing %q: %s", want, logs.String())
		}
	}
}

func TestPrerenderCourseRouteRetriesIncompleteEditorDOM(t *testing.T) {
	route := testPrerenderExampleRoute()
	attempts := 0
	waits := 0
	var logs bytes.Buffer
	err := prerenderRouteWithChromeAttempt(t.Context(), filepath.Join(t.TempDir(), "profiles"), t.TempDir(), route,
		func(context.Context, string) ([]byte, error) {
			attempts++
			if attempts == 1 {
				return testPrerenderCourseHTML(route), nil
			}
			return testPrerenderExampleHTML(route), nil
		},
		func(context.Context, time.Duration) error {
			waits++
			return nil
		}, &logs)
	if err != nil {
		t.Fatal(err)
	}
	if attempts != 2 || waits != 1 {
		t.Fatalf("incomplete editor attempts=%d waits=%d, want 2 and 1", attempts, waits)
	}
	if !strings.Contains(logs.String(), "reason=incomplete render: missing ui-codemirror textarea") {
		t.Fatalf("readiness retry log=%q", logs.String())
	}
}

func TestPrerenderCourseRouteStopsAfterThreeIncompleteRenders(t *testing.T) {
	route := testPrerenderExampleRoute()
	attempts := 0
	waits := 0
	err := prerenderRouteWithChromeAttempt(t.Context(), filepath.Join(t.TempDir(), "profiles"), t.TempDir(), route,
		func(context.Context, string) ([]byte, error) {
			attempts++
			return testPrerenderCourseHTML(route), nil
		},
		func(context.Context, time.Duration) error {
			waits++
			return nil
		}, io.Discard)
	if err == nil || !errors.Is(err, errPrerenderIncompleteRender) || !strings.Contains(err.Error(), "missing ui-codemirror textarea") {
		t.Fatalf("incomplete render exhaustion error=%v", err)
	}
	if attempts != 3 || waits != 2 {
		t.Fatalf("incomplete render attempts=%d waits=%d, want 3 and 2", attempts, waits)
	}
}

func TestPrerenderCourseRouteStopsAfterThreeDeadlineFailures(t *testing.T) {
	route := testPrerenderCourseRoute()
	attempts := 0
	var profiles []string
	var backoffs []time.Duration
	err := prerenderRouteWithChromeAttempt(t.Context(), filepath.Join(t.TempDir(), "profiles"), t.TempDir(), route,
		func(_ context.Context, profile string) ([]byte, error) {
			attempts++
			profiles = append(profiles, profile)
			return nil, fmt.Errorf("attempt %d: %w", attempts, context.DeadlineExceeded)
		},
		func(_ context.Context, delay time.Duration) error {
			backoffs = append(backoffs, delay)
			return nil
		}, io.Discard)
	if err == nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("deadline exhaustion error=%v", err)
	}
	if attempts != 3 {
		t.Fatalf("attempts=%d, want 3", attempts)
	}
	if len(backoffs) != 2 || backoffs[0] != time.Second || backoffs[1] != 2*time.Second {
		t.Fatalf("backoffs=%v, want [1s 2s]", backoffs)
	}
	seen := make(map[string]bool, len(profiles))
	for _, profile := range profiles {
		if seen[profile] {
			t.Fatalf("Chrome attempt profile was reused: %v", profiles)
		}
		seen[profile] = true
	}
}

func TestPrerenderCourseRouteDoesNotRetryDeterministicValidationFailures(t *testing.T) {
	for _, test := range []struct {
		name string
		html func(tour.CourseRoute) []byte
		want string
	}{
		{"canonical", func(route tour.CourseRoute) []byte {
			return bytes.Replace(testPrerenderCourseHTML(route), []byte(route.Canonical), []byte("https://invalid.example/tour/test/1"), 1)
		}, "canonical="},
		{"content", func(route tour.CourseRoute) []byte {
			return bytes.Replace(testPrerenderCourseHTML(route), []byte("Rendered course body."), nil, 1)
		}, "missing current course title and body"},
	} {
		t.Run(test.name, func(t *testing.T) {
			route := testPrerenderCourseRoute()
			attempts := 0
			waits := 0
			err := prerenderRouteWithChromeAttempt(t.Context(), filepath.Join(t.TempDir(), "profiles"), t.TempDir(), route,
				func(context.Context, string) ([]byte, error) {
					attempts++
					return test.html(route), nil
				},
				func(context.Context, time.Duration) error {
					waits++
					return nil
				}, io.Discard)
			if err == nil || !strings.Contains(err.Error(), "validate "+route.Path) || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("validation error=%v", err)
			}
			if attempts != 1 || waits != 0 {
				t.Fatalf("validation failure attempts=%d waits=%d, want 1 and 0", attempts, waits)
			}
		})
	}
}

func TestPrerenderCourseRouteDoesNotRetryParentCancellation(t *testing.T) {
	route := testPrerenderCourseRoute()
	parent, cancel := context.WithCancel(context.Background())
	attempts := 0
	waits := 0
	err := prerenderRouteWithChromeAttempt(parent, filepath.Join(t.TempDir(), "profiles"), t.TempDir(), route,
		func(context.Context, string) ([]byte, error) {
			attempts++
			cancel()
			return nil, fmt.Errorf("Chrome %s: %w", route.Path, context.DeadlineExceeded)
		},
		func(context.Context, time.Duration) error {
			waits++
			return nil
		}, io.Discard)
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("parent cancellation error=%v", err)
	}
	if attempts != 1 || waits != 0 {
		t.Fatalf("parent cancellation attempts=%d waits=%d, want 1 and 0", attempts, waits)
	}
}

func TestPrerenderListRetriesIncompleteRouteThenSucceeds(t *testing.T) {
	route := testPrerenderListRoute()
	attempts := 0
	var profiles []string
	var backoffs []time.Duration
	err := prerenderListWithChromeAttempt(t.Context(), filepath.Join(t.TempDir(), "profiles"), t.TempDir(), route,
		func(_ context.Context, profile string) ([]byte, error) {
			attempts++
			profiles = append(profiles, profile)
			if attempts == 1 {
				return bytes.Replace(testPrerenderListHTML(route), []byte(route.Path), []byte("/tour/not-list"), 1), nil
			}
			return testPrerenderListHTML(route), nil
		},
		func(_ context.Context, delay time.Duration) error {
			backoffs = append(backoffs, delay)
			return nil
		}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if attempts != 2 || len(profiles) != 2 || profiles[0] == profiles[1] {
		t.Fatalf("attempts=%d profiles=%v, want two isolated list attempts", attempts, profiles)
	}
	if len(backoffs) != 1 || backoffs[0] != time.Second {
		t.Fatalf("backoffs=%v, want [1s]", backoffs)
	}
}

func testPrerenderCourseRoute() tour.CourseRoute {
	return tour.CourseRoute{
		Path:        "/tour/test/1",
		PageTitle:   "Test page",
		Canonical:   "https://go-dev.shuijingwanwq.com/tour/test/1",
		Description: "Test description",
	}
}

func testPrerenderExampleRoute() tour.CourseRoute {
	route := testPrerenderCourseRoute()
	route.Files = []string{"package main\n\nfunc main() {}\n"}
	return route
}

func testPrerenderCourseHTML(route tour.CourseRoute) []byte {
	return []byte(fmt.Sprintf(`<!doctype html><html data-tour-rendered-route=%q><head><script id="tour-runtime-head"></script><title>%s - Go Tour</title><link rel="canonical" href=%q><meta name="description" content=%q></head><body><div id="editor-container"></div><div class="slide-content"><h2>%s</h2><p>Rendered course body.</p></div></body></html>`,
		route.Path, route.PageTitle, route.Canonical, route.Description, route.PageTitle))
}

func testPrerenderExampleHTML(route tour.CourseRoute) []byte {
	return bytes.Replace(testPrerenderCourseHTML(route), []byte(`<div id="editor-container"></div>`),
		[]byte(`<div id="editor-container"><textarea ui-codemirror>runtime source</textarea></div>`), 1)
}

func testPrerenderListRoute() tour.ListRoute {
	return tour.ListRoute{
		Path:        "/tour/list",
		PageTitle:   "Course list",
		Canonical:   "https://go-dev.shuijingwanwq.com/tour/list",
		Description: "Course list description",
		Heading:     "Course list heading",
	}
}

func testPrerenderListHTML(route tour.ListRoute) []byte {
	return []byte(fmt.Sprintf(`<!doctype html><html data-tour-rendered-route=%q><head><script id="tour-runtime-head"></script><title>%s</title><link rel="canonical" href=%q><meta name="description" content=%q></head><body><h1>%s</h1></body></html>`,
		route.Path, route.PageTitle, route.Canonical, route.Description, route.Heading))
}

func TestSanitizePrerenderedHTMLRemovesThirdPartyRuntimeDOM(t *testing.T) {
	input := []byte(`<!doctype html><html><head><script id="tour-runtime-head"></script></head><body>
<iframe src="https://ads.invalid"></iframe>
<ins class="banner adsbygoogle filled"></ins>
<div data-google-query-id="runtime">remove me</div>
<div class="CodeMirror"><span>runtime editor</span></div>
<li class="toc-page ng-scope" style="overflow: hidden; height: 0px;">TOC</li>
<textarea ui-codemirror style="display: none;">package main</textarea>
<div class="go-dev-course-ad go-dev-course-ad--max-468" data-go-dev-course-ad data-go-dev-course-ad-group="B" course-ad role="complementary" aria-label="Advertisement"><span>runtime ad child</span></div>
<main>keep me</main></body></html>`)
	got, err := sanitizePrerenderedHTML(input)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{
		"<iframe",
		"adsbygoogle",
		"data-google-query-id",
		"runtime ad child",
		`role="complementary"`,
		`aria-label="Advertisement"`,
		`data-go-dev-course-ad-group`,
		`go-dev-course-ad--max-468`,
		`class="CodeMirror`,
		`style="overflow: hidden; height: 0px;"`,
		`style="display: none;"`,
	} {
		if bytes.Contains(bytes.ToLower(got), []byte(strings.ToLower(forbidden))) {
			t.Errorf("sanitized HTML contains %q: %s", forbidden, got)
		}
	}
	for _, want := range []string{
		prerenderRuntimeHeadMarker,
		"data-go-dev-course-ad",
		"keep me",
		"toc-page",
		"ui-codemirror",
		"package main",
	} {
		if !bytes.Contains(got, []byte(want)) {
			t.Errorf("sanitized HTML lost %q: %s", want, got)
		}
	}
	document, err := html.Parse(bytes.NewReader(got))
	if err != nil {
		t.Fatal(err)
	}
	mounts := findElementsWithAttr(document, "data-go-dev-course-ad")
	if len(mounts) != 1 {
		t.Fatalf("sanitized HTML contains %d course ad mounts, want 1: %s", len(mounts), got)
	}
	mount := mounts[0]
	if mount.FirstChild != nil {
		t.Errorf("course ad mount still has runtime children: %s", got)
	}
	if len(mount.Attr) != 3 || attrValue(mount, "class") != "go-dev-course-ad" || !hasAttr(mount, "course-ad", "") {
		t.Errorf("course ad mount attributes=%v, want only static template attributes", mount.Attr)
	}
}

func TestPrerenderOutputPath(t *testing.T) {
	got, err := prerenderOutputPath("/bundle/_content", "/tour/basics/1")
	if err != nil {
		t.Fatal(err)
	}
	if got != "/bundle/_content/tour/prerender/basics/1.html" {
		t.Fatalf("output path=%q", got)
	}
	for _, route := range []string{"/tour/list", "/tour/a/b/c", "/tour/../x"} {
		if _, err := prerenderOutputPath("/bundle/_content", route); err == nil {
			t.Errorf("accepted invalid route %q", route)
		}
	}
}

func TestSetPrerenderedEditorSourceUsesOnlyDefaultFile(t *testing.T) {
	route := tour.CourseRoute{
		Path: "/tour/test/1",
		Files: []string{
			"package main\n\nfunc main() { println(\"</textarea> & complete\") }\n",
			"package second\n",
		},
	}
	input := []byte(`<!doctype html><html><body><div id="editor-container"><textarea ui-codemirror>stale</textarea></div></body></html>`)
	got, err := setPrerenderedEditorSource(input, route)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(got, []byte("data-tour-prerender-source")) || bytes.Contains(got, []byte(route.Files[1])) {
		t.Fatalf("output contains a duplicate source carrier: %s", got)
	}
	document, err := html.Parse(bytes.NewReader(got))
	if err != nil {
		t.Fatal(err)
	}
	textarea := findElement(document, "textarea", "ui-codemirror", "")
	if textarea == nil || nodeText(textarea) != route.Files[0] {
		t.Fatalf("textarea source round trip failed: %s", got)
	}
}

func TestSetPrerenderedEditorSourceRemovesTextareaForPagesWithoutExamples(t *testing.T) {
	input := []byte(`<!doctype html><html><body><div id="editor-container"><textarea ui-codemirror>stale</textarea></div></body></html>`)
	got, err := setPrerenderedEditorSource(input, tour.CourseRoute{Path: "/tour/test/1"})
	if err != nil {
		t.Fatal(err)
	}
	document, err := html.Parse(bytes.NewReader(got))
	if err != nil {
		t.Fatal(err)
	}
	if findElement(document, "textarea", "ui-codemirror", "") != nil {
		t.Fatalf("no-example page retained a textarea source: %s", got)
	}
}

func TestPrerenderRepresentativeCoursePagesInBrowser(t *testing.T) {
	chrome := browserTestChrome(t)

	for _, locale := range []string{"zh-CN", "ja-JP"} {
		t.Run(locale, func(t *testing.T) {
			source := formalPrerenderSource(t, locale)
			server := newIPv4TestServer(t, source.Handler)
			outputRoot := t.TempDir()
			var pages [][]byte
			for _, routePath := range []string{"/tour/welcome/1", "/tour/methods/6", "/tour/methods/21", "/tour/concurrency/11"} {
				route, ok := courseRoute(source.Routes, routePath)
				if !ok {
					t.Fatalf("route %s not found", routePath)
				}
				profile := filepath.Join(t.TempDir(), "chrome-profile")
				if err := prerenderRouteWithChrome(t.Context(), chrome, server.URL, profile, outputRoot, route); err != nil {
					t.Fatal(err)
				}
				path, err := prerenderOutputPath(outputRoot, route.Path)
				if err != nil {
					t.Fatal(err)
				}
				page, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				pages = append(pages, page)
				for _, want := range []string{route.PageTitle, route.Canonical, `name="description"`, `id="editor-container"`} {
					if !bytes.Contains(page, []byte(want)) {
						t.Errorf("%s output missing %q", route.Path, want)
					}
				}
				if bytes.Contains(page, []byte(`class="CodeMirror`)) {
					t.Errorf("%s contains CodeMirror runtime DOM", route.Path)
				}
				if len(route.Files) > 0 && !bytes.Contains(page, []byte("ui-codemirror")) {
					t.Errorf("%s does not contain ui-codemirror textarea", route.Path)
				}
				document, err := html.Parse(bytes.NewReader(page))
				if err != nil {
					t.Fatal(err)
				}
				if got := attrValue(findElement(document, "meta", "name", "description"), "content"); got != route.Description {
					t.Errorf("%s description=%q, want formal metadata %q", route.Path, got, route.Description)
				}
				textarea := findElement(document, "textarea", "ui-codemirror", "")
				if len(route.Files) == 0 {
					if textarea != nil {
						t.Errorf("%s no-example page contains editor textarea", route.Path)
					}
				} else if textarea == nil || nodeText(textarea) != route.Files[0] {
					t.Errorf("%s textarea does not contain default source", route.Path)
				}
				if findElementsWithAttr(document, "data-tour-prerender-source") != nil {
					t.Errorf("%s contains deprecated hidden source", route.Path)
				}
			}
			if bytes.Equal(pages[0], pages[1]) {
				t.Fatal("two course URLs produced identical initial HTML")
			}
		})
	}
}

func TestPrerenderListInBrowser(t *testing.T) {
	chrome := browserTestChrome(t)
	for _, locale := range []string{"zh-CN", "ja-JP", "tr-TR"} {
		t.Run(locale, func(t *testing.T) {
			source := formalPrerenderSource(t, locale)
			server := newIPv4TestServer(t, source.Handler)
			outputRoot := t.TempDir()
			if err := prerenderListWithChrome(t.Context(), chrome, server.URL, filepath.Join(t.TempDir(), "chrome-profile"), outputRoot, source.List); err != nil {
				t.Fatal(err)
			}
			page, err := os.ReadFile(filepath.Join(outputRoot, "tour", "prerender", "list.html"))
			if err != nil {
				t.Fatal(err)
			}
			if err := validateRenderedListPage(page, source.List); err != nil {
				t.Fatal(err)
			}
			if bytes.Count(page, []byte(`class="wrapper list-wrapper`)) != 1 {
				t.Fatalf("list wrapper count is not one")
			}
			if locale == "tr-TR" {
				const (
					lessonTitle       = "Diğer türler: struct'lar, dilimler ve eşlemeler"
					lessonDescription = "Mevcut türleri temel alarak yeni türler tanımlamayı öğrenin. Bu ders struct'ları, dizileri, dilimleri ve eşlemeleri ele alır."
				)
				route, ok := courseRoute(source.List.Lessons, "/tour/moretypes/1")
				if !ok || route.LessonTitle != lessonTitle || route.LessonDescription != lessonDescription {
					t.Fatalf("unexpected Turkish list route: %+v", route)
				}
				document, err := html.Parse(bytes.NewReader(page))
				if err != nil {
					t.Fatal(err)
				}
				if findElement(document, "a", "href", route.Path) == nil || !strings.Contains(nodeText(document), route.LessonTitle) || !strings.Contains(nodeText(document), route.LessonDescription) {
					t.Fatal("Turkish lesson href, decoded title, or decoded description is missing")
				}
				if bytes.Contains(page, []byte(route.LessonTitle)) || bytes.Contains(page, []byte(route.LessonDescription)) || !bytes.Contains(page, []byte("struct&#39;lar")) {
					t.Fatal("Turkish apostrophe serialization did not exercise the production validator boundary")
				}
			}
		})
	}
}

func TestPrerenderedCourseHTMLIsByteDeterministicInBrowser(t *testing.T) {
	chrome := browserTestChrome(t)
	source := formalPrerenderSource(t, "zh-CN")
	const routePath = "/tour/basics/1"
	route, ok := courseRoute(source.Routes, routePath)
	if !ok || len(route.Files) == 0 {
		t.Fatalf("route %s is not an example", routePath)
	}
	server := newIPv4TestServer(t, source.Handler)

	pages := make([][]byte, 2)
	for i := range pages {
		outputRoot := t.TempDir()
		profile := filepath.Join(t.TempDir(), "chrome-profile")
		if err := prerenderRouteWithChrome(t.Context(), chrome, server.URL, profile, outputRoot, route); err != nil {
			t.Fatal(err)
		}
		outputPath, err := prerenderOutputPath(outputRoot, route.Path)
		if err != nil {
			t.Fatal(err)
		}
		pages[i], err = os.ReadFile(outputPath)
		if err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(pages[0], pages[1]) {
		t.Fatal("independent prerender runs produced different HTML")
	}

	document, err := html.Parse(bytes.NewReader(pages[0]))
	if err != nil {
		t.Fatal(err)
	}
	if findElementByClass(document, "CodeMirror") != nil {
		t.Fatal("deterministic prerender contains CodeMirror runtime DOM")
	}
	textarea := findElement(document, "textarea", "ui-codemirror", "")
	if textarea == nil || nodeText(textarea) != route.Files[0] {
		t.Fatal("deterministic prerender textarea does not contain default source")
	}
	if findElementsWithAttr(document, "data-tour-prerender-source") != nil {
		t.Fatal("deterministic prerender contains deprecated hidden source")
	}
}

func TestPrerenderDescriptionEqualsFormalMetadataInBrowser(t *testing.T) {
	chrome := browserTestChrome(t)
	source := formalPrerenderSource(t, "zh-CN")
	const routePath = "/tour/methods/6"
	route, ok := courseRoute(source.Routes, routePath)
	if !ok {
		t.Fatalf("route %s not found", routePath)
	}
	server := newIPv4TestServer(t, source.Handler)
	outputRoot := t.TempDir()
	profile := filepath.Join(t.TempDir(), "chrome-profile")
	if err := prerenderRouteWithChrome(t.Context(), chrome, server.URL, profile, outputRoot, route); err != nil {
		t.Fatal(err)
	}
	outputPath, err := prerenderOutputPath(outputRoot, route.Path)
	if err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	document, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	description := attrValue(findElement(document, "meta", "name", "description"), "content")
	if description != route.Description {
		t.Fatalf("description=%q, want formal metadata %q", description, route.Description)
	}
}

func TestPrerenderedEditorRemainsVisibleUntilLessonHydrationInBrowser(t *testing.T) {
	for _, locale := range []string{"zh-CN", "ja-JP"} {
		t.Run(locale, func(t *testing.T) {
			testPrerenderedEditorRemainsVisibleUntilLessonHydrationInBrowser(t, locale)
		})
	}
}

func testPrerenderedEditorRemainsVisibleUntilLessonHydrationInBrowser(t *testing.T, locale string) {
	t.Helper()
	chrome := browserTestChrome(t)
	source := formalPrerenderSource(t, locale)
	const initialPath = "/tour/basics/1"
	route, ok := courseRoute(source.Routes, initialPath)
	if !ok || len(route.Files) == 0 {
		t.Fatalf("route %s is not an example", initialPath)
	}

	prerenderServer := newIPv4TestServer(t, source.Handler)
	outputRoot := t.TempDir()
	if err := prerenderRouteWithChrome(t.Context(), chrome, prerenderServer.URL, filepath.Join(t.TempDir(), "chrome-profile"), outputRoot, route); err != nil {
		t.Fatal(err)
	}
	outputPath, err := prerenderOutputPath(outputRoot, route.Path)
	if err != nil {
		t.Fatal(err)
	}
	prerendered, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}

	lessonRelease := make(chan struct{})
	var releaseOnce sync.Once
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case initialPath:
			script := `<script>
(function() {
  var source = ` + fmt.Sprintf("%q", route.Files[0]) + `;
  var initialLayout;
  function box(selector) {
    var rect = document.querySelector(selector).getBoundingClientRect();
    return { top: rect.top, bottom: rect.bottom, height: rect.height, width: rect.width };
  }
  function layoutIsStable(before, after) {
    var tolerance = 2;
    return Math.abs(before.editor.top - after.editor.top) <= tolerance &&
      Math.abs(before.editor.bottom - after.editor.bottom) <= tolerance &&
      Math.abs(before.footer.top - after.footer.top) <= tolerance &&
      Math.abs(before.footer.height - after.footer.height) <= tolerance;
  }
  function releaseWhenStaticSourceIsVisible() {
    var textarea = document.querySelector('textarea[ui-codemirror]');
    var style = textarea && window.getComputedStyle(textarea);
    var rect = textarea && textarea.getBoundingClientRect();
    if (!textarea || textarea.value !== source || textarea.textContent !== source ||
        !style || style.display === 'none' || style.visibility === 'hidden' ||
        !rect || rect.width <= 0 || rect.height <= 0 ||
        document.querySelector('.CodeMirror') || document.querySelectorAll('textarea[ui-codemirror]').length !== 1) {
      setTimeout(releaseWhenStaticSourceIsVisible, 20); return;
    }
    initialLayout = { editor: box('#editor-container'), footer: box('.site-footer') };
    if (initialLayout.editor.bottom > initialLayout.footer.top + 2) {
      document.documentElement.setAttribute('data-tour-editor-layout', 'FAIL: footer overlaps course'); return;
    }
    document.documentElement.setAttribute('data-tour-static-editor', 'PASS');
    fetch('/__release-lesson').then(function() { waitForHydration(); });
  }
  function waitForHydration() {
    var editor = document.querySelector('.CodeMirror');
    if (!editor || !editor.CodeMirror || editor.CodeMirror.getValue() !== source) {
      setTimeout(waitForHydration, 20); return;
    }
    var finalLayout = { editor: box('#editor-container'), footer: box('.site-footer') };
    if (!layoutIsStable(initialLayout, finalLayout) || finalLayout.editor.bottom > finalLayout.footer.top + 2) {
      document.documentElement.setAttribute('data-tour-editor-layout', 'FAIL: hydration moved course or footer'); return;
    }
    document.documentElement.setAttribute('data-tour-editor-layout', 'PASS');
    document.documentElement.setAttribute('data-tour-editor-hydration', 'PASS');
  }
  releaseWhenStaticSourceIsVisible();
}());
</script>`
			_, _ = w.Write(bytes.Replace(prerendered, []byte("</body>"), []byte(script+"</body>"), 1))
		case "/__release-lesson":
			releaseOnce.Do(func() { close(lessonRelease) })
			w.WriteHeader(http.StatusNoContent)
		case "/tour/lesson/":
			<-lessonRelease
			source.Handler.ServeHTTP(w, r)
		default:
			source.Handler.ServeHTTP(w, r)
		}
	})
	server := newIPv4TestServer(t, handler)
	output := browserDumpDOM(t, chrome, server.URL+initialPath, 7000)
	for _, want := range []string{
		`data-tour-static-editor="PASS"`,
		`data-tour-editor-layout="PASS"`,
		`data-tour-editor-hydration="PASS"`,
	} {
		if !bytes.Contains(output, []byte(want)) {
			t.Fatalf("delayed lesson hydration missing %s: %s", want, browserOutputSummary(output))
		}
	}
}

func TestSPACourseNavigationUpdatesMetadataInBrowser(t *testing.T) {
	chrome := browserTestChrome(t)
	source := formalPrerenderSource(t, "zh-CN")
	const initialPath = "/tour/basics/2"
	const nextPath = "/tour/basics/3"
	initialRoute, _ := courseRoute(source.Routes, initialPath)
	nextRoute, _ := courseRoute(source.Routes, nextPath)
	instrumented := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != initialPath {
			source.Handler.ServeHTTP(w, r)
			return
		}
		recorder := httptest.NewRecorder()
		source.Handler.ServeHTTP(recorder, r)
		for key, values := range recorder.Header() {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}
		w.WriteHeader(recorder.Code)
		script := fmt.Sprintf(`<script>
(function waitForInitialPage() {
  if (document.documentElement.getAttribute('data-tour-rendered-route') !== %q || !document.querySelector('.next-page')) {
    setTimeout(waitForInitialPage, 20); return;
  }
  var oldTitle = document.title;
  var oldDescription = document.querySelector('meta[name="description"]').content;
  document.querySelector('.next-page').click();
  (function waitForNextPage() {
    var canonical = document.querySelector('link[rel="canonical"]').href;
    var description = document.querySelector('meta[name="description"]').content;
    if (location.pathname === %q &&
        document.documentElement.getAttribute('data-tour-rendered-route') === %q &&
        canonical === 'https://go-dev.shuijingwanwq.com' + %q &&
        oldDescription === %q && description === %q && document.title !== oldTitle) {
      document.documentElement.setAttribute('data-tour-seo-navigation', 'PASS'); return;
    }
    setTimeout(waitForNextPage, 20);
  }());
}());
</script>`, initialPath, nextPath, nextPath, nextPath, initialRoute.Description, nextRoute.Description)
		body := bytes.Replace(recorder.Body.Bytes(), []byte("</body>"), []byte(script+"</body>"), 1)
		_, _ = w.Write(body)
	})
	server := newIPv4TestServer(t, instrumented)
	output := browserDumpDOM(t, chrome, server.URL+initialPath, 7000)
	if !bytes.Contains(output, []byte(`data-tour-seo-navigation="PASS"`)) {
		t.Fatalf("SPA navigation did not update route metadata: %s", output)
	}
}

func TestSourceDevelopmentCourseNavigationInBrowser(t *testing.T) {
	chrome := browserTestChrome(t)
	source, err := tour.NewPrerenderSource(website.TourOnly(), "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	const initialPath = "/tour/basics/2"
	const nextPath = "/tour/basics/3"
	instrumented := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != initialPath {
			source.Handler.ServeHTTP(w, r)
			return
		}
		recorder := httptest.NewRecorder()
		source.Handler.ServeHTTP(recorder, r)
		for key, values := range recorder.Header() {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}
		w.WriteHeader(recorder.Code)
		script := fmt.Sprintf(`<script>
window.addEventListener('error', function() {
  document.documentElement.setAttribute('data-tour-source-navigation', 'JS-ERROR');
});
(function waitForInitialPage() {
  if (document.documentElement.getAttribute('data-tour-rendered-route') !== %q || !document.querySelector('.next-page')) {
    setTimeout(waitForInitialPage, 20); return;
  }
  document.querySelector('.next-page').click();
  (function waitForNextPage() {
    if (document.documentElement.getAttribute('data-tour-rendered-route') !== %q || !document.querySelector('.prev-page')) {
      setTimeout(waitForNextPage, 20); return;
    }
    document.querySelector('.prev-page').click();
    (function waitForPreviousPage() {
      if (document.documentElement.getAttribute('data-tour-rendered-route') === %q) {
        document.documentElement.setAttribute('data-tour-source-navigation', 'PASS'); return;
      }
      setTimeout(waitForPreviousPage, 20);
    }());
  }());
}());
</script>`, initialPath, nextPath, initialPath)
		body := bytes.Replace(recorder.Body.Bytes(), []byte("</body>"), []byte(script+"</body>"), 1)
		_, _ = w.Write(body)
	})
	server := newIPv4TestServer(t, instrumented)
	output := browserDumpDOM(t, chrome, server.URL+initialPath, 7000)
	if !bytes.Contains(output, []byte(`data-tour-source-navigation="PASS"`)) {
		t.Fatalf("source development SPA navigation failed: %s", output)
	}
}

func formalPrerenderSource(t *testing.T, locale string) *tour.PrerenderSource {
	t.Helper()
	root, catalog := publishTestCatalog(t)
	projection, err := i18n.BuildLocaleProjection(root, catalog, locale, filepath.Join(t.TempDir(), "projection"))
	if err != nil {
		t.Fatal(err)
	}
	restoreTourRuntimeAfterTest(t)
	source, err := tour.NewPrerenderSource(os.DirFS(projection.ContentDir), locale)
	if err != nil {
		t.Fatal(err)
	}
	return source
}

func TestPublishedBundlePrerenderEndToEndInBrowser(t *testing.T) {
	chrome := browserTestChrome(t)
	root, catalog := publishTestCatalog(t)
	bundle := filepath.Join(t.TempDir(), "production-bundle")
	restoreTourRuntimeAfterTest(t)
	if err := publishBundle(root, catalog, publishOptions{
		Locale:      "zh-CN",
		Output:      bundle,
		PublishedAt: testPublishedAt,
	}); err != nil {
		t.Fatalf("publish production bundle: %v", err)
	}

	playgroundProxyURL, rootCertificate := newFakePlaygroundProxy(t)
	binaryURL, stopBinary, binaryLogs := startPublishedTourBinary(t, bundle, playgroundProxyURL, rootCertificate)
	t.Cleanup(stopBinary)

	const initialPath = "/tour/basics/1"
	const nextPath = "/tour/basics/2"
	initialResponse, err := http.Get(binaryURL + initialPath)
	if err != nil {
		t.Fatal(err)
	}
	initialHTML, readErr := io.ReadAll(initialResponse.Body)
	closeErr := initialResponse.Body.Close()
	if readErr != nil || closeErr != nil {
		t.Fatalf("read initial production HTML: read=%v close=%v", readErr, closeErr)
	}
	if initialResponse.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status=%d body=%s", initialPath, initialResponse.StatusCode, initialHTML)
	}
	for _, want := range []string{
		`data-tour-rendered-route="` + initialPath + `"`,
		`href="https://go-dev.shuijingwanwq.com` + initialPath + `"`,
		"每个 Go 程序都是由包组成的",
	} {
		if !bytes.Contains(initialHTML, []byte(want)) {
			t.Errorf("initial production HTML missing %q", want)
		}
	}

	productionTarget, err := url.Parse(binaryURL)
	if err != nil {
		t.Fatal(err)
	}
	var browserOrigin string
	reverseProxy := httputil.NewSingleHostReverseProxy(productionTarget)
	reverseProxy.ModifyResponse = func(response *http.Response) error {
		if response.Request.URL.Path != "/tour/script.js" {
			return nil
		}
		body, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil {
			return err
		}
		body = bytes.ReplaceAll(body,
			[]byte(`window.playgroundBaseURL = "https://play.go-dev.shuijingwanwq.com:8443";`),
			[]byte(`window.playgroundBaseURL = "`+browserOrigin+`/_";`),
		)
		response.Body = io.NopCloser(bytes.NewReader(body))
		response.ContentLength = int64(len(body))
		response.Header.Del("Content-Length")
		return nil
	}
	browserHandler := http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.URL.Path != initialPath {
			reverseProxy.ServeHTTP(w, request)
			return
		}
		recorder := httptest.NewRecorder()
		reverseProxy.ServeHTTP(recorder, request)
		for key, values := range recorder.Header() {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}
		w.WriteHeader(recorder.Code)
		script := `<script>
(function waitForBootstrap() {
  if (!window.angular || !angular.element(document.documentElement).injector() ||
      document.documentElement.getAttribute('data-tour-rendered-route') !== '` + initialPath + `' ||
      document.querySelectorAll('#editor-container').length !== 1 || !document.querySelector('.next-page')) {
    setTimeout(waitForBootstrap, 20); return;
  }
  var oldTitle = document.title;
  var oldDescription = document.querySelector('meta[name="description"]').content;
  document.querySelector('.next-page').click();
  (function waitForNextPage() {
    var canonical = document.querySelector('link[rel="canonical"]').href;
    var description = document.querySelector('meta[name="description"]').content;
    if (location.pathname !== '` + nextPath + `' ||
        document.documentElement.getAttribute('data-tour-rendered-route') !== '` + nextPath + `' ||
        canonical !== 'https://go-dev.shuijingwanwq.com` + nextPath + `' ||
        document.title === oldTitle || !description || description === oldDescription ||
        document.querySelectorAll('#editor-container').length !== 1) {
      setTimeout(waitForNextPage, 20); return;
    }
    document.querySelector('#run').click();
    (function waitForRunOutput() {
      var output = document.querySelector('.output.active pre');
      if (output && output.textContent.indexOf('Now you have 2.6457513110645907 problems.') !== -1) {
        document.documentElement.setAttribute('data-tour-bundle-e2e', 'PASS'); return;
      }
      setTimeout(waitForRunOutput, 20);
    }());
  }());
}());
</script>`
		body := bytes.Replace(recorder.Body.Bytes(), []byte("</body>"), []byte(script+"</body>"), 1)
		_, _ = w.Write(body)
	})
	browserServer := newIPv4TestServer(t, browserHandler)
	browserOrigin = browserServer.URL
	output := browserDumpDOM(t, chrome, browserServer.URL+initialPath, 12000)
	if !bytes.Contains(output, []byte(`data-tour-bundle-e2e="PASS"`)) {
		stopBinary()
		t.Fatalf("published bundle browser E2E failed; binary logs:\n%s\noutput=%s", binaryLogs(), browserOutputSummary(output))
	}
}

func courseRoute(routes []tour.CourseRoute, path string) (tour.CourseRoute, bool) {
	for _, route := range routes {
		if route.Path == path {
			return route, true
		}
	}
	return tour.CourseRoute{}, false
}

func newIPv4TestServer(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(handler)
	server.Listener = listener
	server.Start()
	t.Cleanup(server.Close)
	return server
}

func browserTestChrome(t *testing.T) string {
	t.Helper()
	if os.Getenv("GO_TOUR_RUN_BROWSER_TESTS") != "1" {
		t.Skip("set GO_TOUR_RUN_BROWSER_TESTS=1 to run the Chrome integration test")
	}
	chrome, err := exec.LookPath("google-chrome")
	if err != nil {
		t.Skip("google-chrome is not installed")
	}
	return chrome
}

func browserDumpDOM(t *testing.T, chrome, target string, virtualTimeBudget int) []byte {
	t.Helper()
	command := exec.Command(chrome,
		"--headless=new",
		"--no-sandbox",
		"--disable-gpu",
		"--disable-dev-shm-usage",
		"--disable-breakpad",
		"--disable-crash-reporter",
		"--disable-background-networking",
		"--disable-default-apps",
		"--disable-extensions",
		"--no-first-run",
		"--noerrdialogs",
		"--user-data-dir="+filepath.Join(t.TempDir(), "chrome-profile"),
		"--host-resolver-rules=MAP assets-go-dev.shuijingwanwq.com ~NOTFOUND, MAP fonts.googleapis.com ~NOTFOUND, MAP pagead2.googlesyndication.com ~NOTFOUND",
		"--run-all-compositor-stages-before-draw",
		fmt.Sprintf("--virtual-time-budget=%d", virtualTimeBudget),
		"--dump-dom",
		target,
	)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		t.Fatalf("Chrome %s: %v: %s", target, err, strings.TrimSpace(stderr.String()))
	}
	return output
}

func newFakePlaygroundProxy(t *testing.T) (string, string) {
	t.Helper()
	rootKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	rootTemplate := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "go-tour browser test root"},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	rootDER, err := x509.CreateCertificate(rand.Reader, rootTemplate, rootTemplate, &rootKey.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	leafKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	leafTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: "go.dev"},
		DNSNames:     []string{"go.dev"},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leafTemplate, rootTemplate, &leafKey.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	certificate, err := tls.X509KeyPair(
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER}),
		pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(leafKey)}),
	)
	if err != nil {
		t.Fatal(err)
	}
	playground := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != "/_/compile" {
			http.NotFound(w, request)
			return
		}
		if err := request.ParseForm(); err != nil || !strings.Contains(request.Form.Get("body"), "math.Sqrt(7)") {
			http.Error(w, "unexpected program", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"Events":[{"Message":"Now you have 2.6457513110645907 problems.\n","Kind":"stdout","Delay":0}]}`)
	}))
	playground.Listener.Close()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	playground.Listener = listener
	playground.TLS = &tls.Config{Certificates: []tls.Certificate{certificate}, MinVersion: tls.VersionTLS12}
	playground.StartTLS()
	t.Cleanup(playground.Close)

	connectProxy := newIPv4TestServer(t, http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodConnect {
			http.Error(w, "CONNECT required", http.StatusMethodNotAllowed)
			return
		}
		upstream, err := net.Dial("tcp4", playground.Listener.Addr().String())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		hijacker, ok := w.(http.Hijacker)
		if !ok {
			upstream.Close()
			http.Error(w, "hijacking unsupported", http.StatusInternalServerError)
			return
		}
		client, buffered, err := hijacker.Hijack()
		if err != nil {
			upstream.Close()
			return
		}
		defer client.Close()
		defer upstream.Close()
		_, _ = buffered.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n")
		if err := buffered.Flush(); err != nil {
			return
		}
		done := make(chan struct{})
		go func() {
			_, _ = io.Copy(upstream, client)
			_ = upstream.(*net.TCPConn).CloseWrite()
			close(done)
		}()
		_, _ = io.Copy(client, upstream)
		<-done
	}))
	rootPath := filepath.Join(t.TempDir(), "browser-test-root.pem")
	if err := os.WriteFile(rootPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: rootDER}), 0600); err != nil {
		t.Fatal(err)
	}
	return connectProxy.URL, rootPath
}

func startPublishedTourBinary(t *testing.T, bundle, proxyURL, rootCertificate string) (string, func(), func() string) {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(filepath.Join(bundle, "bin", "tour"), "-http", address)
	command.Env = environmentWithOverrides(os.Environ(), map[string]string{
		"HTTPS_PROXY":    proxyURL,
		"HTTP_PROXY":     "",
		"NO_PROXY":       "127.0.0.1,localhost",
		"SSL_CERT_FILE":  rootCertificate,
		"TOUR_ANALYTICS": "",
		"TOUR_AD_HTML":   "",
	})
	var logs bytes.Buffer
	command.Stdout = &logs
	command.Stderr = &logs
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	wait := make(chan error, 1)
	go func() { wait <- command.Wait() }()
	var stopOnce sync.Once
	stop := func() {
		stopOnce.Do(func() {
			_ = command.Process.Kill()
			select {
			case <-wait:
			case <-time.After(5 * time.Second):
				t.Errorf("production binary did not stop")
			}
		})
	}
	client := &http.Client{Timeout: 500 * time.Millisecond}
	baseURL := "http://" + address
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		response, err := client.Get(baseURL + "/tour/basics/1")
		if err == nil {
			response.Body.Close()
			if response.StatusCode == http.StatusOK {
				return baseURL, stop, logs.String
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	stop()
	t.Fatalf("production binary did not become ready:\n%s", logs.String())
	return "", func() {}, logs.String
}

func browserOutputSummary(output []byte) string {
	document, err := html.Parse(bytes.NewReader(output))
	if err != nil {
		return string(output)
	}
	return fmt.Sprintf("route=%q title=%q canonical=%q output=%q",
		attrValue(findElement(document, "html", "", ""), "data-tour-rendered-route"),
		nodeText(findElement(document, "title", "", "")),
		attrValue(findElement(document, "link", "rel", "canonical"), "href"),
		nodeText(findElementByClass(document, "output")),
	)
}

func environmentWithOverrides(environment []string, overrides map[string]string) []string {
	result := make([]string, 0, len(environment)+len(overrides))
	for _, value := range environment {
		key := strings.SplitN(value, "=", 2)[0]
		if _, overridden := overrides[key]; !overridden {
			result = append(result, value)
		}
	}
	for key, value := range overrides {
		result = append(result, key+"="+value)
	}
	return result
}
