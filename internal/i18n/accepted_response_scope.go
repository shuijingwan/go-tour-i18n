package i18n

import (
	"fmt"
	"slices"
)

// acceptedResponseCatalog scopes only frozen response reconstruction. The
// caller's current source/protector/validator still uses its complete Catalog.
// Call only after the inherited-lineage selector proves a same-ID decoder, or
// in the explicit current-validation transport branch. A replacement successor
// may legitimately have no same-ID predecessor and must not enter this owner.
// An explicit scope can cross a package era only through formal membership.
func acceptedResponseCatalog(root string, current *Catalog, locale string, record RetranslationBatchUnit) (*Catalog, func() error, error) {
	if current == nil || len(current.TranslationScope) == 0 {
		return current, nil, nil // Preserve the native legacy inventory boundary.
	}
	_, _, _, _, err := translationAuthorizationScope(current)
	if err != nil {
		return nil, nil, err
	}
	if err := ValidateLocaleName(locale); err != nil {
		return nil, nil, err
	}
	if err := validateSnapshotID(record.PreviousSnapshotID); err != nil {
		return nil, nil, err
	}
	path := "data/quality-check-snapshots/" + locale + "/" + record.PreviousSnapshotID + "/manifest.json"
	before, err := readSnapshotReferencedFile(root, path)
	if err != nil {
		return nil, nil, err
	}
	frozen, err := current.readHistoricalQualityCheckSnapshot(root, locale, record.PreviousSnapshotID)
	if err != nil {
		return nil, nil, err
	}
	found := false
	for _, u := range frozen.Units {
		found = found || (u.UnitID == record.UnitID && u.UnitKind == record.UnitKind && u.SourcePath == record.SourcePath && u.SourceSHA256 == record.SourceSHA256)
	}
	if !found {
		return nil, nil, fmt.Errorf("accepted response lacks exact historical Unit/source")
	}
	historical := current
	var membershipCheck func() error
	if !acceptedResponseSourceScope(current, frozen) {
		var resolve func() (*Catalog, error)
		historical, resolve, err = acceptedResponseSourceSuccessor(current, frozen, record)
		if err != nil {
			return nil, nil, err
		}
		if resolve != nil {
			membershipCheck = func() error { _, err := resolve(); return err }
		} else {
			members, check, err := snapshotMembershipCatalogs(root, current)
			if err != nil {
				return nil, nil, err
			}
			historical = members[record.UnitID]
			if historical == nil || check == nil || !acceptedResponseSourceScope(historical, frozen) {
				return nil, nil, fmt.Errorf("accepted response historical scope outside explicit package membership")
			}
			membershipCheck = check
		}
	}
	var representationRefs []GlossaryArchiveReference
	qc014Successor := frozen.SnapshotID == "learn-docs-v1-qc-017" || frozen.SnapshotID == "learn-docs-v1-qc-019"
	if locale == consumedFreshLocale && qc014Successor &&
		frozen.ContentPackage == nil && membershipCheck != nil &&
		!slices.EqualFunc(historical.TranslationScope, frozen.Units, func(id string, unit QualityCheckSnapshotUnit) bool { return id == unit.UnitID }) {
		historical, representationRefs, err = qc014ResponseEventCatalog(root, current, historical, frozen)
	} else {
		historical, representationRefs, err = snapshotRepresentationEvidenceCatalog(root, historical, locale, frozen)
	}
	if err != nil {
		return nil, nil, err
	}
	// Keep an already explicit historical world, rather than rediscovering it
	// among retained representation eras with the same source coordinates.
	// The decoder's existing complete-ID/mapping gates remain unchanged.
	if err := checkSnapshotPackageBinding(root, historical, frozen, false); err != nil {
		return nil, nil, err
	}
	u, err := historical.Unit(record.UnitID)
	if err != nil || u.Kind != record.UnitKind || u.SourcePath != record.SourcePath || u.SourceSHA256 != record.SourceSHA256 {
		return nil, nil, fmt.Errorf("accepted response historical Unit/source identity mismatch")
	}
	check := func() error {
		if membershipCheck != nil {
			if err := membershipCheck(); err != nil {
				return err
			}
		}
		if err := checkFrozenRepresentationReferences(root, representationRefs); err != nil {
			return err
		}
		after, err := readSnapshotReferencedFile(root, path)
		if err != nil || sum(after) != sum(before) {
			return fmt.Errorf("accepted response predecessor Snapshot changed")
		}
		return nil
	}
	if err := check(); err != nil {
		return nil, nil, err
	}
	return historical, check, nil
}

// Resolve the registered source era without rebuilding its unrelated historical
// representation IDs. A full historical catalog caller must still verify its
// complete representation binding; a sealed response can use exact selection.
func acceptedResponseSourceSuccessor(current *Catalog, frozen *QualityCheckSnapshotManifest, record RetranslationBatchUnit) (*Catalog, func() (*Catalog, error), error) {
	pkg, authority, scope, units, err := translationAuthorizationScope(current)
	if err != nil {
		return nil, nil, err
	}
	b := frozen.ContentPackage
	if b == nil || b.ID != pkg || b.ScopeIdentitySHA256 != scope || b.AuthoritySHA256 == authority {
		return nil, nil, nil
	}
	matched := false
	for _, u := range units {
		matched = matched || (u.ID == record.UnitID && u.Kind == record.UnitKind && u.SourcePath == record.SourcePath && u.SourceSHA256 == record.SourceSHA256)
	}
	if !matched {
		return nil, nil, fmt.Errorf("accepted response current Unit/source identity mismatch")
	}
	resolve := func() (*Catalog, error) {
		c, err := HistoricalTranslationPackageCatalog(current, b.ID, b.AuthoritySHA256)
		if err != nil {
			return nil, err
		}
		if !acceptedResponseSourceScope(c, frozen) {
			return nil, fmt.Errorf("accepted response historical source authority mismatch")
		}
		u, err := c.Unit(record.UnitID)
		if err != nil || !c.inTranslationScope(record.UnitID) || u.Kind != record.UnitKind || u.SourcePath != record.SourcePath || u.SourceSHA256 != record.SourceSHA256 {
			return nil, fmt.Errorf("accepted response historical selected Unit/source mismatch")
		}
		return c, nil
	}
	c, err := resolve()
	return c, resolve, err
}

// QC017 and QC019 predate package bindings. Their applied reconciliation
// reference and the verified QC034 continuation supply the historical membership.
func qc014ResponseEventCatalog(root string, current, member *Catalog, snapshot *QualityCheckSnapshotManifest) (*Catalog, []GlossaryArchiveReference, error) {
	qc017 := snapshot.SnapshotID == "learn-docs-v1-qc-017"
	p := current.snapshotConsumedFresh()
	if p == nil || p.proof == nil || p.verifiedRoot != root || p.proof.Locale != snapshot.Locale ||
		p.proof.Package.ID != consumedFreshPackage || p.predecessor == nil || len(p.predecessorRefs) == 0 || len(snapshot.Units) != 49 {
		return nil, nil, fmt.Errorf("%s response requires a verified representation predecessor", snapshot.SnapshotID)
	}
	if err := checkFrozenRepresentationReferences(root, p.predecessorRefs); err != nil {
		return nil, nil, err
	}
	ref, receipt, err := historicalSnapshotMachineReceipt(root, snapshot)
	if err != nil {
		return nil, nil, err
	}
	if qc017 && receipt.Options.ReconciliationID != "learn-docs-qc014-machine-successors" {
		return nil, nil, fmt.Errorf("%s response requires the applied QC014 machine receipt", snapshot.SnapshotID)
	}
	pkg, authority, _, _, err := translationAuthorizationScope(member)
	if err != nil || pkg != consumedFreshPackage || receipt.Options.Package != pkg || receipt.Options.Locale != snapshot.Locale ||
		receipt.Options.PreviousSnapshotID != "learn-docs-v1-qc-014" {
		return nil, nil, fmt.Errorf("%s response reconciliation package mismatch", snapshot.SnapshotID)
	}
	r, err := replacementResolutionInWorld(root, p.predecessor, &TranslationUnitReplacementContext{HistoricalDocuments: receipt.Options.HistoricalDocuments}, true)
	if err != nil {
		return nil, nil, err
	}
	for _, u := range receipt.Units {
		if r.Units[u.Replacement.OldUnitID] != u.Replacement {
			return nil, nil, fmt.Errorf("%s response reconciliation mapping differs from its receipt", snapshot.SnapshotID)
		}
	}
	event := r.EventCatalog
	eventPackage, eventAuthority, _, ordered, err := translationAuthorizationScope(event)
	if err != nil || eventPackage != pkg || eventAuthority != authority || len(ordered) != len(snapshot.Units) {
		return nil, nil, fmt.Errorf("%s response event Catalog package mismatch", snapshot.SnapshotID)
	}
	refs := append([]GlossaryArchiveReference{ref, receipt.Snapshot, receipt.Options.HistoricalDocuments}, p.predecessorRefs...)
	refs = append(refs, r.SuccessorReferences...)
	for i, u := range ordered {
		old := snapshot.Units[i]
		if u.ID != old.UnitID || u.Kind != old.UnitKind || u.SourcePath != old.SourcePath ||
			u.SourceSHA256 != old.SourceSHA256 || sum(u.Source) != old.SourceSHA256 || old.PageSection != nil {
			return nil, nil, fmt.Errorf("%s response event Catalog membership mismatch at index %d", snapshot.SnapshotID, i+1)
		}
		refs = append(refs, GlossaryArchiveReference{Path: old.SourcePath, SHA256: old.SourceSHA256})
	}
	if qc017 {
		// Batch 051 reselects the finalized scope and re-verifies the same
		// machine receipt. Keep the verified event descriptor authoritative in
		// this private view and use its original owner to resolve that receipt.
		frozen := *event
		frozen.HistoricalTranslationPackages = slices.DeleteFunc(slices.Clone(event.HistoricalTranslationPackages), func(d TranslationPackageDescriptor) bool {
			return d.ID == eventPackage && d.AuthoritySHA256 == eventAuthority
		})
		owner, documents, delegate := p.predecessor, receipt.Options.HistoricalDocuments, event.ReplacementResolver
		frozen.ReplacementResolver = func(repo string, c *Catalog, ref GlossaryArchiveReference) (*TranslationUnitReplacementResolution, error) {
			if repo == root && ref == documents {
				return owner.ReplacementResolver(repo, owner, ref)
			}
			if delegate == nil {
				return nil, fmt.Errorf("explicit replacement resolver required")
			}
			return delegate(repo, c, ref)
		}
		return &frozen, refs, nil
	}
	return event, refs, nil
}

func historicalSnapshotMachineReceipt(root string, snapshot *QualityCheckSnapshotManifest) (GlossaryArchiveReference, *RepresentationReconciliation, error) {
	var ref GlossaryArchiveReference
	for _, u := range snapshot.Units {
		if u.RepresentationReconciliation == nil {
			continue
		}
		if ref.Path != "" && ref != *u.RepresentationReconciliation {
			return ref, nil, fmt.Errorf("%s response has ambiguous reconciliation", snapshot.SnapshotID)
		}
		ref = *u.RepresentationReconciliation
	}
	receipt, err := readMachineReceipt(root, ref)
	return ref, receipt, err
}

func acceptedResponseSourceScope(c *Catalog, s *QualityCheckSnapshotManifest) bool {
	_, _, _, ordered, err := translationAuthorizationScope(c)
	if err != nil || len(ordered) != len(s.Units) {
		return false
	}
	for i, u := range ordered {
		old := s.Units[i]
		if u.Kind != old.UnitKind || u.SourcePath != old.SourcePath || u.SourceSHA256 != old.SourceSHA256 {
			return false
		}
	}
	return true
}
