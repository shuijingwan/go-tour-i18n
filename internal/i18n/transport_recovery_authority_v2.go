package i18n

import (
	"encoding/json"
	"fmt"
	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

type roleDeltaReference struct {
	Comparison RecoveryFileReference `json:"comparison"`
	Role       TransportRole         `json:"role_id"`
}
type roleCRegionRef struct {
	Role  TransportRole `json:"role_id"`
	Index int           `json:"index"`
}
type roleDirectUnitDependency struct {
	Comparison             RecoveryFileReference `json:"comparison"`
	UnitComparisonIdentity string                `json:"unit_comparison_identity"`
	OldProof               RecoveryFileReference `json:"old_proof"`
	CurrentProof           RecoveryFileReference `json:"current_proof"`
	AffectedRegions        []roleCRegionRef      `json:"affected_regions"`
}
type roleRecoveryDirectFields struct {
	RoleDeltaRefs             []roleDeltaReference
	ComparisonOldIdentity     string
	ComparisonCurrentIdentity string
	UnitDependency            roleDirectUnitDependency
}
type roleRecoveryAuthorityFields struct {
	Comparison RecoveryFileReference
	Direct     []roleRecoveryDirectFields
}
type roleRecoveryAuthorityWireV2 struct {
	Schema            string                      `json:"schema"`
	Capability        string                      `json:"capability"`
	Locale            string                      `json:"locale"`
	ContentPackage    RecoveryPackage             `json:"content_package"`
	Predecessor       RecoveryInvocation          `json:"predecessor_batch_invocation"`
	LanguageAuthority RecoveryLanguageAuthority   `json:"original_language_authority"`
	DirectDrift       []roleRecoveryDirectV2      `json:"direct_drift_units"`
	RecoveryUnits     RecoveryClosure             `json:"recovery_units"`
	CurrentAssessment RecoveryAssessment          `json:"current_assessment"`
	CurrentEpoch      []RecoveryDependency        `json:"current_epoch"`
	RoleComparison    RecoveryFileReference       `json:"role_comparison"`
	Construction      RecoveryFileReference       `json:"construction"`
	AllowedAction     RecoveryAllowedAction       `json:"allowed_action"`
	Supersedes        *TransportRecoveryReference `json:"supersedes,omitempty"`
	Members           []RecoveryFileReference     `json:"members"`
	Identity          string                      `json:"identity"`
}
type roleRecoveryDirectV2 struct {
	FrozenConstruction          *RecoveryFileReference    `json:"frozen_construction,omitempty"`
	CurrentConstruction         *RecoveryFileReference    `json:"current_construction,omitempty"`
	UnitID                      string                    `json:"unit_id"`
	Classification              string                    `json:"classification"`
	OldProof                    RecoveryFileReference     `json:"old_proof"`
	OldProofIdentity            string                    `json:"old_proof_identity"`
	CurrentProof                RecoveryFileReference     `json:"current_proof"`
	CurrentProofIdentity        string                    `json:"current_proof_identity"`
	OldConstructionIdentity     string                    `json:"derived_old_construction_identity"`
	CurrentConstructionIdentity string                    `json:"current_construction_identity"`
	Dependencies                []RecoveryDependencyDelta `json:"dependency_deltas"`
	RoleDeltaRefs               []roleDeltaReference      `json:"role_delta_refs"`
	ComparisonOldIdentity       string                    `json:"comparison_old_construction_identity"`
	ComparisonCurrentIdentity   string                    `json:"comparison_current_construction_identity"`
	UnitDependency              roleDirectUnitDependency  `json:"unit_dependency"`
}
type recoveryAuthorityV1Wire InstalledDerivedTransportRecovery

func validateRoleRecoveryAuthorityFields(a *InstalledDerivedTransportRecovery) error {
	e := a.roleSeparated
	if e == nil || len(e.Direct) != len(a.DirectDrift) || !validRecoveryFileReference(e.Comparison) || e.Comparison.Path != "roles/comparison.json" {
		return fmt.Errorf("missing v2 role comparison/direct dependency fields")
	}
	members := map[string]RecoveryFileReference{}
	for _, r := range a.Members {
		members[r.Path] = r
	}
	if members[e.Comparison.Path] != e.Comparison {
		return fmt.Errorf("role comparison not inventoried")
	}
	for i, d := range e.Direct {
		if len(d.RoleDeltaRefs) == 0 || !validSHA256(d.ComparisonOldIdentity) || !validSHA256(d.ComparisonCurrentIdentity) || d.ComparisonOldIdentity == d.ComparisonCurrentIdentity {
			return fmt.Errorf("unclassified v2 C role drift")
		}
		seen := map[TransportRole]bool{}
		for _, r := range d.RoleDeltaRefs {
			if r.Comparison != e.Comparison || (r.Role != RoleConstructionContext && r.Role != RoleConstructionCodec) || seen[r.Role] {
				return fmt.Errorf("direct role ref mismatch")
			}
			seen[r.Role] = true
		}
		u := d.UnitDependency
		base := "roles/unit-dependencies/" + a.DirectDrift[i].UnitID + "/"
		if u.Comparison != e.Comparison || !validSHA256(u.UnitComparisonIdentity) || u.OldProof.Path != base+"old.json" || u.CurrentProof.Path != base+"current.json" || members[u.OldProof.Path] != u.OldProof || members[u.CurrentProof.Path] != u.CurrentProof || len(u.AffectedRegions) == 0 {
			return fmt.Errorf("v2 direct Unit dependency proof inventory")
		}
		for _, r := range u.AffectedRegions {
			if !seen[r.Role] || r.Index < 0 {
				return fmt.Errorf("invalid affected C region")
			}
		}
	}
	return nil
}
func (a InstalledDerivedTransportRecovery) MarshalJSON() ([]byte, error) {
	if a.Schema != transportRecoverySchemaV2 {
		return json.Marshal(recoveryAuthorityV1Wire(a))
	}
	if a.roleSeparated == nil || len(a.DirectDrift) != len(a.roleSeparated.Direct) {
		return nil, fmt.Errorf("incomplete v2 role authority")
	}
	w := roleRecoveryAuthorityWireV2{
		Schema:            a.Schema,
		Capability:        a.Capability,
		Locale:            a.Locale,
		ContentPackage:    a.ContentPackage,
		Predecessor:       a.Predecessor,
		LanguageAuthority: a.LanguageAuthority,
		DirectDrift:       []roleRecoveryDirectV2{},
		RecoveryUnits:     a.RecoveryUnits,
		CurrentAssessment: a.CurrentAssessment,
		CurrentEpoch:      a.CurrentEpoch,
		RoleComparison:    a.roleSeparated.Comparison,
		Construction:      a.Construction,
		AllowedAction:     a.AllowedAction,
		Supersedes:        a.Supersedes,
		Members:           a.Members,
		Identity:          a.Identity,
	}
	for i, d := range a.DirectDrift {
		e := a.roleSeparated.Direct[i]
		w.DirectDrift = append(w.DirectDrift, roleRecoveryDirectV2{
			FrozenConstruction:          d.FrozenConstruction,
			CurrentConstruction:         d.CurrentConstruction,
			UnitID:                      d.UnitID,
			Classification:              d.Classification,
			OldProof:                    d.OldProof,
			OldProofIdentity:            d.OldProofIdentity,
			CurrentProof:                d.CurrentProof,
			CurrentProofIdentity:        d.CurrentProofIdentity,
			OldConstructionIdentity:     d.OldConstructionIdentity,
			CurrentConstructionIdentity: d.CurrentConstructionIdentity,
			Dependencies:                d.Dependencies,
			RoleDeltaRefs:               e.RoleDeltaRefs,
			ComparisonOldIdentity:       e.ComparisonOldIdentity,
			ComparisonCurrentIdentity:   e.ComparisonCurrentIdentity,
			UnitDependency:              e.UnitDependency,
		})
	}
	return json.Marshal(w)
}
func (a *InstalledDerivedTransportRecovery) UnmarshalJSON(b []byte) error {
	var h struct {
		Schema string `json:"schema"`
	}
	if err := json.Unmarshal(b, &h); err != nil {
		return err
	}
	if h.Schema == TransportRecoverySchema {
		var w recoveryAuthorityV1Wire
		if err := contentidentity.StrictJSON(b, &w); err != nil {
			return err
		}
		*a = InstalledDerivedTransportRecovery(w)
		return nil
	}
	if h.Schema != transportRecoverySchemaV2 {
		return fmt.Errorf("unsupported recovery schema")
	}
	var w roleRecoveryAuthorityWireV2
	if err := decodeRoleSuccessorWire(b, &w); err != nil {
		return err
	}
	*a = InstalledDerivedTransportRecovery{
		Schema:            w.Schema,
		Capability:        w.Capability,
		Locale:            w.Locale,
		ContentPackage:    w.ContentPackage,
		Predecessor:       w.Predecessor,
		LanguageAuthority: w.LanguageAuthority,
		DirectDrift:       []RecoveryDirectDrift{},
		RecoveryUnits:     w.RecoveryUnits,
		CurrentAssessment: w.CurrentAssessment,
		CurrentEpoch:      w.CurrentEpoch,
		roleSeparated:     &roleRecoveryAuthorityFields{Comparison: w.RoleComparison, Direct: []roleRecoveryDirectFields{}},
		Construction:      w.Construction,
		AllowedAction:     w.AllowedAction,
		Supersedes:        w.Supersedes,
		Members:           w.Members,
		Identity:          w.Identity,
	}
	for _, d := range w.DirectDrift {
		a.DirectDrift = append(a.DirectDrift, RecoveryDirectDrift{
			FrozenConstruction:          d.FrozenConstruction,
			CurrentConstruction:         d.CurrentConstruction,
			UnitID:                      d.UnitID,
			Classification:              d.Classification,
			OldProof:                    d.OldProof,
			OldProofIdentity:            d.OldProofIdentity,
			CurrentProof:                d.CurrentProof,
			CurrentProofIdentity:        d.CurrentProofIdentity,
			OldConstructionIdentity:     d.OldConstructionIdentity,
			CurrentConstructionIdentity: d.CurrentConstructionIdentity,
			Dependencies:                d.Dependencies,
		})
		a.roleSeparated.Direct = append(a.roleSeparated.Direct, roleRecoveryDirectFields{d.RoleDeltaRefs, d.ComparisonOldIdentity, d.ComparisonCurrentIdentity, d.UnitDependency})
	}
	return nil
}
