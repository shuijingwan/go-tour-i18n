package i18n

import (
	"fmt"
	"path/filepath"
	"strings"
)

// A package supplies an ordered Page inventory and targets already verified by
// its own acceptance workflow. The Tour catalog keeps using its ready status.
type packagePageSEO struct {
	id, locale, base string
	targets          map[string][]byte
}

func NewPackagePageSEOCatalog(pkg, locale, base string, pages []Page, targets map[string][]byte) (*Catalog, error) {
	if !reviewIDPattern.MatchString(pkg) || len(pages) == 0 {
		return nil, fmt.Errorf("invalid Page SEO package")
	}
	if locale != "" {
		if err := ValidateLocaleName(locale); err != nil {
			return nil, err
		}
		if len(targets) != len(pages) {
			return nil, fmt.Errorf("Page SEO requires the exact accepted target set")
		}
	}
	ids, routes := map[string]bool{}, map[string]bool{}
	for _, p := range pages {
		if p.ID == "" || !strings.HasPrefix(p.Route, "/") || ids[p.ID] || routes[p.Route] || len(p.Source) == 0 || p.SourceSHA256 != sum(p.Source) {
			return nil, fmt.Errorf("invalid or duplicate Page SEO source: %s", p.ID)
		}
		if locale != "" && len(targets[p.ID]) == 0 {
			return nil, fmt.Errorf("accepted Page SEO target missing: %s", p.ID)
		}
		ids[p.ID], routes[p.Route] = true, true
	}
	return &Catalog{Pages: pages, pageSEO: &packagePageSEO{id: pkg, locale: locale, base: base, targets: targets}}, nil
}

func courseSourceRepo(catalog *Catalog) string {
	if catalog != nil && catalog.pageSEO != nil {
		return "data/page-seo/" + catalog.pageSEO.id + "/source-descriptions.json"
	}
	return courseSourceDescriptionsRelativePath
}

func courseSourceReviewDir(root string, catalog *Catalog) string {
	return filepath.Join(root, filepath.Dir(courseSourceRepo(catalog)), "source-description-reviews")
}

func courseMetadataInputPath(root, locale string, catalog *Catalog) (string, error) {
	if catalog.pageSEO == nil {
		return filepath.Join(root, courseMetadataRelativePath(locale)), nil
	}
	if catalog.pageSEO.locale != locale || catalog.pageSEO.base == "" {
		return "", fmt.Errorf("Page SEO requires explicit base metadata for this locale")
	}
	return filepath.Join(root, catalog.pageSEO.base), nil
}

// Page SEO uses v2 only, and exact glossary identity. Tour's historical v1 and
// glossary compatibility contracts remain scoped to Tour.
func requirePackageSEOV2(catalog *Catalog, version int) error {
	if catalog.pageSEO != nil && version != CourseMetadataSchemaVersionV2 {
		return fmt.Errorf("Page SEO requires schema v2")
	}
	return nil
}

func validatePageSEOModel(provider, model string, catalog *Catalog) error {
	if catalog.pageSEO != nil {
		if !IsFormalSolHighModel(model) {
			return fmt.Errorf("unsupported Page SEO model %q", model)
		}
		return requireFormalGenerationIdentity(provider, model, "")
	}
	return nil
}

func seoGlossaryCompatibility(root, locale string, catalog *Catalog, sha string, stats *glossaryCompatibilityPrepareStats) func(CoursePageMetadata) bool {
	if catalog.pageSEO != nil {
		return func(CoursePageMetadata) bool { return false }
	}
	return courseGlossaryCompatibilityWithStats(root, locale, catalog, sha, stats)
}

func PackageSEOSourcePath(catalog *Catalog) string {
	return courseSourceRepo(catalog)
}

func ValidatePackagePageSEO(root, locale string, catalog *Catalog, data []byte) (*CourseMetadata, error) {
	if catalog == nil || catalog.pageSEO == nil {
		return nil, fmt.Errorf("registered Page SEO catalog required")
	}
	return loadCourseMetadataBytes(root, locale, catalog, data)
}
