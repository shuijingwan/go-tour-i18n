package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

func TestPackagePageSEONormalGenerationRefreshAndRevision(t *testing.T) {
	root, tour, predecessor := courseV1MaintenanceFixture(t)
	copyBundleAuthority(t, root, []string{"docs/PAGE_SEO.md"})
	tourPath := filepath.Join(root, courseMetadataRelativePath(predecessor.Locale))
	tourBytes, err := os.ReadFile(tourPath)
	if err != nil {
		t.Fatal(err)
	}
	pages := append([]Page(nil), tour.Pages...)
	targets := map[string][]byte{}
	for i := range pages {
		pages[i].Route = "/doc" + pages[i].Route
		targets[pages[i].ID] = append([]byte("Accepted Page target: "), pages[i].Source...)
	}
	basePath := "base-page-seo.json"
	catalog, err := NewPackagePageSEOCatalog("learn-docs-v1", predecessor.Locale, basePath, pages, targets)
	if err != nil {
		t.Fatal(err)
	}
	options := CourseMetadataAssemblyOptions{SchemaVersion: 2, Locale: predecessor.Locale, Provider: "chatgpt", Model: FormalGenerationModel, GeneratedAt: "2026-12-13T00:00:00Z", Descriptions: marshalCourseDescriptions(t, catalog)}
	source, err := AssembleCourseSourceDescriptions(catalog, CourseSourceDescriptionAssemblyOptions{Provider: options.Provider, Model: options.Model, GeneratedAt: options.GeneratedAt, Descriptions: options.Descriptions})
	if err != nil {
		t.Fatal(err)
	}
	sourcePath := filepath.Join(root, PackageSEOSourcePath(catalog))
	if err := os.MkdirAll(filepath.Dir(sourcePath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sourcePath, source, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := AssembleCourseMetadata(root, catalog, options); err == nil {
		t.Fatal("unreviewed shared English description accepted")
	}
	writeCourseSourceDescriptionReview(t, root, catalog, "independent-page-seo")
	outsidePolicy := options
	outsidePolicy.Provider, outsidePolicy.Model = "codex", PreviousCodexGenerationModel
	if _, err := AssembleCourseMetadata(root, catalog, outsidePolicy); err == nil {
		t.Fatal("legacy TranslationUnit Luna authorization leaked into Page SEO")
	}
	outsidePolicy.Provider, outsidePolicy.Model = "chatgpt", FormalCodexExtraHighModel
	if _, err := AssembleCourseMetadata(root, catalog, outsidePolicy); err == nil {
		t.Fatal("Codex-only Extra High identity accepted for ChatGPT Page SEO")
	}
	zip, manifest, err := ExportCourseLocalizationGenerationBundle(root, options.Locale, catalog)
	if err != nil || manifest.SourceDescriptions.RepositoryPath != PackageSEOSourcePath(catalog) || manifest.PageCount != len(pages) {
		t.Fatal("scoped localization bundle", manifest, err)
	}
	if _, err := VerifyCurrentCourseLocalizationGenerationBundle(root, options.Locale, catalog, zip); err != nil {
		t.Fatal(err)
	}
	data, err := AssembleCourseMetadata(root, catalog, options)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, basePath), data, 0644); err != nil {
		t.Fatal(err)
	}
	current, err := LoadCourseMetadata(root, options.Locale, catalog)
	if err != nil {
		t.Fatal(err)
	}
	first := pages[0].ID
	if current.Pages[0].TargetSHA256 != sum(targets[first]) || current.Pages[0].Generation.Model != options.Model {
		t.Fatal("accepted target or actual model missing")
	}
	targets[first] = []byte("New accepted Page body, independently approved.")
	if _, err := LoadCourseMetadata(root, options.Locale, catalog); err == nil {
		t.Fatal("stale accepted target allowed")
	}
	refresh := CourseMetadataRefreshOptions{Locale: options.Locale, Provider: "codex", Model: FormalCodexExtraHighModel, GeneratedAt: "2026-12-13T01:00:00Z", Descriptions: marshalCourseRefreshDescriptions(t, []string{first})}
	r, ids, err := RefreshCourseMetadata(root, catalog, refresh)
	if err != nil || !reflect.DeepEqual(ids, []string{first}) {
		t.Fatal("target delta generated wrong SEO set", ids, err)
	}
	if err := os.WriteFile(filepath.Join(root, basePath), r, 0644); err != nil {
		t.Fatal(err)
	}
	revision, ids, err := ReviseCourseMetadata(root, catalog, CourseMetadataRevisionOptions{Locale: options.Locale, Provider: refresh.Provider, Model: refresh.Model, GeneratedAt: "2026-12-13T02:00:00Z", Descriptions: marshalCourseRevisionDescriptions(t, []string{first})})
	if err != nil || !reflect.DeepEqual(ids, []string{first}) {
		t.Fatal("description finding applied to wrong Pages", ids, err)
	}
	final, err := ValidatePackagePageSEO(root, options.Locale, catalog, revision)
	if err != nil || final.Pages[1] != current.Pages[1] || final.Pages[0].TargetSHA256 != sum(targets[first]) || final.Pages[0].Generation.Model != FormalCodexExtraHighModel || final.Pages[0].Generation.Provider != "codex" {
		t.Fatal("revision changed an unaffected Page or lost exact binding", err)
	}
	tourAfter, err := os.ReadFile(tourPath)
	if err != nil || !bytes.Equal(tourAfter, tourBytes) {
		t.Fatal("shared SEO altered Tour metadata", err)
	}
}

func TestPackagePageSEOSourceSuccessorRefresh(t *testing.T) {
	root, tour, seed := courseV1MaintenanceFixture(t)
	copyBundleAuthority(t, root, []string{"docs/PAGE_SEO.md"})
	pages := append([]Page(nil), tour.Pages...)
	targets := map[string][]byte{}
	for i := range pages {
		pages[i].Route = "/doc" + pages[i].Route
		pages[i].ID = sum(append([]byte(pages[i].Route), pages[i].Source...))
		targets[pages[i].ID] = append([]byte("Accepted target: "), pages[i].Source...)
	}
	const basePath = "base-page-seo.json"
	old, err := NewPackagePageSEOCatalog("learn-docs-v1", seed.Locale, basePath, pages, targets)
	if err != nil {
		t.Fatal(err)
	}
	o := CourseMetadataAssemblyOptions{SchemaVersion: 2, Locale: seed.Locale, Provider: "codex", Model: FormalGenerationModel, GeneratedAt: "2026-12-13T00:00:00Z"}
	writeSource := func(c *Catalog, review string) []byte {
		t.Helper()
		o.Descriptions = marshalCourseDescriptions(t, c)
		b, err := AssembleCourseSourceDescriptions(c, CourseSourceDescriptionAssemblyOptions{Provider: o.Provider, Model: o.Model, GeneratedAt: o.GeneratedAt, Descriptions: o.Descriptions})
		if err != nil {
			t.Fatal(err)
		}
		writeSnapshotSource(t, root, PackageSEOSourcePath(c), b)
		writeCourseSourceDescriptionReview(t, root, c, review)
		return o.Descriptions
	}
	writeSource(old, "old-page-seo")
	baseData, err := AssembleCourseMetadata(root, old, o)
	if err != nil {
		t.Fatal(err)
	}
	writeSnapshotSource(t, root, basePath, baseData)
	base, err := decodeCourseMetadata(baseData)
	if err != nil {
		t.Fatal(err)
	}
	updated := append([]Page(nil), pages...)
	updated[0].Source = []byte("Updated current English source with a different identity.\n")
	updated[0].SourceSHA256 = sum(updated[0].Source)
	updated[0].ID = sum(append([]byte(updated[0].Route), updated[0].Source...))
	newTargets := map[string][]byte{updated[0].ID: []byte("New accepted target.")}
	for _, page := range updated[1:] {
		newTargets[page.ID] = targets[page.ID]
	}
	current, err := NewPackagePageSEOCatalog("learn-docs-v1", seed.Locale, basePath, updated, newTargets)
	if err != nil {
		t.Fatal(err)
	}
	writeSource(current, "current-page-seo")
	row := sourcestorage.SourceUnitChange{Package: "learn-docs-v1", Index: 1, Route: pages[0].Route, Before: pages[0].ID, After: updated[0].ID, OldSHA: pages[0].SourceSHA256, NewSHA: updated[0].SourceSHA256}
	history := sourcestorage.HistoryReference(pages[0].Source)
	ref := contentidentity.Reference{Path: "_content/doc/fixture.md", SHA256: history.SHA256}
	m := sourcestorage.FrozenSourceManifest{
		Schema: sourcestorage.ManifestSchema, Repository: "https://github.com/golang/website.git", Commit: strings.Repeat("a", 40),
		Files:    []sourcestorage.FrozenSourceFile{{Path: ref.Path, UpstreamPath: ref.Path, GitMode: "100644", LocalMode: 0644, Role: "website-source", Classification: "upstream-exact", Size: int64(len(updated[0].Source)), SHA256: row.NewSHA, UpstreamSHA256: row.NewSHA, UpstreamBlob: strings.Repeat("b", 40), Provenance: "fixture"}},
		Legacy:   sourcestorage.LegacySourceSubset{Path: sourcestorage.LegacyZIPPath, SHA256: history.SHA256, Encoding: "go-zip-deflate-0644-v1", Paths: []string{ref.Path}},
		Adoption: &sourcestorage.AdoptedProjection{PredecessorManifest: history, LegacyManifest: history, LegacyScope: ref, Scope: history, PageRegistry: ref, Units: []sourcestorage.SourceUnitChange{row}},
	}
	sourcestorage.SealManifest(&m)
	manifestData, err := sourcestorage.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	writeSnapshotSource(t, root, sourcestorage.ManifestPath, manifestData)
	for _, alter := range []func(*CoursePageMetadata){
		func(e *CoursePageMetadata) { e.PageID = strings.Repeat("f", 64) },
		func(e *CoursePageMetadata) { e.SourceSHA256 = strings.Repeat("e", 64) },
		func(e *CoursePageMetadata) { e.Route = "/wrong" },
	} {
		bad := *base
		bad.Pages = append([]CoursePageMetadata(nil), base.Pages...)
		alter(&bad.Pages[0])
		if err := BindPackagePageSEOSourceSuccessor(root, current, &bad); err == nil {
			t.Fatal("unauthorized predecessor Page admitted")
		}
	}
	if err := BindPackagePageSEOSourceSuccessor(root, current, base); err != nil {
		t.Fatal(err)
	}
	bundle, bm, err := ExportCourseMaintenanceGenerationBundle(root, current, CourseMaintenanceGenerationBundleOptions{Locale: seed.Locale, TaskKind: "refresh"})
	if err != nil || !reflect.DeepEqual(bm.SelectedPageIDs, []string{updated[0].ID}) {
		t.Fatal("exact source successor stale subset", bm.SelectedPageIDs, err)
	}
	files, err := ReadTransportBundle(bundle, 8192, 256<<20)
	if err != nil || !bytes.Equal(files["formal/source-successor-manifest.json"], manifestData) {
		t.Fatal("adopted source authority was not transported", err)
	}
	if _, err := VerifyCurrentCourseMaintenanceGenerationBundle(root, current, bundle); err != nil {
		t.Fatal(err)
	}
	refresh := CourseMetadataRefreshOptions{Locale: seed.Locale, Provider: o.Provider, Model: o.Model, GeneratedAt: "2026-12-13T03:00:00Z", Descriptions: marshalCourseRefreshDescriptions(t, []string{updated[0].ID})}
	out, ids, err := RefreshCourseMetadata(root, current, refresh)
	if err != nil || !reflect.DeepEqual(ids, bm.SelectedPageIDs) {
		t.Fatal("exact refresh", ids, err)
	}
	result, err := ValidatePackagePageSEO(root, seed.Locale, current, out)
	if err != nil || result.Pages[0].PageID != updated[0].ID || result.Pages[0].SourceSHA256 != row.NewSHA || !reflect.DeepEqual(result.Pages[1:], base.Pages[1:]) {
		t.Fatal("current Page identity or unchanged metadata mismatch", err)
	}
	writeSnapshotSource(t, root, sourcestorage.ManifestPath, append(bytes.Clone(manifestData), 'x'))
	if _, err := VerifyCurrentCourseMaintenanceGenerationBundle(root, current, bundle); err == nil {
		t.Fatal("changed source projection accepted")
	}
}
