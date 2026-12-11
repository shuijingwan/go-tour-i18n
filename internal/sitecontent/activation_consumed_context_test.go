package sitecontent

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestSurface005ActivationContextSourceReuse(t *testing.T) {
	if os.Getenv("GO_TOUR_SURFACE005_REVIEWER_ORIGINS") != "1" {
		t.Skip("requires the committed first Surface 005 activation checkpoint")
	}
	defer contentidentity.BeginMemoization()()
	root := repositoryRoot(t)
	const locale = "zh-CN"
	ref := i18n.GlossaryArchiveReference{
		Path: LocalePath(locale), SHA256: "30282d4ed57072dcf87ecba8fab2b9e59ce1bc36feb77ccaed1996756b7e8f6e",
	}
	v := newClosureValidation(root)
	err := withReadonlyStructuredValidation(root, func(owner *structuredSuccessorValidation) error {
		v.readonlySuccessors = owner
		owner.historicalMetrics = map[string]int{}
		for range 2 {
			data, err := v.readHistoricalLanguageContext(root, locale, ref)
			if err != nil || digest(data) != ref.SHA256 {
				t.Fatalf("exact historical coverage: %v", err)
			}
		}
		builds := owner.historicalMetrics["current-source-projection-build"]
		reuses := owner.historicalMetrics["current-source-projection-reuse"]
		t.Logf("historical reads=2, source builds=%d, source reuses=%d", builds, reuses)
		if builds != 1 || reuses != 1 {
			t.Fatal("historical reads did not share the source projection")
		}
		if v.deps[ref.Path] != "01176ad8f090501884901f02d760720785787e26edc13528ed26cce3ebe62b26" {
			t.Fatal("physical coverage observation does not match the activated checkpoint")
		}
		return v.verify()
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSurface005SequentialActivationReviewerOrigins(t *testing.T) {
	if os.Getenv("GO_TOUR_SURFACE005_REVIEWER_ORIGINS") != "1" {
		t.Skip("requires the committed first Surface 005 activation checkpoint")
	}
	defer contentidentity.BeginMemoization()()
	root := repositoryRoot(t)
	const locale = "zh-CN"
	const pkg = "learn-docs-v1"
	coverage, err := readRegular(root, LocalePath(locale))
	if err != nil || digest(coverage) != "01176ad8f090501884901f02d760720785787e26edc13528ed26cce3ebe62b26" {
		t.Fatal("expected exact first activation bytes", err)
	}
	page := Reference{"data/quality-check-snapshots/zh-CN/learn-docs-v1-qc-038/finalization.json", "a053a00d9b7577ee2fc37c61196918b438aef53bb1b3ac802ace1a82a1eb30d2"}
	v := newClosureValidation(root)
	files := map[string][]byte{}
	if err := withReadonlyStructuredValidation(root, func(owner *structuredSuccessorValidation) error {
		v.readonlySuccessors = owner
		if err := v.projectSharedPackageFinalization(root, locale, pkg, page, files); err != nil {
			return err
		}
		return v.verify()
	}); err != nil {
		t.Fatal("reviewed Surface current Page projection", err)
	}
	if len(files) != 51 {
		t.Fatalf("current Page projection count = %d, want 51", len(files))
	}

	c, err := v.packageCatalog(pkg)
	if err != nil {
		t.Fatal(err)
	}
	for _, reject := range []bool{false, true} {
		name := "wrong-historical-bytes"
		if reject {
			name = "missing-lineage"
		}
		t.Run(name, func(t *testing.T) {
			invalid := *c
			observed := false
			invalid.HistoricalContextReader = func(root, locale string, ref i18n.GlossaryArchiveReference) ([]byte, error) {
				if ref.Path != LocalePath(locale) {
					return c.HistoricalContextReader(root, locale, ref)
				}
				observed = true
				if reject {
					return nil, fmt.Errorf("no exact reviewed activation predecessor")
				}
				return coverage, nil
			}
			_, err := i18n.VerifyHistoricalQualityCheckFinalization(root, locale, "learn-docs-v1-qc-038", &invalid)
			if !observed || err == nil || !strings.Contains(err.Error(), LocalePath(locale)) {
				t.Fatalf("unproven historical coverage was accepted: %v", err)
			}
		})
	}
}

func TestSurface005SequentialActivationCandidateBinding(t *testing.T) {
	if os.Getenv("GO_TOUR_SURFACE005_REVIEWER_ORIGINS") != "1" {
		t.Skip("requires the committed first Surface 005 activation checkpoint")
	}
	defer contentidentity.BeginMemoization()()
	root := repositoryRoot(t)
	v := newClosureValidation(root)
	var closure PackageClosure
	ref := Reference{"data/site-workflow/zh-CN/learn-docs-v1/closure/026cb8f51fee5a8c9e20bed9148fe15ada77c7b6b8cfa3f5c3fea7b13f643ef8.json", "3a2910fcd03ba648d15a14998f3063160d90aef8c25375601429ed633b3175db"}
	if err := v.readReference(root, ref, &closure); err != nil {
		t.Fatal(err)
	}
	var final i18n.QualityCheckFinalization
	if err := v.readReference(root, *closure.PageFinalization, &final); err != nil {
		t.Fatal(err)
	}
	c, err := v.packageCatalog(closure.Package)
	if err != nil {
		t.Fatal(err)
	}
	scope := &IntegratedSurfaceScope{Locale: closure.Locale}
	for _, file := range closure.Files {
		scope.Reviewed = append(scope.Reviewed, SurfaceAsset{ID: file.Path, Package: closure.Package, TargetSHA: file.SHA256})
	}
	if err := v.bindIntegratedSurfaceCandidates(c, scope, &final); err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, entry := range scope.Reviewed {
		count += len(entry.CandidateArtifacts)
	}
	if count != 51 {
		t.Fatalf("Surface candidates bound = %d, want 51", count)
	}
	if err := v.verify(); err != nil {
		t.Fatal(err)
	}
}

// Exercise the Page history consumer called by the second Closure on the
// actual post-Learn/Docs activation checkpoint, without publishing anything.
func TestSurface005SequentialActivationConsumedContext(t *testing.T) {
	if os.Getenv("GO_TOUR_SURFACE005_CONSUMED_CONTEXT") != "1" {
		t.Skip("requires the committed first Surface 005 activation checkpoint")
	}
	defer contentidentity.BeginMemoization()()
	root := repositoryRoot(t)
	const locale = "zh-CN"
	const currentSHA = "01176ad8f090501884901f02d760720785787e26edc13528ed26cce3ebe62b26"
	frozen := i18n.GlossaryArchiveReference{Path: LocalePath(locale), SHA256: "30282d4ed57072dcf87ecba8fab2b9e59ce1bc36feb77ccaed1996756b7e8f6e"}
	current, err := readRegular(root, frozen.Path)
	if err != nil || digest(current) != currentSHA {
		t.Fatal("expected exact first activation bytes", err)
	}

	v := newClosureValidation(root)
	page := Reference{"data/quality-check-snapshots/zh-CN/learn-docs-v1-qc-038/finalization.json", "a053a00d9b7577ee2fc37c61196918b438aef53bb1b3ac802ace1a82a1eb30d2"}
	var final i18n.QualityCheckFinalization
	if err := v.readReference(root, page, &final); err != nil {
		t.Fatal(err)
	}
	catalog, err := v.packageCatalog("learn-docs-v1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.preparePageHistory(catalog, final); err != nil {
		t.Fatal("second Closure consumed predecessor Snapshot", err)
	}
	if v.pageHistoryOwner == nil || v.deps[frozen.Path] != currentSHA || v.historicalContexts[historicalTranslationContextKey{locale, frozen}].read == nil {
		t.Fatal("history and live coverage observations must both be retained")
	}
	if err := v.verify(); err != nil {
		t.Fatal("recheck historical proof and live coverage", err)
	}
	if err := v.bind(Reference(frozen)); err == nil {
		t.Fatal("frozen SHA accepted by strict current reader")
	}

	g, err := reviewedActivationGlobal(root)
	if err != nil {
		t.Fatal(err)
	}
	var state Locale
	if err := StrictJSON(current, &state); err != nil {
		t.Fatal(err)
	}
	for i := range state.Packages {
		if state.Packages[i].Package == "learn-docs-v1" {
			state.Packages[i].Evidence[1].SHA256 = digest([]byte("unproven receipt"))
			state.Packages[i].EvidenceIdentity = identity(state.Packages[i].Evidence)
		}
	}
	withoutLineage, err := Encode(state)
	if err != nil {
		t.Fatal(err)
	}
	wrong := frozen
	wrong.SHA256 = digest([]byte("wrong historical SHA"))
	for _, tc := range []struct {
		name     string
		ref      i18n.GlossaryArchiveReference
		coverage []byte
	}{
		{"illegal-coverage-bytes", frozen, append(bytes.Clone(current), '\n')},
		{"wrong-historical-sha", wrong, current},
		{"no-valid-lineage", frozen, withoutLineage},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := v.bindHistoricalContext(historicalTranslationContext{locale, func() ([]byte, error) {
				return readReviewedActivationAncestor(root, locale, tc.ref, g, tc.coverage, map[string]bool{})
			}, tc.ref}); err == nil {
				t.Fatal("historical consumer accepted unproven bytes")
			}
		})
	}
	after, err := readRegular(root, frozen.Path)
	if err != nil || !bytes.Equal(current, after) {
		t.Fatal("readonly test changed coverage", err)
	}
}
