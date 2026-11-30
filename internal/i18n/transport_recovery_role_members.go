package i18n

import (
	"bytes"
	"fmt"
)

// These are sealed derived members, not external selectors. Consumers must
// first independently fresh-reconstruct the authority/epoch. Loading members
// here only verifies their strict type/byte associations; it cannot grant
// currentness or replace a missing source/closure witness.
func readRoleAuthorityCurrentMembers(a *InstalledDerivedTransportRecovery, members map[string][]byte) (*roleProjection, []*roleUnitDependencyProof, error) {
	if a == nil || a.Schema != transportRecoverySchemaV2 || a.roleSeparated == nil {
		return nil, nil, roleIRError("role authority required")
	}
	read := func(ref RecoveryFileReference) ([]byte, error) {
		b, ok := members[ref.Path]
		if !ok || !validRecoveryFileReference(ref) || sum(b) != ref.SHA256 || int64(len(b)) != ref.Size {
			return nil, fmt.Errorf("role authority member byte mismatch: %s", ref.Path)
		}
		return b, nil
	}
	b, err := read(a.roleSeparated.Comparison)
	if err != nil {
		return nil, nil, err
	}
	var comparison roleComparison
	if err = decodeRoleSuccessorWire(b, &comparison); err != nil {
		return nil, nil, err
	}
	if comparison.Schema != roleComparisonSchema || comparison.Identity != roleComparisonIdentity(comparison) || comparison.CurrentProjection.Path != "roles/current-projection.json" || len(comparison.Units) != len(a.RecoveryUnits.UnitIDs) {
		return nil, nil, roleIRError("sealed role comparison identity/inventory")
	}
	direct, err := directUnitsFromRoleComparison(&comparison)
	if err != nil || len(direct) != len(a.DirectDrift) {
		return nil, nil, roleIRError("sealed comparison D differs from authority")
	}
	for i, id := range direct {
		if a.DirectDrift[i].UnitID != id {
			return nil, nil, roleIRError("sealed comparison D order differs from authority")
		}
	}
	b, err = read(comparison.CurrentProjection)
	if err != nil {
		return nil, nil, err
	}
	var p roleProjection
	if err = decodeRoleSuccessorWire(b, &p); err != nil {
		return nil, nil, err
	}
	if p.Schema != roleProjectionSchema || p.Identity != roleProjectionIdentity(p) || p.Producer.Version != 3 || p.Extraction.ID != roleExtractionID || p.Extraction.Version != roleExtractionVersion || p.Extraction.Policy != roleExtractionPolicy() || !bytes.Equal(mustJSON(p.Subject), mustJSON(comparison.Subject)) {
		return nil, nil, roleIRError("sealed current projection identity/domain")
	}
	if p.Subject.Locale != a.Locale || p.Subject.Domain != "original-revision-context" || !bytes.Equal(mustJSON(p.Subject.Package), mustJSON(a.ContentPackage)) || !bytes.Equal(mustJSON(p.Subject.Invocation), mustJSON(a.Predecessor)) || len(p.Views) != 6 || len(comparison.Deltas) != 6 {
		return nil, nil, roleIRError("sealed projection invocation/package/role scope")
	}
	for i, role := range transportRoleOrder {
		view, delta := p.Views[i], comparison.Deltas[i]
		if view.Role != role || view.CodeIdentity != view.Code.Identity || delta.Role != role || delta.CurrentCode != view.CodeIdentity {
			return nil, nil, roleIRError("sealed projection role/delta association")
		}
		if err := validateRoleCode(&view.Code); err != nil {
			return nil, nil, err
		}
	}
	epoch := map[string]RecoveryFileReference{}
	for _, dep := range a.CurrentEpoch {
		epoch[dep.Role+"\x00"+dep.Ref.Path] = dep.Ref
	}
	for _, source := range p.Sources {
		if source.Raw.File == nil || source.Raw.Container != nil || source.Raw.Member != nil || epoch["role-source-current\x00"+source.Path] != *source.Raw.File {
			return nil, nil, roleIRError("sealed current source not bound by exact role epoch")
		}
		copyRef := recoveryMemberReference("roles/sources/"+source.Raw.File.SHA256+".bin", members["roles/sources/"+source.Raw.File.SHA256+".bin"])
		if copyRef.SHA256 != source.Raw.File.SHA256 || copyRef.Size != source.Raw.File.Size {
			return nil, nil, roleIRError("sealed source copy not exact")
		}
		if _, err := read(copyRef); err != nil {
			return nil, nil, err
		}
	}
	for _, implementation := range p.Extraction.Implementation {
		if epoch["role-extraction-implementation\x00"+implementation.Path] != implementation {
			return nil, nil, roleIRError("sealed extractor implementation missing from exact epoch")
		}
	}
	proofs := []*roleUnitDependencyProof{}
	for i, id := range a.RecoveryUnits.UnitIDs {
		row := comparison.Units[i]
		if row.UnitID != id || row.Current.Ref.Path != "roles/unit-dependencies/"+id+"/current.json" {
			return nil, nil, roleIRError("sealed Unit proof order/path")
		}
		b, err = read(row.Current.Ref)
		if err != nil {
			return nil, nil, err
		}
		var proof roleUnitDependencyProof
		if err = decodeRoleSuccessorWire(b, &proof); err != nil {
			return nil, nil, err
		}
		if proof.Schema != roleUnitDependencySchema || proof.Side != "current" || proof.Identity != roleUnitProofIdentity(proof) || proof.Identity != row.Current.Identity || proof.Unit.ID != id || proof.Projection.Ref != comparison.CurrentProjection || proof.Projection.Identity != p.Identity || proof.Variant != row.Variant || !bytes.Equal(mustJSON(proof.Subject), mustJSON(p.Subject)) || proof.Extraction != comparison.Extraction {
			return nil, nil, roleIRError("sealed Unit dependency identity/domain")
		}
		proofs = append(proofs, &proof)
	}
	return &p, proofs, nil
}
