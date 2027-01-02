package i18n

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

const QualityCheckResultsSchemaVersion = 2
const legacyQualityCheckResultsSchemaVersion = 1
const QualityCheckResultsEvidenceType = "quality_check_results"
const DefaultQualityCheckBatchLimit = 60

type QualityCheckResult struct {
	Index   int    `json:"index"`
	UnitID  string `json:"unit_id"`
	Rating  string `json:"rating"`
	Finding string `json:"finding,omitempty"`
}

// QualityCheckResults is deliberately smaller than TranslationReview. It is
// an immutable-Snapshot-bound record used only to derive later Quality Check
// work. It has no decision field and is never read by promotion.
type QualityCheckResults struct {
	ReviewerSession        string               `json:"reviewer_session,omitempty"`
	SchemaVersion          int                  `json:"schema_version"`
	EvidenceType           string               `json:"evidence_type"`
	Locale                 string               `json:"locale"`
	SnapshotID             string               `json:"snapshot_id"`
	SnapshotManifestSHA256 string               `json:"snapshot_manifest_sha256"`
	PreviousSnapshotID     string               `json:"previous_snapshot_id,omitempty"`
	Rubric                 string               `json:"rubric"`
	ResultCount            int                  `json:"result_count"`
	Results                []QualityCheckResult `json:"results"`
}

type QualityCheckRecordOptions struct {
	ReviewerBundle     []byte
	ReviewerSession    string
	FullRereview       bool
	Locale             string
	SnapshotID         string
	PreviousSnapshotID string
	UnitIDs            []string
	Rating             string
	Finding            string
}

// QualityCheckJudgment is command input, not a receipt or a results schema.
// Stable indexes and all authority bindings are resolved from the Snapshot.
type QualityCheckJudgment struct {
	UnitID  string `json:"unit_id"`
	Rating  string `json:"rating"`
	Finding string `json:"finding,omitempty"`
}

type QualityCheckRecordJudgmentsOptions struct {
	ReviewerBundle     []byte
	ReviewerSession    string
	FullRereview       bool
	Locale             string
	SnapshotID         string
	PreviousSnapshotID string
	Judgments          []QualityCheckJudgment
	// SaveEvidence lets the stage persist the original Markdown once, only
	// after the entire working set has passed and before publishing results.
	SaveEvidence func() error
}

// Invocation-local instrumentation for deterministic performance regressions.
type qualityCheckRecordingStats struct {
	SnapshotReads           int
	ContextBuilds           int
	RepositoryEvidenceReads int
	WriteAttempts           int
}

type QualityCheckRecordBatchOptions struct {
	ReviewerBundle     []byte
	ReviewerSession    string
	FullRereview       bool
	Locale             string
	SnapshotID         string
	PreviousSnapshotID string
	StartIndex         int
	Limit              int
	Rating             string
	Finding            string
}

type QualityCheckFindingBackfillOptions struct{ Locale, SnapshotID, UnitID, Finding string }

type QualityCheckRecordResult struct {
	Locale             string   `json:"locale"`
	SnapshotID         string   `json:"snapshot_id"`
	PreviousSnapshotID string   `json:"previous_snapshot_id,omitempty"`
	Rating             string   `json:"rating"`
	RecordedCount      int      `json:"recorded_count"`
	ResultCount        int      `json:"result_count"`
	UnitIDs            []string `json:"unit_ids"`
	Path               string   `json:"path"`
}

type QualityCheckScopeReason string

const (
	QualityCheckScopeReasonMissing         QualityCheckScopeReason = "missing_quality_check"
	QualityCheckScopeReasonIdentityChanged QualityCheckScopeReason = "identity_changed"
	QualityCheckScopeReasonGlossaryChanged QualityCheckScopeReason = "glossary_changed"
	QualityCheckScopeReasonRubricChanged   QualityCheckScopeReason = "rubric_changed"
	QualityCheckScopeReasonNonA            QualityCheckScopeReason = "non_a_quality_check"
)

type QualityCheckRequiredAction string

const (
	QualityCheckActionRequired         QualityCheckRequiredAction = "quality_check_required"
	QualityCheckActionRevisionRequired QualityCheckRequiredAction = "revision_required"
)

type QualityCheckScopeOptions struct {
	FullRereview       bool
	Locale             string
	SnapshotID         string
	PreviousSnapshotID string
}

type QualityCheckScopeUnit struct {
	CompatibilityChain []GlossaryArchiveReference `json:"compatibility_chain,omitempty"`
	Index              int                        `json:"index"`
	UnitID             string                     `json:"unit_id"`
	UnitKind           UnitKind                   `json:"unit_kind"`
	BatchID            string                     `json:"batch_id"`
	Rating             string                     `json:"rating,omitempty"`
	FromSnapshotID     string                     `json:"from_snapshot_id,omitempty"`
	Reason             QualityCheckScopeReason    `json:"reason,omitempty"`
	RequiredAction     QualityCheckRequiredAction `json:"required_action,omitempty"`
}

type QualityCheckScope struct {
	fullRereview         bool
	Locale               string `json:"locale"`
	SnapshotID           string `json:"snapshot_id"`
	PreviousSnapshotID   string `json:"previous_snapshot_id,omitempty"`
	UnitCount            int    `json:"unit_count"`
	CurrentResultCount   int    `json:"current_result_count"`
	CarryForwardCount    int    `json:"carry_forward_count"`
	EffectiveCount       int    `json:"effective_result_count"`
	ACount               int    `json:"a_count"`
	BCount               int    `json:"b_count"`
	CCount               int    `json:"c_count"`
	DCount               int    `json:"d_count"`
	PendingCount         int    `json:"pending_count"`
	ReadyForFinalization bool   `json:"ready_for_finalization"`
	// ReadyForFinalReview is a deprecated JSON compatibility alias. New
	// consumers must use ready_for_finalization.
	ReadyForFinalReview bool                    `json:"ready_for_final_review,omitempty"`
	CarryForward        []QualityCheckScopeUnit `json:"carry_forward_units"`
	Pending             []QualityCheckScopeUnit `json:"pending_quality_check_units"`
}

type effectiveQualityCheckResult struct {
	currentReattested  bool
	compatibilityChain []GlossaryArchiveReference
	rating             string
	finding            string
	rubric             string
	snapshotID         string
	unit               QualityCheckSnapshotUnit
}

type effectiveQualityCheckMaterialization struct {
	snapshot *QualityCheckSnapshotManifest
	results  map[string]effectiveQualityCheckResult
	original *HistoricalFinalizationIntegrity
}

// qualityCheckEvaluation is invocation-local. Snapshot IDs are unique within
// its fixed root/locale/catalog authority, so a completed materialization can
// be reused safely while recursive in-progress IDs remain guarded by seen.
type qualityCheckEvaluation struct {
	reconciliationInputs *reconciliationCurrentInputs // active readonly phase only
	originalOnly         bool                         // historical A integrity only; consumers separately check current compatibility
	root                 string
	locale               string
	catalog              *Catalog
	compatibility        *PreparedGlossaryCompatibility
	effective            map[string]effectiveQualityCheckMaterialization
	repositoryEvidence   map[string]*snapshotUnitRepositoryEvidence
	machineEvidence      map[string]*machineSelection
	stats                *qualityCheckEvaluationStats
	membership           map[string]*qualityCheckMembershipBaseline
	sourceSuccessors     map[string]*QualityCheckSnapshotManifest
	acceptedMachineFacts map[string]effectiveQualityCheckMaterialization
	reviewLineage        map[string]bool
}

type qualityCheckEvaluationStats struct {
	EffectiveMaterializations   map[string]int
	EffectiveCacheHits          int
	RepositoryEvidenceLoads     int
	RepositoryEvidenceCacheHits int
}

func newQualityCheckEvaluation(root, locale string, catalog *Catalog) *qualityCheckEvaluation {
	return newQualityCheckEvaluationWithStats(root, locale, catalog, nil, nil)
}

func newQualityCheckEvaluationWithStats(root, locale string, catalog *Catalog, stats *qualityCheckEvaluationStats, compatibilityStats *glossaryCompatibilityPrepareStats) *qualityCheckEvaluation {
	if stats != nil && stats.EffectiveMaterializations == nil {
		stats.EffectiveMaterializations = map[string]int{}
	}
	return &qualityCheckEvaluation{
		root: root, locale: locale, catalog: catalog,
		compatibility:        newPreparedGlossaryCompatibility(root, locale, catalog, compatibilityStats),
		effective:            map[string]effectiveQualityCheckMaterialization{},
		repositoryEvidence:   map[string]*snapshotUnitRepositoryEvidence{},
		machineEvidence:      map[string]*machineSelection{},
		sourceSuccessors:     map[string]*QualityCheckSnapshotManifest{},
		acceptedMachineFacts: map[string]effectiveQualityCheckMaterialization{},
		reviewLineage:        map[string]bool{},
		stats:                stats,
	}
}

// A checked current re-attestation may supply the original machine facts for
// an unchanged representation successor. Keep its old A judgments outside the
// language evaluation; they authorize neither a new rating nor QC carry.
func (evaluation *qualityCheckEvaluation) bindAcceptedMachineFacts(s *QualityCheckSnapshotManifest) error {
	_, bound := evaluation.acceptedMachineFacts[s.SnapshotID]
	if s.CurrentReattestation == nil || bound {
		return nil
	}
	evaluation.acceptedMachineFacts[s.SnapshotID] = effectiveQualityCheckMaterialization{}
	for _, facts := range evaluation.acceptedMachineFacts {
		if facts.original != nil && reflect.DeepEqual(facts.original, &s.CurrentReattestation.Historical) {
			evaluation.acceptedMachineFacts[s.SnapshotID] = facts
			return nil
		}
	}
	for _, u := range s.Units {
		if u.RepresentationReconciliation == nil {
			continue
		}
		facts := currentValidationPredecessorEvaluation(evaluation.root, evaluation.catalog, evaluation.locale)
		if err := facts.materializeOriginalFinalization(&s.CurrentReattestation.Historical); err != nil {
			return err
		}
		materialized := facts.effective[s.CurrentReattestation.Historical.Finalization.SnapshotID]
		materialized.results = nil
		evaluation.acceptedMachineFacts[s.SnapshotID] = materialized
		break
	}
	return nil
}

func (evaluation *qualityCheckEvaluation) readSnapshotUnitRepositoryEvidence(snapshotID string, unit QualityCheckSnapshotUnit) (*snapshotUnitRepositoryEvidence, error) {
	key := snapshotID + "\x00" + unit.UnitID
	if cached, ok := evaluation.repositoryEvidence[key]; ok {
		if evaluation.stats != nil {
			evaluation.stats.RepositoryEvidenceCacheHits++
		}
		return cached, nil
	}
	var evidence *snapshotUnitRepositoryEvidence
	var err error
	if s := evaluation.sourceSuccessors[snapshotID]; s != nil && !sourceSuccessorFresh(s, unit.Index) {
		evidence, err = readSourceSuccessorCarryEvidence(evaluation.root, evaluation.catalog, unit)
	} else if unit.RepresentationReconciliation != nil {
		if facts := evaluation.acceptedMachineFacts[snapshotID]; facts.original != nil && unit.Index > 0 && unit.Index <= len(facts.snapshot.Units) && reflect.DeepEqual(facts.snapshot.Units[unit.Index-1], unit) {
			evidence, err = evaluation.readMachineFacts(facts, unit, nil)
		}
		if err == nil && evidence == nil {
			evidence, _, err = machineSnapshotEvidenceInWorld(evaluation.root, evaluation.catalog, evaluation.locale, unit, evaluation.machineEvidence, evaluation.originalOnly || evaluation.compatibility.historicalSHA != "", evaluation.reconciliationInputs)
		}
	} else {
		evidence, err = readSnapshotUnitRepositoryEvidence(evaluation.root, evaluation.catalog, evaluation.locale, unit)
	}
	if err != nil {
		return nil, err
	}
	if evaluation.stats != nil {
		evaluation.stats.RepositoryEvidenceLoads++
	}
	evaluation.repositoryEvidence[key] = evidence
	return evidence, nil
}

// Read the facts of an already verified original-A machine predecessor. The
// archived ordinary response must still restore in the caller. Keep this out
// of the general evidence cache, whose consumers may need the native resolver.
func (e *qualityCheckEvaluation) readSealedMachinePredecessor(snapshotID string, unit QualityCheckSnapshotUnit, archivedRaw []byte) (*snapshotUnitRepositoryEvidence, error) {
	if len(archivedRaw) == 0 {
		return nil, nil
	}
	return e.readAcceptedMachineFacts(snapshotID, unit, archivedRaw)
}

// Consume an already verified original-A proof. The optional archive bytes
// additionally bind revision transport; authorization has no transport input.
// Neither use grants permission to construct or apply a machine successor.
func (e *qualityCheckEvaluation) readAcceptedMachineFacts(snapshotID string, unit QualityCheckSnapshotUnit, archivedRaw []byte) (*snapshotUnitRepositoryEvidence, error) {
	m := e.effective[snapshotID]
	if !e.originalOnly || m.original == nil || unit.RepresentationReconciliation == nil {
		return nil, nil
	}
	return e.readMachineFacts(m, unit, archivedRaw)
}

func (e *qualityCheckEvaluation) readMachineFacts(m effectiveQualityCheckMaterialization, unit QualityCheckSnapshotUnit, archivedRaw []byte) (*snapshotUnitRepositoryEvidence, error) {
	if unit.Index < 1 || unit.Index > len(m.snapshot.Units) || !reflect.DeepEqual(unit, m.snapshot.Units[unit.Index-1]) {
		return nil, fmt.Errorf("sealed machine predecessor Unit mismatch")
	}
	read := func(ref GlossaryArchiveReference) ([]byte, error) {
		if !slices.Contains(m.original.References, ref) {
			return nil, fmt.Errorf("reference outside sealed machine predecessor proof: %s", ref.Path)
		}
		return readCompatibilityReference(e.root, ref)
	}
	finalization := m.original.Finalization
	if _, err := read(GlossaryArchiveReference{finalization.SnapshotManifestPath, finalization.SnapshotManifestSHA256}); err != nil {
		return nil, err
	}
	ref := *unit.RepresentationReconciliation
	if _, err := read(ref); err != nil {
		return nil, err
	}
	r, err := readMachineReceipt(e.root, ref)
	if err != nil {
		return nil, err
	}
	if r.Options.Locale != e.locale || r.Options.Apply || m.snapshot.ContentPackage == nil || r.Options.Package != m.snapshot.ContentPackage.ID ||
		r.Snapshot != (GlossaryArchiveReference{filepath.ToSlash(qualityCheckSnapshotManifestPath("", e.locale, r.Options.PreviousSnapshotID)), r.Options.SnapshotSHA256}) {
		return nil, fmt.Errorf("sealed machine predecessor receipt scope mismatch")
	}
	var selected *machineSelection
	for _, row := range r.Units {
		if row.Replacement.CurrentUnitID == unit.UnitID {
			selected = &machineSelection{receipt: r, unit: row, ref: ref, ctx: &machineReconciliationContext{receipt: r}}
			break
		}
	}
	if selected == nil || !reflect.DeepEqual(unit, selected.snapshot(unit.Index)) {
		return nil, fmt.Errorf("sealed machine predecessor receipt Unit mismatch")
	}
	row := selected.unit
	if row.SemanticAuthority != nil || len(row.SemanticInputs) != 0 || row.Predecessor.RepresentationReconciliation != nil || (archivedRaw != nil && sum(archivedRaw) != row.CurrentRaw.SHA256) {
		return nil, nil
	}
	p := row.Replacement
	if p.Package != r.Options.Package || p.OldUnitID != row.Predecessor.UnitID || p.StableIndex != row.Predecessor.Index ||
		p.SourcePath != unit.SourcePath || p.SourceSHA256 != unit.SourceSHA256 {
		return nil, fmt.Errorf("sealed machine predecessor replacement mismatch")
	}
	for _, dependency := range machineRecordedAuthorityReferences(selected) {
		if _, err := read(dependency); err != nil {
			return nil, err
		}
	}
	// The exact, already accepted receipt binds these nested QC references.
	// Check their physical bytes even when the outer flat proof does not
	// repeat the same reference. Conflicting outer references are rejected.
	for _, dependency := range r.QCInputs {
		want := GlossaryArchiveReference{dependency.Path, dependency.SHA256}
		for _, bound := range m.original.References {
			if bound.Path == want.Path && bound != want {
				return nil, fmt.Errorf("conflicting accepted machine QC reference: %s", want.Path)
			}
		}
		if _, err := readCompatibilityReference(e.root, want); err != nil {
			return nil, err
		}
	}
	if _, err := readArchivedGlossary(e.root, e.locale, r.GlossarySHA256); err != nil {
		return nil, err
	}
	before, err := read(r.Snapshot)
	if err != nil {
		return nil, err
	}
	original, _, err := decodeQualityCheckSnapshot(e.root, e.locale, r.Options.PreviousSnapshotID, before, false, nil, nil)
	if err != nil {
		return nil, err
	}
	old := row.Predecessor
	if old.Index < 1 || old.Index > len(original.Units) || !reflect.DeepEqual(original.Units[old.Index-1], old) {
		return nil, fmt.Errorf("sealed machine predecessor original Snapshot mismatch")
	}
	for _, artifact := range []GlossaryArchiveReference{{old.CandidatePath, old.CandidateSHA256}, {old.ValidationPath, old.ValidationSHA256}} {
		if _, err := read(artifact); err != nil {
			return nil, err
		}
	}
	evidence, err := readOrdinarySnapshotUnitRepositoryEvidence(e.root, e.locale, old)
	if err != nil {
		return nil, err
	}
	base := filepath.ToSlash(filepath.Join("data", "retranslation-runs", e.locale, old.SelectedBatchID))
	if row.OriginalManifest.Path != base+"/manifest.json" || row.OriginalResult.Path != base+"/result.json" ||
		row.OriginalRaw.Path != base+"/"+evidence.validation.RawResponsePath || evidence.record.InputSHA256 != p.OldInputSHA256 ||
		sum(evidence.candidate) != unit.CandidateSHA256 {
		return nil, fmt.Errorf("sealed machine predecessor attempt or candidate mismatch")
	}
	if _, err := readCompatibilityReference(e.root, GlossaryArchiveReference{base + "/" + evidence.record.InputPath, p.OldInputSHA256}); err != nil {
		return nil, err
	}
	source, err := e.catalog.Unit(unit.UnitID)
	if err != nil || source.Kind != unit.UnitKind || source.SourcePath != unit.SourcePath || source.SourceSHA256 != unit.SourceSHA256 {
		return nil, fmt.Errorf("sealed machine predecessor source mismatch")
	}
	raw, err := readCompatibilityFile(e.root, source.SourcePath)
	if err != nil || validateSnapshotSourceIdentity(e.catalog, source, raw) != nil {
		return nil, fmt.Errorf("sealed machine predecessor physical source mismatch")
	}
	evidence.unit, evidence.machine = source, selected
	return evidence, nil
}

func cloneEffectiveQualityCheckResults(in map[string]effectiveQualityCheckResult) map[string]effectiveQualityCheckResult {
	out := make(map[string]effectiveQualityCheckResult, len(in))
	for id, result := range in {
		result.compatibilityChain = append([]GlossaryArchiveReference(nil), result.compatibilityChain...)
		out[id] = result
	}
	return out
}

func RecordQualityCheckResults(root string, catalog *Catalog, options QualityCheckRecordOptions) (*QualityCheckRecordResult, error) {
	judgments := make([]QualityCheckJudgment, 0, len(options.UnitIDs))
	for _, id := range options.UnitIDs {
		judgments = append(judgments, QualityCheckJudgment{UnitID: id, Rating: options.Rating, Finding: options.Finding})
	}
	return recordQualityCheckJudgments(root, catalog, options, judgments, false, nil, nil)
}

// RecordQualityCheckJudgments validates one independent Reviewer working set
// and publishes it once. No judgment is committed before the entire set passes.
func RecordQualityCheckJudgments(root string, catalog *Catalog, options QualityCheckRecordJudgmentsOptions) (*QualityCheckRecordResult, error) {
	return recordQualityCheckJudgmentsBulk(root, catalog, options, nil)
}

func recordQualityCheckJudgmentsBulk(root string, catalog *Catalog, options QualityCheckRecordJudgmentsOptions, stats *qualityCheckRecordingStats) (*QualityCheckRecordResult, error) {
	if strings.TrimSpace(options.ReviewerSession) == "" {
		return nil, errors.New("独立质量审核记录必须给出 --reviewer-session")
	}
	ids := make([]string, 0, len(options.Judgments))
	for _, j := range options.Judgments {
		ids = append(ids, j.UnitID)
	}
	return recordQualityCheckJudgments(root, catalog, QualityCheckRecordOptions{
		ReviewerBundle:  options.ReviewerBundle,
		ReviewerSession: options.ReviewerSession, FullRereview: options.FullRereview,
		Locale: options.Locale, SnapshotID: options.SnapshotID, PreviousSnapshotID: options.PreviousSnapshotID, UnitIDs: ids,
	}, options.Judgments, true, stats, options.SaveEvidence)
}

func recordQualityCheckJudgments(root string, catalog *Catalog, options QualityCheckRecordOptions, judgments []QualityCheckJudgment, heterogeneous bool, stats *qualityCheckRecordingStats, saveEvidence func() error) (*QualityCheckRecordResult, error) {
	bound := options.ReviewerBundle != nil
	// Enforce the bulk contract itself, before role/currentness/evidence work.
	if !bound && heterogeneous && len(judgments) > DefaultQualityCheckBatchLimit {
		return nil, fmt.Errorf("quality-check heterogeneous judgment limit must not exceed %d", DefaultQualityCheckBatchLimit)
	}
	if catalog == nil {
		return nil, errors.New("quality-check catalog is required")
	}
	if err := ValidateLocaleName(options.Locale); err != nil {
		return nil, err
	}
	if err := validateSnapshotID(options.SnapshotID); err != nil {
		return nil, err
	}
	if options.FullRereview && options.PreviousSnapshotID != "" {
		return nil, errors.New("previous_snapshot_id and full_rereview are mutually exclusive")
	}
	if options.PreviousSnapshotID != "" {
		if err := validateSnapshotID(options.PreviousSnapshotID); err != nil {
			return nil, err
		}
		if options.PreviousSnapshotID == options.SnapshotID {
			return nil, errors.New("previous_snapshot_id must differ from snapshot_id")
		}
	}
	var bundleManifest QualityCheckReviewerBundleManifest
	if bound {
		manifest, ctx, err := currentQualityCheckReviewerBundle(root, catalog, options.ReviewerBundle, true, options.FullRereview)
		if err != nil {
			return nil, err
		}
		if manifest.Locale != options.Locale || manifest.SnapshotID != options.SnapshotID {
			return nil, errors.New("Reviewer Bundle locale or Snapshot mismatch")
		}
		bundleManifest = manifest
		units := ctx.Units
		if !heterogeneous && len(options.UnitIDs) == 0 {
			for _, unit := range units {
				options.UnitIDs = append(options.UnitIDs, unit.UnitID)
				judgments = append(judgments, QualityCheckJudgment{UnitID: unit.UnitID, Rating: options.Rating, Finding: options.Finding})
			}
		}
		if len(judgments) != len(units) {
			return nil, errors.New("judgments must match the exact Reviewer Bundle Unit set")
		}
		expected := make(map[string]bool, len(units))
		for _, unit := range units {
			expected[unit.UnitID] = true
		}
		for _, judgment := range judgments {
			if !expected[judgment.UnitID] {
				return nil, errors.New("judgments must match the exact Reviewer Bundle Unit set")
			}
			delete(expected, judgment.UnitID)
		}
	}
	if len(judgments) == 0 {
		return nil, errors.New("at least one quality-check unit_id is required")
	}
	byJudgment := make(map[string]QualityCheckJudgment, len(judgments))
	for _, j := range judgments {
		if j.UnitID == "" {
			return nil, fmt.Errorf("empty or duplicate quality-check unit_id %q", j.UnitID)
		}
		if _, duplicate := byJudgment[j.UnitID]; duplicate {
			return nil, fmt.Errorf("empty or duplicate quality-check unit_id %q", j.UnitID)
		}
		if !validQualityRating(j.Rating) {
			return nil, fmt.Errorf("invalid quality-check rating %q", j.Rating)
		}
		j.Finding = strings.TrimSpace(j.Finding)
		if j.Rating != "A" && j.Finding == "" {
			return nil, errors.New("quality-check finding is required for rating B, C, or D")
		}
		byJudgment[j.UnitID] = j
	}
	// Legacy validation order remains unchanged. Bulk resolves Snapshot kinds
	// first so its independent same-kind gate cannot be masked by catalog or
	// initial-working-set checks. All those existing checks still run below.
	if !heterogeneous && !bound {
		if err := catalog.RequireTranslationInvocation(options.UnitIDs); err != nil {
			return nil, err
		}
	}
	if len(catalog.TranslationScope) > 0 || heterogeneous || bound {
		if options.ReviewerSession == "" {
			return nil, errors.New("独立质量审核记录必须给出 --reviewer-session")
		}
		if err := CheckUnifiedLanguageRole(root, options.Locale, options.ReviewerSession, "reviewer"); err != nil {
			return nil, err
		}
	}
	if stats != nil {
		stats.SnapshotReads++
	}
	snapshot, err := readQualityCheckSnapshotForReview(root, options.Locale, options.SnapshotID, catalog)
	if err != nil {
		return nil, err
	}
	existing, err := readOriginalQualityCheckResults(root, options.Locale, snapshot)
	if err != nil {
		return nil, err
	}
	if err := requireWritableQualityCheckResults(root, snapshot, existing); err != nil {
		return nil, err
	}
	if existing != nil && options.FullRereview {
		return nil, errors.New("full_rereview may only authorize the first results write")
	}
	if options.FullRereview && snapshot.CurrentRevision != nil && !snapshot.rereviewRoot() {
		return nil, errors.New("full rereview requires a new Snapshot bound to the finalized machine baseline")
	}
	if snapshot.rereviewRoot() {
		if options.PreviousSnapshotID != "" || existing != nil && existing.PreviousSnapshotID != "" {
			return nil, errors.New("full rereview Snapshot cannot inherit a language predecessor")
		}
		if !bound || existing == nil && !options.FullRereview {
			return nil, errors.New("full rereview requires its current exact Reviewer Bundle and explicit first record authorization")
		}
	}
	if existing == nil && options.PreviousSnapshotID == "" {
		finalized, err := qualityCheckFinalizedSnapshotIDs(root, options.Locale, catalog)
		if err != nil {
			return nil, err
		}
		hasOtherFinalized := false
		for _, id := range finalized {
			if id != options.SnapshotID {
				hasOtherFinalized = true
				break
			}
		}
		if hasOtherFinalized && !options.FullRereview {
			return nil, errors.New("a finalized Quality Check Snapshot already exists: run quality-check preflight and select --previous-snapshot-id, or explicitly pass --full-rereview to accept repeated review")
		}
	}
	previousSnapshotID, err := resolveQualityCheckResultsLineage(options.SnapshotID, existing, options.PreviousSnapshotID)
	if err != nil {
		return nil, err
	}
	if bound && bundleManifest.PreviousSnapshotID != previousSnapshotID {
		return nil, errors.New("Reviewer Bundle predecessor mismatch")
	}
	if previousSnapshotID == "" && !heterogeneous && !bound {
		if err := catalog.RequireInitialTranslationWorkingSet(options.UnitIDs); err != nil {
			return nil, err
		}
	}
	if existing != nil {
		if existing.Rubric != TranslationQualityRubric {
			return nil, fmt.Errorf("quality-check results use obsolete rubric %q; create a new full Snapshot", existing.Rubric)
		}
		if existing.ReviewerSession != options.ReviewerSession {
			return nil, errors.New("independent Reviewer session changed within Snapshot")
		}
	}
	if options.PreviousSnapshotID != "" {
		if _, err := readQualityCheckSnapshot(root, options.Locale, options.PreviousSnapshotID, false); err != nil {
			return nil, fmt.Errorf("previous quality-check snapshot: %w", err)
		}
	}

	byID := make(map[string]QualityCheckSnapshotUnit, len(snapshot.Units))
	for _, unit := range snapshot.Units {
		byID[unit.UnitID] = unit
	}
	// Use the existing current-world reconciliation reader with one shared
	// receipt context. Distinct Units still receive every exact evidence check.
	evaluation := newQualityCheckEvaluation(root, options.Locale, catalog)
	if err := evaluation.bindAcceptedMachineFacts(snapshot); err != nil {
		return nil, err
	}
	if stats != nil {
		stats.ContextBuilds++
	}
	seenRequested := map[string]bool{}
	selected := make([]QualityCheckSnapshotUnit, 0, len(options.UnitIDs))
	for _, unitID := range options.UnitIDs {
		if unitID == "" || seenRequested[unitID] {
			return nil, fmt.Errorf("empty or duplicate quality-check unit_id %q", unitID)
		}
		seenRequested[unitID] = true
		unit, ok := byID[unitID]
		if !ok {
			return nil, fmt.Errorf("snapshot %q has no unit %q", options.SnapshotID, unitID)
		}
		selected = append(selected, unit)
	}
	if heterogeneous {
		if len(selected) == 0 {
			return nil, errors.New("at least one quality-check Snapshot Unit is required")
		}
		for _, unit := range selected[1:] {
			if unit.UnitKind != selected[0].UnitKind {
				return nil, fmt.Errorf("quality-check heterogeneous judgments must have the same UnitKind; mixed %s and %s are not allowed", selected[0].UnitKind, unit.UnitKind)
			}
		}
		if !bound {
			if err := catalog.RequireTranslationInvocation(options.UnitIDs); err != nil {
				return nil, err
			}
			if previousSnapshotID == "" {
				if err := catalog.RequireInitialTranslationWorkingSet(options.UnitIDs); err != nil {
					return nil, err
				}
			}
		}
	}
	for _, unit := range selected {
		if stats != nil {
			stats.RepositoryEvidenceReads++
		}
		_, evidenceErr := evaluation.readSnapshotUnitRepositoryEvidence(snapshot.SnapshotID, unit)
		if evidenceErr != nil {
			return nil, fmt.Errorf("snapshot index %d (%s) identity: %w", unit.Index, unit.UnitID, evidenceErr)
		}
	}

	results := &QualityCheckResults{
		ReviewerSession: options.ReviewerSession,
		SchemaVersion:   QualityCheckResultsSchemaVersion, EvidenceType: QualityCheckResultsEvidenceType,
		Locale: options.Locale, SnapshotID: options.SnapshotID, PreviousSnapshotID: previousSnapshotID,
		Rubric: TranslationQualityRubric, Results: []QualityCheckResult{},
	}
	if existing != nil {
		*results = *existing
		results.Results = append([]QualityCheckResult(nil), existing.Results...)
		results.PreviousSnapshotID = previousSnapshotID
	}
	existingByID := make(map[string]bool, len(results.Results))
	for _, result := range results.Results {
		existingByID[result.UnitID] = true
	}
	for _, unit := range selected {
		if existingByID[unit.UnitID] {
			return nil, fmt.Errorf("quality-check result already exists for %s", unit.UnitID)
		}
		j := byJudgment[unit.UnitID]
		results.Results = append(results.Results, QualityCheckResult{Index: unit.Index, UnitID: unit.UnitID, Rating: j.Rating, Finding: j.Finding})
	}
	sort.Slice(results.Results, func(i, j int) bool { return results.Results[i].Index < results.Results[j].Index })
	results.ResultCount = len(results.Results)
	manifestData, err := readQualityCheckSnapshotManifest(root, options.Locale, options.SnapshotID)
	if err != nil {
		return nil, err
	}
	results.SnapshotManifestSHA256 = sum(manifestData)
	path := qualityCheckResultsPath(root, options.Locale, options.SnapshotID)
	repositoryPath, err := repositoryRelativePath(root, path)
	if err != nil {
		return nil, err
	}
	if saveEvidence != nil {
		if err := saveEvidence(); err != nil {
			return nil, err
		}
	}
	if stats != nil {
		stats.WriteAttempts++
	}
	if err := writeQualityCheckResults(path, results); err != nil {
		return nil, err
	}
	unitIDs := make([]string, 0, len(selected))
	for _, unit := range selected {
		unitIDs = append(unitIDs, unit.UnitID)
	}
	return &QualityCheckRecordResult{
		Locale: options.Locale, SnapshotID: options.SnapshotID, PreviousSnapshotID: previousSnapshotID,
		Rating: options.Rating, RecordedCount: len(selected), ResultCount: results.ResultCount,
		UnitIDs: unitIDs, Path: repositoryPath,
	}, nil
}

func RecordQualityCheckResultBatch(root string, catalog *Catalog, options QualityCheckRecordBatchOptions) (*QualityCheckRecordResult, error) {
	if options.ReviewerBundle != nil {
		if options.StartIndex != 0 || options.Limit != 0 {
			return nil, errors.New("Reviewer Bundle is mutually exclusive with start_index and limit")
		}
		return RecordQualityCheckResults(root, catalog, QualityCheckRecordOptions{
			ReviewerBundle: options.ReviewerBundle, ReviewerSession: options.ReviewerSession,
			Locale: options.Locale, SnapshotID: options.SnapshotID, PreviousSnapshotID: options.PreviousSnapshotID,
			FullRereview: options.FullRereview, Rating: options.Rating, Finding: options.Finding,
		})
	}
	start := options.StartIndex
	if start == 0 {
		start = 1
	}
	limit := options.Limit
	if limit == 0 {
		limit = DefaultQualityCheckBatchLimit
	}
	if start < 1 || limit < 1 {
		return nil, errors.New("quality-check start_index and limit must be at least 1")
	}
	if limit > DefaultQualityCheckBatchLimit {
		return nil, fmt.Errorf("quality-check limit must not exceed %d", DefaultQualityCheckBatchLimit)
	}
	snapshot, err := readQualityCheckSnapshotForReview(root, options.Locale, options.SnapshotID, catalog)
	if err != nil {
		return nil, err
	}
	if start > len(snapshot.Units) {
		return nil, fmt.Errorf("start_index %d is outside Candidate Snapshot range 1-%d", start, len(snapshot.Units))
	}
	end := start + limit - 1
	if end > len(snapshot.Units) || end < start {
		end = len(snapshot.Units)
	}
	unitIDs := make([]string, 0, end-start+1)
	selected := snapshot.Units[start-1 : end]
	for _, unit := range selected[1:] {
		if unit.UnitKind != selected[0].UnitKind {
			return nil, fmt.Errorf("quality-check record-batch range must not mix %s and %s TranslationUnits", selected[0].UnitKind, unit.UnitKind)
		}
	}
	for _, unit := range selected {
		unitIDs = append(unitIDs, unit.UnitID)
	}
	return RecordQualityCheckResults(root, catalog, QualityCheckRecordOptions{
		ReviewerSession: options.ReviewerSession,
		Locale:          options.Locale, SnapshotID: options.SnapshotID, PreviousSnapshotID: options.PreviousSnapshotID, FullRereview: options.FullRereview,
		UnitIDs: unitIDs, Rating: options.Rating,
		Finding: options.Finding,
	})
}

func BackfillQualityCheckFinding(root string, catalog *Catalog, options QualityCheckFindingBackfillOptions) (*QualityCheckRecordResult, error) {
	finding := strings.TrimSpace(options.Finding)
	if finding == "" {
		return nil, errors.New("quality-check finding must be non-empty")
	}
	snapshot, err := readQualityCheckSnapshotForReview(root, options.Locale, options.SnapshotID, catalog)
	if err != nil {
		return nil, err
	}
	results, err := readOriginalQualityCheckResults(root, options.Locale, snapshot)
	if err != nil {
		return nil, err
	}
	if err := requireWritableQualityCheckResults(root, snapshot, results); err != nil {
		return nil, err
	}
	if results == nil {
		return nil, errors.New("quality-check results do not exist")
	}
	for i := range results.Results {
		result := &results.Results[i]
		if result.UnitID != options.UnitID {
			continue
		}
		unit := snapshot.Units[result.Index-1]
		if _, err := readSnapshotUnitRepositoryEvidence(root, catalog, options.Locale, unit); err != nil {
			return nil, fmt.Errorf("snapshot index %d (%s) identity: %w", unit.Index, unit.UnitID, err)
		}
		if result.Rating == "A" {
			return nil, errors.New("finding backfill is only allowed for an existing B, C, or D result")
		}
		if strings.TrimSpace(result.Finding) != "" {
			return nil, fmt.Errorf("quality-check finding already exists for %s", result.UnitID)
		}
		result.Finding = finding
		path := qualityCheckResultsPath(root, options.Locale, options.SnapshotID)
		if err := writeQualityCheckResults(path, results); err != nil {
			return nil, err
		}
		repoPath, err := repositoryRelativePath(root, path)
		if err != nil {
			return nil, err
		}
		return &QualityCheckRecordResult{Locale: options.Locale, SnapshotID: options.SnapshotID, Rating: result.Rating, RecordedCount: 1, ResultCount: results.ResultCount, UnitIDs: []string{result.UnitID}, Path: repoPath}, nil
	}
	return nil, fmt.Errorf("quality-check result does not exist for %s", options.UnitID)
}

func BuildQualityCheckScope(root string, catalog *Catalog, options QualityCheckScopeOptions) (*QualityCheckScope, error) {
	evaluation := newQualityCheckEvaluation(root, options.Locale, catalog)
	return buildQualityCheckScopeWithEvaluation(evaluation, options)
}

func buildQualityCheckScopeWithEvaluation(evaluation *qualityCheckEvaluation, options QualityCheckScopeOptions) (*QualityCheckScope, error) {
	scope, _, _, err := buildQualityCheckScopeAndSnapshot(evaluation, options)
	return scope, err
}

func buildQualityCheckScopeAndSnapshot(evaluation *qualityCheckEvaluation, options QualityCheckScopeOptions) (*QualityCheckScope, *QualityCheckSnapshotManifest, []byte, error) {
	root, catalog := evaluation.root, evaluation.catalog
	if catalog == nil {
		return nil, nil, nil, errors.New("quality-check catalog is required")
	}
	if err := ValidateLocaleName(options.Locale); err != nil {
		return nil, nil, nil, err
	}
	if err := validateSnapshotID(options.SnapshotID); err != nil {
		return nil, nil, nil, err
	}
	if options.FullRereview && options.PreviousSnapshotID != "" {
		return nil, nil, nil, errors.New("previous_snapshot_id and full_rereview are mutually exclusive")
	}
	current, receipt, data, err := readQualityCheckSnapshotEvidenceBytes(root, options.Locale, options.SnapshotID, true, catalog, evaluation.compatibility)
	if err != nil {
		return nil, nil, nil, err
	}
	scope, err := buildQualityCheckScopeFromPrepared(evaluation, options, current, receipt)
	return scope, current, data, err
}

func buildQualityCheckScopeFromPrepared(evaluation *qualityCheckEvaluation, options QualityCheckScopeOptions, current *QualityCheckSnapshotManifest, receipt *consumedFreshAuthorityReceipt) (*QualityCheckScope, error) {
	root, catalog := evaluation.root, evaluation.catalog

	if err := evaluation.bindAcceptedMachineFacts(current); err != nil {
		return nil, err
	}
	if current.CurrentRevision != nil && current.CurrentRevision.SourceSuccessor != nil {
		evaluation.sourceSuccessors[options.SnapshotID] = current
	}
	var consumedHistory *consumedFreshPrepared
	if receipt != nil {
		evaluation.catalog, consumedHistory = scopeConsumedFreshHistory(root, catalog, current, receipt)
		defer func() {
			evaluation.catalog = catalog
			*consumedHistory = consumedFreshPrepared{}
		}()
		if err := checkCurrentConsumedFreshSnapshot(root, evaluation.catalog, current, receipt); err != nil {
			return nil, err
		}
	}
	currentResults, err := readQualityCheckResults(root, options.Locale, current)
	if err != nil {
		return nil, err
	}
	previousSnapshotID := options.PreviousSnapshotID
	if options.FullRereview && current.CurrentRevision != nil && !current.rereviewRoot() {
		return nil, errors.New("full rereview requires a new Snapshot bound to the finalized machine baseline")
	}
	fullRereview := options.FullRereview || current.rereviewRoot()
	if fullRereview && (previousSnapshotID != "" || currentResults != nil && currentResults.PreviousSnapshotID != "") {
		return nil, errors.New("full rereview cannot change the persisted results lineage")
	}
	if !fullRereview && previousSnapshotID == "" && current.CurrentRevision != nil && current.CurrentRevision.SourceSuccessor != nil {
		previousSnapshotID = filepath.Base(filepath.Dir(current.CurrentRevision.Baseline.Path))
	}
	if !fullRereview && previousSnapshotID == "" && currentResults == nil {
		previousSnapshotID, err = finalizedCarryPredecessor(root, options.Locale, options.SnapshotID)
		if err != nil {
			return nil, err
		}
		if previousSnapshotID == "" && current.CurrentReattestation == nil {
			previousSnapshotID, err = machineBoundPredecessor(root, current)
			if err != nil {
				return nil, err
			}
		}
	}
	if previousSnapshotID != "" {
		if err := validateSnapshotID(previousSnapshotID); err != nil {
			return nil, err
		}
		if previousSnapshotID == options.SnapshotID {
			return nil, errors.New("previous_snapshot_id must differ from snapshot_id")
		}
	}
	if currentResults != nil {
		previousSnapshotID, err = resolveQualityCheckResultsLineage(options.SnapshotID, currentResults, previousSnapshotID)
		if err != nil {
			return nil, err
		}
	}
	if current.CurrentRevision != nil && previousSnapshotID != "" && previousSnapshotID != filepath.Base(filepath.Dir(current.CurrentRevision.Baseline.Path)) {
		return nil, errors.New("mixed Snapshot requires its bound revision predecessor")
	}

	currentByID := map[string]QualityCheckResult{}
	if currentResults != nil {
		for _, result := range currentResults.Results {
			currentByID[result.UnitID] = result
		}
	}
	var previous *QualityCheckSnapshotManifest
	previousEffective := map[string]effectiveQualityCheckResult{}
	if previousSnapshotID != "" {
		if previousSnapshotID == options.SnapshotID {
			return nil, errors.New("quality-check result lineage contains a cycle")
		}
		previous, previousEffective, err = evaluation.previousQualityCheckResults(current, previousSnapshotID, map[string]bool{})
		if err != nil {
			return nil, err
		}
	}

	scope := &QualityCheckScope{
		fullRereview: fullRereview,
		Locale:       options.Locale, SnapshotID: options.SnapshotID, PreviousSnapshotID: previousSnapshotID,
		UnitCount: current.UnitCount, CurrentResultCount: len(currentByID),
		CarryForward: []QualityCheckScopeUnit{}, Pending: []QualityCheckScopeUnit{},
	}
	for _, unit := range current.Units {
		base := QualityCheckScopeUnit{Index: unit.Index, UnitID: unit.UnitID, UnitKind: unit.UnitKind, BatchID: unit.SelectedBatchID}
		if _, err := evaluation.readSnapshotUnitRepositoryEvidence(options.SnapshotID, unit); err != nil {
			if fullRereview {
				return nil, fmt.Errorf("full rereview Snapshot unit %s: %w", unit.UnitID, err)
			}
			base.Reason = QualityCheckScopeReasonIdentityChanged
			base.RequiredAction = QualityCheckActionRequired
			scope.Pending = append(scope.Pending, base)
			continue
		}
		if direct, ok := currentByID[unit.UnitID]; ok {
			if currentResults.Rubric != TranslationQualityRubric {
				base.Reason = QualityCheckScopeReasonRubricChanged
				base.RequiredAction = QualityCheckActionRequired
				scope.Pending = append(scope.Pending, base)
				continue
			}
			base.Rating = direct.Rating
			addQualityCheckRating(scope, direct.Rating)
			if direct.Rating != "A" {
				base.Reason = QualityCheckScopeReasonNonA
				base.RequiredAction = QualityCheckActionRevisionRequired
				scope.Pending = append(scope.Pending, base)
			}
			continue
		}
		prior, ok := previousEffective[unit.UnitID]
		if !fullRereview && current.CurrentReattestation == nil && unit.RepresentationReconciliation != nil && evaluation.membership[options.SnapshotID] == nil && evaluation.sourceSuccessors[options.SnapshotID] == nil {
			prior, ok, err = evaluation.machineCarry(unit, previousSnapshotID, previousEffective)
			if err != nil {
				return nil, err
			}
		}
		if !ok {
			base.Reason = QualityCheckScopeReasonMissing
			// A changed content-addressed Unit ID is a new input, even when
			// the same physical page occupies the predecessor's stable index.
			// Report the lineage without inheriting its rating or finding.
			if previous != nil {
				for _, old := range previous.Units {
					if old.Index == unit.Index && old.UnitKind == unit.UnitKind && old.SourcePath == unit.SourcePath && old.UnitID != unit.UnitID {
						base.Reason = QualityCheckScopeReasonIdentityChanged
					}
				}
			}
			base.RequiredAction = QualityCheckActionRequired
			scope.Pending = append(scope.Pending, base)
			continue
		}
		resolution := GlossaryCompatibilityResolution{Status: "exact"}
		if previous != nil && !prior.currentReattested {
			resolution = evaluation.compatibility.Resolve(previous.GlossarySHA256, current.GlossarySHA256, "tu:"+unit.UnitID)
		}
		if resolution.Status != "exact" && resolution.Status != "compatible" {
			base.Reason = QualityCheckScopeReasonGlossaryChanged
			base.RequiredAction = QualityCheckActionRequired
			scope.Pending = append(scope.Pending, base)
			continue
		}
		if !qualityCheckSnapshotIdentityMatches(unit, prior.unit) {
			base.Reason = QualityCheckScopeReasonIdentityChanged
			base.RequiredAction = QualityCheckActionRequired
			scope.Pending = append(scope.Pending, base)
			continue
		}
		if prior.rubric != TranslationQualityRubric {
			base.Reason = QualityCheckScopeReasonRubricChanged
			base.RequiredAction = QualityCheckActionRequired
			scope.Pending = append(scope.Pending, base)
			continue
		}
		base.Rating = prior.rating
		base.FromSnapshotID = prior.snapshotID
		base.CompatibilityChain = append(append([]GlossaryArchiveReference(nil), prior.compatibilityChain...), resolution.Chain...)
		addQualityCheckRating(scope, prior.rating)
		if prior.rating == "A" {
			scope.CarryForward = append(scope.CarryForward, base)
			continue
		}
		base.Reason = QualityCheckScopeReasonNonA
		base.RequiredAction = QualityCheckActionRevisionRequired
		scope.Pending = append(scope.Pending, base)
	}
	scope.CarryForwardCount = len(scope.CarryForward)
	scope.PendingCount = len(scope.Pending)
	scope.EffectiveCount = scope.ACount + scope.BCount + scope.CCount + scope.DCount
	scope.ReadyForFinalization = scope.ACount == scope.UnitCount && scope.PendingCount == 0
	scope.ReadyForFinalReview = scope.ReadyForFinalization
	if err := evaluation.membershipChecks(); err != nil {
		return nil, err
	}
	if consumedHistory != nil {
		if err := consumedHistory.check(); err != nil {
			return nil, fmt.Errorf("quality-check scope historical reference recheck: %w", err)
		}
	}
	return scope, nil
}

func resolveQualityCheckResultsLineage(snapshotID string, existing *QualityCheckResults, requestedPreviousSnapshotID string) (string, error) {
	if existing == nil {
		return requestedPreviousSnapshotID, nil
	}
	persisted := existing.PreviousSnapshotID
	if requestedPreviousSnapshotID == "" || requestedPreviousSnapshotID == persisted {
		return persisted, nil
	}
	return "", fmt.Errorf(
		"quality-check Snapshot %q results lineage was fixed at the first results write: persisted previous_snapshot_id=%q, requested previous_snapshot_id=%q; resume with the persisted lineage or restart Quality Check recording from the correct Snapshot workflow evidence; do not edit quality-check-results.json",
		snapshotID, persisted, requestedPreviousSnapshotID,
	)
}

func loadEffectiveQualityCheckResults(root, locale, snapshotID string, seen map[string]bool, catalogs ...*Catalog) (*QualityCheckSnapshotManifest, map[string]effectiveQualityCheckResult, error) {
	var catalog *Catalog
	if len(catalogs) > 0 {
		catalog = catalogs[0]
	}
	return newQualityCheckEvaluation(root, locale, catalog).loadEffectiveQualityCheckResults(snapshotID, seen)
}

// Materialize only an already verified immutable original-A proof. This never
// supplies current eligibility. Callers retain their exact dependency rechecks.
func (evaluation *qualityCheckEvaluation) materializeOriginalFinalization(proof *HistoricalFinalizationIntegrity) error {
	f := proof.Finalization
	if !evaluation.originalOnly || f.Locale != evaluation.locale || f.Rubric != TranslationQualityRubric {
		return fmt.Errorf("original-only finalization materialization required")
	}
	// The caller has already verified the original-A proof. Consume its
	// immutable manifest, not the historical decoder that produced that proof.
	ref := GlossaryArchiveReference{
		Path:   filepath.ToSlash(qualityCheckSnapshotManifestPath("", f.Locale, f.SnapshotID)),
		SHA256: f.SnapshotManifestSHA256,
	}
	if f.SnapshotManifestPath != ref.Path || !slices.Contains(proof.References, ref) {
		return fmt.Errorf("original finalization materialization missing exact Snapshot reference")
	}
	data, err := readCompatibilityReference(evaluation.root, ref)
	if err != nil {
		return err
	}
	s, err := parseQualityCheckSnapshotManifest(f.Locale, f.SnapshotID, data)
	if err != nil {
		return err
	}
	if err := checkSnapshotPackageBinding(evaluation.root, nil, s, false); err != nil {
		return err
	}
	if len(f.Units) != s.UnitCount || len(proof.ReviewerGlossaries) != s.UnitCount {
		return fmt.Errorf("original finalization materialization scope mismatch")
	}
	effective := map[string]effectiveQualityCheckResult{}
	for i, accepted := range f.Units {
		if accepted.Rating != "A" || accepted.UnitID != s.Units[i].UnitID || !qualityCheckSnapshotIdentityMatches(accepted.Snapshot, s.Units[i]) {
			return fmt.Errorf("original finalization materialization identity mismatch")
		}
		effective[accepted.UnitID] = effectiveQualityCheckResult{rating: "A", rubric: TranslationQualityRubric, snapshotID: accepted.SourceSnapshotID, unit: accepted.Snapshot}
	}
	evaluation.effective[f.SnapshotID] = effectiveQualityCheckMaterialization{snapshot: s, results: effective, original: proof}
	return nil
}

func (evaluation *qualityCheckEvaluation) loadEffectiveQualityCheckResults(snapshotID string, seen map[string]bool) (*QualityCheckSnapshotManifest, map[string]effectiveQualityCheckResult, error) {
	if evaluation.originalOnly || evaluation.reconciliationInputs != nil {
		return evaluation.materializeEffectiveQualityCheckResults(snapshotID, seen)
	}
	inputs := &reconciliationCurrentInputs{}
	evaluation.reconciliationInputs = inputs
	defer func() { evaluation.reconciliationInputs = nil }()
	snapshot, results, err := evaluation.materializeEffectiveQualityCheckResults(snapshotID, seen)
	if err != nil {
		return nil, nil, err
	}
	if err := inputs.check(); err != nil {
		return nil, nil, err
	}
	return snapshot, results, nil
}

// Only a freshly verified assessment can supply current carry. Never
// reinterpret its historical machine mapping against today's registry.
func (evaluation *qualityCheckEvaluation) reattestedQualityCheckResults(a *CurrentTranslationAuthorization) (*QualityCheckSnapshotManifest, map[string]effectiveQualityCheckResult, error) {
	snapshotID := a.Historical.Finalization.SnapshotID
	s, err := evaluation.catalog.readHistoricalQualityCheckSnapshot(evaluation.root, evaluation.locale, snapshotID)
	if err != nil {
		return nil, nil, err
	}
	effective := map[string]effectiveQualityCheckResult{}
	for i, u := range a.Units {
		if u.Classification == "compatible" && u.Validation == "passed" {
			f := a.Historical.Finalization.Units[i]
			effective[f.UnitID] = effectiveQualityCheckResult{rating: "A", rubric: TranslationQualityRubric, snapshotID: f.SourceSnapshotID, unit: f.Snapshot, currentReattested: true}
		}
	}
	evaluation.effective[snapshotID] = effectiveQualityCheckMaterialization{snapshot: s, results: effective}
	return s, cloneEffectiveQualityCheckResults(effective), nil
}

func (evaluation *qualityCheckEvaluation) materializeEffectiveQualityCheckResults(snapshotID string, seen map[string]bool) (*QualityCheckSnapshotManifest, map[string]effectiveQualityCheckResult, error) {
	if seen[snapshotID] {
		return nil, nil, errors.New("quality-check result lineage contains a cycle")
	}
	if cached, ok := evaluation.effective[snapshotID]; ok {
		if evaluation.stats != nil {
			evaluation.stats.EffectiveCacheHits++
		}
		return cached.snapshot, cloneEffectiveQualityCheckResults(cached.results), nil
	}
	// A sealed accepted scope is an explicit boundary, not another predecessor
	// to traverse. Assess today's exact candidates once; affected/unknown units
	// are omitted from carry and remain pending in the ordinary QC workflow.
	proof, proofErr := loadSealedTranslationHistory(evaluation.root, evaluation.catalog, evaluation.locale, snapshotID)
	if proofErr == nil && proof == nil && evaluation.catalog != nil && len(evaluation.catalog.TranslationScope) > 0 {
		// First migration may expose affected units, so a complete checkpoint
		// cannot exist yet. The same historical/current primitive still carries
		// exact eligible A units into ordinary affected-only QC; it never writes
		// a partial authorization or consults global compatibility inventory.
		if _, err := os.Lstat(qualityCheckFinalizationPath(evaluation.root, evaluation.locale, snapshotID)); err == nil {
			proof, proofErr = VerifyHistoricalQualityCheckFinalization(evaluation.root, evaluation.locale, snapshotID, evaluation.catalog)
		} else if !os.IsNotExist(err) {
			proofErr = err
		}
	}
	if proofErr != nil {
		return nil, nil, proofErr
	} else if proof != nil {
		if evaluation.originalOnly {
			if err := evaluation.materializeOriginalFinalization(proof); err != nil {
				return nil, nil, err
			}
			materialized := evaluation.effective[snapshotID]
			return materialized.snapshot, cloneEffectiveQualityCheckResults(materialized.results), nil
		}
		a, err := assessCurrentTranslationProof(evaluation.root, evaluation.catalog, evaluation.locale, *proof)
		if err != nil {
			return nil, nil, err
		}
		return evaluation.reattestedQualityCheckResults(a)
	}
	seen[snapshotID] = true
	defer delete(seen, snapshotID)
	snapshot, receipt, err := readQualityCheckSnapshotEvidence(evaluation.root, evaluation.locale, snapshotID, false, nil, nil, evaluation.catalog.snapshotConsumedFresh())
	if err != nil {
		return nil, nil, err
	}
	if snapshot.CurrentReattestation != nil && !evaluation.originalOnly {
		if _, bound := evaluation.acceptedMachineFacts[snapshotID]; !bound {
			if err := checkSnapshotReattestation(evaluation.root, evaluation.catalog, snapshot, true, evaluation.reviewLineage); err != nil {
				return nil, nil, err
			}
			if err := evaluation.bindAcceptedMachineFacts(snapshot); err != nil {
				return nil, nil, err
			}
		}
	}
	if snapshot.CurrentRevision != nil && snapshot.CurrentRevision.SourceSuccessor != nil && !evaluation.originalOnly {
		if evaluation.sourceSuccessors[snapshotID] == nil {
			if err := checkSourceSuccessorSnapshot(evaluation.root, evaluation.catalog, snapshot, true); err != nil {
				return nil, nil, err
			}
			evaluation.sourceSuccessors[snapshotID] = snapshot
		}
	}
	catalog, history, err := prepareConsumedFreshHistory(evaluation.root, evaluation.catalog, snapshot, receipt, false)
	if err != nil {
		return nil, nil, err
	}
	// The effective results and any subsequent evidence reads share this
	// evaluation's private Catalog. Its current package stays unchanged.
	evaluation.catalog = catalog
	results, err := readQualityCheckResults(evaluation.root, evaluation.locale, snapshot)
	if err != nil {
		return nil, nil, err
	}
	effective := map[string]effectiveQualityCheckResult{}
	if results == nil {
		if snapshot.rereviewRoot() {
			return snapshot, effective, nil
		}
		previous, err := finalizedCarryPredecessor(evaluation.root, evaluation.locale, snapshotID)
		if err != nil {
			return nil, nil, err
		}
		results = &QualityCheckResults{PreviousSnapshotID: previous}
		if previous == "" && snapshot.CurrentRevision != nil && (snapshot.CurrentRevision.SourceSuccessor != nil || snapshot.CurrentReattestation != nil) {
			results.PreviousSnapshotID = filepath.Base(filepath.Dir(snapshot.CurrentRevision.Baseline.Path))
		}
		if results.PreviousSnapshotID == "" && snapshot.CurrentReattestation == nil {
			results.PreviousSnapshotID, err = machineBoundPredecessor(evaluation.root, snapshot)
			if err != nil {
				return nil, nil, err
			}
		}
	}
	if results.PreviousSnapshotID != "" {
		previous, inherited, err := evaluation.previousQualityCheckResults(snapshot, results.PreviousSnapshotID, seen)
		if err != nil {
			return nil, nil, err
		}
		for _, unit := range snapshot.Units {
			prior, ok := inherited[unit.UnitID]
			if unit.RepresentationReconciliation != nil && evaluation.membership[snapshot.SnapshotID] == nil && snapshot.CurrentReattestation == nil && (snapshot.CurrentRevision == nil || snapshot.CurrentRevision.SourceSuccessor == nil) {
				prior, ok, err = evaluation.machineCarry(unit, results.PreviousSnapshotID, inherited)
				if err != nil {
					return nil, nil, err
				}
			}
			// Missing or displaced judgments cannot carry. In particular an
			// affected row has no prior A to resolve through compatibility.
			if !ok || !qualityCheckSnapshotIdentityMatches(unit, prior.unit) {
				continue
			}
			resolution := GlossaryCompatibilityResolution{Status: "exact"}
			if !prior.currentReattested {
				compatibility := evaluation.compatibility
				if evaluation.originalOnly && compatibility.historicalSHA == "" {
					compatibility = PrepareGlossaryCompatibility(evaluation.root, evaluation.locale, evaluation.catalog)
					compatibility.historicalSHA = snapshot.GlossarySHA256
				}
				resolution = compatibility.Resolve(previous.GlossarySHA256, snapshot.GlossarySHA256, "tu:"+unit.UnitID)
			}
			if resolution.Status == "exact" || prior.rating == "A" && resolution.Status == "compatible" {
				prior.compatibilityChain = append(append([]GlossaryArchiveReference(nil), prior.compatibilityChain...), resolution.Chain...)
				effective[unit.UnitID] = prior
			}
		}
	}
	for _, result := range results.Results {
		unit := snapshot.Units[result.Index-1]
		effective[result.UnitID] = effectiveQualityCheckResult{rating: result.Rating, finding: result.Finding, rubric: results.Rubric, snapshotID: snapshotID, unit: unit}
	}
	if evaluation.stats != nil {
		evaluation.stats.EffectiveMaterializations[snapshotID]++
	}
	if err := evaluation.membershipChecks(); err != nil {
		return nil, nil, err
	}
	if history != nil {
		if err := history.check(); err != nil {
			return nil, nil, fmt.Errorf("effective Quality Check historical reference recheck: %w", err)
		}
	}
	evaluation.effective[snapshotID] = effectiveQualityCheckMaterialization{snapshot: snapshot, results: cloneEffectiveQualityCheckResults(effective)}
	return snapshot, effective, nil
}

func readOriginalQualityCheckResults(root, locale string, snapshot *QualityCheckSnapshotManifest) (*QualityCheckResults, error) {
	path := filepath.ToSlash(qualityCheckResultsPath("", locale, snapshot.SnapshotID))
	data, err := readCompatibilityFile(root, path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read quality-check results %q: %w", snapshot.SnapshotID, err)
	}
	var results QualityCheckResults
	if err := contentidentity.StrictJSON(data, &results); err != nil {
		return nil, fmt.Errorf("parse quality-check results %q: %w", snapshot.SnapshotID, err)
	}
	manifestData, err := readQualityCheckSnapshotManifest(root, locale, snapshot.SnapshotID)
	if err != nil {
		return nil, err
	}
	if (results.SchemaVersion != QualityCheckResultsSchemaVersion && results.SchemaVersion != legacyQualityCheckResultsSchemaVersion) || results.EvidenceType != QualityCheckResultsEvidenceType ||
		results.Locale != locale || results.SnapshotID != snapshot.SnapshotID || results.SnapshotManifestSHA256 != sum(manifestData) ||
		results.Rubric == "" || results.ResultCount != len(results.Results) {
		return nil, fmt.Errorf("quality-check results %q have incompatible identity", snapshot.SnapshotID)
	}
	if results.PreviousSnapshotID != "" {
		if snapshot.rereviewRoot() {
			return nil, fmt.Errorf("full rereview Snapshot cannot inherit a language predecessor")
		}
		if err := validateSnapshotID(results.PreviousSnapshotID); err != nil || results.PreviousSnapshotID == snapshot.SnapshotID {
			return nil, fmt.Errorf("quality-check results %q have invalid previous_snapshot_id", snapshot.SnapshotID)
		}
	}
	seen := map[string]bool{}
	lastIndex := 0
	for _, result := range results.Results {
		if result.Index <= lastIndex || result.Index < 1 || result.Index > len(snapshot.Units) || seen[result.UnitID] {
			return nil, fmt.Errorf("quality-check results %q have unstable or duplicate result identity", snapshot.SnapshotID)
		}
		unit := snapshot.Units[result.Index-1]
		if result.UnitID != unit.UnitID || !validQualityRating(result.Rating) {
			return nil, fmt.Errorf("quality-check results %q do not match Candidate Snapshot at index %d", snapshot.SnapshotID, result.Index)
		}
		if results.SchemaVersion >= QualityCheckResultsSchemaVersion && result.Rating != "A" && strings.TrimSpace(result.Finding) == "" {
			return nil, fmt.Errorf("quality-check results %q require finding for rating %s at index %d", snapshot.SnapshotID, result.Rating, result.Index)
		}
		seen[result.UnitID] = true
		lastIndex = result.Index
	}
	return &results, nil
}

func writeQualityCheckResults(path string, results *QualityCheckResults) error {
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".quality-check-results-*")
	if err != nil {
		return fmt.Errorf("create quality-check results: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(0644); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("chmod quality-check results: %w", err)
	}
	if _, err := temporary.Write(append(data, '\n')); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write quality-check results: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close quality-check results: %w", err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("commit quality-check results: %w", err)
	}
	return nil
}

func qualityCheckSnapshotManifestPath(root, locale, snapshotID string) string {
	return filepath.Join(root, "data", "quality-check-snapshots", locale, snapshotID, "manifest.json")
}

func qualityCheckResultsPath(root, locale, snapshotID string) string {
	return filepath.Join(root, "data", "quality-check-snapshots", locale, snapshotID, "quality-check-results.json")
}

func qualityCheckSnapshotIdentityMatches(current, prior QualityCheckSnapshotUnit) bool {
	return current.UnitID == prior.UnitID && current.UnitKind == prior.UnitKind && current.SelectedBatchID == prior.SelectedBatchID &&
		current.SourcePath == prior.SourcePath && current.SourceSHA256 == prior.SourceSHA256 &&
		current.CandidatePath == prior.CandidatePath && current.CandidateSHA256 == prior.CandidateSHA256 &&
		current.ValidationPath == prior.ValidationPath && current.ValidationSHA256 == prior.ValidationSHA256 &&
		current.Attempt == prior.Attempt && reflect.DeepEqual(current.RepresentationReconciliation, prior.RepresentationReconciliation)
}

func validQualityRating(rating string) bool {
	return rating == "A" || rating == "B" || rating == "C" || rating == "D"
}

func addQualityCheckRating(scope *QualityCheckScope, rating string) {
	switch rating {
	case "A":
		scope.ACount++
	case "B":
		scope.BCount++
	case "C":
		scope.CCount++
	case "D":
		scope.DCount++
	}
}
