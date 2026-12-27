package i18n

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

// A package supplies an ordered Page inventory and targets already verified by
// its own acceptance workflow. The Tour catalog keeps using its ready status.
type packagePageSEO struct {
	id, locale, base string
	targets          map[string][]byte
	sourceSuccessor  GlossaryArchiveReference
	sourceChanges    map[string]sourcestorage.SourceUnitChange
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

// BindPackagePageSEOSourceSuccessor uses the adopted source projection already
// consumed by the package's current body closure. It permits exactly the
// predecessor Page identities recorded by that projection for SEO refresh.
func BindPackagePageSEOSourceSuccessor(root string, catalog *Catalog, base *CourseMetadata) error {
	if catalog == nil || catalog.pageSEO == nil || catalog.pageSEO.base == "" || base == nil || base.Locale != catalog.pageSEO.locale || base.SchemaVersion != CourseMetadataSchemaVersionV2 {
		return fmt.Errorf("Page SEO source successor requires a registered maintenance catalog")
	}
	catalog.pageSEO.sourceSuccessor = GlossaryArchiveReference{}
	catalog.pageSEO.sourceChanges = nil
	if len(base.Pages) != len(catalog.Pages) {
		return fmt.Errorf("Page SEO maintenance requires complete current Page membership")
	}
	changed := map[int]CoursePageMetadata{}
	for i, entry := range base.Pages {
		if entry.PageID != catalog.Pages[i].ID {
			changed[i+1] = entry
		}
	}
	if len(changed) == 0 {
		return nil
	}
	ref, projection, err := readAdoptedSourceProjection(root)
	if err != nil {
		return err
	}
	if projection == nil {
		return fmt.Errorf("Page SEO base has changed Page IDs without an adopted source successor")
	}
	changes := map[string]sourcestorage.SourceUnitChange{}
	for _, row := range projection.Units {
		entry, needed := changed[row.Index]
		if row.Package != catalog.pageSEO.id || !needed {
			continue
		}
		p := catalog.Pages[row.Index-1]
		if p.ID != row.After || p.Route != row.Route || p.SourceSHA256 != row.NewSHA || sum(p.Source) != row.NewSHA || row.Before != entry.PageID || row.OldSHA != entry.SourceSHA256 || row.Route != entry.Route {
			return fmt.Errorf("Page SEO source successor exact Page identity mismatch: %s", row.After)
		}
		changes[p.ID] = row
	}
	if len(changes) != len(changed) {
		return fmt.Errorf("Page SEO base changed Page IDs outside the adopted source successor")
	}
	catalog.pageSEO.sourceSuccessor = ref
	catalog.pageSEO.sourceChanges = changes
	return nil
}

func (p *packagePageSEO) predecessorPageMatches(entry CoursePageMetadata, page Page) bool {
	if p == nil {
		return false
	}
	row, ok := p.sourceChanges[page.ID]
	return ok && row.Before == entry.PageID && row.OldSHA == entry.SourceSHA256 && row.Route == entry.Route
}

// Only a base that actually consumes old Page IDs needs the adopted source
// manifest in its exact Generation transport. Current-schema v2 Bundles with
// unchanged Page membership retain their original wire bytes.
func pageSEOSourceSuccessorEvidence(root string, catalog *Catalog, base *CourseMetadata) (GlossaryArchiveReference, []byte, error) {
	if catalog.pageSEO != nil {
		for i, entry := range base.Pages {
			if i < len(catalog.Pages) && entry.PageID != catalog.Pages[i].ID {
				ref := catalog.pageSEO.sourceSuccessor
				b, err := readCompatibilityReference(root, ref)
				return ref, b, err
			}
		}
	}
	return GlossaryArchiveReference{}, nil, nil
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
		if err := ValidateLocaleName(locale); err != nil {
			return "", err
		}
		return compatibilityPath(root, courseMetadataRelativePath(locale), false)
	}
	if catalog.pageSEO.locale != locale || catalog.pageSEO.base == "" {
		return "", fmt.Errorf("Page SEO requires explicit base metadata for this locale")
	}
	return compatibilityPath(root, catalog.pageSEO.base, false)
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
		if !IsFormalSolGenerationModel(provider, model) {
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
