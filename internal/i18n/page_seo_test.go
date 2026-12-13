package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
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
	refresh := CourseMetadataRefreshOptions{Locale: options.Locale, Provider: options.Provider, Model: options.Model, GeneratedAt: "2026-12-13T01:00:00Z", Descriptions: marshalCourseRefreshDescriptions(t, []string{first})}
	r, ids, err := RefreshCourseMetadata(root, catalog, refresh)
	if err != nil || !reflect.DeepEqual(ids, []string{first}) {
		t.Fatal("target delta generated wrong SEO set", ids, err)
	}
	if err := os.WriteFile(filepath.Join(root, basePath), r, 0644); err != nil {
		t.Fatal(err)
	}
	revision, ids, err := ReviseCourseMetadata(root, catalog, CourseMetadataRevisionOptions{Locale: options.Locale, Provider: options.Provider, Model: options.Model, GeneratedAt: "2026-12-13T02:00:00Z", Descriptions: marshalCourseRevisionDescriptions(t, []string{first})})
	if err != nil || !reflect.DeepEqual(ids, []string{first}) {
		t.Fatal("description finding applied to wrong Pages", ids, err)
	}
	final, err := ValidatePackagePageSEO(root, options.Locale, catalog, revision)
	if err != nil || final.Pages[1] != current.Pages[1] || final.Pages[0].TargetSHA256 != sum(targets[first]) {
		t.Fatal("revision changed an unaffected Page or lost exact binding", err)
	}
	tourAfter, err := os.ReadFile(tourPath)
	if err != nil || !bytes.Equal(tourAfter, tourBytes) {
		t.Fatal("shared SEO altered Tour metadata", err)
	}
}
