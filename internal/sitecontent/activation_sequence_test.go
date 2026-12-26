package sitecontent

import (
	"bytes"
	"testing"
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
	root := copiedCanonicalLocaleFixture(t)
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
	root := copiedCanonicalLocaleFixture(t)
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
