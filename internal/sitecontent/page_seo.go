package sitecontent

import (
	"fmt"
	"path"
	"reflect"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

const LearnDocsPageSEOPackage = "learn-docs-v1"
const PageSEOProjection = "site/page-seo.json"
const pageSEOAssetPrefix = "page-seo:"

func pageSEOSourcePath(pkg string) string {
	return "data/page-seo/" + pkg + "/source-descriptions.json"
}

func pageSEOCatalog(root string, g *Global, pkg, locale, base string, files map[string][]byte, contexts ...*structuredSuccessorValidation) (*i18n.Catalog, error) {
	if pkg != LearnDocsPageSEOPackage {
		return nil, fmt.Errorf("Page SEO is unavailable for package %s", pkg)
	}
	docs, raw, err := sharedWorkflowDocuments(root, g, pkg, contexts...)
	if err != nil {
		return nil, err
	}
	pages := make([]i18n.Page, 0, len(docs))
	targets := make(map[string][]byte, len(docs))
	for _, d := range docs {
		if d.Kind != "page" || d.UnitScope != PageContract || len(d.Units) != 1 {
			return nil, fmt.Errorf("invalid registered Page SEO source: %s", d.Path)
		}
		id := d.Units[0].ID
		pages = append(pages, i18n.Page{ID: id, Route: d.Route, Source: raw[d.Path], SourceSHA256: d.SourceSHA})
		if locale != "" {
			targets[id] = files[d.Path]
		}
	}
	return i18n.NewPackagePageSEOCatalog(pkg, locale, base, pages, targets)
}

// Source extraction and localization have the same official Page inventory.
// For localization, only the ordinary current closure body is an eligible
// target, including when its prior SEO descriptions require a refresh.
func LoadPageSEOCatalog(root, pkg, locale, base string, closure *Reference) (*i18n.Catalog, error) {
	v := newClosureValidation(root)
	var catalog *i18n.Catalog
	if err := v.withClosureObservation(func() error {
		var err error
		catalog, err = v.loadPageSEOCatalog(root, pkg, locale, base, closure)
		return err
	}); err != nil {
		return nil, err
	}
	return catalog, nil
}

func (v *closureValidation) loadPageSEOCatalog(root, pkg, locale, base string, closure *Reference) (*i18n.Catalog, error) {
	g, err := v.loadCurrent(root)
	if err != nil {
		return nil, err
	}
	var files map[string][]byte
	var baseMetadata *i18n.CourseMetadata
	if locale != "" {
		if closure == nil {
			return nil, fmt.Errorf("Page SEO requires a body closure")
		}
		if err := v.currentInputs(locale); err != nil {
			return nil, err
		}
		body, payload, err := v.computePackageClosureBody(root, *closure)
		if err != nil {
			return nil, err
		}
		if body.Package != pkg || body.Locale != locale {
			return nil, fmt.Errorf("Page SEO body closure scope mismatch")
		}
		if err := validateCurrentCompletedPackage(g, body); err != nil {
			return nil, err
		}
		if base != "" {
			ref, err := ReferenceFile(root, base)
			if err != nil {
				return nil, err
			}
			baseMetadata, err = v.readPageSEOArchive(root, pkg, locale, ref)
			if err != nil {
				return nil, err
			}
		}
		files = payload
	}
	catalog, err := pageSEOCatalog(root, g, pkg, locale, base, files, v.readonlySuccessors)
	if err != nil {
		return nil, err
	}
	if baseMetadata != nil {
		if err := i18n.BindPackagePageSEOSourceSuccessor(root, catalog, baseMetadata); err != nil {
			return nil, err
		}
	}
	return catalog, nil
}

func pageSEOArchive(pkg, locale, sha string) Reference {
	return Reference{"data/page-seo/" + pkg + "/locales/" + locale + "/" + sha + ".json", sha}
}

func PageSEOReleaseInput(pkg, locale string, data []byte) Reference {
	return pageSEOArchive(pkg, locale, digest(data))
}

func (v *closureValidation) readPageSEOArchive(root, pkg, locale string, ref Reference) (*i18n.CourseMetadata, error) {
	if pkg != LearnDocsPageSEOPackage || !validSHA(ref.SHA256) || ref != pageSEOArchive(pkg, locale, ref.SHA256) {
		return nil, fmt.Errorf("invalid immutable Page SEO reference")
	}
	var m i18n.CourseMetadata
	if err := v.readReference(root, ref, &m); err != nil {
		return nil, err
	}
	if m.Locale != locale || m.SchemaVersion != i18n.CourseMetadataSchemaVersionV2 {
		return nil, fmt.Errorf("Page SEO archive locale or schema mismatch")
	}
	return &m, nil
}

func (v *closureValidation) validatePageSEO(root string, c *PackageClosure, files map[string][]byte, data []byte) (*i18n.CourseMetadata, error) {
	g, err := v.loadCurrent(root)
	if err != nil {
		return nil, err
	}
	catalog, err := pageSEOCatalog(root, g, c.Package, c.Locale, "", files, v.readonlySuccessors)
	if err != nil {
		return nil, err
	}
	canonical := i18n.PackageSEOSourcePath(catalog)
	if _, err := v.readRegular(root, canonical); err != nil {
		return nil, err
	}
	if err := v.directory(path.Join(path.Dir(canonical), "source-description-reviews")); err != nil {
		return nil, err
	}
	return i18n.ValidatePackagePageSEO(root, c.Locale, catalog, data)
}

// Use the existing package closure and activation model. For SEO-only changes
// to an installed package, the exact active closure is the same baseline used
// for ordinary Surface carry and activation CAS.
func FinalizePageSEOClosure(root, locale, pkg string, bodyRef Reference, data []byte) (string, error) {
	if pkg != LearnDocsPageSEOPackage {
		return "", fmt.Errorf("Page SEO is unavailable for package %s", pkg)
	}
	v := newClosureValidation(root)
	var next *PackageClosure
	if err := v.withClosureObservation(func() error {
		var err error
		next, err = v.preparePageSEOClosure(root, locale, pkg, bodyRef, data)
		return err
	}); err != nil {
		return "", err
	}
	if err := SaveArtifact(root, next.PageSEO.Path, data); err != nil {
		return "", err
	}
	path := workflowPath(locale, pkg, "closure", next.Identity)
	return path, saveImmutable(root, path, next)
}

func (v *closureValidation) preparePageSEOClosure(root, locale, pkg string, bodyRef Reference, data []byte) (*PackageClosure, error) {
	if err := v.currentInputs(locale); err != nil {
		return nil, err
	}
	body, files, err := v.computePackageClosureBody(root, bodyRef)
	if err != nil {
		return nil, err
	}
	if body.Package != pkg || body.Locale != locale {
		return nil, fmt.Errorf("Page SEO body closure scope mismatch")
	}
	g, err := v.loadCurrent(root)
	if err != nil {
		return nil, err
	}
	if err := validateCurrentCompletedPackage(g, body); err != nil {
		return nil, err
	}
	state, err := readLocaleAuthority(root, g, locale)
	if err != nil {
		return nil, err
	}
	ref := pageSEOArchive(pkg, locale, digest(data))
	next := body
	for _, completion := range state.Packages {
		if completion.Package != pkg {
			continue
		}
		if len(completion.Evidence) != 2 || completion.EvidenceKind != PackageCompletionKind {
			return nil, fmt.Errorf("Page SEO requires an installed closure and Surface PASS")
		}
		if err := checkReviewedPredecessorCompletion(root, g, locale, PackageClosure{Package: pkg, StructuredBaseline: &completion.Evidence[0]}, completion, v.readonlySuccessors); err != nil {
			return nil, err
		}
		if completion.Evidence[0] == bodyRef {
			if body.PageSEO != nil && *body.PageSEO == ref {
				break
			}
			next, _, err = v.buildPackageClosureInputs(root, locale, pkg, body.PageFinalization, nil, body.PageComposition, &bodyRef)
			if err != nil {
				return nil, err
			}
			if next.StructuredBaseline == nil || *next.StructuredBaseline != bodyRef || !reflect.DeepEqual(next.Files, body.Files) {
				return nil, fmt.Errorf("SEO-only closure must preserve the complete accepted body")
			}
		} else if body.StructuredBaseline == nil || *body.StructuredBaseline != completion.Evidence[0] {
			return nil, fmt.Errorf("Page SEO closure does not succeed the exact active closure")
		}
		break
	}
	if _, err := v.validatePageSEO(root, next, files, data); err != nil {
		return nil, err
	}
	next.PageSEO = &ref
	next.Identity = ""
	next.Identity = identity(*next)
	return next, nil
}

func (v *closureValidation) addPageSEOSurfaceAssets(root string, g *Global, s *IntegratedSurfaceScope, c *PackageClosure, ref Reference) error {
	if c.Package != LearnDocsPageSEOPackage {
		return nil
	}
	if err := v.optional(pageSEOSourcePath(c.Package)); err != nil {
		return err
	}
	if c.PageSEO == nil {
		if !v.absent[pageSEOSourcePath(c.Package)] {
			return fmt.Errorf("current Learn/Docs Surface requires Page SEO in the prospective closure")
		}
		if c.StructuredBaseline != nil {
			var baseline PackageClosure
			if err := v.readReference(root, *c.StructuredBaseline, &baseline); err != nil {
				return err
			}
			if baseline.PageSEO != nil {
				return fmt.Errorf("Learn/Docs successor cannot drop activated Page SEO")
			}
		}
		return nil
	}
	current, err := v.readPageSEOArchive(root, c.Package, c.Locale, *c.PageSEO)
	if err != nil {
		return err
	}
	evidence := []Reference{ref, *c.PageSEO}
	var old *i18n.CourseMetadata
	if c.StructuredBaseline != nil && !s.FullRereview {
		prior, err := reviewedActivationPredecessor(root, g, *c, v.readonlySuccessors)
		if err != nil {
			return err
		}
		var baseline PackageClosure
		if err := v.readReference(root, prior.Evidence[0], &baseline); err != nil {
			return err
		}
		if baseline.PageSEO != nil {
			old, err = v.readPageSEOArchive(root, c.Package, c.Locale, *baseline.PageSEO)
			if err != nil {
				return err
			}
		}
		b, err := v.readRegular(root, LocalePath(c.Locale))
		if err != nil {
			return err
		}
		evidence = append(evidence, prior.Evidence[0], prior.Evidence[1], Reference{LocalePath(c.Locale), digest(b)})
	}
	carry, review := pageSEOSurfaceDelta(c.Package, current, old, evidence)
	s.Carried = append(s.Carried, carry...)
	s.Reviewed = append(s.Reviewed, review...)
	return nil
}

func pageSEOSurfaceDelta(pkg string, current, old *i18n.CourseMetadata, evidence []Reference) (carried, reviewed []SurfaceAsset) {
	prior := map[string]i18n.CoursePageMetadata{}
	if old != nil {
		for _, entry := range old.Pages {
			prior[entry.PageID] = entry
		}
	}
	for _, entry := range current.Pages {
		a := SurfaceAsset{ID: pageSEOAssetPrefix + entry.PageID, Package: pkg, State: "review-required",
			SourceSHA: entry.SourceDescriptionSHA256, TargetSHA: digest([]byte(entry.Description)), Evidence: append([]Reference(nil), evidence...)}
		before := prior[entry.PageID]
		// Provenance is still bound by the artifact. A re-assembly with the
		// same semantic source and output does not demand linguistic re-review.
		before.Generation = entry.Generation
		if before == entry {
			a.State = "carry"
			carried = append(carried, a)
		} else {
			reviewed = append(reviewed, a)
		}
	}
	return carried, reviewed
}

func isPageSEOAsset(id string) bool { return strings.HasPrefix(id, pageSEOAssetPrefix) }
