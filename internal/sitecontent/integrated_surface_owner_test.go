package sitecontent

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

func TestIntegratedSurfaceReadonlyOwner(t *testing.T) {
	finish := contentidentity.BeginMemoization()
	defer finish()
	root, closure, _, _ := structuredLifecycleFixture(t, "site-v2-shell")
	refs := []Reference{closure}
	eager := newClosureValidation(root)
	if err := eager.currentInputs("zh-CN"); err != nil {
		t.Fatal(err)
	}
	want, err := eager.buildIntegratedSurfaceScope(root, "zh-CN", refs)
	if err != nil {
		t.Fatal(err)
	}
	if err := eager.verify(); err != nil {
		t.Fatal(err)
	}
	wantBytes, _ := Encode(want)
	var observed *structuredSuccessorValidation
	makeValidation := func() *closureValidation {
		v := newClosureValidation(root)
		v.profile = func(name string) func() {
			if name == "integrated-surface-scope" {
				if v.readonlySuccessors == nil || !v.readonlySuccessors.readonlyOwner {
					t.Fatal("missing readonly invocation owner")
				}
				observed = v.readonlySuccessors
				observed.historicalMetrics = map[string]int{}
			}
			return func() {}
		}
		if err := v.currentInputs("zh-CN"); err != nil {
			t.Fatal(err)
		}
		return v
	}
	var previous *structuredSuccessorValidation
	for invocation := 0; invocation < 2; invocation++ {
		v := makeValidation()
		got, err := v.buildIntegratedSurfaceScopeReadonly(root, "zh-CN", refs)
		if err != nil {
			t.Fatal(err)
		}
		gotBytes, _ := Encode(got)
		owner := observed
		if !bytes.Equal(wantBytes, gotBytes) || got.Identity != want.Identity || v.readonlySuccessors != nil ||
			owner == previous || owner.readonlyOwner || owner.sharedSourceObservation || owner.currentSourcePhase ||
			owner.historicalMetrics["aggregate-verifies"] != 1 || owner.historicalMetrics["BuildGlobal"] != 1 ||
			owner.historicalMetrics["current-source-projection-build"] != 1 {
			t.Fatal("scope bytes/identity, lifetime or final guard changed", owner.historicalMetrics)
		}
		previous = owner
	}
	public, err := BuildIntegratedSurfaceScope(root, "zh-CN", refs)
	publicBytes, _ := Encode(public)
	if err != nil || !bytes.Equal(publicBytes, wantBytes) {
		t.Fatal("public boundary differs", err)
	}
	for _, name := range append(append([]string{}, integratedSurfaceComposition...), integratedSurfaceReviewerAuthorities...) {
		writeFixture(t, root, name, mustSharedFixtureBytes(t, repositoryRoot(t), name))
	}
	bundle, manifest, err := ExportIntegratedSurfaceReviewerBundle(root, IntegratedSurfaceReviewerOptions{Scope: publicBytes})
	if err != nil {
		t.Fatal(err)
	}
	checked, err := CheckIntegratedSurfaceReviewerBundle(root, bundle)
	if err != nil || checked.ScopeIdentity != want.Identity || checked.Scope != manifest.Scope || checked.Scope.SHA256 != digest(wantBytes) {
		t.Fatal("Reviewer Bundle does not preserve the exact scope", err)
	}
	// Mutate an actual source-lineage dependency observed only by the nested
	// owner, after all scope work. The owner's final guard must catch it even
	// when the outer closure graph has no observation of that path.
	v := makeValidation()
	var changed string
	var original []byte
	v.profile = func(name string) func() {
		if name != "integrated-surface-scope" {
			return func() {}
		}
		return func() {
			observed = v.readonlySuccessors
			var paths []string
			for path := range v.readonlySuccessors.guard.deps {
				if _, outer := v.deps[path]; !outer {
					paths = append(paths, path)
				}
			}
			sort.Strings(paths)
			for _, path := range paths {
				b, err := readRegular(root, path)
				if err != nil || len(b) == 0 {
					continue
				}
				changed, original = path, b
				info, err := os.Stat(filepath.Join(root, path))
				if err != nil {
					t.Fatal(err)
				}
				bad := bytes.Clone(b)
				bad[len(bad)/2] ^= 1
				writeFixture(t, root, path, bad)
				if err := os.Chtimes(filepath.Join(root, path), info.ModTime(), info.ModTime()); err != nil {
					t.Fatal(err)
				}
				return
			}
			t.Fatal("fixture has no exclusively nested dependency")
		}
	}
	if _, err := v.buildIntegratedSurfaceScopeReadonly(root, "zh-CN", refs); err == nil || changed == "" ||
		v.readonlySuccessors != nil || observed.readonlyOwner {
		t.Fatal("nested mutation escaped fresh final guard", changed, err)
	}
	writeFixture(t, root, changed, original)
	t.Log("scope bytes/identity unchanged; fresh owner each invocation; final nested same-size/mtime drift rejected")
}

// Exercise the installed projection, including the adopted scope plus its
// successors. The isolated copy allows a late change before the final guard.
func TestReviewedActivationSourceObservation(t *testing.T) {
	t.Cleanup(contentidentity.BeginMemoization())
	root := copiedCanonicalLocaleFixture(t)
	v := newClosureValidation(root)
	var observed *structuredSuccessorValidation
	var global *Global
	err := v.withClosureObservation(func() error {
		observed = v.readonlySuccessors
		observed.builds = map[Reference]int{}
		observed.historicalMetrics = map[string]int{}
		g, err := v.loadCurrent(root)
		if err != nil {
			return err
		}
		global = g
		m, err := loadSourceManifest(root)
		if err != nil || m.Adoption == nil {
			t.Fatal("expected adopted source", err)
		}
		reviewed, err := reviewedActivationGlobal(root, observed)
		if err != nil || !reflect.DeepEqual(reviewed, g) {
			t.Fatal("activation projection differs from current source", err)
		}
		got, err := currentSourceScopeReference(root, reviewed, observed)
		if err != nil || got != m.Adoption.Scope {
			t.Fatal("wrong reviewed source", got, err)
		}
		if _, err := currentSourceScopeReference(t.TempDir(), g, observed); err == nil || !strings.Contains(err.Error(), "invalid source scope observation") {
			t.Fatal("cross-root reuse", err)
		}
		hits := observed.historicalMetrics["source-path-capture-reuse"]
		changed := *g
		changed.PublicName += " changed"
		if _, err := currentSourceScopeReference(root, &changed, observed); err == nil || !strings.Contains(err.Error(), "adopted source scope changed") {
			t.Fatal("accepted different effective scope", err)
		}
		if observed.historicalMetrics["source-path-capture-reuse"] <= hits {
			t.Fatal("effective scope was not independently checked within the observation")
		}
		for _, ref := range g.StructuredSuccessors {
			if observed.builds[ref] != 1 {
				t.Fatal("unexpected successor build count", ref, observed.builds[ref])
			}
		}
		writeFixture(t, root, SourceManifestPath, []byte("changed after scope comparison"))
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), SourceManifestPath) || !strings.Contains(err.Error(), "changed") {
		t.Fatal("missed late source change", err)
	}
	if _, err := currentSourceScopeReference(root, global, observed); err == nil || !strings.Contains(err.Error(), "invalid source scope observation") {
		t.Fatal("owner survived its observation", err)
	}
}
