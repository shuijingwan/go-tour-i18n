package i18n

import (
	"bytes"
	"strings"
	"testing"
)

// Kernel-level bindings exercise slicing independently of the schema-owned
// approved recipe reader. They are never installed as formal authorities.
func roleUnitKernelInput(t *testing.T, p *roleProjection, side, unit string, index int) roleUnitInput {
	t.Helper()
	unitID := sum([]byte(unit))
	roots := []roleUnitOutputRoot{}
	slots := []roleSemanticSlot{}
	parameters := []roleUnitParameter{}
	for i, role := range []TransportRole{RoleConstructionContext, RoleConstructionCodec} {
		var code RoleCodeCore
		for _, v := range p.Views {
			if v.Role == role {
				code = v.Code
			}
		}
		entry := code.Entries[0]
		portIndex := 0
		if i == 1 {
			portIndex = index
		}
		var result RoleOperand
		for _, n := range code.Nodes {
			if n.Kind == "return" && roleNodeActivation(code, n.ID) == entry.EntryID {
				result = n.Operands[portIndex]
			}
		}
		var typ string
		for _, n := range code.Nodes {
			if n.ID == result.NodeID {
				typ = n.ResultTypes[result.ResultIndex]
			}
		}
		kind := "context"
		if i == 1 {
			kind = "decoder"
		}
		value := sum([]byte("same typed kernel output " + unit + kind))
		roots = append(roots, roleUnitOutputRoot{roleOutputRootID(unitID, "approved-interval", kind), kind, unitID, "approved-interval", role, entry.EntryID, entry.OutputPorts[portIndex], result, typ, value})
		slotKinds := []string{"semantic-context", "unit-source"}
		if i == 1 {
			slotKinds = []string{"formal-input", "protected-baseline"}
		}
		for _, n := range code.Nodes {
			if binding, ok := n.Payload.(*RoleParameterPayload); ok && binding.EntryID == entry.EntryID {
				key := RoleSlotKey{Kind: slotKinds[binding.Index]}
				slots = append(slots, roleSemanticSlot{key, n.ResultTypes[0], sum([]byte(key.Kind)), []RecoveryFileReference{}})
				parameters = append(parameters, roleUnitParameter{role, entry.EntryID, binding.Index, key})
			}
		}
	}
	return roleUnitInput{Projection: p, Reference: recoveryMemberReference("roles/"+side+"-projection.json", mustJSON(p)), Side: side, Unit: roleUnitIdentity{unitID, UnitKindPage, sum([]byte(unit + " source")), sum([]byte(unit + " input"))}, Variant: "approved-interval", Slots: slots, Roots: roots, Parameters: parameters}
}

func TestRoleIRUnitLocalConstructionIntrinsic(t *testing.T) {
	source := strings.Replace(roleProjectionTestSource, "func Root(a,b int64)int64{return helper(a,b)}", "type Value struct{X int64; Y int64};func Root(a,b int64)Value{return Value{X:a,Y:b}}", 1)
	source = strings.Replace(source, "return Root(a,b)", "return Root(a,b).X", 1)
	p, err := buildRoleProjection(roleProjectionTestInput(source, 3))
	if err != nil {
		t.Fatal(err)
	}
	in := roleUnitKernelInput(t, p, "current", "local-structure", 0)
	missing := in
	missing.Parameters = append([]roleUnitParameter{}, in.Parameters[:len(in.Parameters)-1]...)
	if _, err := buildRoleUnitDependency(missing); err == nil {
		t.Fatal("unbound second struct field dependency was omitted")
	}
	proof, err := buildRoleUnitDependency(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(proof.Closure.Intrinsics) != 1 || proof.Closure.Intrinsics[0].ID != "go/new-local" {
		t.Fatal("intrinsic semantic dependency lost")
	}
	if _, err := verifyRoleUnitDependency(in, mustJSON(proof)); err != nil {
		t.Fatal(err)
	}
	proof.Closure.Intrinsics = []RoleIntrinsic{}
	proof.ClosureIdentity = sum(mustJSON(proof.Closure))
	proof.UnitConstructionIdentity = roleUnitConstructionIdentity(proof)
	proof.Identity = roleUnitProofIdentity(*proof)
	if _, err := verifyRoleUnitDependency(in, mustJSON(proof)); err == nil {
		t.Fatal("forged intrinsic omission accepted")
	}
}

func TestRoleIRUnitCalledHelperClosure(t *testing.T) {
	p, err := buildRoleProjection(roleProjectionTestInput(roleProjectionTestSource, 3))
	if err != nil {
		t.Fatal(err)
	}
	in := roleUnitKernelInput(t, p, "current", "helper-result", 0)
	proof, err := buildRoleUnitDependency(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(proof.Closure.Entries) != 2 {
		t.Fatal("transparent helper must expand into its proved root activation", len(proof.Closure.Entries))
	}
	helperCovered := false
	for _, decl := range p.Declarations {
		if decl.Symbol.Name == "helper" && len(decl.NodeIDs) > 0 {
			helperCovered = true
		}
	}
	if !helperCovered {
		t.Fatal("transparent expansion erased helper source coverage")
	}
	if _, err := verifyRoleUnitDependency(in, mustJSON(proof)); err != nil {
		t.Fatal(err)
	}
	proof.Closure.Entries = proof.Closure.Entries[:1]
	proof.ClosureIdentity = sum(mustJSON(proof.Closure))
	proof.UnitConstructionIdentity = roleUnitConstructionIdentity(proof)
	proof.Identity = roleUnitProofIdentity(*proof)
	if _, err := verifyRoleUnitDependency(in, mustJSON(proof)); err == nil {
		t.Fatal("missing required entry accepted")
	}
}

func TestRoleIRUnitDependencyKernel(t *testing.T) {
	source := strings.Replace(roleProjectionTestSource, "func Root(a,b int64)int64{return helper(a,b)}", "func Root(a,b int64)(int64,int64){return a+1,b}", 1)
	// O's unrelated invocation is kept well typed; it does not define C's roots.
	source = strings.Replace(source, "return Root(a,b)", "x,_:=Root(a,b);return x", 1)
	old, e := buildRoleProjection(roleProjectionTestInput(source, 1))
	if e != nil {
		t.Fatal(e)
	}
	current, e := buildRoleProjection(roleProjectionTestInput(strings.Replace(source, "return a+1,b", "return a-1,b", 1), 3))
	if e != nil {
		t.Fatal(e)
	}
	oldBytes, currentBytes := mustJSON(old), mustJSON(current)
	deltas := []roleComparisonDelta{}
	for i, role := range []TransportRole{RoleConstructionContext, RoleConstructionCodec} {
		regions, e := compareRoleCodeRegions(old.Views[i].Code, current.Views[i].Code)
		if e != nil {
			t.Fatal(e)
		}
		deltas = append(deltas, roleComparisonDelta{Role: role, Regions: regions})
	}
	direct := []string{}
	for i, name := range []string{"A", "B"} {
		a, e := buildRoleUnitDependency(roleUnitKernelInput(t, old, "old", name, i))
		if e != nil {
			t.Fatal(name, e)
		}
		b, e := buildRoleUnitDependency(roleUnitKernelInput(t, current, "current", name, i))
		if e != nil {
			t.Fatal(name, e)
		}
		if (a.UnitConstructionIdentity != b.UnitConstructionIdentity) != (i == 0) {
			t.Fatal("whole role/file identity polluted per-Unit closure", name, a.UnitConstructionIdentity, b.UnitConstructionIdentity)
		}
		path := "codec/roles.go"
		role := RoleConstructionCodec
		mismatch := roleExactProofMismatch{Old: recoveryMemberReference("proofs/old.json", oldBytes), Current: recoveryMemberReference("proofs/current.json", currentBytes), Equal: false, Differences: []roleProofDifference{{Kind: "construction-dependency-reference", Path: &path, Role: &role, OldValue: sum(oldBytes), CurrentValue: sum(currentBytes), Evidence: []RecoveryFileReference{}}}}
		comparison, e := compareRoleUnit(a, b, recoveryMemberReference("roles/units/old.json", mustJSON(a)), recoveryMemberReference("roles/units/current.json", mustJSON(b)), deltas, mismatch)
		if e != nil {
			t.Fatal(name, e)
		}
		if comparison.Disposition == "direct-construction-drift" {
			direct = append(direct, name)
		}
		if _, e = verifyRoleUnitDependency(roleUnitKernelInput(t, current, "current", name, i), mustJSON(b)); e != nil {
			t.Fatal(e)
		}
		b.Edges = b.Edges[:0]
		b.Identity = roleUnitProofIdentity(*b)
		if _, e = verifyRoleUnitDependency(roleUnitKernelInput(t, current, "current", name, i), mustJSON(b)); e == nil {
			t.Fatal("manually excluded dependency accepted")
		}
	}
	if len(direct) != 1 || direct[0] != "A" {
		t.Fatal("two exact mismatches require exact D={A}", direct)
	}
	input := roleUnitKernelInput(t, current, "current", "A", 0)
	input.Parameters = []roleUnitParameter{}
	if _, e := buildRoleUnitDependency(input); e == nil {
		t.Fatal("unprovable Unit parameter accepted")
	}
	if !bytes.Equal(mustJSON(old), oldBytes) || !bytes.Equal(mustJSON(current), currentBytes) {
		t.Fatal("Unit projection mutated its immutable role graph")
	}
}
