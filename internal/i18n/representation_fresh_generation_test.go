package i18n

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestHistoricalTransportFreshGenerationFailureClass(t *testing.T) {
	raw := []byte("immutable historical response\n")
	p := CurrentValidationPredecessor{RecoveryClass: "OTHER_FAIL_CLOSED", Blocker: "locked token exact-set changed: ⟦P245⟧", Raw: GlossaryArchiveReference{SHA256: sum(raw)}, Snapshot: QualityCheckSnapshotUnit{UnitID: "old"}, OldRecord: RetranslationBatchUnit{UnitID: "old", InputSHA256: "input"}, CurrentInputSHA256: "input", evidence: &snapshotUnitRepositoryEvidence{}}
	var typed *historicalTransportTokenFailure
	if !errors.As(currentValidationTransportFailure(p, raw), &typed) || typed.token != "⟦P245⟧" {
		t.Fatal("canonical machine failure lost its typed observation")
	}
	for _, name := range []string{"arbitrary", "same-message-arbitrary-error", "unknown-class", "restore-pass", "raw-tamper", "input-drift", "wrong-id", "missing-evidence", "bad-token"} {
		t.Run(name, func(t *testing.T) {
			q := p
			var err error
			switch name {
			case "arbitrary":
				q.Blocker = "missing decoder or arbitrary historical error"
			case "same-message-arbitrary-error":
				err = fmt.Errorf("%s", (&historicalTransportTokenFailure{proof: p, token: "⟦P245⟧"}).Error())
			case "unknown-class":
				q.RecoveryClass = "UNKNOWN"
			case "restore-pass":
				q.OrdinaryRestore = true
			case "raw-tamper":
				q.Raw.SHA256 = strings.Repeat("0", 64)
			case "input-drift":
				q.CurrentInputSHA256 = "other"
			case "wrong-id":
				q.Snapshot.UnitID = "other"
			case "missing-evidence":
				q.evidence = nil
			case "bad-token":
				q.Blocker = "locked token exact-set changed: ⟦P0245⟧"
			}
			if err == nil {
				err = currentValidationTransportFailure(q, raw)
			}
			var bad *historicalTransportTokenFailure
			if errors.As(err, &bad) {
				t.Fatal("arbitrary/noncanonical failure admitted")
			}
		})
	}
}

func TestFreshRepresentationGenerationRefusesReadyNonAAndCurrentResult(t *testing.T) {
	root, c, _, plan, _, _ := authorizationMachineFixture(t)
	resolver := c.ReplacementResolver
	c.ReplacementResolver = func(root string, c *Catalog, ref GlossaryArchiveReference) (*TranslationUnitReplacementResolution, error) {
		r, err := resolver(root, c, ref)
		if err == nil {
			r.ExactImpact = true
		}
		return r, err
	}
	o := RepresentationRevisionOptions{FreshGeneration: true, ReopenID: "fresh-fixture", UnitID: plan.Receipt.Units[0].Replacement.CurrentUnitID, Reconciliation: plan.Receipt.Options}
	o.Reconciliation.Apply = false
	ctx, err := prepareMachineReconciliation(root, c, o.Reconciliation)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := expectedFreshRepresentationGeneration(root, c, o, ctx); err == nil || !strings.Contains(err.Error(), "machine-ready") {
		t.Fatal("bindable successor could fallback", err)
	}
	if _, _, err := PrepareRepresentationRevision(root, c, o); err == nil || !strings.Contains(err.Error(), "already has a result") {
		t.Fatal("existing successor could reopen", err)
	}
	old := plan.Receipt.Units[0].Predecessor.UnitID
	prior := ctx.effective[old]
	changed := prior
	changed.rating = "B"
	ctx.effective[old] = changed
	if _, err := expectedFreshRepresentationGeneration(root, c, o, ctx); err == nil || !strings.Contains(err.Error(), "QC A") {
		t.Fatal("non-A could fallback", err)
	}
	ctx.effective[old] = prior
	ctx.impact[o.UnitID].Labels["unknown"] = true
	if _, err := expectedFreshRepresentationGeneration(root, c, o, ctx); err == nil || !strings.Contains(err.Error(), "unknown") {
		t.Fatal("unknown mapping admitted", err)
	}
}

// The shared Bundle consumer is tested independently of authority admission:
// a fresh authority must supply current source, never a rebased old response.
func TestFreshRepresentationGenerationSourceBundle(t *testing.T) {
	root, c, _, plan, _, _ := authorizationMachineFixture(t)
	aUnit := plan.Receipt.Units[0]
	ctx, err := prepareMachineReconciliation(root, c, plan.Receipt.Options)
	if err != nil {
		t.Fatal(err)
	}
	tOld, err := ctx.trustedUnitEvidence(root, aUnit.Replacement.CurrentUnitID)
	if err != nil {
		t.Fatal(err)
	}
	a := &RepresentationRevisionAuthority{FreshGeneration: &RepresentationFreshGenerationProof{References: []GlossaryArchiveReference{tOld.rawRef}}, Options: plan.Receipt.Options, UnitID: aUnit.Replacement.CurrentUnitID, Predecessor: tOld.old, QCInputs: ctx.receipt.QCInputs, OriginalRaw: tOld.rawRef, OriginalManifest: aUnit.OriginalManifest, OriginalResult: aUnit.OriginalResult, Failure: RepresentationBindingFailure{Kind: representationFreshGenerationFailure}, ScaffoldSHA256: aUnit.Replacement.CurrentInputSHA256}
	r := &QualityCheckSurfaceReopen{AuthoritySource: RepresentationMachineAuthority, Locale: "zh-CN", ReopenID: "source-fixture", PreviousSnapshotID: a.Options.PreviousSnapshotID, ReplacementContext: &TranslationUnitReplacementContext{Machine: a, HistoricalDocuments: a.Options.HistoricalDocuments}, UnitCount: 1, Units: []QualityCheckSurfaceReopenUnit{{UnitID: a.UnitID, Finding: machineRevisionFinding(a.Failure), Snapshot: a.Predecessor}}}
	writeSnapshotSource(t, root, "data/quality-check-reopens/zh-CN/"+r.ReopenID+".json", mustJSON(r))
	record := tOld.evidence.record
	record.UnitID = a.UnitID
	record.InputSHA256 = a.ScaffoldSHA256
	record.PreviousSnapshotID = r.PreviousSnapshotID
	record.PreviousRating = "A"
	record.PreviousFinding = r.findingForUnit(a.UnitID)
	record.RevisionFeedbackSource = RepresentationRevisionFeedback
	record.RevisionAuthorizationID = r.ReopenID
	record.PreviousReviewPath = r.revisionEvidence().Path
	record.PreviousReviewSHA256 = r.revisionEvidence().SHA256
	inputs, err := freshRepresentationGenerationInputs(root, c, "zh-CN", record, r, ctx.glossary)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := c.Unit(a.UnitID)
	current, _ := prepareTranslationUnitInput(u, ctx.glossary)
	found := false
	for _, in := range inputs {
		if in.path == "formal/protected-candidates/"+filepath.Base(record.InputPath) {
			found = true
			if !bytes.Equal(in.data, canonicalizeRetranslationArtifactEOF([]byte(current.Text))) || bytes.Equal(in.data, tOld.raw) {
				t.Fatal("fresh baseline was not current source")
			}
		}
	}
	if !found {
		t.Fatal("fresh source baseline missing")
	}
	if !strings.Contains(r.findingForUnit(a.UnitID), "NOT carried") || !strings.Contains(r.findingForUnit(a.UnitID), "independent re-QC") {
		t.Fatal("fresh admission inherited A")
	}
	record.RepresentationBridge = &GlossaryArchiveReference{Path: "unrelated-bridge.json", SHA256: strings.Repeat("0", 64)}
	if _, err := freshRepresentationGenerationInputs(root, c, "zh-CN", record, r, ctx.glossary); err == nil {
		t.Fatal("mixed machine/Reviewer bridge authority accepted")
	}
	record.RepresentationBridge = nil
	record.SourceSHA256 = strings.Repeat("0", 64)
	if _, err := freshRepresentationGenerationInputs(root, c, "zh-CN", record, r, ctx.glossary); err == nil {
		t.Fatal("wrong fresh source admitted")
	}
}
