package i18n

import (
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
)

const representationFreshGenerationFailure = "historical-transport-token-exact-set"
const representationFreshGenerationMember = "formal/representation-fresh-generation-scope.json"

// A typed observation from the existing machine proof producer. It neither
// repairs a decoder nor authorizes fallback by itself. Arbitrary errors, missing
// files and other OTHER_FAIL_CLOSED diagnostics do not acquire this type.
type historicalTransportTokenFailure struct {
	proof CurrentValidationPredecessor
	token string
}

func (e *historicalTransportTokenFailure) Error() string {
	return fmt.Sprintf("%s: current-validation predecessor recovery blocked (%s): %s", e.proof.UnitID, e.proof.RecoveryClass, e.proof.Blocker)
}

func currentValidationTransportFailure(p CurrentValidationPredecessor, raw []byte) error {
	message := fmt.Errorf("%s: current-validation predecessor recovery blocked (%s): %s", p.UnitID, p.RecoveryClass, p.Blocker)
	if p.RecoveryClass != "OTHER_FAIL_CLOSED" || p.OrdinaryRestore || p.evidence == nil || p.Raw.SHA256 != sum(raw) {
		return message
	}
	inputSHA, unitID := p.OldRecord.InputSHA256, p.OldRecord.UnitID
	if machine := p.evidence.machine; machine != nil {
		// Existing reconciliation evidence deliberately retains its original
		// record/attempt. Its explicit mapping supplies the observed input/ID.
		if !qualityCheckSnapshotIdentityMatches(p.Snapshot, machine.snapshot(p.Snapshot.Index)) {
			return message
		}
		inputSHA, unitID = machine.unit.Replacement.CurrentInputSHA256, machine.unit.Replacement.CurrentUnitID
	}
	if p.CurrentInputSHA256 != inputSHA || p.Snapshot.UnitID != unitID {
		return message
	}
	// The failed token belongs to the historical reconstruction's internal
	// representation, not necessarily the ordinary raw token inventory. Classify
	// only this producer's exact canonical diagnostic, with a complete P token.
	token := strings.TrimPrefix(p.Blocker, "locked token exact-set changed: ")
	if token == p.Blocker || !strings.HasPrefix(token, "⟦P") || !strings.HasSuffix(token, "⟧") {
		return message
	}
	digits := strings.TrimSuffix(strings.TrimPrefix(token, "⟦P"), "⟧")
	if digits == "" || len(digits) > 10 || (len(digits) > 1 && digits[0] == '0') {
		return message
	}
	for _, d := range digits {
		if d < '0' || d > '9' {
			return message
		}
	}
	return &historicalTransportTokenFailure{p, token}
}

// Additive proof on the existing representation-machine reopen, not a language
// finding, decoder, schema or A. All bytes are independently rechecked on use.
type RepresentationFreshGenerationProof struct {
	HistoricalSHA256 string                     `json:"historical_integrity_sha256"`
	BlockedUnitID    string                     `json:"blocked_context_unit_id"`
	Token            string                     `json:"token"`
	Blocker          string                     `json:"exact_machine_blocker"`
	References       []GlossaryArchiveReference `json:"immutable_references"`
}

func isFreshRepresentationGeneration(r *QualityCheckSurfaceReopen) bool {
	return r != nil && r.AuthoritySource == RepresentationMachineAuthority && r.ReplacementContext != nil && r.ReplacementContext.Machine != nil && r.ReplacementContext.Machine.FreshGeneration != nil
}

func expectedFreshRepresentationGeneration(root string, c *Catalog, o RepresentationRevisionOptions, ctx *machineReconciliationContext) (*QualityCheckSurfaceReopen, error) {
	if !ctx.resolution.ExactImpact || ctx.impact[o.UnitID].Labels["unknown"] {
		return nil, fmt.Errorf("fresh Generation requires complete exact composed representation impact without unknown mapping")
	}
	t, err := ctx.trustedUnitEvidence(root, o.UnitID)
	if err != nil {
		return nil, err
	}
	if t.old.UnitKind != UnitKindPage || t.old.RepresentationReconciliation != nil {
		return nil, fmt.Errorf("fresh Generation requires an exact imported Page predecessor")
	}
	_, _, _, carryErr := ctx.buildUnit(root, c, o.UnitID)
	if carryErr == nil {
		return nil, fmt.Errorf("machine-ready predecessor must use representation reconciliation")
	}
	var failure *historicalTransportTokenFailure
	if !errors.As(carryErr, &failure) {
		return nil, fmt.Errorf("unsupported fresh Generation machine failure: %w", carryErr)
	}
	history, err := ReadHistoricalTranslationIntegrity(root, ctx.resolution.HistoricalCatalog, o.Reconciliation.Locale, o.Reconciliation.PreviousSnapshotID)
	if err != nil {
		return nil, err
	}
	matched := false
	for _, accepted := range history.Finalization.Units {
		if accepted.UnitID == t.old.UnitID && accepted.Rating == "A" && qualityCheckSnapshotIdentityMatches(accepted.Snapshot, t.old) {
			matched = true
		}
	}
	if !matched || history.Finalization.SnapshotManifestSHA256 != o.Reconciliation.SnapshotSHA256 {
		return nil, fmt.Errorf("fresh Generation requires exact finalized predecessor A")
	}
	invocation, err := bindHistoricalInvocationProvenance(root, ctx.resolution.HistoricalCatalog, history)
	if err != nil {
		return nil, err
	}
	p := failure.proof
	if !reflect.DeepEqual(p.Selected, t.batch.Units) || p.SourcePath != p.Snapshot.SourcePath || p.CurrentSource.SHA256 != p.Snapshot.SourceSHA256 || p.evidence == nil {
		return nil, fmt.Errorf("historical transport failure is not the selected predecessor invocation context")
	}
	// The failure's frozen candidate/raw/input/reopen must already belong to
	// the authenticated historical closure; a plausible error string is useless.
	refs := []GlossaryArchiveReference{p.Raw, {Path: p.Snapshot.CandidatePath, SHA256: p.Snapshot.CandidateSHA256}, {Path: p.Snapshot.ValidationPath, SHA256: p.Snapshot.ValidationSHA256}, p.Reopen}
	for _, ref := range refs {
		found := false
		for _, bound := range invocation.proof.References {
			if bound == ref {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("historical token failure lacks frozen integrity binding: %s", ref.Path)
		}
		if _, err := ReadHistoricalTranslationReference(root, ctx.resolution.HistoricalCatalog, invocation.proof, ref); err != nil {
			return nil, err
		}
	}
	imported, err := currentValidationPredecessorImport(root, o.Reconciliation.Locale, t.old, t.evidence, t.raw)
	if err != nil {
		return nil, err
	}
	proof := &RepresentationFreshGenerationProof{HistoricalSHA256: sum(mustJSON(history)), BlockedUnitID: p.UnitID, Token: failure.token, Blocker: carryErr.Error(), References: append(refs, imported...)}
	current, err := c.Unit(o.UnitID)
	if err != nil {
		return nil, err
	}
	input, err := prepareTranslationUnitInput(current, ctx.glossary)
	if err != nil {
		return nil, err
	}
	if sum(canonicalizeRetranslationArtifactEOF([]byte(input.Text))) != t.replacement.CurrentInputSHA256 {
		return nil, fmt.Errorf("fresh Generation current protected input mismatch")
	}
	a := &RepresentationRevisionAuthority{FreshGeneration: proof, Options: ctx.receipt.Options, UnitID: o.UnitID, Predecessor: t.old, QCInputs: ctx.receipt.QCInputs, OriginalRaw: t.rawRef, Failure: RepresentationBindingFailure{Kind: representationFreshGenerationFailure}, ScaffoldSHA256: t.replacement.CurrentInputSHA256}
	base := filepath.ToSlash(filepath.Join("data/retranslation-runs", o.Reconciliation.Locale, t.old.SelectedBatchID))
	a.OriginalManifest, err = successorReference(root, base+"/manifest.json")
	if err != nil {
		return nil, err
	}
	a.OriginalResult, err = successorReference(root, base+"/result.json")
	if err != nil {
		return nil, err
	}
	replacement := t.replacement
	return &QualityCheckSurfaceReopen{SchemaVersion: qualityCheckSurfaceReopenSchemaVersion, EvidenceType: qualityCheckSurfaceReopenEvidenceType, AuthoritySource: RepresentationMachineAuthority, Locale: o.Reconciliation.Locale, ReopenID: o.ReopenID, PreviousSnapshotID: o.Reconciliation.PreviousSnapshotID, ReplacementContext: &TranslationUnitReplacementContext{Machine: a, HistoricalDocuments: a.Options.HistoricalDocuments}, UnitCount: 1, Units: []QualityCheckSurfaceReopenUnit{{PreviousRating: "A", Replacement: &replacement, Index: t.old.Index, UnitID: o.UnitID, Finding: machineRevisionFinding(a.Failure), Snapshot: t.old}}}, nil
}

// This response uses the ordinary current source decoder. No historical inverse
// or rebase is consulted to build its editing baseline, including on retry.
func freshRepresentationGenerationInputs(root string, c *Catalog, locale string, record RetranslationBatchUnit, r *QualityCheckSurfaceReopen, g *Glossary) ([]generationBundleInput, error) {
	a := r.ReplacementContext.Machine
	if r.UnitCount != 1 || record.RepresentationBridge != nil || record.UnitID != a.UnitID || record.RevisionFeedbackSource != RepresentationRevisionFeedback || record.PreviousRating != "A" || record.PreviousSnapshotID != r.PreviousSnapshotID || record.PreviousFinding != r.findingForUnit(record.UnitID) || record.RevisionAuthorizationID != r.ReopenID || record.PreviousReviewPath != r.revisionEvidence().Path || record.PreviousReviewSHA256 != r.revisionEvidence().SHA256 {
		return nil, fmt.Errorf("fresh Generation exact record/reopen binding mismatch")
	}
	u, err := c.Unit(record.UnitID)
	if err != nil {
		return nil, err
	}
	if u.Kind != UnitKindPage || record.UnitKind != u.Kind {
		return nil, fmt.Errorf("fresh Generation requires exact current Page kind")
	}
	input, err := prepareTranslationUnitInput(u, g)
	if err != nil {
		return nil, err
	}
	baseline := canonicalizeRetranslationArtifactEOF([]byte(input.Text))
	if sum(baseline) != a.ScaffoldSHA256 || sum(baseline) != record.InputSHA256 || u.SourcePath != record.SourcePath || u.SourceSHA256 != record.SourceSHA256 {
		return nil, fmt.Errorf("fresh Generation current source/input changed")
	}
	candidate, err := readSnapshotReferencedFile(root, a.Predecessor.CandidatePath)
	if err != nil || sum(candidate) != a.Predecessor.CandidateSHA256 {
		return nil, fmt.Errorf("fresh Generation historical candidate changed")
	}
	inputs := []generationBundleInput{{"formal/protected-candidates/" + filepath.Base(record.InputPath), "", baseline}, {"formal/candidates/" + filepath.Base(record.InputPath), a.Predecessor.CandidatePath, candidate}, {representationFreshGenerationMember, "", mustJSON(a)}}
	refs := []GlossaryArchiveReference{r.revisionEvidence(), a.Options.HistoricalDocuments, a.Options.Impact, a.OriginalManifest, a.OriginalResult, a.OriginalRaw, {Path: "data/quality-check-snapshots/" + locale + "/" + r.PreviousSnapshotID + "/manifest.json", SHA256: a.Options.SnapshotSHA256}}
	reopenRef, err := successorReference(root, "data/quality-check-reopens/"+locale+"/"+r.ReopenID+".json")
	if err != nil {
		return nil, err
	}
	refs = append(refs, reopenRef)
	for _, q := range a.QCInputs {
		refs = append(refs, GlossaryArchiveReference{Path: q.Path, SHA256: q.SHA256})
	}
	seen := map[string]bool{}
	for _, ref := range refs {
		b, err := readSnapshotReferencedFile(root, ref.Path)
		if err != nil || sum(b) != ref.SHA256 {
			return nil, fmt.Errorf("fresh Generation authority changed: %s", ref.Path)
		}
		if !seen[ref.SHA256] {
			inputs = append(inputs, generationBundleInput{"formal/surface-authority/" + ref.SHA256 + ".txt", ref.Path, b})
			seen[ref.SHA256] = true
		}
		if ref == a.OriginalRaw {
			inputs = append(inputs, generationBundleInput{"formal/historical-protected-candidates/" + filepath.Base(record.InputPath), ref.Path, b})
		}
	}
	// Re-read the complete imported/integrity bindings after source construction.
	for _, ref := range a.FreshGeneration.References {
		b, err := readSnapshotReferencedFile(root, ref.Path)
		if err != nil || sum(b) != ref.SHA256 {
			return nil, fmt.Errorf("fresh Generation proof dependency changed: %s", ref.Path)
		}
	}
	return inputs, nil
}
