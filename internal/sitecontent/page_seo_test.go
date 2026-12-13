package sitecontent

import (
	"fmt"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestLearnDocsPageSEOExactRegisteredMembership(t *testing.T) {
	root := repositoryRoot(t)
	catalog, err := LoadPageSEOCatalog(root, LearnDocsPageSEOPackage, "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	g, err := LoadCurrent(root)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, s := range g.Sources {
		if s.Package == LearnDocsPageSEOPackage && s.Kind == "page" {
			want[s.Route] = s.SHA256
		}
	}
	if len(catalog.Pages) != 51 || len(want) != 51 {
		t.Fatalf("Page SEO=%d effective Pages=%d, want 51/51", len(catalog.Pages), len(want))
	}
	for _, page := range catalog.Pages {
		if want[page.Route] != page.SourceSHA256 || digest(page.Source) != page.SourceSHA256 {
			t.Fatal("SEO catalog does not bind exact registered source", page.Route)
		}
		delete(want, page.Route)
	}
}

func TestPageSEOSurfaceReusesReviewedBodyAndSelectsExactDescriptions(t *testing.T) {
	root, _, _, state := reviewedActivationFixture(t)
	g, err := reviewedActivationGlobal(root)
	if err != nil {
		t.Fatal(err)
	}
	var prior Completion
	for _, c := range state.Packages {
		if c.Package == LearnDocsPageSEOPackage {
			prior = c
		}
	}
	if len(prior.Evidence) != 2 {
		t.Fatal("fixture missing existing Learn/Docs completion")
	}
	var body PackageClosure
	if err := readReference(root, prior.Evidence[0], &body); err != nil {
		t.Fatal(err)
	}
	metadata := &i18n.CourseMetadata{Locale: state.Locale, SchemaVersion: 2}
	for i := 0; i < 51; i++ {
		metadata.Pages = append(metadata.Pages, i18n.CoursePageMetadata{
			PageID: fmt.Sprint(i), Route: fmt.Sprintf("/doc/%d", i), Description: fmt.Sprintf("Synthetic description for documentation Page %d.", i),
			SourceDescriptionSHA256: digest([]byte(fmt.Sprint(i))),
		})
	}
	b, _ := Encode(metadata)
	ref := pageSEOArchive(body.Package, body.Locale, digest(b))
	writeFixture(t, root, ref.Path, b)
	body.PageSEO = &ref
	// A normal first activation has no predecessor and reviews all descriptions.
	body.StructuredBaseline = nil
	scope := &IntegratedSurfaceScope{}
	v := newClosureValidation(root)
	if err := v.addPageSEOSurfaceAssets(root, g, scope, &body, Reference{}); err != nil || len(scope.Reviewed) != 51 || len(scope.Carried) != 0 {
		t.Fatal("first SEO inventory", len(scope.Reviewed), err)
	}
	// An installed body reuses its original independent Surface PASS and exact
	// locale prior. Only new description assets are added to the review set.
	body.StructuredBaseline = &prior.Evidence[0]
	scope = &IntegratedSurfaceScope{Carried: []SurfaceAsset{{ID: "accepted-body"}}}
	if err := v.addPageSEOSurfaceAssets(root, g, scope, &body, Reference{}); err != nil || len(scope.Reviewed) != 51 || len(scope.Carried) != 1 || len(scope.Reviewed[0].Evidence) != 5 {
		t.Fatal("SEO-only successor expanded body review", len(scope.Reviewed), err)
	}
	revised := *metadata
	revised.Pages = append([]i18n.CoursePageMetadata(nil), metadata.Pages...)
	revised.Pages[16].Description = "Replacement for the only affected documentation Page."
	revised.Pages[20].Generation.Model = i18n.FormalGenerationModel
	carry, review := pageSEOSurfaceDelta(body.Package, &revised, metadata, []Reference{ref})
	if len(carry) != 50 || len(review) != 1 || review[0].ID != "page-seo:16" {
		t.Fatal("description revision re-opened unaffected assets", len(carry), review)
	}
}
