package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

const surfaceWithdrawalReopenPrefix = "surface-withdrawal-"

type SurfaceFindingWithdrawalEvidence struct {
	Locale                string  `json:"locale"`
	ReviewID              string  `json:"review_id"`
	ReviewerSession       string  `json:"reviewer_session"`
	UnitID                string  `json:"unit_id"`
	CandidateSHA256       string  `json:"candidate_sha256"`
	OriginalFindingSHA256 string  `json:"original_finding_sha256"`
	FindingDisposition    string  `json:"finding_disposition"`
	ReplacementFinding    *string `json:"replacement_finding"`
}

type surfaceRevisionWithdrawal struct {
	OriginalManifest GlossaryArchiveReference `json:"original_manifest"`
	OriginalReopen   GlossaryArchiveReference `json:"original_reopen"`
	SuccessorReopen  GlossaryArchiveReference `json:"successor_reopen"`
	SuccessorBatchID string                   `json:"successor_batch_id"`
	Evidence         []byte                   `json:"reviewer_evidence"`
	EvidenceSHA256   string                   `json:"reviewer_evidence_sha256"`
}

type SurfaceRevisionWithdrawalOptions struct {
	Locale, BatchID, ManifestSHA256, SuccessorBatchID, EvidenceSHA256 string
	Evidence                                                          []byte
	Record                                                            bool
}

type SurfaceRevisionWithdrawalResult struct {
	Termination       *RetranslationTermination `json:"termination"`
	SuccessorReopenID string                    `json:"successor_reopen_id"`
	Recorded          bool                      `json:"recorded"`
}

func surfaceWithdrawalBatch(reopenID string) (string, bool) {
	return strings.CutPrefix(reopenID, surfaceWithdrawalReopenPrefix)
}

func surfaceWithdrawalReopenPath(locale, batchID string) string {
	return filepath.ToSlash(qualityCheckSurfaceReopenPath("", locale, surfaceWithdrawalReopenPrefix+batchID))
}

// PrepareSurfaceRevisionWithdrawal binds one real Independent Reviewer
// withdrawal to a dormant export and reserves exactly one successor. The
// immutable termination is the publication boundary for the successor Reopen.
func PrepareSurfaceRevisionWithdrawal(root string, c *Catalog, o SurfaceRevisionWithdrawalOptions) (*SurfaceRevisionWithdrawalResult, error) {
	if err := ValidateLocaleName(o.Locale); err != nil {
		return nil, err
	}
	if !validSHA256(o.EvidenceSHA256) || sum(o.Evidence) != o.EvidenceSHA256 {
		return nil, fmt.Errorf("explicit exact Reviewer evidence SHA required")
	}
	if !validSHA256(o.ManifestSHA256) {
		return nil, fmt.Errorf("explicit original batch manifest SHA required")
	}
	var evidence SurfaceFindingWithdrawalEvidence
	if err := contentidentity.StrictJSON(o.Evidence, &evidence); err != nil {
		return nil, fmt.Errorf("Independent Reviewer withdrawal evidence: %w", err)
	}
	if err := validateSurfaceWithdrawalBatchIDs(o.Locale, o.BatchID, o.SuccessorBatchID); err != nil {
		return nil, err
	}
	unlock, err := lockRetranslationBatchNamespace(root)
	if err != nil {
		return nil, err
	}
	defer unlock()
	pkg, _, _, _, err := translationAuthorizationScope(c)
	if err != nil {
		return nil, err
	}
	result := &SurfaceRevisionWithdrawalResult{SuccessorReopenID: surfaceWithdrawalReopenPrefix + o.BatchID}
	existing, err := readRetranslationTermination(root, o.Locale, o.BatchID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		w := existing.SurfaceWithdrawal
		if w == nil || w.OriginalManifest.SHA256 != o.ManifestSHA256 || w.SuccessorBatchID != o.SuccessorBatchID ||
			w.EvidenceSHA256 != o.EvidenceSHA256 || existing.ContentPackage != pkg {
			return nil, fmt.Errorf("existing batch termination does not match the withdrawal request")
		}
		result.Termination = existing
		return result, nil
	}
	if err := requireAvailableSurfaceSuccessorBatch(root, o.Locale, o.SuccessorBatchID); err != nil {
		return nil, err
	}
	base := retranslationBranchPath(o.Locale, o.BatchID)
	manifestRef := GlossaryArchiveReference{Path: base + "/manifest.json", SHA256: o.ManifestSHA256}
	if _, err := readCompatibilityReference(root, manifestRef); err != nil {
		return nil, err
	}
	inventory, err := retranslationBranchInventory(root, o.Locale, o.BatchID)
	if err != nil {
		return nil, err
	}
	m, err := readRetranslationProcessManifest(filepath.Join(root, filepath.FromSlash(base)), o.Locale, o.BatchID)
	if err != nil {
		return nil, err
	}
	first := m.Units[0]
	if first.RevisionFeedbackSource != "surface_review" || !reviewIDPattern.MatchString(first.RevisionAuthorizationID) {
		return nil, fmt.Errorf("withdrawal requires a consumed Integrated Surface revision export")
	}
	reopenPath := filepath.ToSlash(qualityCheckSurfaceReopenPath("", o.Locale, first.RevisionAuthorizationID))
	reopenRef, err := successorReference(root, reopenPath)
	if err != nil {
		return nil, err
	}
	checked, err := verifyQualityCheckSurfaceReopen(root, c, o.Locale, first.RevisionAuthorizationID, true)
	if err != nil {
		return nil, err
	}
	original := checked.receipt
	if checked.integratedHistory == nil {
		return nil, fmt.Errorf("withdrawal requires verified Integrated Surface history")
	}
	if err := verifySurfaceWithdrawalExport(m, original); err != nil {
		return nil, err
	}
	for _, u := range m.Units {
		if _, err := readCompatibilityReference(root, GlossaryArchiveReference{base + "/" + u.InputPath, u.InputSHA256}); err != nil {
			return nil, err
		}
	}
	if err := checkUnstartedSurfaceWithdrawal(root, m, original.ReopenID); err != nil {
		return nil, err
	}
	if err := requireUnfinalizedRetranslationBranch(root, o.Locale, o.BatchID); err != nil {
		return nil, err
	}
	successor, err := deriveSurfaceWithdrawalReopen(root, original, o.BatchID, evidence)
	if err != nil {
		return nil, err
	}
	if err := CheckUnifiedLanguageRole(root, o.Locale, evidence.ReviewerSession, "reviewer"); err != nil {
		return nil, err
	}
	final := checked.integratedHistory.Finalization
	finalRef := GlossaryArchiveReference{original.PreviousFinalizationPath, original.PreviousFinalizationSHA256}
	if final.SnapshotID != original.PreviousSnapshotID || !hasTerminationReference(checked.integratedHistory, finalRef) {
		return nil, fmt.Errorf("withdrawal Finalization identity changed")
	}
	boundPackage, err := retranslationTerminationPackage(root, o.Locale, final.SnapshotID, finalRef.SHA256)
	if err != nil || boundPackage == "" || boundPackage != pkg {
		return nil, fmt.Errorf("withdrawal requires the exact registered Finalization package: %v", err)
	}
	successorBytes := surfaceWithdrawalReopenBytes(successor)
	successorPath := surfaceWithdrawalReopenPath(o.Locale, o.BatchID)
	termination := &RetranslationTermination{
		SchemaVersion: 1, Locale: o.Locale, BatchID: o.BatchID, SnapshotID: final.SnapshotID,
		ContentPackage: pkg, FinalizationSHA256: finalRef.SHA256, InventorySHA256: inventory, UnitCount: m.UnitCount,
		SurfaceWithdrawal: &surfaceRevisionWithdrawal{
			OriginalManifest: manifestRef, OriginalReopen: reopenRef,
			SuccessorReopen: GlossaryArchiveReference{successorPath, sum(successorBytes)}, SuccessorBatchID: o.SuccessorBatchID,
			Evidence: o.Evidence, EvidenceSHA256: o.EvidenceSHA256,
		},
	}
	if _, err := readCompatibilityReference(root, reopenRef); err != nil {
		return nil, err
	}
	if _, err := readCompatibilityReference(root, manifestRef); err != nil {
		return nil, err
	}
	if fresh, err := retranslationBranchInventory(root, o.Locale, o.BatchID); err != nil || fresh != inventory {
		return nil, fmt.Errorf("withdrawn batch changed before publication: %v", err)
	}
	result.Termination = termination
	prior, err := readCompatibilityFile(root, successorPath)
	if err == nil && !bytes.Equal(prior, successorBytes) {
		return nil, fmt.Errorf("withdrawal successor Reopen already exists with different bytes")
	}
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if !o.Record {
		return result, nil
	}
	if os.IsNotExist(err) {
		path, pathErr := compatibilityPath(root, successorPath, true)
		if pathErr != nil {
			return nil, pathErr
		}
		if err := writeNewGenerationFile(path, successorBytes); err != nil {
			return nil, err
		}
	}
	// A Reopen published on its own remains ineligible until this link exists.
	path, err := compatibilityPath(root, retranslationTerminationPath(o.Locale, o.BatchID), true)
	if err != nil {
		return nil, err
	}
	if err := writeNewGenerationFile(path, append(mustJSON(termination), '\n')); err != nil {
		return nil, fmt.Errorf("withdrawal publication failed; inspect exact successor Reopen and termination before replay: %w", err)
	}
	result.Recorded = true
	return result, nil
}

func validateSurfaceWithdrawalBatchIDs(locale, old, successor string) error {
	pattern := promotionBatchRE(locale)
	from, to := pattern.FindStringSubmatch(old), pattern.FindStringSubmatch(successor)
	if from == nil || to == nil || strings.TrimLeft(from[2], "0") == "" || strings.TrimLeft(to[2], "0") == "" ||
		strings.TrimLeft(from[2], "0") == strings.TrimLeft(to[2], "0") ||
		strings.SplitN(old, "-", 2)[0] != strings.SplitN(successor, "-", 2)[0] {
		return fmt.Errorf("distinct formal batches for the same locale and provider required")
	}
	return nil
}

func requireAvailableSurfaceSuccessorBatch(root, locale, batch string) error {
	pattern := promotionBatchRE(locale)
	want := pattern.FindStringSubmatch(batch)
	if want == nil {
		return fmt.Errorf("invalid withdrawal successor batch")
	}
	entries, err := os.ReadDir(filepath.Join(root, "data/retranslation-runs", locale))
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if match := pattern.FindStringSubmatch(entry.Name()); match != nil && strings.TrimLeft(match[2], "0") == strings.TrimLeft(want[2], "0") {
			return fmt.Errorf("withdrawal successor batch number occupied by %s", entry.Name())
		}
	}
	return requireActiveRetranslationBranch(root, locale, batch)
}

func checkUnstartedSurfaceWithdrawal(root string, m *RetranslationBatchManifest, reopenID string) error {
	dir := filepath.Join(root, filepath.FromSlash(retranslationBranchPath(m.Locale, m.BatchID)))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if len(entries) != 2 || entries[0].Name() != "inputs" || !entries[0].IsDir() || entries[1].Name() != "manifest.json" || !entries[1].Type().IsRegular() {
		return fmt.Errorf("Surface withdrawal requires an export-only batch")
	}
	if hasSurfaceTransport(root, m.Locale, reopenID) {
		return fmt.Errorf("Surface withdrawal requires no recorded transport capability")
	}
	return verifyRetranslationTerminationState(root, m)
}

func verifySurfaceWithdrawalExport(m *RetranslationBatchManifest, reopen *QualityCheckSurfaceReopen) error {
	if reopen.IntegratedAuthority == nil || reopen.ReplacementContext != nil || reopen.AuthoritySource != "" ||
		reopen.PreviewFailure != nil || reopen.SameUnitBridge != nil || reopen.CurrentValidation != nil ||
		len(reopen.Units) < 2 || m.TransportRecovery != nil || m.UnitKind != UnitKindPage || len(m.Units) != len(reopen.Units) {
		return fmt.Errorf("withdrawal requires the complete original Integrated Surface Page export")
	}
	if _, prior := surfaceWithdrawalBatch(reopen.ReopenID); prior {
		return fmt.Errorf("a withdrawal successor cannot be withdrawn again")
	}
	units := map[string]QualityCheckSurfaceReopenUnit{}
	for _, u := range reopen.Units {
		units[u.UnitID] = u
	}
	for _, row := range m.Units {
		u, ok := units[row.UnitID]
		if !ok || !matchesSurfaceWithdrawalUnit(row, reopen, u) {
			return fmt.Errorf("withdrawal original export identity mismatch for %s", row.UnitID)
		}
		delete(units, row.UnitID)
	}
	return nil
}

func matchesSurfaceWithdrawalUnit(row RetranslationBatchUnit, reopen *QualityCheckSurfaceReopen, u QualityCheckSurfaceReopenUnit) bool {
	feedback := surfaceReopenRevisionFeedback(reopen, u.UnitID)
	return row.UnitKind == u.Snapshot.UnitKind && row.SourcePath == u.Snapshot.SourcePath && row.SourceSHA256 == u.Snapshot.SourceSHA256 &&
		row.PreviousSnapshotID == reopen.PreviousSnapshotID && row.RevisionAuthorizationID == reopen.ReopenID &&
		row.RevisionFeedbackSource == feedback.source && row.PreviousRating == feedback.rating &&
		row.PreviousFinding == feedback.finding && row.PreviousReviewDecision == feedback.decision &&
		row.PreviousReviewSummary == feedback.summary && row.PreviousReviewPath == feedback.reviewPath &&
		row.PreviousReviewSHA256 == feedback.reviewSHA256 && len(row.PreviousReviewIssues) == 0 &&
		row.RepresentationBridge == nil && row.GenerationOrigin == nil && row.ReexportReason == ""
}

func deriveSurfaceWithdrawalReopen(root string, original *QualityCheckSurfaceReopen, oldBatch string, e SurfaceFindingWithdrawalEvidence) (*QualityCheckSurfaceReopen, error) {
	if e.Locale != original.Locale || e.ReviewID != original.SurfaceReviewID || e.FindingDisposition != "withdrawn-reviewer-error" ||
		e.ReplacementFinding == nil || *e.ReplacementFinding != "" {
		return nil, fmt.Errorf("explicit withdrawal by the original Reviewer with no replacement finding required")
	}
	surface, err := readCompatibilityReference(root, original.revisionEvidence())
	if err != nil {
		return nil, err
	}
	// The shared Surface reader verifies this immutable receipt at issuance.
	var session struct {
		Reviewer string `json:"reviewer_session"`
	}
	if err := json.Unmarshal(surface, &session); err != nil || session.Reviewer == "" || session.Reviewer != e.ReviewerSession {
		return nil, fmt.Errorf("withdrawal Original Reviewer session mismatch")
	}
	found := false
	removedFinding := ""
	for _, u := range original.Units {
		if u.UnitID == e.UnitID {
			found = u.Snapshot.CandidateSHA256 == e.CandidateSHA256 && sum([]byte(u.Finding)) == e.OriginalFindingSHA256 && u.Finding != ""
			removedFinding = u.Finding
		}
	}
	if !found || !slices.Contains(original.Findings, removedFinding) {
		return nil, fmt.Errorf("withdrawal must identify the exact original Unit, candidate and per-Unit finding")
	}
	successor := *original
	successor.ReopenID = surfaceWithdrawalReopenPrefix + oldBatch
	successor.Units, successor.Findings = nil, nil
	for _, u := range original.Units {
		if u.UnitID != e.UnitID {
			if u.Finding == removedFinding {
				return nil, fmt.Errorf("withdrawal requires a finding owned by exactly one Unit")
			}
			successor.Units = append(successor.Units, u)
		}
	}
	for _, finding := range original.Findings {
		if finding != removedFinding {
			successor.Findings = append(successor.Findings, finding)
		}
	}
	successor.UnitCount = len(successor.Units)
	if len(successor.Findings) == 1 {
		successor.Finding = successor.Findings[0]
		successor.Findings = nil
		successor.Units[0].Finding = ""
	}
	return &successor, nil
}

func surfaceWithdrawalReopenBytes(reopen *QualityCheckSurfaceReopen) []byte {
	// Reopen wire bytes are frozen by the termination record.
	return append(mustJSON(reopen), '\n')
}

// Recheck the exact evidence and both Reopens without replaying historical
// construction. The current successor still uses the normal Reopen reader.
func verifySurfaceWithdrawalTermination(root string, t *RetranslationTermination, m *RetranslationBatchManifest) error {
	w := t.SurfaceWithdrawal
	if err := validateSurfaceWithdrawalBatchIDs(t.Locale, t.BatchID, w.SuccessorBatchID); err != nil {
		return err
	}
	if w.OriginalManifest.Path != retranslationBranchPath(t.Locale, t.BatchID)+"/manifest.json" ||
		w.SuccessorReopen.Path != surfaceWithdrawalReopenPath(t.Locale, t.BatchID) ||
		!validSHA256(w.EvidenceSHA256) || sum(w.Evidence) != w.EvidenceSHA256 {
		return fmt.Errorf("invalid Surface withdrawal identity")
	}
	if _, err := readCompatibilityReference(root, w.OriginalManifest); err != nil {
		return err
	}
	originalID := m.Units[0].RevisionAuthorizationID
	if !reviewIDPattern.MatchString(originalID) || w.OriginalReopen.Path != filepath.ToSlash(qualityCheckSurfaceReopenPath("", t.Locale, originalID)) {
		return fmt.Errorf("invalid withdrawal original Reopen identity")
	}
	data, err := readCompatibilityReference(root, w.OriginalReopen)
	if err != nil {
		return err
	}
	var original QualityCheckSurfaceReopen
	if err := contentidentity.StrictJSON(data, &original); err != nil {
		return err
	}
	if original.Locale != t.Locale || original.ReopenID != originalID || original.PreviousSnapshotID != t.SnapshotID ||
		original.PreviousFinalizationSHA256 != t.FinalizationSHA256 ||
		original.PreviousFinalizationPath != filepath.ToSlash(qualityCheckFinalizationPath("", t.Locale, t.SnapshotID)) {
		return fmt.Errorf("withdrawal original Finalization/Reopen mismatch")
	}
	if err := verifySurfaceWithdrawalExport(m, &original); err != nil {
		return err
	}
	var evidence SurfaceFindingWithdrawalEvidence
	if err := contentidentity.StrictJSON(w.Evidence, &evidence); err != nil {
		return fmt.Errorf("Independent Reviewer withdrawal evidence: %w", err)
	}
	successor, err := deriveSurfaceWithdrawalReopen(root, &original, t.BatchID, evidence)
	if err != nil {
		return err
	}
	data, err = readCompatibilityReference(root, w.SuccessorReopen)
	if err != nil || !bytes.Equal(data, surfaceWithdrawalReopenBytes(successor)) {
		return fmt.Errorf("withdrawal successor Reopen changed: %v", err)
	}
	return nil
}

func requireSurfaceWithdrawalReopen(root, locale, reopenID string, data []byte) (*RetranslationTermination, error) {
	batch, corrected := surfaceWithdrawalBatch(reopenID)
	if !corrected {
		return nil, nil
	}
	t, err := readRetranslationTermination(root, locale, batch)
	if err != nil {
		return nil, err
	}
	if t == nil || t.SurfaceWithdrawal == nil || t.SurfaceWithdrawal.SuccessorReopen.SHA256 != sum(data) {
		return nil, fmt.Errorf("Surface withdrawal Reopen requires its exact recorded termination")
	}
	return t, nil
}

func verifySurfaceWithdrawalSuccessorBatch(root string, m *RetranslationBatchManifest, reopenID string) error {
	batch, _ := surfaceWithdrawalBatch(reopenID)
	data, err := readCompatibilityFile(root, surfaceWithdrawalReopenPath(m.Locale, batch))
	if err != nil {
		return err
	}
	t, err := requireSurfaceWithdrawalReopen(root, m.Locale, reopenID, data)
	if err != nil {
		return err
	}
	var successor QualityCheckSurfaceReopen
	if err := contentidentity.StrictJSON(data, &successor); err != nil {
		return err
	}
	if m.BatchID != t.SurfaceWithdrawal.SuccessorBatchID || m.Locale != successor.Locale ||
		m.UnitKind != UnitKindPage || m.TransportRecovery != nil || len(m.Units) != successor.UnitCount {
		return fmt.Errorf("Surface withdrawal successor batch identity mismatch")
	}
	units := map[string]QualityCheckSurfaceReopenUnit{}
	for _, unit := range successor.Units {
		units[unit.UnitID] = unit
	}
	for _, row := range m.Units {
		u, ok := units[row.UnitID]
		if !ok || !matchesSurfaceWithdrawalUnit(row, &successor, u) {
			return fmt.Errorf("Surface withdrawal successor Unit/finding mismatch: %s", row.UnitID)
		}
		delete(units, row.UnitID)
	}
	return nil
}
