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

func TestSnapshotAcceptedNativeOperationDependency(t *testing.T) {
	const locale, initial, accepted, successor = "zh-CN", "qc-001", "qc-002", "qc-003"
	root, _, _ := futureContentFixtureSize(t, 1)
	c := retranslationTestCatalog(2)
	copyBundleAuthority(t, root, currentValidationReopenDependencies)
	copyBundleAuthority(t, root, append(append([]string{}, commentGateAuthorityPaths...), "internal/i18n/validate.go", "internal/i18n/go_example_validate.go", "internal/i18n/go_example_protect.go", "internal/i18n/translate_protect.go", "internal/i18n/preformatted.go", "internal/i18n/surface_fresh_generation.go"))
	materializeSnapshotSources(t, root, c)
	ids := []string{c.Pages[0].ID, c.Pages[1].ID}
	addProcessedPromotionBatch(t, root, c, "codex-zh-CN-001", ids)
	futureSnapshot(t, root, c, initial)
	recordQualityCheckRatings(t, root, c, initial, "", "B", ids[:1])
	recordQualityCheckRatings(t, root, c, initial, "", "A", ids[1:])

	install := func(rev *RetranslationExportResult, fresh bool, title string) string {
		t.Helper()
		bundle, gm, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: locale, BatchID: rev.BatchID, FreshSurfaceGeneration: fresh})
		if err != nil {
			t.Fatal(err)
		}
		_, files, err := readGenerationBundle(bundle)
		if err != nil {
			t.Fatal(err)
		}
		outputs := map[string][]byte{}
		for _, out := range gm.ExpectedOutputs {
			outputs[out.UnitID] = []byte(strings.NewReplacer("* Page", title, "Use ", "在此页面使用 ", " on this page.", "。").Replace(string(files["formal/inputs/"+filepath.Base(out.BundlePath)])))
		}
		futureImport(t, root, c, bundle, outputs)
		if r, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: locale, BatchID: rev.BatchID}); err != nil || r.ValidationPassed != 1 {
			t.Fatal(r, err)
		}
		return importedGenerationArchive(locale, sum(bundle))
	}
	rev, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: locale, Generator: RetranslationGeneratorChatGPT, UnitIDs: ids[:1], AllowReexport: true, PreviousSnapshotID: initial})
	if err != nil {
		t.Fatal(err)
	}
	archive := install(rev, false, "* 修订页面")
	archiveBytes := mustReadAuthorizationFixture(t, root, archive)
	remove := func(path string) {
		t.Helper()
		if err := os.Remove(filepath.Join(root, path)); err != nil {
			t.Fatal(err)
		}
	}
	preflight := func(id string) (*QualityCheckSnapshotManifest, error) {
		return PrepareQualityCheckCandidateSnapshot(root, c, QualityCheckSnapshotOptions{Locale: locale, SnapshotID: id})
	}
	reject := func(id string) {
		t.Helper()
		if _, err := preflight(id); err == nil {
			t.Fatal("invalid historical/current evidence admitted")
		}
	}
	remove(archive)
	reject(accepted) // A passed machine result alone cannot replace the ZIP.
	if p, err := BuildTranslationUnitProgress(root, c, locale); err != nil || p.Stale != 1 || p.Units[0].Status != "stale" {
		t.Fatal("unfinished revision lost its transport requirement", err)
	}
	writeSnapshotSource(t, root, archive, archiveBytes)
	base := futureSnapshot(t, root, c, accepted)
	recordQualityCheckRatings(t, root, c, accepted, initial, "A", ids[:1])
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: accepted}); err != nil {
		t.Fatal(err)
	}

	if _, _, err := EstablishCurrentTranslationAuthorization(root, c, locale, accepted); err != nil {
		t.Fatal(err)
	}
	// Use an actual authorized fresh successor for the other Unit.
	evidence := "data/locale-surface-reviews/zh-CN/native-mixed-failed.md"
	finding := "Correct the page title."
	writeSnapshotSource(t, root, evidence, []byte("decision = failed\nTranslationUnit "+ids[1]+": "+finding+"\n"))
	reopen, _, err := RecordQualityCheckSurfaceReopen(root, c, QualityCheckSurfaceReopenOptions{Locale: locale, ReopenID: "native-mixed-reopen", PreviousSnapshotID: accepted, SurfaceReviewID: "native-mixed-failed", Finding: finding, UnitIDs: ids[1:]})
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: locale, Generator: RetranslationGeneratorChatGPT, UnitIDs: ids[1:], AllowReexport: true, PreviousSnapshotID: accepted, SurfaceReopenID: reopen.ReopenID})
	if err != nil {
		t.Fatal(err)
	}
	newArchive := install(fresh, true, "* 更新页面")
	newArchiveBytes := mustReadAuthorizationFixture(t, root, newArchive)
	// The operation owns the same proof regardless of the old ZIP's state.
	// A valid ZIP, no ZIP, invalid bytes and a symlink loop must yield the
	// identical Snapshot. New work still requires its own valid archive.
	s, err := preflight(successor)
	if err != nil {
		t.Fatal(err)
	}
	if s.UnitCount != 2 || !qualityCheckSnapshotIdentityMatches(base.Units[0], s.Units[0]) || qualityCheckSnapshotIdentityMatches(base.Units[1], s.Units[1]) {
		t.Fatal("not the exact mixed selection", s)
	}
	identical := func(state string) {
		t.Helper()
		got, err := preflight(successor)
		if err != nil || !reflect.DeepEqual(s, got) {
			t.Fatal("old archive state changed accepted carry", state, err)
		}
		t.Logf("identical accepted selection: %s", state)
	}
	remove(archive)
	identical("absent")
	// Mixed selection: only the first attempt is finalized. The newer
	// Surface work on the sibling still needs its actual Generation archive.
	progress := func(stale int) {
		t.Helper()
		p, err := BuildTranslationUnitProgress(root, c, locale)
		if err != nil || p.Passed != 2-stale || p.Stale != stale || p.Units[0].Status != "passed" || p.Authorization != nil {
			t.Fatalf("mixed progress: %+v %v", p, err)
		}
	}
	progress(0)
	writeSnapshotSource(t, root, archive, []byte("not a ZIP"))
	identical("unneeded corrupt bytes")
	remove(archive)
	if err := os.Symlink(filepath.Base(archive), filepath.Join(root, archive)); err != nil {
		t.Fatal(err)
	}
	identical("unreadable symlink loop")
	remove(archive)
	writeSnapshotSource(t, root, archive, archiveBytes)
	identical("original restored")
	remove(archive)
	remove(newArchive)
	reject(successor)
	progress(1)
	writeSnapshotSource(t, root, newArchive, []byte("corrupt new invocation"))
	reject(successor)
	writeSnapshotSource(t, root, newArchive, newArchiveBytes)

	old := base.Units[0]
	batch := "data/retranslation-runs/" + locale + "/" + old.SelectedBatchID + "/"
	for _, path := range []string{old.CandidatePath, old.ValidationPath, batch + "inputs/lesson-1.article", batch + "raw-responses/lesson-1.article", batch + "generation-imports/initial-manifest.json", "data/quality-check-snapshots/" + locale + "/" + accepted + "/quality-check-results.json"} {
		t.Run(path, func(t *testing.T) {
			original := mustReadAuthorizationFixture(t, root, path)
			writeSnapshotSource(t, root, path, append(bytes.Clone(original), 'x'))
			reject(successor)
			if p, err := BuildTranslationUnitProgress(root, c, locale); err == nil && p.Units[0].Status == "passed" {
				t.Fatal("progress accepted changed proof", path)
			}
			writeSnapshotSource(t, root, path, original)
		})
	}
	rawPath := batch + "raw-responses/lesson-1.article"
	raw := mustReadAuthorizationFixture(t, root, rawPath)
	remove(rawPath)
	reject(successor)
	writeSnapshotSource(t, root, rawPath, raw)

	// Current validation is independent of the original A and inverse.
	// Change only today's policy, and exercise the narrow consumer directly
	// so a stale fresh sibling transport cannot mask the active failure.
	metadataPath := "locales/" + locale + "/locale.json"
	metadata := mustReadAuthorizationFixture(t, root, metadataPath)
	var m Locale
	if err := json.Unmarshal(metadata, &m); err != nil {
		t.Fatal(err)
	}
	m.LanguageAudit.Policy.SentenceEnd = map[string]string{"。": "."}
	writeSnapshotSource(t, root, metadataPath, mustJSON(m))
	g, err := LoadGlossary(root, locale)
	if err != nil {
		t.Fatal(err)
	}
	latest, err := selectLatestRetranslationUnits(root, c, locale)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := prepareSnapshotAcceptedNativeCandidates(root, c, locale, g, latest); err == nil || !strings.Contains(err.Error(), "classification=affected validation=failed") {
		t.Fatal("active native validation failure was not independently rejected", err)
	}
	writeSnapshotSource(t, root, metadataPath, metadata)
	// Even the commit guard must be independent of the unneeded archive,
	// while the required receipt remains an exact read dependency.
	carried, guard, err := prepareSnapshotAcceptedNativeCandidates(root, c, locale, g, latest)
	if err != nil || len(carried) != 1 || carried[ids[0]] == nil || guard == nil {
		t.Fatal("wrong accepted carry proof", err)
	}
	writeSnapshotSource(t, root, archive, archiveBytes)
	if err := guard(); err != nil {
		t.Fatal("archive reappearance changed commit guard", err)
	}
	receiptPath := batch + "generation-imports/initial-manifest.json"
	receipt := mustReadAuthorizationFixture(t, root, receiptPath)
	remove(receiptPath)
	if err := guard(); err == nil {
		t.Fatal("required receipt disappearance accepted at commit")
	}
	writeSnapshotSource(t, root, receiptPath, receipt)
	remove(archive)
	if err := guard(); err != nil {
		t.Fatal("archive disappearance changed commit guard", err)
	}

	// The formal Snapshot writer and existing QC carry logic must agree in a
	// disposable fixture; no test-only or production A is minted by admission.
	futureSnapshot(t, root, c, successor)
	p, err := BuildQualityCheckPreflight(root, c, QualityCheckPreflightOptions{Locale: locale, SnapshotID: successor, PreviousSnapshotID: accepted})
	if err != nil || p.CarryForwardCount != 1 || p.QualityCheckRequiredCount != 1 || len(p.Pending) != 1 || p.Pending[0].UnitID != ids[1] {
		t.Fatal("mixed carry/re-QC mismatch", p, err)
	}
	writeSnapshotSource(t, root, batch+"retries/lesson-1/attempt-002.article", []byte("unprocessed retry"))
	if p, err := BuildTranslationUnitProgress(root, c, locale); err == nil || !strings.Contains(err.Error(), "retry history") {
		t.Fatal("sealed first attempt hid a newer retry", p, err)
	}
}

func TestSnapshotAcceptedNativeManualGlossaryCarry(t *testing.T) {
	const locale = "zh-CN"
	root, c, oldSHA := compatibilityFixture(t)
	copyBundleAuthority(t, root, append(append([]string(nil), translationUnitGenerationAuthorityPaths...), "docs/TRANSLATION_QUALITY_REVIEW.md", "go.mod", "go.sum", "internal/i18n/glossary.go", "internal/i18n/glossary_context.go", "internal/i18n/glossary_compatibility.go", "internal/i18n/glossary_semantics.go", "internal/i18n/translation_authorization.go", "internal/i18n/bridge_successor.go"))
	copyTestLanguageAuditMachineAuthority(t, root)
	copyBundleAuthority(t, root, currentValidationReopenDependencies)
	copyBundleAuthority(t, root, append(append([]string{}, commentGateAuthorityPaths...), "internal/i18n/validate.go", "internal/i18n/go_example_validate.go", "internal/i18n/go_example_protect.go", "internal/i18n/translate_protect.go", "internal/i18n/preformatted.go", "internal/i18n/surface_fresh_generation.go"))
	currentSHA := compatibilityChange(t, root, strings.Replace(compatibilityFixtureGlossary, "  - gofmt\n", "", 1), "manual-relaxed")
	_, edge, err := AssessGlossaryCompatibility(root, locale, oldSHA, c)
	if err != nil {
		t.Fatal(err)
	}
	base := futureSnapshot(t, root, c, "qc-002")
	recordQualityCheckRatings(t, root, c, "qc-002", "qc-001", "A", []string{"lesson/2"})
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: "qc-002"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := EstablishCurrentTranslationAuthorization(root, c, locale, "qc-002"); err != nil {
		t.Fatal(err)
	}

	// A real authorized sibling change makes the old full inventory stale.
	// The unchanged manual Page has a different frozen protector, but its
	// original A and current per-Unit semantic eligibility still hold.
	evidence := "data/locale-surface-reviews/zh-CN/manual-mixed-failed.md"
	finding := "Correct the page title."
	writeSnapshotSource(t, root, evidence, []byte("decision = failed\nTranslationUnit lesson/2: "+finding+"\n"))
	reopen, _, err := RecordQualityCheckSurfaceReopen(root, c, QualityCheckSurfaceReopenOptions{Locale: locale, ReopenID: "manual-mixed-reopen", PreviousSnapshotID: "qc-002", SurfaceReviewID: "manual-mixed-failed", Finding: finding, UnitIDs: []string{"lesson/2"}})
	if err != nil {
		t.Fatal(err)
	}
	install := func(rev *RetranslationExportResult, fresh bool, title string) {
		t.Helper()
		b, gm, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: locale, BatchID: rev.BatchID, FreshSurfaceGeneration: fresh})
		if err != nil {
			t.Fatal(err)
		}
		_, files, err := readGenerationBundle(b)
		if err != nil {
			t.Fatal(err)
		}
		outputs := map[string][]byte{}
		for _, out := range gm.ExpectedOutputs {
			raw := files["formal/inputs/"+filepath.Base(out.BundlePath)]
			if !fresh {
				raw = files["formal/protected-candidates/"+filepath.Base(out.BundlePath)]
			}
			outputs[out.UnitID] = []byte(strings.NewReplacer("* Page", title, "* 更新页面", title, "Use ", "在此页面使用 ", " on this page.", "。").Replace(string(raw)))
		}
		futureImport(t, root, c, b, outputs)
		if r, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: locale, BatchID: rev.BatchID}); err != nil || r.ValidationPassed != 1 {
			t.Fatal(r, err)
		}
	}
	rev, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: locale, Generator: RetranslationGeneratorChatGPT, UnitIDs: []string{"lesson/2"}, AllowReexport: true, PreviousSnapshotID: "qc-002", SurfaceReopenID: reopen.ReopenID})
	if err != nil {
		t.Fatal(err)
	}
	install(rev, true, "* 更新页面")
	if r := PrepareGlossaryCompatibility(root, locale, c).resolve(oldSHA, currentSHA, "tu:lesson/1"); r.Status == "compatible" || r.Status == "exact" {
		t.Fatal("fixture must invalidate whole inventory", r)
	}
	if err := CheckGlossaryCompatibilityEvidence(root, locale, edge, c); err == nil {
		t.Fatal("strict derived contract unexpectedly relaxed")
	}
	s := futureSnapshot(t, root, c, "qc-003")
	if !reflect.DeepEqual(base.Units[0], s.Units[0]) || !reflect.DeepEqual(base.Units[2], s.Units[2]) || reflect.DeepEqual(base.Units[1], s.Units[1]) {
		t.Fatal("wrong exact successor set")
	}
	recordQualityCheckRatings(t, root, c, "qc-003", "qc-002", "C", []string{"lesson/2"})
	next, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: locale, Generator: RetranslationGeneratorChatGPT, UnitIDs: []string{"lesson/2"}, AllowReexport: true, PreviousSnapshotID: "qc-003"})
	if err != nil {
		t.Fatal(err)
	}
	install(next, false, "* 再修订页面")
	preflight := func() (*QualityCheckSnapshotManifest, error) {
		return PrepareQualityCheckCandidateSnapshot(root, c, QualityCheckSnapshotOptions{Locale: locale, SnapshotID: "qc-004"})
	}
	got, err := preflight()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s.Units[0], got.Units[0]) || !reflect.DeepEqual(s.Units[2], got.Units[2]) || got.Units[1].SelectedBatchID != next.BatchID {
		t.Fatal("wrong ordinary successor set")
	}
	old := got.Units[0]
	batch := "data/retranslation-runs/" + locale + "/" + old.SelectedBatchID + "/"
	for _, path := range []string{old.CandidatePath, old.ValidationPath, batch + "inputs/lesson-1.article", batch + "raw-responses/lesson-1.article", "data/quality-check-snapshots/" + locale + "/qc-001/quality-check-results.json"} {
		original := mustReadAuthorizationFixture(t, root, path)
		writeSnapshotSource(t, root, path, append(bytes.Clone(original), 'x'))
		if _, err := preflight(); err == nil {
			t.Fatal("manual evidence corruption admitted", path)
		}
		writeSnapshotSource(t, root, path, original)
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		t.Fatal(err)
	}
	latest, err := selectLatestRetranslationUnits(root, c, locale)
	if err != nil {
		t.Fatal(err)
	}
	carried, guard, err := prepareSnapshotAcceptedNativeCandidates(root, c, locale, g, latest)
	if err != nil || carried["lesson/1"] == nil || guard == nil {
		t.Fatal("manual proof missing", err)
	}
	if err := guard(); err != nil {
		t.Fatal(err)
	}
	writeSnapshotSource(t, root, batch+"generation-imports/initial-manifest.json", []byte("{}\n"))
	if err := guard(); err == nil {
		t.Fatal("changed manual import state accepted")
	}
	if err := os.Remove(filepath.Join(root, batch+"generation-imports/initial-manifest.json")); err != nil {
		t.Fatal(err)
	}
	if err := guard(); err != nil {
		t.Fatal(err)
	}

	// The same accepted proof must survive every formal consumer, without
	// refreshing the deliberately stale global glossary inventory.
	futureSnapshot(t, root, c, "qc-004")
	recordQualityCheckRatings(t, root, c, "qc-004", "qc-003", "A", []string{"lesson/2"})
	final, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: "qc-004", PreviousSnapshotID: "qc-003"})
	if err != nil || len(final.Units) != 3 {
		t.Fatal("A-only finalization", err)
	}
	o := RetranslationPromoteOptions{Locale: locale, SnapshotID: "qc-004"}
	plan, err := PromoteRetranslation(root, c, o)
	if err != nil || !plan.CanApply || plan.UnitCount != 3 || plan.ChangedCount != 1 || plan.UnchangedCount != 2 || plan.Units[0].Changed || !plan.Units[1].Changed || plan.Units[2].Changed {
		t.Fatal("exact promotion dry-run", plan, err)
	}
	// Fail closed before apply on tampered historical input or raw bytes.
	for _, path := range []string{old.CandidatePath, old.ValidationPath, batch + "inputs/lesson-1.article", batch + "raw-responses/lesson-1.article"} {
		original := mustReadAuthorizationFixture(t, root, path)
		writeSnapshotSource(t, root, path, append(bytes.Clone(original), 'x'))
		if _, err := PromoteRetranslation(root, c, o); err == nil {
			t.Fatal("promotion accepted changed historical evidence", path)
		}
		writeSnapshotSource(t, root, path, original)
	}
	o.Apply = true
	applied, err := PromoteRetranslation(root, c, o)
	if err != nil || !reflect.DeepEqual(plan, applied) {
		t.Fatal("fixture apply differs from dry-run", applied, err)
	}
	paths, err := filepath.Glob(filepath.Join(root, "locales", locale, "candidates", ".promotion-*.json"))
	if err != nil || len(paths) != 1 {
		t.Fatal("one native receipt required", err)
	}
	path, err := filepath.Rel(root, paths[0])
	if err != nil {
		t.Fatal(err)
	}
	path = filepath.ToSlash(path)
	proof, err := verifyTargetSuccessor(root, path, c)
	if err != nil || len(proof.evidence.Units) != 3 {
		t.Fatal("native receipt verification", err)
	}
	for _, dep := range []string{batch + "inputs/lesson-1.article", batch + "raw-responses/lesson-1.article"} {
		original := mustReadAuthorizationFixture(t, root, dep)
		writeSnapshotSource(t, root, dep, append(bytes.Clone(original), 'x'))
		if _, err := verifyTargetSuccessor(root, path, c); err == nil {
			t.Fatal("receipt admitted altered frozen dependency", dep)
		}
		writeSnapshotSource(t, root, dep, original)
	}
	if _, err := verifyTargetSuccessor(root, path, c); err != nil {
		t.Fatal(err)
	}
	if err := CheckGlossaryCompatibilityEvidence(root, locale, edge, c); err == nil {
		t.Fatal("strict derived contract unexpectedly relaxed after promotion")
	}
}
