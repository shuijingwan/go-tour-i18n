// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tour

import (
	"encoding/json"
	"html/template"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/assets"
	"github.com/shuijingwan/go-tour-i18n/internal/tour/ui"
	"github.com/shuijingwan/go-tour-i18n/internal/tourpolicy"
	"github.com/shuijingwan/go-tour-i18n/internal/webtest"
)

func TestWeb(t *testing.T) {
	mux := http.NewServeMux()
	if _, err := initTour(mux, "SocketTransport", "en", ""); err != nil {
		t.Fatal(err)
	}
	mux.HandleFunc("/", rootHandler)
	mux.HandleFunc("/_/fmt", fmtHandler)
	fs := http.FileServer(http.FS(contentTour))
	mux.Handle("/favicon.ico", fs)
	mux.Handle("/images/", fs)
	webtest.TestHandler(t, "testdata/*.txt", mux)

	footer := httptest.NewRecorder()
	mux.ServeHTTP(footer, httptest.NewRequest(http.MethodGet, "/tour/footer.html", nil))
	if footer.Code != http.StatusOK {
		t.Fatalf("GET /tour/footer.html: status %d", footer.Code)
	}
	if got := footer.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Fatalf("GET /tour/footer.html: Content-Type %q", got)
	}
	if !strings.Contains(footer.Body.String(), "github.com/shuijingwan/go-tour-i18n") {
		t.Fatal("GET /tour/footer.html does not contain the shared project links")
	}

	form := url.Values{"body": {"package main\nfunc main(){println(\"ok\")}\n"}}
	req := httptest.NewRequest(http.MethodPost, "/_/fmt", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /_/fmt: status %d, body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "package main") {
		t.Fatalf("POST /_/fmt returned unexpected body: %s", rec.Body.String())
	}
}

func TestCourseSEORuntimeHasNoContentFallback(t *testing.T) {
	data, err := fs.ReadFile(contentTour, "tour/static/js/services.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{"config.descriptions[path]", "missing formal course description"} {
		if !strings.Contains(script, want) {
			t.Errorf("course SEO runtime is missing %q", want)
		}
	}
	for _, forbidden := range []string{"plainText", "page.Content", "substring(0, 200)", "querySelectorAll('pre')"} {
		if strings.Contains(script, forbidden) {
			t.Errorf("course SEO runtime retained fallback %q", forbidden)
		}
	}
}

func checkRenderIndexLocales(t *testing.T) {
	tests := []struct {
		locale string
		want   []string
		absent []string
	}{
		{
			locale: "fr-FR",
			want: []string{
				`<html lang="fr-FR"`, "Un tour de Go", `aria-label="Changer de thème"`, `alt="Thème du système"`, `alt="Thème sombre"`, `alt="Thème clair"`,
			},
			absent: []string{
				`aria-label="Toggle theme"`, `alt="System theme"`, `alt="Dark theme"`, `alt="Light theme"`,
			},
		},
		{
			locale: "de-DE",
			want: []string{
				`<html lang="de-DE"`, "Eine Tour durch Go", `aria-label="Design wechseln"`, `alt="Systemdesign"`, `alt="Dunkles Design"`, `alt="Helles Design"`,
			},
			absent: []string{
				`aria-label="Toggle theme"`, `alt="System theme"`, `alt="Dark theme"`, `alt="Light theme"`,
			},
		},
		{
			locale: "ko-KR",
			want: []string{
				`<html lang="ko-KR"`, "Go 언어 투어", `aria-label="테마 전환"`, `alt="시스템 테마"`, `alt="다크 테마"`, `alt="라이트 테마"`,
			},
			absent: []string{
				`aria-label="Toggle theme"`, `alt="System theme"`, `alt="Dark theme"`, `alt="Light theme"`,
			},
		},
		{
			locale: "en",
			want: []string{
				`<html lang="en"`, "A Tour of Go", `aria-label="Toggle theme"`, `alt="System theme"`, `alt="Dark theme"`, `alt="Light theme"`,
			},
		},
		{
			locale: "zh-CN",
			want: []string{
				`<html lang="zh-CN"`, "Go 语言之旅", `aria-label="切换主题"`, `alt="跟随系统"`, `alt="深色主题"`, `alt="浅色主题"`,
			},
			absent: []string{
				`aria-label="Toggle theme"`, `alt="System theme"`, `alt="Dark theme"`, `alt="Light theme"`,
			},
		},
	}
	for _, test := range tests {
		t.Run(test.locale, func(t *testing.T) {
			catalog, err := ui.Load(test.locale)
			if err != nil {
				t.Fatal(err)
			}
			metadata, err := loadSiteMetadata(contentTour)
			if err != nil {
				t.Fatal(err)
			}
			content, err := renderIndex(catalog, metadata)
			if err != nil {
				t.Fatal(err)
			}
			page := string(content)
			for _, want := range test.want {
				if !strings.Contains(page, want) {
					t.Errorf("index for %s does not contain %q", test.locale, want)
				}
			}
			for _, absent := range test.absent {
				if strings.Contains(page, absent) {
					t.Errorf("index for %s unexpectedly contains %q", test.locale, absent)
				}
			}
		})
	}
}

func checkTourHeaderProjectNavigationUsesLanguageRegistry(t *testing.T) {
	metadata, err := loadSiteMetadata(contentTour)
	if err != nil {
		t.Fatal(err)
	}
	itemRE := regexp.MustCompile(`<li>(?:<span aria-current="page">([^<]+)</span>|<a href="([^"]+)"(?: target="_blank" rel="noopener noreferrer")?>([^<]+)</a>)</li>`)
	renderedLabels := make(map[string][]string)
	for _, test := range []struct {
		locale      string
		about       string
		currentARIA string
	}{
		{locale: "zh-CN", about: "关于此项目", currentARIA: "当前语言: 简体中文"},
		{locale: "ja-JP", about: "このプロジェクトについて", currentARIA: "現在の言語: 日本語"},
	} {
		t.Run(test.locale, func(t *testing.T) {
			catalog, err := ui.Load(test.locale)
			if err != nil {
				t.Fatal(err)
			}
			pageMetadata := metadata
			pageMetadata.Locale = test.locale
			pageBytes, err := renderIndex(catalog, pageMetadata)
			if err != nil {
				t.Fatal(err)
			}
			page := string(pageBytes)
			about := `<a class="header-control header-about" href="/" aria-label="` + test.about + `" title="` + test.about + `">`
			if !strings.Contains(page, about) {
				t.Error("Tour header does not expose the localized project homepage link")
			}
			if !strings.Contains(page, `aria-label="`+test.currentARIA+`"`) {
				t.Error("Tour header language control does not identify the current language")
			}

			menuStart := strings.Index(page, `<div class="header-language-menu">`)
			if menuStart < 0 {
				t.Fatal("Tour header language menu is missing")
			}
			menuEnd := strings.Index(page[menuStart:], `</ul>`)
			if menuEnd < 0 {
				t.Fatal("Tour header language menu list is not closed")
			}
			items := itemRE.FindAllStringSubmatch(page[menuStart:menuStart+menuEnd], -1)
			languages, err := languagesFor(catalog.Locale)
			if err != nil {
				t.Fatal(err)
			}
			if len(items) != len(languages) {
				t.Fatalf("Tour header language item count = %d, want %d", len(items), len(languages))
			}
			labels := make([]string, 0, len(items))
			for i, item := range items {
				language := languages[i]
				label := item[1]
				href := ""
				if label == "" {
					href = item[2]
					label = item[3]
				}
				labels = append(labels, label)
				if label != language.Label {
					t.Errorf("language item %d label = %q, want %q", i, label, language.Label)
				}
				if language.Current {
					if item[1] == "" || href != "" {
						t.Errorf("current language %q is clickable or lacks aria-current", language.Label)
					}
					continue
				}
				if item[1] != "" {
					t.Errorf("non-current language %q is not a link", language.Label)
				}
				if href != language.URL {
					t.Errorf("language %q href = %q, want registry URL %q", language.Label, href, language.URL)
				}
				wantClass := tourpolicy.SiteHome
				if language.Official {
					wantClass = tourpolicy.GoOfficial
					if href != "https://go.dev/tour/" {
						t.Errorf("English href = %q, want official Tour", href)
					}
				}
				if got := tourpolicy.Classify(href); got != wantClass {
					t.Errorf("language target %q has policy class %q, want %q", href, got, wantClass)
				}
			}
			renderedLabels[test.locale] = labels
		})
	}
	zhLabels, jaLabels := renderedLabels["zh-CN"], renderedLabels["ja-JP"]
	if len(zhLabels) != len(jaLabels) {
		t.Fatalf("zh-CN language count = %d, ja-JP = %d", len(zhLabels), len(jaLabels))
	}
	for i := range zhLabels {
		if zhLabels[i] != jaLabels[i] {
			t.Errorf("language item %d differs: zh-CN %q, ja-JP %q", i, zhLabels[i], jaLabels[i])
		}
	}
}

func checkRenderedAssetURLsFollowLocaleAndEnvironment(t *testing.T) {
	development, err := loadSiteMetadata(contentTour)
	if err != nil {
		t.Fatal(err)
	}
	production := development
	production.Development = false
	production.PublishedAt = "2026-08-12T07:23:34Z"

	for _, test := range []struct {
		name, locale string
		metadata     SiteMetadata
		prefix       string
	}{
		{"zh development", "zh-CN", development, ""},
		{"zh production", "zh-CN", production, ""},
		{"ja preview", "ja-JP", development, ""},
		{"ja production", "ja-JP", production, assets.BaseURL},
		{"sw production no ads", "sw-TZ", production, assets.BaseURL},
	} {
		t.Run(test.name, func(t *testing.T) {
			catalog, err := ui.Load(test.locale)
			if err != nil {
				t.Fatal(err)
			}
			metadata := test.metadata
			metadata.Locale = test.locale
			home, err := renderHome(catalog, metadata)
			if err != nil {
				t.Fatal(err)
			}
			index, err := renderIndex(catalog, metadata)
			if err != nil {
				t.Fatal(err)
			}
			pages := string(home) + string(index)
			for _, logicalPath := range []string{
				"tour/static/css/app.css",
				"tour/static/lib/codemirror/lib/codemirror.css",
				"images/site-logo.png",
				"images/site-logo-32.png",
				"images/go-logo-white.svg",
				"images/icons/brightness_6_gm_grey_24dp.svg",
				"images/icons/brightness_2_gm_grey_24dp.svg",
				"images/icons/light_mode_gm_grey_24dp.svg",
			} {
				want := test.prefix + "/" + logicalPath
				if !strings.Contains(pages, want) {
					t.Errorf("rendered pages do not contain asset URL %q", want)
				}
			}
			if !strings.Contains(string(index), `<script src="/tour/script.js"></script>`) {
				t.Error("Tour script is not language-origin relative")
			}
			if strings.Contains(string(index), assets.BaseURL+"/tour/script.js") {
				t.Error("Tour script unexpectedly uses shared assets origin")
			}
			for _, logicalPath := range []string{
				"tour/static/go-dev/course-ad.css",
				"tour/static/go-dev/course-ad.js",
			} {
				want := test.prefix + "/" + logicalPath
				got := strings.Contains(string(index), want)
				adsEnabled := tourpolicy.AdvertisingForLocale(test.locale).TourAdsEnabled()
				if !adsEnabled && got {
					t.Errorf("%s Tour index unexpectedly includes ad asset URL %q", test.locale, want)
				} else if adsEnabled && !got {
					t.Errorf("%s ad-enabled Tour index does not use locale-selected ad asset URL %q", test.locale, want)
				}
			}
		})
	}
}

func TestNonSharedRuntimePathsRemainLanguageOrigin(t *testing.T) {
	for path, want := range map[string]string{
		"tour/static/js/app.js":        "templateUrl: '/tour/static/partials/list.html'",
		"tour/static/js/directives.js": "templateUrl: '/tour/static/partials/toc.html'",
		"tour/static/js/services.js":   "$http.get('/tour/lesson/')",
		"tour/template/index.tmpl":     "{{template \"footer\" .}}",
		"tour/concurrency.article":     ".image /tour/static/img/tree.png",
	} {
		data, err := fs.ReadFile(contentTour, path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), want) {
			t.Errorf("%s does not retain %q", path, want)
		}
		if strings.Contains(string(data), assets.BaseURL) {
			t.Errorf("%s unexpectedly references shared assets origin", path)
		}
	}
}

func TestAppCSSUsesRelativeSharedGopher(t *testing.T) {
	data, err := fs.ReadFile(contentTour, "tour/static/css/app.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(data)
	if !strings.Contains(css, "url(../img/gopher.png)") || strings.Contains(css, "url(/tour/static/img/gopher.png)") {
		t.Fatalf("app.css has unexpected gopher URL")
	}
	for _, base := range []string{"/tour/static/css/", assets.BaseURL + "/tour/static/css/"} {
		baseURL, err := url.Parse(base + "app.css")
		if err != nil {
			t.Fatal(err)
		}
		resolved := baseURL.ResolveReference(&url.URL{Path: "../img/gopher.png"}).String()
		want := strings.TrimSuffix(base, "css/") + "img/gopher.png"
		if resolved != want {
			t.Fatalf("gopher URL resolved to %q, want %q", resolved, want)
		}
	}
}

func TestRenderHomeDistinguishesDevelopmentAndProductionMetadata(t *testing.T) {
	catalog, err := ui.Load("zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	development, err := loadSiteMetadata(contentTour)
	if err != nil {
		t.Fatal(err)
	}
	if !development.Development || development.PublishedAt != "" {
		t.Fatalf("source metadata = %+v, want development metadata without published_at", development)
	}
	home, err := renderHome(catalog, development)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(home); !strings.Contains(got, "开发环境") || strings.Contains(got, "最近发布") {
		t.Fatalf("development homepage has unexpected release status: %s", got)
	}

	production := development
	production.Development = false
	production.PublishedAt = "2026-08-12T07:23:34Z"
	wantUpstreamCommitTime, err := production.UpstreamCommitTimeFor(localeProfiles["zh-CN"])
	if err != nil {
		t.Fatal(err)
	}
	home, err = renderHome(catalog, production)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(home); !strings.Contains(got, "最近发布") || !strings.Contains(got, "2026-08-12 15:23:34（北京时间）") || !strings.Contains(got, wantUpstreamCommitTime) || strings.Contains(got, "开发环境") {
		t.Fatalf("production homepage has unexpected release status: %s", got)
	}
}

func TestNorwegianBokmalLocaleProfile(t *testing.T) {
	langs, err := languagesFor("nb-NO")
	if err != nil {
		t.Fatal(err)
	}
	current, err := currentLanguage(langs)
	if err != nil {
		t.Fatal(err)
	}
	want := LanguageLink{Locale: "nb-NO", EnglishName: "Norwegian Bokmål", Autonym: "Norsk bokmål", Label: "Norwegian Bokmål — Norsk bokmål", URL: "https://nb-go-dev.shuijingwanwq.com/", Current: true}
	if current != want {
		t.Fatalf("nb-NO current = %+v, want %+v", current, want)
	}
	profile := localeProfiles["nb-NO"]
	if profile.TimeZone.String() != "Europe/Oslo" || profile.TimeLabel != "lokal tid" || profile.Direction != "ltr" {
		t.Fatalf("nb-NO locale profile = %+v", profile)
	}
	if profile.DevelopmentLogURL != "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/" {
		t.Fatalf("nb-NO development log URL = %q", profile.DevelopmentLogURL)
	}
}

func TestDanishFinnishLocaleProfiles(t *testing.T) {
	for _, tc := range []struct{ locale, english, autonym, url, timezone, timelabel string }{
		{"da-DK", "Danish", "Dansk", "https://da-go-dev.shuijingwanwq.com/", "Europe/Copenhagen", "lokal tid"},
		{"fi-FI", "Finnish", "Suomi", "https://fi-go-dev.shuijingwanwq.com/", "Europe/Helsinki", "paikallinen aika"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			links, err := languagesFor(tc.locale)
			if err != nil {
				t.Fatal(err)
			}
			current, err := currentLanguage(links)
			if err != nil {
				t.Fatal(err)
			}
			want := LanguageLink{Locale: tc.locale, EnglishName: tc.english, Autonym: tc.autonym, Label: tc.english + " — " + tc.autonym, URL: tc.url, Current: true}
			if current != want {
				t.Errorf("current = %+v, want %+v", current, want)
			}
			p := localeProfiles[tc.locale]
			if p.TimeZone.String() != tc.timezone || p.TimeLabel != tc.timelabel || p.TimeLabelFormat != " (%s)" || p.Direction != "ltr" {
				t.Errorf("profile = %+v", p)
			}
			if p.DevelopmentLogURL != "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/" {
				t.Errorf("development log URL = %q", p.DevelopmentLogURL)
			}
		})
	}
}

func TestSerbianSlovakCroatianLocaleProfiles(t *testing.T) {
	for _, tc := range []struct{ locale, english, autonym, url, timezone, timelabel string }{
		{"sr-RS", "Serbian", "Српски (ћирилица)", "https://sr-go-dev.shuijingwanwq.com/", "Europe/Belgrade", "локално време"},
		{"sk-SK", "Slovak", "Slovenčina", "https://sk-go-dev.shuijingwanwq.com/", "Europe/Bratislava", "miestny čas"},
		{"hr-HR", "Croatian", "Hrvatski", "https://hr-go-dev.shuijingwanwq.com/", "Europe/Zagreb", "lokalno vrijeme"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			links, err := languagesFor(tc.locale)
			if err != nil {
				t.Fatal(err)
			}
			current, err := currentLanguage(links)
			if err != nil {
				t.Fatal(err)
			}
			want := LanguageLink{Locale: tc.locale, EnglishName: tc.english, Autonym: tc.autonym, Label: tc.english + " — " + tc.autonym, URL: tc.url, Current: true}
			if current != want {
				t.Errorf("current = %+v, want %+v", current, want)
			}
			p := localeProfiles[tc.locale]
			if p.TimeZone.String() != tc.timezone || p.TimeLabel != tc.timelabel || p.TimeLabelFormat != " (%s)" || p.Direction != "ltr" {
				t.Errorf("profile = %+v", p)
			}
			if p.DevelopmentLogURL != "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/" {
				t.Errorf("development log URL = %q", p.DevelopmentLogURL)
			}
		})
	}
}

func TestSlovenianLithuanianLocaleProfiles(t *testing.T) {
	for _, tc := range []struct{ locale, english, autonym, url, timezone, timelabel string }{
		{"sl-SI", "Slovenian", "Slovenščina", "https://sl-go-dev.shuijingwanwq.com/", "Europe/Ljubljana", "lokalni čas"},
		{"lt-LT", "Lithuanian", "Lietuvių", "https://lt-go-dev.shuijingwanwq.com/", "Europe/Vilnius", "vietos laikas"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			links, err := languagesFor(tc.locale)
			if err != nil {
				t.Fatal(err)
			}
			current, err := currentLanguage(links)
			if err != nil {
				t.Fatal(err)
			}
			want := LanguageLink{Locale: tc.locale, EnglishName: tc.english, Autonym: tc.autonym, Label: tc.english + " — " + tc.autonym, URL: tc.url, Current: true}
			if current != want {
				t.Errorf("current = %+v, want %+v", current, want)
			}
			p := localeProfiles[tc.locale]
			if p.TimeZone.String() != tc.timezone || p.TimeLabel != tc.timelabel || p.TimeLabelFormat != " (%s)" || p.Direction != "ltr" {
				t.Errorf("profile = %+v", p)
			}
			if p.DevelopmentLogURL != "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/" {
				t.Errorf("development log URL = %q", p.DevelopmentLogURL)
			}
		})
	}
}

func TestCatalanEstonianLatvianLocaleProfiles(t *testing.T) {
	for _, tc := range []struct{ locale, english, autonym, url, timezone, timelabel string }{
		{"ca-ES", "Catalan", "Català", "https://ca-go-dev.shuijingwanwq.com/", "Europe/Madrid", "hora local"},
		{"et-EE", "Estonian", "Eesti", "https://et-go-dev.shuijingwanwq.com/", "Europe/Tallinn", "kohalik aeg"},
		{"lv-LV", "Latvian", "Latviešu", "https://lv-go-dev.shuijingwanwq.com/", "Europe/Riga", "vietējais laiks"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			links, err := languagesFor(tc.locale)
			if err != nil {
				t.Fatal(err)
			}
			current, err := currentLanguage(links)
			if err != nil {
				t.Fatal(err)
			}
			want := LanguageLink{Locale: tc.locale, EnglishName: tc.english, Autonym: tc.autonym, Label: tc.english + " — " + tc.autonym, URL: tc.url, Current: true}
			if current != want {
				t.Errorf("current = %+v, want %+v", current, want)
			}
			p := localeProfiles[tc.locale]
			if p.TimeZone.String() != tc.timezone || p.TimeLabel != tc.timelabel || p.TimeLabelFormat != " (%s)" || p.Direction != "ltr" {
				t.Errorf("profile = %+v", p)
			}
			if p.DevelopmentLogURL != "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/" {
				t.Errorf("development log URL = %q", p.DevelopmentLogURL)
			}
		})
	}
}

func TestSwahiliKazakhPersianLocaleProfiles(t *testing.T) {
	for _, tc := range []struct{ locale, english, autonym, url, timezone, timelabel, direction string }{
		{"sw-TZ", "Swahili", "Kiswahili", "https://sw-go-dev.shuijingwanwq.com/", "Africa/Dar_es_Salaam", "saa za eneo", "ltr"},
		{"kk-KZ", "Kazakh", "Қазақша", "https://kk-go-dev.shuijingwanwq.com/", "Asia/Almaty", "жергілікті уақыт", "ltr"},
		{"fa-IR", "Persian", "فارسی", "https://fa-go-dev.shuijingwanwq.com/", "Asia/Tehran", "زمان محلی", "rtl"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			links, err := languagesFor(tc.locale)
			if err != nil {
				t.Fatal(err)
			}
			current, err := currentLanguage(links)
			if err != nil {
				t.Fatal(err)
			}
			want := LanguageLink{Locale: tc.locale, EnglishName: tc.english, Autonym: tc.autonym, Label: tc.english + " — " + tc.autonym, URL: tc.url, Current: true}
			if current != want {
				t.Errorf("current = %+v, want %+v", current, want)
			}
			p := localeProfiles[tc.locale]
			if p.TimeZone.String() != tc.timezone || p.TimeLabel != tc.timelabel || p.TimeLabelFormat != " (%s)" || p.Direction != tc.direction {
				t.Errorf("profile = %+v", p)
			}
			if p.DevelopmentLogURL != "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/" {
				t.Errorf("development log URL = %q", p.DevelopmentLogURL)
			}
		})
	}
}

func TestRussianPortugueseAmharicLocaleProfiles(t *testing.T) {
	for _, tc := range []struct{ locale, english, autonym, url, timezone, timelabel string }{
		{"ru-RU", "Russian", "Русский", "https://ru-go-dev.shuijingwanwq.com/", "Europe/Moscow", "местное время"},
		{"pt-PT", "Portuguese (Portugal)", "Português", "https://pt-pt-go-dev.shuijingwanwq.com/", "Europe/Lisbon", "hora local"},
		{"am-ET", "Amharic", "አማርኛ", "https://am-go-dev.shuijingwanwq.com/", "Africa/Addis_Ababa", "የአካባቢ ሰዓት"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			links, err := languagesFor(tc.locale)
			if err != nil {
				t.Fatal(err)
			}
			current, err := currentLanguage(links)
			if err != nil {
				t.Fatal(err)
			}
			want := LanguageLink{Locale: tc.locale, EnglishName: tc.english, Autonym: tc.autonym, Label: tc.english + " — " + tc.autonym, URL: tc.url, Current: true}
			if current != want {
				t.Errorf("current = %+v, want %+v", current, want)
			}
			p := localeProfiles[tc.locale]
			if p.TimeZone.String() != tc.timezone || p.TimeLabel != tc.timelabel || p.TimeLabelFormat != " (%s)" || p.Direction != "ltr" {
				t.Errorf("profile = %+v", p)
			}
			if p.DevelopmentLogURL != "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/" {
				t.Errorf("development log URL = %q", p.DevelopmentLogURL)
			}
		})
	}
}

func checkHomepageLanguageRegistryAndLocaleProfiles(t *testing.T) {
	wantLanguages := []LanguageLink{
		{Locale: "am-ET", EnglishName: "Amharic", Autonym: "አማርኛ", URL: "https://am-go-dev.shuijingwanwq.com/"},
		{Locale: "ar", EnglishName: "Arabic", Autonym: "العربية", URL: "https://ar-go-dev.shuijingwanwq.com/"},
		{Locale: "bn-BD", EnglishName: "Bengali", Autonym: "বাংলা", URL: "https://bn-go-dev.shuijingwanwq.com/"},
		{Locale: "pt-BR", EnglishName: "Brazilian Portuguese", Autonym: "Português (Brasil)", URL: "https://pt-go-dev.shuijingwanwq.com/"},
		{Locale: "bg-BG", EnglishName: "Bulgarian", Autonym: "Български", URL: "https://bg-go-dev.shuijingwanwq.com/"},
		{Locale: "ca-ES", EnglishName: "Catalan", Autonym: "Català", URL: "https://ca-go-dev.shuijingwanwq.com/"},
		{Locale: "hr-HR", EnglishName: "Croatian", Autonym: "Hrvatski", URL: "https://hr-go-dev.shuijingwanwq.com/"},
		{Locale: "cs-CZ", EnglishName: "Czech", Autonym: "Čeština", URL: "https://cs-go-dev.shuijingwanwq.com/"},
		{Locale: "da-DK", EnglishName: "Danish", Autonym: "Dansk", URL: "https://da-go-dev.shuijingwanwq.com/"},
		{Locale: "nl-NL", EnglishName: "Dutch", Autonym: "Nederlands", URL: "https://nl-go-dev.shuijingwanwq.com/"},
		{Locale: "en", EnglishName: "English", Autonym: "English", URL: "https://go.dev/tour/", Official: true},
		{Locale: "en-AU", EnglishName: "English (Australia)", Autonym: "English (Australia)", URL: "https://en-au-go-dev.shuijingwanwq.com/"},
		{Locale: "en-CA", EnglishName: "English (Canada)", Autonym: "English (Canada)", URL: "https://en-ca-go-dev.shuijingwanwq.com/"},
		{Locale: "en-IN", EnglishName: "English (India)", Autonym: "English (India)", URL: "https://en-in-go-dev.shuijingwanwq.com/"},
		{Locale: "en-SG", EnglishName: "English (Singapore)", Autonym: "English (Singapore)", URL: "https://en-sg-go-dev.shuijingwanwq.com/"},
		{Locale: "en-ZA", EnglishName: "English (South Africa)", Autonym: "English (South Africa)", URL: "https://en-za-go-dev.shuijingwanwq.com/"},
		{Locale: "en-GB", EnglishName: "English (United Kingdom)", Autonym: "English (United Kingdom)", URL: "https://en-gb-go-dev.shuijingwanwq.com/"},
		{Locale: "et-EE", EnglishName: "Estonian", Autonym: "Eesti", URL: "https://et-go-dev.shuijingwanwq.com/"},
		{Locale: "fil-PH", EnglishName: "Filipino", Autonym: "Filipino", URL: "https://fil-go-dev.shuijingwanwq.com/"},
		{Locale: "fi-FI", EnglishName: "Finnish", Autonym: "Suomi", URL: "https://fi-go-dev.shuijingwanwq.com/"},
		{Locale: "fr-FR", EnglishName: "French", Autonym: "Français", URL: "https://fr-go-dev.shuijingwanwq.com/"},
		{Locale: "fr-CA", EnglishName: "French (Canada)", Autonym: "Français (Canada)", URL: "https://fr-ca-go-dev.shuijingwanwq.com/"},
		{Locale: "de-DE", EnglishName: "German", Autonym: "Deutsch", URL: "https://de-go-dev.shuijingwanwq.com/"},
		{Locale: "de-AT", EnglishName: "German (Austria)", Autonym: "Deutsch (Österreich)", URL: "https://de-at-go-dev.shuijingwanwq.com/"},
		{Locale: "de-CH", EnglishName: "German (Switzerland)", Autonym: "Deutsch (Schweiz)", URL: "https://de-ch-go-dev.shuijingwanwq.com/"},
		{Locale: "el-GR", EnglishName: "Greek", Autonym: "Ελληνικά", URL: "https://el-go-dev.shuijingwanwq.com/"},
		{Locale: "gu-IN", EnglishName: "Gujarati", Autonym: "ગુજરાતી", URL: "https://gu-go-dev.shuijingwanwq.com/"},
		{Locale: "he", EnglishName: "Hebrew", Autonym: "עברית", URL: "https://he-go-dev.shuijingwanwq.com/"},
		{Locale: "hi-IN", EnglishName: "Hindi", Autonym: "हिन्दी", URL: "https://hi-go-dev.shuijingwanwq.com/"},
		{Locale: "hu-HU", EnglishName: "Hungarian", Autonym: "Magyar", URL: "https://hu-go-dev.shuijingwanwq.com/"},
		{Locale: "id-ID", EnglishName: "Indonesian", Autonym: "Bahasa Indonesia", URL: "https://id-go-dev.shuijingwanwq.com/"},
		{Locale: "it-IT", EnglishName: "Italian", Autonym: "Italiano", URL: "https://it-go-dev.shuijingwanwq.com/"},
		{Locale: "ja-JP", EnglishName: "Japanese", Autonym: "日本語", URL: "https://ja-go-dev.shuijingwanwq.com/"},
		{Locale: "kn-IN", EnglishName: "Kannada", Autonym: "ಕನ್ನಡ", URL: "https://kn-go-dev.shuijingwanwq.com/"},
		{Locale: "kk-KZ", EnglishName: "Kazakh", Autonym: "Қазақша", URL: "https://kk-go-dev.shuijingwanwq.com/"},
		{Locale: "ko-KR", EnglishName: "Korean", Autonym: "한국어", URL: "https://ko-go-dev.shuijingwanwq.com/"},
		{Locale: "es-419", EnglishName: "Latin American Spanish", Autonym: "Español (Latinoamérica)", URL: "https://es-419-go-dev.shuijingwanwq.com/"},
		{Locale: "lv-LV", EnglishName: "Latvian", Autonym: "Latviešu", URL: "https://lv-go-dev.shuijingwanwq.com/"},
		{Locale: "lt-LT", EnglishName: "Lithuanian", Autonym: "Lietuvių", URL: "https://lt-go-dev.shuijingwanwq.com/"},
		{Locale: "ms-MY", EnglishName: "Malay", Autonym: "Bahasa Melayu", URL: "https://ms-go-dev.shuijingwanwq.com/"},
		{Locale: "ml-IN", EnglishName: "Malayalam", Autonym: "മലയാളം", URL: "https://ml-go-dev.shuijingwanwq.com/"},
		{Locale: "mr-IN", EnglishName: "Marathi", Autonym: "मराठी", URL: "https://mr-go-dev.shuijingwanwq.com/"},
		{Locale: "nb-NO", EnglishName: "Norwegian Bokmål", Autonym: "Norsk bokmål", URL: "https://nb-go-dev.shuijingwanwq.com/"},
		{Locale: "fa-IR", EnglishName: "Persian", Autonym: "فارسی", URL: "https://fa-go-dev.shuijingwanwq.com/"},
		{Locale: "pl-PL", EnglishName: "Polish", Autonym: "Polski", URL: "https://pl-go-dev.shuijingwanwq.com/"},
		{Locale: "pt-PT", EnglishName: "Portuguese (Portugal)", Autonym: "Português", URL: "https://pt-pt-go-dev.shuijingwanwq.com/"},
		{Locale: "pa-IN", EnglishName: "Punjabi", Autonym: "ਪੰਜਾਬੀ", URL: "https://pa-go-dev.shuijingwanwq.com/"},
		{Locale: "ro-RO", EnglishName: "Romanian", Autonym: "Română", URL: "https://ro-go-dev.shuijingwanwq.com/"},
		{Locale: "ru-RU", EnglishName: "Russian", Autonym: "Русский", URL: "https://ru-go-dev.shuijingwanwq.com/"},
		{Locale: "sr-RS", EnglishName: "Serbian", Autonym: "Српски (ћирилица)", URL: "https://sr-go-dev.shuijingwanwq.com/"},
		{Locale: "zh-CN", EnglishName: "Simplified Chinese", Autonym: "简体中文", URL: "https://go-dev.shuijingwanwq.com/"},
		{Locale: "zh-SG", EnglishName: "Simplified Chinese (Singapore)", Autonym: "简体中文（新加坡）", URL: "https://zh-sg-go-dev.shuijingwanwq.com/"},
		{Locale: "sk-SK", EnglishName: "Slovak", Autonym: "Slovenčina", URL: "https://sk-go-dev.shuijingwanwq.com/"},
		{Locale: "sl-SI", EnglishName: "Slovenian", Autonym: "Slovenščina", URL: "https://sl-go-dev.shuijingwanwq.com/"},
		{Locale: "es-ES", EnglishName: "Spanish", Autonym: "Español", URL: "https://es-go-dev.shuijingwanwq.com/"},
		{Locale: "sw-TZ", EnglishName: "Swahili", Autonym: "Kiswahili", URL: "https://sw-go-dev.shuijingwanwq.com/"},
		{Locale: "sv-SE", EnglishName: "Swedish", Autonym: "Svenska", URL: "https://sv-go-dev.shuijingwanwq.com/"},
		{Locale: "ta-IN", EnglishName: "Tamil", Autonym: "தமிழ்", URL: "https://ta-go-dev.shuijingwanwq.com/"},
		{Locale: "te-IN", EnglishName: "Telugu", Autonym: "తెలుగు", URL: "https://te-go-dev.shuijingwanwq.com/"},
		{Locale: "th-TH", EnglishName: "Thai", Autonym: "ไทย", URL: "https://th-go-dev.shuijingwanwq.com/"},
		{Locale: "zh-TW", EnglishName: "Traditional Chinese", Autonym: "繁體中文（台灣）", URL: "https://zh-tw-go-dev.shuijingwanwq.com/"},
		{Locale: "zh-HK", EnglishName: "Traditional Chinese (Hong Kong)", Autonym: "繁體中文（香港）", URL: "https://zh-hk-go-dev.shuijingwanwq.com/"},
		{Locale: "tr-TR", EnglishName: "Turkish", Autonym: "Türkçe", URL: "https://tr-go-dev.shuijingwanwq.com/"},
		{Locale: "uk-UA", EnglishName: "Ukrainian", Autonym: "Українська", URL: "https://uk-go-dev.shuijingwanwq.com/"},
		{Locale: "ur-PK", EnglishName: "Urdu", Autonym: "اردو", URL: "https://ur-go-dev.shuijingwanwq.com/"},
		{Locale: "vi-VN", EnglishName: "Vietnamese", Autonym: "Tiếng Việt", URL: "https://vi-go-dev.shuijingwanwq.com/"},
	}
	if got, want := len(languageRegistry), len(wantLanguages); got != want {
		t.Fatalf("language registry length = %d, want %d", got, want)
	}
	for i, want := range wantLanguages {
		if got := languageRegistry[i]; got != want {
			t.Errorf("languageRegistry[%d] = %+v, want %+v", i, got, want)
		}
	}
	for _, language := range languageRegistry {
		profile, ok := localeProfiles[language.Locale]
		if !ok {
			t.Errorf("language registry locale %q has no site locale profile", language.Locale)
		}
		if profile.Direction != "ltr" && profile.Direction != "rtl" {
			t.Errorf("language registry locale %q has invalid writing direction %q", language.Locale, profile.Direction)
		}
		if _, err := languagesFor(language.Locale); err != nil {
			t.Errorf("languagesFor(%q) = %v", language.Locale, err)
		}
	}
	arLanguages, err := languagesFor("ar")
	if err != nil {
		t.Fatal(err)
	}
	arCurrent, err := currentLanguage(arLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if arCurrent != (LanguageLink{Locale: "ar", EnglishName: "Arabic", Autonym: "العربية", Label: "Arabic — العربية", URL: "https://ar-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("ar current language = %+v", arCurrent)
	}
	if got, want := localeProfiles["ar"].Direction, "rtl"; got != want {
		t.Fatalf("ar writing direction = %q, want %q", got, want)
	}
	bgProfile := localeProfiles["bg-BG"]
	if got, want := bgProfile.TimeZone.String(), "Europe/Sofia"; got != want {
		t.Fatalf("bg-BG time zone = %q, want %q", got, want)
	}
	if got, want := bgProfile.TimeLabel, "местно време"; got != want {
		t.Fatalf("bg-BG time label = %q, want %q", got, want)
	}
	if got, want := bgProfile.TimeLabelFormat, " (%s)"; got != want {
		t.Fatalf("bg-BG time label format = %q, want %q", got, want)
	}
	if got, want := bgProfile.Direction, "ltr"; got != want {
		t.Fatalf("bg-BG writing direction = %q, want %q", got, want)
	}
	if got, want := bgProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("bg-BG development log URL = %q, want %q", got, want)
	}
	bnLanguages, err := languagesFor("bn-BD")
	if err != nil {
		t.Fatal(err)
	}
	bnCurrent, err := currentLanguage(bnLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if bnCurrent != (LanguageLink{Locale: "bn-BD", EnglishName: "Bengali", Autonym: "বাংলা", Label: "Bengali — বাংলা", URL: "https://bn-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("bn-BD current language = %+v", bnCurrent)
	}
	bnProfile := localeProfiles["bn-BD"]
	if got, want := bnProfile.TimeZone.String(), "Asia/Dhaka"; got != want {
		t.Fatalf("bn-BD time zone = %q, want %q", got, want)
	}
	if got, want := bnProfile.TimeLabel, "স্থানীয় সময়"; got != want {
		t.Fatalf("bn-BD time label = %q, want %q", got, want)
	}
	if got, want := bnProfile.TimeLabelFormat, " (%s)"; got != want {
		t.Fatalf("bn-BD time label format = %q, want %q", got, want)
	}
	if got, want := bnProfile.Direction, "ltr"; got != want {
		t.Fatalf("bn-BD writing direction = %q, want %q", got, want)
	}
	if got, want := bnProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("bn-BD development log URL = %q, want %q", got, want)
	}
	filProfile := localeProfiles["fil-PH"]
	if got, want := filProfile.TimeZone.String(), "Asia/Manila"; got != want {
		t.Fatalf("fil-PH time zone = %q, want %q", got, want)
	}
	if got, want := filProfile.TimeLabel, "lokal na oras"; got != want {
		t.Fatalf("fil-PH time label = %q, want %q", got, want)
	}
	if got, want := filProfile.Direction, "ltr"; got != want {
		t.Fatalf("fil-PH writing direction = %q, want %q", got, want)
	}
	for locale := range localeProfiles {
		found := false
		for _, language := range languageRegistry {
			if language.Locale == locale {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("site locale profile %q has no language registry entry", locale)
		}
	}
	deLanguages, err := languagesFor("de-DE")
	if err != nil {
		t.Fatal(err)
	}
	deCurrent, err := currentLanguage(deLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if deCurrent != (LanguageLink{Locale: "de-DE", EnglishName: "German", Autonym: "Deutsch", Label: "German — Deutsch", URL: "https://de-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("de-DE current language = %+v", deCurrent)
	}
	deProfile := localeProfiles["de-DE"]
	if got, want := deProfile.TimeZone.String(), "Europe/Berlin"; got != want {
		t.Fatalf("de-DE time zone = %q, want %q", got, want)
	}
	if got, want := deProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("de-DE development log URL = %q, want %q", got, want)
	}
	deATLanguages, err := languagesFor("de-AT")
	if err != nil {
		t.Fatal(err)
	}
	deATCurrent, err := currentLanguage(deATLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if deATCurrent != (LanguageLink{Locale: "de-AT", EnglishName: "German (Austria)", Autonym: "Deutsch (Österreich)", Label: "German (Austria) — Deutsch (Österreich)", URL: "https://de-at-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("de-AT current language = %+v", deATCurrent)
	}
	deATProfile := localeProfiles["de-AT"]
	if got, want := deATProfile.TimeZone.String(), "Europe/Vienna"; got != want {
		t.Fatalf("de-AT time zone = %q, want %q", got, want)
	}
	if deATProfile.TimeLabel != "Ortszeit" || deATProfile.TimeLabelFormat != " (%s)" || deATProfile.Direction != "ltr" {
		t.Fatalf("de-AT profile = %+v", deATProfile)
	}
	if got, want := deATProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("de-AT development log URL = %q, want %q", got, want)
	}
	enAULanguages, err := languagesFor("en-AU")
	if err != nil {
		t.Fatal(err)
	}
	enAUCurrent, err := currentLanguage(enAULanguages)
	if err != nil {
		t.Fatal(err)
	}
	if enAUCurrent != (LanguageLink{Locale: "en-AU", EnglishName: "English (Australia)", Autonym: "English (Australia)", Label: "English (Australia)", URL: "https://en-au-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("en-AU current language = %+v", enAUCurrent)
	}
	enAUProfile := localeProfiles["en-AU"]
	if got, want := enAUProfile.TimeZone.String(), "Australia/Sydney"; got != want {
		t.Fatalf("en-AU time zone = %q, want %q", got, want)
	}
	if enAUProfile.TimeLabel != "local time" || enAUProfile.TimeLabelFormat != " (%s)" || enAUProfile.Direction != "ltr" {
		t.Fatalf("en-AU profile = %+v", enAUProfile)
	}
	if got, want := enAUProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("en-AU development log URL = %q, want %q", got, want)
	}

	enCALanguages, err := languagesFor("en-CA")
	if err != nil {
		t.Fatal(err)
	}
	enCACurrent, err := currentLanguage(enCALanguages)
	if err != nil {
		t.Fatal(err)
	}
	if enCACurrent != (LanguageLink{Locale: "en-CA", EnglishName: "English (Canada)", Autonym: "English (Canada)", Label: "English (Canada)", URL: "https://en-ca-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("en-CA current language = %+v", enCACurrent)
	}
	enCAProfile := localeProfiles["en-CA"]
	if got, want := enCAProfile.TimeZone.String(), "America/Toronto"; got != want {
		t.Fatalf("en-CA time zone = %q, want %q", got, want)
	}
	if enCAProfile.TimeLabel != "local time" || enCAProfile.TimeLabelFormat != " (%s)" || enCAProfile.Direction != "ltr" {
		t.Fatalf("en-CA profile = %+v", enCAProfile)
	}
	if got, want := enCAProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("en-CA development log URL = %q, want %q", got, want)
	}

	enGBLanguages, err := languagesFor("en-GB")
	if err != nil {
		t.Fatal(err)
	}
	enGBCurrent, err := currentLanguage(enGBLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if enGBCurrent != (LanguageLink{Locale: "en-GB", EnglishName: "English (United Kingdom)", Autonym: "English (United Kingdom)", Label: "English (United Kingdom)", URL: "https://en-gb-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("en-GB current language = %+v", enGBCurrent)
	}
	enGBProfile := localeProfiles["en-GB"]
	if got, want := enGBProfile.TimeZone.String(), "Europe/London"; got != want {
		t.Fatalf("en-GB time zone = %q, want %q", got, want)
	}
	if enGBProfile.TimeLabel != "local time" || enGBProfile.TimeLabelFormat != " (%s)" || enGBProfile.Direction != "ltr" {
		t.Fatalf("en-GB profile = %+v", enGBProfile)
	}
	if got, want := enGBProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("en-GB development log URL = %q, want %q", got, want)
	}
	enSGLanguages, err := languagesFor("en-SG")
	if err != nil {
		t.Fatal(err)
	}
	enSGCurrent, err := currentLanguage(enSGLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if enSGCurrent != (LanguageLink{Locale: "en-SG", EnglishName: "English (Singapore)", Autonym: "English (Singapore)", Label: "English (Singapore)", URL: "https://en-sg-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("en-SG current language = %+v", enSGCurrent)
	}
	enSGProfile := localeProfiles["en-SG"]
	if got, want := enSGProfile.TimeZone.String(), "Asia/Singapore"; got != want {
		t.Fatalf("en-SG time zone = %q, want %q", got, want)
	}
	if enSGProfile.TimeLabel != "local time" || enSGProfile.TimeLabelFormat != " (%s)" || enSGProfile.Direction != "ltr" {
		t.Fatalf("en-SG profile = %+v", enSGProfile)
	}
	if got, want := enSGProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("en-SG development log URL = %q, want %q", got, want)
	}

	zhSGLanguages, err := languagesFor("zh-SG")
	if err != nil {
		t.Fatal(err)
	}
	zhSGCurrent, err := currentLanguage(zhSGLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if zhSGCurrent != (LanguageLink{Locale: "zh-SG", EnglishName: "Simplified Chinese (Singapore)", Autonym: "简体中文（新加坡）", Label: "Simplified Chinese (Singapore) — 简体中文（新加坡）", URL: "https://zh-sg-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("zh-SG current language = %+v", zhSGCurrent)
	}
	zhSGProfile := localeProfiles["zh-SG"]
	if got, want := zhSGProfile.TimeZone.String(), "Asia/Singapore"; got != want {
		t.Fatalf("zh-SG time zone = %q, want %q", got, want)
	}
	if zhSGProfile.TimeLabel != "新加坡时间" || zhSGProfile.TimeLabelFormat != "（%s）" || zhSGProfile.Direction != "ltr" {
		t.Fatalf("zh-SG profile = %+v", zhSGProfile)
	}
	if got, want := zhSGProfile.DevelopmentLogURL, "https://www.shuijingwanwq.com/series/go-tour-chinese-edition-development-series/"; got != want {
		t.Fatalf("zh-SG development log URL = %q, want %q", got, want)
	}
	guLanguages, err := languagesFor("gu-IN")
	if err != nil {
		t.Fatal(err)
	}
	guCurrent, err := currentLanguage(guLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if guCurrent != (LanguageLink{Locale: "gu-IN", EnglishName: "Gujarati", Autonym: "ગુજરાતી", Label: "Gujarati — ગુજરાતી", URL: "https://gu-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("gu-IN current language = %+v", guCurrent)
	}
	guProfile := localeProfiles["gu-IN"]
	if got, want := guProfile.TimeZone.String(), "Asia/Kolkata"; got != want {
		t.Fatalf("gu-IN time zone = %q, want %q", got, want)
	}
	if got, want := guProfile.TimeLabel, "સ્થાનિક સમય"; got != want {
		t.Fatalf("gu-IN time label = %q, want %q", got, want)
	}
	if got, want := guProfile.TimeLabelFormat, " (%s)"; got != want {
		t.Fatalf("gu-IN time label format = %q, want %q", got, want)
	}
	if got, want := guProfile.Direction, "ltr"; got != want {
		t.Fatalf("gu-IN writing direction = %q, want %q", got, want)
	}
	if got, want := guProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("gu-IN development log URL = %q, want %q", got, want)
	}
	heLanguages, err := languagesFor("he")
	if err != nil {
		t.Fatal(err)
	}
	heCurrent, err := currentLanguage(heLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if heCurrent != (LanguageLink{Locale: "he", EnglishName: "Hebrew", Autonym: "עברית", Label: "Hebrew — עברית", URL: "https://he-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("he current language = %+v", heCurrent)
	}
	heProfile := localeProfiles["he"]
	if got, want := heProfile.TimeZone.String(), "Asia/Jerusalem"; got != want {
		t.Fatalf("he time zone = %q, want %q", got, want)
	}
	if got, want := heProfile.TimeLabel, "זמן מקומי"; got != want {
		t.Fatalf("he time label = %q, want %q", got, want)
	}
	if got, want := heProfile.TimeLabelFormat, " (%s)"; got != want {
		t.Fatalf("he time label format = %q, want %q", got, want)
	}
	if got, want := heProfile.Direction, "rtl"; got != want {
		t.Fatalf("he writing direction = %q, want %q", got, want)
	}
	if got, want := heProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("he development log URL = %q, want %q", got, want)
	}
	hiLanguages, err := languagesFor("hi-IN")
	if err != nil {
		t.Fatal(err)
	}
	hiCurrent, err := currentLanguage(hiLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if hiCurrent != (LanguageLink{Locale: "hi-IN", EnglishName: "Hindi", Autonym: "हिन्दी", Label: "Hindi — हिन्दी", URL: "https://hi-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("hi-IN current language = %+v", hiCurrent)
	}
	hiProfile := localeProfiles["hi-IN"]
	if got, want := hiProfile.TimeZone.String(), "Asia/Kolkata"; got != want {
		t.Fatalf("hi-IN time zone = %q, want %q", got, want)
	}
	if got, want := hiProfile.TimeLabel, "स्थानीय समय"; got != want {
		t.Fatalf("hi-IN time label = %q, want %q", got, want)
	}
	if got, want := hiProfile.TimeLabelFormat, " (%s)"; got != want {
		t.Fatalf("hi-IN time label format = %q, want %q", got, want)
	}
	if got, want := hiProfile.Direction, "ltr"; got != want {
		t.Fatalf("hi-IN writing direction = %q, want %q", got, want)
	}
	if got, want := hiProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("hi-IN development log URL = %q, want %q", got, want)
	}
	idLanguages, err := languagesFor("id-ID")
	if err != nil {
		t.Fatal(err)
	}
	idCurrent, err := currentLanguage(idLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if idCurrent != (LanguageLink{Locale: "id-ID", EnglishName: "Indonesian", Autonym: "Bahasa Indonesia", Label: "Indonesian — Bahasa Indonesia", URL: "https://id-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("id-ID current language = %+v", idCurrent)
	}
	idProfile := localeProfiles["id-ID"]
	if got, want := idProfile.TimeZone.String(), "Asia/Jakarta"; got != want {
		t.Fatalf("id-ID time zone = %q, want %q", got, want)
	}
	if got, want := idProfile.TimeLabel, "waktu setempat"; got != want {
		t.Fatalf("id-ID time label = %q, want %q", got, want)
	}
	if got, want := idProfile.TimeLabelFormat, " (%s)"; got != want {
		t.Fatalf("id-ID time label format = %q, want %q", got, want)
	}
	if got, want := idProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("id-ID development log URL = %q, want %q", got, want)
	}
	frLanguages, err := languagesFor("fr-FR")
	if err != nil {
		t.Fatal(err)
	}
	frCurrent, err := currentLanguage(frLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if frCurrent != (LanguageLink{Locale: "fr-FR", EnglishName: "French", Autonym: "Français", Label: "French — Français", URL: "https://fr-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("fr-FR current language = %+v", frCurrent)
	}
	frProfile := localeProfiles["fr-FR"]
	if got, want := frProfile.TimeZone.String(), "Europe/Paris"; got != want {
		t.Fatalf("fr-FR time zone = %q, want %q", got, want)
	}
	itLanguages, err := languagesFor("it-IT")
	if err != nil {
		t.Fatal(err)
	}
	itCurrent, err := currentLanguage(itLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if itCurrent != (LanguageLink{Locale: "it-IT", EnglishName: "Italian", Autonym: "Italiano", Label: "Italian — Italiano", URL: "https://it-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("it-IT current language = %+v", itCurrent)
	}
	itProfile := localeProfiles["it-IT"]
	if got, want := itProfile.TimeZone.String(), "Europe/Rome"; got != want {
		t.Fatalf("it-IT time zone = %q, want %q", got, want)
	}
	if got, want := frProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("fr-FR development log URL = %q, want %q", got, want)
	}
	esProfile := localeProfiles["es-ES"]
	if got, want := esProfile.TimeZone.String(), "Europe/Madrid"; got != want {
		t.Fatalf("es-ES time zone = %q, want %q", got, want)
	}
	if got, want := esProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("es-ES development log URL = %q, want %q", got, want)
	}
	koLanguages, err := languagesFor("ko-KR")
	if err != nil {
		t.Fatal(err)
	}
	koCurrent, err := currentLanguage(koLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if koCurrent != (LanguageLink{Locale: "ko-KR", EnglishName: "Korean", Autonym: "한국어", Label: "Korean — 한국어", URL: "https://ko-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("ko-KR current language = %+v", koCurrent)
	}
	nlLanguages, err := languagesFor("nl-NL")
	if err != nil {
		t.Fatal(err)
	}
	nlCurrent, err := currentLanguage(nlLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if nlCurrent != (LanguageLink{Locale: "nl-NL", EnglishName: "Dutch", Autonym: "Nederlands", Label: "Dutch — Nederlands", URL: "https://nl-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("nl-NL current language = %+v", nlCurrent)
	}
	if got, want := localeProfiles["nl-NL"].TimeZone.String(), "Europe/Amsterdam"; got != want {
		t.Fatalf("nl-NL time zone = %q, want %q", got, want)
	}
	mlProfile := localeProfiles["ml-IN"]
	if got, want := mlProfile.TimeZone.String(), "Asia/Kolkata"; got != want {
		t.Fatalf("ml-IN time zone = %q, want %q", got, want)
	}
	if got, want := mlProfile.TimeLabel, "പ്രാദേശിക സമയം"; got != want {
		t.Fatalf("ml-IN time label = %q, want %q", got, want)
	}
	if got, want := mlProfile.TimeLabelFormat, " (%s)"; got != want {
		t.Fatalf("ml-IN time label format = %q, want %q", got, want)
	}
	if got, want := mlProfile.Direction, "ltr"; got != want {
		t.Fatalf("ml-IN writing direction = %q, want %q", got, want)
	}
	if got, want := mlProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("ml-IN development log URL = %q, want %q", got, want)
	}
	mrProfile := localeProfiles["mr-IN"]
	if got, want := mrProfile.TimeZone.String(), "Asia/Kolkata"; got != want {
		t.Fatalf("mr-IN time zone = %q, want %q", got, want)
	}
	if got, want := mrProfile.TimeLabel, "स्थानिक वेळ"; got != want {
		t.Fatalf("mr-IN time label = %q, want %q", got, want)
	}
	if got, want := mrProfile.TimeLabelFormat, " (%s)"; got != want {
		t.Fatalf("mr-IN time label format = %q, want %q", got, want)
	}
	if got, want := mrProfile.Direction, "ltr"; got != want {
		t.Fatalf("mr-IN writing direction = %q, want %q", got, want)
	}
	if got, want := mrProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("mr-IN development log URL = %q, want %q", got, want)
	}
	ptLanguages, err := languagesFor("pt-BR")
	if err != nil {
		t.Fatal(err)
	}
	ptCurrent, err := currentLanguage(ptLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if ptCurrent != (LanguageLink{Locale: "pt-BR", EnglishName: "Brazilian Portuguese", Autonym: "Português (Brasil)", Label: "Brazilian Portuguese — Português (Brasil)", URL: "https://pt-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("pt-BR current language = %+v", ptCurrent)
	}
	if got, want := localeProfiles["pt-BR"].TimeZone.String(), "America/Sao_Paulo"; got != want {
		t.Fatalf("pt-BR time zone = %q, want %q", got, want)
	}
	svLanguages, err := languagesFor("sv-SE")
	if err != nil {
		t.Fatal(err)
	}
	svCurrent, err := currentLanguage(svLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if svCurrent != (LanguageLink{Locale: "sv-SE", EnglishName: "Swedish", Autonym: "Svenska", Label: "Swedish — Svenska", URL: "https://sv-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("sv-SE current language = %+v", svCurrent)
	}
	if got, want := localeProfiles["sv-SE"].TimeZone.String(), "Europe/Stockholm"; got != want {
		t.Fatalf("sv-SE time zone = %q, want %q", got, want)
	}
	thLanguages, err := languagesFor("th-TH")
	if err != nil {
		t.Fatal(err)
	}
	thCurrent, err := currentLanguage(thLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if thCurrent != (LanguageLink{Locale: "th-TH", EnglishName: "Thai", Autonym: "ไทย", Label: "Thai — ไทย", URL: "https://th-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("th-TH current language = %+v", thCurrent)
	}
	thProfile := localeProfiles["th-TH"]
	if got, want := thProfile.TimeZone.String(), "Asia/Bangkok"; got != want {
		t.Fatalf("th-TH time zone = %q, want %q", got, want)
	}
	if got, want := thProfile.TimeLabel, "เวลาท้องถิ่น"; got != want {
		t.Fatalf("th-TH time label = %q, want %q", got, want)
	}
	if got, want := thProfile.TimeLabelFormat, " (%s)"; got != want {
		t.Fatalf("th-TH time label format = %q, want %q", got, want)
	}
	if got, want := thProfile.Direction, "ltr"; got != want {
		t.Fatalf("th-TH writing direction = %q, want %q", got, want)
	}
	if got, want := thProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("th-TH development log URL = %q, want %q", got, want)
	}
	zhTWLanguages, err := languagesFor("zh-TW")
	if err != nil {
		t.Fatal(err)
	}
	zhTWCurrent, err := currentLanguage(zhTWLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if zhTWCurrent != (LanguageLink{Locale: "zh-TW", EnglishName: "Traditional Chinese", Autonym: "繁體中文（台灣）", Label: "Traditional Chinese — 繁體中文（台灣）", URL: "https://zh-tw-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("zh-TW current language = %+v", zhTWCurrent)
	}
	zhTWProfile := localeProfiles["zh-TW"]
	if got, want := zhTWProfile.TimeZone.String(), "Asia/Taipei"; got != want {
		t.Fatalf("zh-TW time zone = %q, want %q", got, want)
	}
	if got, want := zhTWProfile.TimeLabel, "台灣時間"; got != want {
		t.Fatalf("zh-TW time label = %q, want %q", got, want)
	}
	if got, want := zhTWProfile.TimeLabelFormat, "（%s）"; got != want {
		t.Fatalf("zh-TW time label format = %q, want %q", got, want)
	}
	if got, want := zhTWProfile.DevelopmentLogURL, "https://www.shuijingwanwq.com/series/go-tour-chinese-edition-development-series/"; got != want {
		t.Fatalf("zh-TW development log URL = %q, want %q", got, want)
	}
	trLanguages, err := languagesFor("tr-TR")
	if err != nil {
		t.Fatal(err)
	}
	trCurrent, err := currentLanguage(trLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if trCurrent != (LanguageLink{Locale: "tr-TR", EnglishName: "Turkish", Autonym: "Türkçe", Label: "Turkish — Türkçe", URL: "https://tr-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("tr-TR current language = %+v", trCurrent)
	}
	if got, want := localeProfiles["tr-TR"].TimeZone.String(), "Europe/Istanbul"; got != want {
		t.Fatalf("tr-TR time zone = %q, want %q", got, want)
	}
	ukLanguages, err := languagesFor("uk-UA")
	if err != nil {
		t.Fatal(err)
	}
	ukCurrent, err := currentLanguage(ukLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if ukCurrent != (LanguageLink{Locale: "uk-UA", EnglishName: "Ukrainian", Autonym: "Українська", Label: "Ukrainian — Українська", URL: "https://uk-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("uk-UA current language = %+v", ukCurrent)
	}
	ukProfile := localeProfiles["uk-UA"]
	if got, want := ukProfile.TimeZone.String(), "Europe/Kyiv"; got != want {
		t.Fatalf("uk-UA time zone = %q, want %q", got, want)
	}
	if got, want := ukProfile.TimeLabel, "місцевий час"; got != want {
		t.Fatalf("uk-UA time label = %q, want %q", got, want)
	}
	if got, want := ukProfile.TimeLabelFormat, " (%s)"; got != want {
		t.Fatalf("uk-UA time label format = %q, want %q", got, want)
	}
	if got, want := ukProfile.Direction, "ltr"; got != want {
		t.Fatalf("uk-UA direction = %q, want %q", got, want)
	}
	if got, want := ukProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("uk-UA development log URL = %q, want %q", got, want)
	}
	urLanguages, err := languagesFor("ur-PK")
	if err != nil {
		t.Fatal(err)
	}
	urCurrent, err := currentLanguage(urLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if urCurrent != (LanguageLink{Locale: "ur-PK", EnglishName: "Urdu", Autonym: "اردو", Label: "Urdu — اردو", URL: "https://ur-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("ur-PK current language = %+v", urCurrent)
	}
	urProfile := localeProfiles["ur-PK"]
	if got, want := urProfile.TimeZone.String(), "Asia/Karachi"; got != want {
		t.Fatalf("ur-PK time zone = %q, want %q", got, want)
	}
	if got, want := urProfile.TimeLabel, "مقامی وقت"; got != want {
		t.Fatalf("ur-PK time label = %q, want %q", got, want)
	}
	if got, want := urProfile.TimeLabelFormat, " (%s)"; got != want {
		t.Fatalf("ur-PK time label format = %q, want %q", got, want)
	}
	if got, want := urProfile.Direction, "rtl"; got != want {
		t.Fatalf("ur-PK direction = %q, want %q", got, want)
	}
	plLanguages, err := languagesFor("pl-PL")
	if err != nil {
		t.Fatal(err)
	}
	plCurrent, err := currentLanguage(plLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if plCurrent != (LanguageLink{Locale: "pl-PL", EnglishName: "Polish", Autonym: "Polski", Label: "Polish — Polski", URL: "https://pl-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("pl-PL current language = %+v", plCurrent)
	}
	if got, want := localeProfiles["pl-PL"].TimeZone.String(), "Europe/Warsaw"; got != want {
		t.Fatalf("pl-PL time zone = %q, want %q", got, want)
	}
	paLanguages, err := languagesFor("pa-IN")
	if err != nil {
		t.Fatal(err)
	}
	paCurrent, err := currentLanguage(paLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if paCurrent != (LanguageLink{Locale: "pa-IN", EnglishName: "Punjabi", Autonym: "ਪੰਜਾਬੀ", Label: "Punjabi — ਪੰਜਾਬੀ", URL: "https://pa-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("pa-IN current language = %+v", paCurrent)
	}
	paProfile := localeProfiles["pa-IN"]
	if got, want := paProfile.TimeZone.String(), "Asia/Kolkata"; got != want {
		t.Fatalf("pa-IN time zone = %q, want %q", got, want)
	}
	if got, want := paProfile.TimeLabel, "ਸਥਾਨਕ ਸਮਾਂ"; got != want {
		t.Fatalf("pa-IN time label = %q, want %q", got, want)
	}
	if got, want := paProfile.TimeLabelFormat, " (%s)"; got != want {
		t.Fatalf("pa-IN time label format = %q, want %q", got, want)
	}
	if got, want := paProfile.Direction, "ltr"; got != want {
		t.Fatalf("pa-IN writing direction = %q, want %q", got, want)
	}
	if got, want := paProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("pa-IN development log URL = %q, want %q", got, want)
	}
	csLanguages, err := languagesFor("cs-CZ")
	if err != nil {
		t.Fatal(err)
	}
	csCurrent, err := currentLanguage(csLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if csCurrent != (LanguageLink{Locale: "cs-CZ", EnglishName: "Czech", Autonym: "Čeština", Label: "Czech — Čeština", URL: "https://cs-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("cs-CZ current language = %+v", csCurrent)
	}
	csProfile := localeProfiles["cs-CZ"]
	if got, want := csProfile.TimeZone.String(), "Europe/Prague"; got != want {
		t.Fatalf("cs-CZ time zone = %q, want %q", got, want)
	}
	if got, want := csProfile.TimeLabel, "místní čas"; got != want {
		t.Fatalf("cs-CZ time label = %q, want %q", got, want)
	}
	if got, want := csProfile.TimeLabelFormat, " (%s)"; got != want {
		t.Fatalf("cs-CZ time label format = %q, want %q", got, want)
	}
	if got, want := csProfile.Direction, "ltr"; got != want {
		t.Fatalf("cs-CZ direction = %q, want %q", got, want)
	}
	if got, want := csProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("cs-CZ development log URL = %q, want %q", got, want)
	}
	roLanguages, err := languagesFor("ro-RO")
	if err != nil {
		t.Fatal(err)
	}
	roCurrent, err := currentLanguage(roLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if roCurrent != (LanguageLink{Locale: "ro-RO", EnglishName: "Romanian", Autonym: "Română", Label: "Romanian — Română", URL: "https://ro-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("ro-RO current language = %+v", roCurrent)
	}
	roProfile := localeProfiles["ro-RO"]
	if got, want := roProfile.TimeZone.String(), "Europe/Bucharest"; got != want {
		t.Fatalf("ro-RO time zone = %q, want %q", got, want)
	}
	if got, want := roProfile.TimeLabel, "ora locală"; got != want {
		t.Fatalf("ro-RO time label = %q, want %q", got, want)
	}
	if got, want := roProfile.TimeLabelFormat, " (%s)"; got != want {
		t.Fatalf("ro-RO time label format = %q, want %q", got, want)
	}
	if got, want := roProfile.Direction, "ltr"; got != want {
		t.Fatalf("ro-RO direction = %q, want %q", got, want)
	}
	if got, want := roProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("ro-RO development log URL = %q, want %q", got, want)
	}
	viLanguages, err := languagesFor("vi-VN")
	if err != nil {
		t.Fatal(err)
	}
	viCurrent, err := currentLanguage(viLanguages)
	if err != nil {
		t.Fatal(err)
	}
	if viCurrent != (LanguageLink{Locale: "vi-VN", EnglishName: "Vietnamese", Autonym: "Tiếng Việt", Label: "Vietnamese — Tiếng Việt", URL: "https://vi-go-dev.shuijingwanwq.com/", Current: true}) {
		t.Fatalf("vi-VN current language = %+v", viCurrent)
	}
	viProfile := localeProfiles["vi-VN"]
	if got, want := viProfile.TimeZone.String(), "Asia/Ho_Chi_Minh"; got != want {
		t.Fatalf("vi-VN time zone = %q, want %q", got, want)
	}
	if got, want := viProfile.TimeLabel, "giờ địa phương"; got != want {
		t.Fatalf("vi-VN time label = %q, want %q", got, want)
	}
	if got, want := viProfile.TimeLabelFormat, " (%s)"; got != want {
		t.Fatalf("vi-VN time label format = %q, want %q", got, want)
	}
	if got, want := viProfile.DevelopmentLogURL, "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/"; got != want {
		t.Fatalf("vi-VN development log URL = %q, want %q", got, want)
	}

	languageURL := func(locale string) string {
		for _, language := range languageRegistry {
			if language.Locale == locale {
				return language.URL
			}
		}
		return ""
	}
	metadata := SiteMetadata{Locale: "zh-CN", PublishedAt: "2026-08-20T05:56:11Z", UpstreamCommit: FrozenUpstreamCommit, UpstreamCommitTime: FrozenUpstreamCommitTime, Pages: 122, Articles: 122}
	tests := []struct {
		locale, autonym, logURL, published, currentPublicURL string
	}{
		{"bn-BD", "বাংলা", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 11:56:11 (স্থানীয় সময়)", languageURL("bn-BD")},
		{"bg-BG", "Български", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 08:56:11 (местно време)", languageURL("bg-BG")},
		{"pt-BR", "Português (Brasil)", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 02:56:11 (horário local)", languageURL("pt-BR")},
		{"cs-CZ", "Čeština", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 07:56:11 (místní čas)", languageURL("cs-CZ")},
		{"nl-NL", "Nederlands", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 07:56:11 (lokale tijd)", languageURL("nl-NL")},
		{"zh-CN", "简体中文", "https://www.shuijingwanwq.com/series/go-tour-chinese-edition-development-series/", "2026-08-20 13:56:11（北京时间）", languageURL("zh-CN")},
		{"fil-PH", "Filipino", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 13:56:11 (lokal na oras)", languageURL("fil-PH")},
		{"fr-FR", "Français", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 07:56:11 (heure locale)", languageURL("fr-FR")},
		{"de-DE", "Deutsch", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 07:56:11 (Ortszeit)", languageURL("de-DE")},
		{"hu-HU", "Magyar", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 07:56:11 (helyi idő)", languageURL("hu-HU")},
		{"mr-IN", "मराठी", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 11:26:11 (स्थानिक वेळ)", languageURL("mr-IN")},
		{"es-ES", "Español", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 07:56:11 (hora local)", languageURL("es-ES")},
		{"it-IT", "Italiano", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 07:56:11 (ora locale)", languageURL("it-IT")},
		{"ja-JP", "日本語", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 14:56:11（日本時間）", languageURL("ja-JP")},
		{"ko-KR", "한국어", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 14:56:11 (한국 표준시)", languageURL("ko-KR")},
		{"ms-MY", "Bahasa Melayu", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 13:56:11 (waktu tempatan)", languageURL("ms-MY")},
		{"ml-IN", "മലയാളം", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 11:26:11 (പ്രാദേശിക സമയം)", languageURL("ml-IN")},
		{"pl-PL", "Polski", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 07:56:11 (czas lokalny)", languageURL("pl-PL")},
		{"ro-RO", "Română", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 08:56:11 (ora locală)", languageURL("ro-RO")},
		{"sv-SE", "Svenska", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 07:56:11 (lokal tid)", languageURL("sv-SE")},
		{"ta-IN", "தமிழ்", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 11:26:11 (உள்ளூர் நேரம்)", languageURL("ta-IN")},
		{"te-IN", "తెలుగు", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 11:26:11 (స్థానిక సమయం)", languageURL("te-IN")},
		{"zh-TW", "繁體中文（台灣）", "https://www.shuijingwanwq.com/series/go-tour-chinese-edition-development-series/", "2026-08-20 13:56:11（台灣時間）", languageURL("zh-TW")},
		{"tr-TR", "Türkçe", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 08:56:11 (yerel saat)", languageURL("tr-TR")},
		{"uk-UA", "Українська", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 08:56:11 (місцевий час)", languageURL("uk-UA")},
		{"ur-PK", "اردو", "https://en.shuijingwanwq.com/series/go-tour-chinese-edition-development-series-en/", "2026-08-20 10:56:11 (مقامی وقت)", languageURL("ur-PK")},
	}
	for _, test := range tests {
		t.Run(test.locale, func(t *testing.T) {
			catalog, err := ui.Load(test.locale)
			if err != nil {
				t.Fatal(err)
			}
			localizedMetadata := metadata
			localizedMetadata.Locale = test.locale
			wantUpstreamTime, err := localizedMetadata.UpstreamCommitTimeFor(localeProfiles[test.locale])
			if err != nil {
				t.Fatal(err)
			}
			data, err := newPageTemplateData(catalog, localizedMetadata)
			if err != nil {
				t.Fatal(err)
			}
			if data.CurrentLanguage.Autonym != test.autonym || data.DevelopmentLogURL != test.logURL || data.PublishedAt != test.published || data.UpstreamCommitTime != wantUpstreamTime {
				t.Errorf("localized page data = %+v", data)
			}
			homeBytes, err := renderHome(catalog, localizedMetadata)
			if err != nil {
				t.Fatal(err)
			}
			home := string(homeBytes)
			labels := []string{"Amharic — አማርኛ", "Arabic — العربية", "Bengali — বাংলা", "Brazilian Portuguese — Português (Brasil)", "Bulgarian — Български", "Catalan — Català", "Croatian — Hrvatski", "Czech — Čeština", "Danish — Dansk", "Dutch — Nederlands", "English", "English (Australia)", "English (Canada)", "English (India)", "English (Singapore)", "English (South Africa)", "English (United Kingdom)", "Estonian — Eesti", "Filipino", "Finnish — Suomi", "French — Français", "French (Canada) — Français (Canada)", "German — Deutsch", "German (Austria) — Deutsch (Österreich)", "German (Switzerland) — Deutsch (Schweiz)", "Greek — Ελληνικά", "Gujarati — ગુજરાતી", "Hebrew — עברית", "Hindi — हिन्दी", "Hungarian — Magyar", "Indonesian — Bahasa Indonesia", "Italian — Italiano", "Japanese — 日本語", "Kannada — ಕನ್ನಡ", "Kazakh — Қазақша", "Korean — 한국어", "Latin American Spanish — Español (Latinoamérica)", "Latvian — Latviešu", "Lithuanian — Lietuvių", "Malay — Bahasa Melayu", "Malayalam — മലയാളം", "Marathi — मराठी", "Norwegian Bokmål — Norsk bokmål", "Persian — فارسی", "Polish — Polski", "Portuguese (Portugal) — Português", "Punjabi — ਪੰਜਾਬੀ", "Romanian — Română", "Russian — Русский", "Serbian — Српски (ћирилица)", "Simplified Chinese — 简体中文", "Simplified Chinese (Singapore) — 简体中文（新加坡）", "Slovak — Slovenčina", "Slovenian — Slovenščina", "Spanish — Español", "Swahili — Kiswahili", "Swedish — Svenska", "Tamil — தமிழ்", "Telugu — తెలుగు", "Thai — ไทย", "Traditional Chinese — 繁體中文（台灣）", "Traditional Chinese (Hong Kong) — 繁體中文（香港）", "Turkish — Türkçe", "Ukrainian — Українська", "Urdu — اردو", "Vietnamese — Tiếng Việt"}
			if got, want := len(labels), len(languageRegistry); got != want {
				t.Fatalf("homepage language label count = %d, want %d", got, want)
			}
			for _, want := range append(labels, test.logURL, test.published, wantUpstreamTime, "© 2026 永夜", "蜀ICP备13001590号-1", `href="https://beian.miit.gov.cn/"`) {
				if !strings.Contains(home, want) {
					t.Errorf("homepage does not contain %q", want)
				}
			}
			if strings.Contains(home, "English — English") {
				t.Error("homepage duplicates the identical English name and autonym")
			}
			last := -1
			for i, label := range labels {
				anchor := ">" + label + "</a>"
				if languageRegistry[i].Locale == test.locale {
					anchor = "aria-current=\"page\">" + label + "</span>"
				}
				index := strings.Index(home, anchor)
				if index <= last {
					t.Errorf("homepage language %q is missing or out of registry order", label)
				}
				last = index
			}
			currentLabel := data.CurrentLanguage.Label
			if !strings.Contains(home, `aria-current="page">`+currentLabel+`</span>`) {
				t.Errorf("current locale is not marked with its generated label %q", currentLabel)
			}
			if strings.Contains(home, `href="`+test.currentPublicURL+`">`+currentLabel+`</a>`) {
				t.Errorf("current locale language entry links to public URL %q", test.currentPublicURL)
			}
			for i, language := range languageRegistry {
				if language.Locale == test.locale {
					continue
				}
				label := labels[i]
				if !strings.Contains(home, `href="`+language.URL+`"`) || !strings.Contains(home, `>`+label+`</a>`) {
					t.Errorf("homepage language link %q does not preserve registry URL %q", label, language.URL)
				}
			}
			if strings.Count(home, `href="`+test.logURL+`"`) != 2 {
				t.Errorf("development log URL is not shared by homepage and footer")
			}
			if strings.Contains(home, "site-card-grid") {
				t.Error("homepage still uses card grid for languages")
			}
		})
	}
}

func TestNewPageTemplateDataUsesMetadataUpstreamCommitTime(t *testing.T) {
	catalog, err := ui.Load("zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	metadata, err := loadSiteMetadata(contentTour)
	if err != nil {
		t.Fatal(err)
	}
	data, err := newPageTemplateData(catalog, metadata)
	if err != nil {
		t.Fatal(err)
	}
	want, err := metadata.UpstreamCommitTimeFor(localeProfiles["zh-CN"])
	if err != nil {
		t.Fatal(err)
	}
	if data.UpstreamCommitTime != want {
		t.Fatalf("UpstreamCommitTime = %q, want %q", data.UpstreamCommitTime, want)
	}

	metadata.UpstreamCommitTime = "not-a-time"
	if _, err := newPageTemplateData(catalog, metadata); err == nil || !strings.Contains(err.Error(), "parse upstream_commit_time") {
		t.Fatalf("newPageTemplateData() error = %v, want upstream_commit_time parse error", err)
	}
}

func TestRenderAnalyticsHTML(t *testing.T) {
	catalog, err := ui.Load("zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	metadata, err := loadSiteMetadata(contentTour)
	if err != nil {
		t.Fatal(err)
	}
	original := analyticsHTML
	t.Cleanup(func() { analyticsHTML = original })

	for _, test := range []struct {
		name  string
		value template.HTML
		want  string
	}{
		{name: "empty", value: "", want: ""},
		{name: "configured", value: `<script data-test="analytics"></script>`, want: `data-test="analytics"`},
		{name: "standalone CMP", value: `<script data-test="analytics"></script><!-- tour-standalone-cmp --><script data-test="cmp"></script><!-- /tour-standalone-cmp -->`, want: `data-test="cmp"`},
	} {
		t.Run(test.name, func(t *testing.T) {
			analyticsHTML = test.value

			home, err := renderHome(catalog, metadata)
			if err != nil {
				t.Fatalf("renderHome: %v", err)
			}
			tour, err := renderIndex(catalog, metadata)
			if err != nil {
				t.Fatalf("renderIndex: %v", err)
			}
			for name, content := range map[string][]byte{"home": home, "tour": tour} {
				page := string(content)
				if !strings.Contains(page, "<head>") {
					t.Errorf("%s page does not contain a head", name)
				}
				if got := strings.Count(page, test.want); test.want != "" && got != 1 {
					t.Errorf("%s page contains analytics marker %d times, want 1", name, got)
				}
				if test.want == "" && strings.Contains(page, "data-test=\"analytics\"") {
					t.Errorf("%s page contains analytics marker with empty analyticsHTML", name)
				}
			}
		})
	}
}

func checkRenderAdHTML(t *testing.T) {
	metadata, err := loadSiteMetadata(contentTour)
	if err != nil {
		t.Fatal(err)
	}
	original := adHTML
	t.Cleanup(func() { adHTML = original })
	for _, test := range []struct {
		name     string
		locale   string
		value    template.HTML
		wantTour bool
	}{
		{name: "go-local empty", locale: "zh-CN", value: ""},
		{name: "go-local configured", locale: "zh-CN", value: `<script data-test="ad"></script>`},
		{name: "standard empty", locale: "ja-JP", value: ""},
		{name: "standard configured", locale: "ja-JP", value: `<script data-test="ad"></script>`, wantTour: true},
		{name: "ads-unsupported configured", locale: "sw-TZ", value: `<script data-test="ad"></script>`},
	} {
		t.Run(test.name, func(t *testing.T) {
			catalog, err := ui.Load(test.locale)
			if err != nil {
				t.Fatal(err)
			}
			adHTML = test.value
			home, err := renderHome(catalog, metadata)
			if err != nil {
				t.Fatal(err)
			}
			tour, err := renderIndex(catalog, metadata)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(home), `data-test="ad"`) {
				t.Error("homepage contains configured ad HTML")
			}
			gotTour := strings.Count(string(tour), `data-test="ad"`)
			wantTour := 0
			if test.wantTour {
				wantTour = 1
			}
			if gotTour != wantTour {
				t.Errorf("Tour contains configured ad HTML %d times, want %d", gotTour, wantTour)
			}
		})
	}
}

func checkTourPublicationRuntimePolicy(t *testing.T) {
	metadata, err := loadSiteMetadata(contentTour)
	if err != nil {
		t.Fatal(err)
	}
	original := adHTML
	t.Cleanup(func() { adHTML = original })
	adHTML = `<script data-test="ad"></script>`
	hrefRE := regexp.MustCompile(`(?i)<a\b[^>]*\bhref="([^"]+)"`)

	for _, locale := range []string{"zh-CN", "fr-FR", "de-DE", "ko-KR", "sw-TZ", "kk-KZ", "fa-IR", "am-ET", "ja-JP", "sv-SE", "tr-TR", "zh-TW"} {
		t.Run(locale, func(t *testing.T) {
			catalog, err := ui.Load(locale)
			if err != nil {
				t.Fatal(err)
			}
			pageMetadata := metadata
			pageMetadata.Locale = locale
			home, err := renderHome(catalog, pageMetadata)
			if err != nil {
				t.Fatal(err)
			}
			index, err := renderIndex(catalog, pageMetadata)
			if err != nil {
				t.Fatal(err)
			}
			goLocal := tourpolicy.ForLocale(locale) == tourpolicy.GoLocal
			adsEnabled := tourpolicy.AdvertisingForLocale(locale).TourAdsEnabled()
			for pageName, page := range map[string]string{"home": string(home), "tour": string(index)} {
				wantAd := pageName == "tour" && adsEnabled
				if gotAd := strings.Contains(page, `data-test="ad"`); gotAd != wantAd {
					t.Errorf("%s %s ad presence = %t, want %t", locale, pageName, gotAd, wantAd)
				}
				for _, match := range hrefRE.FindAllStringSubmatch(page, -1) {
					class := tourpolicy.Classify(match[1])
					if pageName == "tour" && goLocal && (class == tourpolicy.OwnerContent || class == tourpolicy.UnknownOwnerTarget) {
						t.Errorf("%s %s exposes owner-controlled or unclassified owner target %q", locale, pageName, match[1])
					}
				}
			}
			logURL := localeProfiles[locale].DevelopmentLogURL
			if goLocal && strings.Contains(string(index), logURL) {
				t.Errorf("%s go-local Tour retains development-log URL %q", locale, logURL)
			}
			if !strings.Contains(string(home), logURL) {
				t.Errorf("%s homepage omits development-log URL %q", locale, logURL)
			}
			if !goLocal && !strings.Contains(string(index), logURL) {
				t.Errorf("%s standard Tour omits development-log URL %q", locale, logURL)
			}
			adAsset := "tour/static/go-dev/course-ad"
			if !adsEnabled && strings.Contains(string(index), adAsset) {
				t.Errorf("%s no-ad Tour includes course-ad assets", locale)
			}
			if adsEnabled && !strings.Contains(string(index), adAsset) {
				t.Errorf("%s ad-enabled Tour omits course-ad assets", locale)
			}

			mux := http.NewServeMux()
			if err := initScript(mux, "", "SocketTransport", "", catalog, map[string]string{}, false); err != nil {
				t.Fatal(err)
			}
			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/tour/script.js", nil))
			script := recorder.Body.String()
			wantPolicy := `"tourAdsEnabled":false`
			if adsEnabled {
				wantPolicy = `"tourAdsEnabled":true`
			}
			if !strings.Contains(script, wantPolicy) {
				t.Errorf("%s script does not contain %s", locale, wantPolicy)
			}
			for _, want := range []string{
				`customURL: 'https://github.com/shuijingwan/go-tour-i18n/issues'`,
				`githubRepo: 'github.com/shuijingwan/go-tour-i18n'`,
			} {
				if !strings.Contains(script, want) {
					t.Errorf("%s script omits project feedback configuration %q", locale, want)
				}
			}
			for _, obsolete := range []string{"https://go.dev/doc/contribute#check_tracker", "github.com/golang/go"} {
				if strings.Contains(script, obsolete) {
					t.Errorf("%s script retains obsolete feedback destination %q", locale, obsolete)
				}
			}
		})
	}
}

func TestSharedUIRejectsUnclassifiedSameSiteContentLinks(t *testing.T) {
	hrefRE := regexp.MustCompile(`(?i)<a\b[^>]*\bhref="([^"]+)"`)
	paths := []string{
		"tour/template/index.tmpl",
		"tour/template/home.tmpl",
		"tour/static/partials/toc.html",
		"tour/static/partials/list.html",
		"tour/static/partials/editor.html",
		"tour/static/partials/lesson.html",
	}
	for _, path := range paths {
		data, err := fs.ReadFile(contentTour, path)
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range hrefRE.FindAllStringSubmatch(string(data), -1) {
			if got := tourpolicy.Classify(match[1]); got == tourpolicy.SiteContent || got == tourpolicy.OwnerContent || got == tourpolicy.UnknownOwnerTarget {
				t.Errorf("%s contains unclassified same-site non-Tour link %q", path, match[1])
			}
		}
	}
	values, err := fs.ReadFile(contentTour, "tour/static/js/values.js")
	if err != nil {
		t.Fatal(err)
	}
	text := string(values)
	for _, want := range []string{
		"customURL: 'https://github.com/shuijingwan/go-tour-i18n/issues'",
		"githubRepo: 'github.com/shuijingwan/go-tour-i18n'",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("feedback configuration omits project tracker setting %q", want)
		}
	}
	for _, obsolete := range []string{"https://go.dev/doc/contribute#check_tracker", "github.com/golang/go"} {
		if strings.Contains(text, obsolete) {
			t.Errorf("feedback configuration retains obsolete destination %q", obsolete)
		}
	}
}

func TestGoLocalSharedJSRejectsUnclassifiedNavigationTargets(t *testing.T) {
	// This intentionally recognizes only obvious hard-coded navigation forms.
	// It is a small gate for future edits, not a JavaScript parser; computed
	// targets continue to be reviewed with the code that computes them.
	navigationRE := regexp.MustCompile(`(?s)(?:\$location\.(?:path|url)\s*\(\s*|(?:window\.)?location(?:\.href)?\s*=\s*|(?:window\.)?location\.(?:assign|replace)\s*\(\s*|(?:window\.)?open\s*\(\s*)["']([^"']+)["']`)
	paths := []string{
		"tour/static/js/app.js",
		"tour/static/js/controllers.js",
		"tour/static/js/directives.js",
		"tour/static/js/services.js",
		"tour/static/js/values.js",
	}
	for _, path := range paths {
		data, err := fs.ReadFile(contentTour, path)
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range navigationRE.FindAllStringSubmatch(string(data), -1) {
			target := match[1]
			switch tourpolicy.Classify(target) {
			case tourpolicy.SiteContent, tourpolicy.OwnerContent, tourpolicy.UnknownOwnerTarget:
				t.Errorf("%s contains unclassified go-local navigation target %q", path, target)
			}
		}
	}
}

func checkJSI18nBootstrapLocales(t *testing.T) {
	tests := []struct {
		locale string
		want   []string
		absent []string
	}{
		{
			locale: "fr-FR",
			want: []string{
				"\"tour.list_heading\":\"Bienvenue dans ce tour de Go\"", "\"toc.title\":\"Table des matières\"", "\"execution.waiting\":\"En attente du serveur distant…\"", "\"execution.vet_failed\":\"Échec de go vet.\"", "\"execution.build_failed\":\"Échec de go build.\"", "\"execution.communication_error\":\"Erreur de communication avec le serveur distant.\"", "\"execution.test_failed\":\"{count} test a échoué.\"", "\"execution.tests_failed\":\"{count} tests ont échoué.\"", "\"execution.tests_passed\":\"Tous les tests ont réussi.\"", "\"feedback.context\":\"Contexte\"",
				"\"editor.syntax\":\"Coloration syntaxique\"", "\"editor.imports\":\"Importations\"", "\"editor.on\":\"Activé\"", "\"editor.off\":\"Désactivé\"", "\"editor.run\":\"Exécuter\"", "\"editor.kill\":\"Arrêter\"", "\"editor.format\":\"Formater\"", "\"editor.reset\":\"Réinitialiser\"",
			},
			absent: []string{
				"\"tour.list_heading\":\"Welcome to a tour of Go\"", "\"toc.title\":\"Table of Contents\"", "\"execution.waiting\":\"Waiting for remote server...\"", "\"execution.exited\":\"Program exited.\"", "\"execution.vet_failed\":\"Go vet failed.\"", "\"execution.build_failed\":\"Go build failed.\"", "\"execution.communication_error\":\"Error communicating with remote server.\"", "\"execution.test_failed\":\"{count} test failed.\"", "\"execution.tests_failed\":\"{count} tests failed.\"", "\"execution.tests_passed\":\"All tests passed.\"", "\"feedback.open\":\"Send feedback via GitHub Issues\"", "\"feedback.context\":\"Context\"",
				"\"editor.syntax\":\"Syntax\"", "\"editor.imports\":\"Imports\"", "\"editor.run\":\"Run\"", "\"editor.kill\":\"Kill\"", "\"editor.format\":\"Format\"", "\"editor.reset\":\"Reset\"",
			},
		},
		{
			locale: "de-DE",
			want: []string{
				"\"tour.list_heading\":\"Willkommen zu einer Tour durch Go\"", "\"toc.title\":\"Inhaltsverzeichnis\"", "\"execution.waiting\":\"Warten auf den Remote-Server …\"", "\"execution.vet_failed\":\"Ausführung von go vet fehlgeschlagen.\"", "\"execution.build_failed\":\"Ausführung von go build fehlgeschlagen.\"", "\"execution.communication_error\":\"Fehler bei der Kommunikation mit dem Remote-Server.\"", "\"execution.test_failed\":\"{count} Test fehlgeschlagen.\"", "\"execution.tests_failed\":\"{count} Tests fehlgeschlagen.\"", "\"execution.tests_passed\":\"Alle Tests bestanden.\"", "\"feedback.context\":\"Kontext\"",
				"\"editor.syntax\":\"Syntaxhervorhebung\"", "\"editor.imports\":\"Importe\"", "\"editor.on\":\"Ein\"", "\"editor.off\":\"Aus\"", "\"editor.run\":\"Ausführen\"", "\"editor.kill\":\"Stoppen\"", "\"editor.format\":\"Formatieren\"", "\"editor.reset\":\"Zurücksetzen\"",
			},
			absent: []string{
				"\"tour.list_heading\":\"Welcome to a tour of Go\"", "\"toc.title\":\"Table of Contents\"", "\"execution.waiting\":\"Waiting for remote server...\"", "\"execution.exited\":\"Program exited.\"", "\"execution.vet_failed\":\"Go vet failed.\"", "\"execution.build_failed\":\"Go build failed.\"", "\"execution.communication_error\":\"Error communicating with remote server.\"", "\"execution.test_failed\":\"{count} test failed.\"", "\"execution.tests_failed\":\"{count} tests failed.\"", "\"execution.tests_passed\":\"All tests passed.\"", "\"feedback.open\":\"Send feedback via GitHub Issues\"", "\"feedback.context\":\"Context\"",
				"\"editor.syntax\":\"Syntax\"", "\"editor.imports\":\"Imports\"", "\"editor.on\":\"On\"", "\"editor.off\":\"Off\"", "\"editor.run\":\"Run\"", "\"editor.kill\":\"Kill\"", "\"editor.format\":\"Format\"", "\"editor.reset\":\"Reset\"",
			},
		},
		{
			locale: "en",
			want: []string{
				"\"tour.list_heading\":\"Welcome to a tour of Go\"", "\"toc.title\":\"Table of Contents\"", "\"execution.waiting\":\"Waiting for remote server...\"", "\"execution.exited\":\"Program exited.\"", "\"execution.vet_failed\":\"Go vet failed.\"", "\"execution.build_failed\":\"Go build failed.\"", "\"execution.communication_error\":\"Error communicating with remote server.\"", "\"execution.test_failed\":\"{count} test failed.\"", "\"execution.tests_failed\":\"{count} tests failed.\"", "\"execution.tests_passed\":\"All tests passed.\"", "\"feedback.open\":\"Send feedback via GitHub Issues\"", "\"feedback.context\":\"Context\"",
				"\"editor.syntax\":\"Syntax\"", "\"editor.imports\":\"Imports\"", "\"editor.run\":\"Run\"", "\"editor.kill\":\"Kill\"", "\"editor.format\":\"Format\"", "\"editor.reset\":\"Reset\"",
			},
		},
		{
			locale: "zh-CN",
			want: []string{
				"\"tour.list_heading\":\"欢迎来到 Go 语言之旅\"", "\"toc.title\":\"目录\"", "\"execution.waiting\":\"正在等待远程服务器……\"", "\"execution.vet_failed\":\"Go vet 检查失败。\"", "\"execution.build_failed\":\"Go 构建失败。\"", "\"execution.communication_error\":\"与远程服务器通信时出错。\"", "\"execution.test_failed\":\"{count} 个测试失败。\"", "\"execution.tests_failed\":\"{count} 个测试失败。\"", "\"execution.tests_passed\":\"所有测试均已通过。\"", "\"feedback.context\":\"上下文\"",
				"\"editor.syntax\":\"语法高亮\"", "\"editor.imports\":\"导入\"", "\"editor.on\":\"开启\"", "\"editor.off\":\"关闭\"", "\"editor.run\":\"运行\"", "\"editor.kill\":\"终止\"", "\"editor.format\":\"格式化\"", "\"editor.reset\":\"重置\"",
			},
			absent: []string{
				"\"tour.list_heading\":\"Welcome to a tour of Go\"", "\"toc.title\":\"Table of Contents\"", "\"execution.waiting\":\"Waiting for remote server...\"", "\"execution.exited\":\"Program exited.\"", "\"execution.vet_failed\":\"Go vet failed.\"", "\"execution.build_failed\":\"Go build failed.\"", "\"execution.communication_error\":\"Error communicating with remote server.\"", "\"execution.test_failed\":\"{count} test failed.\"", "\"execution.tests_failed\":\"{count} tests failed.\"", "\"execution.tests_passed\":\"All tests passed.\"", "\"feedback.open\":\"Send feedback via GitHub Issues\"", "\"feedback.context\":\"Context\"",
				"\"editor.syntax\":\"Syntax\"", "\"editor.imports\":\"Imports\"", "\"editor.run\":\"Run\"", "\"editor.kill\":\"Kill\"", "\"editor.format\":\"Format\"", "\"editor.reset\":\"Reset\"",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.locale, func(t *testing.T) {
			catalog, err := ui.Load(test.locale)
			if err != nil {
				t.Fatal(err)
			}
			mux := http.NewServeMux()
			if err := initScript(mux, "", "SocketTransport", "", catalog, map[string]string{}, false); err != nil {
				t.Fatal(err)
			}
			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/tour/script.js", nil))
			if recorder.Code != http.StatusOK {
				t.Fatalf("GET /tour/script.js: status %d", recorder.Code)
			}
			text := recorder.Body.String()
			for _, key := range []string{"execution.exited", "execution.exited_with_status", "execution.timed_out", "navigation.previous_page", "navigation.next_page", "feedback.open"} {
				message, err := catalog.Plain(key)
				if err != nil {
					t.Fatal(err)
				}
				encoded, err := json.Marshal(message)
				if err != nil || !strings.Contains(text, `"`+key+`":`+string(encoded)) {
					t.Errorf("bootstrap does not contain catalog message %q", key)
				}
			}
			for _, want := range test.want {
				if !strings.Contains(text, want) {
					t.Errorf("bootstrap for %s does not contain %q", test.locale, want)
				}
			}
			for _, absent := range test.absent {
				if strings.Contains(text, absent) {
					t.Errorf("bootstrap for %s unexpectedly contains %q", test.locale, absent)
				}
			}
		})
	}
}

func checkJSRouteMetadataUsesLocaleRegistryOrigins(t *testing.T) {
	for _, test := range []struct {
		locale string
		origin string
		title  string
	}{
		{"zh-CN", "https://go-dev.shuijingwanwq.com", "Go 语言之旅"},
		{"fr-FR", "https://fr-go-dev.shuijingwanwq.com", "Un tour de Go"},
		{"de-DE", "https://de-go-dev.shuijingwanwq.com", "Eine Tour durch Go"},
		{"ja-JP", "https://ja-go-dev.shuijingwanwq.com", "Go 言語ツアー"},
		{"ko-KR", "https://ko-go-dev.shuijingwanwq.com", "Go 언어 투어"},
	} {
		t.Run(test.locale, func(t *testing.T) {
			catalog, err := ui.Load(test.locale)
			if err != nil {
				t.Fatal(err)
			}
			bootstrap, err := jsSEOBootstrap(catalog, map[string]string{}, false)
			if err != nil {
				t.Fatal(err)
			}
			text := string(bootstrap)
			for _, want := range []string{`window.__tourSEO = `, `"origin":"` + test.origin + `"`, `"siteTitle":"` + test.title + `"`, `"courseMetadataRequired":false`} {
				if !strings.Contains(text, want) {
					t.Errorf("SEO bootstrap for %s is missing %q: %s", test.locale, want, text)
				}
			}
		})
	}

	controllers, err := fs.ReadFile(contentTour, "tour/static/js/controllers.js")
	if err != nil {
		t.Fatal(err)
	}
	services, err := fs.ReadFile(contentTour, "tour/static/js/services.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"seo.page(l, page", "seo.list()"} {
		if !strings.Contains(string(controllers), want) {
			t.Errorf("controllers.js is missing SPA metadata update %q", want)
		}
	}
	for _, want := range []string{`doc.title = page.Title`, `link[rel="canonical"]`, `meta[name="description"]`, `data-tour-rendered-route`} {
		if !strings.Contains(string(services), want) {
			t.Errorf("services.js is missing route metadata behavior %q", want)
		}
	}
}

func TestLocalPlaygroundConfigurationKeepsRelativeHTTPEndpoints(t *testing.T) {
	catalog, err := ui.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	if err := initScript(mux, "ws://127.0.0.1:3999/socket", "SocketTransport", "", catalog, map[string]string{}, false); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/tour/script.js", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /tour/script.js: status %d", recorder.Code)
	}
	text := recorder.Body.String()
	for _, want := range []string{
		`window.transport = SocketTransport();`,
		`window.socketAddr = "ws://127.0.0.1:3999/socket";`,
		`window.playgroundBaseURL = "";`,
		`$.ajax(playgroundURL('/_/compile?backend='`,
		`$.ajax(playgroundURL('/_/fmt?backend='`,
		`$http.post(playgroundURL('/_/fmt')`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("local script does not contain %q", want)
		}
	}
	if strings.Contains(text, productionPlaygroundBaseURL) {
		t.Fatalf("local script contains production Playground URL")
	}
}

func TestPlaygroundBaseURLIsJavaScriptStringEscaped(t *testing.T) {
	catalog, err := ui.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	baseURL := `https://example.test/";alert(1)//</script>`
	if err := initScript(mux, "", "HTTPTransport", baseURL, catalog, map[string]string{}, false); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/tour/script.js", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /tour/script.js: status %d", recorder.Code)
	}
	text := recorder.Body.String()
	if strings.Contains(text, `window.playgroundBaseURL = "https://example.test/";alert(1)//</script>";`) {
		t.Fatal("Playground base URL was injected without JavaScript escaping")
	}
	encoded, err := json.Marshal(baseURL)
	if err != nil {
		t.Fatal(err)
	}
	want := "window.playgroundBaseURL = " + string(encoded) + ";"
	if !strings.Contains(text, want) {
		t.Fatalf("escaped Playground base URL missing from script")
	}
}

func TestPlaygroundUsesBootstrappedExitedMessage(t *testing.T) {
	data, err := fs.ReadFile(contentTour, "js/playground.js")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, `window.__tourUIMessages['execution.exited']`) {
		t.Fatal("playground does not read execution.exited from the shared UI messages")
	}
	if strings.Contains(text, "Program exited") {
		t.Fatal("playground still hard-codes Program exited")
	}
	httpTransportStart := strings.Index(text, "function HTTPTransport")
	socketTransportStart := strings.Index(text, "function SocketTransport")
	if httpTransportStart < 0 || socketTransportStart < 0 || socketTransportStart <= httpTransportStart {
		t.Fatal("playground does not contain the expected HTTPTransport boundary")
	}
	httpTransport := text[httpTransportStart:socketTransportStart]
	for _, unwanted := range []string{`Body: 'status ' + status`, `Body: 'killed'`} {
		if strings.Contains(httpTransport, unwanted) {
			t.Errorf("HTTPTransport still generates user-visible English end reason %q", unwanted)
		}
	}
	for _, want := range []string{`output({ Kind: 'end', Body: String(status) });`, `output({ Kind: 'end', TimedOut: true });`, `output({ Kind: 'end' });`} {
		if !strings.Contains(httpTransport, want) {
			t.Errorf("HTTPTransport is missing language-neutral end event %q", want)
		}
	}
	for _, key := range []string{"execution.vet_failed", "execution.build_failed", "execution.communication_error", "execution.test_failed", "execution.tests_failed", "execution.tests_passed"} {
		if !strings.Contains(httpTransport, `window.__tourUIMessages['`+key+`']`) {
			t.Errorf("playground does not read %q from the shared UI messages", key)
		}
	}
	for _, message := range []string{"Go vet failed.", "Go build failed.", "Error communicating with remote server.", "All tests passed.", " test failed."} {
		if strings.Contains(httpTransport, message) {
			t.Errorf("playground still hard-codes runtime message %q", message)
		}
	}
	for _, want := range []string{`'\n' + window.__tourUIMessages['execution.vet_failed'] + '\n\n'`, `testsFailed == 1`, `execution.test_failed`, `execution.tests_failed`} {
		if !strings.Contains(httpTransport, want) {
			t.Errorf("playground changed required runtime formatting or plural branch %q", want)
		}
	}
}

func TestChineseHomeProjectCardUsesTourTitle(t *testing.T) {
	catalog, err := ui.Load("zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	metadata, err := loadSiteMetadata(contentTour)
	if err != nil {
		t.Fatal(err)
	}
	home, err := renderHome(catalog, metadata)
	if err != nil {
		t.Fatal(err)
	}
	text := string(home)
	if !strings.Contains(text, "<h3>Go 语言之旅</h3>") {
		t.Fatal("Chinese homepage project card does not use tour.title")
	}
	if strings.Contains(text, "<h3>A Tour of Go</h3>") {
		t.Fatal("Chinese homepage project card still hard-codes A Tour of Go")
	}
}

func checkRenderHomeUsesLocaleSEOIdentity(t *testing.T) {
	metadata, err := loadSiteMetadata(contentTour)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		locale, description, canonical, otherCanonical string
	}{
		{"zh-CN", "这是一个由社区维护的 Go 官方学习内容翻译项目。简体中文是首个推出的语言版本，项目架构可扩展以支持更多语言和 Go 内容。", "https://go-dev.shuijingwanwq.com/", "https://ja-go-dev.shuijingwanwq.com/"},
		{"fr-FR", "Un projet de traduction maintenu par la communauté pour les contenus pédagogiques officiels de Go. Le chinois simplifié a été la première langue proposée, et la structure peut évoluer pour prendre en charge davantage de langues et de contenus Go.", "https://fr-go-dev.shuijingwanwq.com/", "https://ja-go-dev.shuijingwanwq.com/"},
		{"de-DE", "Ein von der Community betreutes Übersetzungsprojekt für offizielle Go-Lerninhalte. Als erste Sprache wurde vereinfachtes Chinesisch bereitgestellt; die Struktur lässt sich auf weitere Sprachen und Go-Inhalte erweitern.", "https://de-go-dev.shuijingwanwq.com/", "https://ja-go-dev.shuijingwanwq.com/"},
		{"ja-JP", "Go の公式学習コンテンツをコミュニティで翻訳・維持するプロジェクトです。最初に利用できる言語は簡体字中国語で、今後さらに多くの言語や Go コンテンツに対応できる構成になっています。", "https://ja-go-dev.shuijingwanwq.com/", "https://go-dev.shuijingwanwq.com/"},
		{"ko-KR", "Go 공식 학습 콘텐츠를 커뮤니티가 번역하고 관리하는 프로젝트입니다. 첫 제공 언어는 중국어 간체이며, 더 많은 언어와 Go 콘텐츠를 지원할 수 있도록 확장 가능한 구조로 되어 있습니다.", "https://ko-go-dev.shuijingwanwq.com/", "https://go-dev.shuijingwanwq.com/"},
	} {
		t.Run(test.locale, func(t *testing.T) {
			catalog, err := ui.Load(test.locale)
			if err != nil {
				t.Fatal(err)
			}
			home, err := renderHome(catalog, metadata)
			if err != nil {
				t.Fatal(err)
			}
			text := string(home)
			if !strings.Contains(text, `<meta name="description" content="`+test.description+`">`) {
				t.Errorf("homepage description does not use locale UI catalog: %s", text)
			}
			if !strings.Contains(text, `<link rel="canonical" href="`+test.canonical+`">`) || strings.Contains(text, `<link rel="canonical" href="`+test.otherCanonical+`">`) {
				t.Errorf("homepage canonical has wrong locale identity: %s", text)
			}
		})
	}
}

func TestEditorTemplateUsesLocalizedPlainTextBindings(t *testing.T) {
	data, err := fs.ReadFile(contentTour, "tour/static/partials/editor.html")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, binding := range []string{"editorUI.syntax", "editorUI.imports", "editorUI.on", "editorUI.off", "editorUI.run", "editorUI.kill", "editorUI.format", "editorUI.reset"} {
		if !strings.Contains(text, "{{"+binding+"}}") {
			t.Errorf("editor template is missing binding %q", binding)
		}
	}
	for _, literal := range []string{">Syntax<", ">Imports<", ">Run<", ">Kill<", ">Format<", ">Reset<"} {
		if strings.Contains(text, literal) {
			t.Errorf("editor template still hard-codes %q", literal)
		}
	}
}

func TestEditorToggleStateAndLessonPreUseScopedUI(t *testing.T) {
	templateData, err := fs.ReadFile(contentTour, "tour/static/partials/editor.html")
	if err != nil {
		t.Fatal(err)
	}
	templateText := string(templateData)
	for _, want := range []string{
		`ng-show="editor.syntax">{{editorUI.on}}`,
		`ng-hide="editor.syntax">{{editorUI.off}}`,
		`ng-show="editor.imports">{{editorUI.on}}`,
		`ng-hide="editor.imports">{{editorUI.off}}`,
	} {
		if !strings.Contains(templateText, want) {
			t.Errorf("editor template is missing localized toggle expression %q", want)
		}
	}

	cssData, err := fs.ReadFile(contentTour, "tour/static/css/app.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(cssData)
	for _, forbidden := range []string{"content: ' on'", "content: ' off'", "content: \" on\"", "content: \" off\""} {
		if strings.Contains(css, forbidden) {
			t.Errorf("shared CSS still hard-codes state text %q", forbidden)
		}
	}
	mobileStart := strings.Index(css, "@media (max-width: 600px)")
	if mobileStart < 0 {
		t.Fatal("shared CSS has no mobile breakpoint")
	}
	mobileCSS := css[mobileStart:]
	for _, want := range []string{".slide-content pre", "box-sizing: border-box", "max-width: 100%", "white-space: pre-wrap", "overflow-wrap: anywhere"} {
		if !strings.Contains(mobileCSS, want) {
			t.Errorf("lesson pre CSS is missing %q", want)
		}
	}
	if strings.Contains(mobileCSS, ".slide-content pre {\n        overflow-x: auto") {
		t.Error("mobile lesson pre still opts into horizontal scrolling")
	}
	for _, want := range []string{".output > pre {", "box-sizing: border-box", "max-width: 100%", "white-space: pre-wrap", "overflow-wrap: anywhere"} {
		if !strings.Contains(css, want) {
			t.Errorf("shared Playground output CSS is missing %q", want)
		}
	}
}

func TestCourseAdMountFollowsModuleBar(t *testing.T) {
	data, err := fs.ReadFile(contentTour, "tour/static/partials/editor.html")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	mount := `<div ng-if="tourPolicy.tourAdsEnabled" class="go-dev-course-ad" data-go-dev-course-ad course-ad></div>`
	if strings.Count(text, mount) != 1 {
		t.Fatalf("course ad mount count = %d, want 1", strings.Count(text, mount))
	}
	moduleStart := strings.Index(text, `<div class="bar module-bar">`)
	mountStart := strings.Index(text, mount)
	if moduleStart < 0 || mountStart < 0 {
		t.Fatal("course ad mount or module bar is missing")
	}
	moduleEnd := strings.Index(text[moduleStart:], "</div>")
	if moduleEnd < 0 {
		t.Fatal("module bar has no closing tag")
	}
	between := text[moduleStart+moduleEnd+len("</div>") : mountStart]
	if strings.TrimSpace(between) != "" {
		t.Fatalf("course ad mount does not immediately follow module bar: %q", between)
	}
}

func TestCourseAdAssetsUseAngularViewLifecycle(t *testing.T) {
	cssData, err := fs.ReadFile(contentTour, "tour/static/go-dev/course-ad.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(cssData)
	for _, forbidden := range []string{"position: fixed", "position: absolute", "position: sticky", "height:", "min-height:", "vh", "viewport"} {
		if strings.Contains(css, forbidden) {
			t.Errorf("course ad CSS contains forbidden layout behavior %q", forbidden)
		}
	}
	mobileStart := strings.Index(css, "@media (max-width: 600px)")
	if mobileStart < 0 {
		t.Fatal("course ad CSS has no mobile media query")
	}
	mobileCSS := css[mobileStart:]
	if !strings.Contains(mobileCSS, "margin-top: 24px") || strings.Contains(mobileCSS, "margin-top: auto") {
		t.Error("mobile course ad does not keep ordinary document-flow spacing")
	}
	if strings.Contains(css, "max-width: 620px") {
		t.Error("course ad CSS retains the deprecated desktop width cap")
	}
	for _, want := range []string{
		"#left-side > .relative-content",
		"display: flex",
		"flex-direction: column",
		"width: calc(100% - 80px)",
		"margin-top: auto",
		"margin-bottom: 24px",
		".go-dev-course-ad--max-336",
		"max-width: 336px",
		".go-dev-course-ad--max-468",
		"max-width: 468px",
		".go-dev-course-ad--max-728",
		"max-width: 728px",
		"@media (max-width: 600px)",
		"margin-top: 24px",
		`ins.adsbygoogle[data-ad-status="unfilled"]`,
		"display: none !important",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("course ad CSS is missing %q", want)
		}
	}

	jsData, err := fs.ReadFile(contentTour, "tour/static/go-dev/course-ad.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(jsData)
	for _, want := range []string{
		"function removeAdSenseHeightOverrides(element)",
		"function protectLayoutForMount(element)",
		"function stopProtectingLayout(element)",
		"new MutationObserver",
		"attributeFilter: ['style']",
		"element.style.getPropertyValue('height') === 'auto'",
		"element.style.getPropertyValue('min-height') === '0px'",
		"document.createElement('ins')",
		"ad.className = 'adsbygoogle'",
		"data-ad-client', 'ca-pub-8392190980622725'",
		"experimentStorageKey = 'goDevCourseAdExperimentGroup'",
		"{name: 'A', slot: '3362554728', maxWidth: 336}",
		"{name: 'B', slot: '1260537939', maxWidth: 468}",
		"{name: 'C', slot: '4220340824', maxWidth: 728}",
		"{name: 'D', slot: '4728596962'}",
		"Math.floor(Math.random() * experimentGroups.length)",
		"window.sessionStorage.getItem(experimentStorageKey)",
		"window.sessionStorage.setItem(experimentStorageKey, group.name)",
		"data-go-dev-course-ad-group",
		"data-ad-format', 'auto'",
		"data-full-width-responsive', 'true'",
		"function unmount(element)",
		"window.goDevCourseAd",
		"try {",
		"console.warn('course ad request failed', error)",
		"(window.adsbygoogle = window.adsbygoogle || []).push({})",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("course ad JS is missing %q", want)
		}
	}
	for _, forbidden := range []string{"test ad", "googlesyndication", "pagead2", "document.body", "mountall", "mountwithin", "currentmount", "layoutobserver", "setinterval", "settimeout"} {
		if strings.Contains(strings.ToLower(js), forbidden) {
			t.Errorf("course ad JS contains forbidden dependency %q", forbidden)
		}
	}
	if got := strings.Count(js, ".push({})"); got != 1 {
		t.Errorf("course ad JS push count = %d, want 1", got)
	}
	for _, forbidden := range []string{"970", "data-ad-width", "data-ad-height"} {
		if strings.Contains(js, forbidden) {
			t.Errorf("course ad JS contains unsupported experiment behavior %q", forbidden)
		}
	}
	for _, forbidden := range []string{"removeAttribute('style')", `setAttribute('style', '')`} {
		if strings.Contains(js, forbidden) {
			t.Errorf("course ad JS contains broad style cleanup %q", forbidden)
		}
	}
	directivesData, err := fs.ReadFile(contentTour, "tour/static/js/directives.js")
	if err != nil {
		t.Fatal(err)
	}
	directives := string(directivesData)
	for _, want := range []string{"directive('courseAd'", "lifecycle.mount(elm[0])", "scope.$on('$destroy'", "lifecycle.unmount(elm[0])"} {
		if !strings.Contains(directives, want) {
			t.Errorf("course ad directive is missing %q", want)
		}
	}
}

func checkJSModuleBootstrapLocales(t *testing.T) {
	tests := []struct {
		locale string
		want   []string
		absent []string
	}{
		{
			locale: "en",
			want: []string{
				`"mechanics":{"title":"Using the tour","description":"\u003cp\u003eWelcome to a tour of the \u003ca href=\"https://go.dev\"\u003eGo programming language\u003c/a\u003e. The tour covers the most important features of the language, mainly:\u003c/p\u003e"}`,
				`"basics":{"title":"Basics"`, `"methods":{"title":"Methods and interfaces"`, `"generics":{"title":"Generics"`, `"concurrency":{"title":"Concurrency"`,
				"The starting point, learn all the basics of the language.\\u003c/p\\u003e\\u003cp\\u003eDeclaring variables,", "Learn how to define methods on types, how to declare interfaces, and how to put everything together.\\u003c/p\\u003e", "Learn how to use type parameters in Go functions and structs.\\u003c/p\\u003e", "Go provides concurrency features as part of the core language.\\u003c/p\\u003e\\u003cp\\u003eThis module goes over goroutines",
			},
		},
		{
			locale: "zh-CN",
			want: []string{
				`"mechanics":{"title":"使用本教程","description":"\u003cp\u003e欢迎来到 \u003ca href=\"https://go.dev\"\u003eGo 编程语言\u003c/a\u003e之旅。本教程主要介绍该语言最重要的特性：\u003c/p\u003e"}`,
				`"basics":{"title":"基础"`, `"methods":{"title":"方法和接口"`, `"generics":{"title":"泛型"`, `"concurrency":{"title":"并发"`,
				"从这里开始，学习这门语言的基础知识。\\u003c/p\\u003e\\u003cp\\u003e声明变量、调用函数，以及进入下一课前需要了解的一切。", "学习如何为类型定义方法、如何声明接口，以及如何将它们组合起来。\\u003c/p\\u003e", "学习如何在 Go 函数和结构体中使用类型参数。\\u003c/p\\u003e", "Go 在语言层面提供了并发支持。\\u003c/p\\u003e\\u003cp\\u003e本模块介绍 goroutine 和 channel，以及如何使用它们实现不同的并发模式。",
			},
			absent: []string{
				`"mechanics":{"title":"Using the tour"`, `"basics":{"title":"Basics"`, `"methods":{"title":"Methods and interfaces"`, `"generics":{"title":"Generics"`, `"concurrency":{"title":"Concurrency"`,
				"The starting point, learn all the basics of the language.\\u003c/p\\u003e\\u003cp\\u003eDeclaring variables,", "Learn how to define methods on types, how to declare interfaces, and how to put everything together.\\u003c/p\\u003e", "Learn how to use type parameters in Go functions and structs.\\u003c/p\\u003e", "Go provides concurrency features as part of the core language.\\u003c/p\\u003e\\u003cp\\u003eThis module goes over goroutines",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.locale, func(t *testing.T) {
			catalog, err := ui.Load(test.locale)
			if err != nil {
				t.Fatal(err)
			}
			bootstrap, err := jsModuleBootstrap(catalog)
			if err != nil {
				t.Fatal(err)
			}
			text := string(bootstrap)
			for _, want := range test.want {
				if strings.Contains(want, "channel") {
					continue // The Chinese catalog intentionally uses the localized term.
				}
				if !strings.Contains(text, want) {
					t.Errorf("module bootstrap for %s does not contain %q", test.locale, want)
				}
			}
			for _, absent := range test.absent {
				if strings.Contains(text, absent) {
					t.Errorf("module bootstrap for %s unexpectedly contains %q", test.locale, absent)
				}
			}
		})
	}
}

func TestEnglishModuleDescriptionsMatchFrozenValues(t *testing.T) {
	source, err := exec.Command("git", "show", "519cc38:_content/tour/static/js/values.js").Output()
	if err != nil {
		t.Fatalf("read frozen values.js: %v", err)
	}
	catalog, err := ui.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]string{"mechanics": "module.using_tour.description", "basics": "module.basics.description", "methods": "module.methods.description", "generics": "module.generics.description", "concurrency": "module.concurrency.description"}
	entries := regexp.MustCompile(`(?m)^\s*'id': '([^']+)',\n\s*'title': '[^']*',\n\s*'description': '([^']*)',$`).FindAllStringSubmatch(string(source), -1)
	if len(entries) != 5 {
		t.Fatalf("frozen values.js description entries = %d, want 5", len(entries))
	}
	for _, entry := range entries {
		key := keys[entry[1]]
		message, ok := catalog.Messages[key]
		if !ok || message.Kind != "rich" || message.Text != entry[2] {
			t.Errorf("%s does not match frozen rich description", key)
		}
	}
	if !strings.Contains(catalog.Messages["module.using_tour.description"].Text, "https://go.dev") {
		t.Error("frozen mechanics description lost go.dev link")
	}
}

func TestChineseModuleDescriptionsAreRich(t *testing.T) {
	catalog, err := ui.Load("zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"module.using_tour.description":  `<p>欢迎来到 <a href="https://go.dev">Go 编程语言</a>之旅。本教程主要介绍该语言最重要的特性：</p>`,
		"module.basics.description":      `<p>从这里开始，学习这门语言的基础知识。</p><p>声明变量、调用函数，以及进入下一课前需要了解的一切。</p>`,
		"module.methods.description":     `<p>学习如何为类型定义方法、如何声明接口，以及如何将它们组合起来。</p>`,
		"module.generics.description":    `<p>学习如何在 Go 函数和结构体中使用类型参数。</p>`,
		"module.concurrency.description": `<p>Go 在语言层面提供了并发支持。</p><p>本模块介绍 goroutine 和通道，以及如何使用它们实现不同的并发模式。</p>`,
	}
	for key, text := range want {
		message, ok := catalog.Messages[key]
		if !ok || message.Kind != "rich" || message.Text != text {
			t.Errorf("%s = %#v, want rich %q", key, message, text)
		}
	}
}

func TestJSModuleBootstrapRejectsMissingOrNonRichDescription(t *testing.T) {
	catalog, err := ui.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	delete(catalog.Messages, "module.basics.description")
	if _, err := jsModuleBootstrap(catalog); err == nil || !strings.Contains(err.Error(), "is missing") {
		t.Fatalf("missing rich message error = %v", err)
	}

	catalog, err = ui.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	catalog.Messages["module.basics.description"] = ui.Message{Kind: "plain", Text: "Basics"}
	if _, err := jsModuleBootstrap(catalog); err == nil || !strings.Contains(err.Error(), "not rich") {
		t.Fatalf("non-rich message error = %v", err)
	}
}

func TestTableOfContentsNavigationStructure(t *testing.T) {
	data, err := fs.ReadFile(contentTour, "tour/static/js/values.js")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	fragments := []string{
		"'id': 'mechanics',", "'lessons': ['welcome']",
		"'id': 'basics',", "'lessons': ['basics', 'flowcontrol', 'moretypes']",
		"'id': 'methods',", "'lessons': ['methods']",
		"'id': 'generics',", "'lessons': ['generics']",
		"'id': 'concurrency',", "'lessons': ['concurrency']",
	}
	position := 0
	for _, fragment := range fragments {
		next := strings.Index(text[position:], fragment)
		if next < 0 {
			t.Fatalf("tableOfContents is missing %q", fragment)
		}
		position += next + len(fragment)
	}
}

func TestListDescriptionUsesFrozenRichBinding(t *testing.T) {
	data, err := fs.ReadFile(contentTour, "tour/static/partials/list.html")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, `ng-bind-html-unsafe="m.description"`) {
		t.Fatal("list description does not use frozen rich binding")
	}
}

func TestJSI18nBootstrapEscapesJSON(t *testing.T) {
	catalog, err := ui.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	catalog.Messages["feedback.open"] = ui.Message{Kind: "plain", Text: `<>&"`}
	bootstrap, err := jsI18nBootstrap(catalog)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(bootstrap); strings.ContainsAny(got, "<>&") || !strings.Contains(got, `\u003c\u003e\u0026\"`) {
		t.Fatalf("bootstrap does not safely JSON-escape message: %q", got)
	}
}

func TestJSI18nBootstrapRejectsInvalidMessageKind(t *testing.T) {
	catalog, err := ui.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	catalog.Messages["toc.title"] = ui.Message{Kind: "unexpected", Text: "Table of Contents"}
	if _, err := jsI18nBootstrap(catalog); err == nil || !strings.Contains(err.Error(), "not plain") {
		t.Fatalf("jsI18nBootstrap error = %v, want plain-message failure", err)
	}
}

func checkRegisterHandlersLocale(t *testing.T) {
	tests := []struct {
		locale string
		want   string
	}{
		{locale: "de-DE", want: `aria-label="Design wechseln"`},
		{locale: "en", want: `aria-label="Toggle theme"`},
		{locale: "fr-FR", want: `aria-label="Changer de thème"`},
		{locale: "zh-CN", want: `aria-label="切换主题"`},
	}
	for _, test := range tests {
		t.Run(test.locale, func(t *testing.T) {
			if err := RegisterHandlersLocale(http.NewServeMux(), test.locale); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(uiContent), test.want) {
				t.Errorf("HTTPTransport UI for %s does not contain %q", test.locale, test.want)
			}
		})
	}

	if err := RegisterHandlersLocale(http.NewServeMux(), "ja"); err == nil || !strings.Contains(err.Error(), "unknown UI locale") {
		t.Fatalf("RegisterHandlersLocale(ja) error = %v, want unknown locale", err)
	}
}
