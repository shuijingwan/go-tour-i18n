package sitecontent

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// All language/evidence fixtures are synthetic, isolated in t.TempDir. No test
// writes a repository locale, historical artifact or completion record.
func siteFixture(t *testing.T, extraAuthority ...string) string {
	return siteFixtureWithTour(t, nil, extraAuthority...)
}

// Storage retirement exercises a complete pre-adoption Tour. Its source
// files and native indexes must come from the same epoch before the fixture
// builds Global, the SEO descriptions and the corpus.
func siteFixtureWithTour(t *testing.T, frozenTour []string, extraAuthority ...string) string {
	t.Helper()
	src := repositoryRoot(t)
	root := t.TempDir()
	copyFile := func(p string) {
		if p == PageRegistryPath {
			// These fixtures model the immutable pre-adoption 49-Page world.
			// Current 51-Page scheduling is exercised by membership fixtures.
			m, err := readPackageMembership(src)
			if err != nil {
				t.Fatal(err)
			}
			if m != nil {
				b, err := readRegular(src, m.PreviousRegistry.Path)
				if err != nil {
					t.Fatal(err)
				}
				writeFixture(t, root, p, b)
				return
			}
		}
		if p == SnapshotPath {
			// Isolated legacy fixtures keep their original ZIP-backed reader.
			// The repository supplies the unchanged encoding from adopted bytes.
			b, err := ReadSourceSnapshot(src)
			if err != nil {
				t.Fatal(err)
			}
			writeFixture(t, root, p, b)
			return
		}
		// Declared authority paths are repository-relative regular files; reject
		// symlinks/unsafe paths instead of widening the list to ad-hoc directories.
		b, err := readRegular(src, p)
		if err != nil {
			t.Fatal(err)
		}
		st, err := os.Stat(filepath.Join(src, p))
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, p, b)
		if err := os.Chmod(filepath.Join(root, p), st.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
	}
	freshCurrent, syntheticPages := false, false
	for _, p := range extraAuthority {
		freshCurrent = freshCurrent || p == "current-authorization-fresh-fixture"
		syntheticPages = syntheticPages || p == "synthetic-learn-pages"
	}
	if freshCurrent {
		// A fresh synthetic campaign has its own current corpus/Review, not
		// the real locale's applied successor/mutable completion history.
		for _, dir := range []string{"internal/i18n", "internal/sitecontent", "internal/languageaudit", "internal/languageview"} {
			if err := filepath.WalkDir(filepath.Join(src, dir), func(p string, d fs.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if d.IsDir() {
					return nil
				}
				if strings.HasSuffix(p, "_test.go") {
					return nil
				}
				rel, err := filepath.Rel(src, p)
				if err != nil {
					return err
				}
				copyFile(filepath.ToSlash(rel))
				return nil
			}); err != nil {
				t.Fatal(err)
			}
		}
		copyFile("go.mod")
		copyFile("go.sum")
	}
	if err := filepath.WalkDir(filepath.Join(src, "_content/tour"), func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() {
			rel, e := filepath.Rel(src, p)
			if e != nil {
				return e
			}
			copyFile(filepath.ToSlash(rel))
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, p := range append(append(append([]string{}, PackageAuthorities...), StructuredSemanticAuthorities...), structuredTransportContract, GlobalPath, SnapshotPath, "UPSTREAM_MANIFEST.tsv", "data/tour-pages.tsv", "data/tour-conditional-pages.tsv", "data/tour-examples.tsv", "production/identity.json", "locales/zh-CN/locale.json", "docs/LOCALE_SURFACE_REVIEW.md", "data/site-shell/home.html", "data/site-shell/translation.html") {
		copyFile(p)
	}
	for _, p := range []string{PageRegistryPath, i18n.GlossaryCorpusPath, "internal/tour/ui/en.json", "data/course-seo/source-descriptions.json", "docs/NEW_LOCALE_RUNBOOK.md", "docs/TERMINOLOGY_GUIDE.md", "docs/TRANSLATION_TERMINOLOGY.md", "internal/tour/project.go", "internal/tour/languages.go", "internal/tourpolicy/policy.go"} {
		if freshCurrent && p == i18n.GlossaryCorpusPath {
			continue
		}
		copyFile(p)
	}
	for _, p := range []string{"data/terminology-discovery-sources.json", "data/terminology-discovery-sources.zip"} {
		if freshCurrent {
			continue
		}
		if _, err := os.Stat(filepath.Join(src, p)); err == nil {
			copyFile(p)
		}
	}
	for _, p := range extraAuthority {
		if p == "current-authorization-fresh-fixture" || p == "synthetic-learn-pages" {
			continue
		}
		copyFile(p)
	}
	copyFile("docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md")
	copyFile("docs/SURFACE_REVISION_TRANSPORT.md")
	copyFile("docs/LANGUAGE_DEFECT_EXHAUSTION.md")
	if len(frozenTour) != 0 {
		installLegacyFrozenSourceFixture(t, root, frozenTour...)
		for name, sha := range map[string]string{
			"UPSTREAM_MANIFEST.tsv":  "352ee34ffab0fa6ea547d8b62a60eac135d52e9202e65c283020a5b49e38637c",
			"data/tour-pages.tsv":    "fa4a5f686f6fcaba445bd40e787b3952bdd5d171ec30241b7a2fb6ce92c575a5",
			"data/tour-examples.tsv": "5059239ff70565ec46225e21a2950151f5588251502a790fd61a21b63bcf7975",
		} {
			b, err := readRegularReference(src, Reference{"data/site-source-history/" + sha, sha})
			if err != nil {
				t.Fatal(err)
			}
			writeFixture(t, root, name, b)
		}
	}
	if freshCurrent {
		// A fresh synthetic campaign deliberately combines its original
		// registered Learn fixture with the repository's current native Tour.
		// Build that fixture's own complete source inventory; never reuse the
		// pre-successor Global identity for a different set of source bytes.
		snapshot, err := ReadSourceSnapshot(root)
		if err != nil {
			t.Fatal(err)
		}
		if syntheticPages {
			snapshot = syntheticLearnSnapshot(t, root, snapshot)
			writeFixture(t, root, SnapshotPath, snapshot)
		}
		global, err := BuildGlobal(root, snapshot)
		if err != nil {
			t.Fatal(err)
		}
		globalBytes, err := Encode(global)
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, GlobalPath, globalBytes)
		// Canonical SEO descriptions are another source-owned input of this
		// synthetic corpus. Rebind the fixture's unchanged descriptions to
		// the current Tour inventory using the normal assembler.
		const sourceSEO = "data/course-seo/source-descriptions.json"
		var seo i18n.CourseSourceDescriptions
		oldSEO, err := readRegular(root, sourceSEO)
		if err != nil {
			t.Fatal(err)
		}
		if err := StrictJSON(oldSEO, &seo); err != nil {
			t.Fatal(err)
		}
		descriptions := make([]map[string]string, 0, len(seo.Pages))
		for _, page := range seo.Pages {
			descriptions = append(descriptions, map[string]string{"page_id": page.PageID, "description": page.Description})
		}
		input, err := Encode(map[string]any{"pages": descriptions})
		if err != nil {
			t.Fatal(err)
		}
		catalog, err := i18n.BuildSourceCatalog(root)
		if err != nil {
			t.Fatal(err)
		}
		seoBytes, err := i18n.AssembleCourseSourceDescriptions(catalog, i18n.CourseSourceDescriptionAssemblyOptions{Provider: "engineering-fixture", Model: "engineering-fixture", GeneratedAt: "2026-01-01T00:00:00Z", Descriptions: input})
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, sourceSEO, seoBytes)
		g, err := LoadCurrent(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, pkg := range []string{"site-v2-shell", "learn-docs-v1"} {
			_, raw, err := PackageDocuments(root, g, pkg)
			if err != nil {
				t.Fatal(err)
			}
			for p, b := range raw {
				writeFixture(t, root, p, b)
			}
		}
		corpus, err := BuildUnifiedCorpus(root)
		if err != nil {
			t.Fatal(err)
		}
		b, err := Encode(corpus)
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, i18n.GlossaryCorpusPath, b)
	}
	writeFixture(t, root, "locales/zh-CN/glossary.yaml", []byte("locale: zh-CN\nmandatory:\n  synthetic-test-term: 测试术语\n"))
	if _, _, err := i18n.RecordGlossaryReview(root, "zh-CN", "fixture-glossary-1", "independent-fixture-reviewer", "passed", nil); err != nil {
		t.Fatal(err)
	}
	bundle, _, err := i18n.ExportUnifiedGlossaryBundle(root, "zh-CN", "reviewer")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := i18n.RecordUnifiedGlossaryReview(root, bundle, "synthetic-unified-review", "synthetic-independent-reviewer", "synthetic-generation", "passed", nil); err != nil {
		t.Fatal(err)
	}
	b, _ := Encode(Locale{Schema: LocaleSchema, Locale: "zh-CN", Packages: []Completion{}})
	writeFixture(t, root, LocalePath("zh-CN"), b)
	return root
}

// Composition tests need a complete, independently generated Page package.
// Use fresh sample prose at the registered Page coordinates, keeping the
// source data, redirects and contract dependencies of the isolated fixture.
// This ZIP is an input to a new fixture, never a historical source proof.
func syntheticLearnSnapshot(t *testing.T, root string, snapshot []byte) []byte {
	t.Helper()
	var registry PageRegistry
	if err := StrictJSON(mustReadFixture(t, root, PageRegistryPath), &registry); err != nil {
		t.Fatal(err)
	}
	pages := make(map[string][]byte)
	for _, page := range registry.Pages {
		title := fmt.Sprintf("Sample lesson %d", page.Index)
		body := fmt.Sprintf("<!--{\"Title\": %q}-->\n\nRead the sample lesson.\n", title)
		if filepath.Ext(page.Path) == ".html" {
			body = fmt.Sprintf("<!--{\"Title\": %q}-->\n<p>Read the sample lesson.</p>\n", title)
		}
		pages[page.Path] = []byte(body)
	}
	source, err := zip.NewReader(bytes.NewReader(snapshot), int64(len(snapshot)))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for _, f := range source.File {
		b, ok := pages[f.Name]
		if !ok {
			b, err = fs.ReadFile(source, f.Name)
			if err != nil {
				t.Fatal(err)
			}
		}
		header := &zip.FileHeader{Name: f.Name, Method: zip.Deflate}
		header.SetMode(0644)
		w, err := z.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(b); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func writeFixture(t *testing.T, root, p string, b []byte) {
	t.Helper()
	name := filepath.Join(root, p)
	if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, b, 0644); err != nil {
		t.Fatal(err)
	}
}
func TestSiteFoundationStrictEvidence(t *testing.T) {
	root := t.TempDir()
	var out Output
	for _, raw := range []string{`{"schema":"x","unknown":1}`, `{"Schema":"x"}`, `{"schema":null}`, `{"schema":"x","schema":"y"}`, `{"targets":[{"id":"a","id":"b"}]}`, `{} {}`} {
		if StrictJSON([]byte(raw), &out) == nil {
			t.Fatal("accepted strict violation")
		}
	}
	if err := SaveArtifact(root, "../escape", []byte("x")); err == nil {
		t.Fatal("traversal")
	}
	writeFixture(t, root, "regular/a", []byte("x"))
	if err := os.Symlink(filepath.Join(root, "regular"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadArtifact(root, "link/a"); err == nil {
		t.Fatal("symlink read")
	}
	if err := SaveArtifact(root, "link/b", []byte("x")); err == nil {
		t.Fatal("symlink write")
	}
	if err := readReference(root, Reference{"regular/a", strings.Repeat("0", 64)}, &out); err == nil {
		t.Fatal("hash mismatch")
	}
	if err := SaveArtifact(root, "regular/a", []byte("different")); err == nil {
		t.Fatal("overwrite")
	}
	if err := SaveArtifact(root, "regular/a", []byte("x")); err != nil {
		t.Fatal("idempotence", err)
	}
}

func TestSiteGenerationModelProvenance(t *testing.T) {
	for _, tc := range []struct {
		provider, model string
		allowed         bool
	}{
		{"chatgpt", "gpt-6.2-sol-high", true},
		{"codex", "gpt-6.2-sol-high", true},
		{"codex", i18n.FormalCodexExtraHighModel, true},
		{"chatgpt", i18n.FormalCodexExtraHighModel, false},
		{"codex", "gpt-6.2-sol", false},
		{"codex", "", false},
		{"chatgpt", "gpt-5.6-sol-high", true},
		{"codex", "gpt-5.6-sol-high", true},
		{"chatgpt", "gpt-6-luna-high", false},
		{"codex", "gpt-6-luna-high", false},
		{"codex", "unknown", false},
		{"other", "gpt-6.2-sol-high", false},
	} {
		t.Run(tc.provider+"/"+tc.model, func(t *testing.T) {
			p := Provenance{Provider: tc.provider, Model: tc.model, Session: "synthetic-generation", GeneratedAt: "2026-12-13T00:00:00Z"}
			if err := validateProvenance(p); (err == nil) != tc.allowed {
				t.Fatal("unexpected normal Generation model acceptance", err)
			}
			p.GeneratedAt = ""
			sha := strings.Repeat("a", 64)
			evidence := StructuredTimestampEvidence{
				Schema: StructuredTimestampRecoverySchema + "/generation-evidence", Status: "unavailable",
				Declaration: timestampUnavailableDeclaration, Provenance: p,
				BundleSHA: sha, BundleIdentity: sha, OutputSHA: sha, OutputZIPSHA: sha,
			}
			if err := validateTimestampEvidence(evidence); (err == nil) != tc.allowed {
				t.Fatal("unexpected timestamp-loss model acceptance", err)
			}
		})
	}
}
