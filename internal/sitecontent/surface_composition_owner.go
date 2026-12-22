package sitecontent

import (
	"fmt"
	"reflect"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Finding ownership is a view of existing closure/Generation authority. It
// never rewrites scope bytes, fresh/carried roles, or historical judgments.
func sharedCompositionFindingOwner(root string, scope IntegratedSurfaceScope, asset SurfaceAsset) (bool, error) {
	v := newClosureValidation(root)
	ok, err := v.sharedCompositionFindingOwner(root, scope, asset)
	if err == nil {
		err = v.verify()
	}
	return ok && err == nil, err
}

func (v *closureValidation) sharedCompositionFindingOwner(root string, scope IntegratedSurfaceScope, asset SurfaceAsset) (bool, error) {
	if asset.State != "carry" || len(asset.CandidateArtifacts) != 0 || asset.UnitID != "" || !component(asset.Package) {
		return false, nil
	}
	contains := func(refs []Reference, ref Reference) bool {
		for _, r := range refs {
			if r == ref {
				return true
			}
		}
		return false
	}
	for _, ref := range scope.Closures {
		if !contains(asset.Evidence, ref) {
			continue
		}
		for _, anchor := range scope.Reviewed {
			if anchor.Package != asset.Package || anchor.State != "context-review-required" || len(anchor.CandidateArtifacts) == 0 || !contains(anchor.Evidence, ref) {
				continue
			}
			closure, err := compositionClosure(root, ref, scope.Locale, asset.Package)
			if err != nil {
				return false, err
			}
			if closure.PageFinalization == nil {
				return false, fmt.Errorf("shared composition Page finalization missing")
			}
			var final i18n.QualityCheckFinalization
			if err := readReference(root, *closure.PageFinalization, &final); err != nil {
				return false, err
			}
			anchored := false
			for _, candidate := range anchor.CandidateArtifacts {
				for _, u := range final.Units {
					if final.Locale == scope.Locale && candidate.SnapshotID == final.SnapshotID && candidate.Unit.SourcePath == anchor.ID && candidate.Unit.CandidateSHA256 == anchor.TargetSHA && reflect.DeepEqual(candidate.Unit, u.Snapshot) {
						anchored = true
					}
				}
			}
			if !anchored {
				return false, fmt.Errorf("shared composition Page anchor mismatch")
			}
			owner, err := v.compositionStructuredOwner(root, ref, scope.Locale, asset, map[Reference]bool{})
			return owner.Path != "", err
		}
	}
	return false, nil
}

func compositionClosure(root string, ref Reference, locale, pkg string) (*PackageClosure, error) {
	var c PackageClosure
	if err := readReference(root, ref, &c); err != nil {
		return nil, err
	}
	copy := c
	copy.Identity = ""
	if c.Schema != ClosureSchema || c.Identity != identity(copy) || c.Locale != locale || c.Package != pkg || ref.Path != workflowPath(c.Locale, c.Package, "closure", c.Identity) {
		return nil, fmt.Errorf("shared composition closure identity mismatch")
	}
	return &c, nil
}

// Resolve this exact target using the canonical historical Structured inventory.
// The accepted owner follows the authorized delta chain even when an older
// Generation produced byte-identical text. Page eligibility remains separate.
func compositionStructuredOwner(root string, ref Reference, locale string, asset SurfaceAsset, visiting map[Reference]bool) (Reference, error) {
	v := newClosureValidation(root)
	owner, err := v.compositionStructuredOwner(root, ref, locale, asset, visiting)
	if err == nil {
		err = v.verify()
	}
	return owner, err
}

func (v *closureValidation) compositionStructuredOwner(root string, ref Reference, locale string, asset SurfaceAsset, visiting map[Reference]bool) (Reference, error) {
	paths := map[string]bool{}
	for ancestor := range visiting {
		paths[ancestor.Path] = true
	}
	history, err := v.historicalStructuredAsset(root, ref, paths, asset.ID)
	if err != nil {
		return Reference{}, err
	}
	if history.Closure.Locale != locale || history.Closure.Package != asset.Package {
		return Reference{}, fmt.Errorf("shared composition closure identity mismatch")
	}
	owner, ok := history.Owners[asset.ID]
	if !ok || digest(history.Files[asset.ID]) != asset.TargetSHA {
		return Reference{}, fmt.Errorf("shared composition closure/target mismatch")
	}
	generation := history.Generations[owner.Path]
	if generation == nil {
		return Reference{}, fmt.Errorf("shared composition structured owner missing")
	}
	for _, a := range generation.Plan.Assets {
		d := a.Document
		if a.Package != asset.Package || d == nil || d.Path != asset.ID || d.UnitScope == PageContract {
			continue
		}
		// Fresh structured review supports every registered structured asset.
		// The existing carried-composition exception remains shared shell data.
		if asset.State != "review-required" && (d.Contract != ShellExtractionContract || d.Kind != "data") {
			return Reference{}, nil
		}
		return owner, nil
	}
	return Reference{}, fmt.Errorf("shared composition structured owner mismatch")
}
