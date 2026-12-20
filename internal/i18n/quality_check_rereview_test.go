package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestFullRereviewMachineBaselineAndTwoSuccessors(t *testing.T) {
	root, c, ids, accepted := frozenCardFinalizedFixture(t, "rereview-cards")
	copyBundleAuthority(t, root, qualityCheckReviewerAuthorityPaths)
	s, _, err := CreateQualityCheckCandidateSnapshot(root, c, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "engineering-rereview", PreviousSnapshotID: accepted, FullRereview: true})
	if err != nil {
		t.Fatal(err)
	}
	preflight, err := BuildQualityCheckPreflight(root, c, QualityCheckPreflightOptions{Locale: "zh-CN", SnapshotID: s.SnapshotID, FullRereview: true})
	if err != nil || preflight.CarryForwardCount != 0 || preflight.QualityCheckRequiredCount != len(ids) {
		t.Fatalf("fresh scope: %+v %v", preflight, err)
	}
	if _, err := BuildQualityCheckScope(root, c, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: s.SnapshotID, PreviousSnapshotID: accepted}); err == nil {
		t.Fatal("historical language predecessor accepted for a fresh root")
	}
	for _, path := range []string{s.Units[0].CandidatePath, s.Units[0].ValidationPath, s.Units[0].SourcePath} {
		full := filepath.Join(root, path)
		original, err := os.ReadFile(full)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, append(bytes.Clone(original), ' '), 0644); err != nil {
			t.Fatal(err)
		}
		_, invalid := BuildQualityCheckScope(root, c, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: s.SnapshotID, FullRereview: true})
		if err := os.WriteFile(full, original, 0644); err != nil {
			t.Fatal(err)
		}
		if invalid == nil {
			t.Fatal("altered machine evidence accepted", path)
		}
	}
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: s.SnapshotID}); err == nil {
		t.Fatal("unreviewed full scope finalized")
	}
	if _, _, err := ExportQualityCheckReviewerBundle(root, c, QualityCheckReviewerBundleOptions{Locale: "zh-CN", SnapshotID: s.SnapshotID, Limit: 1}); err == nil {
		t.Fatal("partial first group exported")
	}
	bundle, m, err := ExportQualityCheckReviewerBundle(root, c, QualityCheckReviewerBundleOptions{Locale: "zh-CN", SnapshotID: s.SnapshotID, FullRereview: true})
	if err != nil || m.UnitCount != len(ids) {
		t.Fatalf("full working set: %+v %v", m, err)
	}
	if _, err := VerifyCurrentQualityCheckReviewerBundle(root, c, bundle, true); err != nil {
		t.Fatal(err)
	}
	o := QualityCheckRecordJudgmentsOptions{Locale: "zh-CN", SnapshotID: s.SnapshotID, ReviewerBundle: bundle, ReviewerSession: "engineering-fixture", FullRereview: true}
	for i, id := range ids {
		j := QualityCheckJudgment{UnitID: id, Rating: "A"}
		if i == 0 {
			j.Rating, j.Finding = "B", "Engineering fixture finding."
		}
		o.Judgments = append(o.Judgments, j)
	}
	withoutAuthorization := o
	withoutAuthorization.FullRereview = false
	if _, err := RecordQualityCheckJudgments(root, c, withoutAuthorization); err == nil {
		t.Fatal("first full rereview record without explicit authorization")
	}
	partial := o
	partial.Judgments = partial.Judgments[:1]
	if len(ids) > 1 {
		if _, err := RecordQualityCheckJudgments(root, c, partial); err == nil {
			t.Fatal("partial judgments accepted for exact working set")
		}
	}
	if _, err := RecordQualityCheckJudgments(root, c, o); err != nil {
		t.Fatal(err)
	}
	if _, err := RecordQualityCheckJudgments(root, c, o); err == nil {
		t.Fatal("duplicate judgments accepted")
	}
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: s.SnapshotID}); err == nil {
		t.Fatal("non-A full rereview finalized")
	}
	for i, next := range []string{"engineering-successor-1", "engineering-successor-2"} {
		previous := s.SnapshotID
		export, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: "zh-CN", Generator: RetranslationGeneratorChatGPT, UnitIDs: []string{ids[0]}, AllowReexport: true, PreviousSnapshotID: previous})
		if err != nil {
			t.Fatal(err)
		}
		generation, manifest, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: "zh-CN", BatchID: export.BatchID})
		if err != nil {
			t.Fatal(err)
		}
		_, files, err := readGenerationBundle(generation)
		if err != nil {
			t.Fatal(err)
		}
		raw := files["formal/protected-candidates/"+filepath.Base(manifest.ExpectedOutputs[0].BundlePath)]
		if i == 0 {
			raw = localizedAppleCardFixtureRevision(t, raw)
		} else {
			raw = bytes.Replace(raw, []byte("unique"), []byte("revised"), 1)
		}
		futureImport(t, root, c, generation, map[string][]byte{ids[0]: raw})
		if result, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: "zh-CN", BatchID: export.BatchID}); err != nil || result.ValidationPassed != 1 {
			t.Fatalf("fixture process: %+v %v", result, err)
		}
		s, _, err = CreateQualityCheckCandidateSnapshot(root, c, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: next, PreviousSnapshotID: previous})
		if err != nil {
			t.Fatal(err)
		}
		scope, err := BuildQualityCheckScope(root, c, QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: next, PreviousSnapshotID: previous})
		if err != nil || scope.CarryForwardCount != len(ids)-1 || scope.PendingCount != 1 || scope.Pending[0].UnitID != ids[0] {
			t.Fatalf("successor scope: %+v %v", scope, err)
		}
		for _, carry := range scope.CarryForward {
			if carry.FromSnapshotID != "engineering-rereview" {
				t.Fatalf("unexpected language predecessor: %+v", carry)
			}
		}
		bundle, m, err = ExportQualityCheckReviewerBundle(root, c, QualityCheckReviewerBundleOptions{Locale: "zh-CN", SnapshotID: next, PreviousSnapshotID: previous})
		if err != nil || m.UnitCount != 1 {
			t.Fatalf("successor working set: %+v %v", m, err)
		}
		j := QualityCheckJudgment{UnitID: ids[0], Rating: "A"}
		if i == 0 {
			j.Rating, j.Finding = "C", "Engineering fixture second finding."
		}
		if i == 0 {
			if _, err := RecordQualityCheckJudgments(root, c, QualityCheckRecordJudgmentsOptions{Locale: "zh-CN", SnapshotID: next, PreviousSnapshotID: previous, ReviewerSession: "engineering-fixture", ReviewerBundle: o.ReviewerBundle, Judgments: []QualityCheckJudgment{j}}); err == nil {
				t.Fatal("prior full Reviewer Bundle accepted for successor")
			}
		}
		if _, err := RecordQualityCheckJudgments(root, c, QualityCheckRecordJudgmentsOptions{Locale: "zh-CN", SnapshotID: next, PreviousSnapshotID: previous, ReviewerSession: "engineering-fixture", ReviewerBundle: bundle, Judgments: []QualityCheckJudgment{j}}); err != nil {
			t.Fatal(err)
		}
		if i == 1 {
			if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: next, PreviousSnapshotID: previous}); err != nil {
				t.Fatal(err)
			}
			a, path, err := EstablishCurrentTranslationAuthorization(root, c, "zh-CN", next)
			if err != nil {
				t.Fatal(err)
			}
			// A new presentation corpus still needs today's full Glossary Review.
			// The finalized Snapshot must retain its original frozen admission.
			for _, title := range []string{"First presentation update", "Second presentation update"} {
				corpus, err := LoadUnifiedGlossaryCorpus(root)
				if err != nil {
					t.Fatal(err)
				}
				corpus.Contributors[0].Contexts[0].Text = title
				corpus.Contributors[0].SourceSHA = ContributorIdentity(corpus.Contributors[0])
				corpus.Identity = CorpusIdentity(*corpus)
				writeSnapshotSource(t, root, GlossaryCorpusPath, mustJSON(corpus))
				if _, err := CheckCurrentTranslationAuthorization(root, c, path); err == nil {
					t.Fatal("missing current Unified Review accepted")
				}
				recordSyntheticUnifiedReview(t, root, "presentation-review-"+corpus.Identity[:12])
				if got, err := CheckCurrentTranslationAuthorization(root, c, path); err != nil || !got.Ready() || got.Identity != a.Identity {
					t.Fatal("finalized rereview cannot consume successor corpus", err)
				}
			}
			for _, ref := range []string{s.CurrentRevision.Baseline.Path, s.Units[0].SourcePath, s.Units[0].CandidatePath, s.Units[0].ValidationPath, a.Historical.Finalization.QCResults[0].Path} {
				original, err := readCompatibilityFile(root, ref)
				if err != nil {
					t.Fatal(err)
				}
				writeSnapshotSource(t, root, ref, append(bytes.Clone(original), ' '))
				_, invalid := CheckCurrentTranslationAuthorization(root, c, path)
				writeSnapshotSource(t, root, ref, original)
				if invalid == nil {
					t.Fatal("tampered source or history accepted", ref)
				}
			}
		}
	}
}
