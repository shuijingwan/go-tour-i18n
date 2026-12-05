package i18n

import (
	"fmt"
	"slices"
)

// FindCurrentScopeTranslationAuthorization reuses the checked scope checkpoint
// for planners. It selects no candidate and never creates authorization.
func FindCurrentScopeTranslationAuthorization(root string, c *Catalog, locale string) (*CurrentTranslationAuthorization, error) {
	return findScopeCurrentAuthorization(root, c, locale)
}

// PrepareFinalizationHistoryCatalog owns the frozen predecessor used by a
// finalized Page package. Only exact Snapshot evidence can prepare it. The
// caller keeps the references guarded for the lifetime of its dependency graph.
func PrepareFinalizationHistoryCatalog(root string, c *Catalog, f QualityCheckFinalization) (*Catalog, []GlossaryArchiveReference, error) {
	ref := GlossaryArchiveReference{f.SnapshotManifestPath, f.SnapshotManifestSHA256}
	data, err := readCompatibilityReference(root, ref)
	if err != nil {
		return nil, nil, err
	}
	_, scoped, p, err := historicalFinalizationSnapshot(root, c, f, data)
	if err != nil || p == nil {
		return scoped, nil, err
	}
	refs, err := consumedFreshHistoricalReferences(p.proof)
	if err != nil {
		return nil, nil, err
	}
	return scoped, slices.Concat([]GlossaryArchiveReference{ref, p.verifiedRef}, refs, p.predecessorRefs), nil
}

// ReadHistoricalTranslationIntegrity consumes an existing flattened immutable
// checkpoint when present, without replaying its current eligibility epoch.
// An enclosing finalized package may supply its verified historical owner for
// an exact registered member. The member retains its own authority and scope.
func ReadHistoricalTranslationIntegrity(root string, c *Catalog, locale, snapshot string, owners ...*Catalog) (*HistoricalFinalizationIntegrity, error) {
	return readHistoricalTranslationIntegrity(root, c, locale, snapshot, nil, owners...)
}

func readHistoricalTranslationIntegrity(root string, c *Catalog, locale, snapshot string, visiting map[string]bool, owners ...*Catalog) (*HistoricalFinalizationIntegrity, error) {
	if len(owners) > 1 {
		return nil, fmt.Errorf("one enclosing finalized package owner required")
	}
	if visiting[snapshot] {
		return nil, fmt.Errorf("historical finalization lineage cycle")
	}
	// A nested legacy read may have no Catalog or no complete registered
	// scope. It has no checkpoint namespace and retains strict reconstruction.
	// A failed lookup in a known scope must still fail closed.
	canReadSealed := visiting == nil
	if !canReadSealed {
		_, _, _, _, err := translationAuthorizationScope(c)
		canReadSealed = err == nil
	}
	if canReadSealed {
		proof, err := loadSealedTranslationHistory(root, c, locale, snapshot)
		if err != nil || proof != nil {
			return proof, err
		}
	}
	var refs []GlossaryArchiveReference
	if len(owners) > 0 {
		var err error
		c, refs, err = historicalTranslationMemberCatalog(root, c, locale, snapshot, owners[0])
		if err != nil {
			return nil, err
		}
	}
	if visiting == nil {
		visiting = map[string]bool{}
	}
	proof, err := verifyHistoricalQualityCheckFinalization(root, locale, snapshot, c, visiting)
	if err != nil {
		return nil, err
	}
	if err := checkFrozenRepresentationReferences(root, refs); err != nil {
		return nil, err
	}
	return proof, nil
}

func historicalTranslationMemberCatalog(root string, c *Catalog, locale, snapshot string, owner *Catalog) (*Catalog, []GlossaryArchiveReference, error) {
	p := owner.snapshotConsumedFresh()
	if p == nil || p.proof == nil || p.predecessor == nil || p.proof.Locale != locale || c == owner {
		return c, nil, nil
	}
	pkg, authority, _, _, err := translationAuthorizationScope(c)
	if err != nil {
		return nil, nil, err
	}
	if pkg != p.proof.Package.ID || len(c.TranslationScope) == 0 {
		return c, nil, nil
	}
	if p.verifiedRoot != root {
		return nil, nil, fmt.Errorf("historical member owner root mismatch")
	}
	members, _, err := snapshotMembershipCatalogs(root, owner)
	if err != nil {
		return nil, nil, err
	}
	member := members[c.TranslationScope[0]]
	if member == nil || !slices.Equal(member.TranslationScope, c.TranslationScope) ||
		member.TranslationPackages[0].ID != pkg || member.TranslationPackages[0].AuthoritySHA256 != authority {
		return c, nil, nil
	}
	s, err := c.readHistoricalQualityCheckSnapshot(root, locale, snapshot)
	if err != nil {
		return nil, nil, err
	}
	historical := *c
	historical.sameUnitProvenanceCatalog = owner
	historical.CandidateSnapshotConsumedFresh = p
	var refs []GlossaryArchiveReference
	if s.ContentPackage == nil &&
		slices.ContainsFunc(s.Units, func(row QualityCheckSnapshotUnit) bool { return row.RepresentationReconciliation != nil }) &&
		!slices.EqualFunc(c.TranslationScope, s.Units, func(id string, row QualityCheckSnapshotUnit) bool { return id == row.UnitID }) {
		if !acceptedResponseSourceScope(c, s) {
			return nil, nil, fmt.Errorf("historical finalization outside authorized member source scope")
		}
		_, receipt, err := historicalSnapshotMachineReceipt(root, s)
		if err != nil {
			return nil, nil, err
		}
		_, eventRefs, err := qc014ResponseEventCatalog(root, owner, c, s)
		if err != nil {
			return nil, nil, err
		}
		refs = eventRefs
		// The Snapshot's machine receipt binds this event only. Other
		// historical revisions in the same finalization have their own worlds.
		documents, delegate := receipt.Options.HistoricalDocuments, c.ReplacementResolver
		historical.ReplacementResolver = func(repo string, scoped *Catalog, ref GlossaryArchiveReference) (*TranslationUnitReplacementResolution, error) {
			if repo == root && ref == documents {
				return p.predecessor.ReplacementResolver(repo, p.predecessor, ref)
			}
			if delegate == nil {
				return nil, fmt.Errorf("explicit replacement resolver required")
			}
			return delegate(repo, scoped, ref)
		}
	}
	return &historical, refs, nil
}
