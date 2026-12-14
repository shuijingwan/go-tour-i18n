package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSurfaceFreshNativeTourLifecycle(t *testing.T) {
	const locale, previous, successor = "zh-CN", "native-surface-base", "native-surface-successor"
	root, _, _ := futureContentFixtureSize(t, 1)
	c := retranslationTestCatalog(2)
	copyTestLanguageAuditMachineAuthority(t, root)
	copyBundleAuthority(t, root, currentValidationReopenDependencies)
	copyBundleAuthority(t, root, append(append([]string{}, commentGateAuthorityPaths...), "internal/i18n/validate.go", "internal/i18n/go_example_validate.go", "internal/i18n/go_example_protect.go", "internal/i18n/translate_protect.go", "internal/i18n/preformatted.go", "internal/i18n/surface_fresh_generation.go"))
	materializeSnapshotSources(t, root, c)
	ids := []string{c.Pages[0].ID, c.Pages[1].ID}
	e, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: locale, Generator: RetranslationGeneratorChatGPT, UnitIDs: ids})
	if err != nil {
		t.Fatal(err)
	}
	bundle, gm, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: locale, BatchID: e.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	_, files, err := readGenerationBundle(bundle)
	if err != nil {
		t.Fatal(err)
	}
	outputs := map[string][]byte{}
	for _, out := range gm.ExpectedOutputs {
		outputs[out.UnitID] = []byte(strings.NewReplacer("* Page", "* 页面", "Use ", "在此页面使用 ", " on this page.", "。").Replace(string(files["formal/inputs/"+filepath.Base(out.BundlePath)])))
	}
	futureImport(t, root, c, bundle, outputs)
	if r, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: locale, BatchID: e.BatchID}); err != nil || r.ValidationPassed != 2 {
		t.Fatal(r, err)
	}
	futureSnapshot(t, root, c, previous)
	recordQualityCheckRatings(t, root, c, previous, "", "A", ids)
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: previous}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := EstablishCurrentTranslationAuthorization(root, c, locale, previous); err != nil {
		t.Fatal(err)
	}
	evidence := "data/locale-surface-reviews/zh-CN/native-surface-failed.md"
	finding := "Correct the page title."
	writeSnapshotSource(t, root, evidence, []byte("decision = failed\nTranslationUnit "+ids[0]+": "+finding+"\n"))
	reopen, reopenPath, err := RecordQualityCheckSurfaceReopen(root, c, QualityCheckSurfaceReopenOptions{Locale: locale, ReopenID: "native-surface-reopen", PreviousSnapshotID: previous, SurfaceReviewID: "native-surface-failed", Finding: finding, UnitIDs: ids[:1]})
	if err != nil || reopen.IntegratedAuthority != nil {
		t.Fatal(reopen, err)
	}
	rev, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: locale, Generator: RetranslationGeneratorChatGPT, UnitIDs: ids[:1], AllowReexport: true, PreviousSnapshotID: previous, SurfaceReopenID: reopen.ReopenID})
	if err != nil {
		t.Fatal(err)
	}
	o := GenerationBundleOptions{Locale: locale, BatchID: rev.BatchID}
	if _, _, err := ExportTranslationUnitGenerationBundle(root, c, o); err == nil {
		t.Fatal("missing ordinary capability accepted")
	}
	o.FreshSurfaceGeneration = true
	manifestPath := rev.BatchPath + "/manifest.json"
	frozen := map[string][]byte{}
	for _, path := range []string{manifestPath, reopenPath, evidence, "data/quality-check-snapshots/zh-CN/" + previous + "/manifest.json", "data/quality-check-snapshots/zh-CN/" + previous + "/finalization.json", "data/quality-check-snapshots/zh-CN/" + previous + "/quality-check-results.json"} {
		frozen[path] = mustReadAuthorizationFixture(t, root, path)
	}
	bundle, gm, err = ExportTranslationUnitGenerationBundle(root, c, o)
	if err != nil || gm.TaskKind != surfaceFreshGenerationTask || len(gm.ExpectedOutputs) != 1 || gm.ExpectedOutputs[0].UnitID != ids[0] {
		t.Fatal("native fresh export", gm.TaskKind, err)
	}
	_, files, err = readGenerationBundle(bundle)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{reopenPath, evidence, "data/quality-check-snapshots/zh-CN/" + previous + "/finalization.json"} {
		if !bytes.Equal(files["formal/surface-authority/"+path], frozen[path]) {
			t.Fatal("missing sealed authority", path)
		}
	}
	for path := range files {
		if strings.HasPrefix(path, "formal/candidates/") || strings.HasPrefix(path, "formal/protected-candidates/") || strings.HasPrefix(path, "formal/surface-transport/") || strings.HasPrefix(path, "formal/historical-protected-candidates/") {
			t.Fatal("unexpected historical editor", path)
		}
	}
	if _, err := VerifyCurrentTranslationUnitGenerationBundle(root, c, bundle); err != nil {
		t.Fatal("native current-check", err)
	}
	for _, path := range []string{evidence, reopenPath, manifestPath} {
		writeSnapshotSource(t, root, path, append(bytes.Clone(frozen[path]), 'x'))
		if _, err := VerifyCurrentTranslationUnitGenerationBundle(root, c, bundle); err == nil {
			t.Fatal("tampering accepted", path)
		}
		writeSnapshotSource(t, root, path, frozen[path])
	}
	out := gm.ExpectedOutputs[0]
	raw := []byte(strings.Replace(string(outputs[ids[0]]), "* 页面", "* 教程页面", 1))
	staging := t.TempDir()
	if err := os.WriteFile(filepath.Join(staging, filepath.Base(out.BundlePath)), raw, 0600); err != nil {
		t.Fatal(err)
	}
	packed, result, err := PackGenerationResultBundle(root, c, bundle, "chatgpt", FormalChatGPTGenerationModel, staging)
	if err != nil || result.TaskKind != surfaceFreshGenerationTask {
		t.Fatal("native result-pack", err)
	}
	if _, err := ImportGenerationResultBundle(root, c, bundle, packed); err != nil {
		t.Fatal("native import", err)
	}
	if r, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: locale, BatchID: rev.BatchID}); err != nil || r.ValidationPassed != 1 {
		t.Fatal("native process", r, err)
	}
	futureSnapshot(t, root, c, successor)
	p, err := BuildQualityCheckPreflight(root, c, QualityCheckPreflightOptions{Locale: locale, SnapshotID: successor, PreviousSnapshotID: previous})
	if err != nil || p.CarryForwardCount != 1 || p.QualityCheckRequiredCount != 1 || len(p.Pending) != 1 || p.Pending[0].UnitID != ids[0] {
		t.Fatal("native fresh exact re-QC", p, err)
	}
	for path, b := range frozen {
		if !bytes.Equal(b, mustReadAuthorizationFixture(t, root, path)) {
			t.Fatal("historical artifact modified", path)
		}
	}
}
