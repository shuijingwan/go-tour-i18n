package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestNativeAcceptedLineInitialKeep(t *testing.T) {
	source := []byte("* Threads\n\nThreads use `Threads`. See _details_.\nThreads run in parallel.\n")
	u := &TranslationUnit{Kind: UnitKindPage, Source: source, SourceSHA256: sum(source)}
	g := &Glossary{Keep: []string{"Threads", "threads"}}
	active := prepareDefaultTranslationInput(source, u.SourceSHA256, g)
	// The source has no lowercase occurrences. The single-spelling rule
	// gives an independent expected projection, including the inline pair.
	original := prepareDefaultTranslationInput(source, u.SourceSHA256, &Glossary{Keep: []string{"Threads"}})
	frozen := historicalPageInitialKeep(u, g, active)
	if len(original.Tokens) != len(active.Tokens)+2 || !reflect.DeepEqual(original, frozen) {
		t.Fatal("incorrect historical projection or changed current rule", frozen.Text, original.Text)
	}
	if text, fail := frozen.restore(frozen.Text); len(fail) > 0 || text != string(source) {
		t.Fatal("not an exact inverse", text, fail)
	}
	for _, bad := range []string{strings.Replace(frozen.Text, frozen.Tokens[1], "Threads", 1), strings.Replace(frozen.Text, "Threads", "Thread", 1)} {
		if _, fail := frozen.restore(bad); len(fail) == 0 {
			t.Fatal("lost sentinel or changed inline source accepted")
		}
	}
	if wrong := historicalPageInitialKeep(u, &Glossary{Keep: []string{"Threads"}}, active); !reflect.DeepEqual(wrong, active) {
		t.Fatal("invented an omitted span without both glossary spellings")
	}
}

func TestNativeAcceptedExampleOwner(t *testing.T) {
	c := retranslationTestExampleCatalog(1)
	id := c.Examples[0].ID
	if !nativeAcceptedUnit(c, id) || nativeAcceptedPage(c, id) {
		t.Fatal("incorrect Example owner")
	}
	for _, mode := range []string{"ineligible", "no-comment", "wrong-path", "wrong-id", "unknown-owner", "wrong-sha", "non-local"} {
		t.Run(mode, func(t *testing.T) {
			c := retranslationTestExampleCatalog(1)
			x := &c.Examples[0]
			switch mode {
			case "ineligible":
				x.EligibilityKnown = true
			case "no-comment":
				x.Source = []byte("package main\n")
				x.SourceSHA256 = sum(x.Source)
			case "wrong-path":
				x.SourcePath = "_content/tour/other.go"
			case "wrong-id":
				x.ID = "example:other.go"
			case "wrong-sha":
				x.SourceSHA256 = sum(nil)
			case "unknown-owner":
				u, _ := c.Unit(id)
				c.Adapted = []AdaptedTranslationUnit{{Unit: *u, Adapter: futureCardAdapter{}}}
			case "non-local":
				x.SourcePath = "_content/tour/../escape.go"
				x.ID = "example:../escape.go"
			}
			if nativeAcceptedUnit(c, x.ID) {
				t.Fatal("invalid Example owner")
			}
		})
	}
	for _, v := range []RetranslationValidation{{Attempt: 1}, {Attempt: 2}} {
		r := RetranslationBatchUnit{UnitID: id}
		m := &RetranslationBatchManifest{ProtectionMode: "default"}
		ok, err := nativeAcceptedOrdinaryInput(t.TempDir(), c, m, r, v)
		if err != nil || ok != (v.Attempt == 1) {
			t.Fatal("unexpected ordinary selection", v.Attempt, err)
		}
		r.RevisionFeedbackSource = CurrentValidationRevisionFeedback
		if ok, _ := nativeAcceptedOrdinaryInput(t.TempDir(), c, m, r, v); ok {
			t.Fatal("special decoder admitted")
		}
	}
}

func TestNativeAcceptedExamplesTwoSuccessors(t *testing.T) {
	const locale = "zh-CN"
	root, _, _ := futureContentFixtureSize(t, 1)
	c := retranslationTestCatalog(1)
	c.Examples = retranslationTestExampleCatalog(2).Examples
	copyBundleAuthority(t, root, currentValidationReopenDependencies)
	copyBundleAuthority(t, root, []string{"internal/i18n/validate.go", "internal/i18n/go_example_validate.go", "internal/i18n/go_example_protect.go", "internal/i18n/translate_protect.go", "internal/i18n/preformatted.go", "internal/i18n/surface_fresh_generation.go"})
	materializeSnapshotSources(t, root, c)
	page := []string{c.Pages[0].ID}
	examples := []string{c.Examples[0].ID, c.Examples[1].ID}
	addProcessedPromotionBatch(t, root, c, "codex-zh-CN-001", page)
	install := func(o RetranslationExportOptions, title string) (string, string) {
		t.Helper()
		o.Locale, o.Generator = locale, RetranslationGeneratorChatGPT
		ex, err := ExportRetranslationBatch(root, c, o)
		if err != nil {
			t.Fatal(err)
		}
		bundle, gm, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: locale, BatchID: ex.BatchID, FreshSurfaceGeneration: o.SurfaceReopenID != ""})
		if err != nil {
			t.Fatal(err)
		}
		_, files, err := readGenerationBundle(bundle)
		if err != nil {
			t.Fatal(err)
		}
		outputs := map[string][]byte{}
		for _, out := range gm.ExpectedOutputs {
			r := strings.NewReplacer("* Page", title, "Use ", "在本页使用 ", " on this page.", "。", "Translate this comment.", "翻译这条注释。")
			outputs[out.UnitID] = []byte(r.Replace(string(files["formal/inputs/"+filepath.Base(out.BundlePath)])))
		}
		futureImport(t, root, c, bundle, outputs)
		if result, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: locale, BatchID: ex.BatchID}); err != nil || result.ValidationPassed != len(outputs) {
			t.Fatal("processing", result, err)
		}
		return importedGenerationArchive(locale, sum(bundle)), ex.BatchPath
	}
	archive, batch := install(RetranslationExportOptions{UnitIDs: examples}, "")
	prev := "qc-001"
	initial := futureSnapshot(t, root, c, prev)
	recordQualityCheckRatings(t, root, c, prev, "", "A", page)
	recordQualityCheckRatings(t, root, c, prev, "", "A", examples)
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: prev}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, archive)); err != nil {
		t.Fatal(err)
	}
	a, _, err := EstablishCurrentTranslationAuthorization(root, c, locale, prev)
	if err != nil {
		t.Fatal(err)
	}
	writePromotionStatus(t, root, c, "")
	installCheckpointTargets(t, root, c, a)
	receipt := filepath.ToSlash(filepath.Join(batch, "generation-imports/initial-manifest.json"))
	payload := mustReadAuthorizationFixture(t, root, receipt)
	var imported GenerationResultBundleManifest
	if err := json.Unmarshal(payload, &imported); err != nil {
		t.Fatal(err)
	}
	imported.Outputs[1].BundlePath = "outputs/other.go"
	writeSnapshotSource(t, root, receipt, mustJSON(imported))
	if _, err := AssessCurrentTranslation(root, c, locale, prev); err == nil || !strings.Contains(err.Error(), "output inventory") {
		t.Fatal("foreign sibling output accepted", err)
	}
	writeSnapshotSource(t, root, receipt, payload)
	rawPath := filepath.ToSlash(filepath.Join(batch, "raw-responses", filepath.Base(imported.Outputs[0].BundlePath)))
	raw := mustReadAuthorizationFixture(t, root, rawPath)
	writeSnapshotSource(t, root, rawPath, bytes.Replace(raw, []byte("注释"), []byte("文字"), 1))
	if _, err := AssessCurrentTranslation(root, c, locale, prev); err == nil {
		t.Fatal("changed Example raw response admitted")
	}
	writeSnapshotSource(t, root, rawPath, raw)
	for i := 2; i <= 3; i++ {
		next := fmt.Sprintf("qc-%03d", i)
		id := "fresh-page-" + next
		finding := "Correct the page title."
		writeSnapshotSource(t, root, "data/locale-surface-reviews/zh-CN/"+id+".md", []byte("decision = failed\nTranslationUnit "+page[0]+": "+finding+"\n"))
		reopen, _, err := RecordQualityCheckSurfaceReopen(root, c, QualityCheckSurfaceReopenOptions{Locale: locale, ReopenID: id, PreviousSnapshotID: prev, SurfaceReviewID: id, Finding: finding, UnitIDs: page})
		if err != nil {
			t.Fatal(err)
		}
		install(RetranslationExportOptions{UnitIDs: page, AllowReexport: true, PreviousSnapshotID: prev, SurfaceReopenID: reopen.ReopenID}, fmt.Sprintf("* 修订页面%d", i))
		current := futureSnapshot(t, root, c, next)
		for j := range examples {
			if !qualityCheckSnapshotIdentityMatches(initial.Units[j+1], current.Units[j+1]) {
				t.Fatal("carried Example identity changed")
			}
		}
		qc, err := BuildQualityCheckPreflight(root, c, QualityCheckPreflightOptions{Locale: locale, SnapshotID: next, PreviousSnapshotID: prev})
		if err != nil || qc.CarryForwardCount != 2 || len(qc.Pending) != 1 || qc.Pending[0].UnitID != page[0] {
			t.Fatal("incorrect QC scope", err)
		}
		final := QualityCheckFinalizeOptions{Locale: locale, SnapshotID: next, PreviousSnapshotID: prev}
		if _, _, err := FinalizeQualityCheck(root, c, final); err == nil {
			t.Fatal("changed Page inherited the old A")
		}
		recordQualityCheckRatings(t, root, c, next, prev, "A", page)
		if _, _, err := FinalizeQualityCheck(root, c, final); err != nil {
			t.Fatal(err)
		}
		var evidence string
		p, err := PromoteRetranslation(root, c, RetranslationPromoteOptions{Locale: locale, SnapshotID: next, Apply: true, ReceiptPath: &evidence})
		if err != nil || p.ChangedCount != 1 || p.UnchangedCount != 2 {
			t.Fatal("mixed promotion", err)
		}
		if _, err := verifyTargetSuccessor(root, evidence, c); err != nil {
			t.Fatal("historical event", err)
		}
		if _, _, err := EstablishCurrentTranslationAuthorization(root, c, locale, next, true); err != nil {
			t.Fatal(err)
		}
		if p, err := BuildTranslationUnitProgress(root, c, locale, true); err != nil || !p.Canonical {
			t.Fatal("canonical progress", err)
		}
		prev = next
	}
	if !bytes.Equal(payload, mustReadAuthorizationFixture(t, root, receipt)) {
		t.Fatal("original import changed")
	}

	// Both reopens are consumed. A glossary update must check the installed
	// successor, without demanding its displaced canonical or a lost ZIP.
	checkpointGlossary(t, root, "preferred:\n  Page: 网页\n", "native-page-review")
	o := QualityCheckSnapshotOptions{Locale: locale, SnapshotID: "qc-glossary"}
	var guards []func() error
	s, err := prepareQualityCheckCandidateSnapshot(root, c, o, &guards)
	if err != nil || s.CurrentRevision != nil || s.CurrentReattestation == nil || s.CurrentReattestation.Historical.Finalization.SnapshotID != prev {
		t.Fatal("accepted selection not re-attested", err)
	}
	u := s.Units[0]
	unit, err := c.Unit(u.UnitID)
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := canonicalTranslationUnitCandidatePath(locale, unit)
	if err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{
		"canonical": canonical, "source": u.SourcePath, "candidate": u.CandidatePath,
		"validation": u.ValidationPath, "raw": rawPath, "receipt": receipt,
		"glossary": s.GlossaryPath, "review": s.CurrentReattestation.UnifiedReview.Path,
	} {
		t.Run(name, func(t *testing.T) {
			original := mustReadAuthorizationFixture(t, root, path)
			writeSnapshotSource(t, root, path, append(bytes.Clone(original), '!'))
			defer writeSnapshotSource(t, root, path, original)
			if _, _, err := writeQualityCheckCandidateSnapshot(root, o, s, guards...); err == nil {
				t.Fatal("published after drift", path)
			}
		})
	}
	if _, _, err := writeQualityCheckCandidateSnapshot(root, o, s, guards...); err != nil {
		t.Fatal(err)
	}
	qc, err := BuildQualityCheckPreflight(root, c, QualityCheckPreflightOptions{Locale: locale, SnapshotID: o.SnapshotID, PreviousSnapshotID: prev})
	if err != nil || qc.CarryForwardCount != 2 || len(qc.Pending) != 1 || qc.Pending[0].UnitID != page[0] {
		t.Fatal("glossary successor scope", qc, err)
	}
	recordQualityCheckRatings(t, root, c, o.SnapshotID, prev, "A", page)
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: o.SnapshotID, PreviousSnapshotID: prev}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := EstablishCurrentTranslationAuthorization(root, c, locale, o.SnapshotID, true); err != nil {
		t.Fatal(err)
	}
}
