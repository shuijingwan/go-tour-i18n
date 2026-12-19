package sitecontent

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func testBridgeSuccessorContinuity(t *testing.T, parent string, c *i18n.Catalog, snapshot, id string) {
	start := time.Now()
	defer func() { t.Logf("successor continuity wall: %s", time.Since(start)) }()
	root := cloneBridgeSuccessorFixture(t, parent)
	view := *c
	c = &view
	AttachPageReplacementInvocation(root, c)
	const finding = "Second independent QC finding for the revised ordinary prose."
	if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{ReviewerSession: "independent-bridge-fixture-reviewer", Locale: "zh-CN", SnapshotID: snapshot, PreviousSnapshotID: "comment-successor", UnitIDs: []string{id}, Rating: "C", Finding: finding}); err != nil {
		t.Fatal(err)
	}
	exp, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}, AllowReexport: true, PreviousSnapshotID: snapshot, UnitKind: i18n.UnitKindPage})
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, exp.BatchPath, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m i18n.RetranslationBatchManifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if m.Units[0].RepresentationBridge != nil || m.Units[0].PreviousRating != "C" || m.Units[0].PreviousFinding != finding {
		t.Fatal("old bridge finding replaced current QC authority")
	}
	bundle, bm, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: exp.BatchID})
	if err != nil {
		t.Fatal("successor ordinary Bundle must inherit historical response decoder, without new bridge", err)
	}
	if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, bundle); err != nil {
		t.Fatal(err)
	}
	files, err := i18n.ReadTransportBundle(bundle, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	name := filepath.Base(bm.ExpectedOutputs[0].BundlePath)
	if !bytes.Contains(files["formal/protected-candidates/"+name], []byte("Locally revised ordinary prose")) {
		t.Fatal("predecessor candidate/template lost")
	}
	// A private opaque-comment scaffold is essential to this regression: the
	// ordinary current source decoder must NOT explain the historical raw.
	u, err := c.Unit(id)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := u.Adapter.Restore(string(files["formal/protected-candidates/"+name])); err == nil && bytes.Equal(append(bytes.TrimRight(got, "\n"), '\n'), files["formal/candidates/"+name]) {
		t.Fatal("fixture did not reproduce private decoder difference")
	}
	if m.ProtectionMode != "source-owned-current-revision/v1" || files["formal/representation-lineage/"+id+".json"] != nil || files["formal/current-revision-transport/"+id+".json"] == nil {
		t.Fatal("ordinary successor did not seal its own editor")
	}
	var predecessor i18n.QualityCheckSnapshotManifest
	if err := json.Unmarshal(mustReadFixture(t, root, "data/quality-check-snapshots/zh-CN/"+snapshot+"/manifest.json"), &predecessor); err != nil {
		t.Fatal(err)
	}
	var oldBatch i18n.RetranslationBatchManifest
	if err := json.Unmarshal(mustReadFixture(t, root, "data/retranslation-runs/zh-CN/"+predecessor.Units[0].SelectedBatchID+"/manifest.json"), &oldBatch); err != nil {
		t.Fatal(err)
	}
	bridge := oldBatch.Units[0].RepresentationBridge
	if bridge == nil {
		t.Fatal("fixture lacks the original selected bridge")
	}
	var refs []i18n.GlossaryArchiveReference
	if err := json.Unmarshal(files["formal/current-revision-references.json"], &refs); err != nil {
		t.Fatal(err)
	}
	// The transition still verifies the original bridge, even though the new
	// editor owns its direct references instead of publishing old lineage.
	refs = append(refs, *bridge)
	seen := map[string]bool{}
	for _, ref := range refs {
		category := ""
		switch {
		case ref.Path == bridge.Path:
			category = "bridge"
		case bytes.Contains([]byte(ref.Path), []byte("/validation/")):
			category = "validation"
		case bytes.Contains([]byte(ref.Path), []byte("/candidates/")):
			category = "candidate"
		case strings.Contains(ref.Path, "/raw-responses/") || strings.Contains(ref.Path, "/retries/") && strings.HasSuffix(ref.Path, ".article"):
			category = "raw"
		case bytes.Contains([]byte(ref.Path), []byte("/generation-imports/")):
			category = "provenance"
		case bytes.Contains([]byte(ref.Path), []byte("generation-archives/")):
			category = "archive"
		case bytes.Contains([]byte(ref.Path), []byte("quality-check-snapshots/")):
			category = "snapshot"
		}
		if category == "" || seen[category] {
			continue
		}
		seen[category] = true
		t.Run("tamper-"+category, func(t *testing.T) {
			path := filepath.Join(root, ref.Path)
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, append(bytes.Clone(before), ' '), 0600); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := os.WriteFile(path, before, 0600); err != nil {
					t.Fatal(err)
				}
			}()
			if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, bundle); err == nil {
				t.Fatal("historical tamper accepted")
			}
		})
	}
	t.Run("wrong-predecessor-bridge-ref", func(t *testing.T) {
		found := false
		for _, ref := range refs {
			if !strings.HasSuffix(ref.Path, "/manifest.json") || !strings.Contains(ref.Path, "retranslation-runs/") {
				continue
			}
			path := filepath.Join(root, ref.Path)
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var manifest i18n.RetranslationBatchManifest
			if json.Unmarshal(before, &manifest) != nil {
				continue
			}
			for i := range manifest.Units {
				if manifest.Units[i].UnitID == id && manifest.Units[i].RepresentationBridge != nil {
					manifest.Units[i].RepresentationBridge.SHA256 = strings.Repeat("0", 64)
					found = true
				}
			}
			if !found {
				continue
			}
			bad, _ := json.MarshalIndent(manifest, "", "  ")
			writeFixture(t, root, ref.Path, append(bad, '\n'))
			defer writeFixture(t, root, ref.Path, before)
			if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, bundle); err == nil {
				t.Fatal("wrong historical bridge reference accepted")
			}
			break
		}
		if !found {
			t.Fatal("no selected bridge-backed manifest fixture")
		}
	})
	t.Run("concurrent-historical-dependency", func(t *testing.T) {
		before, err := os.ReadFile(filepath.Join(root, bridge.Path))
		if err != nil {
			t.Fatal(err)
		}
		defer writeFixture(t, root, bridge.Path, before)
		view := *c
		view.Adapted = append([]i18n.AdaptedTranslationUnit(nil), c.Adapted...)
		view.TranslationPackages = append([]i18n.TranslationPackageDescriptor(nil), c.TranslationPackages...)
		view.TranslationPackages[0].Units = append([]i18n.AdaptedTranslationUnit(nil), c.TranslationPackages[0].Units...)
		adapter := mutatingCurrentBridgeProjection{transportEpochPage: c.Adapted[0].Adapter.(transportEpochPage), mutate: func() {
			writeFixture(t, root, bridge.Path, append(bytes.Clone(before), ' '))
		}}
		view.Adapted[0].Adapter = adapter
		view.TranslationPackages[0].Units[0].Adapter = adapter
		if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, &view, bundle); err == nil {
			t.Fatal("concurrent bridge mutation accepted")
		}
	})
	if len(seen) != 7 {
		t.Fatal("missing tamper controls", seen)
	}
	// A successor retry inherits the same decoder and current QC finding; it
	// must not fall back to either the source protector or the old bridge QC.
	surfaceImport(t, root, c, bundle, map[string][]byte{id: []byte("broken successor response\n")})
	failed, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: exp.BatchID})
	if err != nil || failed.RestoreFailed != 1 {
		t.Fatal("successor failure fixture", failed, err)
	}
	retry, rm, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: exp.BatchID, UnitID: id})
	if err != nil || rm.Attempt != 2 {
		t.Fatal("successor retry Bundle", err)
	}
	retryFiles, err := i18n.ReadTransportBundle(retry, 8192, 64<<20)
	if err != nil || !bytes.Equal(retryFiles["formal/current-revision-transport/"+id+".json"], files["formal/current-revision-transport/"+id+".json"]) || !bytes.Equal(retryFiles["formal/protected-candidates/"+name], files["formal/protected-candidates/"+name]) {
		t.Fatal("retry lineage changed", err)
	}
	staging := t.TempDir()
	revised := bytes.Replace(files["formal/protected-candidates/"+name], []byte("Locally revised ordinary prose"), []byte("Second locally revised prose"), 1)
	writeFixture(t, staging, name, revised)
	if _, err := i18n.ImportGenerationOutputDirectory(root, c, retry, "chatgpt", i18n.FormalChatGPTGenerationModel, staging); err != nil {
		t.Fatal("successor import", err)
	}
	result, err := i18n.ProcessRetranslationRetry(root, c, i18n.RetranslationRetryOptions{Locale: "zh-CN", BatchID: exp.BatchID, UnitID: id})
	if err != nil || result.ValidationPassed != 1 {
		t.Fatal("successor process", result, err)
	}
	candidate, err := os.ReadFile(filepath.Join(root, exp.BatchPath, result.Units[0].CandidatePath))
	if err != nil || !bytes.Contains(candidate, []byte("Second locally revised prose")) || !bytes.Contains(candidate, []byte("模块路径。")) {
		t.Fatal("successor restored bytes", err)
	}
	const next = "ordinary-second-successor"
	if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: next}); err != nil {
		t.Fatal("successor Snapshot", err)
	}
	if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{ReviewerSession: "independent-bridge-fixture-reviewer", Locale: "zh-CN", SnapshotID: next, PreviousSnapshotID: snapshot, UnitIDs: []string{id}, Rating: "B", Finding: "Third independently bound QC finding."}); err != nil {
		t.Fatal(err)
	}
	third, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}, AllowReexport: true, PreviousSnapshotID: next, UnitKind: i18n.UnitKindPage})
	if err != nil {
		t.Fatal(err)
	}
	thirdBundle, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: third.BatchID})
	if err != nil {
		t.Fatal("transitive successor continuity", err)
	}
	thirdFiles, err := i18n.ReadTransportBundle(thirdBundle, 8192, 64<<20)
	if err != nil || thirdFiles["formal/representation-lineage/"+id+".json"] != nil || bytes.Contains(thirdFiles["formal/current-revision-references.json"], []byte(bridge.Path)) {
		t.Fatal("passed current editor inherited the old bridge graph", err)
	}
	t.Run("sealed-retry-mapping-drift", func(t *testing.T) {
		// Reseal the test archive and import receipt so the rejection comes
		// from the historical mapping comparison, not a broken ZIP hash.
		member := "formal/current-revision-transport/" + id + ".json"
		tampered := rm
		tampered.Files = append([]i18n.TransportBundleFile(nil), rm.Files...)
		var entries []i18n.TransportBundleEntry
		var key strings.Builder
		for i, f := range tampered.Files {
			b := retryFiles[f.BundlePath]
			if f.BundlePath == member {
				b = append(bytes.Clone(b), '\n')
				f = i18n.NewTransportBundleFile(f.BundlePath, f.RepositoryPath, b)
				tampered.Files[i] = f
			}
			entries = append(entries, i18n.TransportBundleEntry{Path: f.BundlePath, Data: b})
			key.WriteString(f.BundlePath + "\x00" + f.SHA256 + "\x00")
		}
		tampered.InputIdentitySHA256 = digest([]byte(key.String()))
		manifest, err := json.Marshal(tampered)
		if err != nil {
			t.Fatal(err)
		}
		archive, err := i18n.WriteDeterministicTransportBundle(manifest, entries)
		if err != nil {
			t.Fatal(err)
		}
		receiptPath := exp.BatchPath + "/generation-imports/" + strings.TrimSuffix(name, filepath.Ext(name)) + "-attempt-002-manifest.json"
		before := mustReadFixture(t, root, receiptPath)
		defer writeFixture(t, root, receiptPath, before)
		var receipt i18n.GenerationResultBundleManifest
		if err := json.Unmarshal(before, &receipt); err != nil {
			t.Fatal(err)
		}
		receipt.GenerationBundleSHA256, receipt.InputIdentitySHA256 = digest(archive), tampered.InputIdentitySHA256
		receipt.GenerationManifest = i18n.NewTransportBundleFile("generation-manifest.json", "", manifest)
		writeFixture(t, root, "data/generation-archives/zh-CN/"+receipt.GenerationBundleSHA256+".zip", archive)
		defer os.Remove(filepath.Join(root, "data/generation-archives/zh-CN", receipt.GenerationBundleSHA256+".zip"))
		writeFixture(t, root, receiptPath, mustEncodeFixture(t, receipt))
		if _, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: third.BatchID}); err == nil || !strings.Contains(err.Error(), "revision predecessor/finding input changed") {
			t.Fatalf("ordinary QC retry did not reject the changed sealed mapping: %v", err)
		}
	})

	// Historical A of an ordinary successor must retain its bridge dependencies
	// without replaying current command documentation as language authority.
	historyRoot := cloneBridgeSuccessorFixture(t, root)
	if err := os.RemoveAll(filepath.Join(historyRoot, third.BatchPath)); err != nil {
		t.Fatal(err)
	}
	historyCatalog := *c
	AttachPageReplacementInvocation(historyRoot, &historyCatalog)
	i18nSnapshot := i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "ordinary-history"}
	if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(historyRoot, &historyCatalog, i18nSnapshot); err != nil {
		t.Fatal("ordinary history Snapshot", err)
	}
	if _, err := i18n.RecordQualityCheckResults(historyRoot, &historyCatalog, i18n.QualityCheckRecordOptions{ReviewerSession: "independent-bridge-fixture-reviewer", Locale: "zh-CN", SnapshotID: i18nSnapshot.SnapshotID, PreviousSnapshotID: next, UnitIDs: []string{id}, Rating: "A"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := i18n.FinalizeQualityCheck(historyRoot, &historyCatalog, i18n.QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: i18nSnapshot.SnapshotID}); err != nil {
		t.Fatal("ordinary historical A", err)
	}
	before, err := i18n.VerifyHistoricalQualityCheckFinalization(historyRoot, "zh-CN", i18nSnapshot.SnapshotID, &historyCatalog)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("surface-historical-representation", func(t *testing.T) {
		testSurfaceHistoricalProtectedPredecessor(t, historyRoot, &historyCatalog, &before.Finalization, id, true)
	})
	doc := "docs/TRANSLATION_TASK_SPEC.md"
	original, err := os.ReadFile(filepath.Join(historyRoot, doc))
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, historyRoot, doc, append(original, []byte("\nUnrelated future command documentation.\n")...))
	after, err := i18n.VerifyHistoricalQualityCheckFinalization(historyRoot, "zh-CN", i18nSnapshot.SnapshotID, &historyCatalog)
	if err != nil {
		t.Fatal("historical ordinary successor replayed current policy", err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatal("historical successor A changed")
	}

}

type mutatingCurrentBridgeProjection struct {
	transportEpochPage
	mutate func()
}

func (a mutatingCurrentBridgeProjection) CurrentRevisionProjection(origin i18n.TranslationUnitAdapter, raw, candidate []byte) (i18n.SurfaceTransportProjection, i18n.TranslationUnitAdapter, error) {
	p, adapter, err := a.transportEpochPage.CurrentRevisionProjection(origin, raw, candidate)
	if err == nil {
		a.mutate()
	}
	return p, adapter, err
}

func cloneBridgeSuccessorFixture(t *testing.T, parent string) string {
	t.Helper()
	root := t.TempDir()
	if err := filepath.WalkDir(parent, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(parent, path)
		dst := filepath.Join(root, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0755)
		}
		if d.Type()&os.ModeSymlink != 0 {
			t.Fatal("fixture symlink")
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0600)
	}); err != nil {
		t.Fatal(err)
	}

	return root
}
