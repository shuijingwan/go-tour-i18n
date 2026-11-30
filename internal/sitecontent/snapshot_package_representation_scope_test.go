package sitecontent

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestFinalizedPackageHistoricalRepresentationScope(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	const locale, snapshot, transition = "zh-CN", "frozen-package", "package-representation"
	root, old, current, frozen := replacementPageFixtureSize(t, 3, 1, nil)
	surfaceStart(t, root, old, old.TranslationScope)
	s, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, old, i18n.QualityCheckSnapshotOptions{Locale: locale, SnapshotID: snapshot, ContentPackage: frozen.Package})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := i18n.RecordQualityCheckResults(root, old, i18n.QualityCheckRecordOptions{Locale: locale, SnapshotID: snapshot, ReviewerSession: "synthetic-independent-reviewer", UnitIDs: old.TranslationScope, Rating: "A", FullRereview: true}); err != nil {
		t.Fatal(err)
	}
	final, _, err := i18n.FinalizeQualityCheck(root, old, i18n.QualityCheckFinalizeOptions{Locale: locale, SnapshotID: snapshot})
	if err != nil {
		t.Fatal(err)
	}

	var affected []any
	for i, unit := range s.Units[1:] {
		affected = append(affected, map[string]any{
			"snapshot_representation_unit_id": unit.UnitID, "current_unit_id": current.TranslationScope[i+1],
			"source_path": unit.SourcePath, "source_sha256": unit.SourceSHA256,
			"labels": map[string]bool{"representation_reconciliation_required": true, "true_language_defect": false, "unknown": false},
		})
	}
	impactPath := "engineering/package-representation-impact.json"
	impact := mustEncodeFixture(t, map[string]any{"units": affected})
	writeFixture(t, root, impactPath, impact)
	plan, err := i18n.ReconcileTranslationUnitRepresentations(root, current, i18n.RepresentationReconciliationOptions{
		Locale: locale, Package: frozen.Package, ReconciliationID: transition, PreviousSnapshotID: snapshot,
		SnapshotSHA256: digest(mustReadFixture(t, root, final.SnapshotManifestPath)), HistoricalDocuments: freezeReplacementFixture(t, root, frozen),
		Impact: i18n.GlossaryArchiveReference{Path: impactPath, SHA256: digest(impact)}, Apply: true,
	})
	if err != nil || !plan.Applied || plan.Ready != 2 {
		t.Fatal("fixture requires native applied successor evidence", err)
	}

	// Candidate Snapshot membership assessment selects a finalized predecessor
	// from inventory, leaving the caller's actual current scope untouched.
	inventory := *current
	inventory.TranslationScope = nil
	t.Run("exact frozen inventory", func(t *testing.T) {
		historical, registered, err := i18n.SelectFinalizedTranslationPackage(root, &inventory, locale, snapshot)
		if err != nil || !registered {
			t.Fatal("historical predecessor selection", err)
		}
		if !reflect.DeepEqual(historical.TranslationScope, s.ContentPackage.UnitIDs) || len(inventory.TranslationScope) != 0 {
			t.Fatal("reader changed package order or mutated the caller's scope")
		}
		for i, u := range s.Units {
			got, err := historical.Unit(u.UnitID)
			if err != nil || got.SourcePath != u.SourcePath || got.SourceSHA256 != u.SourceSHA256 {
				t.Fatalf("frozen source identity at index %d: %v", i+1, err)
			}
		}
		if current.TranslationScope[1] == s.Units[1].UnitID || current.TranslationScope[2] == s.Units[2].UnitID {
			t.Fatal("reader replaced a current scheduling identity")
		}
		if _, _, err := i18n.SelectFinalizedTranslationPackage(root, current, locale, snapshot); err == nil {
			t.Fatal("explicit current scope was accepted as the finalized old inventory")
		}
		if _, _, err := i18n.ExportQualityCheckReviewerBundle(root, &inventory, i18n.QualityCheckReviewerBundleOptions{Locale: locale, SnapshotID: snapshot}); err == nil ||
			!strings.Contains(err.Error(), "Snapshot package authority/source binding mismatch") {
			t.Fatal("current Reviewer reader entered the frozen representation", err)
		}
	})

	receipt := "data/translation-unit-reconciliations/" + locale + "/" + transition + "/receipt.json"
	t.Run("missing receipt", func(t *testing.T) {
		dir := filepath.Join(root, filepath.Dir(filepath.Dir(receipt)))
		if err := os.Rename(dir, dir+"-unavailable"); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := os.Rename(dir+"-unavailable", dir); err != nil {
				t.Fatal(err)
			}
		}()
		if _, _, err := i18n.SelectFinalizedTranslationPackage(root, &inventory, locale, snapshot); err == nil || !strings.Contains(err.Error(), "lacks applied representation authority") {
			t.Fatal("missing receipt did not fail closed", err)
		}
	})
	t.Run("wrong receipt", func(t *testing.T) {
		original := mustReadFixture(t, root, receipt)
		t.Cleanup(func() { writeFixture(t, root, receipt, original) })
		wrong := *plan.Receipt
		wrong.Options.SnapshotSHA256 = digest([]byte("different predecessor"))
		writeFixture(t, root, receipt, mustEncodeFixture(t, wrong))
		if _, _, err := i18n.SelectFinalizedTranslationPackage(root, &inventory, locale, snapshot); err == nil ||
			!strings.Contains(err.Error(), "invalid reconciliation receipt identity") {
			t.Fatal("wrong receipt was accepted", err)
		}
	})
	t.Run("partial successor mapping", func(t *testing.T) {
		partial := inventory
		partial.ReplacementResolver = func(root string, c *i18n.Catalog, ref i18n.GlossaryArchiveReference) (*i18n.TranslationUnitReplacementResolution, error) {
			r, err := inventory.ReplacementResolver(root, c, ref)
			if err != nil {
				return nil, err
			}
			copy := *r
			copy.Units = make(map[string]i18n.TranslationUnitReplacement)
			for id, mapping := range r.Units {
				if id != s.Units[2].UnitID {
					copy.Units[id] = mapping
				}
			}
			return &copy, nil
		}
		if _, _, err := i18n.SelectFinalizedTranslationPackage(root, &partial, locale, snapshot); err == nil || !strings.Contains(err.Error(), "lacks exact representation successor") {
			t.Fatal("incomplete historical identity mapping did not fail closed", err)
		}
	})
}
