package sitecontent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestOrdinaryRevisionLifecycle(t *testing.T) {
	for _, scenario := range []string{"new-locale", "representation-successor"} {
		t.Run(scenario, func(t *testing.T) {
			defer contentidentity.BeginMemoization()()
			root, old, current, frozen := replacementPageFixtureSize(t, 2, 1, nil)
			const locale = "en-GB"
			englishCompatibilityLocale(t, root)
			catalog := current
			if scenario == "representation-successor" {
				catalog = old
			}
			generate := func(ids []string, previous, reopen, before, after string) string {
				t.Helper()
				e, err := i18n.ExportRetranslationBatch(root, catalog, i18n.RetranslationExportOptions{Locale: locale, Generator: i18n.RetranslationGeneratorChatGPT,
					UnitIDs: ids, UnitKind: i18n.UnitKindPage, AllowReexport: previous != "", PreviousSnapshotID: previous, SurfaceReopenID: reopen})
				if err != nil {
					t.Fatal("export", previous, err)
				}
				b, m, err := i18n.ExportTranslationUnitGenerationBundle(root, catalog, i18n.GenerationBundleOptions{Locale: locale, BatchID: e.BatchID})
				if err != nil || len(m.ExpectedOutputs) != len(ids) {
					t.Fatal("bundle", e.BatchID, err)
				}
				files, err := i18n.ReadTransportBundle(b, 8192, 64<<20)
				if err != nil {
					t.Fatal(err)
				}
				outputs := map[string][]byte{}
				for _, out := range m.ExpectedOutputs {
					if !slices.Contains(ids, out.UnitID) || outputs[out.UnitID] != nil {
						t.Fatal("revision scope changed", m.ExpectedOutputs)
					}
					dir := "formal/inputs/"
					if previous != "" {
						dir = "formal/protected-candidates/"
					}
					raw := files[dir+filepath.Base(out.BundlePath)]
					if before != "" {
						if !bytes.Contains(raw, []byte(before)) {
							t.Fatal("previous editable text missing", before)
						}
						raw = bytes.Replace(raw, []byte(before), []byte(after), 1)
					}
					outputs[out.UnitID] = raw
				}
				surfaceImport(t, root, catalog, b, outputs)
				if r, err := i18n.ProcessRetranslationBatch(root, catalog, i18n.RetranslationProcessOptions{Locale: locale, BatchID: e.BatchID}); err != nil || r.ValidationPassed != len(ids) {
					t.Fatal("restore and validation", r, err)
				}
				return e.BatchID
			}
			snapshot := func(id, previous string, batch string) *i18n.QualityCheckSnapshotManifest {
				t.Helper()
				s, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, catalog, i18n.QualityCheckSnapshotOptions{Locale: locale, SnapshotID: id, ContentPackage: frozen.Package})
				if err != nil || s.UnitCount != 2 || s.Units[1].SelectedBatchID != batch {
					t.Fatal("Snapshot", id, s, err)
				}
				if previous != "" {
					scope, err := i18n.BuildQualityCheckScope(root, catalog, i18n.QualityCheckScopeOptions{Locale: locale, SnapshotID: id, PreviousSnapshotID: previous})
					if err != nil || scope.CarryForwardCount != 1 || scope.PendingCount != 1 || scope.Pending[0].UnitID != s.Units[1].UnitID || scope.Pending[0].RequiredAction != i18n.QualityCheckActionRequired {
						t.Fatal("expected one carried A and one pending re-QC", scope, err)
					}
					if _, _, err := i18n.ExportQualityCheckReviewerBundle(root, catalog, i18n.QualityCheckReviewerBundleOptions{Locale: locale, SnapshotID: id, PreviousSnapshotID: previous}); err != nil {
						t.Fatal("Reviewer Bundle", err)
					}
				}
				return s
			}
			record := func(s, previous, unit, rating, finding string) {
				t.Helper()
				if _, err := i18n.RecordQualityCheckResults(root, catalog, i18n.QualityCheckRecordOptions{Locale: locale, SnapshotID: s, PreviousSnapshotID: previous,
					ReviewerSession: "synthetic-independent-reviewer", UnitIDs: []string{unit}, Rating: rating, Finding: finding}); err != nil {
					t.Fatal("QC", s, err)
				}
			}
			initial := snapshot("qc-initial", "", generate(catalog.TranslationScope, "", "", "", ""))
			keep, revise := initial.Units[0], initial.Units[1].UnitID
			record(initial.SnapshotID, "", keep.UnitID, "A", "")
			const finding = "Improve the exact synthetic teaching text."
			record(initial.SnapshotID, "", revise, "B", finding)
			previous, text := initial.SnapshotID, "Page"
			if scenario == "representation-successor" {
				catalog = current
				revise = current.TranslationScope[1]
				history := freezeReplacementFixture(t, root, frozen)
				mapping, err := resolvePageReplacements(root, current, history)
				if err != nil {
					t.Fatal(err)
				}
				proof := i18n.RepresentationNecessityProof{Reason: "protected-natural-language-unrepresentable", Units: []i18n.RepresentationNecessityUnit{
					{Replacement: mapping.Units[initial.Units[1].UnitID], Rating: "B", FindingSHA256: digest([]byte(finding))}}}
				data, err := json.Marshal(proof)
				if err != nil {
					t.Fatal(err)
				}
				writeFixture(t, root, "fixture-proof.json", data)
				if _, _, err := i18n.RecordQualityCheckSurfaceReopen(root, catalog, i18n.QualityCheckSurfaceReopenOptions{AuthoritySource: "quality-check", Locale: locale,
					PreviousSnapshotID: previous, ReopenID: "fixture-representation", UnitIDs: []string{revise}, PreviousRating: "B", Finding: finding, HistoricalDocuments: history,
					RepresentationProof: i18n.GlossaryArchiveReference{Path: "fixture-proof.json", SHA256: digest(data)}}); err != nil {
					t.Fatal("representation authority", err)
				}
				b := generate([]string{revise}, previous, "fixture-representation", text, "Successor")
				s := snapshot("qc-representation", previous, b)
				record(s.SnapshotID, previous, revise, "B", "Refine the synthetic successor title.")
				previous, text = s.SnapshotID, "Successor"
			}
			var final *i18n.QualityCheckFinalization
			for i, next := range []string{"Edited", "Final"} {
				id := fmt.Sprintf("qc-ordinary-%d", i+1)
				b := generate([]string{revise}, previous, "", text, next)
				s := snapshot(id, previous, b)
				if s.Units[0] != keep {
					t.Fatal("unrelated candidate changed")
				}
				rating, note := "B", "Refine the revised synthetic title."
				if i == 1 {
					rating, note = "A", ""
				}
				record(id, previous, revise, rating, note)
				f, _, err := i18n.FinalizeQualityCheck(root, catalog, i18n.QualityCheckFinalizeOptions{Locale: locale, SnapshotID: id, PreviousSnapshotID: previous})
				if i == 0 && err == nil || i == 1 && err != nil {
					t.Fatal("A-only finalization", rating, f, err)
				}
				previous, text, final = id, next, f
			}
			if len(final.Units) != 2 || final.Units[0].SourceSnapshotID != initial.SnapshotID || final.Units[1].SourceSnapshotID != previous {
				t.Fatal("finalization lost exact Reviewer lineage", final)
			}
			closure, files, err := BuildTranslationPackageClosure(root, catalog, locale, frozen.Package, previous)
			if err != nil || len(files) != 2 || len(closure.Files) != 2 {
				t.Fatal("package closure", closure, err)
			}
			path := workflowPath(locale, frozen.Package, "closure", closure.Identity)
			if err := saveImmutable(root, path, closure); err != nil {
				t.Fatal(err)
			}
			ref, err := ReferenceFile(root, path)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := CheckTranslationPackageClosure(root, catalog, ref); err != nil {
				t.Fatal("closure currentness", err)
			}
			p := final.Units[1].Snapshot.CandidatePath
			b, err := readRegular(root, p)
			if err != nil {
				t.Fatal(err)
			}
			writeFixture(t, root, p, append(b, ' '))
			if _, _, err := CheckTranslationPackageClosure(root, catalog, ref); err == nil {
				t.Fatal("closure accepted candidate tamper")
			}
		})
	}
}
