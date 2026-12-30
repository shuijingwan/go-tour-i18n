package sitecontent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
	"github.com/shuijingwan/go-tour-i18n/internal/tour/ui"
)

func TestNativeSourceHistoryAndDelta(t *testing.T) {
	repo := repositoryRoot(t)
	// The pre-registration Stage A digest is absent from source history.
	const sha = "9a6e6877cd195144d6121f93cdabd387bdeb35c60a3f1afa9b8f417c7b6dabda"
	current, err := sourceGit(repo, "cat-file", "blob", "01bc6c9b6c7c4ecccc1d6093ad11c1530a5c8648:"+i18n.TourUISourcePath)
	if err != nil {
		t.Fatal(err)
	}
	old, err := previousEnglishUI(repo, sha, current)
	if err != nil || digest(old) != sha {
		t.Fatal(err)
	}
	target, err := sourceGit(repo, "cat-file", "blob", "01bc6c9b6c7c4ecccc1d6093ad11c1530a5c8648:internal/tour/ui/ja-JP.json")
	if err != nil {
		t.Fatal(err)
	}
	p := NativeReplacement{Locale: "ja-JP", Target: "internal/tour/ui/ja-JP.json", Asset: "tour-ui", Prior: digest(target)}
	// Start from the immutable completion rather than manufacturing a new
	// locale identity, language policy or an A decision.
	const epoch = "01bc6c9b6c7c4ecccc1d6093ad11c1530a5c8648:"
	b, err := sourceGit(repo, "cat-file", "blob", epoch+LocalePath(p.Locale))
	if err != nil {
		t.Fatal(err)
	}
	var l Locale
	if err := StrictJSON(b, &l); err != nil {
		t.Fatal(err)
	}
	trusted := t.TempDir()
	for _, c := range l.Packages {
		for _, ref := range c.Evidence {
			if strings.HasPrefix(ref.Path, "data/locale-surface-reviews/") {
				b, err := sourceGit(repo, "cat-file", "blob", epoch+ref.Path)
				if err != nil {
					t.Fatal(err)
				}
				writeFixture(t, trusted, ref.Path, b)
			}
		}
	}
	in, err := p.baseline(trusted, "", &l)
	if err != nil || in.UIEnglishSHA256 != sha {
		t.Fatal("legacy closure", err)
	}
	drift := p
	drift.Prior = digest([]byte("foreign"))
	if _, e := drift.baseline(trusted, "", &l); e == nil {
		t.Fatal("foreign target accepted")
	}
	writeFixture(t, trusted, p.Evidence.Path, []byte("changed"))
	if _, e := p.baseline(trusted, "", &l); e == nil {
		t.Fatal("changed review accepted")
	}
	if err = p.uiInputs(old, current, target); err != nil {
		t.Fatal(err)
	}
	if err = p.selectKeys(); err != nil || len(p.Added) != 5 || len(p.Changed) != 5 || len(p.Removed) != 0 {
		t.Fatal(p.Added, p.Changed, p.Removed, err)
	}
	if ui.ValidateLocalizedBytes(p.Locale, current, target) == nil {
		t.Fatal("missing keys previously passed")
	}
	t.Log("source delta", p.Added, p.Changed)
	root := t.TempDir()
	writeFixture(t, root, sourcestorage.HistoryRoot+sha, []byte("corrupt"))
	if _, err := previousEnglishUI(root, sha, current); err == nil {
		t.Fatal("corrupt history")
	}
	writeFixture(t, root, sourcestorage.HistoryRoot+sha, old)
	if _, err := previousEnglishUI(root, sha, current); err != nil {
		t.Fatal(err)
	}
}

func TestNativeReplacementExactCoverage(t *testing.T) {
	root := t.TempDir()
	seedSiteLanguagePolicyFixture(t, root, "en-GB", "Latin")
	repo := repositoryRoot(t)
	for _, path := range []string{"go.mod", "go.sum", "internal/i18n/glossary.go", "internal/i18n/glossary_context.go", "internal/i18n/glossary_compatibility.go", "internal/i18n/glossary_semantics.go"} {
		writeFixture(t, root, path, mustReadFixture(t, repo, path))
	}
	writeFixture(t, root, "locales/en-GB/glossary.yaml", []byte("locale: en-GB\nmandatory:\n  Go: Go\n"))
	makeUI := func(locale string, m map[string]ui.Message) []byte {
		b, err := json.Marshal(ui.Catalog{Locale: locale, HTMLLang: locale, Messages: m})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	m := map[string]ui.Message{"test.fixed": {Kind: "plain", Text: "Stable"}, "test.removed": {Kind: "plain", Text: "Deleted"}, "test.kind": {Kind: "plain", Text: "Message"}}
	old, prior := makeUI("en", m), makeUI("en-GB", m)
	delete(m, "test.removed")
	m["test.kind"] = ui.Message{Kind: "rich", Text: "<p>Message</p>"}
	m["test.new"] = ui.Message{Kind: "plain", Text: "Status {status}"}
	current := makeUI("en", m)
	writeFixture(t, root, i18n.TourUISourcePath, current)
	p := NativeReplacement{Locale: "en-GB", Asset: "tour-ui", Target: "internal/tour/ui/en-GB.json"}
	if err := p.uiInputs(old, current, prior); err != nil {
		t.Fatal(err)
	}
	if err := p.selectKeys(); err != nil || !slices.Equal(p.Added, []string{"test.new"}) || !slices.Equal(p.Changed, []string{"test.kind"}) || !slices.Equal(p.Removed, []string{"test.removed"}) {
		t.Fatal(p, err)
	}
	if changed, err := p.Validate(root, makeUI("en-GB", m)); err != nil || !changed {
		t.Fatal(changed, err)
	}
	for k, v := range map[string]ui.Message{"test.kind": {Kind: "rich", Text: "Missing tags"}, "test.new": {Kind: "plain", Text: "Status"}, "test.fixed": {Kind: "plain", Text: "Out of scope"}} {
		saved := m[k]
		m[k] = v
		if _, err := p.Validate(root, makeUI("en-GB", m)); err == nil {
			t.Fatal(k)
		}
		m[k] = saved
	}
	if _, err := p.Validate(root, makeUI("fr-FR", m)); err == nil {
		t.Fatal("wrong locale")
	}
	if _, err := os.Stat(filepath.Join(root, p.Target)); !os.IsNotExist(err) {
		t.Fatal("validation installed target")
	}
}

func TestNativeHeaderFieldSelection(t *testing.T) {
	before := map[string]i18n.ArticleMetadata{"a.article": {Article: "a.article", Title: "Heading", Subtitle: "Summary"}}
	p := NativeReplacement{before: articleFields(before), current: articleFields(before)}
	if err := p.selectKeys(); err != nil || p.HasWork() {
		t.Fatal("unchanged header", err)
	}
	p.current["a.article/subtitle"] = ui.Message{Kind: "plain", Text: "Changed"}
	if err := p.selectKeys(); err != nil || !slices.Equal(p.Changed, []string{"a.article/subtitle"}) {
		t.Fatal(p, err)
	}
	if !slices.Equal(articleHeaderLines([]byte("A\nB\nBody")), articleHeaderLines([]byte("A\nB\nNew body"))) {
		t.Fatal("body affected header")
	}
}

func TestNativeReuseBeforeStructured(t *testing.T) {
	root := siteFixture(t, "current-authorization-fresh-fixture")
	seedSiteLanguagePolicyFixture(t, root, "zh-CN", "Latin")
	_, generation := importStructuredFixture(t, root)
	seedNativeStructuredReviewFixture(t, root, generation)
	for _, asset := range []string{"tour-ui", "article-metadata"} {
		p, b, err := PrepareNativeReplacement(root, "zh-CN", asset, "", "", "", nil)
		if err != nil || p.HasWork() || b != nil {
			t.Fatal("unexpected work", asset, err)
		}
	}
	plan, err := PlanStructuredAssets(root, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Expected) == 0 || slices.Contains(plan.Expected, "internal/tour/ui/zh-CN.json") || slices.Contains(plan.Expected, "locales/zh-CN/article-metadata.json") {
		t.Fatal("installed assets incorrectly scheduled", plan.Expected)
	}
}
