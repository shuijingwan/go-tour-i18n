package i18n

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHistoricalZeroReviewUsesSealedMachinePredecessor(t *testing.T) {
	const locale, reviewed, carry = "zh-CN", "sealed-machine-reviewed", "sealed-machine-carry"
	root, catalog, _, _, receipt, receiptBytes := authorizationMachineFixture(t)
	futureSnapshot(t, root, catalog, reviewed)
	for _, id := range catalog.TranslationScope {
		futureRecord(t, root, catalog, reviewed, "", "A", "", []string{id})
	}
	for _, options := range []QualityCheckFinalizeOptions{
		{Locale: locale, SnapshotID: reviewed},
		{Locale: locale, SnapshotID: carry, PreviousSnapshotID: reviewed},
	} {
		if options.SnapshotID == carry {
			futureSnapshot(t, root, catalog, carry)
		}
		if _, _, err := FinalizeQualityCheck(root, catalog, options); err != nil {
			t.Fatal(err)
		}
		if _, _, err := EstablishCurrentTranslationAuthorization(root, catalog, locale, options.SnapshotID); err != nil {
			t.Fatal(err)
		}
	}
	replays := 0
	catalog.ReplacementResolver = func(string, *Catalog, GlossaryArchiveReference) (*TranslationUnitReplacementResolution, error) {
		replays++
		return nil, errors.New("old machine construction unavailable")
	}
	bind := func(path, sha string) ([]byte, error) {
		return readCompatibilityReference(root, GlossaryArchiveReference{path, sha})
	}
	if got, err := verifyHistoricalZeroReviewPredecessor(root, locale, carry, catalog, map[string]bool{}, bind); err != nil || got != reviewed || replays != 0 {
		t.Fatalf("sealed carry predecessor = %q, reconstruction calls = %d: %v", got, replays, err)
	}
	for _, id := range []string{carry, reviewed} {
		if _, err := verifyHistoricalZeroReviewPredecessor(root, locale, carry, catalog, map[string]bool{id: true}, bind); err == nil || !strings.Contains(err.Error(), "cycle") {
			t.Fatalf("sealed history skipped active lineage cycle at %s: %v", id, err)
		}
	}
	writeSnapshotSource(t, root, receipt.Path, append(bytes.Clone(receiptBytes), ' '))
	if _, err := verifyHistoricalZeroReviewPredecessor(root, locale, carry, catalog, map[string]bool{}, bind); err == nil || !strings.Contains(err.Error(), receipt.Path) || replays != 0 {
		t.Fatalf("tampered historical machine receipt accepted or replayed, reconstruction calls = %d: %v", replays, err)
	}
}

func TestHistoricalFinalizationZeroReviewBridge(t *testing.T) {
	root, catalog, _ := makeRetranslationReviewBatchFixture(t, 1, "reviewed-first")
	recordQualityCheckRatings(t, root, catalog, "reviewed-first", "", "A", []string{"lesson/1"})
	if _, _, err := FinalizeQualityCheck(root, catalog, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: "reviewed-first"}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"zero-carry", "reviewed-later"} {
		if _, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: id}); err != nil {
			t.Fatal(err)
		}
		previous := "reviewed-first"
		if id == "reviewed-later" {
			previous = "zero-carry"
			recordQualityCheckRatings(t, root, catalog, id, previous, "A", []string{"lesson/1"})
		}
		if _, _, err := FinalizeQualityCheck(root, catalog, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: id, PreviousSnapshotID: previous}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(qualityCheckResultsPath(root, "zh-CN", "zero-carry")); !os.IsNotExist(err) {
		t.Fatal("zero-review fixture created QC response", err)
	}
	proof, err := VerifyHistoricalQualityCheckFinalization(root, "zh-CN", "reviewed-later", catalog)
	if err != nil {
		t.Fatal("reviewed -> zero-review -> reviewed history", err)
	}
	carryPath := qualityCheckFinalizationPath(root, "zh-CN", "zero-carry")
	carryBytes, err := os.ReadFile(carryPath)
	if err != nil {
		t.Fatal(err)
	}
	boundCarry := false
	for _, ref := range proof.References {
		boundCarry = boundCarry || ref.Path == filepath.ToSlash(strings.TrimPrefix(carryPath, root+string(filepath.Separator))) && ref.SHA256 == sum(carryBytes)
	}
	if !boundCarry {
		t.Fatal("zero-review finalization omitted from immutable dependency proof")
	}
	for _, label := range []string{"missing-finalization", "missing-predecessor-ref", "wrong-predecessor-sha", "wrong-previous-identity", "not-A-only", "incomplete-membership", "cycle", "unbound-QC-response"} {
		t.Run(label, func(t *testing.T) {
			defer func() {
				if err := os.WriteFile(carryPath, carryBytes, 0644); err != nil {
					t.Fatal(err)
				}
			}()
			var carry QualityCheckFinalization
			if err := json.Unmarshal(carryBytes, &carry); err != nil {
				t.Fatal(err)
			}
			switch label {
			case "missing-finalization":
				if err := os.Remove(carryPath); err != nil {
					t.Fatal(err)
				}
			case "missing-predecessor-ref":
				carry.PredecessorFinalization = nil
			case "wrong-predecessor-sha":
				carry.PredecessorFinalization.SHA256 = strings.Repeat("0", 64)
			case "wrong-previous-identity":
				carry.PreviousSnapshotID = "different-snapshot"
			case "not-A-only":
				carry.Units[0].Rating = "B"
			case "incomplete-membership":
				carry.Units = nil
			case "cycle":
				carry.PreviousSnapshotID = "reviewed-later"
				b, err := os.ReadFile(qualityCheckFinalizationPath(root, "zh-CN", "reviewed-later"))
				if err != nil {
					t.Fatal(err)
				}
				carry.PredecessorFinalization = &GlossaryArchiveReference{Path: "data/quality-check-snapshots/zh-CN/reviewed-later/finalization.json", SHA256: sum(b)}
			case "unbound-QC-response":
				path := qualityCheckResultsPath(root, "zh-CN", "zero-carry")
				if err := os.WriteFile(path, []byte("{}"), 0644); err != nil {
					t.Fatal(err)
				}
				defer os.Remove(path)
			}
			if label != "missing-finalization" && label != "unbound-QC-response" {
				b, err := json.Marshal(carry)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(carryPath, b, 0644); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := VerifyHistoricalQualityCheckFinalization(root, "zh-CN", "reviewed-later", catalog); err == nil {
				t.Fatal("invalid zero-review bridge accepted")
			}
		})
	}
}
