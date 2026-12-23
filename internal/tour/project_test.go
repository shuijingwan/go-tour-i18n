// Copyright 2026 The go-tour-i18n Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tour

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestLoadSiteMetadataDistinguishesDevelopmentAndProduction(t *testing.T) {
	const fields = `"locale":"zh-CN","upstream_commit":"` + FrozenUpstreamCommit + `","upstream_commit_time":"` + FrozenUpstreamCommitTime + `","pages":103,"articles":7`
	tests := []struct {
		name    string
		json    string
		wantDev bool
		wantErr string
	}{
		{"development", `{"development":true,` + fields + `}`, true, ""},
		{"production", `{"published_at":"2026-08-12T07:23:34Z",` + fields + `}`, false, ""},
		{"development with publication", `{"development":true,"published_at":"2026-08-12T07:23:34Z",` + fields + `}`, false, "must not contain published_at"},
		{"production without publication", `{` + fields + `}`, false, "invalid site metadata published_at"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			metadata, err := loadSiteMetadata(fstest.MapFS{"tour/site-metadata.json": {Data: []byte(test.json)}})
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("loadSiteMetadata error = %v, want %q", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if metadata.Development != test.wantDev {
				t.Fatalf("Development = %t, want %t", metadata.Development, test.wantDev)
			}
		})
	}
}

func TestWriteSiteMetadataRejectsDevelopmentMetadata(t *testing.T) {
	metadata := SiteMetadata{
		Development:        true,
		Locale:             "zh-CN",
		UpstreamCommit:     FrozenUpstreamCommit,
		UpstreamCommitTime: FrozenUpstreamCommitTime,
		Pages:              103,
		Articles:           7,
	}
	contentDir := t.TempDir()
	if err := WriteSiteMetadata(contentDir, metadata); err == nil {
		t.Fatal("WriteSiteMetadata accepted development metadata")
	}
	if _, err := os.Stat(filepath.Join(contentDir, "tour", "site-metadata.json")); !os.IsNotExist(err) {
		t.Fatalf("development metadata file exists or unexpected stat error: %v", err)
	}
}

func TestAdoptedSiteMetadataRoundTrip(t *testing.T) {
	const successor = "fda1870763c2d1c14862ea4943971afb20251f11"
	for _, commit := range []string{FrozenUpstreamCommit, successor} {
		t.Run(commit[:8], func(t *testing.T) {
			commitTime, err := UpstreamCommitTime(commit)
			if err != nil {
				t.Fatal(err)
			}
			m := SiteMetadata{Locale: "zh-CN", PublishedAt: "2026-12-20T12:00:00Z",
				UpstreamCommit: commit, UpstreamCommitTime: commitTime, Pages: 103, Articles: 7}
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "tour"), 0755); err != nil {
				t.Fatal(err)
			}
			if err := WriteSiteMetadata(dir, m); err != nil {
				t.Fatal(err)
			}
			if got, err := loadSiteMetadata(os.DirFS(dir)); err != nil || got != m {
				t.Fatalf("read sealed metadata: %+v %v", got, err)
			}
			bad := m
			bad.UpstreamCommitTime = "2026-12-20T00:00:00Z"
			if err := WriteSiteMetadata(dir, bad); err == nil {
				t.Fatal("accepted incorrect upstream timestamp")
			}
			bad = m
			bad.UpstreamCommit = strings.Repeat("f", 40)
			if err := WriteSiteMetadata(dir, bad); err == nil {
				t.Fatal("accepted unknown upstream commit")
			}
		})
	}
}

func TestSiteMetadataTimesAreLocaleAware(t *testing.T) {
	metadata := SiteMetadata{UpstreamCommitTime: "2026-08-20T05:56:11Z"}
	for locale, want := range map[string]string{
		"pt-BR": "2026-08-20 02:56:11 (horário local)",
		"zh-CN": "2026-08-20 13:56:11（北京时间）",
		"de-DE": "2026-08-20 07:56:11 (Ortszeit)",
		"es-ES": "2026-08-20 07:56:11 (hora local)",
		"fr-FR": "2026-08-20 07:56:11 (heure locale)",
		"hi-IN": "2026-08-20 11:26:11 (स्थानीय समय)",
		"id-ID": "2026-08-20 12:56:11 (waktu setempat)",
		"it-IT": "2026-08-20 07:56:11 (ora locale)",
		"ja-JP": "2026-08-20 14:56:11（日本時間）",
		"ko-KR": "2026-08-20 14:56:11 (한국 표준시)",
		"nl-NL": "2026-08-20 07:56:11 (lokale tijd)",
		"pl-PL": "2026-08-20 07:56:11 (czas lokalny)",
		"sv-SE": "2026-08-20 07:56:11 (lokal tid)",
		"th-TH": "2026-08-20 12:56:11 (เวลาท้องถิ่น)",
		"tr-TR": "2026-08-20 08:56:11 (yerel saat)",
		"vi-VN": "2026-08-20 12:56:11 (giờ địa phương)",
		"zh-TW": "2026-08-20 13:56:11（台灣時間）",
	} {
		got, err := metadata.UpstreamCommitTimeFor(localeProfiles[locale])
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("UpstreamCommitTimeFor(%s) = %q, want %q", locale, got, want)
		}
	}
}

func TestSpanishSiteTimeObservesDaylightSavingTime(t *testing.T) {
	for _, test := range []struct {
		name, source, want string
	}{
		{"winter", "2026-01-15T12:00:00Z", "2026-01-15 13:00:00 (hora local)"},
		{"summer", "2026-07-15T12:00:00Z", "2026-07-15 14:00:00 (hora local)"},
	} {
		t.Run(test.name, func(t *testing.T) {
			metadata := SiteMetadata{UpstreamCommitTime: test.source}
			got, err := metadata.UpstreamCommitTimeFor(localeProfiles["es-ES"])
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("UpstreamCommitTimeFor(es-ES) = %q, want %q", got, test.want)
			}
		})
	}
}

func TestFrenchSiteTimeObservesDaylightSavingTime(t *testing.T) {
	for _, test := range []struct {
		name, source, want string
	}{
		{"winter", "2026-01-15T12:00:00Z", "2026-01-15 13:00:00 (heure locale)"},
		{"summer", "2026-07-15T12:00:00Z", "2026-07-15 14:00:00 (heure locale)"},
	} {
		t.Run(test.name, func(t *testing.T) {
			metadata := SiteMetadata{UpstreamCommitTime: test.source}
			got, err := metadata.UpstreamCommitTimeFor(localeProfiles["fr-FR"])
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("UpstreamCommitTimeFor(fr-FR) = %q, want %q", got, test.want)
			}
		})
	}
}

func TestGermanSiteTimeObservesDaylightSavingTime(t *testing.T) {
	for _, test := range []struct {
		name, source, want string
	}{
		{"winter", "2026-01-15T12:00:00Z", "2026-01-15 13:00:00 (Ortszeit)"},
		{"summer", "2026-07-15T12:00:00Z", "2026-07-15 14:00:00 (Ortszeit)"},
	} {
		t.Run(test.name, func(t *testing.T) {
			metadata := SiteMetadata{UpstreamCommitTime: test.source}
			got, err := metadata.UpstreamCommitTimeFor(localeProfiles["de-DE"])
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("UpstreamCommitTimeFor(de-DE) = %q, want %q", got, test.want)
			}
		})
	}
}

func TestDutchSiteTimeObservesDaylightSavingTime(t *testing.T) {
	for _, test := range []struct {
		name, source, want string
	}{
		{"winter", "2026-01-15T12:00:00Z", "2026-01-15 13:00:00 (lokale tijd)"},
		{"summer", "2026-07-15T12:00:00Z", "2026-07-15 14:00:00 (lokale tijd)"},
	} {
		t.Run(test.name, func(t *testing.T) {
			metadata := SiteMetadata{UpstreamCommitTime: test.source}
			got, err := metadata.UpstreamCommitTimeFor(localeProfiles["nl-NL"])
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("UpstreamCommitTimeFor(nl-NL) = %q, want %q", got, test.want)
			}
		})
	}
}
