package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
	for _, name := range []string{"same-predecessor", "same-reopen", "hidden-current-export", "unknown-ancestor", "wrong-finding", "wrong-source", "input-tamper", "input-rehashed", "input-missing", "processed", "imported", "pending-output", "ancestor-tamper", "ancestor-missing"} {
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
			case "processed", "imported", "pending-output":
				path := map[string]string{"processed": "result.json", "imported": "generation-imports/initial-manifest.json", "pending-output": "raw-responses/pending.article"}[name]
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
