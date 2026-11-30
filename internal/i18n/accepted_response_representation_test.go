package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

func TestAcceptedResponseRepresentationPackage(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, current, original, plan, receipt, _ := authorizationMachineFixtureSize(t, 3, 1)
	resolution, err := current.ReplacementResolver(root, current, plan.Receipt.Options.HistoricalDocuments)
	if err != nil {
		t.Fatal(err)
	}
	old := resolution.HistoricalCatalog
	pkg := old.TranslationPackages[0].ID
	const previous = "frozen-ordinary-finding"
	frozen, frozenPath, err := CreateQualityCheckCandidateSnapshot(root, old, QualityCheckSnapshotOptions{Locale: "zh-CN", ContentPackage: pkg, SnapshotID: previous})
	if err != nil {
		t.Fatal(err)
	}
	id := old.TranslationScope[0] // Same-ID ordinary revision; siblings changed representation.
	futureRecord(t, root, old, previous, original.SnapshotID, "B", "Improve the ordinary prose.", []string{id})
	e, err := ExportRetranslationBatch(root, old, RetranslationExportOptions{Locale: "zh-CN", Generator: RetranslationGeneratorChatGPT, UnitIDs: []string{id}, PreviousSnapshotID: previous, AllowReexport: true})
	if err != nil {
		t.Fatal(err)
	}
	bundle, m, err := ExportTranslationUnitGenerationBundle(root, old, GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	_, files, err := readGenerationBundle(bundle)
	if err != nil {
		t.Fatal(err)
	}
	futureImport(t, root, old, bundle, map[string][]byte{id: files["formal/inputs/"+filepath.Base(m.ExpectedOutputs[0].BundlePath)]})
	if p, err := ProcessRetranslationBatch(root, old, RetranslationProcessOptions{Locale: "zh-CN", BatchID: e.BatchID}); err != nil || p.ValidationPassed != 1 {
		t.Fatal(p, err)
	}
	latest, err := selectLatestRetranslationUnits(root, current, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	record := latest.selectedByID[id].manifest
	if record.PreviousSnapshotID != previous || record.RevisionFeedbackSource != "quality_check" {
		t.Fatal("fixture lacks later ordinary QC revision")
	}
	historical, check, err := acceptedResponseCatalog(root, current, "zh-CN", record)
	if err != nil {
		t.Fatal("frozen package used current representation", err)
	}
	if !reflect.DeepEqual(historical.TranslationScope, old.TranslationScope) || reflect.DeepEqual(historical.TranslationScope, current.TranslationScope) {
		t.Fatal("catalog worlds conflated")
	}
	if err := checkSnapshotPackageBinding(root, historical, frozen, false); err != nil {
		t.Fatal(err)
	}
	if err := checkSnapshotPackageBinding(root, current, frozen, false); err == nil {
		t.Fatal("strict binding check weakened")
	}
	var decoderChecks []func() error
	for _, kind := range []string{"current-validation", "bridge"} {
		choice := latest.selectedByID[id]
		// Exercise only the decoder's scope selector, as in the existing frozen
		// authority tests. Its caller still verifies the full revision authority.
		if kind == "current-validation" {
			choice.manifest.RevisionFeedbackSource = CurrentValidationRevisionFeedback
		} else {
			choice.manifest.RepresentationBridge = &GlossaryArchiveReference{Path: "scope-only-bridge.json", SHA256: sum([]byte("scope-only marker"))}
		}
		got, err := snapshotRevisionEvidenceCatalog(root, current, "zh-CN", choice, current, &decoderChecks)
		if err != nil || !reflect.DeepEqual(got.TranslationScope, old.TranslationScope) {
			t.Fatal("decoder retained current package representation", kind, err)
		}
		if err := checkSnapshotPackageBinding(root, got, frozen, false); err != nil {
			t.Fatal(err)
		}
	}
	if len(decoderChecks) != 2 {
		t.Fatal("decoder dropped representation proof commit checks")
	}
	s, err := PrepareQualityCheckCandidateSnapshot(root, current, QualityCheckSnapshotOptions{Locale: "zh-CN", ContentPackage: pkg, SnapshotID: "ordinary-after-representation"})
	if err != nil {
		t.Fatal("successor Candidate Snapshot", err)
	}
	if !reflect.DeepEqual(s.ContentPackage.UnitIDs, current.TranslationScope) || s.Units[0].SelectedBatchID != e.BatchID || s.Units[1].RepresentationReconciliation == nil {
		t.Fatal("current package/revision lost")
	}
	if err := checkSnapshotPackageBinding(root, current, s, true); err != nil {
		t.Fatal(err)
	}
	lineage := &bridgeResponseLineage{}
	encoded := mustJSON(lineage)
	lineage.scopeChecks = []func() error{check}
	if !bytes.Equal(encoded, mustJSON(lineage)) {
		t.Fatal("current selection rewrote historical lineage JSON")
	}
	if err := lineage.check(root, "zh-CN"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"arbitrary-unit", "package-authority", "scope-identity", "source-sha", "frozen-reference", "receipt", "no-authority", "snapshot-CAS"} {
		t.Run(name, func(t *testing.T) {
			path := frozenPath
			before, err := readSnapshotReferencedFile(root, path)
			if err != nil {
				t.Fatal(err)
			}
			var changed QualityCheckSnapshotManifest
			if err := contentidentity.StrictJSON(before, &changed); err != nil {
				t.Fatal(err)
			}
			switch name {
			case "arbitrary-unit":
				changed.Units[1].UnitID = sum([]byte("arbitrary"))
				changed.ContentPackage.UnitIDs[1] = changed.Units[1].UnitID
			case "package-authority":
				changed.ContentPackage.AuthoritySHA256 = sum([]byte("wrong authority"))
			case "scope-identity":
				changed.ContentPackage.ScopeIdentitySHA256 = sum([]byte("wrong scope"))
			case "source-sha":
				path = frozen.Units[1].SourcePath
			case "frozen-reference":
				path = plan.Receipt.Options.HistoricalDocuments.Path
			case "receipt":
				path = receipt.Path
			case "no-authority":
				dir := filepath.Join(root, "data/translation-unit-reconciliations/zh-CN")
				if err := os.Rename(dir, dir+"-absent"); err != nil {
					t.Fatal(err)
				}
				defer os.Rename(dir+"-absent", dir)
				if _, _, err := acceptedResponseCatalog(root, current, "zh-CN", record); err == nil {
					t.Fatal("same source without successor authority accepted")
				}
				return
			}
			if path != frozenPath {
				before, err = readSnapshotReferencedFile(root, path)
				if err != nil {
					t.Fatal(err)
				}
			}
			defer writeSnapshotSource(t, root, path, before)
			modified := append(bytes.Clone(before), '\n')
			if name == "arbitrary-unit" || name == "package-authority" || name == "scope-identity" {
				modified = append(mustJSON(changed), '\n')
			}
			writeSnapshotSource(t, root, path, modified)
			if name == "snapshot-CAS" {
				if lineage.check(root, "zh-CN") == nil {
					t.Fatal("current selection lost frozen Snapshot CAS")
				}
				return
			}
			if _, _, err := acceptedResponseCatalog(root, current, "zh-CN", record); err == nil {
				t.Fatal("tampered package/proof accepted")
			}
			if name == "frozen-reference" || name == "receipt" || name == "source-sha" {
				if lineage.check(root, "zh-CN") == nil {
					t.Fatal("current proof mutation escaped lineage commit check")
				}
				for _, check := range decoderChecks {
					if check() == nil {
						t.Fatal("current proof mutation escaped decoder commit check")
					}
				}
			}
		})
	}
}
