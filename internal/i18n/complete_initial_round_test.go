package i18n

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCompleteInitialTourRound(t *testing.T) {
	const locale, snapshotID = "zh-CN", "complete-initial"
	root := t.TempDir()
	copyBundleAuthority(t, root, translationUnitGenerationAuthorityPaths)
	copyBundleAuthority(t, root, qualityCheckReviewerAuthorityPaths)
	copyTestLanguageAuditMachineAuthority(t, root)
	writeRetranslationTestGlossary(t, root)
	recordSyntheticUnifiedReview(t, root, "complete-initial-glossary")
	c := retranslationTestCatalog(103)
	c.Examples = retranslationTestExampleCatalog(19).Examples
	materializeSnapshotSources(t, root, c)
	pageIDs := make([]string, 0, len(c.Pages))
	for _, page := range c.Pages {
		pageIDs = append(pageIDs, page.ID)
	}
	for _, bad := range [][]string{pageIDs[:102], append(slices.Clone(pageIDs[:102]), pageIDs[0]), append(slices.Clone(pageIDs[:102]), c.Examples[0].ID)} {
		o := RetranslationExportOptions{Locale: locale, UnitKind: UnitKindPage, UnitIDs: bad, CompleteInitial: true}
		if _, err := ExportRetranslationBatch(root, c, o); err == nil || !strings.Contains(err.Error(), "complete eligible") {
			t.Fatalf("inexact explicit scope: %v", err)
		}
	}
	for _, kind := range []UnitKind{UnitKindPage, UnitKindExample} {
		options := RetranslationExportOptions{Locale: locale, UnitKind: kind, CompleteInitial: true}
		want := 19
		if kind == UnitKindPage {
			want = 103
			options.UnitIDs = slices.Clone(pageIDs)
			slices.Reverse(options.UnitIDs)
		}
		batch, err := ExportRetranslationBatch(root, c, options)
		if err != nil || batch.UnitCount != want || batch.UnitKind != kind {
			t.Fatalf("export %s: %+v, %v", kind, batch, err)
		}
		if kind == UnitKindPage && !slices.Equal(batch.UnitIDs, pageIDs) {
			t.Fatal("explicit first-round IDs changed canonical order")
		}
		bundle, m, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: locale, BatchID: batch.BatchID})
		if err != nil || len(m.ExpectedOutputs) != want {
			t.Fatalf("Generation Bundle %s: %v", kind, err)
		}
		stage := t.TempDir()
		writeGenerationFixtureOutputs(t, root, batch.BatchID, stage, m)
		if kind == UnitKindPage {
			extra := filepath.Join(stage, "extra.article")
			if err := os.WriteFile(extra, []byte("extra\n"), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := ImportGenerationOutputDirectory(root, c, bundle, "codex", FormalGenerationModel, stage); err == nil {
				t.Fatal("unexpected staging member was imported")
			}
			if err := os.Remove(extra); err != nil {
				t.Fatal(err)
			}
		} else {
			for _, output := range m.ExpectedOutputs {
				path := filepath.Join(stage, filepath.Base(output.BundlePath))
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(strings.Replace(string(data), "Translate this comment.", "这是示例注释。", 1)), 0600); err != nil {
					t.Fatal(err)
				}
			}
		}
		if _, err := ImportGenerationOutputDirectory(root, c, bundle, "codex", FormalGenerationModel, stage); err != nil {
			t.Fatal(err)
		}
		process, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: locale, BatchID: batch.BatchID})
		if err != nil || process.RestorePassed != want || process.ValidationPassed != want {
			t.Fatalf("process %s: %+v, %v", kind, process, err)
		}
	}
	snapshot, _, err := CreateQualityCheckCandidateSnapshot(root, c, QualityCheckSnapshotOptions{Locale: locale, SnapshotID: snapshotID})
	if err != nil || snapshot.PageCount != 103 || snapshot.ExampleCount != 19 {
		t.Fatalf("full Snapshot: %+v, %v", snapshot, err)
	}
	const reviewer = "synthetic-independent-reviewer"
	o := QualityCheckReviewerBundleOptions{Locale: locale, SnapshotID: snapshotID}
	if _, _, err := ExportQualityCheckReviewerBundle(root, c, QualityCheckReviewerBundleOptions{Locale: locale, SnapshotID: snapshotID, StartIndex: 104}); err == nil {
		t.Fatal("Example exported before complete Page QC")
	}
	for _, kind := range []UnitKind{UnitKindPage, UnitKindExample} {
		zip, m, err := ExportQualityCheckReviewerBundle(root, c, o)
		want := 19
		if kind == UnitKindPage {
			want = 103
		}
		if err != nil || m.UnitCount != want || m.WorkingSetKind != kind {
			t.Fatalf("Reviewer Bundle %s: %+v, %v", kind, m, err)
		}
		if kind == UnitKindExample {
			// Exercise the alternative homogeneous recording entry point.
			r, err := RecordQualityCheckResultBatch(root, c, QualityCheckRecordBatchOptions{
				Locale: locale, SnapshotID: snapshotID, ReviewerSession: reviewer, ReviewerBundle: zip, Rating: "A",
			})
			if err != nil || r.RecordedCount != want {
				t.Fatalf("Example record-batch: %+v, %v", r, err)
			}
			continue
		}
		judgments := make([]QualityCheckJudgment, 0, want)
		for _, id := range pageIDs {
			judgments = append(judgments, QualityCheckJudgment{UnitID: id, Rating: "A"})
		}
		record := QualityCheckRecordJudgmentsOptions{Locale: locale, SnapshotID: snapshotID, ReviewerSession: reviewer, ReviewerBundle: zip}
		for _, bad := range [][]QualityCheckJudgment{
			judgments[:102],
			append(slices.Clone(judgments[:102]), judgments[0]),
			append(slices.Clone(judgments[:102]), QualityCheckJudgment{UnitID: c.Examples[0].ID, Rating: "A"}),
		} {
			record.Judgments = bad
			if _, err := RecordQualityCheckJudgments(root, c, record); err == nil || !strings.Contains(err.Error(), "exact Reviewer Bundle") {
				t.Fatalf("inexact judgments: %v", err)
			}
		}
		judgments[0].Rating, judgments[0].Finding = "B", "synthetic finding"
		record.Judgments = judgments
		r, err := RecordQualityCheckJudgments(root, c, record)
		if err != nil || r.RecordedCount != want {
			t.Fatalf("Page record: %+v, %v", r, err)
		}
		if _, err := VerifyCurrentQualityCheckReviewerBundle(root, c, zip); err == nil {
			t.Fatal("recorded Page ZIP remains current")
		}
	}
	finalize := QualityCheckFinalizeOptions{Locale: locale, SnapshotID: snapshotID}
	if _, _, err := FinalizeQualityCheck(root, c, finalize); err == nil {
		t.Fatal("non-A Snapshot finalized")
	}
	// Replay the same synthetic judgments with all A to isolate finalization's
	// successful complete-scope path. This removal is in the test sandbox only.
	if err := os.Remove(qualityCheckResultsPath(root, locale, snapshotID)); err != nil {
		t.Fatal(err)
	}
	for _, count := range []int{103, 19} {
		zip, _, err := ExportQualityCheckReviewerBundle(root, c, o)
		if err != nil {
			t.Fatal(err)
		}
		r, err := RecordQualityCheckResultBatch(root, c, QualityCheckRecordBatchOptions{
			Locale: locale, SnapshotID: snapshotID, ReviewerSession: reviewer, ReviewerBundle: zip, Rating: "A",
		})
		if err != nil || r.RecordedCount != count {
			t.Fatalf("all-A record: %+v, %v", r, err)
		}
	}
	if m, _, err := FinalizeQualityCheck(root, c, finalize); err != nil || len(m.Units) != 122 {
		t.Fatalf("complete A-only finalization: %+v, %v", m, err)
	}
}

func TestCompleteInitialAutomaticAndRegisteredExport(t *testing.T) {
	const locale = "zh-CN"
	for _, kind := range []string{"native", "registered-automatic", "registered-adopted", "registered-explicit"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			writeRetranslationTestGlossary(t, root)
			recordSyntheticUnifiedReview(t, root, "complete-scope-glossary")
			c := retranslationTestCatalog(103)
			options := RetranslationExportOptions{Locale: locale, CompleteInitial: true}
			want := 103
			if kind != "native" {
				c = retranslationTestExampleCatalog(1)
				d := TranslationPackageDescriptor{ID: "learn-docs-v1", AuthoritySHA256: sum([]byte("synthetic registered source authority")), Membership: &TranslationPackageMembership{}}
				want = 51
				for i := 1; i <= want; i++ {
					id := fmt.Sprintf("page/%02d", i)
					path := id + ".xml"
					source := []byte("<card><heading>Read</heading><message>Read the page.</message></card>\n")
					d.Units = append(d.Units, AdaptedTranslationUnit{
						Unit:        TranslationUnit{ID: id, Kind: UnitKindPage, SourcePath: path, Source: source, SourceSHA256: sum(source)},
						Adapter:     futureCardAdapter{source: futureCard{Heading: "Read", Message: "Read the page."}},
						StableIndex: i, Route: "/" + id, WorkingSet: fmt.Sprintf("page-batch-%d", (i-1)/30+1), WorkingSetLimit: 30,
					})
					writeSnapshotSource(t, root, path, source)
				}
				legacy := []TranslationPackageDescriptor{
					{ID: d.ID, AuthoritySHA256: sum([]byte("synthetic original Learn/Docs")), Units: d.Units[:49]},
					{ID: "docs-entry-v1", AuthoritySHA256: sum([]byte("synthetic Docs entries")), Units: d.Units[49:]},
				}
				for _, predecessor := range legacy {
					d.Membership.Predecessors = append(d.Membership.Predecessors, TranslationPackagePredecessor{ID: predecessor.ID, AuthoritySHA256: predecessor.AuthoritySHA256})
				}
				declaration := mustJSON(d.Membership)
				const path = "fixtures/initial-membership.json"
				writeSnapshotSource(t, root, path, declaration)
				d.Membership.References = []GlossaryArchiveReference{{Path: path, SHA256: sum(declaration)}}
				c.HistoricalTranslationPackages = legacy
				if kind == "registered-adopted" {
					// Adopted current descriptors have no composition metadata.
					d.Membership = nil
				}
				if err := c.RegisterTranslationPackage(d); err != nil {
					t.Fatal(err)
				}
				if err := c.UseTranslationPackage(d.ID); err != nil {
					t.Fatal(err)
				}
				if example, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: locale, UnitKind: UnitKindExample, CompleteInitial: true}); err != nil || !example.AllExported || example.UnitCount != 0 {
					t.Fatalf("foreign Example in registered plan: %+v, %v", example, err)
				}
				planned, complete, err := PlanInitialRetranslationPages(root, c, locale)
				if err != nil || !complete || !slices.Equal(planned, c.TranslationScope) {
					t.Fatalf("initial plan: complete=%t units=%d error=%v", complete, len(planned), err)
				}
				if kind == "registered-adopted" {
					history, err := projectHistoricalPackage(c, legacy[0])
					if err != nil || history.completeInitialInventory() {
						t.Fatalf("historical package admitted as current: %v", err)
					}
					subset := *c
					subset.TranslationScope = subset.TranslationScope[:30]
					if subset.completeInitialInventory() {
						t.Fatal("partial descriptor admitted as complete")
					}
				}
				if kind == "registered-explicit" {
					options.UnitIDs = c.TranslationScope
				}
			}
			result, err := ExportRetranslationBatch(root, c, options)
			if err != nil || result.UnitCount != want {
				t.Fatalf("export: %+v, %v", result, err)
			}
			if kind != "registered-automatic" && kind != "registered-adopted" {
				return
			}
			copyBundleAuthority(t, root, translationUnitGenerationAuthorityPaths)
			copyBundleAuthority(t, root, qualityCheckReviewerAuthorityPaths)
			copyTestLanguageAuditMachineAuthority(t, root)
			bundle, m, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: locale, BatchID: result.BatchID})
			if err != nil || len(m.ExpectedOutputs) != want {
				t.Fatalf("Generation Bundle: %v", err)
			}
			stage := t.TempDir()
			writeGenerationFixtureOutputs(t, root, result.BatchID, stage, m)
			if _, err := ImportGenerationOutputDirectory(root, c, bundle, "codex", FormalGenerationModel, stage); err != nil {
				t.Fatal(err)
			}
			process, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: locale, BatchID: result.BatchID})
			if err != nil || process.RestorePassed != want || process.ValidationPassed != want {
				t.Fatalf("registered process: %v", err)
			}
			const snapshotID = "registered-complete-initial"
			s, _, err := CreateQualityCheckCandidateSnapshot(root, c, QualityCheckSnapshotOptions{Locale: locale, SnapshotID: snapshotID, ContentPackage: "learn-docs-v1"})
			if err != nil || s.UnitCount != want {
				t.Fatalf("registered full Snapshot: %v", err)
			}
			zip, review, err := ExportQualityCheckReviewerBundle(root, c, QualityCheckReviewerBundleOptions{Locale: locale, SnapshotID: snapshotID})
			if err != nil || review.UnitCount != want {
				t.Fatalf("registered reviewer scope: %d, %v", review.UnitCount, err)
			}
			recorded, err := RecordQualityCheckResults(root, c, QualityCheckRecordOptions{
				Locale: locale, SnapshotID: snapshotID, UnitIDs: result.UnitIDs, ReviewerSession: "synthetic-independent-reviewer", ReviewerBundle: zip, Rating: "A",
			})
			if err != nil || recorded.RecordedCount != want {
				t.Fatalf("registered exact judgments: %v", err)
			}
			if final, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: snapshotID}); err != nil || len(final.Units) != want {
				t.Fatalf("registered A-only finalization: %v", err)
			}
		})
	}
}

func TestCompleteInitialTourCanonicalSourceSize(t *testing.T) {
	c, err := BuildSourceCatalog(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	total, pages, examples, err := LocaleWorkflowUnitCounts(c)
	if err != nil || total != 122 || pages != 103 || examples != 19 {
		t.Fatalf("canonical Tour inventory: %d/%d/%d, %v", total, pages, examples, err)
	}
	size := 0
	protectedSize := 0
	glossary, err := LoadGlossary(repoRoot(t), "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range c.Pages {
		size += len(p.Source)
		u, err := c.Unit(p.ID)
		if err != nil {
			t.Fatal(err)
		}
		input, err := prepareTranslationUnitInput(u, glossary)
		if err != nil {
			t.Fatal(err)
		}
		protectedSize += len(canonicalizeRetranslationArtifactEOF([]byte(input.Text)))
	}
	t.Logf("Tour: %d Pages, projected source %d bytes, protected inputs %d bytes", pages, size, protectedSize)
}
