package sitecontent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Explicit readonly proof of the production binding arguments. Closure/current
// eligibility is checked again by the full Surface builder, not inferred here.
func TestSurfaceCandidateBindingRealReadonly(t *testing.T) {
	out := os.Getenv("GO_TOUR_SURFACE_BINDING_READONLY")
	if out == "" {
		t.Skip("explicit real closure binding proof")
	}
	start := time.Now()
	done := contentidentity.BeginMemoization()
	defer done()
	root := repositoryRoot(t)
	v := newClosureValidation(root)
	results := map[string]any{}
	err := withReadonlyStructuredValidation(root, func(owner *structuredSuccessorValidation) error {
		v.readonlySuccessors = owner
		catalog, err := v.inventoryCatalog()
		if err != nil {
			return err
		}
		tour := *catalog
		tour.TranslationScope = nil
		f, _, err := i18n.RequireCurrentCanonicalQualityCheck(root, "zh-CN", &tour)
		if err != nil {
			return err
		}
		s := &IntegratedSurfaceScope{Locale: "zh-CN"}
		for _, u := range f.Units {
			s.Carried = append(s.Carried, SurfaceAsset{ID: "tu:" + u.UnitID, SourcePath: u.Snapshot.SourcePath, UnitID: u.UnitID, TargetSHA: u.Snapshot.CandidateSHA256})
		}
		if err := BindIntegratedSurfaceCandidates(root, &tour, s, f); err != nil {
			return fmt.Errorf("Tour binding: %w", err)
		}
		results["tour"] = map[string]any{"result": "PASS", "units": len(f.Units)}
		for _, path := range []string{
			"data/site-workflow/zh-CN/learn-docs-v1/closure/a7ac3c4a6f9673a02784b593ca13216f76b6e8f3cb1f83c9a9b277c9940dcf2a.json",
			"data/site-workflow/zh-CN/site-v2-shell/closure/68cd5c0142c1a73e06375d45dce5e45a2f8441f6d682bdf7db58b7b4336d4e42.json",
		} {
			ref, err := ReferenceFile(root, path)
			if err != nil {
				return err
			}
			var closure PackageClosure
			if err := v.readReference(root, ref, &closure); err != nil {
				return err
			}
			c, err := v.packageCatalog(closure.Package)
			if err != nil {
				return err
			}
			s := &IntegratedSurfaceScope{Locale: "zh-CN"}
			for _, f := range closure.Files {
				s.Reviewed = append(s.Reviewed, SurfaceAsset{ID: f.Path, Package: closure.Package, TargetSHA: f.SHA256})
			}
			finals := []*i18n.QualityCheckFinalization{}
			for _, ref := range closurePageFinalizations(&closure) {
				var f i18n.QualityCheckFinalization
				if err := v.readReference(root, ref, &f); err != nil {
					return err
				}
				finals = append(finals, &f)
			}
			begin := time.Now()
			if err := BindIntegratedSurfaceCandidates(root, c, s, finals...); err != nil {
				results[closure.Package] = map[string]any{"result": "FAILED", "error": err.Error(), "current_scope": len(c.TranslationScope)}
				return fmt.Errorf("%s binding: %w", closure.Package, err)
			}
			count := 0
			for _, a := range s.Reviewed {
				count += len(a.CandidateArtifacts)
			}
			if count != len(c.TranslationScope) {
				return fmt.Errorf("binding omitted current Units: %d/%d", count, len(c.TranslationScope))
			}
			results[closure.Package] = map[string]any{"result": "PASS", "current_scope": len(c.TranslationScope), "bound_artifacts": count, "finalizations": len(finals), "seconds": time.Since(begin).Seconds()}
		}
		return v.verify()
	})
	results["seconds"] = time.Since(start).Seconds()
	if err != nil {
		results["error"] = err.Error()
	}
	b, _ := json.MarshalIndent(results, "", "  ")
	if writeErr := os.WriteFile(filepath.Join(out, "targeted-real-probe.json"), append(b, '\n'), 0600); writeErr != nil {
		t.Fatal(writeErr)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Learn/Shell/Tour bindings PASS; readonly probe seconds=%.2f", time.Since(start).Seconds())
}

func TestQC036SurfaceBindingUsesFinalizationHistory(t *testing.T) {
	if os.Getenv("GO_TOUR_QC036_CLOSURE_HISTORY") != "1" {
		t.Skip("requires the recorded QC036 closure and machine receipts")
	}
	defer contentidentity.BeginMemoization()()
	root := repositoryRoot(t)
	v := newClosureValidation(root)
	ref := Reference{"data/site-workflow/zh-CN/learn-docs-v1/closure/7b69b5689cffdf9eee782389d04606914c58b75331c5e5630e50d60ce79c6c99.json", "f9351b6903892d881ab63c6df4523e67e0ced3fae5f889bc581b6688f9cb54a9"}
	var closure PackageClosure
	if err := v.readReference(root, ref, &closure); err != nil {
		t.Fatal(err)
	}
	var f i18n.QualityCheckFinalization
	if err := v.readReference(root, *closure.PageFinalization, &f); err != nil {
		t.Fatal(err)
	}
	c, err := v.packageCatalog(closure.Package)
	if err != nil {
		t.Fatal(err)
	}
	newScope := func() *IntegratedSurfaceScope {
		s := &IntegratedSurfaceScope{Locale: closure.Locale, Closures: []Reference{ref}}
		for _, file := range closure.Files {
			s.Reviewed = append(s.Reviewed, SurfaceAsset{ID: file.Path, Package: closure.Package, TargetSHA: file.SHA256})
		}
		return s
	}
	scope := newScope()
	if err := BindIntegratedSurfaceCandidates(root, c, scope, &f); err != nil {
		t.Fatal(err)
	}
	const path = "_content/doc/tutorial/generics.md"
	const unitID = "044093be1c7e66e84990fe9a66555c6915d8b7218335291cb5cc6badb6888292"
	const receiptSHA = "8f159c38611cd9538c4c71976e66f8191e6fa6007ab18583e983f213b5875324"
	count, found := 0, false
	for _, a := range scope.Reviewed {
		count += len(a.CandidateArtifacts)
		if a.ID == path && len(a.CandidateArtifacts) == 1 {
			u := a.CandidateArtifacts[0].Unit
			found = a.CandidateArtifacts[0].SnapshotID == f.SnapshotID && u.UnitID == unitID && u.Index == 8 &&
				u.RepresentationReconciliation != nil && u.RepresentationReconciliation.SHA256 == receiptSHA
		}
	}
	if count != 51 || !found || c.CandidateSnapshotConsumedFresh != nil ||
		!strings.HasPrefix(c.TranslationScope[25], "99bcfc67") {
		t.Fatal("binding changed the current owner or lost the exact historical artifact")
	}
	wrongManifest := f
	wrongManifest.SnapshotManifestSHA256 = digest(nil)
	if err := BindIntegratedSurfaceCandidates(root, c, newScope(), &wrongManifest); err == nil {
		t.Fatal("binding accepted a wrong finalized Snapshot hash")
	}
	wrongMachine := f
	wrongMachine.Units = append([]i18n.QualityCheckFinalizationUnit(nil), f.Units...)
	badRef := *wrongMachine.Units[7].Snapshot.RepresentationReconciliation
	badRef.SHA256 = digest(nil)
	wrongMachine.Units[7].Snapshot.RepresentationReconciliation = &badRef
	if err := BindIntegratedSurfaceCandidates(root, c, newScope(), &wrongMachine); err == nil || !strings.Contains(err.Error(), "Surface artifact differs from reviewed Snapshot") {
		t.Fatal("binding accepted a machine receipt that differs from the Snapshot", err)
	}
}

func TestSurfaceMachineFindingUsesRegisteredClosureScope(t *testing.T) {
	if os.Getenv("GO_TOUR_QC036_CLOSURE_HISTORY") != "1" {
		t.Skip("requires the recorded QC036 closure and machine receipts")
	}
	defer contentidentity.BeginMemoization()()
	root := repositoryRoot(t)
	ref := Reference{"data/site-workflow/zh-CN/learn-docs-v1/closure/7b69b5689cffdf9eee782389d04606914c58b75331c5e5630e50d60ce79c6c99.json", "f9351b6903892d881ab63c6df4523e67e0ced3fae5f889bc581b6688f9cb54a9"}
	var closure PackageClosure
	if err := readReference(root, ref, &closure); err != nil {
		t.Fatal(err)
	}
	var final i18n.QualityCheckFinalization
	if err := readReference(root, *closure.PageFinalization, &final); err != nil {
		t.Fatal(err)
	}
	u := final.Units[50].Snapshot
	if u.Index != 51 || u.SourcePath != "_content/doc/install.html" ||
		u.RepresentationReconciliation == nil || u.RepresentationReconciliation.SHA256 != "e3f317bdf4219ee7a7a166bbfef3636ca485fe998ac426bfa9c5aabba7cf648d" {
		t.Fatal("expected the recorded QC028 machine successor in QC036")
	}
	a := i18n.SurfaceCandidateArtifact{SnapshotID: final.SnapshotID, Unit: u}
	r := IntegratedSurfaceReceipt{
		Scope: IntegratedSurfaceScope{
			Locale: closure.Locale, Closures: []Reference{ref},
			Carried: []SurfaceAsset{{ID: u.SourcePath, Package: closure.Package, CandidateArtifacts: []i18n.SurfaceCandidateArtifact{a}}},
		},
		ExactFindings: []SurfaceFinding{{ID: u.SourcePath, Class: i18n.SurfaceTranslationUnitLanguage, Finding: "fixture finding", Artifacts: []i18n.SurfaceCandidateArtifact{a}}},
	}
	c, err := newClosureValidation(root).inventoryCatalog()
	if err != nil {
		t.Fatal(err)
	}
	partial := *c
	if err := partial.UseTranslationUnitScope([]string{u.UnitID}); err != nil {
		t.Fatal(err)
	}
	if err := validateIntegratedTUFindings(root, &partial, r); err == nil || !strings.Contains(err.Error(), "complete selected package") {
		t.Fatal("partial scope containing the exact Unit must fail closed", err)
	}
	withoutClosure := r
	withoutClosure.Scope.Closures = nil
	if err := validateIntegratedTUFindings(root, c, withoutClosure); err == nil || !strings.Contains(err.Error(), "Closure-bound finalization") {
		t.Fatal("unbound Snapshot must fail closed", err)
	}
	if err := validateIntegratedTUFindings(root, c, r); err != nil {
		t.Fatal("current machine proof under the registered 51-Unit scope", err)
	}
	if len(c.TranslationScope) != 0 || c.CandidateSnapshotConsumedFresh != nil {
		t.Fatal("finding validation modified the mixed Surface inventory")
	}
}
