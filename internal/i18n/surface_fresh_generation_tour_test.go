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
	writePromotionStatus(t, root, c, "")
	if plan, err := PromoteRetranslation(root, c, RetranslationPromoteOptions{Locale: locale, SnapshotID: previous, Apply: true}); err != nil || !plan.CanApply {
		t.Fatal("initial fixture promotion", err)
	}
	if _, _, err := EstablishCurrentTranslationAuthorization(root, c, locale, previous, true); err != nil {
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
	// Change only a source file that participates in the machine fingerprint,
	// after the exact invocation has already passed Process. Re-establish
	// the predecessor's existing current authorization in this fixture.
	// No new Generation or replacement of the imported archive is allowed.
	before, err := PrepareQualityCheckCandidateSnapshot(root, c, QualityCheckSnapshotOptions{Locale: locale, SnapshotID: successor})
	if err != nil {
		t.Fatal(err)
	}
	driftPath := "internal/i18n/validate.go"
	drift := mustReadAuthorizationFixture(t, root, driftPath)
	// The fingerprint ignores ordinary comments and the historical reader.
	// Change a real Go token in the declared validator inputs.
	writeSnapshotSource(t, root, driftPath, append(bytes.Clone(drift), []byte("\nconst fixtureValidatorEpoch = 2\n")...))
	if _, _, err := EstablishCurrentTranslationAuthorization(root, c, locale, previous, true); err != nil {
		t.Fatal("refresh existing predecessor authority", err)
	}
	m, err := readRetranslationProcessManifest(filepath.Join(root, rev.BatchPath), locale, rev.BatchID)
	if err != nil {
		t.Fatal(err)
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := prepareFreshSurfaceOutputContext(root, c, g, m, false); err == nil || !strings.Contains(err.Error(), "formal/current-source-authority/") {
		t.Fatal("strict Process reader no longer rejects old invocation authority", err)
	}
	after, err := PrepareQualityCheckCandidateSnapshot(root, c, QualityCheckSnapshotOptions{Locale: locale, SnapshotID: successor})
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("processed identity changed after implementation-only drift", err)
	}
	latest, err := selectLatestRetranslationUnits(root, c, locale)
	if err != nil {
		t.Fatal(err)
	}
	u, err := c.Unit(ids[0])
	if err != nil {
		t.Fatal(err)
	}
	choice := latest.selectedByID[u.ID]
	v, err := validateSelectedRetranslationCandidate(root, c, locale, g, u, choice)
	if err != nil {
		t.Fatal("ordinary processed candidate reader", err)
	}
	if _, err = verifyImportedFreshSurfaceInvocation(root, c, locale, choice, v, m); err != nil {
		t.Fatal("processed revision provenance reader", err)
	}
	t.Log("IMPLEMENTATION_ONLY_DRIFT=PASS; STRICT_PROCESS_REJECTS=PASS; CURRENT_CANDIDATE_READ=PASS")
	archivePath := importedGenerationArchive(locale, sum(bundle))
	// Every independent semantic and imported-evidence dependency must
	// still be checked, even though today's implementation SHA can differ.
	for _, path := range []string{u.SourcePath, rev.BatchPath + "/" + choice.manifest.InputPath, glossaryReviewGlossaryPath(locale), evidence, reopenPath, archivePath, rev.BatchPath + "/" + v.validation.RawResponsePath, rev.BatchPath + "/" + choice.result.CandidatePath, rev.BatchPath + "/" + choice.result.ValidationPath, rev.BatchPath + "/generation-imports/initial-manifest.json"} {
		t.Run(path, func(t *testing.T) {
			b := mustReadAuthorizationFixture(t, root, path)
			writeSnapshotSource(t, root, path, append(bytes.Clone(b), 'x'))
			if _, err := PrepareQualityCheckCandidateSnapshot(root, c, QualityCheckSnapshotOptions{Locale: locale, SnapshotID: successor}); err == nil {
				t.Fatal("tampered input admitted", path)
			}
			writeSnapshotSource(t, root, path, b)
		})
	}
	// Independently exercise the active validator behind an already prepared
	// semantic projection. The current policy change must not be masked by
	// the earlier predecessor-currentness check.
	projected, guard, err := prepareFreshSurfaceOutputContext(root, c, g, m, true)
	if err != nil || guard == nil {
		t.Fatal(err)
	}
	policyPath := "locales/" + locale + "/locale.json"
	policy := mustReadAuthorizationFixture(t, root, policyPath)
	var metadata Locale
	if err := json.Unmarshal(policy, &metadata); err != nil {
		t.Fatal(err)
	}
	metadata.LanguageAudit.Policy.SentenceEnd = map[string]string{"。": "."}
	writeSnapshotSource(t, root, policyPath, mustJSON(metadata))
	if _, err := validateSelectedRetranslationCandidateWithOutput(root, c, locale, g, u, choice, snapshotPreparedOutput([]map[string]protectedTranslation{projected}, u.ID)); err == nil || !strings.Contains(err.Error(), "canonical validation") {
		t.Fatal("active candidate validator failure not rejected", err)
	}
	if err := guard(); err == nil {
		t.Fatal("active authority drift accepted by guard")
	}
	writeSnapshotSource(t, root, policyPath, policy)
	if err := guard(); err != nil {
		t.Fatal("restored guard", err)
	}
	t.Log("ACTIVE_VALIDATOR_REJECTS=PASS; COMMIT_AUTHORITY_GUARD=PASS")

	futureSnapshot(t, root, c, successor)
	p, err := BuildQualityCheckPreflight(root, c, QualityCheckPreflightOptions{Locale: locale, SnapshotID: successor, PreviousSnapshotID: previous})
	if err != nil || p.CarryForwardCount != 1 || p.QualityCheckRequiredCount != 1 || len(p.Pending) != 1 || p.Pending[0].UnitID != ids[0] {
		t.Fatal("native fresh exact re-QC", p, err)
	}
	recordQualityCheckRatings(t, root, c, successor, previous, "A", ids[:1])
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: successor, PreviousSnapshotID: previous}); err != nil {
		t.Fatal("successor A-only", err)
	}
	plan, err := PromoteRetranslation(root, c, RetranslationPromoteOptions{Locale: locale, SnapshotID: successor, Apply: true})
	if err != nil || !plan.CanApply || plan.ChangedCount != 1 || plan.UnchangedCount != 1 {
		t.Fatal("successor fixture promotion", err)
	}
	// The old current canonical gate must still reject a new operation.
	if _, err := CheckQualityCheckSurfaceReopen(root, c, locale, reopen.ReopenID); err == nil || !strings.Contains(err.Error(), "current canonical differs from accepted A") {
		t.Fatal("stale predecessor current gate no longer rejects", err)
	}
	if p, err := BuildTranslationUnitProgress(root, c, locale); err != nil || p.Passed != len(ids) {
		t.Fatal("finalized successor replayed its predecessor", err)
	}
	d, err := DiagnoseQualityCheckAuthorization(root, c, locale, successor)
	if err != nil || !d.CanonicalAuthorized || d.ReviewerACount != 2 || d.SuccessorKind != "native-promotion-receipt" {
		t.Fatal("post-promotion native receipt authorization", d, err)
	}
	// The historical reader must not turn missing or changed authority into A.
	for _, path := range []string{evidence, reopenPath, archivePath, rev.BatchPath + "/" + v.validation.RawResponsePath} {
		b := mustReadAuthorizationFixture(t, root, path)
		writeSnapshotSource(t, root, path, append(bytes.Clone(b), 'x'))
		if _, err := DiagnoseQualityCheckAuthorization(root, c, locale, successor); err == nil {
			t.Fatal("post-promotion historical tamper accepted", path)
		}
		if p, err := BuildTranslationUnitProgress(root, c, locale); err == nil && p.Units[0].Status == "passed" {
			t.Fatal("progress accepted changed Surface evidence", path)
		}
		writeSnapshotSource(t, root, path, b)
	}
	for path, b := range frozen {
		if !bytes.Equal(b, mustReadAuthorizationFixture(t, root, path)) {
			t.Fatal("historical artifact modified", path)
		}
	}
	a, _, err := EstablishCurrentTranslationAuthorization(root, c, locale, successor, true)
	if err != nil {
		t.Fatal(err)
	}
	writeSnapshotSource(t, root, a.Canonical[0].Path, []byte("unauthorized installation"))
	for _, plan := range []bool{false, true} {
		if p, err := BuildTranslationUnitProgress(root, c, locale, plan); err == nil && p.Passed == len(ids) {
			t.Fatal("progress accepted changed successor installation")
		}
	}
}
