package i18n

import (
	"strings"
	"testing"
)

func TestRoleIRComparisonRecomputesExactUnitSet(t *testing.T) {
	// A source/graph kernel fixture, not an installed invocation or a schema-
	// owned context/codec constructor. Full producer publication must additionally
	// pass constructionFromRoleProjection and the formal invocation planner.
	source := strings.Replace(roleProjectionTestSource, "func Root(a,b int64)int64{return helper(a,b)}", "func Root(a,b int64)(int64,int64){return a+1,b}", 1)
	source = strings.Replace(source, "return Root(a,b)", "x,_:=Root(a,b);return x", 1)
	a, b := roleProjectionTestInput(source, 1), roleProjectionTestInput(strings.Replace(source, "return a+1,b", "return a-1,b", 1), 3)
	semantic := DerivedTransportSemanticContext{Locale: "en-GB", Package: a.Subject.Package, OrderedScope: []RecoverySourceUnit{}, Dependencies: []RecoveryDependency{}}
	oldConstruction := &DerivedTransportConstruction{Schema: DerivedTransportConstructionSchema, Producer: DerivedTransportProducer{ID: ApprovedIntervalTransportSchema, Version: 1, Implementation: []RecoveryDependency{}}, Decoders: []DerivedDecoderConstruction{}, Dependencies: []RecoveryDependency{}}
	for _, name := range []string{"A", "B"} {
		id := sum([]byte(name))
		semantic.OrderedScope = append(semantic.OrderedScope, RecoverySourceUnit{UnitID: id, Kind: UnitKindPage, Source: recoveryMemberReference("source/"+name+".md", []byte(name)), InputSHA256: sum([]byte(name + " input")), RepresentationIdentity: sum([]byte("representation"))})
		oldConstruction.Decoders = append(oldConstruction.Decoders, DerivedDecoderConstruction{UnitID: id, Variant: "ordinary", Input: name, ProtectedBaseline: name, Tokens: []string{}})
	}
	oldConstruction.SemanticContext = semantic
	oldConstruction.Identity = derivedConstructionIdentity(*oldConstruction)
	currentConstruction := *oldConstruction
	a.Subject.SemanticContext = sum(mustJSON(semantic))
	b.Subject = a.Subject
	old, err := buildRoleProjection(a)
	if err != nil {
		t.Fatal(err)
	}
	current, err := buildRoleProjection(b)
	if err != nil {
		t.Fatal(err)
	}
	in := roleComparisonInput{OldSource: a, CurrentSource: b, OldConstruction: oldConstruction, CurrentConstruction: &currentConstruction}
	for i, name := range []string{"A", "B"} {
		x, y := roleUnitKernelInput(t, old, "old", name, i), roleUnitKernelInput(t, current, "current", name, i)
		for _, input := range []*roleUnitInput{&x, &y} {
			input.Variant = "ordinary"
			for j := range input.Roots {
				input.Roots[j].Variant = "ordinary"
				input.Roots[j].ID = roleOutputRootID(input.Unit.ID, "ordinary", input.Roots[j].Kind)
			}
		}
		in.OldUnits = append(in.OldUnits, x)
		in.CurrentUnits = append(in.CurrentUnits, y)
		path, role := "codec/roles.go", RoleConstructionCodec
		in.Mismatches = append(in.Mismatches, roleExactProofMismatch{Old: recoveryMemberReference("proofs/old/"+name+".json", []byte("old "+name)), Current: recoveryMemberReference("proofs/current/"+name+".json", []byte("current "+name)), Differences: []roleProofDifference{{Kind: "construction-dependency-reference", Path: &path, Role: &role, OldValue: sum(a.Sources[0].Source.Bytes), CurrentValue: sum(b.Sources[0].Source.Bytes), Evidence: []RecoveryFileReference{}}}})
	}
	result, err := buildRoleComparison(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.direct) != 1 || result.direct[0] != sum([]byte("A")) || result.comparison.Units[1].Disposition != "context-only-proof-drift" {
		t.Fatal("exact D must be A", result.direct)
	}
	if result.comparison.Bridge.ID != "legacy-approved-to-role-separated" || len(result.comparison.Nonconstruction) != 4 || len(result.members) < 10 {
		t.Fatal("incomplete version bridge/witness/member set")
	}
	// The graph kernel cannot be relabelled as a full context/decoder producer.
	proofs := []*roleUnitDependencyProof{}
	for _, input := range in.CurrentUnits {
		p, e := buildRoleUnitDependency(input)
		if e != nil {
			t.Fatal(e)
		}
		proofs = append(proofs, p)
	}
	if _, err := constructionFromRoleProjection(current, semantic, currentConstruction.Decoders, proofs); err == nil {
		t.Fatal("scalar kernel roots impersonated the formal context/decoder schema")
	}
	bad := in
	bad.CurrentUnits = append([]roleUnitInput{}, in.CurrentUnits...)
	bad.CurrentUnits[1].Parameters = []roleUnitParameter{}
	if _, err := buildRoleComparison(bad); err == nil {
		t.Fatal("unprovable B produced partial authority")
	}
	bad = in
	bad.CurrentSource = roleProjectionTestInput(strings.Replace(string(b.Sources[0].Source.Bytes), "return a==b", "return a!=b", 1), 3)
	bad.CurrentSource.Subject = b.Subject
	if _, err := buildRoleComparison(bad); err == nil {
		t.Fatal("active V predicate delta received equality witness")
	}
}
