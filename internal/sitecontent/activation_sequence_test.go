package sitecontent

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// The historical transaction is checked against its own package epochs and
// immutable PASS. The current locale is not an input to this test fixture.
func initialIntegratedActivationFixture(t *testing.T, repository string) (IntegratedSurfaceReceipt, Reference, [][]byte) {
	t.Helper()
	gate := Reference{
		Path:   "data/locale-language/zh-CN/surface/20261011-zh-CN-integrated-surface-002.json",
		SHA256: "9e404e274088ba127792af501c181b10699448be27abb05322ec6580ff0a89ec",
	}
	var r IntegratedSurfaceReceipt
	if err := readReference(repository, gate, &r); err != nil {
		t.Fatal(err)
	}
	frozen, err := readRegular(repository, GlobalPath)
	if err != nil {
		t.Fatal(err)
	}
	var global Global
	if err := StrictJSON(frozen, &global); err != nil {
		t.Fatal(err)
	}
	if err := ValidateGlobal(global); err != nil {
		t.Fatal(err)
	}
	closures, err := readReviewedActivationClosures(repository, r.Scope)
	if err != nil {
		t.Fatal(err)
	}
	state := r.Scope.ExistingCoverage
	states := [][]byte{}
	save := func() {
		t.Helper()
		if err := ValidateLocale(&global, state); err != nil {
			t.Fatal(err)
		}
		b, err := Encode(state)
		if err != nil {
			t.Fatal(err)
		}
		states = append(states, b)
	}
	save()
	for _, name := range []string{"learn-docs-v1", "site-v2-shell"} {
		bound, ok := closures[name]
		if !ok {
			t.Fatal("initial activation closure missing:", name)
		}
		if err := validateHistoricalIntegratedSurface(repository, state.Locale, gate, bound.ref); err != nil {
			t.Fatal(err)
		}
		p, err := packageByID(&global, name)
		if err != nil || p.Identity != bound.c.PackageSHA {
			t.Fatalf("historical package epoch %s: %v", name, err)
		}
		refs := []Reference{bound.ref, gate}
		state.Packages = append(state.Packages, Completion{
			Package: name, State: "complete", PackageIdentity: p.Identity,
			SourceIdentity: p.SourceIdentity, Surfaces: p.Surfaces, Routes: p.Routes,
			RouteFamilies: packageRouteFamilies(p), EvidenceKind: PackageCompletionKind,
			Evidence: refs, EvidenceIdentity: identity(refs), ContextIdentity: bound.c.Identity,
		})
		save()
	}
	return r, gate, states
}

const currentActivationSurface = "data/locale-language/zh-CN/surface/20261223-zh-CN-integrated-surface-full-rereview-006.json"

func currentActivationTransaction(t *testing.T, root string) (IntegratedSurfaceReceipt, Reference, []byte) {
	t.Helper()
	gate, err := ReferenceFile(root, currentActivationSurface)
	if err != nil {
		t.Fatal(err)
	}
	var r IntegratedSurfaceReceipt
	if err := readReference(root, gate, &r); err != nil {
		t.Fatal(err)
	}
	global, err := reviewedActivationGlobal(root)
	if err != nil {
		t.Fatal(err)
	}
	state, err := readLocaleAuthority(root, global, r.Scope.Locale)
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := reviewedActivationBaseline(root, global, r, *state)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Scope.Closures) != 2 {
		t.Fatal("expected two reviewed prospective closures")
	}
	// The reviewed current combination retains the exact Tour units as
	// context and reviews the two Site packages independently.
	tour := map[string]bool{}
	for _, asset := range r.Scope.Carried {
		if asset.Package != "tour-v1" || asset.State != "carry" {
			t.Fatal("unexpected carried package", asset.ID)
		}
		if asset.UnitID != "" {
			if tour[asset.UnitID] {
				t.Fatal("duplicate Tour Unit", asset.UnitID)
			}
			tour[asset.UnitID] = true
		}
	}
	reviewed := map[string]int{}
	for _, asset := range r.Scope.Reviewed {
		reviewed[asset.Package]++
	}
	if len(tour) != 122 || len(reviewed) != 2 || reviewed["learn-docs-v1"] != 109 || reviewed["site-v2-shell"] != 6 {
		t.Fatal("current Surface package split", len(tour), reviewed)
	}
	return r, gate, baseline
}

// Exercise current activation of the exact two published closures only in
// the isolated fixture. The older append epoch is covered by the immutable
// historical transaction fixtures.
func TestIntegratedSurfaceSequentialActivation(t *testing.T) {
	root := activationAuthorizationFixture(t)
	r, gate, before := currentActivationTransaction(t, root)
	writeFixture(t, root, LocalePath(r.Scope.Locale), before)
	plan, err := ApplyActivation(root, r.Scope.Closures[0], digest(before))
	if err != nil || plan.Package != "learn-docs-v1" || plan.Completion.Evidence[1] != gate {
		t.Fatal("first activation must consume the exact prospective Learn/Docs closure", err)
	}
	intermediate, err := readRegular(root, LocalePath(r.Scope.Locale))
	if err != nil {
		t.Fatal(err)
	}
	if digest(intermediate) != "bb51a11bcb449a0b8603b867d7f3833633fbe94648eaa99facc77ce675269b99" {
		t.Fatal("first activation did not reproduce the exact accepted intermediate state")
	}
	plan, err = ActivationPreflight(root, r.Scope.Closures[1])
	if err != nil || plan.Package != "site-v2-shell" || plan.PriorSHA != digest(intermediate) || plan.Completion.Evidence[1] != gate {
		t.Fatal("second preflight did not bind the same Surface and the new CAS state", err)
	}
	after, err := readRegular(root, LocalePath(r.Scope.Locale))
	if err != nil || !bytes.Equal(intermediate, after) {
		t.Fatal("second preflight mutated coverage", err)
	}
}

func TestIntegratedSurfaceActivatedClosurePreflight(t *testing.T) {
	root := activationAuthorizationFixture(t)
	gate, err := ReferenceFile(root, currentActivationSurface)
	if err != nil {
		t.Fatal(err)
	}
	var r IntegratedSurfaceReceipt
	if err := readReference(root, gate, &r); err != nil {
		t.Fatal(err)
	}
	before, err := readRegular(root, LocalePath(r.Scope.Locale))
	if err != nil {
		t.Fatal(err)
	}
	plan, err := ActivationPreflight(root, r.Scope.Closures[1])
	if err != nil || plan.Package != "site-v2-shell" || !plan.AlreadyActive || plan.PriorSHA != digest(before) || plan.Completion.Evidence[1] != gate {
		t.Fatal("repeated preflight must report the exact already-active closure without a replacement", err)
	}
	after, err := readRegular(root, LocalePath(r.Scope.Locale))
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("preflight mutated coverage", err)
	}
}

// An installed registered package can have no native Tour checkpoint. Even
// an ordinary unchanged successor needs the exact prior coverage reference.
func TestRegisteredSurfaceSuccessiveActivations(t *testing.T) {
	const locale, pkg = "en-GB", "site-v2-shell"
	root, previous, _, _ := structuredLifecycleFixture(t, pkg, locale)
	original := mustReadFixture(t, root, LocalePath(locale))
	for _, id := range []string{"ordinary-one", "ordinary-two"} {
		prior := mustReadFixture(t, root, LocalePath(locale))
		f, path, err := FinalizePackageClosure(root, locale, pkg, nil, nil)
		if err != nil || f.StructuredBaseline == nil || *f.StructuredBaseline != previous {
			t.Fatal("successor lost the exact active baseline", id, err)
		}
		ref, err := ReferenceFile(root, path)
		if err != nil {
			t.Fatal(err)
		}
		r, gate := surfaceReceipt(t, root, nil, BuildIntegratedSurfaceScope, []Reference{ref}, id, "passed", nil, locale)
		if r.Scope.FullRereview || len(r.Scope.Reviewed) != 0 || len(r.Scope.Carried) != len(f.Files) {
			t.Fatal("unchanged registered scope expanded", id)
		}
		if err := proveReviewedActivationTransition(root, gate, *r); err != nil {
			t.Fatal("accepted incremental scope cannot authorize replacement", id, err)
		}
		v := newClosureValidation(root)
		v.metrics = map[string]int{}
		plan, err := v.activationPreflight(ref)
		if err != nil || plan.PriorSHA != digest(prior) || plan.AlreadyActive || plan.Completion.Evidence[1] != gate {
			t.Fatal("prospective package", id, err)
		}
		if v.counts["current-closure:"+ref.Path+":"+ref.SHA256] != 1 || v.metrics["closure-call:"+ref.Path] < 2 ||
			v.counts["current-global"] != 1 || v.readonlySuccessors != nil || v.reviewedActivation {
			t.Fatal("preflight lost the closure recheck, shared computation or bounded observation lifetime")
		}
		if id == "ordinary-one" {
			t.Run("late-evidence-change", func(t *testing.T) {
				before := mustReadFixture(t, root, r.Evidence.Path)
				defer writeFixture(t, root, r.Evidence.Path, before)
				changed := false
				probe := newClosureValidation(root)
				probe.profile = func(name string) func() {
					return func() {
						if name == "final-scope-identity" && !changed {
							writeFixture(t, root, r.Evidence.Path, []byte("changed after the complete scope proof"))
							changed = true
						}
					}
				}
				if p, err := probe.activationPreflight(ref); err == nil || p != nil || !changed ||
					!bytes.Equal(prior, mustReadFixture(t, root, LocalePath(locale))) {
					t.Fatal("changed evidence escaped the preflight guard", err)
				}
			})
		}
		if _, err := applyActivationPlan(root, plan, digest([]byte("wrong-prior"))); err == nil ||
			!bytes.Equal(prior, mustReadFixture(t, root, LocalePath(locale))) {
			t.Fatal("stale CAS changed coverage", id, err)
		}
		if _, err := applyActivationPlan(root, plan, plan.PriorSHA); err != nil {
			t.Fatal(err)
		}
		if got, err := RequireIntegratedSurface(root, locale, ref); err != nil || got != gate {
			t.Fatal("post-activation binding", id, err)
		}
		_, l, covered, err := LocalCoverageFiles(root, locale)
		if err != nil || len(l.Packages) != 1 || l.Packages[0].Evidence[0] != ref || len(covered[pkg].Files) != len(f.Files) {
			t.Fatal("coverage consumer", id, err)
		}
		for _, file := range f.Files {
			if digest(covered[pkg].Files[file.Path]) != file.SHA256 {
				t.Fatal("reconstructed bytes changed", id, file.Path)
			}
		}
		previous = ref
	}
	old, err := readHistoricalActivationContext(root, locale, i18n.GlossaryArchiveReference{Path: LocalePath(locale), SHA256: digest(original)})
	if err != nil || !bytes.Equal(old, original) {
		t.Fatal("two successive activations lost the original exact evidence", err)
	}
}

func TestIntegratedSurfaceReceiptAdmission(t *testing.T) {
	root, c, ids := surfaceFixture(t, "xml")
	f := surfaceStart(t, root, c, ids)
	build := surfaceBuilder(t, root, c, &f)
	closure := surfaceDescriptorClosure(t, root, c, f.SnapshotID)
	r, gate := surfaceReceipt(t, root, c, build, []Reference{closure}, "first", "passed", nil)
	saved := mustReadFixture(t, root, gate.Path)
	r.Identity = ""
	input, _ := Encode(r)
	if _, path, err := recordIntegratedSurface(root, input, c, build); err != nil || path != gate.Path {
		t.Fatal("identical record lost idempotence", err)
	}
	r.ReviewID = "second"
	input, _ = Encode(r)
	if _, _, err := recordIntegratedSurface(root, input, c, build); err == nil || !strings.Contains(err.Error(), "already has an Integrated Surface PASS") {
		t.Error("conflicting PASS reached immutable publication", err)
	}
	if _, err := readRegular(root, "data/locale-language/zh-CN/surface/second.json"); !os.IsNotExist(err) {
		t.Error("duplicate gate was published", err)
	}
	if got, err := requireIntegratedSurface(root, "zh-CN", closure, build); err != nil || got != gate || !bytes.Equal(saved, mustReadFixture(t, root, gate.Path)) {
		t.Error("first successful gate is no longer usable", err)
	}
	// A valid outer hash cannot make a contradictory historical PASS usable.
	r.ReviewID = "inconsistent"
	r.ExactFindings = []SurfaceFinding{{ID: "unresolved", Finding: "fixture defect"}}
	inconsistent := sealActivationFixtureReceipt(t, root, r)
	if err := validateHistoricalIntegratedSurface(root, "zh-CN", inconsistent, closure); err == nil {
		t.Error("historical PASS with an unresolved exact finding accepted")
	}
}
