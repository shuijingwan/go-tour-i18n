package i18n

import (
	"encoding/json"
	"testing"
)

func TestNativeAcceptedImportDoesNotBecomeOrdinaryLegacySelector(t *testing.T) {
	c := glossaryStaleTestCatalog()
	u, err := c.Unit("lesson/1")
	if err != nil || !nativeAcceptedPage(c, u.ID) {
		t.Fatal("native owner missing", err)
	}
	r := RetranslationBatchUnit{UnitID: u.ID, UnitKind: u.Kind, SourcePath: u.SourcePath, SourceSHA256: u.SourceSHA256, InputPath: "inputs/lesson-1.article", ReexportReason: RetranslationReexportReasonGlossaryInputStale}
	m := &RetranslationBatchManifest{Locale: "zh-CN", BatchID: "chatgpt-zh-CN-001", UnitKind: UnitKindPage, UnitCount: 1, Units: []RetranslationBatchUnit{r}}
	v := RetranslationValidation{Attempt: 1, RawResponsePath: "raw-responses/lesson-1.article"}
	raw := []byte("exact native response\n")
	imported := GenerationResultBundleManifest{SchemaVersion: GenerationResultBundleSchemaVersion, Kind: "go-tour-i18n/generation-result-bundle", Locale: m.Locale, BatchID: m.BatchID, TaskKind: "translation-unit-glossary-stale-recovery", Attempt: 1, Provider: "chatgpt", Model: FormalChatGPTGenerationModel, GenerationBundleSHA256: sum([]byte("original unavailable ZIP")), InputIdentitySHA256: sum([]byte("original input identity")), GenerationManifest: NewTransportBundleFile("generation-manifest.json", "", []byte("opaque original manifest")), Outputs: []TransportBundleFile{NewTransportBundleFile("outputs/lesson-1.article", "", raw)}}
	if err := verifyNativeAcceptedImport(m, r, v, raw, imported); err != nil {
		t.Fatal(err)
	}
	options := LegacyGenerationProvenanceOptions{Locale: m.Locale, ContentPackage: tourNativeTranslationPackage, BatchID: m.BatchID, UnitID: u.ID, CurrentUnitID: u.ID, Attempt: 1, TaskKind: imported.TaskKind, ImportReceipt: GlossaryArchiveReference{"data/retranslation-runs/zh-CN/" + m.BatchID + "/generation-imports/initial-manifest.json", sum(mustJSON(imported))}, OriginalBundleSHA256: imported.GenerationBundleSHA256, PreviousSnapshotID: "independent-a", SnapshotSHA256: sum([]byte("historical Snapshot"))}
	if err := validateLegacyProvenanceOptions(options); err == nil {
		t.Fatal("ordinary legacy contract widened to native IDs/recovery task")
	}
	for _, mode := range []string{"attempt", "task", "identity", "output-hash", "output-size", "provider"} {
		t.Run(mode, func(t *testing.T) {
			var bad GenerationResultBundleManifest
			if err := json.Unmarshal(mustJSON(imported), &bad); err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "attempt":
				bad.Attempt = 2
			case "task":
				bad.TaskKind = "translation-unit-revision"
			case "identity":
				bad.InputIdentitySHA256 = "not-a-SHA"
			case "output-hash":
				bad.Outputs[0].SHA256 = sum([]byte("different raw"))
			case "output-size":
				bad.Outputs[0].Size++
			case "provider":
				bad.Provider = "invented"
			}
			if err := verifyNativeAcceptedImport(m, r, v, raw, bad); err == nil {
				t.Fatal("changed native import identity accepted", mode)
			}
		})
	}
	if err := verifyNativeAcceptedImport(m, r, v, append(raw, ' '), imported); err == nil {
		t.Fatal("raw tamper accepted")
	}
	copy := *c
	copy.Adapted = []AdaptedTranslationUnit{{Unit: *u, Adapter: futureCardAdapter{}}}
	if nativeAcceptedPage(&copy, u.ID) {
		t.Fatal("adapted/unknown authority acquired native inverse")
	}
	copy = *c
	copy.Pages = nil
	if nativeAcceptedPage(&copy, u.ID) {
		t.Fatal("missing native authority acquired inverse")
	}
}
