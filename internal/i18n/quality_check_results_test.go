package i18n

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func recordQualityCheckRatings(t *testing.T, root string, catalog *Catalog, snapshotID, previousSnapshotID, rating string, unitIDs []string) {
	t.Helper()
	// Fixture scopes larger than one invocation still record in legal groups.
	if len(unitIDs) > DefaultQualityCheckBatchLimit {
		recordQualityCheckRatings(t, root, catalog, snapshotID, previousSnapshotID, rating, unitIDs[:DefaultQualityCheckBatchLimit])
		recordQualityCheckRatings(t, root, catalog, snapshotID, previousSnapshotID, rating, unitIDs[DefaultQualityCheckBatchLimit:])
		return
	}
	if _, err := RecordQualityCheckResults(root, catalog, QualityCheckRecordOptions{
		Locale: "zh-CN", SnapshotID: snapshotID, PreviousSnapshotID: previousSnapshotID,
		Rating: rating, UnitIDs: unitIDs, Finding: map[bool]string{true: "test finding"}[rating != "A"],
	}); err != nil {
		t.Fatal(err)
	}
}

func TestQualityCheckScopeFreshLocaleIsFullyPending(t *testing.T) {
	root, catalog, _ := makeRetranslationReviewBatchFixture(t, 3, "qc-001")
	scope, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-001"})
	if err != nil || scope.UnitCount != 3 || scope.CurrentResultCount != 0 || scope.CarryForwardCount != 0 || scope.PendingCount != 3 || scope.ReadyForFinalReview {
		t.Fatalf("fresh scope=%+v err=%v", scope, err)
	}
	for _, pending := range scope.Pending {
		if pending.Reason != QualityCheckScopeReasonMissing || pending.RequiredAction != QualityCheckActionRequired {
			t.Fatalf("fresh pending=%+v", pending)
		}
	}
}

func TestQualityCheckResultsFreshLineageRemainsEmpty(t *testing.T) {
	root, catalog, _ := makeRetranslationReviewBatchFixture(t, 2, "qc-001")
	scope, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-001"})
	if err != nil || scope.PendingCount != 2 || scope.PreviousSnapshotID != "" {
		t.Fatalf("fresh scope=%+v err=%v", scope, err)
	}
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1"})
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/2"})
	snapshot, err := readQualityCheckSnapshot(root, "zh-CN", "qc-001", false)
	if err != nil {
		t.Fatal(err)
	}
	results, err := readQualityCheckResults(root, "zh-CN", snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if results.PreviousSnapshotID != "" || results.ResultCount != 2 {
		t.Fatalf("fresh results lineage=%q count=%d", results.PreviousSnapshotID, results.ResultCount)
	}
}

func TestQualityCheckResultsRevisionLineagePersistsAndResumes(t *testing.T) {
	root, catalog, _ := makeRetranslationReviewBatchFixture(t, 4, "qc-001")
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1", "lesson/2", "lesson/3", "lesson/4"})
	addProcessedPromotionBatch(t, root, catalog, "chatgpt-zh-CN-006", []string{"lesson/2", "lesson/3", "lesson/4"})
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "qc-002"}); err != nil {
		t.Fatal(err)
	}
	prospective, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-002", PreviousSnapshotID: "qc-001"})
	if err != nil || prospective.CarryForwardCount != 1 || prospective.PendingCount != 3 {
		t.Fatalf("prospective revision scope=%+v err=%v", prospective, err)
	}
	recordQualityCheckRatings(t, root, catalog, "qc-002", "qc-001", "A", []string{"lesson/2"})

	snapshot, err := readQualityCheckSnapshot(root, "zh-CN", "qc-002", false)
	if err != nil {
		t.Fatal(err)
	}
	results, err := readQualityCheckResults(root, "zh-CN", snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if results.PreviousSnapshotID != "qc-001" {
		t.Fatalf("persisted previous_snapshot_id=%q", results.PreviousSnapshotID)
	}

	matching, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-002", PreviousSnapshotID: "qc-001"})
	if err != nil || matching.PreviousSnapshotID != "qc-001" {
		t.Fatalf("matching explicit scope=%+v err=%v", matching, err)
	}
	beforeMismatch, err := os.ReadFile(qualityCheckResultsPath(root, "zh-CN", "qc-002"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-002", PreviousSnapshotID: "qc-000"}); err == nil || !strings.Contains(err.Error(), `persisted previous_snapshot_id="qc-001", requested previous_snapshot_id="qc-000"`) {
		t.Fatalf("scope lineage mismatch error=%v", err)
	}
	if _, err := RecordQualityCheckResults(root, catalog, QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: "qc-002", PreviousSnapshotID: "qc-000", UnitIDs: []string{"lesson/3"}, Rating: "A"}); err == nil || !strings.Contains(err.Error(), `persisted previous_snapshot_id="qc-001", requested previous_snapshot_id="qc-000"`) {
		t.Fatalf("record lineage mismatch error=%v", err)
	}
	afterMismatch, err := os.ReadFile(qualityCheckResultsPath(root, "zh-CN", "qc-002"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(beforeMismatch, afterMismatch) {
		t.Fatal("lineage mismatch changed persisted results")
	}

	recordQualityCheckRatings(t, root, catalog, "qc-002", "qc-001", "A", []string{"lesson/3"})
	recordQualityCheckRatings(t, root, catalog, "qc-002", "", "A", []string{"lesson/4"})
	resumed, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-002"})
	if err != nil || resumed.PreviousSnapshotID != "qc-001" || resumed.CarryForwardCount != 1 || resumed.CurrentResultCount != 3 || resumed.PendingCount != 0 || !resumed.ReadyForFinalization {
		t.Fatalf("resumed revision scope=%+v err=%v", resumed, err)
	}
	finalization, _, err := FinalizeQualityCheck(root, catalog, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: "qc-002"})
	if err != nil || len(finalization.QCResults) != 2 || len(finalization.Units) != 4 {
		t.Fatalf("revision finalization=%+v err=%v", finalization, err)
	}
}

func TestQualityCheckResultsRejectEmptyLineageRetrofitAtomically(t *testing.T) {
	root, catalog, _ := makeRetranslationReviewBatchFixture(t, 3, "qc-001")
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1", "lesson/2", "lesson/3"})
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "qc-002"}); err != nil {
		t.Fatal(err)
	}
	recordQualityCheckRatings(t, root, catalog, "qc-002", "", "A", []string{"lesson/1"})
	path := qualityCheckResultsPath(root, "zh-CN", "qc-002")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	assertRejected := func(operation string, err error) {
		t.Helper()
		if err == nil {
			t.Fatalf("%s accepted empty-lineage retrofit", operation)
		}
		for _, want := range []string{`Snapshot "qc-002"`, `persisted previous_snapshot_id=""`, `requested previous_snapshot_id="qc-001"`, "fixed at the first results write", "do not edit quality-check-results.json"} {
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("%s error=%q, want %q", operation, err, want)
			}
		}
		after, readErr := os.ReadFile(path)
		if readErr != nil {
			t.Fatal(readErr)
		}
		if !reflect.DeepEqual(before, after) {
			t.Fatalf("%s changed persisted results", operation)
		}
	}

	gotScope, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-002", PreviousSnapshotID: "qc-001"})
	assertRejected("scope", err)
	if gotScope != nil {
		t.Fatalf("scope retrofit returned a usable scope: %+v", gotScope)
	}
	_, err = RecordQualityCheckResults(root, catalog, QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: "qc-002", PreviousSnapshotID: "qc-001", UnitIDs: []string{"lesson/2"}, Rating: "A"})
	assertRejected("record", err)
	_, err = RecordQualityCheckResultBatch(root, catalog, QualityCheckRecordBatchOptions{Locale: "zh-CN", SnapshotID: "qc-002", PreviousSnapshotID: "qc-001", StartIndex: 2, Limit: 1, Rating: "A"})
	assertRejected("record-batch", err)
}

func TestQualityCheckScopeCarriesOnlyIdentityMatchingA(t *testing.T) {
	root, catalog, _ := makeRetranslationReviewBatchFixture(t, 4, "qc-001")
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1"})
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "B", []string{"lesson/2"})
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "C", []string{"lesson/3"})
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "D", []string{"lesson/4"})
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "qc-002"}); err != nil {
		t.Fatal(err)
	}
	scope, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-002", PreviousSnapshotID: "qc-001"})
	if err != nil || scope.CarryForwardCount != 1 || scope.PendingCount != 3 || scope.ACount != 1 || scope.BCount != 1 || scope.CCount != 1 || scope.DCount != 1 {
		t.Fatalf("incremental scope=%+v err=%v", scope, err)
	}
	if scope.CarryForward[0].UnitID != "lesson/1" || scope.CarryForward[0].FromSnapshotID != "qc-001" {
		t.Fatalf("carry-forward=%+v", scope.CarryForward)
	}
	for _, pending := range scope.Pending {
		if pending.Reason != QualityCheckScopeReasonNonA || pending.RequiredAction != QualityCheckActionRevisionRequired {
			t.Fatalf("non-A pending=%+v", pending)
		}
	}
}

func TestQualityCheckSnapshotIdentityIncludesAllCarryForwardFields(t *testing.T) {
	base := QualityCheckSnapshotUnit{
		UnitID: "lesson/1", UnitKind: UnitKindPage, SelectedBatchID: "chatgpt-zh-CN-001",
		SourcePath: "_content/tour/lesson.article", SourceSHA256: strings.Repeat("1", 64),
		CandidatePath: "data/retranslation-runs/zh-CN/chatgpt-zh-CN-001/candidates/lesson-1.article", CandidateSHA256: strings.Repeat("2", 64),
		ValidationPath: "data/retranslation-runs/zh-CN/chatgpt-zh-CN-001/validation/lesson-1.json", ValidationSHA256: strings.Repeat("3", 64),
		Attempt: 1,
	}
	tests := []struct {
		name   string
		mutate func(*QualityCheckSnapshotUnit)
	}{
		{"source", func(unit *QualityCheckSnapshotUnit) { unit.SourceSHA256 = strings.Repeat("4", 64) }},
		{"candidate", func(unit *QualityCheckSnapshotUnit) { unit.CandidateSHA256 = strings.Repeat("4", 64) }},
		{"validation", func(unit *QualityCheckSnapshotUnit) { unit.ValidationSHA256 = strings.Repeat("4", 64) }},
		{"attempt", func(unit *QualityCheckSnapshotUnit) { unit.Attempt = 2 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			changed := base
			test.mutate(&changed)
			if qualityCheckSnapshotIdentityMatches(changed, base) {
				t.Fatalf("%s identity change was reusable", test.name)
			}
		})
	}
}

func TestQualityCheckScopeRequiresNewQCWhenAnyIdentityFieldChanges(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*QualityCheckSnapshotUnit)
	}{
		{"source", func(unit *QualityCheckSnapshotUnit) { unit.SourceSHA256 = strings.Repeat("4", 64) }},
		{"candidate", func(unit *QualityCheckSnapshotUnit) { unit.CandidateSHA256 = strings.Repeat("4", 64) }},
		{"validation", func(unit *QualityCheckSnapshotUnit) { unit.ValidationSHA256 = strings.Repeat("4", 64) }},
		{"attempt", func(unit *QualityCheckSnapshotUnit) { unit.Attempt++ }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root, catalog, _ := makeRetranslationReviewBatchFixture(t, 1, "qc-001")
			recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1"})
			if _, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "qc-002"}); err != nil {
				t.Fatal(err)
			}
			manifest, err := readQualityCheckSnapshot(root, "zh-CN", "qc-002", false)
			if err != nil {
				t.Fatal(err)
			}
			test.mutate(&manifest.Units[0])
			if err := writeTranslationJSON(qualityCheckSnapshotManifestPath(root, "zh-CN", "qc-002"), manifest); err != nil {
				t.Fatal(err)
			}
			scope, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-002", PreviousSnapshotID: "qc-001"})
			if err != nil || scope.CarryForwardCount != 0 || scope.ACount != 0 || scope.PendingCount != 1 {
				t.Fatalf("%s scope=%+v err=%v", test.name, scope, err)
			}
			if pending := scope.Pending[0]; pending.Reason != QualityCheckScopeReasonIdentityChanged || pending.RequiredAction != QualityCheckActionRequired {
				t.Fatalf("%s pending=%+v", test.name, pending)
			}
		})
	}
}

func TestQualityCheckScopeDoesNotCarryAcrossGlossaryChange(t *testing.T) {
	root, catalog, _ := makeRetranslationReviewBatchFixture(t, 1, "qc-001")
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1"})
	glossaryPath := filepath.Join(root, "locales", "zh-CN", "glossary.yaml")
	data, err := os.ReadFile(glossaryPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(glossaryPath, append(data, []byte("# quality policy changed\n")...), 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := RecordGlossaryReview(root, "zh-CN", "changed-review", "independent-reviewer", "passed", nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "qc-002"}); err != nil {
		t.Fatal(err)
	}
	scope, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-002", PreviousSnapshotID: "qc-001"})
	if err != nil || scope.CarryForwardCount != 0 || scope.PendingCount != 1 {
		t.Fatalf("glossary scope=%+v err=%v", scope, err)
	}
	if pending := scope.Pending[0]; pending.Reason != QualityCheckScopeReasonGlossaryChanged || pending.RequiredAction != QualityCheckActionRequired {
		t.Fatalf("glossary pending=%+v", pending)
	}
}

func TestQualityCheckScopeDoesNotCarryAcrossRubricChange(t *testing.T) {
	root, catalog, _ := makeRetranslationReviewBatchFixture(t, 1, "qc-001")
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1"})
	snapshot, err := readQualityCheckSnapshot(root, "zh-CN", "qc-001", false)
	if err != nil {
		t.Fatal(err)
	}
	results, err := readQualityCheckResults(root, "zh-CN", snapshot)
	if err != nil {
		t.Fatal(err)
	}
	results.Rubric = "translation-quality/old"
	if err := writeQualityCheckResults(qualityCheckResultsPath(root, "zh-CN", "qc-001"), results); err != nil {
		t.Fatal(err)
	}
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "qc-002"}); err != nil {
		t.Fatal(err)
	}
	scope, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-002", PreviousSnapshotID: "qc-001"})
	if err != nil || scope.CarryForwardCount != 0 || scope.PendingCount != 1 {
		t.Fatalf("rubric scope=%+v err=%v", scope, err)
	}
	if pending := scope.Pending[0]; pending.Reason != QualityCheckScopeReasonRubricChanged || pending.RequiredAction != QualityCheckActionRequired {
		t.Fatalf("rubric pending=%+v", pending)
	}
}

func TestQualityCheckScopeRevisionCarries119AndRequiresExactlyThree(t *testing.T) {
	root, catalog, firstBatch := makeRetranslationReviewBatchFixture(t, 122, "qc-001")
	revised := []string{"lesson/17", "lesson/37", "lesson/94"}
	revisedSet := map[string]bool{"lesson/17": true, "lesson/37": true, "lesson/94": true}
	approved := make([]string, 0, 119)
	for _, page := range catalog.Pages {
		if !revisedSet[page.ID] {
			approved = append(approved, page.ID)
		}
	}
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", approved)
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "B", revised)

	addProcessedPromotionBatch(t, root, catalog, "chatgpt-zh-CN-006", revised)
	if err := os.RemoveAll(filepath.Join(root, "data", "retranslation-runs", "zh-CN", "chatgpt-zh-CN-006", "review")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "qc-002"}); err != nil {
		t.Fatal(err)
	}
	scope, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-002", PreviousSnapshotID: "qc-001"})
	if err != nil || scope.CarryForwardCount != 119 || scope.PendingCount != 3 || scope.ACount != 119 || scope.BCount != 0 || scope.ReadyForFinalReview {
		t.Fatalf("119+3 scope=%+v err=%v first_batch=%s", scope, err, firstBatch)
	}
	gotPending := []string{scope.Pending[0].UnitID, scope.Pending[1].UnitID, scope.Pending[2].UnitID}
	if !reflect.DeepEqual(gotPending, revised) {
		t.Fatalf("pending=%v, want %v", gotPending, revised)
	}
	for _, pending := range scope.Pending {
		if pending.Reason != QualityCheckScopeReasonIdentityChanged || pending.RequiredAction != QualityCheckActionRequired {
			t.Fatalf("revised pending=%+v", pending)
		}
	}

	finalScope, err := BuildRetranslationReviewScope(root, catalog, RetranslationReviewScopeOptions{Locale: "zh-CN", SnapshotID: "qc-002"})
	if err != nil || finalScope.ReusableCount != 0 || finalScope.PendingCount != 122 {
		t.Fatalf("Final Review scope was polluted by QC results: scope=%+v err=%v", finalScope, err)
	}
	for _, pending := range finalScope.Pending {
		if pending.Reason != ReviewScopeReasonMissingReview {
			t.Fatalf("Final Review pending=%+v", pending)
		}
	}

	recordQualityCheckRatings(t, root, catalog, "qc-002", "qc-001", "A", revised)
	completed, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-002"})
	if err != nil || completed.ACount != 122 || completed.CarryForwardCount != 119 || completed.CurrentResultCount != 3 || completed.PendingCount != 0 || !completed.ReadyForFinalReview {
		t.Fatalf("completed QC scope=%+v err=%v", completed, err)
	}
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "qc-003"}); err != nil {
		t.Fatal(err)
	}
	third, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-003", PreviousSnapshotID: "qc-002"})
	if err != nil || third.ACount != 122 || third.CarryForwardCount != 122 || third.PendingCount != 0 || !third.ReadyForFinalReview {
		t.Fatalf("multi-revision lineage scope=%+v err=%v", third, err)
	}
}

func TestQualityCheckRecordBatchUsesIndependentSixtyUnitLimit(t *testing.T) {
	root, catalog := complete122PromotionFixture(t)
	materializeSnapshotSources(t, root, catalog)
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "batch-boundaries"}); err != nil {
		t.Fatal(err)
	}
	result, err := RecordQualityCheckResultBatch(root, catalog, QualityCheckRecordBatchOptions{
		Locale: "zh-CN", SnapshotID: "batch-boundaries", StartIndex: 1, Limit: 60, Rating: "A",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.RecordedCount != 60 || len(result.UnitIDs) != 60 || result.UnitIDs[0] != "lesson/1" || result.UnitIDs[59] != "lesson/60" {
		t.Fatalf("Quality Check 60-unit result=%+v", result)
	}
	if _, err := RecordQualityCheckResultBatch(root, catalog, QualityCheckRecordBatchOptions{
		Locale: "zh-CN", SnapshotID: "batch-boundaries", StartIndex: 61, Limit: 61, Rating: "A",
	}); err == nil || !strings.Contains(err.Error(), "must not exceed 60") {
		t.Fatalf("Quality Check limit 61 error=%v", err)
	}
	if _, err := RecordQualityCheckResultBatch(root, catalog, QualityCheckRecordBatchOptions{
		Locale: "zh-CN", SnapshotID: "batch-boundaries", StartIndex: 60, Limit: 60, Rating: "A",
	}); err == nil || !strings.Contains(err.Error(), "must not mix") {
		t.Fatalf("Quality Check 60-unit Page/Example mixed range error=%v", err)
	}

	if _, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "batch-default"}); err != nil {
		t.Fatal(err)
	}
	result, err = RecordQualityCheckResultBatch(root, catalog, QualityCheckRecordBatchOptions{
		Locale: "zh-CN", SnapshotID: "batch-default", StartIndex: 1, Rating: "A",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.RecordedCount != DefaultQualityCheckBatchLimit {
		t.Fatalf("default Quality Check batch recorded %d units, want %d", result.RecordedCount, DefaultQualityCheckBatchLimit)
	}
}

func TestLegacyFinalReviewBatchLimitRemainsThirty(t *testing.T) {
	if DefaultRetranslationReviewBatchLimit != 30 {
		t.Fatalf("legacy Final Review batch limit=%d, want 30", DefaultRetranslationReviewBatchLimit)
	}
	root, catalog, _ := makeRetranslationReviewBatchFixture(t, 31, "legacy-thirty")
	if _, err := RecordRetranslationReviewBatch(root, catalog, RetranslationReviewBatchRecordOptions{
		Locale: "zh-CN", SnapshotID: "legacy-thirty", StartIndex: 1, Limit: 31,
		Rating: "A", Decision: "approved", Summary: "reviewed", Reviewer: "test", Rubric: TranslationQualityRubric,
	}); err == nil || !strings.Contains(err.Error(), "must not exceed 30") {
		t.Fatalf("legacy Final Review limit 31 error=%v", err)
	}

	root, catalog = complete122PromotionFixture(t)
	materializeSnapshotSources(t, root, catalog)
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "legacy-kind-boundary"}); err != nil {
		t.Fatal(err)
	}
	if _, err := RecordRetranslationReviewBatch(root, catalog, RetranslationReviewBatchRecordOptions{
		Locale: "zh-CN", SnapshotID: "legacy-kind-boundary", StartIndex: 103, Limit: 2,
		Rating: "A", Decision: "approved", Summary: "reviewed", Reviewer: "test", Rubric: TranslationQualityRubric,
	}); err == nil || !strings.Contains(err.Error(), "must not mix") {
		t.Fatalf("Final Review Page/Example mixed range error=%v", err)
	}
}

func TestQualityCheckResultsNeverSatisfyFinalReviewOrPromotion(t *testing.T) {
	root, catalog, _ := makeRetranslationReviewBatchFixture(t, 2, "qc-001")
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1", "lesson/2"})
	qcScope, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-001"})
	if err != nil || !qcScope.ReadyForFinalReview || qcScope.ACount != 2 {
		t.Fatalf("QC scope=%+v err=%v", qcScope, err)
	}
	finalScope, err := BuildRetranslationReviewScope(root, catalog, RetranslationReviewScopeOptions{Locale: "zh-CN", SnapshotID: "qc-001"})
	if err != nil || finalScope.ReusableCount != 0 || finalScope.PendingCount != 2 {
		t.Fatalf("Final Review scope=%+v err=%v", finalScope, err)
	}
	plan, err := PromoteRetranslation(root, catalog, RetranslationPromoteOptions{Locale: "zh-CN"})
	if err != nil || plan.CanApply || plan.ReviewApprovedCount != 0 || !reflect.DeepEqual(plan.MissingReview, []string{"lesson/1", "lesson/2"}) {
		t.Fatalf("promotion accepted QC results: plan=%+v err=%v", plan, err)
	}
}

func TestQualityCheckRecordRejectsOverwriteAndSnapshotManifestMutation(t *testing.T) {
	root, catalog, _ := makeRetranslationReviewBatchFixture(t, 1, "qc-001")
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1"})
	_, err := RecordQualityCheckResults(root, catalog, QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: "qc-001", UnitIDs: []string{"lesson/1"}, Rating: "B", Finding: "new finding"})
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("overwrite error=%v", err)
	}
	manifestPath := qualityCheckSnapshotManifestPath(root, "zh-CN", "qc-001")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, append(data, ' '), 0644); err != nil {
		t.Fatal(err)
	}
	_, err = BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-001"})
	if err == nil || !strings.Contains(err.Error(), "incompatible identity") {
		t.Fatalf("snapshot binding error=%v", err)
	}
}

func TestQualityCheckFindingRulesAndLegacyBackfill(t *testing.T) {
	root, catalog, _ := makeRetranslationReviewBatchFixture(t, 2, "qc-001")
	if _, err := RecordQualityCheckResults(root, catalog, QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: "qc-001", UnitIDs: []string{"lesson/1"}, Rating: "B"}); err == nil || !strings.Contains(err.Error(), "finding is required") {
		t.Fatalf("missing finding error=%v", err)
	}
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1"})
	// Simulate an existing schema-v1 B result without finding; it must remain readable.
	snapshot, err := readQualityCheckSnapshot(root, "zh-CN", "qc-001", false)
	if err != nil {
		t.Fatal(err)
	}
	results, err := readQualityCheckResults(root, "zh-CN", snapshot)
	if err != nil {
		t.Fatal(err)
	}
	results.Results = append(results.Results, QualityCheckResult{Index: 2, UnitID: "lesson/2", Rating: "C"})
	results.SchemaVersion = legacyQualityCheckResultsSchemaVersion
	results.ResultCount = 2
	if err := writeQualityCheckResults(qualityCheckResultsPath(root, "zh-CN", "qc-001"), results); err != nil {
		t.Fatal(err)
	}
	if _, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-001"}); err != nil {
		t.Fatalf("legacy evidence unreadable: %v", err)
	}
	if _, err := BackfillQualityCheckFinding(root, catalog, QualityCheckFindingBackfillOptions{Locale: "zh-CN", SnapshotID: "qc-001", UnitID: "lesson/2", Finding: "specific defect"}); err != nil {
		t.Fatal(err)
	}
	updated, err := readQualityCheckResults(root, "zh-CN", snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if updated.PreviousSnapshotID != results.PreviousSnapshotID {
		t.Fatalf("finding backfill changed previous_snapshot_id from %q to %q", results.PreviousSnapshotID, updated.PreviousSnapshotID)
	}
	if _, err := BackfillQualityCheckFinding(root, catalog, QualityCheckFindingBackfillOptions{Locale: "zh-CN", SnapshotID: "qc-001", UnitID: "lesson/2", Finding: "overwrite"}); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("overwrite error=%v", err)
	}
	if _, err := BackfillQualityCheckFinding(root, catalog, QualityCheckFindingBackfillOptions{Locale: "zh-CN", SnapshotID: "qc-001", UnitID: "lesson/1", Finding: "not allowed"}); err == nil || !strings.Contains(err.Error(), "only allowed") {
		t.Fatalf("A backfill error=%v", err)
	}
}

func TestQualityCheckFindingBackfillPreservesPersistedRevisionLineage(t *testing.T) {
	root, catalog, _ := makeRetranslationReviewBatchFixture(t, 1, "qc-001")
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1"})
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "qc-002"}); err != nil {
		t.Fatal(err)
	}
	recordQualityCheckRatings(t, root, catalog, "qc-002", "qc-001", "B", []string{"lesson/1"})
	snapshot, err := readQualityCheckSnapshot(root, "zh-CN", "qc-002", false)
	if err != nil {
		t.Fatal(err)
	}
	results, err := readQualityCheckResults(root, "zh-CN", snapshot)
	if err != nil {
		t.Fatal(err)
	}
	results.SchemaVersion = legacyQualityCheckResultsSchemaVersion
	results.Results[0].Finding = ""
	if err := writeQualityCheckResults(qualityCheckResultsPath(root, "zh-CN", "qc-002"), results); err != nil {
		t.Fatal(err)
	}
	if _, err := BackfillQualityCheckFinding(root, catalog, QualityCheckFindingBackfillOptions{Locale: "zh-CN", SnapshotID: "qc-002", UnitID: "lesson/1", Finding: "specific revision finding"}); err != nil {
		t.Fatal(err)
	}
	updated, err := readQualityCheckResults(root, "zh-CN", snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if updated.PreviousSnapshotID != "qc-001" {
		t.Fatalf("finding backfill changed persisted previous_snapshot_id=%q", updated.PreviousSnapshotID)
	}
}

func TestRevisionExportRequiresPreviousNonAFindingAndFreezesProvenance(t *testing.T) {
	root, catalog, _ := makeRetranslationReviewBatchFixture(t, 2, "qc-001")
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1"})
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "B", []string{"lesson/2"})
	if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: []string{"lesson/1"}, AllowReexport: true, PreviousSnapshotID: "qc-001"}); err == nil || !strings.Contains(err.Error(), "Quality Check is already A") {
		t.Fatalf("A revision error=%v", err)
	}
	exported, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: []string{"lesson/2"}, AllowReexport: true, PreviousSnapshotID: "qc-001"})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(exported.BatchPath), "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := decodeRetranslationManifest(data)
	if err != nil {
		t.Fatal(err)
	}
	unit := manifest.Units[0]
	if unit.PreviousSnapshotID != "qc-001" || unit.RevisionFeedbackSource != "quality_check" || unit.PreviousRating != "B" || unit.PreviousFinding != "test finding" {
		t.Fatalf("revision provenance=%+v", unit)
	}
}

func TestRevisionExportLimitSixty(t *testing.T) {
	for _, test := range []struct {
		name, rating string
		count        int
	}{
		{name: "31 B revisions", rating: "B", count: 31},
		{name: "60 C revisions", rating: "C", count: 60},
		{name: "D revision remains eligible", rating: "D", count: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			root, catalog, _ := makeRetranslationReviewBatchFixture(t, test.count, "qc-001")
			ids := make([]string, 0, test.count)
			for _, page := range catalog.Pages {
				ids = append(ids, page.ID)
			}
			recordQualityCheckRatings(t, root, catalog, "qc-001", "", test.rating, ids)
			exported, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{
				Locale: "zh-CN", UnitIDs: ids, AllowReexport: true, PreviousSnapshotID: "qc-001",
			})
			if err != nil {
				t.Fatal(err)
			}
			if exported.UnitCount != test.count {
				t.Fatalf("revision count=%d, want %d", exported.UnitCount, test.count)
			}
			manifest := readRetranslationManifest(t, root, exported.BatchID)
			for _, unit := range manifest.Units {
				if unit.RevisionFeedbackSource != "quality_check" || unit.PreviousRating != test.rating || unit.PreviousFinding == "" {
					t.Fatalf("revision provenance=%+v", unit)
				}
			}
		})
	}

	t.Run("61 is rejected before batch creation", func(t *testing.T) {
		root := t.TempDir()
		catalog := retranslationTestCatalog(61)
		ids := make([]string, 0, len(catalog.Pages))
		for _, page := range catalog.Pages {
			ids = append(ids, page.ID)
		}
		_, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{
			Locale: "zh-CN", UnitIDs: ids, AllowReexport: true, PreviousSnapshotID: "qc-001",
		})
		if err == nil || !strings.Contains(err.Error(), "must not contain more than 60 TranslationUnits") {
			t.Fatalf("revision 61 error=%v", err)
		}
		if _, statErr := os.Stat(filepath.Join(root, "data", "retranslation-runs")); !os.IsNotExist(statErr) {
			t.Fatalf("revision limit failure created batch data: %v", statErr)
		}
	})
}

func TestRevisionExportRejectsLegacyFinalReviewFeedbackAfterQualityCheckA(t *testing.T) {
	root, catalog, batchID := makeRetranslationReviewBatchFixture(t, 1, "qc-001")
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1"})
	if _, _, err := RecordRetranslationReview(root, catalog, RetranslationReviewRecordOptions{
		Locale: "zh-CN", BatchID: batchID, UnitID: "lesson/1", Rating: "B", Decision: "rejected",
		Summary: "The explanation is technically ambiguous.", Issues: []string{"Clarify the loop condition."},
		Reviewer: "final-reviewer", Rubric: TranslationQualityRubric,
	}); err != nil {
		t.Fatal(err)
	}
	_, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{
		Locale: "zh-CN", UnitIDs: []string{"lesson/1"}, AllowReexport: true, PreviousSnapshotID: "qc-001",
	})
	if err == nil || !strings.Contains(err.Error(), "Quality Check is already A") {
		t.Fatalf("legacy Final Review unexpectedly exported a revision: %v", err)
	}
}

func TestRevisionExportRejectsCarriedForwardQualityCheckAWithLegacyFinalReview(t *testing.T) {
	root, catalog, batchID := makeRetranslationReviewBatchFixture(t, 2, "qc-001")
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1", "lesson/2"})
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "qc-002"}); err != nil {
		t.Fatal(err)
	}
	// Establish qc-002's lineage while leaving lesson/1 without a direct result.
	recordQualityCheckRatings(t, root, catalog, "qc-002", "qc-001", "A", []string{"lesson/2"})
	if _, _, err := RecordRetranslationReview(root, catalog, RetranslationReviewRecordOptions{
		Locale: "zh-CN", BatchID: batchID, UnitID: "lesson/1", Rating: "B", Decision: "rejected",
		Summary: "The carried-forward unit needs revision.", Issues: []string{"Correct the control-flow explanation."},
		Reviewer: "final-reviewer", Rubric: TranslationQualityRubric,
	}); err != nil {
		t.Fatal(err)
	}
	_, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{
		Locale: "zh-CN", UnitIDs: []string{"lesson/1"}, AllowReexport: true, PreviousSnapshotID: "qc-002",
	})
	if err == nil || !strings.Contains(err.Error(), "Quality Check is already A") {
		t.Fatalf("legacy carried-forward Final Review unexpectedly exported a revision: %v", err)
	}
}

func TestRevisionExportRejectsStaleCarriedForwardQualityCheckIdentity(t *testing.T) {
	root, catalog, batchID := makeRetranslationReviewBatchFixture(t, 2, "qc-001")
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1", "lesson/2"})
	if _, _, err := RecordRetranslationReview(root, catalog, RetranslationReviewRecordOptions{
		Locale: "zh-CN", BatchID: batchID, UnitID: "lesson/1", Rating: "B", Decision: "rejected",
		Summary: "Old candidate feedback.", Reviewer: "final-reviewer", Rubric: TranslationQualityRubric,
	}); err != nil {
		t.Fatal(err)
	}
	addProcessedPromotionBatch(t, root, catalog, "codex-zh-CN-002", []string{"lesson/1"})
	materializeSnapshotSources(t, root, catalog)
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "qc-002"}); err != nil {
		t.Fatal(err)
	}
	recordQualityCheckRatings(t, root, catalog, "qc-002", "qc-001", "A", []string{"lesson/2"})
	_, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{
		Locale: "zh-CN", UnitIDs: []string{"lesson/1"}, AllowReexport: true, PreviousSnapshotID: "qc-002",
	})
	if err == nil || !strings.Contains(err.Error(), "no effective Quality Check result") {
		t.Fatalf("stale carry-forward error=%v", err)
	}
}

func TestRevisionExportRejectsQualityCheckAEvenWithLegacyFinalReview(t *testing.T) {
	tests := []struct {
		name        string
		writeReview func(t *testing.T, root string, catalog *Catalog, batchID string)
		want        string
	}{
		{name: "missing", want: "Quality Check is already A"},
		{name: "A approved", want: "Quality Check is already A", writeReview: func(t *testing.T, root string, catalog *Catalog, batchID string) {
			_, _, err := RecordRetranslationReview(root, catalog, RetranslationReviewRecordOptions{
				Locale: "zh-CN", BatchID: batchID, UnitID: "lesson/1", Rating: "A", Decision: "approved",
				Summary: "Approved.", Reviewer: "final-reviewer", Rubric: TranslationQualityRubric,
			})
			if err != nil {
				t.Fatal(err)
			}
		}},
		{name: "B approved", want: "Quality Check is already A", writeReview: func(t *testing.T, root string, catalog *Catalog, batchID string) {
			_, _, err := RecordRetranslationReview(root, catalog, RetranslationReviewRecordOptions{
				Locale: "zh-CN", BatchID: batchID, UnitID: "lesson/1", Rating: "B", Decision: "approved",
				Summary: "Invalid production decision.", Reviewer: "final-reviewer", Rubric: TranslationQualityRubric,
			})
			if err != nil {
				t.Fatal(err)
			}
		}},
		{name: "rubric mismatch", want: "Quality Check is already A", writeReview: func(t *testing.T, root string, catalog *Catalog, batchID string) {
			_, path, err := RecordRetranslationReview(root, catalog, RetranslationReviewRecordOptions{
				Locale: "zh-CN", BatchID: batchID, UnitID: "lesson/1", Rating: "B", Decision: "rejected",
				Summary: "Needs revision.", Reviewer: "final-reviewer", Rubric: TranslationQualityRubric,
			})
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
			if err != nil {
				t.Fatal(err)
			}
			var review TranslationReview
			if err := json.Unmarshal(data, &review); err != nil {
				t.Fatal(err)
			}
			review.Rubric = "translation-quality/v0"
			if err := writeTranslationJSON(filepath.Join(root, filepath.FromSlash(path)), review); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "identity mismatch", want: "Quality Check is already A", writeReview: func(t *testing.T, root string, catalog *Catalog, batchID string) {
			_, path, err := RecordRetranslationReview(root, catalog, RetranslationReviewRecordOptions{
				Locale: "zh-CN", BatchID: batchID, UnitID: "lesson/1", Rating: "B", Decision: "rejected",
				Summary: "Needs revision.", Reviewer: "final-reviewer", Rubric: TranslationQualityRubric,
			})
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
			if err != nil {
				t.Fatal(err)
			}
			var review TranslationReview
			if err := json.Unmarshal(data, &review); err != nil {
				t.Fatal(err)
			}
			review.Attempt++
			if err := writeTranslationJSON(filepath.Join(root, filepath.FromSlash(path)), review); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root, catalog, batchID := makeRetranslationReviewBatchFixture(t, 1, "qc-001")
			recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1"})
			if test.writeReview != nil {
				test.writeReview(t, root, catalog, batchID)
			}
			_, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{
				Locale: "zh-CN", UnitIDs: []string{"lesson/1"}, AllowReexport: true, PreviousSnapshotID: "qc-001",
			})
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error=%v, want substring %q", err, test.want)
			}
		})
	}
}

func TestSurfaceReviewFindingCanExplicitlyReopenFinalizedAWithoutChangingHistory(t *testing.T) {
	root, catalog, ids := futureContentFixtureSize(t, 2)
	copyBundleAuthority(t, root, []string{"internal/i18n/surface_transport.go", "internal/sitecontent/surface_transport.go"})
	copyBundleAuthority(t, root, surfaceCommentCompositionPaths)
	copyBundleAuthority(t, root, currentValidationReopenDependencies)
	checkpointGenerate(t, root, catalog, ids)
	futureSnapshot(t, root, catalog, "qc-001")
	for _, id := range ids {
		futureRecord(t, root, catalog, "qc-001", "", "A", "", []string{id})
	}
	if _, _, err := FinalizeQualityCheck(root, catalog, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: "qc-001"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := EstablishCurrentTranslationAuthorization(root, catalog, "zh-CN", "qc-001"); err != nil {
		t.Fatal(err)
	}
	evidenceDir := filepath.Join(root, "data", "locale-surface-reviews", "zh-CN")
	if err := os.MkdirAll(evidenceDir, 0755); err != nil {
		t.Fatal(err)
	}
	evidencePath := filepath.Join(evidenceDir, "surface-failed.md")
	if err := os.WriteFile(evidencePath, []byte("decision = failed\nTranslationUnit "+ids[0]+": Correct the semantic defect.\n"), 0644); err != nil {
		t.Fatal(err)
	}
	beforeResults, _ := os.ReadFile(qualityCheckResultsPath(root, "zh-CN", "qc-001"))
	beforeFinalization, _ := os.ReadFile(qualityCheckFinalizationPath(root, "zh-CN", "qc-001"))
	receipt, _, err := RecordQualityCheckSurfaceReopen(root, catalog, QualityCheckSurfaceReopenOptions{
		Locale: "zh-CN", ReopenID: "surface-fix-001", PreviousSnapshotID: "qc-001",
		SurfaceReviewID: "surface-failed", Finding: "Correct the semantic defect.", UnitIDs: ids[:1],
	})
	if err != nil {
		t.Fatal(err)
	}
	if receipt.UnitCount != 1 || receipt.Units[0].UnitID != ids[0] {
		t.Fatalf("reopen receipt=%+v", receipt)
	}
	exported, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{
		Locale: "zh-CN", UnitIDs: ids[:1], AllowReexport: true,
		PreviousSnapshotID: "qc-001", SurfaceReopenID: "surface-fix-001",
	})
	if err != nil {
		t.Fatal(err)
	}
	manifestData, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(exported.BatchPath), "manifest.json"))
	manifest, err := decodeRetranslationManifest(manifestData)
	if err != nil {
		t.Fatal(err)
	}
	unit := manifest.Units[0]
	if unit.RevisionFeedbackSource != "surface_review" || unit.RevisionAuthorizationID != "surface-fix-001" ||
		unit.PreviousRating != "A" || unit.PreviousFinding != "Correct the semantic defect." ||
		unit.PreviousReviewPath != "data/locale-surface-reviews/zh-CN/surface-failed.md" {
		t.Fatalf("surface correction provenance=%+v", unit)
	}
	copyBundleAuthority(t, root, translationUnitGenerationAuthorityPaths)
	bundleOptions := GenerationBundleOptions{Locale: "zh-CN", BatchID: exported.BatchID}
	if _, _, err := ExportTranslationUnitGenerationBundle(root, catalog, bundleOptions); err == nil || !strings.Contains(err.Error(), "capability authority required") {
		t.Fatalf("missing capability did not fail closed: %v", err)
	}
	plan := recordTestSurfaceTransport(t, root, catalog, "zh-CN", exported.BatchID, "message")
	bundle, bundleManifest, err := ExportTranslationUnitGenerationBundle(root, catalog, bundleOptions)
	if err != nil || bundleManifest.TaskKind != "translation-unit-revision" {
		t.Fatalf("Surface revision Bundle: %v", err)
	}
	_, files, err := readGenerationBundle(bundle)
	if err != nil {
		t.Fatal(err)
	}
	capability, err := os.ReadFile(filepath.Join(root, plan.Path))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(files["formal/surface-transport-authority/"+ids[0]+".json"], capability) {
		t.Fatal("Generation Bundle omitted exact current Surface capability")
	}
	assertRevisionCandidates(t, root, catalog, bundleOptions, bundle)
	if _, _, err := currentGenerationBundle(root, catalog, bundle); err != nil {
		t.Fatal(err)
	}
	afterResults, _ := os.ReadFile(qualityCheckResultsPath(root, "zh-CN", "qc-001"))
	afterFinalization, _ := os.ReadFile(qualityCheckFinalizationPath(root, "zh-CN", "qc-001"))
	if !reflect.DeepEqual(beforeResults, afterResults) || !reflect.DeepEqual(beforeFinalization, afterFinalization) {
		t.Fatal("surface reopen modified historical QC/finalization evidence")
	}
	exerciseRevisionRetry(t, root, catalog, bundleOptions, "restore_failed", func(raw []byte) []byte {
		return []byte(strings.Replace(string(raw), futureCardTokens[2], "局部补充说明。"+futureCardTokens[2], 1))
	})
}

func TestSurfaceReviewReopenLimitSixtyAndHistoricalThirtyCompatibility(t *testing.T) {
	for _, count := range []int{30, 31, 60} {
		t.Run(fmtInt(count)+" units", func(t *testing.T) {
			root, catalog, _ := makeRetranslationReviewBatchFixture(t, count, "qc-001")
			ids := make([]string, 0, count)
			var evidence strings.Builder
			finding := "Correct the shared semantic defect."
			evidence.WriteString("decision = failed\n" + finding + "\n")
			for _, page := range catalog.Pages {
				ids = append(ids, page.ID)
				evidence.WriteString("TranslationUnit " + page.ID + "\n")
			}
			recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", ids)
			if _, _, err := FinalizeQualityCheck(root, catalog, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: "qc-001"}); err != nil {
				t.Fatal(err)
			}
			evidenceDir := filepath.Join(root, "data", "locale-surface-reviews", "zh-CN")
			if err := os.MkdirAll(evidenceDir, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(evidenceDir, "surface-failed.md"), []byte(evidence.String()), 0644); err != nil {
				t.Fatal(err)
			}
			receipt, receiptPath, err := RecordQualityCheckSurfaceReopen(root, catalog, QualityCheckSurfaceReopenOptions{
				Locale: "zh-CN", ReopenID: "surface-fix-001", PreviousSnapshotID: "qc-001",
				SurfaceReviewID: "surface-failed", Finding: finding, UnitIDs: ids,
			})
			if err != nil {
				t.Fatal(err)
			}
			if receipt.SchemaVersion != 1 || receipt.UnitCount != count {
				t.Fatalf("surface reopen receipt=%+v", receipt)
			}
			before, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(receiptPath)))
			if err != nil {
				t.Fatal(err)
			}
			readBack, err := readCurrentQualityCheckSurfaceReopen(root, catalog, "zh-CN", "surface-fix-001")
			if err != nil || readBack.UnitCount != count {
				t.Fatalf("read surface reopen=%+v err=%v", readBack, err)
			}
			exported, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{
				Locale: "zh-CN", UnitIDs: ids, AllowReexport: true,
				PreviousSnapshotID: "qc-001", SurfaceReopenID: "surface-fix-001",
			})
			if err != nil || exported.UnitCount != count {
				t.Fatalf("surface revision export=%+v err=%v", exported, err)
			}
			after, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(receiptPath)))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(before, after) {
				t.Fatal("reading/exporting surface reopen rewrote its receipt")
			}
		})
	}

	t.Run("61 is rejected before receipt creation", func(t *testing.T) {
		root := t.TempDir()
		catalog := retranslationTestCatalog(61)
		ids := make([]string, 0, len(catalog.Pages))
		for _, page := range catalog.Pages {
			ids = append(ids, page.ID)
		}
		_, _, err := RecordQualityCheckSurfaceReopen(root, catalog, QualityCheckSurfaceReopenOptions{
			Locale: "zh-CN", ReopenID: "surface-fix-061", PreviousSnapshotID: "qc-001",
			SurfaceReviewID: "surface-failed", Finding: "finding", UnitIDs: ids,
		})
		if err == nil || !strings.Contains(err.Error(), "must not exceed 60 TranslationUnits") {
			t.Fatalf("surface reopen 61 error=%v", err)
		}
		if _, statErr := os.Stat(qualityCheckSurfaceReopenPath(root, "zh-CN", "surface-fix-061")); !os.IsNotExist(statErr) {
			t.Fatalf("surface reopen limit failure created receipt: %v", statErr)
		}
	})
}

func TestSurfaceReviewReopenFailsClosedOnScopeAndEvidence(t *testing.T) {
	root, catalog, _ := makeRetranslationReviewBatchFixture(t, 2, "qc-001")
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "A", []string{"lesson/1", "lesson/2"})
	if _, _, err := FinalizeQualityCheck(root, catalog, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: "qc-001"}); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "data", "locale-surface-reviews", "zh-CN")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "surface-failed.md")
	if err := os.WriteFile(path, []byte("lesson/1 finding\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := RecordQualityCheckSurfaceReopen(root, catalog, QualityCheckSurfaceReopenOptions{
		Locale: "zh-CN", ReopenID: "bad-scope", PreviousSnapshotID: "qc-001",
		SurfaceReviewID: "surface-failed", Finding: "finding", UnitIDs: []string{"lesson/2"},
	}); err == nil || !strings.Contains(err.Error(), "does not name") {
		t.Fatalf("unnamed unit accepted: %v", err)
	}
	if err := os.WriteFile(path, []byte("lesson/10 finding\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := RecordQualityCheckSurfaceReopen(root, catalog, QualityCheckSurfaceReopenOptions{
		Locale: "zh-CN", ReopenID: "substring-scope", PreviousSnapshotID: "qc-001",
		SurfaceReviewID: "surface-failed", Finding: "finding", UnitIDs: []string{"lesson/1"},
	}); err == nil || !strings.Contains(err.Error(), "does not name") {
		t.Fatalf("substring unit id accepted: %v", err)
	}
	if err := os.WriteFile(path, []byte("lesson/1 finding\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := RecordQualityCheckSurfaceReopen(root, catalog, QualityCheckSurfaceReopenOptions{
		Locale: "zh-CN", ReopenID: "surface-fix-001", PreviousSnapshotID: "qc-001",
		SurfaceReviewID: "surface-failed", Finding: "finding", UnitIDs: []string{"lesson/1"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("lesson/1 changed finding\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{
		Locale: "zh-CN", UnitIDs: []string{"lesson/1"}, AllowReexport: true,
		PreviousSnapshotID: "qc-001", SurfaceReopenID: "surface-fix-001",
	}); err == nil || !strings.Contains(err.Error(), "stale") {
		t.Fatalf("stale Surface finding accepted: %v", err)
	}
}

func TestQualityCheckPreflightPreventsAccidentalFullRereviewAfterFinalization(t *testing.T) {
	root, catalog, _ := makeRetranslationReviewBatchFixture(t, 3, "qc-006")
	recordQualityCheckRatings(t, root, catalog, "qc-006", "", "A", []string{"lesson/1", "lesson/2", "lesson/3"})
	if _, _, err := FinalizeQualityCheck(root, catalog, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: "qc-006"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "qc-007"}); err != nil {
		t.Fatal(err)
	}
	accidental, err := BuildQualityCheckPreflight(root, catalog, QualityCheckPreflightOptions{Locale: "zh-CN", SnapshotID: "qc-007"})
	if err != nil {
		t.Fatal(err)
	}
	if accidental.Mode != "predecessor-required" || accidental.EstimatedReviewerUnits != 3 || len(accidental.FinalizedSnapshots) != 1 || accidental.FinalizedSnapshots[0] != "qc-006" {
		t.Fatalf("accidental preflight=%+v", accidental)
	}
	if _, err := RecordQualityCheckResults(root, catalog, QualityCheckRecordOptions{
		Locale: "zh-CN", SnapshotID: "qc-007", UnitIDs: []string{"lesson/1"}, Rating: "A",
	}); err == nil || !strings.Contains(err.Error(), "finalized Quality Check Snapshot already exists") {
		t.Fatalf("accidental first record accepted: %v", err)
	}
	incremental, err := BuildQualityCheckPreflight(root, catalog, QualityCheckPreflightOptions{
		Locale: "zh-CN", SnapshotID: "qc-007", PreviousSnapshotID: "qc-006",
	})
	if err != nil {
		t.Fatal(err)
	}
	if incremental.Mode != "incremental" || incremental.CarryForwardCount != 3 || incremental.EstimatedReviewerUnits != 0 {
		t.Fatalf("incremental preflight=%+v", incremental)
	}
	full, err := BuildQualityCheckPreflight(root, catalog, QualityCheckPreflightOptions{
		Locale: "zh-CN", SnapshotID: "qc-007", FullRereview: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if full.Mode != "full-rereview" || !full.IntentionalRepeatedReview || full.EstimatedReviewerUnits != 3 {
		t.Fatalf("full rereview preflight=%+v", full)
	}
	if _, err := RecordQualityCheckResults(root, catalog, QualityCheckRecordOptions{
		Locale: "zh-CN", SnapshotID: "qc-007", PreviousSnapshotID: "qc-006", FullRereview: true, UnitIDs: []string{"lesson/1"}, Rating: "A",
	}); err == nil || !strings.Contains(err.Error(), "mutually exclusive") {
		t.Fatalf("conflicting lineage modes accepted: %v", err)
	}
	if _, err := RecordQualityCheckResults(root, catalog, QualityCheckRecordOptions{
		Locale: "zh-CN", SnapshotID: "qc-007", FullRereview: true, UnitIDs: []string{"lesson/1"}, Rating: "A",
	}); err != nil {
		t.Fatalf("explicit full rereview first record rejected: %v", err)
	}
	if _, err := BuildQualityCheckPreflight(root, catalog, QualityCheckPreflightOptions{Locale: "zh-CN", SnapshotID: "qc-007", FullRereview: true}); err == nil || !strings.Contains(err.Error(), "before results start") {
		t.Fatalf("full rereview preflight was repeated after results started: %v", err)
	}
	if _, err := RecordQualityCheckResults(root, catalog, QualityCheckRecordOptions{
		Locale: "zh-CN", SnapshotID: "qc-007", FullRereview: true, UnitIDs: []string{"lesson/2"}, Rating: "A",
	}); err == nil || !strings.Contains(err.Error(), "only authorize the first") {
		t.Fatalf("full rereview flag was reused after lineage persistence: %v", err)
	}
}
