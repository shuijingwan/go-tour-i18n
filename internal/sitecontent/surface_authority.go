package sitecontent

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

type integratedScopeBuilder func(string, string, []Reference) (*IntegratedSurfaceScope, error)

// AttachIntegratedSurfaceAuthority supplies independent evidence/current scope
// only. It has no access to generation, attempt selection or QC mutations.
func AttachIntegratedSurfaceAuthority(c *i18n.Catalog) {
	attachIntegratedSurfaceAuthority(c, BuildIntegratedSurfaceScope)
}
func attachIntegratedSurfaceAuthority(c *i18n.Catalog, build integratedScopeBuilder) {
	c.HistoricalContextReader = readHistoricalLanguageContext
	c.HistoricalSurfaceCandidateReader = readConsumedSurfaceCandidateContext
	c.SurfaceAuthorityReader = func(root, locale, reviewID string, current bool, inventory *i18n.Catalog) (*i18n.SurfaceReviewAuthority, error) {
		ref, err := ReferenceFile(root, "data/locale-language/"+locale+"/surface/"+reviewID+".json")
		if err != nil {
			return nil, err
		}
		var r IntegratedSurfaceReceipt
		if err := readReference(root, ref, &r); err != nil {
			return nil, err
		}
		if err := validateIntegratedSurfaceAuthority(root, inventory, r, build, current); err != nil {
			return nil, err
		}
		if r.ReviewID != reviewID || r.Scope.Locale != locale {
			return nil, fmt.Errorf("Surface review locale/id mismatch")
		}
		a := &i18n.SurfaceReviewAuthority{Locale: locale, ReviewID: reviewID, Stage: r.Decision, Receipt: i18n.GlossaryArchiveReference{Path: ref.Path, SHA256: ref.SHA256}, ReceiptIdentity: r.Identity, ScopeIdentity: r.Scope.Identity, Evidence: i18n.GlossaryArchiveReference{Path: r.Evidence.Path, SHA256: r.Evidence.SHA256}, Context: surfaceContextReferences(r.Scope), Findings: r.ExactFindings}
		if !current {
			a.ReadHistoricalTourCandidate = func(root, locale string, ref i18n.GlossaryArchiveReference) ([]byte, error) {
				if locale != r.Scope.Locale {
					return nil, fmt.Errorf("historical Surface context locale mismatch")
				}
				return readHistoricalSurfaceTourCandidate(root, inventory, r.Scope, ref)
			}
		}
		return a, nil
	}
}
func surfaceContextReferences(s IntegratedSurfaceScope) []i18n.GlossaryArchiveReference {
	refs := []Reference{s.UnifiedReview}
	refs = append(refs, s.Closures...)
	refs = append(refs, s.Runtime...)
	for _, a := range append(append([]SurfaceAsset{}, s.Carried...), s.Reviewed...) {
		refs = append(refs, a.Evidence...)
	}
	out := []i18n.GlossaryArchiveReference{}
	seen := map[string]bool{}
	for _, r := range refs {
		if !seen[r.Path] {
			out = append(out, i18n.GlossaryArchiveReference{Path: r.Path, SHA256: r.SHA256})
			seen[r.Path] = true
		}
	}
	return out
}

// Consumed Surface context needs the exact receipt, independent evidence,
// historical context integrity and the selected carried Candidate checkpoint.
// It does not request any authority to reopen or inherit the old findings.
func readConsumedSurfaceCandidateContext(root, locale string, surface, target i18n.GlossaryArchiveReference, inventory *i18n.Catalog) ([]byte, error) {
	var r IntegratedSurfaceReceipt
	if err := readReference(root, Reference(surface), &r); err != nil {
		return nil, err
	}
	if r.Scope.Locale != locale || r.Decision != "failed" ||
		surface.Path != "data/locale-language/"+locale+"/surface/"+r.ReviewID+".json" {
		return nil, fmt.Errorf("consumed Surface context receipt identity mismatch")
	}
	if err := validateIntegratedSurfaceContext(root, r, false); err != nil {
		return nil, err
	}
	if !slices.Contains(surfaceContextReferences(r.Scope), target) {
		return nil, fmt.Errorf("candidate reference outside consumed Surface context")
	}
	return readHistoricalSurfaceTourCandidate(root, inventory, r.Scope, target)
}

func validateIntegratedSurfaceContext(root string, r IntegratedSurfaceReceipt, current bool) error {
	copy := r
	copy.Identity = ""
	s := r.Scope
	s.Identity = ""
	if r.Schema != IntegratedSurfaceSchema || r.Identity != identity(copy) || r.Scope.Identity != identity(s) || !component(r.ReviewID) || !component(r.Reviewer) {
		return fmt.Errorf("Integrated Surface receipt/scope identity mismatch")
	}
	if (r.Decision != "passed" && r.Decision != "failed") || (r.Decision == "failed" && len(r.Findings) == 0) || (r.Decision == "passed" && (len(r.Findings) > 0 || len(r.ExactFindings) > 0)) {
		return fmt.Errorf("Integrated Surface decision/finding mismatch")
	}
	if err := requireIndependentSession(root, r.Scope.Locale, r.Reviewer, "reviewer"); err != nil {
		return err
	}
	evidence, err := readRegular(root, r.Evidence.Path)
	if err != nil || digest(evidence) != r.Evidence.SHA256 || textBytes(evidence) != nil {
		return fmt.Errorf("Surface reviewer evidence changed")
	}
	for _, ref := range surfaceContextReferences(r.Scope) {
		// Historical integrity is the original independent decision, immutable
		// language artifacts and exact candidate bindings. Runtime, coverage,
		// canonical/status/UI/SEO projections are checked by current consumers.
		if !current && (ref.Path == GlobalPath || !strings.HasPrefix(ref.Path, "data/")) {
			continue
		}
		b, err := readRegular(root, ref.Path)
		if err != nil || digest(b) != ref.SHA256 {
			if current && r.Decision == "passed" && ref.Path == LocalePath(r.Scope.Locale) {
				// currentReviewedScope below proves the frozen prior and exact live bytes.
				continue
			}
			if !current && verifyHistoricalActivationContext(root, r.Scope.Locale, ref) == nil {
				continue
			}
			return fmt.Errorf("Surface context changed: %s", ref.Path)
		}
	}
	return nil
}

func validateIntegratedSurfaceAuthority(root string, c *i18n.Catalog, r IntegratedSurfaceReceipt, build integratedScopeBuilder, current bool) error {
	if err := validateIntegratedSurfaceContext(root, r, current); err != nil {
		return err
	}
	if current {
		var want *IntegratedSurfaceScope
		var err error
		if r.Decision == "passed" {
			gate, e := ReferenceFile(root, "data/locale-language/"+r.Scope.Locale+"/surface/"+r.ReviewID+".json")
			if e != nil {
				return e
			}
			want, err = currentReviewedScope(root, r, gate, build)
		} else {
			want, err = build(root, r.Scope.Locale, r.Scope.Closures)
		}
		if err != nil || !reflect.DeepEqual(r.Scope, *want) {
			return fmt.Errorf("Integrated Surface scope/closure stale")
		}
	}
	return validateIntegratedTUFindingsInWorld(root, c, r, !current)
}
func validateIntegratedTUFindings(root string, c *i18n.Catalog, r IntegratedSurfaceReceipt) error {
	return validateIntegratedTUFindingsInWorld(root, c, r, false)
}
func validateIntegratedTUFindingsInWorld(root string, c *i18n.Catalog, r IntegratedSurfaceReceipt, historical bool) error {
	owners, err := reviewedFindingAssets(root, &r)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	artifacts := []i18n.SurfaceCandidateArtifact{}
	machineArtifacts := map[surfaceMachineScope][]i18n.SurfaceCandidateArtifact{}
	var machineScopes []surfaceMachineScope
	for _, f := range r.ExactFindings {
		assets := append([]SurfaceAsset{}, r.Scope.Reviewed...)
		if f.Class == i18n.SurfaceTranslationUnitLanguage {
			assets = append(assets, r.Scope.Carried...)
		}
		if f.Class != i18n.SurfaceTranslationUnitLanguage {
			if len(f.Artifacts) > 0 {
				return fmt.Errorf("non-TU finding cannot claim TU artifacts")
			}
			continue
		}
		if len(f.Artifacts) == 0 || f.Finding == "" {
			return fmt.Errorf("TU finding requires explicit reviewed artifact scope")
		}
		for _, artifact := range f.Artifacts {
			machine := !historical && artifact.Unit.RepresentationReconciliation != nil
			if artifact.Unit.SourcePath != f.ID || seen[artifact.Unit.UnitID] {
				return fmt.Errorf("TU finding source/affected scope mismatch")
			}
			reviewed := false
			for _, a := range assets {
				if machine && a.Package != owners[f.ID].Package {
					continue
				}
				for _, candidate := range a.CandidateArtifacts {
					if reflect.DeepEqual(candidate, artifact) {
						reviewed = true
					}
				}
			}
			if !reviewed {
				return fmt.Errorf("TU finding artifact was not in exact reviewed Surface scope")
			}
			if machine {
				key := surfaceMachineScope{owners[f.ID].Package, artifact.SnapshotID}
				if _, ok := machineArtifacts[key]; !ok {
					machineScopes = append(machineScopes, key)
				}
				machineArtifacts[key] = append(machineArtifacts[key], artifact)
			} else {
				artifacts = append(artifacts, artifact)
			}
			seen[artifact.Unit.UnitID] = true
		}
	}
	if historical {
		return i18n.ValidateReviewedSurfaceCandidateArtifacts(root, c, r.Scope.Locale, artifacts)
	}
	if err := i18n.ValidateSurfaceCandidateArtifacts(root, c, r.Scope.Locale, artifacts); err != nil || len(machineScopes) == 0 {
		return err
	}
	v := newClosureValidation(root)
	for _, key := range machineScopes {
		scoped, err := v.surfaceMachineFindingCatalog(c, r.Scope, key)
		if err != nil {
			return err
		}
		if err := i18n.ValidateSurfaceCandidateArtifacts(root, scoped, r.Scope.Locale, machineArtifacts[key]); err != nil {
			return err
		}
	}
	return v.verify()
}

type surfaceMachineScope struct{ pkg, snapshot string }

// Prepare the existing historical Page owner from the Surface's own sealed
// closures before traversing cross-package structured Generation assessments.
// This is only historical context; current closure eligibility is checked by
// the caller. The same invocation graph guards the bound references.
func (v *closureValidation) prepareSurfacePageHistory(scope IntegratedSurfaceScope) error {
	for _, ref := range scope.Closures {
		var closure PackageClosure
		if err := v.readReference(v.root, ref, &closure); err != nil {
			return err
		}
		if _, err := compositionClosure(v.root, ref, scope.Locale, closure.Package); err != nil {
			return err
		}
		for _, page := range closurePageFinalizations(&closure) {
			var f i18n.QualityCheckFinalization
			if err := v.readReference(v.root, page, &f); err != nil {
				return err
			}
			c, err := v.inventoryCatalog()
			if err != nil {
				return err
			}
			if _, err := v.surfaceMachineFindingCatalog(c, scope, surfaceMachineScope{closure.Package, f.SnapshotID}); err != nil {
				return err
			}
		}
	}
	return nil
}

// A mixed Surface starts with the full inventory. Select the finding owner's
// registered package, then take its historical context from the exact Closure.
// The finding subset never defines a translation package.
func (v *closureValidation) surfaceMachineFindingCatalog(c *i18n.Catalog, scope IntegratedSurfaceScope, owner surfaceMachineScope) (*i18n.Catalog, error) {
	if c == nil {
		return nil, fmt.Errorf("Surface machine finding requires a registered Catalog")
	}
	scoped := *c
	if err := scoped.UseTranslationPackage(owner.pkg); err != nil {
		return nil, err
	}
	if len(c.TranslationScope) != 0 && !slices.Equal(c.TranslationScope, scoped.TranslationScope) {
		return nil, fmt.Errorf("Surface machine finding requires the complete selected package: %s", owner.pkg)
	}
	path := "data/quality-check-snapshots/" + scope.Locale + "/" + owner.snapshot + "/finalization.json"
	var finalRef Reference
	for _, ref := range scope.Closures {
		var closure PackageClosure
		if err := v.readReference(v.root, ref, &closure); err != nil {
			return nil, err
		}
		if closure.Locale != scope.Locale || closure.Package != owner.pkg {
			continue
		}
		for _, page := range closurePageFinalizations(&closure) {
			if page.Path != path {
				continue
			}
			if finalRef.Path != "" {
				return nil, fmt.Errorf("ambiguous Surface machine finding finalization: %s", owner.snapshot)
			}
			finalRef = page
		}
	}
	if finalRef.Path == "" {
		return nil, fmt.Errorf("Surface machine finding requires a Closure-bound finalization: %s", owner.snapshot)
	}
	var final i18n.QualityCheckFinalization
	if err := v.readReference(v.root, finalRef, &final); err != nil {
		return nil, err
	}
	if final.Locale != scope.Locale || final.SnapshotID != owner.snapshot {
		return nil, fmt.Errorf("Surface machine finding finalization identity mismatch: %s", owner.snapshot)
	}
	if scoped.SurfaceAuthorityReader == nil {
		AttachIntegratedSurfaceAuthority(&scoped)
	}
	return v.preparePageHistory(&scoped, final)
}

// BindIntegratedSurfaceCandidates binds the bytes presented to the reviewer.
// Physical-file assets require exact projected candidate SHA; representation
// adapters such as Tour explicitly identify their section before this call.
func BindIntegratedSurfaceCandidates(root string, c *i18n.Catalog, scope *IntegratedSurfaceScope, finalizations ...*i18n.QualityCheckFinalization) error {
	v := newClosureValidation(root)
	if err := v.bindIntegratedSurfaceCandidates(c, scope, finalizations...); err != nil {
		return err
	}
	return v.verify()
}

func (v *closureValidation) bindIntegratedSurfaceCandidates(c *i18n.Catalog, scope *IntegratedSurfaceScope, finalizations ...*i18n.QualityCheckFinalization) error {
	artifacts := []i18n.SurfaceCandidateArtifact{}
	machineBacked := false
	for _, f := range finalizations {
		if f == nil || f.Locale != scope.Locale {
			return fmt.Errorf("Surface candidate locale mismatch")
		}
		for _, u := range f.Units {
			artifacts = append(artifacts, i18n.SurfaceCandidateArtifact{SnapshotID: f.SnapshotID, Unit: u.Snapshot})
			machineBacked = machineBacked || u.Snapshot.RepresentationReconciliation != nil
		}
	}
	// A continuing finalization can own historical machine proofs for its
	// complete current package. Keep the current scope and recover its
	// verified predecessor before replaying any of those proofs.
	if machineBacked && len(finalizations) == 1 {
		var err error
		c, err = v.preparePageHistory(c, *finalizations[0])
		if err != nil {
			return err
		}
	}
	if err := i18n.ValidateSurfaceCandidatePackageArtifacts(v.root, c, scope.Locale, artifacts); err != nil {
		return err
	}
	for _, artifact := range artifacts {
		bound := 0
		for _, assets := range [][]SurfaceAsset{scope.Reviewed, scope.Carried} {
			for i := range assets {
				a := &assets[i]
				if a.SourcePath != artifact.Unit.SourcePath && a.ID != artifact.Unit.SourcePath {
					continue
				}
				// A context section adapter can explicitly bind its exact UnitID. File
				// projection instead requires the candidate's exact bytes.
				if (a.UnitID != "" && a.UnitID == artifact.Unit.UnitID) || (a.UnitID == "" && a.TargetSHA == artifact.Unit.CandidateSHA256) {
					a.SourcePath = artifact.Unit.SourcePath
					a.CandidateArtifacts = append(a.CandidateArtifacts, artifact)
					bound++
				}
			}
		}
		if bound != 1 {
			return fmt.Errorf("Surface candidate requires one exact presented target: %s", artifact.Unit.SourcePath)
		}
	}
	return nil
}
