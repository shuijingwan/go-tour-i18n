package i18n

import (
	"errors"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

func TestGlossarySuccessorAcceptedRepresentation(t *testing.T) {
	defer contentidentity.BeginMemoization()()
	const locale, first, accepted, next = "zh-CN", "original", "accepted", "incremental"
	root, c, _, _, receipt, original := authorizationMachineFixtureSize(t, 1)
	id := c.TranslationScope[0]
	pkg := c.TranslationPackages[0].ID
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, c, QualityCheckSnapshotOptions{Locale: locale, ContentPackage: pkg, SnapshotID: first}); err != nil {
		t.Fatal(err)
	}
	futureRecord(t, root, c, first, "", "A", "", []string{id})
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: first}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, c, QualityCheckSnapshotOptions{Locale: locale, ContentPackage: pkg, SnapshotID: accepted, FullRereview: true, PreviousSnapshotID: first}); err != nil {
		t.Fatal(err)
	}
	review := func(snapshot, previous string, full bool) {
		t.Helper()
		b, m, err := ExportQualityCheckReviewerBundle(root, c, QualityCheckReviewerBundleOptions{Locale: locale, SnapshotID: snapshot, PreviousSnapshotID: previous, FullRereview: full})
		if err != nil || m.UnitCount != 1 {
			t.Fatal("expected independent review of the reconciled candidate", err)
		}
		o := QualityCheckRecordJudgmentsOptions{Locale: locale, SnapshotID: snapshot, PreviousSnapshotID: previous, FullRereview: full, ReviewerSession: "engineering-fixture", ReviewerBundle: b, Judgments: []QualityCheckJudgment{{UnitID: id, Rating: "A"}}}
		if _, err := RecordQualityCheckJudgments(root, c, o); err != nil {
			t.Fatal(err)
		}
		if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: snapshot, PreviousSnapshotID: previous}); err != nil {
			t.Fatal(err)
		}
		if _, _, err := EstablishCurrentTranslationAuthorization(root, c, locale, snapshot); err != nil {
			t.Fatal(err)
		}
	}
	review(accepted, "", true)
	checkpointGlossary(t, root, "preferred:\n  message: 消息\n", "changed-message")
	// No new mapping is being authorized. Keep the exact receipt and
	// current ordered representation, without the old construction service.
	c.ReplacementResolver = func(string, *Catalog, GlossaryArchiveReference) (*TranslationUnitReplacementResolution, error) {
		return nil, errors.New("unexpected replay of accepted mapping")
	}
	s, _, err := CreateQualityCheckCandidateSnapshot(root, c, QualityCheckSnapshotOptions{Locale: locale, ContentPackage: pkg, SnapshotID: next})
	if err != nil {
		t.Fatal(err)
	}
	if s.CurrentRevision != nil || s.CurrentReattestation == nil || s.CurrentReattestation.Affected != 1 {
		t.Fatal("not an affected-only successor")
	}
	if _, err := BuildQualityCheckScope(root, c, QualityCheckScopeOptions{Locale: locale, SnapshotID: next, PreviousSnapshotID: first}); err == nil {
		t.Fatal("wrong language predecessor accepted")
	}
	review(next, accepted, false)
	writeSnapshotSource(t, root, receipt.Path, append(original, ' '))
	if _, err := AssessCurrentTranslation(root, c, locale, next); err == nil {
		t.Fatal("tampered reconciliation receipt accepted")
	}
}

func TestRepresentationHistoricalAIsSeparateFromCurrentGlossary(t *testing.T) {
	root, c, ids, snapshot := checkpointFixture(t)
	if _, _, err := EstablishCurrentTranslationAuthorization(root, c, "zh-CN", snapshot); err != nil {
		t.Fatal(err)
	}
	checkpointGlossary(t, root, "forbidden:\n  - apple\n", "machine-historical-review")
	normal := newQualityCheckEvaluation(root, "zh-CN", c)
	_, current, err := normal.loadEffectiveQualityCheckResults(snapshot, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := current[ids[0]]; ok {
		t.Fatal("current glossary-invalid Unit carried A")
	}
	original := newQualityCheckEvaluation(root, "zh-CN", c)
	original.originalOnly = true
	_, historical, err := original.loadEffectiveQualityCheckResults(snapshot, map[string]bool{})
	if err != nil || len(historical) != len(ids) {
		t.Fatal("lost trusted historical judgments", historical, err)
	}
	if historical[ids[0]].rating != "A" {
		t.Fatal("historical A rewritten")
	}
	a, err := AssessCurrentTranslation(root, c, "zh-CN", snapshot)
	if err != nil || a.Affected != 1 || a.Compatible != len(ids)-1 {
		t.Fatal("current gate bypassed", a, err)
	}
}
