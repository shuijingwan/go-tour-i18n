package i18n

import (
	"bytes"
	"encoding/json"
	"sort"
	"testing"
)

func recoveryAuthorityProtocolV2Fixture() InstalledDerivedTransportRecovery {
	a := recoverySchemaFixture()
	a.Schema = transportRecoverySchemaV2
	comparison := recoveryMemberReference("roles/comparison.json", []byte("wire-only comparison inventory"))
	prefix := "roles/unit-dependencies/" + a.DirectDrift[0].UnitID + "/"
	old, current := recoveryMemberReference(prefix+"old.json", []byte("wire-only old Unit inventory")), recoveryMemberReference(prefix+"current.json", []byte("wire-only current Unit inventory"))
	a.Members = append(a.Members, comparison, old, current)
	sort.Slice(a.Members, func(i, j int) bool { return a.Members[i].Path < a.Members[j].Path })
	a.roleSeparated = &roleRecoveryAuthorityFields{Comparison: comparison, Direct: []roleRecoveryDirectFields{{RoleDeltaRefs: []roleDeltaReference{{comparison, RoleConstructionContext}}, ComparisonOldIdentity: sum([]byte("old common construction")), ComparisonCurrentIdentity: sum([]byte("current common construction")), UnitDependency: roleDirectUnitDependency{comparison, sum([]byte("Unit comparison identity")), old, current, []roleCRegionRef{{RoleConstructionContext, 0}}}}}}
	a.Identity = transportRecoveryIdentity(a)
	return a
}

func TestTransportRecoveryAuthorityV2Wire(t *testing.T) {
	old := recoverySchemaFixture()
	oldBytes := mustJSON(old)
	var plain recoveryAuthorityV1Wire
	if err := json.Unmarshal(oldBytes, &plain); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(oldBytes, mustJSON(plain)) {
		t.Fatal("v1 canonical bytes changed")
	}
	a := recoveryAuthorityProtocolV2Fixture()
	b := mustJSON(a)
	decoded, e := decodeRecoveryAuthority(b)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(b, mustJSON(decoded)) {
		t.Fatal("v2 typed wire roundtrip changed its identity")
	}
	for _, tc := range []struct {
		name   string
		change func(*InstalledDerivedTransportRecovery)
	}{
		{"missing-comparison", func(a *InstalledDerivedTransportRecovery) { a.roleSeparated.Comparison = RecoveryFileReference{} }},
		{"non-C-direct-role", func(a *InstalledDerivedTransportRecovery) {
			a.roleSeparated.Direct[0].RoleDeltaRefs[0].Role = RoleExecution
		}},
		{"wrong-Unit-proof", func(a *InstalledDerivedTransportRecovery) {
			a.roleSeparated.Direct[0].UnitDependency.OldProof = a.roleSeparated.Direct[0].UnitDependency.CurrentProof
		}},
		{"no-region", func(a *InstalledDerivedTransportRecovery) {
			a.roleSeparated.Direct[0].UnitDependency.AffectedRegions = []roleCRegionRef{}
		}},
		{"equal-common-identities", func(a *InstalledDerivedTransportRecovery) {
			a.roleSeparated.Direct[0].ComparisonCurrentIdentity = a.roleSeparated.Direct[0].ComparisonOldIdentity
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := recoveryAuthorityProtocolV2Fixture()
			tc.change(&v)
			v.Identity = transportRecoveryIdentity(v)
			if _, e := decodeRecoveryAuthority(mustJSON(v)); e == nil {
				t.Fatal("invalid successor role authority accepted")
			}
		})
	}
	unknown := bytes.Replace(b, []byte(`"role_comparison":`), []byte(`"unreviewed_override":false,"role_comparison":`), 1)
	if _, e := decodeRecoveryAuthority(unknown); e == nil {
		t.Fatal("unknown role authority field")
	}
	// Even null successor fields remain forbidden under the original v1 reader.
	unknown = bytes.Replace(oldBytes, []byte(`"construction":`), []byte(`"role_comparison":null,"construction":`), 1)
	if _, e := decodeRecoveryAuthority(unknown); e == nil {
		t.Fatal("successor field smuggled into v1")
	}
}
