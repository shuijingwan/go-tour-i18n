package i18n

import (
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

func TestSnapshotMembershipMachineUsesReceiptOwner(t *testing.T) {
	defer contentidentity.BeginMemoization()()
	root, current, _, plan, _, _ := authorizationMachineFixtureSize(t, 3, 2)
	const locale = "zh-CN"
	d := current.TranslationPackages[0]
	primary := TranslationPackageDescriptor{ID: "fixture-primary", AuthoritySHA256: sum([]byte("fixture primary")), Units: d.Units[:2]}
	sibling := TranslationPackageDescriptor{ID: "fixture-docs-entry", AuthoritySHA256: sum([]byte("fixture sibling")), Units: d.Units[2:]}
	declaration := TranslationPackageMembership{Predecessors: []TranslationPackagePredecessor{
		{primary.ID, primary.AuthoritySHA256}, {sibling.ID, sibling.AuthoritySHA256},
	}}
	data := mustJSON(declaration)
	const path = "fixtures/machine-membership.json"
	writeSnapshotSource(t, root, path, data)
	declaration.References = []GlossaryArchiveReference{{path, sum(data)}}
	current.TranslationPackages[0].Membership = &declaration
	current.HistoricalTranslationPackages = []TranslationPackageDescriptor{primary, sibling}
	members, _, err := snapshotMembershipCatalogs(root, current)
	if err != nil {
		t.Fatal(err)
	}
	id := plan.Receipt.Units[0].Replacement.CurrentUnitID
	member := members[id]
	if member == nil || len(member.TranslationScope) != 1 || member.TranslationPackages[0].ID != sibling.ID {
		t.Fatal("expected distinct historical member", member)
	}
	u, err := current.Unit(id)
	if err != nil {
		t.Fatal(err)
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		t.Fatal(err)
	}
	latest, err := selectLatestRetranslationUnits(root, current, locale)
	if err != nil {
		t.Fatal(err)
	}
	choice := latest.selectedByID[id]
	if choice.machine == nil {
		t.Fatal("expected selected applied machine receipt")
	}
	freshChoice := func() selectedRetranslationUnit {
		out, machine := choice, *choice.machine
		machine.ctx = &machineReconciliationContext{receipt: machine.receipt}
		out.machine = &machine
		return out
	}
	for _, tc := range []struct {
		name   string
		proofs map[*Catalog]*currentTranslationAssessment
	}{
		{"selected-machine", nil},
		{"accepted-machine", map[*Catalog]*currentTranslationAssessment{member: {
			authorization: &CurrentTranslationAuthorization{Units: []CurrentTranslationAssessmentUnit{{
				Snapshot: choice.machine.snapshot(3), ReviewerGlossarySHA: plan.Receipt.GlossarySHA256,
				Classification: "compatible", Validation: "passed",
			}}},
			historical: &historicalInvocationProof{},
		}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, err := validateSnapshotMembershipCandidate(root, current, locale, g, u, freshChoice(), nil, members, tc.proofs, nil)
			if err != nil || v == nil || sum(v.candidate) != choice.machine.unit.Candidate.SHA256 || sum(v.validationData) != choice.machine.unit.Validation.SHA256 {
				t.Fatal("machine proof must use the complete receipt owner", err)
			}
		})
	}
	t.Run("wrong-package", func(t *testing.T) {
		if _, err := validateSnapshotMembershipCandidate(root, member, locale, g, u, freshChoice(), nil, members, nil, nil); err == nil || !strings.Contains(err.Error(), "complete explicit registered package scope required") {
			t.Fatal("sibling scope accepted as machine receipt owner", err)
		}
	})
	t.Run("partial-scope", func(t *testing.T) {
		partial := *current
		partial.TranslationScope = []string{id}
		if _, err := validateSnapshotMembershipCandidate(root, &partial, locale, g, u, freshChoice(), nil, members, nil, nil); err == nil || !strings.Contains(err.Error(), "complete explicit registered package scope required") {
			t.Fatal("partial scope accepted as machine receipt owner", err)
		}
	})
	if !reflect.DeepEqual(current.TranslationScope, []string{d.Units[0].Unit.ID, d.Units[1].Unit.ID, id}) || !reflect.DeepEqual(member.TranslationScope, []string{id}) {
		t.Fatal("machine verification changed caller scopes")
	}
}

// Frozen scope projection is confined to the Snapshot evidence consumer. The
// ordinary current/historical manifest reader never admits arbitrary partials.
func TestSnapshotMembershipDoesNotRelaxCompleteReader(t *testing.T) {
	root, old, _ := packageSnapshotFixture(t)
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, old, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "legacy-complete"}); err != nil {
		t.Fatal(err)
	}
	_, inventory, _ := futureContentFixture(t)
	d := inventory.TranslationPackages[0]
	d.ID = old.TranslationPackages[0].ID
	d.AuthoritySHA256 = sum([]byte("uncomposed-current-source"))
	d.Units = d.Units[:2]
	current := &Catalog{}
	if err := current.RegisterTranslationPackage(d); err != nil {
		t.Fatal(err)
	}
	current.HistoricalTranslationPackages = old.TranslationPackages
	if err := current.UseTranslationPackage(d.ID); err != nil {
		t.Fatal(err)
	}
	for _, today := range []bool{false, true} {
		if _, err := readQualityCheckSnapshot(root, "zh-CN", "legacy-complete", today, current); err == nil || !strings.Contains(err.Error(), "两批页面生成及机器校验全部完成前禁止独立质量审核") {
			t.Fatal("ordinary complete-scope invariant weakened", today, err)
		}
	}
	if members, guard, err := snapshotMembershipCatalogs(root, current); err != nil || len(members) != 0 || guard != nil {
		t.Fatal("uncomposed package acquired membership projection", err)
	}
}

func TestSnapshotMembershipCarryAssessmentClassification(t *testing.T) {
	root, c, ids, snapshot := checkpointFixture(t)
	assessment, err := AssessCurrentTranslation(root, c, "zh-CN", snapshot)
	if err != nil || !assessment.Ready() {
		t.Fatal(assessment, err)
	}
	latest, err := selectLatestRetranslationUnits(root, c, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	g, err := LoadGlossary(root, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	current := *c
	u, err := c.Unit(ids[0])
	if err != nil {
		t.Fatal(err)
	}
	members := map[string]*Catalog{ids[0]: c}
	for _, tc := range []struct {
		name, class, validation string
		pass                    bool
	}{
		{"compatible", "compatible", "passed", true},
		{"affected", "affected", "passed", false},
		{"stale", "stale", "not_run", false},
		{"unknown", "unknown", "not_run", false},
		{"validation-failed", "compatible", "failed", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			local := *assessment
			local.Units = append([]CurrentTranslationAssessmentUnit(nil), assessment.Units...)
			local.Units[0].Classification = tc.class
			local.Units[0].Validation = tc.validation
			local.Identity = authorizationIdentity(local)
			_, err := validateSnapshotMembershipCandidate(root, &current, "zh-CN", g, u, latest.selectedByID[u.ID], nil, members, map[*Catalog]*currentTranslationAssessment{c: {authorization: &local, historical: &historicalInvocationProof{}}}, nil)
			if tc.pass && err != nil {
				t.Fatal(err)
			}
			if !tc.pass && (err == nil || !strings.Contains(err.Error(), "carry ineligible")) {
				t.Fatalf("carry must reject per-Unit assessment: %v", err)
			}
		})
	}
}

func TestSnapshotMembershipAssessmentCommitRechecksAffected(t *testing.T) {
	root, c, ids, snapshot := checkpointFixture(t)
	checkpointGlossary(t, root, "preferred:\n  apple: 苹果\n", "member-affected-review")
	latest, err := selectLatestRetranslationUnits(root, c, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	members := map[string]*Catalog{}
	for _, id := range ids {
		members[id] = c
	}
	assessments, check, err := snapshotMembershipAssessments(root, "zh-CN", c, members, latest, map[*Catalog]string{c: snapshot})
	if err != nil {
		t.Fatal("affected predecessor is assessment evidence, not whole authorization", err)
	}
	if a := assessments[c]; a == nil || a.authorization.Affected != 1 || a.authorization.Compatible != 2 || a.authorization.Ready() {
		t.Fatal("expected non-Ready complete assessment", a)
	}
	if err := check(); err != nil {
		t.Fatal("unchanged non-Ready assessment must recheck", err)
	}
	checkpointGlossary(t, root, "# changed after preflight\n", "member-commit-review")
	if err := check(); err == nil {
		t.Fatal("commit accepted changed current assessment")
	}
}
