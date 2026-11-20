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

func TestSupersededQCExportOrdinaryProvenance(t *testing.T) {
	u := &TranslationUnit{ID: "fixture/item", Kind: UnitKindPage, SourcePath: "fixtures/item.md", SourceSHA256: sum([]byte("source"))}
	input := RetranslationBatchUnit{InputSHA256: sum([]byte("saved input")), ProtectedTokenCount: 3}
	judgment := QualityCheckResult{Index: 1, UnitID: u.ID, Rating: "B", Finding: "Exact original independent finding."}
	record := RetranslationBatchUnit{UnitID: u.ID, UnitKind: u.Kind, SourcePath: u.SourcePath, SourceSHA256: u.SourceSHA256,
		InputPath: "inputs/fixture-item.article", InputSHA256: input.InputSHA256, ProtectedTokenCount: input.ProtectedTokenCount,
		PreviousSnapshotID: "old-review", RevisionFeedbackSource: "quality_check", PreviousRating: judgment.Rating, PreviousFinding: judgment.Finding}
	for _, rating := range []string{"B", "C", "D"} {
		for _, issues := range [][]string{nil, {}} {
			legal, original := record, judgment
			legal.PreviousRating, original.Rating, legal.PreviousReviewIssues = rating, rating, issues
			if !matchesOrdinaryQCExportProvenance(legal, u, "old-review", original, input) {
				t.Fatalf("legal ordinary QC record rejected: rating=%s issues=%#v", rating, issues)
			}
		}
	}
	// Exercise every real struct field, including every optional provenance
	// field. A future field silently ignored by the predicate fails this test.
	typ := reflect.TypeOf(record)
	for i := 0; i < typ.NumField(); i++ {
		t.Run(typ.Field(i).Name, func(t *testing.T) {
			bad := record
			field := reflect.ValueOf(&bad).Elem().Field(i)
			switch field.Kind() {
			case reflect.String:
				field.SetString(field.String() + "-foreign")
			case reflect.Int:
				field.SetInt(field.Int() + 1)
			case reflect.Pointer:
				field.Set(reflect.New(field.Type().Elem()))
			case reflect.Slice:
				field.Set(reflect.ValueOf([]string{"foreign review issue"}))
			default:
				t.Fatal("new provenance field requires an explicit contract test", field.Kind())
			}
			if matchesOrdinaryQCExportProvenance(bad, u, "old-review", judgment, input) {
				t.Fatal("changed or forbidden provenance accepted", typ.Field(i).Name)
			}
		})
	}
	for _, rating := range []string{"A", "", "unknown"} {
		bad, original := record, judgment
		bad.PreviousRating, original.Rating = rating, rating
		if matchesOrdinaryQCExportProvenance(bad, u, "old-review", original, input) {
			t.Fatal("non-B/C/D origin accepted", rating)
		}
	}
}

func TestSurfaceReopenExportAfterCorrectedAncestorQC(t *testing.T) {
	root, c, ids := futureContentFixtureSize(t, 1)
	checkpointGenerate(t, root, c, ids)
	const old = "original-non-a-review"
	s := futureSnapshot(t, root, c, old)
	futureRecord(t, root, c, old, "", "B", "Original finding later withdrawn by its Independent Reviewer.", ids)
	o := RetranslationExportOptions{Locale: "zh-CN", Generator: RetranslationGeneratorChatGPT, UnitIDs: ids, AllowReexport: true, PreviousSnapshotID: old, BatchID: "chatgpt-zh-CN-900"}
	branch, err := ExportRetranslationBatch(root, c, o)
	if err != nil {
		t.Fatal(err)
	}
	// Match the real false negative: original B/finding and its export remain
	// immutable, while a separate legitimate correction overlays A/empty finding.
	correction, err := RecordQualityCheckCorrection(root, c, correctionEvidenceFor(t, root, s, ids[0]))
	if err != nil {
		t.Fatal(err)
	}
	original, err := readOriginalQualityCheckResults(root, o.Locale, s)
	if err != nil {
		t.Fatal(err)
	}
	effective, err := readQualityCheckResults(root, o.Locale, s)
	if err != nil || original.Results[0].Rating != "B" || effective.Results[0].Rating != "A" || effective.Results[0].Finding != "" {
		t.Fatal("fixture must distinguish original export provenance from corrected judgment", original, effective, err)
	}
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: o.Locale, SnapshotID: old}); err != nil {
		t.Fatal(err)
	}
	// Install the shared Surface fixture's complete machine authority before
	// freezing a zero-review successor's current re-attestation.
	aggregateSurfaceAuthorityFixture(t, root, c, old)
	const current = "accepted-after-correction"
	futureSnapshot(t, root, c, current)
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: o.Locale, SnapshotID: current, PreviousSnapshotID: old}); err != nil {
		t.Fatal(err)
	}
	_, reopen := aggregateSurfaceAuthorityFixture(t, root, c, current)
	if _, _, err := RecordQualityCheckSurfaceReopen(root, c, reopen); err != nil {
		t.Fatal(err)
	}
	o.PreviousSnapshotID, o.SurfaceReopenID, o.BatchID = current, reopen.ReopenID, "chatgpt-zh-CN-901"
	data, err := readCompatibilityFile(root, correction.Path)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"tampered-correction", "missing-correction"} {
		t.Run(name, func(t *testing.T) {
			defer writeSnapshotSource(t, root, correction.Path, data)
			if name == "missing-correction" {
				if err := os.Remove(filepath.Join(root, correction.Path)); err != nil {
					t.Fatal(err)
				}
			} else {
				writeSnapshotSource(t, root, correction.Path, append(bytes.Clone(data), 'x'))
			}
			if _, err := ExportRetranslationBatch(root, c, o); err == nil {
				t.Fatal("unverified correction accepted")
			}
		})
	}
	result, err := ExportRetranslationBatch(root, c, o)
	if err != nil || result.UnitCount != 1 {
		t.Fatal("later correction retroactively changed original export provenance", result, err)
	}
	m, err := readRetranslationProcessManifest(filepath.Join(root, branch.BatchPath), o.Locale, branch.BatchID)
	if err != nil || m.Units[0].PreviousRating != "B" || m.Units[0].PreviousFinding != original.Results[0].Finding {
		t.Fatal("original branch was rewritten", m, err)
	}
}

func TestSurfaceReopenExportAfterFinalizedAncestorBranch(t *testing.T) {
	root, c, ids := futureContentFixture(t)
	checkpointGenerate(t, root, c, ids)
	const old = "old-review"
	futureSnapshot(t, root, c, old)
	futureRecord(t, root, c, old, "", "B", "Old independent QC defect.", ids[:1])
	for _, id := range ids[1:] {
		futureRecord(t, root, c, old, "", "A", "", []string{id})
	}
	o := RetranslationExportOptions{Locale: "zh-CN", Generator: RetranslationGeneratorChatGPT, UnitIDs: ids[:1], AllowReexport: true, PreviousSnapshotID: old, BatchID: "chatgpt-zh-CN-900"}
	branch, err := ExportRetranslationBatch(root, c, o)
	if err != nil {
		t.Fatal(err)
	}
	// A different legal revision is processed and independently reviewed. The
	// abandoned branch has the larger batch number: numbers prove no ancestry.
	o.BatchID = "chatgpt-zh-CN-004"
	revision, err := ExportRetranslationBatch(root, c, o)
	if err != nil {
		t.Fatal(err)
	}
	bundle, m, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: o.Locale, BatchID: revision.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	_, files, err := readGenerationBundle(bundle)
	if err != nil {
		t.Fatal(err)
	}
	raw := files["formal/inputs/"+filepath.Base(m.ExpectedOutputs[0].BundlePath)]
	updated := bytes.Replace(raw, []byte("Read this message."), []byte("Read this updated message."), 1)
	if bytes.Equal(raw, updated) {
		t.Fatal("fixture did not revise the reviewed candidate")
	}
	futureImport(t, root, c, bundle, map[string][]byte{ids[0]: updated})
	if result, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: o.Locale, BatchID: revision.BatchID}); err != nil || result.ValidationPassed != 1 {
		t.Fatal(result, err)
	}
	const current = "accepted-successor"
	futureSnapshot(t, root, c, current)
	futureRecord(t, root, c, current, old, "A", "", ids[:1])
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: o.Locale, SnapshotID: current, PreviousSnapshotID: old}); err != nil {
		t.Fatal(err)
	}
	_, reopen := aggregateSurfaceAuthorityFixture(t, root, c, current)
	if _, _, err := RecordQualityCheckSurfaceReopen(root, c, reopen); err != nil {
		t.Fatal(err)
	}
	o.PreviousSnapshotID, o.SurfaceReopenID, o.UnitIDs = current, reopen.ReopenID, ids
	o.BatchID = "chatgpt-zh-CN-901"
	manifestPath := branch.BatchPath + "/manifest.json"
	manifestBytes, err := readCompatibilityFile(root, manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := decodeRetranslationManifest(manifestBytes)
	if err != nil {
		t.Fatal(err)
	}
	inputPath := branch.BatchPath + "/" + manifest.Units[0].InputPath
	input, err := readCompatibilityFile(root, inputPath)
	if err != nil {
		t.Fatal(err)
	}
	reject := func(t *testing.T) {
		t.Helper()
		if _, err := ExportRetranslationBatch(root, c, o); err == nil {
			t.Fatal("conflicting or unproved export branch accepted")
		}
		if _, err := os.Lstat(filepath.Join(root, "data/retranslation-runs/zh-CN", o.BatchID)); !os.IsNotExist(err) {
			t.Fatal("rejected export published a batch", err)
		}
	}
	for _, name := range []string{"same-predecessor", "same-reopen", "hidden-current-export", "unknown-ancestor", "unknown-provenance-field", "wrong-finding", "wrong-source", "input-tamper", "input-rehashed", "input-missing", "processed", "imported", "raw-response", "candidate", "validation", "pending-output", "ancestor-tamper", "ancestor-missing"} {
		t.Run(name, func(t *testing.T) {
			bad := *manifest
			bad.Units = append([]RetranslationBatchUnit(nil), manifest.Units...)
			defer writeSnapshotSource(t, root, manifestPath, manifestBytes)
			switch name {
			case "same-predecessor":
				bad.Units[0].PreviousSnapshotID = current
			case "same-reopen":
				bad.Units[0].RevisionFeedbackSource = "surface_review"
				bad.Units[0].RevisionAuthorizationID = reopen.ReopenID
			case "hidden-current-export":
				// A numerically newer abandoned branch cannot hide a conflicting
				// current-predecessor export elsewhere in the batch namespace.
				conflict := bad
				conflict.BatchID = "chatgpt-zh-CN-005"
				conflict.Units = append([]RetranslationBatchUnit(nil), bad.Units...)
				conflict.Units[0].PreviousSnapshotID = current
				conflictPath := "data/retranslation-runs/zh-CN/" + conflict.BatchID
				writeSnapshotSource(t, root, conflictPath+"/inputs/"+filepath.Base(inputPath), input)
				if err := writeTranslationJSON(filepath.Join(root, conflictPath, "manifest.json"), conflict); err != nil {
					t.Fatal(err)
				}
				defer os.RemoveAll(filepath.Join(root, conflictPath))
			case "unknown-ancestor":
				bad.Units[0].PreviousSnapshotID = "unrelated-review"
			case "wrong-finding":
				bad.Units[0].PreviousFinding = "Unbound finding."
			case "wrong-source":
				bad.Units[0].SourceSHA256 = sum([]byte("changed source"))
			case "input-tamper", "input-rehashed", "input-missing":
				defer writeSnapshotSource(t, root, inputPath, input)
				if name == "input-missing" {
					if err := os.Remove(filepath.Join(root, inputPath)); err != nil {
						t.Fatal(err)
					}
				} else {
					writeSnapshotSource(t, root, inputPath, append(bytes.Clone(input), 'x'))
					if name == "input-rehashed" {
						bad.Units[0].InputSHA256 = sum(append(bytes.Clone(input), 'x'))
					}
				}
			case "processed", "imported", "raw-response", "candidate", "validation", "pending-output":
				path := map[string]string{"processed": "result.json", "imported": "generation-imports/initial-manifest.json", "raw-response": "raw-responses/output.article", "candidate": "candidates/output.article", "validation": "validation/output.json", "pending-output": ".generation-import.pending"}[name]
				writeSnapshotSource(t, root, branch.BatchPath+"/"+path, []byte("must not be ignored\n"))
				defer os.RemoveAll(filepath.Join(root, branch.BatchPath, strings.Split(path, "/")[0]))
			case "ancestor-tamper", "ancestor-missing":
				path := filepath.ToSlash(qualityCheckResultsPath("", o.Locale, old))
				data, err := readCompatibilityFile(root, path)
				if err != nil {
					t.Fatal(err)
				}
				defer writeSnapshotSource(t, root, path, data)
				if name == "ancestor-missing" {
					if err := os.Remove(filepath.Join(root, path)); err != nil {
						t.Fatal(err)
					}
				} else {
					writeSnapshotSource(t, root, path, append(bytes.Clone(data), 'x'))
				}
			}
			if err := writeTranslationJSON(filepath.Join(root, manifestPath), bad); err != nil {
				t.Fatal(err)
			}
			if name == "unknown-provenance-field" {
				var wire map[string]any
				if err := json.Unmarshal(mustJSON(bad), &wire); err != nil {
					t.Fatal(err)
				}
				wire["units"].([]any)[0].(map[string]any)["unknown_provenance"] = "foreign"
				if err := writeTranslationJSON(filepath.Join(root, manifestPath), wire); err != nil {
					t.Fatal(err)
				}
			}
			reject(t)
		})
	}
	result, err := ExportRetranslationBatch(root, c, o)
	if err != nil || result.UnitCount != len(ids) {
		t.Fatal("unconsumed ancestor branch blocked the new Surface finding", result, err)
	}
	newManifest, err := readRetranslationProcessManifest(filepath.Join(root, result.BatchPath), o.Locale, result.BatchID)
	if err != nil {
		t.Fatal(err)
	}
	for _, unit := range newManifest.Units {
		if unit.PreviousSnapshotID != current || unit.RevisionAuthorizationID != reopen.ReopenID || unit.RevisionFeedbackSource != "surface_review" || unit.PreviousRating != "A" || unit.PreviousFinding == manifest.Units[0].PreviousFinding {
			t.Fatal("old QC branch replaced the new Surface authority", unit)
		}
	}
	if data, err := readCompatibilityFile(root, manifestPath); err != nil || !bytes.Equal(data, manifestBytes) {
		t.Fatal("export changed the abandoned branch", err)
	}
	// A current reopen is consumed even before its Generation/import/process.
	o.BatchID = "chatgpt-zh-CN-902"
	reject(t)
}
