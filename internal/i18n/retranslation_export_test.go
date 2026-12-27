package i18n

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func retranslationTestCatalog(count int) *Catalog {
	catalog := &Catalog{}
	for i := 1; i <= count; i++ {
		source := []byte("* Page\n\nUse `Go` on this page.\n")
		catalog.Pages = append(catalog.Pages, Page{
			ID: "lesson/" + fmtInt(i), Article: "lesson.article", SectionNumber: i,
			Route: "/lesson/" + fmtInt(i), SourceSHA256: sum(source), Source: source,
		})
	}
	return catalog
}

func fmtInt(value int) string {
	return strconv.Itoa(value)
}

func writeRetranslationTestGlossary(t *testing.T, root string) {
	writeRetranslationTestGlossaryForLocale(t, root, "zh-CN")
}

// Unified-only fixtures must not acquire a second, independently
// current Tour-only PASS just by preparing the glossary input.
func writeRetranslationGlossaryInput(t *testing.T, root, locale string) {
	t.Helper()
	ensureTestCurrentLocaleAuthority(t, root, locale, testLanguageAuditAuthority(locale, "Han", map[string]string{".": "。"}))
	dir := filepath.Join(root, "locales", locale)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "glossary.yaml"), []byte("locale: "+locale+"\nmandatory:\n  Go: Go\nkeep:\n  - Go\n  - gofmt\n"), 0644); err != nil {
		t.Fatal(err)
	}
}

func writeRetranslationTestGlossaryForLocale(t *testing.T, root, locale string) {
	t.Helper()
	writeRetranslationGlossaryInput(t, root, locale)
	if _, _, err := RecordGlossaryReview(root, locale, "test-review", "independent-reviewer", "passed", nil); err != nil {
		t.Fatal(err)
	}
}

func retranslationTestExample(id, path, source string) Example {
	data := []byte(source)
	return Example{ID: id, SourcePath: path, Source: data, SourceSHA256: sum(data)}
}

func retranslationTestExampleCatalog(count int) *Catalog {
	catalog := &Catalog{}
	for i := 1; i <= count; i++ {
		catalog.Examples = append(catalog.Examples, retranslationTestExample(
			"example:lesson/"+fmtInt(i)+".go",
			"_content/tour/lesson/"+fmtInt(i)+".go",
			"package main\n// Translate this comment.\nfunc main() {}\n",
		))
	}
	return catalog
}

func readRetranslationManifest(t *testing.T, root, batchID string) RetranslationBatchManifest {
	return readRetranslationManifestForLocale(t, root, "zh-CN", batchID)
}

func readRetranslationManifestForLocale(t *testing.T, root, locale, batchID string) RetranslationBatchManifest {
	t.Helper()
	path := filepath.Join(root, "data", "retranslation-runs", locale, batchID, "manifest.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var manifest RetranslationBatchManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	return manifest
}

// Export fixtures require an independent current Review of the exact
// synthetic corpus. Legacy glossary readers only receive the legacy fixture.
func writeRetranslationExportFixture(t *testing.T, root, locale string) {
	t.Helper()
	writeRetranslationTestGlossaryForLocale(t, root, locale)
	recordSyntheticUnifiedReview(t, root, "synthetic-generation-review", locale)
}

func TestRetranslationExportSupportsLocaleAwareBatchPath(t *testing.T) {
	root := t.TempDir()
	const locale = "ja-JP"
	writeRetranslationExportFixture(t, root, locale)
	result, err := ExportRetranslationBatch(root, retranslationTestCatalog(1), RetranslationExportOptions{Locale: locale, Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if result.BatchID != "codex-ja-JP-001" || !strings.HasPrefix(result.BatchPath, "data/retranslation-runs/ja-JP/") {
		t.Fatalf("export result = %+v", result)
	}
	manifest := readRetranslationManifestForLocale(t, root, locale, result.BatchID)
	if manifest.Locale != locale || manifest.BatchID != result.BatchID {
		t.Fatalf("manifest = %+v", manifest)
	}
}

func TestRetranslationExportGeneratorSelectsAutomaticBatchPrefix(t *testing.T) {
	const locale = "de-DE"
	t.Run("chatgpt", func(t *testing.T) {
		root := t.TempDir()
		writeRetranslationExportFixture(t, root, locale)
		result, err := ExportRetranslationBatch(root, retranslationTestCatalog(1), RetranslationExportOptions{
			Locale: locale, Generator: RetranslationGeneratorChatGPT,
		})
		if err != nil {
			t.Fatal(err)
		}
		if result.BatchID != "chatgpt-de-DE-001" {
			t.Fatalf("batch ID = %q, want chatgpt-de-DE-001", result.BatchID)
		}
	})

	t.Run("chatgpt continues shared numeric namespace", func(t *testing.T) {
		root := t.TempDir()
		writeRetranslationExportFixture(t, root, locale)
		writeRetranslationHistoryManifest(t, root, locale, "codex-de-DE-019")
		result, err := ExportRetranslationBatch(root, retranslationTestCatalog(2), RetranslationExportOptions{
			Locale: locale, Generator: RetranslationGeneratorChatGPT,
		})
		if err != nil {
			t.Fatal(err)
		}
		if result.BatchID != "chatgpt-de-DE-020" || !reflect.DeepEqual(result.UnitIDs, []string{"lesson/2"}) {
			t.Fatalf("result = %+v, want chatgpt-de-DE-020 with lesson/2", result)
		}
	})

	t.Run("explicit batch id remains authoritative", func(t *testing.T) {
		root := t.TempDir()
		writeRetranslationExportFixture(t, root, locale)
		result, err := ExportRetranslationBatch(root, retranslationTestCatalog(1), RetranslationExportOptions{
			Locale: locale, Generator: RetranslationGeneratorChatGPT, BatchID: "manual-compatible-batch",
		})
		if err != nil {
			t.Fatal(err)
		}
		if result.BatchID != "manual-compatible-batch" {
			t.Fatalf("batch ID = %q, want explicit ID", result.BatchID)
		}
	})
}

func TestRetranslationExportRejectsUnsupportedGenerator(t *testing.T) {
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	_, err := ExportRetranslationBatch(root, retranslationTestCatalog(1), RetranslationExportOptions{
		Locale: "zh-CN", Generator: RetranslationGenerator("other"),
	})
	if err == nil || !strings.Contains(err.Error(), "use codex or chatgpt") {
		t.Fatalf("unsupported generator error = %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(root, "data", "retranslation-runs")); !os.IsNotExist(statErr) {
		t.Fatalf("invalid generator created batch data: %v", statErr)
	}
}

func TestRetranslationExportAutomaticBatchProgression(t *testing.T) {
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	catalog := retranslationTestCatalog(23)
	var gotIDs []string
	for batch, wantCount := range []int{10, 10, 3} {
		result, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", Limit: 10})
		if err != nil {
			t.Fatalf("batch %d: %v", batch+1, err)
		}
		wantBatchID := "codex-zh-CN-00" + fmtInt(batch+1)
		if result.BatchID != wantBatchID || result.UnitCount != wantCount || result.AllExported {
			t.Fatalf("batch %d result = %+v, want id=%s count=%d", batch+1, result, wantBatchID, wantCount)
		}
		manifest := readRetranslationManifest(t, root, result.BatchID)
		if manifest.UnitCount != wantCount || manifest.ProtectionMode != "default" || manifest.UnitKind != UnitKindPage {
			t.Fatalf("batch %d manifest = %+v", batch+1, manifest)
		}
		entries, err := os.ReadDir(filepath.Join(root, result.BatchPath, "inputs"))
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != wantCount {
			t.Fatalf("batch %d inputs = %d, want %d", batch+1, len(entries), wantCount)
		}
		for _, unit := range manifest.Units {
			input, err := os.ReadFile(filepath.Join(root, result.BatchPath, filepath.FromSlash(unit.InputPath)))
			if err != nil {
				t.Fatal(err)
			}
			if len(input) == 0 || sum(input) != unit.InputSHA256 {
				t.Fatalf("%s input hash/content mismatch", unit.UnitID)
			}
			gotIDs = append(gotIDs, unit.UnitID)
		}
	}
	wantIDs := make([]string, 0, len(catalog.Pages))
	for _, page := range catalog.Pages {
		wantIDs = append(wantIDs, page.ID)
	}
	if !reflect.DeepEqual(gotIDs, wantIDs) {
		t.Fatalf("exported IDs = %v, want catalog order %v", gotIDs, wantIDs)
	}
	before, err := os.ReadDir(filepath.Join(root, "data", "retranslation-runs", "zh-CN"))
	if err != nil {
		t.Fatal(err)
	}
	result, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadDir(filepath.Join(root, "data", "retranslation-runs", "zh-CN"))
	if err != nil {
		t.Fatal(err)
	}
	if !result.AllExported || result.UnitCount != 0 || len(after) != len(before) {
		t.Fatalf("completed export result=%+v directories=%d->%d", result, len(before), len(after))
	}
}

func TestRetranslationExportDefaultBatchIDScansCompatibleHistory(t *testing.T) {
	const locale = "de-DE"
	cases := []struct {
		name      string
		history   []string
		unrelated bool
		want      string
	}{
		{name: "no history", want: "codex-de-DE-001"},
		{name: "chatgpt history", history: []string{"chatgpt-de-DE-013"}, want: "codex-de-DE-014"},
		{name: "codex history", history: []string{"codex-de-DE-013"}, want: "codex-de-DE-014"},
		{name: "mixed history", history: []string{"chatgpt-de-DE-009", "codex-de-DE-014"}, want: "codex-de-DE-015"},
		{name: "unrelated directory", unrelated: true, want: "codex-de-DE-001"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeRetranslationExportFixture(t, root, locale)
			for _, batchID := range tc.history {
				writeRetranslationHistoryManifest(t, root, locale, batchID)
			}
			if tc.unrelated {
				if err := os.MkdirAll(filepath.Join(root, "data", "retranslation-runs", locale, "notes"), 0755); err != nil {
					t.Fatal(err)
				}
			}
			result, err := ExportRetranslationBatch(root, retranslationTestCatalog(1), RetranslationExportOptions{
				Locale: locale, UnitIDs: []string{"lesson/1"}, AllowReexport: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			if result.BatchID != tc.want {
				t.Fatalf("batch ID = %q, want %q", result.BatchID, tc.want)
			}
		})
	}
}

func writeRetranslationHistoryManifest(t *testing.T, root, locale, batchID string) {
	writeRetranslationHistoryManifestWithSource(t, root, locale, batchID, "")
}

func writeRetranslationHistoryManifestWithSource(t *testing.T, root, locale, batchID, sourceSHA256 string) {
	t.Helper()
	dir := filepath.Join(root, "data", "retranslation-runs", locale, batchID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	manifest := RetranslationBatchManifest{
		SchemaVersion: 2, BatchID: batchID, Locale: locale, ProtectionMode: "default",
		UnitKind: UnitKindPage, UnitCount: 1,
		Units: []RetranslationBatchUnit{{UnitID: "lesson/1", UnitKind: UnitKindPage, SourceSHA256: sourceSHA256}},
	}
	if err := writeTranslationJSON(filepath.Join(dir, "manifest.json"), manifest); err != nil {
		t.Fatal(err)
	}
}

func TestScanRetranslationBatchesUsesNumericOrderAcrossGenerators(t *testing.T) {
	root := t.TempDir()
	const locale = "de-DE"
	catalog := retranslationTestCatalog(1)
	writeRetranslationHistoryManifestWithSource(t, root, locale, "codex-de-DE-019", "older-source")
	writeRetranslationHistoryManifestWithSource(t, root, locale, "chatgpt-de-DE-020", catalog.Pages[0].SourceSHA256)

	exported, nextNumber, err := scanRetranslationBatches(
		filepath.Join(root, "data", "retranslation-runs", locale), locale, catalog,
	)
	if err != nil {
		t.Fatal(err)
	}
	latest := exported["lesson/1"]
	if latest.BatchID != "chatgpt-de-DE-020" || latest.SourceSHA256 != catalog.Pages[0].SourceSHA256 {
		t.Fatalf("latest export = %+v, want chatgpt-de-DE-020 current source", latest)
	}
	if nextNumber != 21 {
		t.Fatalf("next batch number = %d, want 21", nextNumber)
	}
}

func TestScanRetranslationBatchesRejectsDuplicateNumberAcrossGenerators(t *testing.T) {
	root := t.TempDir()
	const locale = "de-DE"
	writeRetranslationExportFixture(t, root, locale)
	catalog := retranslationTestCatalog(1)
	writeRetranslationHistoryManifest(t, root, locale, "codex-de-DE-019")
	writeRetranslationHistoryManifest(t, root, locale, "chatgpt-de-DE-019")

	_, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: locale})
	if err == nil || !strings.Contains(err.Error(), "ambiguous or invalid retranslation batch number 019") {
		t.Fatalf("duplicate numeric batch error = %v", err)
	}
}

func TestOrdinaryRevisionExportScopesHistoryButKeepsManifestAndNumberChecks(t *testing.T) {
	root, catalog, predecessorBatch := makeRetranslationReviewBatchFixture(t, 1, "qc-001")
	recordQualityCheckRatings(t, root, catalog, "qc-001", "", "C", []string{"lesson/1"})
	const historyBatch = "chatgpt-zh-CN-042"
	base := filepath.Join(root, "data", "retranslation-runs", "zh-CN")
	history, err := readRetranslationManifestIdentity(filepath.Join(base, predecessorBatch), "zh-CN", predecessorBatch)
	if err != nil {
		t.Fatal(err)
	}
	history.BatchID = historyBatch
	history.Units[0].UnitID = "retired/1"
	history.Units[0].SourcePath = "_content/tour/retired.article"
	dir := filepath.Join(base, historyBatch)
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "manifest.json")
	options := RetranslationExportOptions{
		Locale: "zh-CN", UnitIDs: []string{"lesson/1"}, UnitKind: UnitKindPage,
		AllowReexport: true, PreviousSnapshotID: "qc-001",
	}
	history.UnitCount++
	if err := writeTranslationJSON(path, history); err != nil {
		t.Fatal(err)
	}
	if _, err := ExportRetranslationBatch(root, catalog, options); err == nil || !strings.Contains(err.Error(), "unit_count") {
		t.Fatalf("malformed unrelated manifest error = %v", err)
	}
	history.UnitCount--
	if err := writeTranslationJSON(path, history); err != nil {
		t.Fatal(err)
	}
	options.BatchID = "codex-zh-CN-042"
	if _, err := ExportRetranslationBatch(root, catalog, options); err == nil || !strings.Contains(err.Error(), "already reserved") {
		t.Fatalf("cross-provider batch number error = %v", err)
	}
	options.BatchID = ""
	exported, err := ExportRetranslationBatch(root, catalog, options)
	if err != nil {
		t.Fatal(err)
	}
	if exported.BatchID != "codex-zh-CN-043" || exported.UnitCount != 1 || exported.UnitIDs[0] != "lesson/1" {
		t.Fatalf("unexpected revision export: %+v", exported)
	}
	if _, err := ExportRetranslationBatch(root, catalog, options); err == nil || !strings.Contains(err.Error(), "already consumed predecessor") {
		t.Fatalf("duplicate revision export error = %v", err)
	}
}

func TestBridgePriorExportRetainsCompleteOrdinarySiblings(t *testing.T) {
	root, c, _ := makeRetranslationReviewBatchFixture(t, 2, "qc-001")
	ids := []string{"lesson/1", "lesson/2"}
	recordQualityCheckRatings(t, root, c, "qc-001", "", "C", ids)
	x, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: ids, UnitKind: UnitKindPage, AllowReexport: true, PreviousSnapshotID: "qc-001"})
	if err != nil {
		t.Fatal(err)
	}
	old := readRetranslationManifest(t, root, x.BatchID)
	snapshot, err := readQualityCheckSnapshot(root, "zh-CN", "qc-001", false, c)
	if err != nil {
		t.Fatal(err)
	}
	ref := GlossaryArchiveReference{Path: "data/quality-check-reopens/zh-CN/fixture-bridge.json", SHA256: sum([]byte("verified fixture bridge"))}
	// The caller has already verified the exact bridge and current ordinary
	// QC records. Exercise only the export-only replacement admission here.
	bridge := &QualityCheckSurfaceReopen{PreviousSnapshotID: snapshot.SnapshotID, UnitCount: 1, Units: []QualityCheckSurfaceReopenUnit{{UnitID: ids[0], Index: 1, PreviousRating: old.Units[0].PreviousRating, Finding: old.Units[0].PreviousFinding}}}
	proposed := old
	proposed.Units = append([]RetranslationBatchUnit(nil), old.Units...)
	proposed.Units[0].RepresentationBridge = &ref
	prior := map[string]*RetranslationBatchManifest{x.BatchID: &old}
	check := func(p *RetranslationBatchManifest, exports map[string]*RetranslationBatchManifest) error {
		return verifyBridgePriorExports(root, c, snapshot, bridge, ref, exports, p)
	}
	if err := check(&proposed, prior); err != nil {
		t.Fatal("complete mixed replacement rejected", err)
	}
	if err := check(&proposed, nil); err == nil {
		t.Fatal("ordinary sibling without prior complete export accepted")
	}
	partial := proposed
	partial.Units = partial.Units[:1]
	if err := check(&partial, prior); err == nil {
		t.Fatal("partial old batch replacement accepted")
	}
	wrong := proposed
	wrong.Units = append([]RetranslationBatchUnit(nil), proposed.Units...)
	wrong.Units[1].PreviousFinding = "different finding"
	if err := check(&wrong, prior); err == nil {
		t.Fatal("changed ordinary finding accepted")
	}
	wrong.Units[1] = proposed.Units[1]
	wrong.Units[1].RepresentationBridge = &ref
	if err := check(&wrong, prior); err == nil {
		t.Fatal("ordinary sibling acquired bridge capability")
	}
	other := ref
	other.Path = "data/quality-check-reopens/zh-CN/other-bridge.json"
	wrong.Units[1].RepresentationBridge = &other
	if exactBridgeRecordScope(wrong.Units, ref, bridge) {
		t.Fatal("foreign bridge receipt accepted")
	}
	wrong.Units[1] = proposed.Units[1]
	wrong.Units[1].PreviousSnapshotID = "other-review"
	if exactBridgeRecordScope(wrong.Units, ref, bridge) {
		t.Fatal("foreign ordinary predecessor accepted")
	}
	path := filepath.Join(root, filepath.FromSlash(retranslationBranchPath(old.Locale, old.BatchID)), "result.json")
	if err := os.WriteFile(path, []byte("{}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := check(&proposed, prior); err == nil {
		t.Fatal("old successor result accepted")
	}
}

func TestRetranslationExportReadsHistoricalThirtyUnitManifestWithoutRewriting(t *testing.T) {
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	catalog := retranslationTestCatalog(31)
	batchID := "codex-zh-CN-001"
	dir := filepath.Join(root, "data", "retranslation-runs", "zh-CN", batchID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	manifest := RetranslationBatchManifest{
		SchemaVersion: 2, BatchID: batchID, Locale: "zh-CN", ProtectionMode: "default",
		UnitKind: UnitKindPage, UnitCount: 30,
	}
	for _, page := range catalog.Pages[:30] {
		manifest.Units = append(manifest.Units, RetranslationBatchUnit{
			UnitID: page.ID, UnitKind: UnitKindPage, SourceSHA256: page.SourceSHA256,
		})
	}
	path := filepath.Join(dir, "manifest.json")
	if err := writeTranslationJSON(path, manifest); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	result, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", CompleteInitial: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.BatchID != "codex-zh-CN-002" || !reflect.DeepEqual(result.UnitIDs, []string{"lesson/31"}) {
		t.Fatalf("export after historical manifest=%+v", result)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatal("historical 30-unit manifest was rewritten")
	}
}

func TestRetranslationExportLimitThirtyOneKeepsIndependentPages(t *testing.T) {
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	catalog := retranslationTestCatalog(31)
	result, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitKind: UnitKindPage, Limit: 31})
	if err != nil {
		t.Fatal(err)
	}
	manifest := readRetranslationManifest(t, root, result.BatchID)
	if result.UnitCount != 31 || manifest.UnitCount != 31 || len(manifest.Units) != 31 {
		t.Fatalf("limit 31 result=%+v manifest count=%d", result, len(manifest.Units))
	}
}

func TestRetranslationExportExplicitPageKindDefaultsToSixty(t *testing.T) {
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	result, err := ExportRetranslationBatch(root, retranslationTestCatalog(61), RetranslationExportOptions{Locale: "zh-CN", UnitKind: UnitKindPage})
	if err != nil {
		t.Fatal(err)
	}
	if result.UnitCount != 60 {
		t.Fatalf("explicit page kind count=%d, want 60", result.UnitCount)
	}
}

func TestRetranslationExportAutomaticPageLimit(t *testing.T) {
	t.Run("automatic Page 60 succeeds", func(t *testing.T) {
		root := t.TempDir()
		const locale = "nl-NL"
		writeRetranslationExportFixture(t, root, locale)
		result, err := ExportRetranslationBatch(root, retranslationTestCatalog(61), RetranslationExportOptions{
			Locale: locale, UnitKind: UnitKindPage, Limit: MaxRetranslationExportLimit,
		})
		if err != nil {
			t.Fatal(err)
		}
		if result.UnitCount != 60 || len(result.UnitIDs) != 60 {
			t.Fatalf("automatic Page 60 result=%+v", result)
		}
		for index, unitID := range result.UnitIDs {
			if want := "lesson/" + fmtInt(index+1); unitID != want {
				t.Fatalf("automatic Page catalog order at index %d = %q, want %q", index, unitID, want)
			}
		}
		manifest := readRetranslationManifestForLocale(t, root, locale, result.BatchID)
		if manifest.UnitCount != 60 || len(manifest.Units) != 60 {
			t.Fatalf("automatic Page 60 manifest=%+v", manifest)
		}
	})

	t.Run("automatic Page 61 is rejected before batch creation", func(t *testing.T) {
		root := t.TempDir()
		writeRetranslationExportFixture(t, root, "nl-NL")
		_, err := ExportRetranslationBatch(root, retranslationTestCatalog(61), RetranslationExportOptions{
			Locale: "nl-NL", UnitKind: UnitKindPage, Limit: MaxRetranslationExportLimit + 1,
		})
		if err == nil || !strings.Contains(err.Error(), "retranslation export limit must not exceed 60") {
			t.Fatalf("automatic Page >60 error=%v", err)
		}
		if _, statErr := os.Stat(filepath.Join(root, "data", "retranslation-runs")); !os.IsNotExist(statErr) {
			t.Fatalf("automatic Page limit failure created batch data: %v", statErr)
		}
	})

	t.Run("default automatic Page is 60", func(t *testing.T) {
		root := t.TempDir()
		writeRetranslationExportFixture(t, root, "nl-NL")
		result, err := ExportRetranslationBatch(root, retranslationTestCatalog(61), RetranslationExportOptions{Locale: "nl-NL"})
		if err != nil {
			t.Fatal(err)
		}
		if result.UnitCount != DefaultRetranslationExportLimit {
			t.Fatalf("default automatic Page count=%d, want %d", result.UnitCount, DefaultRetranslationExportLimit)
		}
	})

}

func TestRetranslationExportAutomaticExampleLimit(t *testing.T) {
	for _, count := range []int{31, 60} {
		t.Run(fmtInt(count)+" succeeds with synthetic inventory", func(t *testing.T) {
			root := t.TempDir()
			writeRetranslationExportFixture(t, root, "zh-CN")
			result, err := ExportRetranslationBatch(root, retranslationTestExampleCatalog(count), RetranslationExportOptions{
				Locale: "zh-CN", UnitKind: UnitKindExample,
			})
			if err != nil {
				t.Fatal(err)
			}
			if result.UnitCount != count || result.UnitKind != UnitKindExample {
				t.Fatalf("automatic Example %d result=%+v", count, result)
			}
		})
	}

	t.Run("61 is rejected before batch creation", func(t *testing.T) {
		root := t.TempDir()
		writeRetranslationExportFixture(t, root, "zh-CN")
		_, err := ExportRetranslationBatch(root, retranslationTestExampleCatalog(61), RetranslationExportOptions{
			Locale: "zh-CN", UnitKind: UnitKindExample, Limit: 61,
		})
		if err == nil || !strings.Contains(err.Error(), "retranslation export limit must not exceed 60") {
			t.Fatalf("automatic Example 61 error=%v", err)
		}
		if _, statErr := os.Stat(filepath.Join(root, "data", "retranslation-runs")); !os.IsNotExist(statErr) {
			t.Fatalf("automatic Example limit failure created batch data: %v", statErr)
		}
	})
}

func TestRetranslationExportAutomaticExampleProgression(t *testing.T) {
	catalog, err := BuildCatalog(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	seen := map[string]bool{}
	for batch, wantCount := range []int{19} {
		result, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitKind: UnitKindExample})
		if err != nil {
			t.Fatalf("example batch %d: %v", batch+1, err)
		}
		if result.UnitCount != wantCount {
			t.Fatalf("example batch %d count=%d, want %d", batch+1, result.UnitCount, wantCount)
		}
		manifest := readRetranslationManifest(t, root, result.BatchID)
		if manifest.UnitKind != UnitKindExample || len(manifest.Units) != wantCount {
			t.Fatalf("example batch %d manifest=%+v", batch+1, manifest)
		}
		for _, record := range manifest.Units {
			if seen[record.UnitID] {
				t.Fatalf("example %s was exported twice", record.UnitID)
			}
			seen[record.UnitID] = true
			unit, err := catalog.Unit(record.UnitID)
			if err != nil {
				t.Fatal(err)
			}
			hasContent, err := hasTranslatableGoExampleComment(unit.Source)
			if err != nil || !hasContent {
				t.Fatalf("ineligible example %s was exported: hasContent=%t err=%v", record.UnitID, hasContent, err)
			}
		}
	}
	if len(seen) != 19 {
		t.Fatalf("automatically exported examples=%d, want 19", len(seen))
	}
	result, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitKind: UnitKindExample})
	if err != nil {
		t.Fatal(err)
	}
	if !result.AllExported || result.UnitCount != 0 {
		t.Fatalf("completed example export result=%+v", result)
	}
}

func TestRetranslationExportAutomaticExampleLimitSixtySelectsCorpusNineteen(t *testing.T) {
	catalog, err := BuildCatalog(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	result, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitKind: UnitKindExample, Limit: 60})
	if err != nil {
		t.Fatal(err)
	}
	if result.UnitCount != 19 || len(result.UnitIDs) != 19 {
		t.Fatalf("example limit 60 result=%+v, want 19 eligible units", result)
	}
}

func TestRetranslationExportExplicitIDLimit(t *testing.T) {
	for _, count := range []int{31, 60} {
		t.Run(fmtInt(count)+" succeeds", func(t *testing.T) {
			root := t.TempDir()
			writeRetranslationExportFixture(t, root, "zh-CN")
			catalog := retranslationTestCatalog(count)
			ids := make([]string, 0, count)
			for _, page := range catalog.Pages {
				ids = append(ids, page.ID)
			}
			result, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: ids})
			if err != nil {
				t.Fatal(err)
			}
			if result.UnitCount != count {
				t.Fatalf("explicit ID %d result=%+v", count, result)
			}
		})
	}

	t.Run("61 is rejected before batch creation", func(t *testing.T) {
		root := t.TempDir()
		writeRetranslationExportFixture(t, root, "zh-CN")
		catalog := retranslationTestCatalog(61)
		ids := make([]string, 0, len(catalog.Pages))
		for _, page := range catalog.Pages {
			ids = append(ids, page.ID)
		}
		if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: ids}); err == nil || !strings.Contains(err.Error(), "must not contain more than 60 TranslationUnits") {
			t.Fatalf("explicit ID 61 error=%v", err)
		}
		if _, statErr := os.Stat(filepath.Join(root, "data", "retranslation-runs")); !os.IsNotExist(statErr) {
			t.Fatalf("explicit ID limit failure created batch data: %v", statErr)
		}
	})
}

func TestRetranslationExportExplicitExampleIDLimit(t *testing.T) {
	for _, count := range []int{31, 60} {
		t.Run(fmtInt(count)+" succeeds", func(t *testing.T) {
			root := t.TempDir()
			writeRetranslationExportFixture(t, root, "zh-CN")
			catalog := retranslationTestExampleCatalog(count)
			ids := make([]string, 0, count)
			for _, example := range catalog.Examples {
				ids = append(ids, example.ID)
			}
			result, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: ids})
			if err != nil {
				t.Fatal(err)
			}
			if result.UnitCount != count || result.UnitKind != UnitKindExample {
				t.Fatalf("explicit Example IDs %d result=%+v", count, result)
			}
		})
	}

	t.Run("61 is rejected before batch creation", func(t *testing.T) {
		root := t.TempDir()
		catalog := retranslationTestExampleCatalog(61)
		ids := make([]string, 0, len(catalog.Examples))
		for _, example := range catalog.Examples {
			ids = append(ids, example.ID)
		}
		if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: ids}); err == nil || !strings.Contains(err.Error(), "must not contain more than 60 TranslationUnits") {
			t.Fatalf("explicit Example IDs 61 error=%v", err)
		}
		if _, statErr := os.Stat(filepath.Join(root, "data", "retranslation-runs")); !os.IsNotExist(statErr) {
			t.Fatalf("explicit Example ID limit failure created batch data: %v", statErr)
		}
	})
}

func TestRetranslationExportExplicitExamples(t *testing.T) {
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	examples := []Example{
		retranslationTestExample("example:basics/one.go", "_content/tour/basics/one.go", "package main\n\n// Go starts this comment.\nfunc main() {}\n"),
		retranslationTestExample("example:basics/two.go", "_content/tour/basics/two.go", "package main\n\n// Run gofmt before continuing.\nfunc main() {}\n"),
	}
	catalog := &Catalog{Examples: examples}
	ids := []string{examples[0].ID, examples[1].ID}
	result, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: ids})
	if err != nil {
		t.Fatal(err)
	}
	manifest := readRetranslationManifest(t, root, result.BatchID)
	manifestJSON, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	for _, obsolete := range []string{`"page_id"`, `"article"`, `"section_number"`, `"route"`, `"translation_unit"`, `"page_count"`, `"pages"`} {
		if bytes.Contains(manifestJSON, []byte(obsolete)) {
			t.Fatalf("new manifest contains obsolete field %s: %s", obsolete, manifestJSON)
		}
	}
	if manifest.UnitKind != UnitKindExample || manifest.UnitCount != 2 || !reflect.DeepEqual(result.UnitIDs, ids) {
		t.Fatalf("example export result=%+v manifest=%+v", result, manifest)
	}
	glossary, err := LoadGlossary(root, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	for i, record := range manifest.Units {
		unit, err := catalog.Unit(ids[i])
		if err != nil {
			t.Fatal(err)
		}
		if record.UnitID != unit.ID || record.UnitKind != UnitKindExample || record.SourcePath != unit.SourcePath {
			t.Fatalf("example manifest record=%+v", record)
		}
		if filepath.Ext(record.InputPath) != ".txt" || record.SourceSHA256 != sum(unit.Source) {
			t.Fatalf("example identity/path record=%+v", record)
		}
		input, err := os.ReadFile(filepath.Join(root, result.BatchPath, filepath.FromSlash(record.InputPath)))
		if err != nil {
			t.Fatal(err)
		}
		protected, err := prepareTranslationUnitInput(unit, glossary)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(input, canonicalizeRetranslationArtifactEOF([]byte(protected.Text))) || sum(input) != record.InputSHA256 || !strings.Contains(string(input), "GTI18N") {
			t.Fatalf("%s protected input/hash mismatch: %q", unit.ID, input)
		}
	}
}

func TestRetranslationExportCanonicalizesPageAndExampleInputEOF(t *testing.T) {
	tests := []struct {
		name     string
		catalog  *Catalog
		unitKind UnitKind
		unitID   string
	}{
		{
			name: "page",
			catalog: func() *Catalog {
				source := []byte("* Page\n\nUse `Go` on this page.\n\n")
				return &Catalog{Pages: []Page{{
					ID: "lesson/1", Article: "lesson.article", SectionNumber: 1,
					Route: "/lesson/1", SourceSHA256: sum(source), Source: source,
				}}}
			}(),
			unitKind: UnitKindPage,
			unitID:   "lesson/1",
		},
		{
			name: "example txt",
			catalog: &Catalog{Examples: []Example{retranslationTestExample(
				"example:demo/comment.go", "_content/tour/demo/comment.go",
				"package main\n\n// Translate this comment.\nfunc main() {}\n\n",
			)}},
			unitKind: UnitKindExample,
			unitID:   "example:demo/comment.go",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			writeRetranslationExportFixture(t, root, "zh-CN")
			result, err := ExportRetranslationBatch(root, tt.catalog, RetranslationExportOptions{
				Locale: "zh-CN", UnitKind: tt.unitKind, UnitIDs: []string{tt.unitID},
			})
			if err != nil {
				t.Fatal(err)
			}
			manifest := readRetranslationManifest(t, root, result.BatchID)
			if manifest.ArtifactEOF != retranslationArtifactEOFSingleLF {
				t.Fatalf("artifact_eof=%q", manifest.ArtifactEOF)
			}
			input, err := os.ReadFile(filepath.Join(root, result.BatchPath, filepath.FromSlash(manifest.Units[0].InputPath)))
			if err != nil {
				t.Fatal(err)
			}
			if err := validateRetranslationArtifactEOF(input); err != nil {
				t.Fatalf("exported input EOF: %v; input=%q", err, input)
			}
			unit, err := tt.catalog.Unit(tt.unitID)
			if err != nil {
				t.Fatal(err)
			}
			if manifest.Units[0].SourceSHA256 != sum(unit.Source) || manifest.Units[0].InputSHA256 != sum(input) {
				t.Fatalf("manifest identity changed: %+v", manifest.Units[0])
			}
		})
	}
}

func TestRetranslationExportExplicitUnitKindValidation(t *testing.T) {
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	example := retranslationTestExample("example:demo/comment.go", "_content/tour/demo/comment.go", "package main\n\n// Translate this comment.\nfunc main() {}\n")
	catalog := retranslationTestCatalog(1)
	catalog.Examples = []Example{example}
	if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitKind: UnitKindExample, UnitIDs: []string{example.ID}}); err != nil {
		t.Fatalf("matching explicit example kind: %v", err)
	}

	root = t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitKind: UnitKindPage, UnitIDs: []string{example.ID}}); err == nil || !strings.Contains(err.Error(), "不一致") {
		t.Fatalf("mismatched explicit kind error=%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "data", "retranslation-runs")); !os.IsNotExist(err) {
		t.Fatalf("kind mismatch created batch data: %v", err)
	}

	if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitKind: UnitKind("invalid")}); err == nil || !strings.Contains(err.Error(), "只支持 page 或 example") {
		t.Fatalf("invalid kind error=%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "data", "retranslation-runs")); !os.IsNotExist(err) {
		t.Fatalf("invalid kind created batch data: %v", err)
	}
}

func TestRetranslationExportRejectsNonTranslatableAndMixedExamples(t *testing.T) {
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	catalog := retranslationTestCatalog(1)
	catalog.Examples = []Example{
		retranslationTestExample("example:demo/empty.go", "_content/tour/demo/empty.go", "package main\n\nfunc main() {}\n"),
		retranslationTestExample("example:demo/comment.go", "_content/tour/demo/comment.go", "package main\n\n// Translate this comment.\nfunc main() {}\n"),
	}
	if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: []string{catalog.Examples[0].ID}}); err == nil || !strings.Contains(err.Error(), "没有需要翻译的普通自然语言注释") {
		t.Fatalf("non-translatable example error=%v", err)
	}
	base := filepath.Join(root, "data", "retranslation-runs", "zh-CN")
	if entries, err := os.ReadDir(base); err == nil && len(entries) != 0 {
		t.Fatalf("failed export created batch entries: %v", entries)
	} else if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: []string{"lesson/1", catalog.Examples[1].ID}}); err == nil || !strings.Contains(err.Error(), "不能混合") {
		t.Fatalf("mixed-kind error=%v", err)
	}
}

func TestRetranslationExportDefaultSelectionRemainsPageOnly(t *testing.T) {
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	catalog := retranslationTestCatalog(1)
	catalog.Examples = []Example{retranslationTestExample("example:demo/comment.go", "_content/tour/demo/comment.go", "package main\n\n// Translate this comment.\nfunc main() {}\n")}
	result, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN"})
	if err != nil {
		t.Fatal(err)
	}
	manifest := readRetranslationManifest(t, root, result.BatchID)
	if !reflect.DeepEqual(result.UnitIDs, []string{"lesson/1"}) || manifest.UnitKind != UnitKindPage {
		t.Fatalf("default export selected non-page unit: result=%+v manifest=%+v", result, manifest)
	}
}

func TestRetranslationExportAutomaticProgressionAfterFutureManualPage(t *testing.T) {
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	catalog := retranslationTestCatalog(23)

	manualPageID := catalog.Pages[14].ID
	manual, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{
		Locale: "zh-CN", BatchID: "manual-future-page", UnitIDs: []string{manualPageID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(manual.UnitIDs, []string{manualPageID}) {
		t.Fatalf("manual unit IDs = %v, want [%s]", manual.UnitIDs, manualPageID)
	}

	exported := map[string]bool{manualPageID: true}
	for {
		var want []string
		for _, page := range catalog.Pages {
			if exported[page.ID] {
				continue
			}
			want = append(want, page.ID)
			if len(want) == 10 {
				break
			}
		}

		result, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", Limit: 10})
		if err != nil {
			t.Fatal(err)
		}
		if len(want) == 0 {
			if !result.AllExported || result.UnitCount != 0 {
				t.Fatalf("completed result = %+v", result)
			}
			break
		}
		if result.AllExported || !reflect.DeepEqual(result.UnitIDs, want) {
			t.Fatalf("automatic unit IDs = %v, want earliest unexported %v", result.UnitIDs, want)
		}
		for _, pageID := range result.UnitIDs {
			if exported[pageID] {
				t.Fatalf("page_id %q exported more than once", pageID)
			}
			exported[pageID] = true
		}
	}

	base := filepath.Join(root, "data", "retranslation-runs", "zh-CN")
	entries, err := os.ReadDir(base)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		manifest := readRetranslationManifest(t, root, entry.Name())
		for _, unit := range manifest.Units {
			counts[unit.UnitID]++
		}
	}
	if len(counts) != len(catalog.Pages) {
		t.Fatalf("exported page count = %d, want %d", len(counts), len(catalog.Pages))
	}
	for _, page := range catalog.Pages {
		if counts[page.ID] != 1 {
			t.Errorf("page_id %q occurrence count = %d, want 1", page.ID, counts[page.ID])
		}
	}
}

func TestRetranslationExportManualSelectionErrors(t *testing.T) {
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	catalog := retranslationTestCatalog(3)
	if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: []string{"lesson/1", "lesson/1"}}); err == nil || !strings.Contains(err.Error(), "duplicate requested") {
		t.Fatalf("duplicate request error = %v", err)
	}
	if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: []string{"lesson/1", "lesson/1"}, AllowReexport: true}); err == nil || !strings.Contains(err.Error(), "duplicate requested") {
		t.Fatalf("duplicate reexport request error = %v", err)
	}
	if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: []string{"missing/1"}}); err == nil || !strings.Contains(err.Error(), "unknown translation unit") {
		t.Fatalf("unknown request error = %v", err)
	}
	if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: []string{"missing/1"}, AllowReexport: true}); err == nil || !strings.Contains(err.Error(), "unknown translation unit") {
		t.Fatalf("unknown reexport request error = %v", err)
	}
	if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", AllowReexport: true}); err == nil || !strings.Contains(err.Error(), "requires at least one --id") {
		t.Fatalf("reexport without id error = %v", err)
	}
	if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", Limit: -1}); err == nil || !strings.Contains(err.Error(), "greater than zero") {
		t.Fatalf("invalid limit error = %v", err)
	}
	if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", Limit: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: []string{"lesson/1"}}); err == nil || !strings.Contains(err.Error(), "already exported") {
		t.Fatalf("already exported error = %v", err)
	}
	revision, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: []string{"lesson/1"}, AllowReexport: true})
	if err != nil {
		t.Fatal(err)
	}
	if revision.BatchID != "codex-zh-CN-002" || len(revision.UnitIDs) != 1 || revision.UnitIDs[0] != "lesson/1" {
		t.Fatalf("revision result = %+v", revision)
	}
	automatic, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if automatic.BatchID != "codex-zh-CN-003" || !reflect.DeepEqual(automatic.UnitIDs, []string{"lesson/2", "lesson/3"}) {
		t.Fatalf("automatic result after revision = %+v", automatic)
	}
}

func TestRetranslationExportRejectsBrokenAndDuplicateHistory(t *testing.T) {
	catalog := retranslationTestCatalog(3)
	t.Run("broken manifest", func(t *testing.T) {
		root := t.TempDir()
		writeRetranslationExportFixture(t, root, "zh-CN")
		dir := filepath.Join(root, "data", "retranslation-runs", "zh-CN", "chatgpt-zh-CN-001")
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte("{"), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN"}); err == nil || !strings.Contains(err.Error(), "parse retranslation manifest") {
			t.Fatalf("broken manifest error = %v", err)
		}
	})
	t.Run("duplicate historical page remains exported", func(t *testing.T) {
		root := t.TempDir()
		writeRetranslationExportFixture(t, root, "zh-CN")
		base := filepath.Join(root, "data", "retranslation-runs", "zh-CN")
		for i := 1; i <= 2; i++ {
			batchID := "chatgpt-zh-CN-00" + fmtInt(i)
			dir := filepath.Join(base, batchID)
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			manifest := RetranslationBatchManifest{SchemaVersion: 2, BatchID: batchID, Locale: "zh-CN", ProtectionMode: "default", UnitKind: UnitKindPage, UnitCount: 1, Units: []RetranslationBatchUnit{{UnitID: "lesson/1", UnitKind: UnitKindPage}}}
			if err := writeTranslationJSON(filepath.Join(dir, "manifest.json"), manifest); err != nil {
				t.Fatal(err)
			}
		}
		result, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", Limit: 10})
		if err != nil {
			t.Fatal(err)
		}
		if result.BatchID != "codex-zh-CN-003" || !reflect.DeepEqual(result.UnitIDs, []string{"lesson/2", "lesson/3"}) {
			t.Fatalf("automatic result with duplicate history = %+v", result)
		}
	})
}

func TestRetranslationExportRejectsExistingExplicitBatch(t *testing.T) {
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	catalog := retranslationTestCatalog(2)
	batchID := "manual-recovery"
	dir := filepath.Join(root, "data", "retranslation-runs", "zh-CN", batchID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	manifest := RetranslationBatchManifest{SchemaVersion: 2, BatchID: batchID, Locale: "zh-CN", ProtectionMode: "default", UnitKind: UnitKindPage, UnitCount: 1, Units: []RetranslationBatchUnit{{UnitID: "lesson/1", UnitKind: UnitKindPage}}}
	if err := writeTranslationJSON(filepath.Join(dir, "manifest.json"), manifest); err != nil {
		t.Fatal(err)
	}
	if _, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", BatchID: batchID, UnitIDs: []string{"lesson/2"}}); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("existing batch error = %v", err)
	}
}

func TestRetranslationExportMatchesTranslationRunnerDefaultInput(t *testing.T) {
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	catalog := retranslationTestCatalog(1)
	page := catalog.Pages[0]
	if err := os.MkdirAll(filepath.Join(root, "locales", "zh-CN"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := writeStatuses(filepath.Join(root, "locales", "zh-CN", "status.tsv"), []Status{{UnitID: page.ID, State: "pending", SourceSHA256: page.SourceSHA256}}); err != nil {
		t.Fatal(err)
	}
	result, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	exported, err := os.ReadFile(filepath.Join(root, result.BatchPath, "inputs", flattenedPageArticleName(page.ID)))
	if err != nil {
		t.Fatal(err)
	}
	var sent TranslationAPIRequest
	client := &TranslationClient{Endpoint: "https://example.invalid", HTTP: mockHTTP(func(request *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(body, &sent); err != nil {
			t.Fatal(err)
		}
		response := `{"id":"test","choices":[{"message":{"role":"assistant","content":"invalid"},"finish_reason":"stop"}],"usage":{}}`
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(response))}, nil
	})}
	runner := TranslationRunner{Root: root, Catalog: catalog, Client: client, Dev: true}
	if _, err := runner.Run(context.Background(), page.ID, "zh-CN", "test-key"); err != nil {
		t.Fatal(err)
	}
	if len(sent.Messages) != 2 || !strings.HasSuffix(sent.Messages[1].Content, string(exported)) {
		t.Fatalf("runner user message does not contain the exact exported protected input\nexported: %q\nuser: %q", exported, sent.Messages[1].Content)
	}
	glossary, err := LoadGlossary(root, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	protected := prepareDefaultTranslationInput(page.Source, page.SourceSHA256, glossary)
	if string(exported) != protected.Text {
		t.Fatalf("exported bytes differ from shared Default input\nexported: %q\ndefault: %q", exported, protected.Text)
	}
}

func TestRetranslationExportSelectsReadyStatusWithStaleSource(t *testing.T) {
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	old := retranslationTestCatalog(1)
	first, err := ExportRetranslationBatch(root, old, RetranslationExportOptions{Locale: "zh-CN", Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	oldPage := old.Pages[0]
	if err := writeStatuses(filepath.Join(root, "locales", "zh-CN", "status.tsv"), []Status{{UnitID: oldPage.ID, State: "ready", Attempts: 1, SourceSHA256: oldPage.SourceSHA256, CandidatePath: "locales/zh-CN/candidates/lesson-1.article"}}); err != nil {
		t.Fatal(err)
	}
	current := retranslationTestCatalog(1)
	current.Pages[0].Source = []byte("* Page\n\nUse the updated `Go` source.\n")
	current.Pages[0].SourceSHA256 = sum(current.Pages[0].Source)
	second, err := ExportRetranslationBatch(root, current, RetranslationExportOptions{Locale: "zh-CN", Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if first.BatchID != "codex-zh-CN-001" || second.BatchID != "codex-zh-CN-002" || !reflect.DeepEqual(second.UnitIDs, []string{current.Pages[0].ID}) {
		t.Fatalf("stale ready export first=%+v second=%+v", first, second)
	}
	third, err := ExportRetranslationBatch(root, current, RetranslationExportOptions{Locale: "zh-CN", Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !third.AllExported || third.UnitCount != 0 {
		t.Fatalf("current source was exported twice: %+v", third)
	}
}

func TestRetranslationExportSkipsMatchingReadyStatusAndKeepsPendingExportable(t *testing.T) {
	t.Run("matching ready", func(t *testing.T) {
		root := t.TempDir()
		writeRetranslationExportFixture(t, root, "zh-CN")
		catalog := retranslationTestCatalog(1)
		page := catalog.Pages[0]
		if err := writeStatuses(filepath.Join(root, "locales", "zh-CN", "status.tsv"), []Status{{UnitID: page.ID, State: "ready", Attempts: 1, SourceSHA256: page.SourceSHA256, CandidatePath: "locales/zh-CN/candidates/lesson-1.article"}}); err != nil {
			t.Fatal(err)
		}
		result, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", Limit: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !result.AllExported || result.UnitCount != 0 {
			t.Fatalf("matching ready result=%+v", result)
		}
	})
	t.Run("pending", func(t *testing.T) {
		root := t.TempDir()
		writeRetranslationExportFixture(t, root, "zh-CN")
		catalog := retranslationTestCatalog(1)
		page := catalog.Pages[0]
		if err := writeStatuses(filepath.Join(root, "locales", "zh-CN", "status.tsv"), []Status{{UnitID: page.ID, State: "pending", SourceSHA256: page.SourceSHA256}}); err != nil {
			t.Fatal(err)
		}
		result, err := ExportRetranslationBatch(root, catalog, RetranslationExportOptions{Locale: "zh-CN", Limit: 1})
		if err != nil {
			t.Fatal(err)
		}
		if result.UnitCount != 1 || !reflect.DeepEqual(result.UnitIDs, []string{page.ID}) {
			t.Fatalf("pending result=%+v", result)
		}
	})
}
