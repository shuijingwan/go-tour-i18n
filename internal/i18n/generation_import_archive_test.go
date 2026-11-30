package i18n

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnapshotRevisionImportedRetryProvenance(t *testing.T) {
	root, c, ids := futureContentFixtureSize(t, 1)
	id := ids[0]
	checkpointGenerate(t, root, c, ids)
	futureSnapshot(t, root, c, "retry-provenance-baseline")
	futureRecord(t, root, c, "retry-provenance-baseline", "", "B", "Improve this exact message.", ids)
	e, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: "zh-CN", Generator: RetranslationGeneratorChatGPT, UnitIDs: ids, AllowReexport: true, PreviousSnapshotID: "retry-provenance-baseline"})
	if err != nil {
		t.Fatal(err)
	}
	initial, _, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	futureImport(t, root, c, initial, map[string][]byte{id: []byte("synthetic invalid protected response\n")})
	if p, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: "zh-CN", BatchID: e.BatchID}); err != nil || p.RestoreFailed != 1 {
		t.Fatal("retry requires a real failed fixture attempt", p, err)
	}
	retry, gm, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID, UnitID: id})
	if err != nil {
		t.Fatal(err)
	}
	_, files, err := readGenerationBundle(retry)
	if err != nil {
		t.Fatal(err)
	}
	out := gm.ExpectedOutputs[0]
	if gm.TaskKind != "translation-unit-retry" || gm.Attempt != 2 || out.UnitID != id || !strings.HasPrefix(out.BundlePath, "outputs/") {
		t.Fatal("fixture lacks the formal retry ExpectedOutput", gm)
	}
	futureImport(t, root, c, retry, map[string][]byte{id: files["formal/protected-candidates/"+filepath.Base(out.BundlePath)]})
	if p, err := ProcessRetranslationRetry(root, c, RetranslationRetryOptions{Locale: "zh-CN", BatchID: e.BatchID, UnitID: id}); err != nil || p.ValidationPassed != 1 {
		t.Fatal("imported retry", p, err)
	}
	latest, err := selectLatestRetranslationUnits(root, c, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	choice := latest.selectedByID[id]
	m, err := readRetranslationProcessManifest(choice.batchDir, "zh-CN", choice.batchID)
	if err != nil {
		t.Fatal(err)
	}
	g, err := LoadGlossary(root, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	u, _ := c.Unit(id)
	v, err := validateSelectedRetranslationCandidate(root, c, "zh-CN", g, u, choice)
	if err != nil || v.attempt != 2 {
		t.Fatal("selected current retry", v, err)
	}
	inputs, err := revisionGenerationInputsCore(root, c, "zh-CN", m.Units, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	read := func(selected selectedRetranslationUnit) ([]GlossaryArchiveReference, error) {
		return verifyImportedRevisionInvocationSnapshotInputs(root, c, "zh-CN", selected, v, m, inputs, nil)
	}
	base := "data/retranslation-runs/zh-CN/" + e.BatchID + "/generation-imports/"
	name := strings.TrimSuffix(filepath.Base(choice.manifest.InputPath), filepath.Ext(choice.manifest.InputPath)) + "-attempt-002-manifest.json"
	receiptPath := base + name
	receiptBytes, err := readSnapshotReferencedFile(root, receiptPath)
	if err != nil || filepath.Base(generationImportReceiptPath(choice.batchDir, gm)) != name || out.BundlePath != "outputs/"+filepath.Base(choice.manifest.InputPath) {
		t.Fatal("formal receipt identity/path", name, err)
	}
	if _, err := os.Stat(filepath.Join(root, base, "-attempt-002-manifest.json")); !os.IsNotExist(err) {
		t.Fatal("empty-stem receipt must not exist")
	}
	refs, err := read(choice)
	if err != nil {
		t.Fatal("Snapshot provenance must consume the exact imported retry", err)
	}
	want := map[string]string{receiptPath: sum(receiptBytes), importedGenerationArchive("zh-CN", sum(retry)): sum(retry)}
	for _, ref := range refs {
		if sha, ok := want[ref.Path]; ok && sha == ref.SHA256 {
			delete(want, ref.Path)
		}
	}
	if len(want) != 0 {
		t.Fatal("retry receipt/archive not bound", want)
	}
	for _, name := range []string{"wrong-receipt", "wrong-bundle-path", "wrong-output-identity", "wrong-input-identity", "archive-tamper", "no-fallback"} {
		t.Run(name, func(t *testing.T) {
			selected := choice
			path, original := receiptPath, receiptBytes
			var r GenerationResultBundleManifest
			if err := json.Unmarshal(receiptBytes, &r); err != nil {
				t.Fatal(err)
			}
			switch name {
			case "wrong-bundle-path":
				selected.manifest.InputPath = "inputs/unrelated.article"
				if _, err := read(selected); err == nil || !strings.Contains(err.Error(), "unrelated-attempt-002-manifest.json") {
					t.Fatal("wrong probe path searched for another receipt", err)
				}
				return
			case "wrong-receipt":
				original = mustReadAuthorizationFixture(t, root, base+"initial-manifest.json")
			case "wrong-output-identity":
				r.Outputs[0].BundlePath = "outputs/unrelated.article"
				original = mustJSON(r)
			case "wrong-input-identity":
				r.InputIdentitySHA256 = strings.Repeat("0", 64)
				original = mustJSON(r)
			case "archive-tamper":
				path, original = importedGenerationArchive("zh-CN", sum(retry)), append(bytes.Clone(retry), '\n')
			case "no-fallback":
				decoy := base + "-attempt-002-manifest.json"
				writeSnapshotSource(t, root, decoy, receiptBytes)
				defer os.Remove(filepath.Join(root, decoy))
				if err := os.Remove(filepath.Join(root, receiptPath)); err != nil {
					t.Fatal(err)
				}
				defer writeSnapshotSource(t, root, receiptPath, receiptBytes)
				if _, err := read(choice); err == nil || !strings.Contains(err.Error(), filepath.Base(receiptPath)) {
					t.Fatal("missing exact receipt used a decoy/fallback", err)
				}
				return
			}
			before := mustReadAuthorizationFixture(t, root, path)
			writeSnapshotSource(t, root, path, original)
			defer writeSnapshotSource(t, root, path, before)
			if _, err := read(selected); err == nil {
				t.Fatal("invalid retry provenance admitted")
			}
		})
	}
}
