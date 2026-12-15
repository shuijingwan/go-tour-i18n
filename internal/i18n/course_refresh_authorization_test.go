package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCourseRefreshUsesCurrentCanonicalAuthorization(t *testing.T) {
	const locale, baseline, successor = "zh-CN", "course-native-base", "course-native-successor"
	root, cat, _ := compatibilityFixture(t, func(c *Catalog) {
		c.Pages[0].Source = []byte("* Page\n\nUse transaction on this page.\n")
		c.Pages[0].SourceSHA256 = sum(c.Pages[0].Source)
	})
	copyTestLanguageAuditMachineAuthority(t, root)
	copyBundleAuthority(t, root, translationUnitGenerationAuthorityPaths)
	copyBundleAuthority(t, root, append(append([]string{}, commentGateAuthorityPaths...), "internal/i18n/validate.go", "internal/i18n/go_example_validate.go", "internal/i18n/go_example_protect.go", "internal/i18n/translate_protect.go", "internal/i18n/preformatted.go"))
	initialGlossary := mustReadAuthorizationFixture(t, root, glossaryReviewGlossaryPath(locale))
	compatibilityChange(t, root, string(initialGlossary)+"  - transaction\n", "course-old-keep")
	generate := func(ids []string, heading string) {
		t.Helper()
		e, err := ExportRetranslationBatch(root, cat, RetranslationExportOptions{Locale: locale, Generator: RetranslationGeneratorChatGPT, UnitIDs: ids, AllowReexport: true})
		if err != nil {
			t.Fatal(err)
		}
		bundle, manifest, err := ExportTranslationUnitGenerationBundle(root, cat, GenerationBundleOptions{Locale: locale, BatchID: e.BatchID})
		if err != nil {
			t.Fatal(err)
		}
		_, files, err := readGenerationBundle(bundle)
		if err != nil {
			t.Fatal(err)
		}
		outputs := map[string][]byte{}
		for _, out := range manifest.ExpectedOutputs {
			outputs[out.UnitID] = []byte(strings.NewReplacer("* Page", heading, "Use ", "本页使用 ", " on this page.", "。").Replace(string(files["formal/inputs/"+filepath.Base(out.BundlePath)])))
		}
		futureImport(t, root, cat, bundle, outputs)
		if result, err := ProcessRetranslationBatch(root, cat, RetranslationProcessOptions{Locale: locale, BatchID: e.BatchID}); err != nil || result.ValidationPassed != len(ids) {
			t.Fatal("real synthetic import/validation", result, err)
		}
	}
	ids := []string{"lesson/1", "lesson/2", "lesson/3"}
	generate(ids, "* 页面")
	futureSnapshot(t, root, cat, baseline)
	if _, err := RecordQualityCheckResults(root, cat, QualityCheckRecordOptions{Locale: locale, SnapshotID: baseline, FullRereview: true, UnitIDs: ids, Rating: "A", ReviewerSession: "synthetic-independent-reviewer"}); err != nil {
		t.Fatal(err)
	}
	f, _, err := FinalizeQualityCheck(root, cat, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: baseline})
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range f.Units {
		b := mustReadAuthorizationFixture(t, root, u.Snapshot.CandidatePath)
		writeSnapshotSource(t, root, canonicalCandidatePath(locale, u.UnitID), canonicalizeCandidateEOF(b))
	}
	base, err := AssembleCourseMetadata(root, cat, CourseMetadataAssemblyOptions{Locale: locale, Provider: "fixture", Model: "old", GeneratedAt: "2026-10-09T00:00:00Z", Descriptions: marshalCourseDescriptions(t, cat)})
	if err != nil {
		t.Fatal(err)
	}
	writeSnapshotSource(t, root, courseMetadataRelativePath(locale), base)
	generate([]string{"lesson/2"}, "* 修订第二页")
	futureSnapshot(t, root, cat, successor)
	recordQualityCheckRatings(t, root, cat, successor, baseline, "A", []string{"lesson/2"})
	f, _, err = FinalizeQualityCheck(root, cat, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: successor, PreviousSnapshotID: baseline})
	if err != nil || f.Units[0].SourceSnapshotID != baseline || f.Units[1].SourceSnapshotID != successor {
		t.Fatal("incremental finalized A lineage", f, err)
	}
	for _, u := range f.Units {
		b := mustReadAuthorizationFixture(t, root, u.Snapshot.CandidatePath)
		writeSnapshotSource(t, root, canonicalCandidatePath(locale, u.UnitID), canonicalizeCandidateEOF(b))
	}
	// Removing a source-owned constraint changes the live protected input for
	// the unchanged carried Page, without invalidating its reviewed language.
	// Its original imported invocation stays frozen.
	oldGlossary := mustReadAuthorizationFixture(t, root, glossaryReviewGlossaryPath(locale))
	compatibilityChange(t, root, "# current Course SEO epoch\n"+strings.ReplaceAll(string(oldGlossary), "  - transaction\n", ""), "course-current-keep")
	if _, _, err := AssessGlossaryCompatibility(root, locale, sum(oldGlossary), cat); err != nil {
		t.Fatal(err)
	}
	a, authorizationPath, err := EstablishCurrentTranslationAuthorization(root, cat, locale, successor, true)
	if err != nil || !a.Ready() || len(a.Canonical) != len(ids) {
		t.Fatal("independent current canonical authorization", err)
	}
	u := f.Units[0].Snapshot
	record := readRetranslationManifest(t, root, u.SelectedBatchID).Units[0]
	input := mustReadAuthorizationFixture(t, root, "data/retranslation-runs/"+locale+"/"+u.SelectedBatchID+"/"+record.InputPath)
	glossary, err := LoadGlossary(root, locale)
	if err != nil {
		t.Fatal(err)
	}
	unit, _ := cat.Unit(u.UnitID)
	live, err := prepareTranslationUnitInput(unit, glossary)
	if err != nil || bytes.Equal(input, canonicalizeRetranslationArtifactEOF([]byte(live.Text))) {
		t.Fatal("fixture must change the historical protected input", err)
	}
	options := CourseMetadataRefreshOptions{Locale: locale, Provider: "fixture", Model: "new", GeneratedAt: "2026-10-09T02:29:24Z", Descriptions: []byte(`{"pages":[{"page_id":"lesson/2","description":"A distinct and complete localized description for the revised second lesson content."}]}`)}
	current, stale, err := RefreshCourseMetadata(root, cat, options)
	if err != nil || !reflect.DeepEqual(stale, []string{"lesson/2"}) {
		t.Fatal("strict stale subset", stale, err)
	}
	transition, err := buildCourseTransition(root, locale, cat, base, current, false)
	if err != nil {
		t.Fatal("native refresh must consume the current checkpoint", err)
	}
	if transition.Schema != CourseRefreshReceiptSchema || transition.Kind != "native-course-seo-refresh" || transition.Identity != courseTransitionIdentity(*transition) || transition.CurrentFinalization.Path != filepath.ToSlash(qualityCheckFinalizationPath("", locale, successor)) || !reflect.DeepEqual(transition.StalePages, stale) {
		t.Fatal("native transition contract changed", transition)
	}
	if err := validateCourseTransitionIdentity(transition, courseTransitionPath(transition)); err != nil {
		t.Fatal("schema/path/identity contract", err)
	}
	bound := false
	for _, ref := range transition.Inputs {
		bound = bound || ref.Path == authorizationPath && ref.SHA256 == sum(mustReadAuthorizationFixture(t, root, authorizationPath))
	}
	if !bound {
		t.Fatal("current canonical proof must remain an exact transition dependency")
	}
	before, _ := decodeCourseMetadata(base)
	after, _ := decodeCourseMetadata(current)
	for i := range before.Pages {
		if before.Pages[i].PageID != "lesson/2" && !reflect.DeepEqual(before.Pages[i], after.Pages[i]) {
			t.Fatal("non-stale description/provenance changed")
		}
	}
	if after.Pages[1].Generation != transition.Generation || after.Pages[1].Generation.Model != "new" || after.Pages[1].TargetSHA256 == before.Pages[1].TargetSHA256 {
		t.Fatal("selected stale Page did not receive new identity/provenance")
	}
	// No legacy closure/recovery evidence is provided. A current checkpoint
	// must never substitute for recovery's independent historical proof.
	if _, err := buildCourseTransition(root, locale, cat, base, current, true); err == nil {
		t.Fatal("historical recovery inherited the native shortcut")
	}
	for _, kind := range []string{"missing-authorization", "invalid-authorization", "stale-current-authority", "active-validator-failure", "canonical-mismatch"} {
		t.Run(kind, func(t *testing.T) {
			path := authorizationPath
			if kind == "canonical-mismatch" {
				path = canonicalCandidatePath(locale, "lesson/3")
			} else if kind == "stale-current-authority" || kind == "active-validator-failure" {
				path = "locales/" + locale + "/locale.json"
			}
			original := mustReadAuthorizationFixture(t, root, path)
			defer writeSnapshotSource(t, root, path, original)
			switch kind {
			case "missing-authorization":
				if err := os.Remove(filepath.Join(root, path)); err != nil {
					t.Fatal(err)
				}
			case "invalid-authorization":
				bad := *a
				bad.Units = append([]CurrentTranslationAssessmentUnit(nil), a.Units...)
				bad.Units[0].AuthoritySHA = sum([]byte("stale machine authority"))
				// Keep the original path: this must fail the existing identity gate.
				writeSnapshotSource(t, root, path, mustJSON(bad))
			case "stale-current-authority", "active-validator-failure":
				var metadata Locale
				if err := decodeStrictCourseSourceDescriptionReviewJSON(original, &metadata); err != nil {
					t.Fatal(err)
				}
				metadata.LanguageAudit.Version++
				if kind == "stale-current-authority" {
					metadata.LanguageAudit.Policy.Profile += "-new-machine-epoch"
				} else {
					metadata.LanguageAudit.Policy.SentenceEnd = map[string]string{"。": "！"}
				}
				writeSnapshotSource(t, root, path, mustJSON(metadata))
			case "canonical-mismatch":
				writeSnapshotSource(t, root, path, append(bytes.Clone(original), []byte("\nchanged canonical\n")...))
			}
			if _, _, err := RequireCurrentCanonicalQualityCheck(root, locale, cat); err == nil {
				t.Fatal("invalid fixture still has current canonical authority")
			}
			if _, err := buildCourseTransition(root, locale, cat, base, current, false); err == nil {
				t.Fatal("invalid current canonical authority accepted")
			}
		})
	}
	installed, appliedStale, err := ApplyCourseMetadataRefresh(root, cat, options)
	if err != nil || !reflect.DeepEqual(installed, transition) || !reflect.DeepEqual(appliedStale, stale) || !bytes.Equal(mustReadAuthorizationFixture(t, root, courseMetadataRelativePath(locale)), current) {
		t.Fatal("synthetic native publication", installed, appliedStale, err)
	}
}

// Native refresh replaces stale descriptions rather than carrying their old
// compatibility. A real fixture Promotion changes the exact SEO context
// after the original edge was assessed; no compatibility reassessment occurs.
func TestCourseRefreshFreshReplacementAfterNativePromotion(t *testing.T) {
	const locale, successor = "zh-CN", "course-fresh-successor"
	root, cat, oldGlossary := compatibilityFixture(t)
	copyTestLanguageAuditMachineAuthority(t, root)
	copyBundleAuthority(t, root, translationUnitGenerationAuthorityPaths)
	copyBundleAuthority(t, root, append(append([]string{}, commentGateAuthorityPaths...), "internal/i18n/validate.go", "internal/i18n/go_example_validate.go", "internal/i18n/go_example_protect.go", "internal/i18n/translate_protect.go", "internal/i18n/preformatted.go"))
	ids := []string{"lesson/1", "lesson/2", "lesson/3"}
	g := mustReadAuthorizationFixture(t, root, glossaryReviewGlossaryPath(locale))
	currentGlossary := compatibilityChange(t, root, "# fresh endpoint\n"+string(g), "course-fresh-endpoint")
	// Prepare one exact-current unchanged entry as part of the synthetic
	// base. The other two retain their real original glossary identities.
	basePath := courseMetadataRelativePath(locale)
	base, err := decodeCourseMetadata(mustReadAuthorizationFixture(t, root, basePath))
	if err != nil {
		t.Fatal(err)
	}
	base.Pages[2].GlossarySHA256 = currentGlossary
	writeSnapshotSource(t, root, basePath, marshalCourseMetadata(t, base))
	old := mustReadAuthorizationFixture(t, root, basePath)
	e, err := ExportRetranslationBatch(root, cat, RetranslationExportOptions{Locale: locale, Generator: RetranslationGeneratorChatGPT, UnitIDs: ids, AllowReexport: true})
	if err != nil {
		t.Fatal(err)
	}
	bundle, manifest, err := ExportTranslationUnitGenerationBundle(root, cat, GenerationBundleOptions{Locale: locale, BatchID: e.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	_, files, err := readGenerationBundle(bundle)
	if err != nil {
		t.Fatal(err)
	}
	outputs := map[string][]byte{}
	for _, out := range manifest.ExpectedOutputs {
		heading := "* 新页面"
		if out.UnitID == ids[0] {
			heading = "* 修订页面"
		}
		outputs[out.UnitID] = []byte(strings.NewReplacer("* Page", heading, "Use ", "新批次使用 ", " on this page.", "。").Replace(string(files["formal/inputs/"+filepath.Base(out.BundlePath)])))
	}
	futureImport(t, root, cat, bundle, outputs)
	if result, err := ProcessRetranslationBatch(root, cat, RetranslationProcessOptions{Locale: locale, BatchID: e.BatchID}); err != nil || result.ValidationPassed != len(ids) {
		t.Fatal("fixture current Generation", result, err)
	}
	futureSnapshot(t, root, cat, successor)
	if _, err := RecordQualityCheckResults(root, cat, QualityCheckRecordOptions{Locale: locale, SnapshotID: successor, FullRereview: true, UnitIDs: ids, Rating: "A", ReviewerSession: "synthetic-independent-reviewer"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := FinalizeQualityCheck(root, cat, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: successor}); err != nil {
		t.Fatal(err)
	}
	_, edge, err := AssessGlossaryCompatibility(root, locale, oldGlossary, cat)
	if err != nil {
		t.Fatal(err)
	}
	edgeBytes := mustReadAuthorizationFixture(t, root, edge)
	if r := PrepareGlossaryCompatibility(root, locale, cat).Resolve(oldGlossary, currentGlossary, "seo:"+ids[0]); r.Status != "compatible" {
		t.Fatal("fixture must start with a real compatible edge", r)
	}
	plan, err := PromoteRetranslation(root, cat, RetranslationPromoteOptions{Locale: locale, SnapshotID: successor, Apply: true})
	if err != nil || plan.ChangedCount != 1 {
		t.Fatal("fixture native promotion", plan, err)
	}
	if _, _, err := EstablishCurrentTranslationAuthorization(root, cat, locale, successor, true); err != nil {
		t.Fatal("fixture current canonical checkpoint", err)
	}
	if r := PrepareGlossaryCompatibility(root, locale, cat).Resolve(oldGlossary, currentGlossary, "seo:"+ids[0]); r.Status != "stale evidence" || r.Reason != "invalid_evidence" {
		t.Fatal("promotion must stale the old complete context", r)
	}
	copyBundleAuthority(t, root, []string{"AGENTS.md", "docs/CHATGPT_LANGUAGE_GENERATION.md", "docs/CODEX_TRANSLATION.md", "docs/COURSE_SEO_METADATA.md", "docs/TRANSLATION_WORKFLOW.md", "docs/WORKFLOW_HANDOFF.md"})
	b, selected, err := ExportCourseMaintenanceGenerationBundle(root, cat, CourseMaintenanceGenerationBundleOptions{Locale: locale, TaskKind: "refresh"})
	if err != nil || !reflect.DeepEqual(selected.SelectedPageIDs, ids[:2]) {
		t.Fatal("exact native maintenance subset", selected.SelectedPageIDs, err)
	}
	if _, err := VerifyCurrentCourseMaintenanceGenerationBundle(root, cat, b); err != nil {
		t.Fatal(err)
	}
	options := CourseMetadataRefreshOptions{Locale: locale, SchemaVersion: 1, Provider: "fixture", Model: "fresh", GeneratedAt: "2026-12-15T00:00:00Z", Descriptions: marshalCourseRefreshDescriptions(t, ids[:2])}
	current, stale, err := RefreshCourseMetadata(root, cat, options)
	if err != nil || !reflect.DeepEqual(stale, selected.SelectedPageIDs) {
		t.Fatal("ordinary selector mismatch", stale, err)
	}
	for _, invalid := range []CourseMetadataRefreshOptions{
		{Locale: locale, SchemaVersion: 1, Provider: options.Provider, Model: options.Model, GeneratedAt: options.GeneratedAt, Descriptions: marshalCourseRefreshDescriptions(t, ids[:1])},
		{Locale: locale, SchemaVersion: 1, Provider: options.Provider, Model: options.Model, GeneratedAt: options.GeneratedAt, Descriptions: marshalCourseRefreshDescriptions(t, ids)},
		{Locale: locale, SchemaVersion: 1, Provider: "", Model: options.Model, GeneratedAt: options.GeneratedAt, Descriptions: options.Descriptions},
	} {
		if _, _, err := ApplyCourseMetadataRefresh(root, cat, invalid); err == nil {
			t.Fatal("invalid subset or provenance accepted")
		}
	}
	receipt, stale, err := ApplyCourseMetadataRefresh(root, cat, options)
	if err != nil || !reflect.DeepEqual(stale, ids[:2]) || !bytes.Equal(current, mustReadAuthorizationFixture(t, root, basePath)) {
		t.Fatal("native fresh replacement publication", stale, err)
	}
	if len(receipt.Compatibility) != 0 || receipt.ReconstructionSHA != sum(current) {
		t.Fatal("stale carry evidence was consumed", receipt)
	}
	if got, err := AuthorizeHistoricalCourseMetadataReference(root, locale, sum(old), cat); err != nil || !bytes.Equal(got, old) {
		t.Fatal("native receipt replay", err)
	}
	after, _ := decodeCourseMetadata(current)
	if !reflect.DeepEqual(base.Pages[2], after.Pages[2]) {
		t.Fatal("unchanged entry modified")
	}
	for _, path := range []string{edge, courseTransitionPath(receipt), courseHistoryPath(locale, sum(old)), canonicalCandidatePath(locale, ids[2])} {
		original := mustReadAuthorizationFixture(t, root, path)
		writeSnapshotSource(t, root, path, append(bytes.Clone(original), 'x'))
		if _, err := AuthorizeHistoricalCourseMetadataReference(root, locale, sum(old), cat); err == nil {
			t.Fatal("tampered evidence or canonical target accepted", path)
		}
		writeSnapshotSource(t, root, path, original)
	}
	if !bytes.Equal(edgeBytes, mustReadAuthorizationFixture(t, root, edge)) {
		t.Fatal("historical edge modified")
	}
	if got, err := AuthorizeHistoricalCourseMetadataReference(root, locale, sum(old), cat); err != nil || !bytes.Equal(got, old) {
		t.Fatal("native receipt replay after restoring exact test inputs", err)
	}
}
