package i18n

import (
	"fmt"
	"path/filepath"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

// QCResults freezes the primary response lineage. A membership carry retains
// the sibling's actual SourceSnapshotID, including an unfinalized partial QC
// response. Resolve it only through that member's complete accepted history.
type historicalMembershipReviewers struct {
	root, locale string
	catalog      *Catalog
	snapshot     *QualityCheckSnapshotManifest
	finalization *QualityCheckFinalization
	visiting     map[string]bool
	bind         func(string, string) ([]byte, error)
	results      map[string]*QualityCheckResults
	machines     map[string]*machineSelection
	members      map[string]*Catalog
	check        func() error
	proofs       map[*Catalog]*HistoricalFinalizationIntegrity
}

func (h *historicalMembershipReviewers) prepare() error {
	if h.members != nil {
		return nil
	}
	if h.catalog == nil || h.snapshot.ContentPackage == nil {
		return fmt.Errorf("frozen package membership required for sibling Reviewer evidence")
	}
	b := h.snapshot.ContentPackage
	c, err := HistoricalTranslationPackageCatalog(h.catalog, b.ID, b.AuthoritySHA256)
	if err != nil {
		return err
	}
	registeredMembership := c.TranslationPackages[0].Membership
	c, representationRefs, err := snapshotRepresentationEvidenceCatalog(h.root, c, h.locale, h.snapshot)
	if err != nil {
		return err
	}
	if err := checkSnapshotPackageBinding(h.root, c, h.snapshot, false); err != nil {
		return err
	}
	for _, ref := range representationRefs {
		if _, err := h.bind(ref.Path, ref.SHA256); err != nil {
			return err
		}
	}
	// Representation projection can rebuild the ordered Units without the
	// membership declaration. The registered declaration for this exact
	// package authority still has to match the references frozen in Snapshot.
	historical := *c
	historical.TranslationPackages = append([]TranslationPackageDescriptor(nil), c.TranslationPackages...)
	for i, d := range historical.TranslationPackages {
		if d.ID == b.ID && d.AuthoritySHA256 == b.AuthoritySHA256 && d.Membership == nil {
			d.Membership = registeredMembership
		}
		if d.Membership == nil {
			continue
		}
		declaration := *d.Membership
		declaration.References = nil
		for _, ref := range d.Membership.References {
			if ref.Path != "data/content-package-memberships/current.json" {
				declaration.References = append(declaration.References, ref)
			}
		}
		historical.TranslationPackages[i].Membership = &declaration
	}
	c = &historical
	members, check, err := snapshotMembershipCatalogs(h.root, c)
	if err != nil {
		return err
	}
	if len(members) == 0 || check == nil {
		return fmt.Errorf("sibling Reviewer evidence outside formal membership")
	}
	// The caller's live registry cannot add a relationship absent from the
	// finalized Snapshot. Bind the exact declaration already frozen there.
	for _, d := range c.TranslationPackages {
		if d.ID != b.ID || d.AuthoritySHA256 != b.AuthoritySHA256 || d.Membership == nil {
			continue
		}
		for _, ref := range d.Membership.References {
			found := false
			for _, frozen := range b.AuthorityReferences {
				found = found || frozen == ref
			}
			if !found {
				return fmt.Errorf("sibling membership authority not frozen in Snapshot: %s", ref.Path)
			}
			if _, err := h.bind(ref.Path, ref.SHA256); err != nil {
				return err
			}
		}
	}
	h.members, h.check = members, check
	return nil
}

func (h *historicalMembershipReviewers) resolve(u QualityCheckFinalizationUnit) (*QualityCheckResults, *QualityCheckSnapshotManifest, error) {
	if err := h.prepare(); err != nil {
		return nil, nil, err
	}
	member := h.members[u.UnitID]
	if member == nil {
		return nil, nil, fmt.Errorf("Reviewer Unit outside ordered membership")
	}
	proof := h.proofs[member]
	if proof == nil {
		var wanted []QualityCheckFinalizationUnit
		mapped := map[string]*machineSelection{}
		for _, row := range h.finalization.Units {
			if h.members[row.UnitID] != member || h.results[row.SourceSnapshotID] != nil {
				continue
			}
			wanted = append(wanted, row)
			if row.Snapshot.RepresentationReconciliation == nil {
				continue
			}
			if row.Index < 1 || row.Index > len(h.snapshot.Units) || row.UnitID != row.Snapshot.UnitID ||
				!qualityCheckSnapshotIdentityMatches(row.Snapshot, h.snapshot.Units[row.Index-1]) {
				return nil, nil, fmt.Errorf("sibling machine origin differs from finalized Snapshot")
			}
			_, selection, err := machineSnapshotEvidenceInWorld(h.root, h.catalog, h.locale, row.Snapshot, h.machines, true)
			if err != nil {
				return nil, nil, err
			}
			mapped[row.UnitID] = selection
		}
		// Discovery is not proof. Every missing origin for this member must
		// match the same complete finalized accepted set, never a latest/path
		// fallback or a mixture of arbitrary partial Snapshot judgments.
		var scope []*Catalog
		if len(mapped) == 0 {
			scope = []*Catalog{member}
		}
		ids, err := qualityCheckFinalizedSnapshotIDs(h.root, h.locale, scope...)
		if err != nil {
			return nil, nil, err
		}
		for _, id := range ids {
			if h.visiting[id] {
				continue
			}
			path := filepath.ToSlash(qualityCheckFinalizationPath("", h.locale, id))
			data, err := readCompatibilityFile(h.root, path)
			if err != nil {
				return nil, nil, err
			}
			var f QualityCheckFinalization
			if err := contentidentity.StrictJSON(data, &f); err != nil {
				return nil, nil, err
			}
			if len(f.Units) != len(member.TranslationScope) {
				continue
			}
			matches := true
			var resolution *TranslationUnitReplacementResolution
			for _, row := range wanted {
				found := false
				for _, accepted := range f.Units {
					if accepted.SourceSnapshotID != row.SourceSnapshotID || accepted.Rating != "A" {
						continue
					}
					if accepted.UnitID == row.UnitID && qualityCheckSnapshotIdentityMatches(accepted.Snapshot, row.Snapshot) {
						found = true
						break
					}
					if m := mapped[row.UnitID]; m != nil && accepted.UnitID == m.unit.Predecessor.UnitID &&
						qualityCheckSnapshotIdentityMatches(accepted.Snapshot, m.unit.Predecessor) {
						found = true
						resolution = m.ctx.resolution
						break
					}
				}
				matches = matches && found
			}
			if !matches {
				continue
			}
			selected, err := h.siblingFinalizationCatalog(member, f, resolution)
			if err != nil {
				return nil, nil, err
			}
			if _, err := h.bind(path, sum(data)); err != nil {
				return nil, nil, err
			}
			proof, err = verifyHistoricalQualityCheckFinalization(h.root, h.locale, id, selected, h.visiting)
			if err != nil {
				return nil, nil, err // Never hide a failed matching proof by fallback.
			}
			for _, ref := range proof.References {
				if _, err := h.bind(ref.Path, ref.SHA256); err != nil {
					return nil, nil, err
				}
			}
			h.proofs[member] = proof
			break
		}
	}
	if proof == nil {
		return nil, nil, fmt.Errorf("complete membership-authorized sibling finalization required")
	}
	// The sibling proof may carry A from an earlier, unfinalized response.
	// Its QCResults binds both that response SHA and its Snapshot manifest SHA.
	for _, ref := range proof.Finalization.QCResults {
		if ref.SnapshotID != u.SourceSnapshotID {
			continue
		}
		if !validSHA256(ref.SHA256) {
			return nil, nil, fmt.Errorf("sibling Reviewer result lacks frozen SHA")
		}
		data, err := h.bind(ref.Path, ref.SHA256)
		if err != nil {
			return nil, nil, err
		}
		var r QualityCheckResults
		if err := contentidentity.StrictJSON(data, &r); err != nil {
			return nil, nil, err
		}
		path := filepath.ToSlash(qualityCheckSnapshotManifestPath("", h.locale, ref.SnapshotID))
		data, err = h.bind(path, r.SnapshotManifestSHA256)
		if err != nil {
			return nil, nil, err
		}
		var s QualityCheckSnapshotManifest
		if err := contentidentity.StrictJSON(data, &s); err != nil {
			return nil, nil, err
		}
		if r.Locale != h.locale || s.Locale != h.locale || r.SnapshotID != ref.SnapshotID || s.SnapshotID != ref.SnapshotID || r.Rubric != TranslationQualityRubric {
			return nil, nil, fmt.Errorf("sibling original Reviewer result identity mismatch")
		}
		// Both objects came from the exact bytes already structurally validated
		// by the complete sibling proof. No unbound reread supplies their fields.
		return &r, &s, nil // Caller still verifies the exact per-Unit A judgment.
	}
	return nil, nil, fmt.Errorf("sibling proof lacks exact Reviewer source Snapshot")
}

// Select the complete declared sibling in its own representation. A verified
// machine receipt can map the whole sibling scope, including rows whose
// current judgments already come from the primary lineage.
func (h *historicalMembershipReviewers) siblingFinalizationCatalog(member *Catalog, f QualityCheckFinalization, resolution *TranslationUnitReplacementResolution) (*Catalog, error) {
	pkg, authority, scope, ordered, err := translationAuthorizationScope(member)
	if err != nil {
		return nil, err
	}
	var selected *Catalog
	if resolution == nil {
		inventory := *member
		inventory.TranslationScope = nil
		var registered bool
		selected, registered, err = selectSnapshotTranslationPackage(h.root, &inventory, h.locale, f.SnapshotID)
		if err != nil {
			return nil, err
		}
		if !registered {
			return nil, fmt.Errorf("sibling finalization package mismatch")
		}
	} else {
		s, err := h.catalog.readHistoricalQualityCheckSnapshot(h.root, h.locale, f.SnapshotID)
		if err != nil {
			return nil, err
		}
		binding := h.snapshot.ContentPackage
		selected, err = frozenRepresentationMembershipPredecessor(h.catalog, resolution.HistoricalCatalog, s, binding.ID, binding.AuthoritySHA256)
		if err != nil {
			return nil, err
		}
		if selected == nil {
			return nil, fmt.Errorf("sibling finalization lacks exact frozen membership")
		}
		if err := checkSnapshotPackageBinding(h.root, selected, s, false); err != nil {
			return nil, err
		}
	}
	gotPkg, gotAuthority, gotScope, historical, err := translationAuthorizationScope(selected)
	if err != nil || pkg != gotPkg || authority != gotAuthority || scope != gotScope || len(f.Units) != len(ordered) || len(historical) != len(ordered) {
		return nil, fmt.Errorf("sibling finalization package mismatch")
	}
	for i, old := range f.Units {
		current, frozen := ordered[i], historical[i]
		if old.Index != i+1 || old.UnitID != frozen.ID || old.Snapshot.UnitID != frozen.ID || old.Snapshot.UnitKind != current.Kind ||
			old.Snapshot.SourcePath != current.SourcePath || old.Snapshot.SourceSHA256 != current.SourceSHA256 ||
			frozen.Kind != current.Kind || frozen.SourcePath != current.SourcePath || frozen.SourceSHA256 != current.SourceSHA256 {
			return nil, fmt.Errorf("sibling finalization source membership mismatch")
		}
		if resolution != nil {
			m, ok := resolution.Units[frozen.ID]
			if !ok || m.OldUnitID != frozen.ID || m.CurrentUnitID != current.ID ||
				m.SourcePath != current.SourcePath || m.SourceSHA256 != current.SourceSHA256 {
				return nil, fmt.Errorf("sibling finalization lacks exact ordered machine mapping")
			}
		} else if frozen.ID != current.ID {
			return nil, fmt.Errorf("sibling finalization source membership mismatch")
		}
	}
	return selected, nil
}
