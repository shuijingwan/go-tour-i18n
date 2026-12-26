package sitecontent

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

type legacyOrdinaryBridgePage struct {
	PageAdapter
	// Model the producer before it offered the current editor. The source,
	// validation and inherited bridge methods are the original Page methods.
	CurrentRevisionProjection struct{}
}

// Run after the synthetic approved predecessor and its ordinary bridge have
// actually imported/processed. The next ordinary QC revision carries that
// bridge only as frozen history; it does not invent a legacy selector.
func checkHistoricalAuthorizationBridgeLegacy(t *testing.T, root string, c *i18n.Catalog, bridge i18n.SameUnitBridgeOptions, reviewed []string, p i18n.ApprovedIntervalTransport) {
	t.Helper()
	if p.LegacyReference == nil {
		t.Fatal("fixture lacks explicit recorded legacy request")
	}
	const finding = "Refine ordinary wording."
	const previous = "ordinary-legacy-finding"
	if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: bridge.Locale, SnapshotID: previous}); err != nil {
		t.Fatal(err)
	}
	for _, id := range reviewed {
		rating, text := "A", ""
		if id == p.Record.UnitID {
			rating, text = "B", finding
		}
		if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: bridge.Locale, SnapshotID: previous, PreviousSnapshotID: bridge.PreviousSnapshotID, UnitIDs: []string{id}, ReviewerSession: "independent-history-provenance-reviewer", Rating: rating, Finding: text}); err != nil {
			t.Fatal(err)
		}
	}
	legacy := mapBridgeCatalog(c, func(a i18n.TranslationUnitAdapter) i18n.TranslationUnitAdapter {
		return legacyOrdinaryBridgePage{PageAdapter: a.(PageAdapter)}
	})
	legacy.ReplacementResolver = func(root string, input *i18n.Catalog, ref i18n.GlossaryArchiveReference) (*i18n.TranslationUnitReplacementResolution, error) {
		return c.ReplacementResolver(root, mapBridgeCatalog(input, func(a i18n.TranslationUnitAdapter) i18n.TranslationUnitAdapter {
			if page, ok := a.(legacyOrdinaryBridgePage); ok {
				return page.PageAdapter
			}
			return a
		}), ref)
	}
	next, err := i18n.ExportRetranslationBatch(root, legacy, i18n.RetranslationExportOptions{Locale: bridge.Locale, Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{p.Record.UnitID}, AllowReexport: true, PreviousSnapshotID: previous})
	if err != nil {
		t.Fatal(err)
	}
	bundle, manifest, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: bridge.Locale, BatchID: next.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	files, err := i18n.ReadTransportBundle(bundle, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	name := filepath.Base(manifest.ExpectedOutputs[0].BundlePath)
	surfaceImport(t, root, c, bundle, map[string][]byte{p.Record.UnitID: files["formal/protected-candidates/"+name]})
	if result, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: bridge.Locale, BatchID: next.BatchID}); err != nil || result.ValidationPassed != 1 {
		t.Fatal("ordinary successor", result, err)
	}
	var formal i18n.RetranslationBatchManifest
	if err := json.Unmarshal(mustReadFixture(t, root, "data/retranslation-runs/"+bridge.Locale+"/"+next.BatchID+"/manifest.json"), &formal); err != nil || formal.ProtectionMode != "default" || formal.Units[0].RepresentationBridge != nil || len(files["formal/representation-lineage/"+p.Record.UnitID+".json"]) == 0 {
		t.Fatal("legacy ordinary QC must carry the exact inherited bridge", err)
	}
	const snapshot = "ordinary-legacy-finalized"
	surfaceFinalize(t, root, c, snapshot, previous, []string{p.Record.UnitID})
	assess := func() (*i18n.CurrentTranslationAuthorization, error) {
		return i18n.AssessCurrentTranslation(root, c, bridge.Locale, snapshot)
	}
	a, err := assess()
	if err != nil || !a.Ready() {
		t.Fatal("explicit frozen legacy provenance blocked current eligibility", a, err)
	}
	legacyArchive := "data/generation-archives/" + bridge.Locale + "/" + p.RequestedOptions.OriginalBundleSHA256 + ".zip"
	if _, err := os.Lstat(filepath.Join(root, legacyArchive)); !os.IsNotExist(err) {
		t.Fatal("fixture must start without the original archive", err)
	}
	verified, err := i18n.VerifyLegacyGenerationProvenance(root, c, *p.LegacyReference, p.RequestedOptions)
	if err != nil || verified.ProvenanceSource != "legacy-recorded" || verified.Archive != nil {
		t.Fatal("exact frozen legacy reference did not prove the archived response", err)
	}
	// The original A binds the inherited bridge's frozen legacy reference.
	// The then-absent normal archive may join only a fresh invocation proof.
	boundLegacy := false
	for _, ref := range a.Historical.References {
		if ref.Path == legacyArchive {
			t.Fatal("absent normal archive became mandatory in original A", ref)
		}
		boundLegacy = boundLegacy || ref == *p.LegacyReference
	}
	if !boundLegacy {
		t.Fatal("original A omitted the inherited exact legacy reference")
	}
	wrongRef := *p.LegacyReference
	wrongRef.SHA256 = digest([]byte("wrong legacy SHA"))
	if _, err := i18n.VerifyLegacyGenerationProvenance(root, c, wrongRef, p.RequestedOptions); err == nil {
		t.Fatal("wrong explicit legacy reference SHA accepted")
	}
	wrongOptions := p.RequestedOptions
	wrongOptions.PreviousSnapshotID = snapshot
	if _, err := i18n.VerifyLegacyGenerationProvenance(root, c, *p.LegacyReference, wrongOptions); err == nil {
		t.Fatal("frozen authority accepted mismatched requested options")
	}
	for _, path := range []string{p.LegacyReference.Path, p.RequestedOptions.ImportReceipt.Path, p.HistoricalVerification.Authority.Raw.Path, formal.Units[0].SourcePath, a.Units[2].Snapshot.CandidatePath} {
		t.Run("frozen-tamper-"+filepath.Base(path), func(t *testing.T) {
			before := mustReadFixture(t, root, path)
			defer writeFixture(t, root, path, before)
			writeFixture(t, root, path, append(bytes.Clone(before), ' '))
			if _, err := assess(); err == nil {
				t.Fatal("changed historical dependency accepted", path)
			}
		})
	}
	t.Run("present-corrupt-archive-cannot-fallback", func(t *testing.T) {
		writeFixture(t, root, legacyArchive, []byte("not the original archive"))
		defer os.Remove(filepath.Join(root, legacyArchive))
		if _, err := assess(); err == nil {
			t.Fatal("corrupt present archive downgraded to legacy")
		}
	})
	// The exact original archive returns: covered facts must match and the
	// stronger normal dependency must join the new assessment's immutable refs.
	writeFixture(t, root, legacyArchive, mustReadFixture(t, root, "engineering/legacy-original.zip"))
	defer os.Remove(filepath.Join(root, legacyArchive))
	normal, err := assess()
	if err != nil || !normal.Ready() {
		t.Fatal("matching normal archive did not take priority", err)
	}
	verified, err = i18n.VerifyLegacyGenerationProvenance(root, c, *p.LegacyReference, p.RequestedOptions)
	if err != nil || verified.ProvenanceSource != "normal-archive" || verified.Archive == nil || verified.Archive.Path != legacyArchive || verified.Archive.SHA256 != p.RequestedOptions.OriginalBundleSHA256 {
		t.Fatal("normal archive missing from fresh consumer proof", err)
	}
	if !bytes.Equal(mustEncodeFixture(t, a.Historical), mustEncodeFixture(t, normal.Historical)) {
		t.Fatal("ephemeral archive enrichment changed original A history")
	}
}
