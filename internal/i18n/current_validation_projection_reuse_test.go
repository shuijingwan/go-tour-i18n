package i18n

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestCurrentValidationProjectionBoundHistoricalProof(t *testing.T) {
	root, c, options, _ := currentValidationFixture(t)
	r, _, err := InspectCurrentValidationReopen(root, c, options)
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyCurrentValidationReopen(root, c, r, false); err != nil {
		t.Fatal(err)
	}
	assessment, err := decodeCurrentValidationAssessment(r.CurrentValidation)
	if err != nil || assessment.Ready() || assessment.Affected != 9 {
		t.Fatal("original A must not become current authorization", err)
	}
	// Differential comparison with the unchanged canonical historical reader.
	eager := currentValidationPredecessorEvaluation(root, c, options.Locale)
	wantSnapshot, wantResults, err := eager.loadEffectiveQualityCheckResults(options.PreviousSnapshotID, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	reused := currentValidationPredecessorEvaluation(root, c, options.Locale)
	reused.stats = &qualityCheckEvaluationStats{}
	if err := reused.materializeOriginalFinalization(&assessment.Historical); err != nil {
		t.Fatal(err)
	}
	gotSnapshot, gotResults, err := reused.loadEffectiveQualityCheckResults(options.PreviousSnapshotID, map[string]bool{})
	if err != nil || !reflect.DeepEqual(wantSnapshot, gotSnapshot) || !reflect.DeepEqual(wantResults, gotResults) || reused.stats.EffectiveCacheHits != 1 {
		t.Fatal("bound proof changed original-A materialization", err)
	}
	if len(gotResults) != 49 || assessment.Ready() {
		t.Fatal("historical A reused as current PASS")
	}
	for _, mutate := range []func(*HistoricalFinalizationIntegrity){
		func(p *HistoricalFinalizationIntegrity) { p.Finalization.Units = p.Finalization.Units[:48] },
		func(p *HistoricalFinalizationIntegrity) { p.Finalization.Units[0].Rating = "B" },
		func(p *HistoricalFinalizationIntegrity) { p.Finalization.Locale = "fr-FR" },
		func(p *HistoricalFinalizationIntegrity) { p.Finalization.Units[0].Snapshot.Attempt++ },
	} {
		var bad HistoricalFinalizationIntegrity
		if err := decodeStrictCourseSourceDescriptionReviewJSON(mustJSON(assessment.Historical), &bad); err != nil {
			t.Fatal(err)
		}
		mutate(&bad)
		if err := currentValidationPredecessorEvaluation(root, c, options.Locale).materializeOriginalFinalization(&bad); err == nil {
			t.Fatal("invalid original-A scope/identity accepted")
		}
	}
	current := newQualityCheckEvaluation(root, options.Locale, c)
	if err := current.materializeOriginalFinalization(&assessment.Historical); err == nil {
		t.Fatal("current evaluation accepted historical-only materialization")
	}
	// Materialization is invocation-local. The existing final guard still
	// verifies ALL frozen refs, including unselected QC evidence. Preserve size
	// and mtime to prove that metadata alone cannot authorize the reuse.
	path := assessment.Historical.Finalization.QCResults[0].Path
	full := filepath.Join(root, path)
	before, err := os.ReadFile(full)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(full)
	if err != nil {
		t.Fatal(err)
	}
	bad := bytes.Clone(before)
	bad[len(bad)/2] ^= 1
	writeSnapshotSource(t, root, path, bad)
	if err := os.Chtimes(full, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if err := verifyCurrentValidationReopen(root, c, r, false); err == nil {
		t.Fatal("final frozen authority recheck lost same-size/mtime QC tamper")
	}
	writeSnapshotSource(t, root, path, before)
	if err := verifyCurrentValidationReopen(root, c, r, false); err != nil {
		t.Fatal("unchanged frozen authority rejected", err)
	}
	if len(currentValidationPredecessorEvaluation(root, c, options.Locale).effective) != 0 {
		t.Fatal("materialization survived into another invocation")
	}
	t.Log("exact original-A differential PASS; current assessment remains not Ready; original-only scope and fresh all-reference final guard retained")
}

func TestQC023SealedMachinePredecessorFacts(t *testing.T) {
	const locale, snapshotID = "zh-CN", "learn-docs-v1-qc-023"
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	r, err := readCurrentQualityCheckSurfaceReopen(repo, nil, locale, "zh-CN-learn-docs-qc023-language-audit-current-validation")
	if err != nil {
		t.Fatal(err)
	}
	a, err := decodeCurrentValidationAssessment(r.CurrentValidation)
	if err != nil {
		t.Fatal(err)
	}
	proof := &a.Historical
	unit := proof.Finalization.Units[2].Snapshot
	receiptRef := *unit.RepresentationReconciliation
	receipt, err := readMachineReceipt(repo, receiptRef)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(receipt.Units, func(row RepresentationMachineUnit) bool { return row.Replacement.CurrentUnitID == unit.UnitID })
	if i < 0 {
		t.Fatal("missing Index 3 receipt row")
	}
	row := receipt.Units[i]
	machine := &machineSelection{receipt: receipt, unit: row, ref: receiptRef}
	root := t.TempDir()
	copyFile := func(path string) []byte {
		t.Helper()
		b, err := readCompatibilityFile(repo, path)
		if err != nil {
			t.Fatal(err)
		}
		writeSnapshotSource(t, root, path, b)
		return b
	}
	for _, ref := range machineRecordedAuthorityReferences(machine) {
		copyFile(ref.Path)
	}
	for _, ref := range receipt.QCInputs {
		copyFile(ref.Path)
	}
	copyFile(proof.Finalization.SnapshotManifestPath)
	copyFile(row.Predecessor.CandidatePath)
	copyFile(row.Predecessor.ValidationPath)
	glossary, err := glossaryArchivePath(locale, receipt.GlossarySHA256)
	if err != nil {
		t.Fatal(err)
	}
	copyFile(glossary)
	evidence, err := readOrdinarySnapshotUnitRepositoryEvidence(root, locale, row.Predecessor)
	if err != nil {
		t.Fatal(err)
	}
	copyFile(filepath.ToSlash(filepath.Join("data/retranslation-runs", locale, row.Predecessor.SelectedBatchID, evidence.record.InputPath)))
	source := copyFile(unit.SourcePath)
	raw := copyFile(row.CurrentRaw.Path)
	strict := errors.New("native machine resolver required")
	current := &Catalog{ReplacementResolver: func(string, *Catalog, GlossaryArchiveReference) (*TranslationUnitReplacementResolution, error) {
		return nil, strict
	}}
	// A different live descriptor cannot stand in for the frozen 51-Page
	// scope. This fact reader binds that scope using the verified original A.
	if err := current.RegisterTranslationPackage(TranslationPackageDescriptor{
		ID: receipt.Options.Package, AuthoritySHA256: sum([]byte("evolved fixture package")),
		Units: []AdaptedTranslationUnit{{
			Unit:    TranslationUnit{ID: unit.UnitID, Kind: unit.UnitKind, SourcePath: unit.SourcePath, SourceSHA256: unit.SourceSHA256, Source: source},
			Adapter: projectionTestAdapter{}, StableIndex: 1, Route: "/fixture",
		}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := current.UseTranslationPackage(receipt.Options.Package); err != nil {
		t.Fatal(err)
	}
	e := currentValidationPredecessorEvaluation(root, current, locale)
	if err := e.materializeOriginalFinalization(proof); err != nil {
		t.Fatal(err)
	}
	got, err := e.readSealedMachinePredecessor(snapshotID, unit, raw)
	if err != nil || got == nil || sum(got.candidate) != unit.CandidateSHA256 || got.machine.ctx.resolution != nil {
		t.Fatal("sealed Index 3 facts did not survive Catalog evolution", err)
	}
	if got, err := e.readSealedMachinePredecessor(snapshotID, unit, []byte("different archived response")); err != nil || got != nil {
		t.Fatal("different archive was admitted as an ordinary machine baseline", err)
	}
	if _, err := e.readSnapshotUnitRepositoryEvidence(snapshotID, unit); !errors.Is(err, strict) {
		t.Fatal("native decoder lookup must still call the strict resolver", err)
	}
	wrongUnit := unit
	wrongUnit.Attempt++
	if _, err := e.readSealedMachinePredecessor(snapshotID, wrongUnit, raw); err == nil {
		t.Fatal("different selected attempt admitted by sealed facts")
	}
	incomplete := *proof
	incomplete.References = slices.DeleteFunc(slices.Clone(proof.References), func(ref GlossaryArchiveReference) bool { return ref == row.OriginalRaw })
	if err := e.materializeOriginalFinalization(&incomplete); err != nil {
		t.Fatal(err)
	}
	if _, err := e.readSealedMachinePredecessor(snapshotID, unit, raw); err == nil {
		t.Fatal("missing original raw reference admitted")
	}
	if err := e.materializeOriginalFinalization(proof); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{receiptRef.Path, row.OriginalRaw.Path, unit.CandidatePath, unit.ValidationPath, unit.SourcePath} {
		t.Run(filepath.Base(path), func(t *testing.T) {
			writeSnapshotSource(t, root, path, []byte("tampered"))
			defer copyFile(path)
			if _, err := e.readSealedMachinePredecessor(snapshotID, unit, raw); err == nil {
				t.Fatal("tampered historical dependency admitted")
			}
			if err := os.Remove(filepath.Join(root, path)); err != nil {
				t.Fatal(err)
			}
			if _, err := e.readSealedMachinePredecessor(snapshotID, unit, raw); err == nil {
				t.Fatal("missing historical dependency admitted")
			}
		})
	}
}
