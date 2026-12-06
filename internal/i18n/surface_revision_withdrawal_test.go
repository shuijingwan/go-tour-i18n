package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSurfaceWithdrawalExactSuccessor(t *testing.T) {
	const locale = "zh-CN"
	const originalBatch = "chatgpt-zh-CN-101"
	const successorBatch = "chatgpt-zh-CN-102"
	const reviewer = "synthetic-independent-reviewer"
	const snapshotID = "withdrawal-fixture"
	root, catalog, ids := futureContentFixtureSize(t, 9)
	catalog.TranslationPackages[0].AuthoritySHA256 = sum([]byte("synthetic frozen package"))
	pkg := catalog.TranslationPackages[0].ID
	checkpointGenerate(t, root, catalog, ids)
	for i := range catalog.Adapted {
		catalog.Adapted[i].WorkingSet, catalog.Adapted[i].WorkingSetLimit = "", 0
	}
	snapshot, _, err := CreateQualityCheckCandidateSnapshot(root, catalog, QualityCheckSnapshotOptions{
		Locale: locale, SnapshotID: snapshotID, ContentPackage: pkg,
	})
	if err != nil {
		t.Fatal(err)
	}
	futureRecord(t, root, catalog, snapshotID, "", "A", "", ids)
	if _, _, err := FinalizeQualityCheck(root, catalog, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: snapshotID}); err != nil {
		t.Fatal(err)
	}
	authority, options := aggregateSurfaceAuthorityFixture(t, root, catalog, snapshotID)
	surfaceBytes := []byte(`{"reviewer_session":"synthetic-independent-reviewer"}` + "\n")
	writeSnapshotSource(t, root, authority.Receipt.Path, surfaceBytes)
	authority.Receipt.SHA256 = sum(surfaceBytes)
	// The fixture supplies a role-separated immutable Surface assertion.
	authority.Evidence = authority.Receipt
	reopen, _, err := RecordQualityCheckSurfaceReopen(root, catalog, options)
	if err != nil {
		t.Fatal(err)
	}
	originalExport := RetranslationExportOptions{
		Locale: locale, BatchID: originalBatch, Generator: RetranslationGeneratorChatGPT,
		PreviousSnapshotID: snapshotID, SurfaceReopenID: reopen.ReopenID, AllowReexport: true, UnitIDs: ids,
	}
	if _, err := ExportRetranslationBatch(root, catalog, originalExport); err != nil {
		t.Fatal(err)
	}
	base := retranslationBranchPath(locale, originalBatch)
	manifestRef, err := successorReference(root, base+"/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	o := SurfaceRevisionWithdrawalOptions{Locale: locale, BatchID: originalBatch, ManifestSHA256: manifestRef.SHA256, SuccessorBatchID: successorBatch, Record: true}
	empty := ""
	withdrawn := snapshot.Units[0]
	evidence := SurfaceFindingWithdrawalEvidence{
		Locale: locale, ReviewID: reopen.SurfaceReviewID, ReviewerSession: reviewer,
		UnitID: withdrawn.UnitID, CandidateSHA256: withdrawn.CandidateSHA256,
		OriginalFindingSHA256: sum([]byte(reopen.findingForUnit(withdrawn.UnitID))),
		FindingDisposition:    "withdrawn-reviewer-error", ReplacementFinding: &empty,
	}
	setEvidence := func(e SurfaceFindingWithdrawalEvidence) {
		o.Evidence = append(mustJSON(e), '\n')
		o.EvidenceSHA256 = sum(o.Evidence)
	}
	setEvidence(evidence)
	wantIDs := ids[1:]
	newOptions := originalExport
	newOptions.BatchID = successorBatch
	newOptions.SurfaceReopenID = surfaceWithdrawalReopenPrefix + originalBatch
	newOptions.UnitIDs = wantIDs
	if _, err := ExportRetranslationBatch(root, catalog, newOptions); err == nil {
		t.Fatal("successor exported without a withdrawal")
	}
	for _, name := range []string{"missing-evidence", "wrong-reviewer", "wrong-unit", "wrong-artifact", "wrong-finding", "wrong-manifest", "replacement"} {
		t.Run(name, func(t *testing.T) {
			prior := o
			defer func() { o = prior }()
			request := evidence
			switch name {
			case "missing-evidence":
				o.Evidence = nil
			case "wrong-reviewer":
				request.ReviewerSession = "synthetic-imposter"
			case "wrong-unit":
				request.UnitID = ids[1]
			case "wrong-artifact":
				request.CandidateSHA256 = sum([]byte("wrong candidate"))
			case "wrong-finding":
				request.OriginalFindingSHA256 = sum([]byte("wrong finding"))
			case "wrong-manifest":
				o.ManifestSHA256 = sum([]byte("wrong manifest"))
			case "replacement":
				replacement := "Unauthorized new finding"
				request.ReplacementFinding = &replacement
			}
			if name != "missing-evidence" {
				setEvidence(request)
			}
			if _, err := PrepareSurfaceRevisionWithdrawal(root, catalog, o); err == nil {
				t.Fatal("bad evidence accepted")
			}
			for _, path := range []string{surfaceWithdrawalReopenPath(locale, originalBatch), retranslationTerminationPath(locale, originalBatch)} {
				if _, err := os.Lstat(filepath.Join(root, path)); !os.IsNotExist(err) {
					t.Fatal("rejected request mutated", path, err)
				}
			}
		})
	}
	setEvidence(evidence)
	o.Record = false
	if p, err := PrepareSurfaceRevisionWithdrawal(root, catalog, o); err != nil || p.Recorded {
		t.Fatal("withdrawal inspection", p, err)
	}
	if err := requireActiveRetranslationBranch(root, locale, originalBatch); err != nil {
		t.Fatal("inspection closed original batch", err)
	}
	transport := surfaceTransportPath(locale, reopen.ReopenID)
	writeSnapshotSource(t, root, transport, []byte("occupied"))
	if _, err := PrepareSurfaceRevisionWithdrawal(root, catalog, o); err == nil || !strings.Contains(err.Error(), "no recorded transport capability") {
		t.Fatal("withdrawal accepted a started Surface revision", err)
	}
	if err := os.Remove(filepath.Join(root, transport)); err != nil {
		t.Fatal(err)
	}
	successorReopen, err := deriveSurfaceWithdrawalReopen(root, reopen, originalBatch, evidence)
	if err != nil {
		t.Fatal(err)
	}
	writeSnapshotSource(t, root, surfaceWithdrawalReopenPath(locale, originalBatch), surfaceWithdrawalReopenBytes(successorReopen))
	if _, err := ExportRetranslationBatch(root, catalog, newOptions); err == nil || !strings.Contains(err.Error(), "exact recorded termination") {
		t.Fatal("a prepublished Reopen was usable", err)
	}
	o.Record = true
	if p, err := PrepareSurfaceRevisionWithdrawal(root, catalog, o); err != nil || !p.Recorded {
		t.Fatal("withdrawal record", p, err)
	}
	if p, err := PrepareSurfaceRevisionWithdrawal(root, catalog, o); err != nil || p.Recorded {
		t.Fatal("exact withdrawal replay", p, err)
	}
	requireClosed := func(err error) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), "is terminated") {
			t.Fatal("old batch escaped termination", err)
		}
	}
	_, _, err = ExportTranslationUnitGenerationBundle(root, catalog, GenerationBundleOptions{Locale: locale, BatchID: originalBatch})
	requireClosed(err)
	_, err = ProcessRetranslationBatch(root, catalog, RetranslationProcessOptions{Locale: locale, BatchID: originalBatch})
	requireClosed(err)
	_, err = ProcessRetranslationRetry(root, catalog, RetranslationRetryOptions{Locale: locale, BatchID: originalBatch, UnitID: ids[0]})
	requireClosed(err)
	_, err = PrepareSurfaceRevisionTransport(root, catalog, locale, originalBatch, nil, false)
	requireClosed(err)
	// A readable archive reaches the same currentness check in both import APIs.
	context := []byte("{}\n")
	importManifest := GenerationBundleManifest{
		SchemaVersion: GenerationBundleSchemaVersion, Kind: "go-tour-i18n/generation-bundle", Locale: locale, BatchID: originalBatch,
		Files:           []TransportBundleFile{NewTransportBundleFile("generation-context.json", "", context)},
		ExpectedOutputs: []GenerationBundleExpectedOutput{{UnitID: ids[0], BundlePath: "outputs/test.article", InstallPath: "raw-responses/test.article"}},
	}
	importBundle, err := WriteDeterministicTransportBundle(mustJSON(importManifest), []TransportBundleEntry{{Path: "generation-context.json", Data: context}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = ImportGenerationOutputDirectory(root, catalog, importBundle, "chatgpt", FormalChatGPTGenerationModel, "")
	requireClosed(err)
	_, err = ImportGenerationResultBundle(root, catalog, importBundle, nil)
	requireClosed(err)
	for _, name := range []string{"wrong-batch", "wrong-unit", "old-reopen"} {
		t.Run(name, func(t *testing.T) {
			bad := newOptions
			switch name {
			case "wrong-batch":
				bad.BatchID = "chatgpt-zh-CN-103"
			case "wrong-unit":
				bad.UnitIDs = append([]string{ids[0]}, wantIDs[1:]...)
			case "old-reopen":
				bad.UnitIDs = ids
				bad.SurfaceReopenID = originalExport.SurfaceReopenID
			}
			if _, err := ExportRetranslationBatch(root, catalog, bad); err == nil {
				t.Fatal("unauthorized successor exported")
			}
		})
	}
	termPath := retranslationTerminationPath(locale, originalBatch)
	termBytes, err := readCompatibilityFile(root, termPath)
	if err != nil {
		t.Fatal(err)
	}
	var terminal RetranslationTermination
	if err := decodeStrictCourseSourceDescriptionReviewJSON(termBytes, &terminal); err != nil {
		t.Fatal(err)
	}
	terminal.SurfaceWithdrawal.Evidence = append(terminal.SurfaceWithdrawal.Evidence, ' ')
	writeSnapshotSource(t, root, termPath, append(mustJSON(&terminal), '\n'))
	if _, err := ExportRetranslationBatch(root, catalog, newOptions); err == nil {
		t.Fatal("tampered withdrawal evidence accepted")
	}
	writeSnapshotSource(t, root, termPath, termBytes)
	reopenPath := surfaceWithdrawalReopenPath(locale, originalBatch)
	validReopen := surfaceWithdrawalReopenBytes(successorReopen)
	writeSnapshotSource(t, root, reopenPath, append(bytes.Clone(validReopen), '\n'))
	if _, err := ExportRetranslationBatch(root, catalog, newOptions); err == nil {
		t.Fatal("tampered successor Reopen accepted")
	}
	writeSnapshotSource(t, root, reopenPath, validReopen)
	out, err := ExportRetranslationBatch(root, catalog, newOptions)
	if err != nil || !slices.Equal(out.UnitIDs, wantIDs) {
		t.Fatal("exact successor export", out, err)
	}
	m, err := readRetranslationProcessManifest(filepath.Join(root, out.BatchPath), locale, successorBatch)
	if err != nil {
		t.Fatal(err)
	}
	original, err := readRetranslationProcessManifest(filepath.Join(root, retranslationBranchPath(locale, originalBatch)), locale, originalBatch)
	if err != nil {
		t.Fatal(err)
	}
	for i, row := range m.Units {
		prior := original.Units[i+1]
		if row.UnitID != prior.UnitID || row.PreviousFinding != prior.PreviousFinding ||
			row.InputSHA256 != prior.InputSHA256 || row.PreviousReviewSHA256 != prior.PreviousReviewSHA256 ||
			row.RevisionAuthorizationID != newOptions.SurfaceReopenID {
			t.Fatal("successor changed finding, input, or lineage", row.UnitID)
		}
		a, errA := readCompatibilityFile(root, out.BatchPath+"/"+row.InputPath)
		b, errB := readCompatibilityFile(root, retranslationBranchPath(locale, originalBatch)+"/"+prior.InputPath)
		if errA != nil || errB != nil || !bytes.Equal(a, b) || sum(a) != row.InputSHA256 {
			t.Fatal("successor protected input differs", row.UnitID, errA, errB)
		}
	}
	if _, err := ExportRetranslationBatch(root, catalog, newOptions); err == nil {
		t.Fatal("repeated successor export accepted")
	}
	latest, err := selectLatestRetranslationUnits(root, catalog, locale)
	if err != nil || !choiceMatchesSnapshot(locale, latest.selectedByID[withdrawn.UnitID], withdrawn) {
		t.Fatal("withdrawn Unit gained another candidate", err)
	}
	if _, err := readCompatibilityReference(root, GlossaryArchiveReference{withdrawn.CandidatePath, withdrawn.CandidateSHA256}); err != nil {
		t.Fatal(err)
	}
	if _, err := readCompatibilityReference(root, GlossaryArchiveReference{withdrawn.ValidationPath, withdrawn.ValidationSHA256}); err != nil {
		t.Fatal(err)
	}
	if _, err := readCompatibilityReference(root, GlossaryArchiveReference{reopen.PreviousFinalizationPath, reopen.PreviousFinalizationSHA256}); err != nil {
		t.Fatal(err)
	}
	if _, err := readCompatibilityReference(root, manifestRef); err != nil {
		t.Fatal(err)
	}
}
