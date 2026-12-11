package sitecontent

import (
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

func TestStructuredClosureConsumesReviewedMultiAssetDelta(t *testing.T) {
	defer contentidentity.BeginMemoization()()
	const pkg = "site-v2-shell"
	const locale = sharedFixtureLocale
	const source = "_content/site.tmpl"
	root, initial, prior, page := sharedRepresentationFixture(t)
	// Use a synthetic frozen predecessor with no structured outputs. The
	// reviewed child supplies its complete structured inventory in one delta.
	writeFixture(t, root, LocalePath(locale), []byte(`{"schema":"go-learning/locale-content-scope/v1","locale":"en-GB","packages":[]}`))
	var base PackageClosure
	if err := readReference(root, initial, &base); err != nil {
		t.Fatal(err)
	}
	base.Structured = []Reference{}
	for _, f := range base.Files {
		if f.Path == "_content/index.md" {
			base.Files = []Reference{f}
			break
		}
	}
	save := func(c *PackageClosure) Reference {
		t.Helper()
		c.Identity = ""
		c.Identity = identity(*c)
		return landSharedReattestationFixture(t, root, workflowPath(locale, pkg, "closure", c.Identity), c)
	}
	frozen := save(&base)
	v := newClosureValidation(root)
	reviewed, priorFiles, err := v.buildPackageClosure(root, locale, pkg, page, []Reference{prior}, &frozen)
	if err != nil {
		t.Fatal(err)
	}
	reviewedRef := save(reviewed)
	scope, err := BuildIntegratedSurfaceScope(root, locale, []Reference{reviewedRef})
	if err != nil {
		t.Fatal(err)
	}
	evidence := []byte("# Synthetic Open Graph finding\n")
	const evidencePath = "data/structured-multi-asset-finding.md"
	writeFixture(t, root, evidencePath, evidence)
	r := IntegratedSurfaceReceipt{
		Schema: IntegratedSurfaceSchema, Scope: *scope, ReviewID: "multi-asset-finding",
		Reviewer: "synthetic-independent-reviewer", Decision: "failed",
		Findings: []string{"Open Graph suffix"}, ExactFindings: []SurfaceFinding{{ID: source, Class: "structured-surface-language", Finding: "Open Graph suffix"}},
		Evidence: Reference{evidencePath, digest(evidence)},
	}
	b, _ := Encode(r)
	_, findingPath, err := RecordIntegratedSurface(root, b)
	if err != nil {
		t.Fatal(err)
	}
	finding, _ := ReferenceFile(root, findingPath)
	raw := mustSharedFixtureBytes(t, root, source)
	old, err := ExtractShellLanguageSource(source, raw)
	if err != nil {
		t.Fatal(err)
	}
	_, anchor, err := sharedOpenGraphTitleFrame(*old, raw)
	if err != nil || anchor == "" {
		t.Fatal("missing Open Graph anchor", err)
	}
	request := landSharedReattestationFixture(t, root, "data/multi-asset-request.json", SharedRepresentationRequest{
		Schema: SharedRepresentationSchema + "/request", Package: pkg, AssetID: "source:" + source,
		Path: source, SourceSHA: digest(raw), PreviousIdentity: identity(*old),
		Generation: prior, Rule: SharedOpenGraphTitleRule, Slots: []string{anchor},
	})
	plan, err := PlanSharedStructuredRepresentation(root, request)
	if err != nil {
		t.Fatal(err)
	}
	input := landSharedReattestationFixture(t, root, "data/multi-asset-plan.json", plan)
	if _, err := ApplySharedStructuredRepresentation(root, input, plan.PriorIdentity, plan.PriorPointerSHA); err != nil {
		t.Fatal(err)
	}
	bundle, manifest, err := ExportStructuredAssetsRevision(root, locale, finding)
	if err != nil {
		t.Fatal(err)
	}
	target := StructuredTarget{Path: "locales/" + locale + "/structured/" + source, Slots: []Target{}}
	for _, asset := range manifest.Plan.Assets {
		if asset.TargetPath != target.Path {
			continue
		}
		for _, unit := range asset.Document.Units {
			value := unit.Source
			if value == "The Go Programming Language" {
				value = "Go language metadata"
			}
			target.Slots = append(target.Slots, Target{unit.ID, value})
		}
	}
	output, _ := Encode(StructuredOutput{Schema: StructuredSchema, BundleSHA: manifest.Identity, Outputs: []StructuredTarget{target}})
	_, revisionPath, err := ImportStructuredAssets(root, bundle, output, Provenance{Provider: "codex", Model: "gpt-5.6-sol-high", Session: "synthetic-generation", GeneratedAt: "2026-12-10T01:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	revision, _ := ReferenceFile(root, revisionPath)
	refs := []Reference{prior, revision}
	validation := newClosureValidation(root)
	got, files, err := validation.buildPackageClosure(root, locale, pkg, page, refs, &frozen)
	if err != nil {
		t.Fatal(err)
	}
	if got.StructuredBaseline == nil || *got.StructuredBaseline != frozen || !reflect.DeepEqual(got.Structured, refs) {
		t.Fatal("wire provenance changed", got)
	}
	for path, oldBytes := range priorFiles {
		if (digest(files[path]) == digest(oldBytes)) != (path != source) {
			t.Fatal("incorrect replacement or inherited bytes", path)
		}
	}
	saved := save(got)
	history, err := validation.historicalStructuredClosure(root, saved, map[string]bool{})
	if err != nil || history.Owners[source] != revision || history.Owners["_content/testimonials.yaml"] != prior || history.Owners[sharedTranslationPath] != prior {
		t.Fatal("historical owners changed", err)
	}
	if _, _, err := validation.buildPackageClosure(root, locale, pkg, page, []Reference{revision, prior}, &frozen); err == nil || !strings.Contains(err.Error(), "must precede") {
		t.Fatal("reversed historical chain was accepted", err)
	}
	if _, _, err := validation.buildPackageClosure(root, locale, pkg, page, []Reference{revision}, &frozen); err == nil {
		t.Fatal("missing retained multi-asset Generation was accepted")
	}
}
