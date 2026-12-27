package sitecontent

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

func TestStructuredClosureConsumesReviewedMultiAssetDelta(t *testing.T) {
	t.Run("retains-sibling-owners", func(t *testing.T) {
		testStructuredClosureConsumesReviewedMultiAssetDelta(t, false)
	})
	t.Run("all-owners-superseded", func(t *testing.T) {
		testStructuredClosureConsumesReviewedMultiAssetDelta(t, true)
	})
}

func testStructuredClosureConsumesReviewedMultiAssetDelta(t *testing.T, replaceAll bool) {
	defer contentidentity.BeginMemoization()()
	const pkg = "site-v2-shell"
	const locale = sharedFixtureLocale
	const source = "_content/site.tmpl"
	const ordinary = "_content/menus.yaml"
	const identical = "_content/resources.yaml"
	root, initial, prior, page := sharedRepresentationFixture(t)
	if !replaceAll {
		// A distinct, valid Generation with identical target bytes and no
		// independent finding cannot replace already accepted compatible assets.
		var arbitrary StructuredGeneration
		if err := readReference(root, prior, &arbitrary); err != nil {
			t.Fatal(err)
		}
		arbitrary.Provenance.GeneratedAt = "2026-12-10T01:01:00Z"
		arbitrary.Identity = ""
		arbitrary.Identity = identity(arbitrary)
		ref := landSharedReattestationFixture(t, root, "data/locale-language/"+locale+"/structured-generation/"+arbitrary.Identity+".json", arbitrary)
		if _, _, _, err := historicalStructuredGeneration(root, ref); err != nil {
			t.Fatal("arbitrary Generation fixture must be historically valid", err)
		}
		if _, _, err := BuildPackageClosure(root, locale, pkg, page, []Reference{ref}); err == nil || !strings.Contains(err.Error(), "compatible arbitrary replacement") {
			t.Fatal("compatible arbitrary replacement accepted or rejected outside its gate", err)
		}
	}
	// Use a synthetic frozen predecessor with no structured outputs. The
	// reviewed child supplies its complete structured inventory in one delta.
	// A registered-only replacement binds the exact prior coverage bytes,
	// including when no package has been activated yet.
	state := Locale{Schema: LocaleSchema, Locale: locale, Packages: []Completion{}}
	coverage, err := Encode(state)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, LocalePath(locale), coverage)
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
	if !slices.Contains(scope.Runtime, Reference{LocalePath(locale), digest(coverage)}) {
		t.Fatal("ordinary structured delta lost its exact prior coverage")
	}
	if !replaceAll {
		t.Run("reject-compact-prior", func(t *testing.T) {
			defer writeFixture(t, root, LocalePath(locale), coverage)
			// Same decoded state, different bytes from the activation writer.
			writeFixture(t, root, LocalePath(locale), mustEncodeFixture(t, state))
			if got, err := BuildIntegratedSurfaceScope(root, locale, []Reference{reviewedRef}); got != nil || err == nil || !strings.Contains(err.Error(), "Surface prior coverage changed") {
				t.Fatal("noncanonical prior passed or failed outside the coverage gate", err)
			}
		})
	}
	evidence := []byte("# Synthetic Open Graph finding\n")
	const evidencePath = "data/structured-multi-asset-finding.md"
	writeFixture(t, root, evidencePath, evidence)
	r := IntegratedSurfaceReceipt{
		Schema: IntegratedSurfaceSchema, Scope: *scope, ReviewID: "multi-asset-finding",
		Reviewer: "synthetic-independent-reviewer", Decision: "failed",
		Findings: []string{"Open Graph suffix", "Navigation language", "Resource language"}, ExactFindings: []SurfaceFinding{{ID: source, Class: "structured-surface-language", Finding: "Open Graph suffix"}, {ID: ordinary, Class: "structured-surface-language", Finding: "Navigation language"}, {ID: identical, Class: "structured-surface-language", Finding: "Resource language"}},
		Evidence: Reference{evidencePath, digest(evidence)},
	}
	if replaceAll {
		for _, asset := range scope.Reviewed {
			if asset.Package == pkg && asset.ID != source && asset.ID != ordinary && asset.ID != identical && len(asset.CandidateArtifacts) == 0 {
				r.Findings = append(r.Findings, "Synthetic precise language finding: "+asset.ID)
				r.ExactFindings = append(r.ExactFindings, SurfaceFinding{ID: asset.ID, Class: "structured-surface-language", Finding: "Synthetic precise language finding: " + asset.ID})
			}
		}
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
	targets := []StructuredTarget{}
	for _, path := range manifest.Plan.Expected {
		for _, asset := range manifest.Plan.Assets {
			if asset.TargetPath != path {
				continue
			}
			target := StructuredTarget{Path: path, Slots: []Target{}}
			for _, unit := range asset.Document.Units {
				value := unit.Source
				if asset.Document.Path == source && value == "The Go Programming Language" {
					value = "Go language metadata"
				} else if asset.Document.Path == ordinary && value == "Case Studies" {
					value = "Case studies"
				}
				target.Slots = append(target.Slots, Target{unit.ID, value})
			}
			targets = append(targets, target)
		}
	}
	if (!replaceAll && len(targets) != 3) || (replaceAll && len(targets) <= 3) {
		t.Fatal("exact mixed revision outputs", len(targets))
	}
	output, _ := Encode(StructuredOutput{Schema: StructuredSchema, BundleSHA: manifest.Identity, Outputs: targets})
	_, revisionPath, err := ImportStructuredAssets(root, bundle, output, Provenance{Provider: "codex", Model: "gpt-5.6-sol-high", Session: "synthetic-generation", GeneratedAt: "2026-12-10T01:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	revision, _ := ReferenceFile(root, revisionPath)
	refs := []Reference{prior, revision}
	if replaceAll {
		refs = []Reference{revision}
	}
	validation := newClosureValidation(root)
	got, files, err := validation.buildPackageClosure(root, locale, pkg, page, refs, &frozen)
	if err != nil {
		t.Fatal(err)
	}
	if got.StructuredBaseline == nil || *got.StructuredBaseline != frozen || !reflect.DeepEqual(got.Structured, refs) {
		t.Fatal("wire provenance changed", got)
	}
	for path, oldBytes := range priorFiles {
		if (digest(files[path]) == digest(oldBytes)) != (path != source && path != ordinary) {
			t.Fatal("incorrect replacement or inherited bytes", path)
		}
	}
	saved := save(got)
	history, err := validation.historicalStructuredClosure(root, saved, map[string]bool{})
	carryOwner := prior
	if replaceAll {
		carryOwner = revision
	}
	if err != nil || history.Owners[source] != revision || history.Owners[ordinary] != revision || history.Owners[identical] != revision || history.Owners["_content/testimonials.yaml"] != carryOwner || history.Owners[sharedTranslationPath] != carryOwner {
		t.Fatal("historical owners changed", err)
	}
	// Both Generations produced this exact target SHA. The later authorized
	// owner must win even when the retained prior still appears in the closure.
	owner, err := validation.compositionStructuredOwner(root, saved, locale, SurfaceAsset{ID: identical, Package: pkg, State: "review-required", TargetSHA: digest(files[identical])}, map[Reference]bool{})
	if err != nil || owner != revision || digest(files[identical]) != digest(priorFiles[identical]) {
		t.Fatal("byte-identical revision lost its exact supersession owner", owner, err)
	}
	if _, _, err := validation.buildPackageClosure(root, locale, pkg, page, append(append([]Reference{}, refs...), revision), &frozen); err == nil {
		t.Fatal("duplicate revision accepted")
	}
	if _, _, _, err := validation.mergeStructuredBaselineDelta(root, locale, "learn-docs-v1", []Reference{revision}, &frozen); err == nil {
		t.Fatal("foreign package consumed the Shell revision or frozen baseline")
	}
	if replaceAll {
		if _, _, err := validation.buildPackageClosure(root, locale, pkg, page, []Reference{prior, revision}, &frozen); err == nil {
			t.Fatal("redundant fully superseded multi-output Generation was accepted")
		}
		return
	}
	reversed, reversedFiles, err := validation.buildPackageClosure(root, locale, pkg, page, []Reference{revision, prior}, &frozen)
	if err != nil || !reflect.DeepEqual(files, reversedFiles) {
		t.Fatal("the exact delta set depends on input order", err)
	}
	reversedHistory, err := validation.historicalStructuredClosure(root, save(reversed), map[string]bool{})
	if err != nil || !reflect.DeepEqual(reversedHistory.Owners, history.Owners) {
		t.Fatal("historical owners depend on input order", err)
	}
	if _, _, err := validation.buildPackageClosure(root, locale, pkg, page, []Reference{revision}, &frozen); err == nil {
		t.Fatal("missing retained multi-asset Generation was accepted")
	}
}
