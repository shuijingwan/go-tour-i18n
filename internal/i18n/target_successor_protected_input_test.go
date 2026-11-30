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

func TestNativePromotionFrozenProtectedInput(t *testing.T) {
	const locale, previous, next = "zh-CN", "native-relaxed-baseline", "native-protected-successor"
	root, c, oldSHA := compatibilityFixture(t, func(c *Catalog) {
		c.Pages[0].Source = []byte("* Page\n\nUse `Go` on this page.！\n")
		c.Pages[1].Source = []byte("* Page\n\nUse gofmt on this page.\n")
		for i := range c.Pages {
			c.Pages[i].SourceSHA256 = sum(c.Pages[i].Source)
		}
	})
	copyTestLanguageAuditMachineAuthority(t, root)
	copyBundleAuthority(t, root, translationUnitGenerationAuthorityPaths)
	copyBundleAuthority(t, root, currentValidationReopenDependencies)
	copyBundleAuthority(t, root, append(append([]string{}, commentGateAuthorityPaths...), "internal/i18n/validate.go", "internal/i18n/go_example_validate.go", "internal/i18n/go_example_protect.go", "internal/i18n/translate_protect.go", "internal/i18n/preformatted.go"))
	compatibilityChange(t, root, strings.Replace(compatibilityFixtureGlossary, "  - gofmt\n", "", 1), "relaxed-native-input")
	_, frozenEdge, err := AssessGlossaryCompatibility(root, locale, oldSHA, c)
	if err != nil {
		t.Fatal(err)
	}
	futureSnapshot(t, root, c, previous)
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: previous, PreviousSnapshotID: "qc-001"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := EstablishCurrentTranslationAuthorization(root, c, locale, previous); err != nil {
		t.Fatal(err)
	}
	metadata, err := readCompatibilityFile(root, "locales/"+locale+"/locale.json")
	if err != nil {
		t.Fatal(err)
	}
	var policy Locale
	if err := json.Unmarshal(metadata, &policy); err != nil {
		t.Fatal(err)
	}
	policy.LanguageAudit.Version++
	policy.LanguageAudit.Policy.SentenceEnd = map[string]string{"！": "。"}
	writeSnapshotSource(t, root, "locales/"+locale+"/locale.json", mustJSON(policy))
	a, err := AssessCurrentTranslation(root, c, locale, previous)
	if err != nil || a.Affected != 1 || a.Compatible != 2 {
		t.Fatal("single current-validation revision required", err)
	}
	o := assessmentReopenOptions(t, root, a)
	r, _, err := RecordQualityCheckSurfaceReopen(root, c, QualityCheckSurfaceReopenOptions{AuthoritySource: CurrentValidationAuthority, Locale: locale, ReopenID: o.ReopenID, PreviousSnapshotID: previous, CurrentValidation: &o})
	if err != nil {
		t.Fatal(err)
	}
	e, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: locale, Generator: RetranslationGeneratorChatGPT, UnitIDs: []string{"lesson/1"}, AllowReexport: true, PreviousSnapshotID: previous, SurfaceReopenID: r.ReopenID})
	if err != nil {
		t.Fatal(err)
	}
	bundle, manifest, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: locale, BatchID: e.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	_, files, err := readGenerationBundle(bundle)
	if err != nil {
		t.Fatal(err)
	}
	raw := files["formal/protected-candidates/"+filepath.Base(manifest.ExpectedOutputs[0].BundlePath)]
	futureImport(t, root, c, bundle, map[string][]byte{"lesson/1": bytes.ReplaceAll(raw, []byte("。！"), []byte("。"))})
	if result, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: locale, BatchID: e.BatchID}); err != nil || result.ValidationPassed != 1 {
		t.Fatal("processed revision", result, err)
	}
	// Current reassessment is valid before apply, but is not the ancestor's
	// frozen edge. Only that ancestor edge may authorize the published event.
	_, currentEdge, err := AssessGlossaryCompatibility(root, locale, oldSHA, c)
	if err != nil || currentEdge == frozenEdge {
		t.Fatal("fixture requires distinct current and frozen inventories", err)
	}
	futureSnapshot(t, root, c, next)
	recordQualityCheckRatings(t, root, c, next, previous, "A", []string{"lesson/1"})
	final, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: next, PreviousSnapshotID: previous})
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range final.Units {
		if len(u.CompatibilityChain) != 0 {
			t.Fatal("fixture must inherit compatibility authority through the frozen predecessor")
		}
	}
	if err := CheckGlossaryCompatibilityEvidence(root, locale, currentEdge, c); err != nil {
		t.Fatal("pre-promotion compatibility", err)
	}
	if plan, err := PromoteRetranslation(root, c, RetranslationPromoteOptions{Locale: locale, SnapshotID: next, Apply: true}); err != nil || plan.ChangedCount != 1 || plan.UnchangedCount != 2 {
		t.Fatal("promotion apply", err)
	}
	if err := CheckGlossaryCompatibilityEvidence(root, locale, currentEdge, c); err == nil || !strings.Contains(err.Error(), "context exact-set is stale") {
		t.Fatal("promotion must change the full current context world", err)
	}
	paths, err := filepath.Glob(filepath.Join(root, "locales", locale, "candidates/.promotion-*.json"))
	if err != nil || len(paths) != 1 {
		t.Fatal("one native receipt required", err)
	}
	path, _ := filepath.Rel(root, paths[0])
	path = filepath.ToSlash(path)
	proof, err := verifyTargetSuccessor(root, path, c)
	if err != nil {
		t.Fatal("frozen event lost protected-input proof after its own promotion", err)
	}
	if d, err := DiagnoseQualityCheckAuthorization(root, c, locale, next); err != nil || !d.CanonicalAuthorized {
		t.Fatal("current canonical authorization", err)
	}
	before, _ := readCompatibilityFile(root, path)
	for _, mode := range []string{"proof-input", "old-bytes", "old-sha"} {
		t.Run(mode, func(t *testing.T) {
			var bad TargetSuccessorEvidence
			if err := json.Unmarshal(before, &bad); err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "proof-input":
				found := false
				for i, ref := range bad.ProofInputs {
					if ref.Path == filepath.ToSlash(qualityCheckFinalizationPath("", locale, previous)) {
						bad.ProofInputs[i].SHA256 = sum([]byte("changed frozen predecessor"))
						found = true
					}
				}
				if !found {
					t.Fatal("receipt must bind the ancestor finalization")
				}
			case "old-bytes":
				bad.Units[0].OldBytes += "changed"
			case "old-sha":
				bad.Units[0].OldSHA = sum([]byte("changed old target"))
			}
			// Reach the dependency/old-world checks, beyond outer self identity.
			bad.Identity = successorIdentity(bad)
			badPath, err := successorPath(&bad)
			if err != nil {
				t.Fatal(err)
			}
			writeSnapshotSource(t, root, badPath, append(mustJSON(bad), '\n'))
			defer os.Remove(filepath.Join(root, badPath)) // synthetic extra receipt only
			if _, err := verifyTargetSuccessor(root, badPath, c); err == nil {
				t.Fatal("changed receipt authority accepted", mode)
			}
		})
	}
	for _, name := range []string{frozenEdge, proof.evidence.Units[1].Candidate.Path, "data/retranslation-runs/zh-CN/codex-zh-CN-001/inputs/lesson-2.article"} {
		b, err := readCompatibilityFile(root, name)
		if err != nil {
			t.Fatal(err)
		}
		for _, missing := range []bool{false, true} {
			if missing {
				if err := os.Remove(filepath.Join(root, name)); err != nil {
					t.Fatal(err)
				}
			} else {
				writeSnapshotSource(t, root, name, append(bytes.Clone(b), ' '))
			}
			if _, err := verifyTargetSuccessor(root, path, c); err == nil {
				t.Fatal("changed/missing frozen evidence accepted", name)
			}
			writeSnapshotSource(t, root, name, b)
		}
	}
	if after, _ := readCompatibilityFile(root, path); !bytes.Equal(before, after) {
		t.Fatal("reader rewrote immutable receipt")
	}
	if !reflect.DeepEqual(proof.evidence.Membership, []string{"lesson/1", "lesson/2", "lesson/3"}) {
		t.Fatal("frozen membership changed")
	}
	latest, err := selectLatestRetranslationUnits(root, c, locale)
	if err != nil {
		t.Fatal(err)
	}
	u, err := c.Unit("lesson/2")
	if err != nil {
		t.Fatal(err)
	}
	choice := latest.selectedByID[u.ID]
	input, err := readCompatibilityFile(root, "data/retranslation-runs/"+locale+"/"+choice.batchID+"/"+choice.manifest.InputPath)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := readCompatibilityFile(root, proof.evidence.Units[1].Candidate.Path)
	if err != nil {
		t.Fatal(err)
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		t.Fatal(err)
	}
	ordinary, err := prepareTranslationUnitInput(u, g)
	if err != nil || bytes.Equal(input, []byte(ordinary.Text)) {
		t.Fatal("unchanged carried Unit must require historical protection", err)
	}
	currentBytes, err := readCompatibilityFile(root, currentEdge)
	if err != nil {
		t.Fatal(err)
	}
	for _, refs := range []map[string]string{{}, {currentEdge: sum(currentBytes)}} {
		foreign := *proof.compatibility
		foreign.historicalEvidenceRefs = refs
		if _, err := compatibleHistoricalProtectedInput(root, c, locale, u, choice.manifest, input, candidate, &foreign); err == nil {
			t.Fatal("unbound/current reassessment evidence authorized historical input")
		}
	}
	currentGlossary, err := readCompatibilityFile(root, "locales/"+locale+"/glossary.yaml")
	if err != nil {
		t.Fatal(err)
	}
	compatibilityChange(t, root, string(currentGlossary)+"\nforbidden:\n  - 新批次使用\n", "affected-current-language")
	if _, err := verifyTargetSuccessor(root, path, c); err != nil {
		t.Fatal("current language changed the frozen event", err)
	}
	if d, err := DiagnoseQualityCheckAuthorization(root, c, locale, next); err == nil && d.CanonicalAuthorized {
		t.Fatal("frozen event bypassed current language authorization")
	}
}
