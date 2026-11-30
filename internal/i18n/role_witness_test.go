package i18n

import (
	"bytes"
	"strings"
	"testing"
)

func TestRoleIRWitnessIndependentEquality(t *testing.T) {
	in := roleProjectionTestInput(roleProjectionTestSource, 3)
	p, err := buildRoleProjection(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range []int{2, 3} {
		view := p.Views[i]
		w, err := roleEqualityWitness(view, view, []roleChangedBinding{})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = verifyRoleEqualityWitness(view, view, []roleChangedBinding{}, mustJSON(w)); err != nil {
			t.Fatal(err)
		}
		w.Obligations[0].Nodes = []string{}
		w.Identity = roleWitnessIdentity(*w)
		if _, err = verifyRoleEqualityWitness(view, view, []roleChangedBinding{}, mustJSON(w)); err == nil {
			t.Fatal("claimed witness omitted predicate operations")
		}
	}
	changed := strings.ReplaceAll(roleProjectionTestSource, "return a==b", "return a!=b")
	q, err := buildRoleProjection(roleProjectionTestInput(changed, 3))
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range []int{2, 3} {
		if _, err := roleEqualityWitness(p.Views[i], q.Views[i], []roleChangedBinding{}); err == nil {
			t.Fatal("changed V/L operator received equality witness")
		}
	}
	ref := recoveryMemberReference("roles/old-projection.json", mustJSON(p))
	if _, err := roleCoverageWitness(p, q, ref, recoveryMemberReference("roles/current-projection.json", mustJSON(q))); err != nil {
		t.Fatal(err)
	}
	unknown := roleProjectionTestInput(roleProjectionTestSource+"\nfunc unrelated(){}", 3)
	u, err := buildRoleProjection(unknown)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := roleCoverageWitness(p, u, ref, recoveryMemberReference("roles/current-projection.json", mustJSON(u))); err == nil {
		t.Fatal("unknown changed declaration received coverage witness")
	}
	shared := strings.Replace(roleProjectionTestSource, "return a==b", "return helper(a,b)==a", 1)
	a, err := buildRoleProjection(roleProjectionTestInput(shared, 3))
	if err != nil {
		t.Fatal(err)
	}
	b, err := buildRoleProjection(roleProjectionTestInput(strings.Replace(shared, "return a+b", "return a-b", 1), 3))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := roleCoverageWitness(a, b, recoveryMemberReference("roles/old-projection.json", mustJSON(a)), recoveryMemberReference("roles/current-projection.json", mustJSON(b))); err == nil {
		t.Fatal("inseparable changed shared helper received separation witness")
	}
}

func TestRoleIRHistoricalMaterialBinding(t *testing.T) {
	in := roleProjectionTestInput(roleProjectionTestSource, 1)
	s := in.Sources[0]
	d := *s.Evidence.DeclarationOrigin.Historical.Dependency
	archive := *s.Evidence.DeclarationOrigin.Historical
	// This is a material-binding unit test. Formal graph authentication remains
	// exclusively in historicalRoleSources/ReadProducer; this helper cannot adopt
	// a file or grant action eligibility.
	d.LogicalPath = "internal/i18n/legacy.go"
	archive.Dependency = &d
	archive.Member = recoveryMemberReference("formal/proof.json", []byte("declared"))
	got, err := historicalRoleSource(d.LogicalPath, s.Source.Bytes, s.Evidence.Raw, archive, "recorded-supplemental", []RecoveryFileReference{})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Source.Bytes, s.Source.Bytes) || got.Evidence.Build.Language != nil || got.Evidence.DeclarationOrigin.Historical.Dependency.SHA256 != sum(s.Source.Bytes) {
		t.Fatal("old material changed or current build fact filled")
	}
	archive.Dependency.SHA256 = sum([]byte("other bytes"))
	if _, err = historicalRoleSource(d.LogicalPath, s.Source.Bytes, s.Evidence.Raw, archive, "recorded-supplemental", []RecoveryFileReference{}); err == nil {
		t.Fatal("wrong old digest accepted")
	}
	if _, err = historicalRoleSources(nil, nil); err == nil {
		t.Fatal("missing old declaration accepted")
	}
}
