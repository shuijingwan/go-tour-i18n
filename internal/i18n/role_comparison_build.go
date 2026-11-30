package i18n

import "bytes"

// The source/Unit kernels are replayed here. A decoded comparison's hashes and
// pass strings cannot mint this value. The invocation planner must additionally
// authenticate the source universe, schema-owned semantic slot bindings and
// complete original invocation before it can publish a recovery authority.
type roleVerifiedComparison struct {
	comparison roleComparison
	members    map[string][]byte
	direct     []string
}

type roleComparisonInput struct {
	OldSource           roleProjectionInput
	CurrentSource       roleProjectionInput
	OldUnits            []roleUnitInput
	CurrentUnits        []roleUnitInput
	Mismatches          []roleExactProofMismatch
	OldConstruction     *DerivedTransportConstruction
	CurrentConstruction *DerivedTransportConstruction
}

func buildRoleComparison(in roleComparisonInput) (*roleVerifiedComparison, error) {
	old, err := buildRoleProjection(in.OldSource)
	if err != nil {
		return nil, err
	}
	current, err := buildRoleProjection(in.CurrentSource)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(mustJSON(old.Subject), mustJSON(current.Subject)) || !bytes.Equal(mustJSON(old.Extraction), mustJSON(current.Extraction)) || current.Producer.Version != 3 || len(in.OldUnits) == 0 || len(in.OldUnits) > MaxRetranslationExportLimit || len(in.CurrentUnits) != len(in.OldUnits) || len(in.Mismatches) != len(in.OldUnits) {
		return nil, roleIRError("complete role comparison domain/version/scope required")
	}
	members := map[string][]byte{"roles/old-projection.json": mustJSON(old), "roles/current-projection.json": mustJSON(current)}
	ar := recoveryMemberReference("roles/old-projection.json", members["roles/old-projection.json"])
	br := recoveryMemberReference("roles/current-projection.json", members["roles/current-projection.json"])
	bridge := "legacy-approved-to-role-separated"
	if old.Producer.Version == 3 {
		bridge = "role-separated"
	}
	c := roleComparison{Schema: roleComparisonSchema, Extraction: roleUnitExtraction{old.Extraction.ID, old.Extraction.Version, old.Extraction.Policy}, Bridge: roleComparisonBridge{ID: bridge, From: old.Producer.Version, To: 3, Version: 1}, Subject: old.Subject, OldProjection: ar, CurrentProjection: br, Deltas: []roleComparisonDelta{}, Units: []roleUnitComparison{}, Nonconstruction: []roleNonconstructionCheck{}}
	changed, err := roleChangedSourceBindings(old, current, ar, br)
	if err != nil {
		return nil, err
	}
	publishWitness := func(w *roleSeparationWitness) RecoveryFileReference {
		path := "roles/witnesses/" + w.Identity + ".json"
		members[path] = mustJSON(w)
		return recoveryMemberReference(path, members[path])
	}
	for i, role := range transportRoleOrder {
		a, b := old.Views[i], current.Views[i]
		delta := roleComparisonDelta{Role: role, OldCode: a.CodeIdentity, CurrentCode: b.CodeIdentity, Regions: []roleChangedRegion{}, Bindings: append([]roleChangedBinding{}, changed[role]...), Disposition: "equal"}
		if role == RoleConstructionContext || role == RoleConstructionCodec {
			delta.Regions, err = compareRoleCodeRegions(a.Code, b.Code)
			if err != nil {
				return nil, err
			}
			if len(delta.Regions) != 0 {
				delta.Disposition = "construction-dependency"
			}
		} else {
			// Other fixed compatibility witness algorithms must prove their own
			// complete port/guard/effect obligations. An unequal role does not
			// get an equality witness merely because a current validator passed.
			w, e := roleEqualityWitness(a, b, changed[role])
			if e != nil {
				return nil, e
			}
			c.Nonconstruction = append(c.Nonconstruction, roleNonconstructionCheck{role, w.Contract, w.Version, publishWitness(w), "pass"})
		}
		c.Deltas = append(c.Deltas, delta)
	}
	w, err := rolePayloadWitness(in.OldConstruction, in.CurrentConstruction, old, current)
	if err != nil {
		return nil, err
	}
	c.Payload = roleProofCheck{"pass", publishWitness(w)}
	if len(in.OldConstruction.SemanticContext.OrderedScope) != len(in.OldUnits) || len(in.OldConstruction.Decoders) != len(in.OldUnits) { return nil,roleIRError("Unit comparison scope is not complete original context") }
	w, err = roleCoverageWitness(old, current, ar, br)
	if err != nil {
		return nil, err
	}
	c.Coverage = roleProofCheck{"pass", publishWitness(w)}
	seen := map[string]bool{}
	for i, a := range in.OldUnits {
		b := in.CurrentUnits[i]
		if seen[a.Unit.ID] || a.Unit != b.Unit || a.Variant != b.Variant {
			return nil, roleIRError("Unit comparison complete stable order/identity")
		}
		if in.OldConstruction.SemanticContext.OrderedScope[i].UnitID != a.Unit.ID || in.OldConstruction.Decoders[i].UnitID != a.Unit.ID || in.OldConstruction.Decoders[i].Variant != a.Variant { return nil,roleIRError("Unit proof/recipe stable order mismatch") }
		seen[a.Unit.ID] = true
		a.Projection, a.Reference, a.Side = old, ar, "old"
		b.Projection, b.Reference, b.Side = current, br, "current"
		x, e := buildRoleUnitDependency(a)
		if e != nil {
			return nil, e
		}
		y, e := buildRoleUnitDependency(b)
		if e != nil {
			return nil, e
		}
		base := "roles/unit-dependencies/" + a.Unit.ID + "/"
		members[base+"old.json"], members[base+"current.json"] = mustJSON(x), mustJSON(y)
		xr, yr := recoveryMemberReference(base+"old.json", members[base+"old.json"]), recoveryMemberReference(base+"current.json", members[base+"current.json"])
		row, e := compareRoleUnit(x, y, xr, yr, c.Deltas, in.Mismatches[i])
		if e != nil {
			return nil, e
		}
		c.Units = append(c.Units, *row)
	}
	c.Classification = "construction-dependency-drift"
	c.Identity = roleComparisonIdentity(c)
	direct, err := directUnitsFromRoleComparison(&c)
	if err != nil {
		return nil, err
	}
	if len(direct) == 0 {
		allExact := true
		for _, m := range in.Mismatches {
			allExact = allExact && m.Equal
		}
		if allExact {
			c.Classification = "current"
		} else {
			return nil, recoveryTypedBlocker{"NON_CONSTRUCTION_ONLY_MISMATCH", "no Unit has a changed construction dependency closure"}
		}
		c.Identity = roleComparisonIdentity(c)
	}
	members["roles/comparison.json"] = mustJSON(c)
	return &roleVerifiedComparison{c, members, direct}, nil
}
