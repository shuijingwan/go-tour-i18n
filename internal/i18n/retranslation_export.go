package i18n

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

const (
	// Bounded continuation, recovery and revision share this limit.
	DefaultRetranslationExportLimit = 60
	MaxRetranslationExportLimit     = 60

	RetranslationReexportReasonGlossaryInputStale = "glossary_input_stale"
)

type RetranslationGenerator string

const (
	RetranslationGeneratorCodex   RetranslationGenerator = "codex"
	RetranslationGeneratorChatGPT RetranslationGenerator = "chatgpt"
)

type RetranslationExportOptions struct {
	RepresentationBridgeID string
	Locale                 string
	BatchID                string
	Generator              RetranslationGenerator
	UnitIDs                []string
	UnitKind               UnitKind
	Limit                  int
	CompleteInitial        bool
	AllowReexport          bool
	PreviousSnapshotID     string
	SurfaceReopenID        string
	GlossaryStale          bool
}

type RetranslationBatchUnit struct {
	RepresentationBridge    *GlossaryArchiveReference        `json:"representation_bridge,omitempty"`
	GenerationOrigin        *TranslationUnitGenerationOrigin `json:"generation_origin,omitempty"`
	UnitID                  string                           `json:"unit_id"`
	UnitKind                UnitKind                         `json:"unit_kind"`
	SourcePath              string                           `json:"source_path"`
	SourceSHA256            string                           `json:"source_sha256"`
	InputPath               string                           `json:"input_path"`
	InputSHA256             string                           `json:"input_sha256"`
	ProtectedTokenCount     int                              `json:"protected_token_count"`
	PreviousSnapshotID      string                           `json:"previous_snapshot_id,omitempty"`
	RevisionFeedbackSource  string                           `json:"revision_feedback_source,omitempty"`
	RevisionAuthorizationID string                           `json:"revision_authorization_id,omitempty"`
	PreviousRating          string                           `json:"previous_rating,omitempty"`
	PreviousFinding         string                           `json:"previous_finding,omitempty"`
	PreviousReviewDecision  string                           `json:"previous_review_decision,omitempty"`
	PreviousReviewSummary   string                           `json:"previous_review_summary,omitempty"`
	PreviousReviewIssues    []string                         `json:"previous_review_issues,omitempty"`
	PreviousReviewPath      string                           `json:"previous_review_path,omitempty"`
	PreviousReviewSHA256    string                           `json:"previous_review_sha256,omitempty"`
	ReexportReason          string                           `json:"reexport_reason,omitempty"`
	PreviousBatchID         string                           `json:"previous_batch_id,omitempty"`
	PreviousInputPath       string                           `json:"previous_input_path,omitempty"`
	PreviousInputSHA256     string                           `json:"previous_input_sha256,omitempty"`
	PreviousProtectedTokens int                              `json:"previous_protected_token_count,omitempty"`
}

type RetranslationBatchManifest struct {
	TransportRecovery *TransportRecoveryReference `json:"transport_recovery,omitempty"`
	SchemaVersion     int                         `json:"schema_version"`
	BatchID           string                      `json:"batch_id"`
	Locale            string                      `json:"locale"`
	ProtectionMode    string                      `json:"protection_mode"`
	ArtifactEOF       string                      `json:"artifact_eof,omitempty"`
	UnitKind          UnitKind                    `json:"unit_kind"`
	UnitCount         int                         `json:"unit_count"`
	Units             []RetranslationBatchUnit    `json:"units"`
}

type RetranslationExportResult struct {
	TransportRecovery  *TransportRecoveryReference `json:"transport_recovery,omitempty"`
	PredecessorBatchID string                      `json:"predecessor_batch,omitempty"`
	Locale             string                      `json:"locale"`
	BatchID            string                      `json:"batch_id,omitempty"`
	BatchPath          string                      `json:"batch_path,omitempty"`
	UnitKind           UnitKind                    `json:"unit_kind,omitempty"`
	UnitCount          int                         `json:"unit_count"`
	UnitIDs            []string                    `json:"unit_ids,omitempty"`
	AllExported        bool                        `json:"all_exported"`
}

type preparedRetranslationInput struct {
	unit   *TranslationUnit
	text   string
	path   string
	hash   string
	tokens int
}

type exportedRetranslationUnit struct {
	BatchID      string
	SourceSHA256 string
	batchNumber  int
	numbered     bool
}

type retranslationStatus struct {
	StaleSource bool
	ReadySource bool
}

type revisionFeedback struct {
	source       string
	rating       string
	finding      string
	decision     string
	summary      string
	issues       []string
	reviewPath   string
	reviewSHA256 string
}

type glossaryStaleProvenance struct {
	batchID             string
	inputPath           string
	inputSHA256         string
	protectedTokenCount int
}

// ExportRetranslationBatch writes one isolated batch of Default protected
// inputs without invoking a model or changing formal translation state.
func ExportRetranslationBatch(root string, catalog *Catalog, options RetranslationExportOptions) (*RetranslationExportResult, error) {
	if catalog == nil {
		return nil, errors.New("retranslation catalog is required")
	}
	if options.Locale == "" {
		return nil, errors.New("retranslation locale is required")
	}
	if err := ValidateLocaleName(options.Locale); err != nil {
		return nil, err
	}
	generator := options.Generator
	if generator == "" {
		generator = RetranslationGeneratorCodex
	}
	if err := ValidateRetranslationGenerator(generator); err != nil {
		return nil, err
	}
	if options.UnitKind != "" && options.UnitKind != UnitKindPage && options.UnitKind != UnitKindExample {
		return nil, fmt.Errorf("不支持的翻译单元类型 %q；只支持 page 或 example", options.UnitKind)
	}
	if options.AllowReexport && len(options.UnitIDs) == 0 {
		return nil, errors.New("--allow-reexport requires at least one --id")
	}
	if options.GlossaryStale && !options.AllowReexport {
		return nil, errors.New("--glossary-stale requires --allow-reexport")
	}
	if options.GlossaryStale && (options.PreviousSnapshotID != "" || options.SurfaceReopenID != "") {
		return nil, errors.New("--glossary-stale cannot be combined with Quality Check or Surface Review revision authorization")
	}
	if options.PreviousSnapshotID != "" && !options.AllowReexport {
		return nil, errors.New("--previous-snapshot-id requires --allow-reexport revision mode")
	}
	if options.SurfaceReopenID != "" && (options.PreviousSnapshotID == "" || !options.AllowReexport) {
		return nil, errors.New("--surface-reopen-id requires --allow-reexport and --previous-snapshot-id")
	}
	limit := options.Limit
	if limit == 0 {
		limit = DefaultRetranslationExportLimit
	}
	if limit < 1 {
		return nil, errors.New("retranslation export limit must be greater than zero")
	}
	if limit > MaxRetranslationExportLimit {
		return nil, fmt.Errorf("retranslation export limit must not exceed %d", MaxRetranslationExportLimit)
	}
	tryComplete := options.CompleteInitial && options.Limit == 0 && !options.AllowReexport && catalog.completeInitialInventory()
	if !tryComplete && len(options.UnitIDs) > MaxRetranslationExportLimit {
		return nil, fmt.Errorf("a retranslation batch must not contain more than %d TranslationUnits", MaxRetranslationExportLimit)
	}
	if _, _, err := LoadLanguageAuditPolicy(root, options.Locale, nil); err != nil {
		return nil, err
	}
	if err := RequireNewLanguageGlossaryReview(root, options.Locale); err != nil {
		return nil, fmt.Errorf("retranslation export requires current Glossary Review coverage: %w", err)
	}
	exactQCRevision := options.AllowReexport && options.PreviousSnapshotID != "" &&
		options.SurfaceReopenID == "" && !options.GlossaryStale
	var sourceProjection GlossaryArchiveReference
	var sourceScope bool
	if len(options.UnitIDs) > 0 && !options.AllowReexport {
		projection, changes, err := sourceSuccessorInventory(root, catalog)
		if err != nil {
			return nil, err
		}
		changed := map[string]int{}
		for _, row := range changes {
			changed[row.After] = row.Index
		}
		for _, id := range options.UnitIDs {
			sourceScope = sourceScope || changed[id] != 0
		}
		if sourceScope {
			if len(changed) != len(options.UnitIDs) {
				return nil, fmt.Errorf("explicit source successor export must match the complete adopted Page delta")
			}
			seen := map[string]bool{}
			for _, id := range options.UnitIDs {
				if changed[id] == 0 || seen[id] {
					return nil, fmt.Errorf("invalid or duplicate Unit in adopted Page delta: %s", id)
				}
				seen[id] = true
			}
			options.UnitIDs = slices.Clone(options.UnitIDs)
			slices.SortFunc(options.UnitIDs, func(a, b string) int { return changed[a] - changed[b] })
			sourceProjection = projection
		}
	}
	tryComplete = tryComplete && !sourceScope
	var initialProgress *TranslationUnitProgress
	if len(catalog.TranslationScope) > 0 && !options.AllowReexport && !sourceScope {
		progress, err := BuildTranslationUnitProgress(root, catalog, options.Locale)
		if err != nil {
			return nil, err
		}
		if progress.RestoreFailed+progress.ValidationFailed+progress.Stale > 0 {
			return nil, fmt.Errorf("先恢复精确失败/过期单元，不启动下一批生成")
		}
		initialProgress = progress
	}

	base := filepath.Join(root, "data", "retranslation-runs", options.Locale)
	if _, err := LocalTransportPath(filepath.Join(base, ".inventory")); err != nil {
		return nil, err
	}
	unlock, err := lockRetranslationBatchNamespace(root)
	if err != nil {
		return nil, err
	}
	defer unlock()
	// Exact history selection is independent of the authority to export:
	// source successors require the adopted delta, and QC revisions require
	// the selected predecessor's current findings and machine evidence below.
	var historyUnitIDs []string
	if sourceScope || exactQCRevision {
		historyUnitIDs = options.UnitIDs
	}
	// A bridge can supersede a strictly export-only predecessor branch. Defer
	// those conflicts until its independent, current revision authority is proved.
	currentRevision := exactQCRevision && options.RepresentationBridgeID == "" && len(options.UnitIDs) > 0
	for _, id := range options.UnitIDs {
		u, err := catalog.Unit(id)
		if err != nil {
			return nil, err
		}
		_, capable := u.Adapter.(currentRevisionProjector)
		currentRevision = currentRevision && capable && u.Kind == UnitKindPage
	}
	var bridgePriorExports map[string]*RetranslationBatchManifest
	if exactQCRevision && (options.RepresentationBridgeID != "" || currentRevision) {
		bridgePriorExports = map[string]*RetranslationBatchManifest{}
	}
	exported, nextNumber, err := scanRetranslationBatchesForExport(root, base, options.Locale, catalog, options, historyUnitIDs, bridgePriorExports)
	if err != nil {
		return nil, err
	}
	if currentRevision {
		for id, m := range bridgePriorExports {
			if m.ProtectionMode != "default" || m.TransportRecovery != nil {
				return nil, fmt.Errorf("revision predecessor already exported in batch %s", id)
			}
		}
	}
	var statuses map[string]retranslationStatus
	if !exactQCRevision {
		statuses, err = retranslationStatuses(root, options.Locale, catalog)
		if err != nil {
			return nil, err
		}
	}
	if initialProgress != nil {
		for _, row := range initialProgress.Units {
			if row.Status == "passed" {
				statuses[row.UnitID] = retranslationStatus{ReadySource: true}
				for _, id := range options.UnitIDs {
					if id == row.UnitID {
						return nil, fmt.Errorf("%s: current passed candidate already exists; exact revision authority required", id)
					}
				}
			}
		}
	}
	var units []*TranslationUnit
	complete := false
	if tryComplete {
		kind := options.UnitKind
		if kind == "" && len(options.UnitIDs) > 0 {
			u, lookupErr := catalog.Unit(options.UnitIDs[0])
			if lookupErr != nil {
				return nil, lookupErr
			}
			kind = u.Kind
		}
		inventory, selectErr := completeInitialRetranslationUnits(catalog, kind, exported, statuses)
		if selectErr != nil {
			return nil, selectErr
		}
		complete = len(inventory) > 0
		if complete {
			units = inventory
			if len(options.UnitIDs) > 0 && !sameUnitSet(options.UnitIDs, units) {
				return nil, fmt.Errorf("explicit initial export must match the complete eligible same-kind Unit set")
			}
		}
	}
	if !complete {
		if len(options.UnitIDs) > MaxRetranslationExportLimit {
			return nil, fmt.Errorf("a retranslation batch must not contain more than %d TranslationUnits", MaxRetranslationExportLimit)
		}
		units, err = selectRetranslationUnits(catalog, options.UnitIDs, options.UnitKind, exported, statuses, limit, options.AllowReexport)
	}
	if err != nil {
		return nil, err
	}
	if len(units) == 0 {
		return &RetranslationExportResult{Locale: options.Locale, AllExported: true}, nil
	}
	if sourceScope {
		if _, err := readCompatibilityReference(root, sourceProjection); err != nil {
			return nil, err
		}
	}
	ids := []string{}
	for _, u := range units {
		ids = append(ids, u.ID)
	}
	if !complete {
		if err := catalog.RequireTranslationInvocation(ids); err != nil {
			return nil, err
		}
		// Glossary-stale and bounded continuation retain their scheduling policy.
		if options.PreviousSnapshotID == "" {
			if err := catalog.RequireInitialTranslationWorkingSet(ids); err != nil {
				return nil, err
			}
		}
	}
	if initialProgress != nil && !complete {
		firstGroup := ""
		for _, row := range initialProgress.Units {
			if row.Status == "passed" {
				continue
			}
			for _, adapted := range catalog.Adapted {
				if adapted.Unit.ID == row.UnitID {
					firstGroup = adapted.WorkingSet
				}
			}
			break
		}
		for _, id := range ids {
			for _, adapted := range catalog.Adapted {
				if adapted.Unit.ID == id && firstGroup != "" && adapted.WorkingSet != firstGroup {
					return nil, fmt.Errorf("前一批页面尚未全部机器校验通过，不启动下一批生成")
				}
			}
		}
	}
	revisionFeedbackByID := map[string]revisionFeedback{}
	var surfaceReopen *QualityCheckSurfaceReopen
	var revisionSnapshot *QualityCheckSnapshotManifest
	var integratedHistory *HistoricalFinalizationIntegrity
	var withdrawal *RetranslationTermination
	if options.SurfaceReopenID != "" {
		checked, err := verifyQualityCheckSurfaceReopen(root, catalog, options.Locale, options.SurfaceReopenID, true)
		if err != nil {
			return nil, err
		}
		surfaceReopen, integratedHistory = checked.receipt, checked.integratedHistory
		withdrawal = checked.withdrawal
		if withdrawal != nil {
			if options.BatchID != withdrawal.SurfaceWithdrawal.SuccessorBatchID ||
				!strings.HasPrefix(options.BatchID, string(generator)+"-") {
				return nil, fmt.Errorf("Surface withdrawal requires its explicitly authorized successor batch and provider")
			}
			if err := requireAvailableSurfaceSuccessorBatch(root, options.Locale, options.BatchID); err != nil {
				return nil, err
			}
		}
		if surfaceReopen.PreviousSnapshotID != options.PreviousSnapshotID {
			return nil, errors.New("surface reopen predecessor does not match --previous-snapshot-id")
		}
		want := map[string]bool{}
		for _, unit := range surfaceReopen.Units {
			want[unit.UnitID] = true
		}
		if len(want) != len(units) {
			return nil, errors.New("revision unit set must exactly match surface reopen scope")
		}
		for i, unit := range units {
			if !want[unit.ID] || surfaceReopen.AuthoritySource == CurrentValidationAuthority && surfaceReopen.Units[i].UnitID != unit.ID {
				return nil, errors.New("revision unit set must exactly match surface reopen scope")
			}
		}
	}
	var consumedHistory *consumedFreshPrepared
	if integratedHistory != nil {
		if err := checkSurfaceReopenBranches(root, surfaceReopen, integratedHistory, withdrawal); err != nil {
			return nil, err
		}
		// The shared Reopen reader already verified current authorization,
		// original A, and each exact finding artifact in its historical world.
		for _, unit := range surfaceReopen.Units {
			revisionFeedbackByID[unit.UnitID] = surfaceReopenRevisionFeedback(surfaceReopen, unit.UnitID)
		}
	} else if options.PreviousSnapshotID != "" {
		snapshot, receipt, err := readQualityCheckSnapshotEvidence(root, options.Locale, options.PreviousSnapshotID, false, nil, nil)
		if err != nil {
			return nil, fmt.Errorf("previous Quality Check Snapshot: %w", err)
		}
		revisionSnapshot = snapshot
		predecessorCatalog := catalog
		if surfaceReopen != nil && surfaceReopen.ReplacementContext != nil {
			resolution, err := replacementResolution(root, catalog, surfaceReopen.ReplacementContext)
			if err != nil {
				return nil, err
			}
			predecessorCatalog = resolution.HistoricalCatalog
		}
		if surfaceReopen == nil {
			predecessorCatalog, consumedHistory = scopeConsumedFreshHistory(root, predecessorCatalog, snapshot, receipt)
			if consumedHistory != nil {
				defer func() { *consumedHistory = consumedFreshPrepared{} }()
			}
		}
		evaluation := newQualityCheckEvaluation(root, options.Locale, predecessorCatalog)
		if surfaceReopen != nil && (isFreshRepresentationGeneration(surfaceReopen) || surfaceReopen.AuthoritySource == CurrentValidationAuthority) {
			// Current eligibility was separately proved by the shared authority.
			// Revision is anchored to the immutable original A, not a forged B/C/D.
			evaluation.originalOnly = true
			if surfaceReopen.AuthoritySource == CurrentValidationAuthority {
				a, err := decodeCurrentValidationAssessment(surfaceReopen.CurrentValidation)
				if err != nil {
					return nil, err
				}
				if err := evaluation.materializeOriginalFinalization(&a.Historical); err != nil {
					return nil, err
				}
			}
		}
		effectiveSnapshot, effectiveResults, err := evaluation.loadEffectiveQualityCheckResults(options.PreviousSnapshotID, map[string]bool{})
		if err != nil {
			return nil, err
		}
		if effectiveSnapshot.SnapshotID != snapshot.SnapshotID || effectiveSnapshot.GlossarySHA256 != snapshot.GlossarySHA256 {
			return nil, errors.New("effective Quality Check Snapshot identity mismatch")
		}
		// Finish all initial independent working sets before concentrated
		// revision. Explicit Surface recovery retains its separate authority.
		if (len(catalog.TranslationScope) > 0 || snapshot.rereviewRoot()) && options.SurfaceReopenID == "" && len(effectiveResults) != snapshot.UnitCount {
			return nil, errors.New("首轮独立质量审核尚未覆盖全部翻译单元；完成全部初审后再集中修订")
		}
		byID := map[string]QualityCheckSnapshotUnit{}
		for _, u := range snapshot.Units {
			byID[u.UnitID] = u
		}
		for _, unit := range units {
			predecessorID := unit.ID
			if surfaceReopen != nil {
				predecessorID = surfaceReopen.predecessorUnitID(unit.ID)
			}
			snapshotUnit, ok := byID[predecessorID]
			if !ok {
				return nil, fmt.Errorf("revision unit %s is absent from previous Snapshot", unit.ID)
			}
			if _, err := evaluation.readSnapshotUnitRepositoryEvidence(options.PreviousSnapshotID, snapshotUnit); err != nil {
				return nil, fmt.Errorf("previous Snapshot unit %s identity: %w", unit.ID, err)
			}
			result, ok := effectiveResults[predecessorID]
			if !ok {
				return nil, fmt.Errorf("revision unit %s has no effective Quality Check result in previous Snapshot %s", unit.ID, options.PreviousSnapshotID)
			}
			if result.rubric != TranslationQualityRubric || !qualityCheckSnapshotIdentityMatches(snapshotUnit, result.unit) {
				return nil, fmt.Errorf("revision unit %s has no current, identity-matching effective Quality Check result in previous Snapshot %s", unit.ID, options.PreviousSnapshotID)
			}
			if result.rating != "A" {
				if surfaceReopen != nil && surfaceReopen.AuthoritySource != "quality-check" {
					return nil, fmt.Errorf("surface reopen unit %s is already non-A and must use ordinary Quality Check revision feedback", unit.ID)
				}
				if strings.TrimSpace(result.finding) == "" {
					return nil, fmt.Errorf("revision unit %s has no finding in previous Snapshot %s; backfill it first", unit.ID, options.PreviousSnapshotID)
				}
				revisionFeedbackByID[unit.ID] = revisionFeedback{source: "quality_check", rating: result.rating, finding: result.finding}
				if surfaceReopen != nil {
					ref := surfaceReopen.revisionEvidence()
					revisionFeedbackByID[unit.ID] = revisionFeedback{source: QCRepresentationFeedback, rating: result.rating, finding: result.finding, decision: "representation-reconciled", summary: surfaceReopen.ReopenID, reviewPath: ref.Path, reviewSHA256: ref.SHA256}
				}
				continue
			}
			if surfaceReopen != nil {
				revisionFeedbackByID[unit.ID] = surfaceReopenRevisionFeedback(surfaceReopen, unit.ID)
				continue
			}
			return nil, fmt.Errorf("revision unit %s is not eligible from previous Snapshot %s: Quality Check is already A; new revision export requires Quality Check B/C/D feedback", unit.ID, options.PreviousSnapshotID)
		}
	}

	var bridgeRef *GlossaryArchiveReference
	bridgeUnits := map[string]bool{}
	if options.RepresentationBridgeID != "" {
		if !options.AllowReexport || options.PreviousSnapshotID == "" || options.SurfaceReopenID != "" || options.GlossaryStale || len(options.UnitIDs) == 0 {
			return nil, fmt.Errorf("exclusive ordinary QC bridge revision required")
		}
		if !reviewIDPattern.MatchString(options.RepresentationBridgeID) {
			return nil, fmt.Errorf("invalid bridge ID")
		}
		path := filepath.ToSlash(filepath.Join("data/quality-check-reopens", options.Locale, options.RepresentationBridgeID+".json"))
		ref, err := successorReference(root, path)
		if err != nil {
			return nil, err
		}
		receipt, _, err := readSameUnitBridgeForInvocation(root, catalog, options.Locale, ref)
		if err != nil {
			return nil, err
		}
		if receipt.PreviousSnapshotID != options.PreviousSnapshotID || len(receipt.Units) == 0 {
			return nil, fmt.Errorf("bridge revision exact-set mismatch")
		}
		for _, bound := range receipt.Units {
			feedback, requested := revisionFeedbackByID[bound.UnitID]
			if !requested || bridgeUnits[bound.UnitID] || bound.PreviousRating != feedback.rating || bound.Finding != feedback.finding || feedback.source != "quality_check" {
				return nil, fmt.Errorf("bridge revision per-Unit finding mismatch")
			}
			bridgeUnits[bound.UnitID] = true
		}
		bridgeRef = &ref
	}
	batchID := options.BatchID
	if batchID == "" {
		batchID = fmt.Sprintf("%s-%s-%03d", generator, options.Locale, nextNumber)
	}
	if err := validateBatchID(batchID); err != nil {
		return nil, err
	}
	if err := requireActiveRetranslationBranch(root, options.Locale, batchID); err != nil {
		return nil, err
	}
	finalDir := filepath.Join(base, batchID)
	if err := requireMissingBatchDirectory(finalDir); err != nil {
		return nil, err
	}

	glossary, err := LoadGlossary(root, options.Locale)
	if err != nil {
		return nil, err
	}
	var latest *latestRetranslationUnits
	if options.GlossaryStale {
		latest, err = selectLatestRetranslationUnits(root, catalog, options.Locale)
		if err != nil {
			return nil, fmt.Errorf("glossary-stale recovery latest candidate selection: %w", err)
		}
	}
	prepared := make([]preparedRetranslationInput, 0, len(units))
	glossaryStaleByID := map[string]glossaryStaleProvenance{}
	for _, unit := range units {
		if sum(unit.Source) != unit.SourceSHA256 {
			return nil, fmt.Errorf("%s: hydrated source hash mismatch", unit.ID)
		}
		if unit.Kind == UnitKindExample {
			hasContent, err := hasTranslatableGoExampleComment(unit.Source)
			if err != nil {
				return nil, fmt.Errorf("%s: 检查可翻译自然语言注释: %w", unit.ID, err)
			}
			if !hasContent {
				return nil, fmt.Errorf("示例翻译单元 %s 没有需要翻译的普通自然语言注释", unit.ID)
			}
		}
		protected, err := prepareTranslationUnitInput(unit, glossary)
		if err != nil {
			return nil, fmt.Errorf("%s: 准备受保护输入: %w", unit.ID, err)
		}
		inputPath := filepath.ToSlash(filepath.Join("inputs", retranslationUnitInputName(unit)))
		input := canonicalizeRetranslationArtifactEOF([]byte(protected.Text))
		if options.GlossaryStale {
			provenance, err := validateGlossaryStaleRetranslationUnit(root, options.Locale, unit, input, latest)
			if err != nil {
				return nil, err
			}
			glossaryStaleByID[unit.ID] = provenance
		}
		prepared = append(prepared, preparedRetranslationInput{
			unit: unit, text: string(input), path: inputPath,
			hash: sum(input), tokens: len(protected.Tokens),
		})
	}

	if err := os.MkdirAll(base, 0755); err != nil {
		return nil, fmt.Errorf("create retranslation locale directory: %w", err)
	}
	staging, err := os.MkdirTemp(base, "."+batchID+".staging-")
	if err != nil {
		return nil, fmt.Errorf("create retranslation staging directory: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.RemoveAll(staging)
		}
	}()
	if err := os.Mkdir(filepath.Join(staging, "inputs"), 0755); err != nil {
		return nil, fmt.Errorf("create retranslation inputs directory: %w", err)
	}
	manifest := RetranslationBatchManifest{
		SchemaVersion: 2, BatchID: batchID, Locale: options.Locale,
		ProtectionMode: "default", ArtifactEOF: retranslationArtifactEOFSingleLF, UnitKind: prepared[0].unit.Kind,
		UnitCount: len(prepared), Units: make([]RetranslationBatchUnit, 0, len(prepared)),
	}
	if currentRevision {
		manifest.ProtectionMode = currentRevisionProtection
	}
	unitIDs := make([]string, 0, len(prepared))
	for _, input := range prepared {
		if err := os.WriteFile(filepath.Join(staging, filepath.FromSlash(input.path)), []byte(input.text), 0644); err != nil {
			return nil, fmt.Errorf("write retranslation input for %s: %w", input.unit.ID, err)
		}
		record := RetranslationBatchUnit{
			UnitID: input.unit.ID, UnitKind: input.unit.Kind, SourcePath: input.unit.SourcePath,
			SourceSHA256: input.unit.SourceSHA256, InputPath: input.path,
			InputSHA256: input.hash, ProtectedTokenCount: input.tokens,
		}
		if bridgeUnits[input.unit.ID] {
			record.RepresentationBridge = bridgeRef
		}
		if prior, ok := revisionFeedbackByID[input.unit.ID]; ok {
			record.PreviousSnapshotID = options.PreviousSnapshotID
			record.RevisionFeedbackSource = prior.source
			record.RevisionAuthorizationID = options.SurfaceReopenID
			record.PreviousRating = prior.rating
			record.PreviousFinding = prior.finding
			record.PreviousReviewDecision = prior.decision
			record.PreviousReviewSummary = prior.summary
			record.PreviousReviewIssues = append([]string(nil), prior.issues...)
			record.PreviousReviewPath = prior.reviewPath
			record.PreviousReviewSHA256 = prior.reviewSHA256
		}
		if prior, ok := glossaryStaleByID[input.unit.ID]; ok {
			record.ReexportReason = RetranslationReexportReasonGlossaryInputStale
			record.PreviousBatchID = prior.batchID
			record.PreviousInputPath = prior.inputPath
			record.PreviousInputSHA256 = prior.inputSHA256
			record.PreviousProtectedTokens = prior.protectedTokenCount
		}
		manifest.Units = append(manifest.Units, record)
		unitIDs = append(unitIDs, input.unit.ID)
	}
	if err := writeTranslationJSON(filepath.Join(staging, "manifest.json"), manifest); err != nil {
		return nil, fmt.Errorf("write retranslation manifest: %w", err)
	}
	if bridgeRef != nil {
		receipt, _, err := readSameUnitBridgeForInvocation(root, catalog, options.Locale, *bridgeRef)
		if err != nil {
			return nil, err
		}
		if err := verifyBridgePriorExports(root, catalog, revisionSnapshot, receipt, *bridgeRef, bridgePriorExports, &manifest); err != nil {
			return nil, err
		}
	}
	if currentRevision && len(bridgePriorExports) > 0 {
		_, transitioned, err := currentRevisionInputs(root, catalog, &manifest, nil)
		if err != nil {
			return nil, err
		}
		if err := verifyCurrentRevisionPriorExports(root, &manifest, bridgePriorExports, transitioned); err != nil {
			return nil, err
		}
	}
	if consumedHistory != nil {
		if err := consumedHistory.check(); err != nil {
			return nil, fmt.Errorf("revision export historical reference recheck: %w", err)
		}
	}
	if err := requireMissingBatchDirectory(finalDir); err != nil {
		return nil, err
	}
	if sourceScope {
		if ref, _, err := sourceSuccessorInventory(root, catalog); err != nil || ref != sourceProjection {
			return nil, fmt.Errorf("source successor export authority changed: %v", err)
		}
	}
	if err := os.Rename(staging, finalDir); err != nil {
		return nil, fmt.Errorf("commit retranslation batch: %w", err)
	}
	committed = true
	batchPath, err := repositoryRelativePath(root, finalDir)
	if err != nil {
		return nil, err
	}
	return &RetranslationExportResult{
		Locale: options.Locale, BatchID: batchID, BatchPath: batchPath,
		UnitKind: prepared[0].unit.Kind, UnitCount: len(unitIDs), UnitIDs: unitIDs,
	}, nil
}

func validateGlossaryStaleRetranslationUnit(root, locale string, unit *TranslationUnit, currentInput []byte, latest *latestRetranslationUnits) (glossaryStaleProvenance, error) {
	if latest == nil {
		return glossaryStaleProvenance{}, errors.New("glossary-stale recovery latest candidate selection is required")
	}
	choice, ok := latest.selectedByID[unit.ID]
	if !ok {
		return glossaryStaleProvenance{}, fmt.Errorf("%s: glossary-stale recovery requires a latest processed result", unit.ID)
	}
	return validateGlossaryStalePredecessor(locale, unit, currentInput, choice)
}

// Also used when a completed recovery must prove its original, now superseded selection.
func validateGlossaryStalePredecessor(locale string, unit *TranslationUnit, currentInput []byte, choice selectedRetranslationUnit) (glossaryStaleProvenance, error) {
	if !selectedRetranslationIdentityMatches(unit, choice) {
		return glossaryStaleProvenance{}, fmt.Errorf("%s: latest processed batch %s source identity does not match current Catalog", unit.ID, choice.batchID)
	}
	if choice.result.Status != "passed" {
		return glossaryStaleProvenance{}, fmt.Errorf("%s: latest processed batch %s status %q is not passed", unit.ID, choice.batchID, choice.result.Status)
	}
	wantInputPath := filepath.ToSlash(filepath.Join("inputs", retranslationUnitInputName(unit)))
	if choice.manifest.InputPath != wantInputPath {
		return glossaryStaleProvenance{}, fmt.Errorf("%s: latest processed batch %s has non-canonical input_path %q", unit.ID, choice.batchID, choice.manifest.InputPath)
	}
	savedInput, err := os.ReadFile(filepath.Join(choice.batchDir, filepath.FromSlash(choice.manifest.InputPath)))
	if err != nil {
		return glossaryStaleProvenance{}, fmt.Errorf("%s: read latest saved protected input: %w", unit.ID, err)
	}
	if sum(savedInput) != choice.manifest.InputSHA256 {
		return glossaryStaleProvenance{}, fmt.Errorf("%s: latest saved input hash does not match manifest", unit.ID)
	}
	if _, err := validateSavedRetranslationInputTokens(unit, savedInput, choice.manifest.ProtectedTokenCount); err != nil {
		return glossaryStaleProvenance{}, err
	}
	comparisonInput := savedInput
	switch choice.artifactEOF {
	case retranslationArtifactEOFSingleLF:
		if err := validateRetranslationArtifactEOF(savedInput); err != nil {
			return glossaryStaleProvenance{}, fmt.Errorf("%s: latest saved input from batch %s %w", unit.ID, choice.batchID, err)
		}
	case "":
		// The manifest loader has already established that this is supported
		// historical evidence. Preserve and hash its exact bytes, but ignore a
		// legacy-only EOF representation difference when deciding real drift.
		comparisonInput = canonicalizeRetranslationArtifactEOF(savedInput)
	default:
		return glossaryStaleProvenance{}, fmt.Errorf("%s: latest processed batch %s has unsupported artifact_eof %q", unit.ID, choice.batchID, choice.artifactEOF)
	}
	name := filepath.Base(filepath.FromSlash(choice.manifest.InputPath))
	wantCandidate := filepath.ToSlash(filepath.Join("candidates", retranslationUnitCandidateName(unit)))
	wantValidation := filepath.ToSlash(filepath.Join("validation", strings.TrimSuffix(name, filepath.Ext(name))+".json"))
	if choice.result.CandidatePath != wantCandidate || choice.result.ValidationPath != wantValidation {
		return glossaryStaleProvenance{}, fmt.Errorf("%s: latest processed result candidate/validation path mismatch", unit.ID)
	}
	validation, err := readPromotionValidation(choice.batchDir, choice.batchID, locale, choice.manifest, choice.result)
	if err != nil {
		return glossaryStaleProvenance{}, err
	}
	if validation.Status != "passed" {
		return glossaryStaleProvenance{}, fmt.Errorf("%s: latest validation status %q is not passed", unit.ID, validation.Status)
	}
	if _, err := os.ReadFile(filepath.Join(choice.batchDir, filepath.FromSlash(wantCandidate))); err != nil {
		return glossaryStaleProvenance{}, fmt.Errorf("%s: read latest candidate: %w", unit.ID, err)
	}
	if bytes.Equal(comparisonInput, currentInput) {
		return glossaryStaleProvenance{}, fmt.Errorf("%s: current protected input has no glossary-induced drift from latest processed batch %s", unit.ID, choice.batchID)
	}
	return glossaryStaleProvenance{
		batchID: choice.batchID, inputPath: choice.manifest.InputPath,
		inputSHA256: choice.manifest.InputSHA256, protectedTokenCount: choice.manifest.ProtectedTokenCount,
	}, nil
}

// validateSavedRetranslationInputTokens reads only the representation selected
// by the exact Unit/source identity above. translationTokenRE belongs to Tour;
// adapted Pages own their token inventory and canonical restoration checks.
// Never infer a historical token grammar or bind tokens by numeric position.
func validateSavedRetranslationInputTokens(unit *TranslationUnit, input []byte, want int) (int, error) {
	text := string(input)
	tokens := translationTokenRE.FindAllString(text, -1)
	if unit.Adapter != nil {
		// Page inventories are source-owned, independent of the locale glossary.
		// An adapter unable to supply that inventory must fail closed.
		_, known, err := unit.Adapter.ProtectedInput(nil)
		if err != nil {
			return 0, fmt.Errorf("%s: latest saved input representation: %w", unit.ID, err)
		}
		tokens = nil
		inventory := map[string]bool{}
		for _, token := range known {
			if token == "" || inventory[token] {
				return 0, fmt.Errorf("%s: invalid protected token inventory", unit.ID)
			}
			inventory[token] = true
			n := strings.Count(text, token)
			if n > 1 {
				return 0, fmt.Errorf("%s: latest saved input contains duplicate protected token %s", unit.ID, token)
			}
			if n == 1 {
				tokens = append(tokens, token)
			}
		}
	}
	seen := map[string]bool{}
	remaining := text
	for _, token := range tokens {
		if seen[token] {
			return 0, fmt.Errorf("%s: latest saved input contains duplicate protected token %s", unit.ID, token)
		}
		seen[token] = true
		remaining = strings.ReplaceAll(remaining, token, "")
	}
	if len(tokens) != want {
		return len(tokens), fmt.Errorf("%s: latest saved input protected token count %d does not match manifest %d", unit.ID, len(tokens), want)
	}
	if strings.ContainsAny(remaining, "⟦⟧⟪⟫") {
		return len(tokens), fmt.Errorf("%s: latest saved input contains unknown or malformed protected token", unit.ID)
	}
	if unit.Adapter != nil {
		if _, err := unit.Adapter.Restore(text); err != nil {
			return len(tokens), fmt.Errorf("%s: latest saved input representation: %w", unit.ID, err)
		}
	}
	return len(tokens), nil
}

func readFinalReviewRevisionFeedback(root, locale string, snapshot QualityCheckSnapshotUnit, evidence *snapshotUnitRepositoryEvidence) (revisionFeedback, error) {
	reviewPath := filepath.Join(evidence.batchDir, "review", retranslationReviewName(evidence.unit))
	reviewData, err := os.ReadFile(reviewPath)
	if os.IsNotExist(err) {
		return revisionFeedback{}, errors.New("Final Review evidence is missing")
	}
	if err != nil {
		return revisionFeedback{}, fmt.Errorf("read Final Review evidence: %w", err)
	}
	review, err := decodeTranslationReview(reviewData)
	if err != nil {
		return revisionFeedback{}, fmt.Errorf("invalid Final Review evidence: %w", err)
	}
	if !reviewMatchesSnapshotIdentity(locale, snapshot, *review) {
		return revisionFeedback{}, errors.New("Final Review identity does not match Candidate Snapshot")
	}
	if review.Rubric != TranslationQualityRubric {
		return revisionFeedback{}, errors.New("Final Review rubric is not current")
	}
	if (review.Rating != "B" && review.Rating != "C" && review.Rating != "D") || review.Decision != "rejected" {
		return revisionFeedback{}, fmt.Errorf("Final Review must be rated B, C, or D with decision rejected (got %s + %s)", review.Rating, review.Decision)
	}
	repositoryPath, err := repositoryRelativePath(root, reviewPath)
	if err != nil {
		return revisionFeedback{}, err
	}
	return revisionFeedback{
		source: "final_review", rating: review.Rating, decision: review.Decision,
		summary: review.Summary, issues: append([]string(nil), review.Issues...),
		reviewPath: repositoryPath, reviewSHA256: sum(reviewData),
	}, nil
}

func surfaceReopenRevisionFeedback(reopen *QualityCheckSurfaceReopen, unitID string) revisionFeedback {
	ref := reopen.revisionEvidence()
	return revisionFeedback{
		source: reopen.revisionFeedbackSource(), rating: "A", finding: reopen.findingForUnit(unitID),
		decision: "reopened", summary: reopen.ReopenID, reviewPath: ref.Path, reviewSHA256: ref.SHA256,
	}
}

// Candidate selection omits export-only branches. Check every existing export
// of an affected Unit, using the verified predecessor history from Reopen.
func checkSurfaceReopenBranches(root string, reopen *QualityCheckSurfaceReopen, history *HistoricalFinalizationIntegrity, withdrawal *RetranslationTermination) error {
	lineage, err := finalizedRevisionLineage(root, history, true)
	if err != nil {
		return err
	}
	selected := map[string]map[string][]QualityCheckSnapshotUnit{}
	for _, snapshot := range lineage {
		for _, unit := range snapshot.Units {
			if selected[unit.SelectedBatchID] == nil {
				selected[unit.SelectedBatchID] = map[string][]QualityCheckSnapshotUnit{}
			}
			selected[unit.SelectedBatchID][unit.UnitID] = append(selected[unit.SelectedBatchID][unit.UnitID], unit)
		}
	}
	refs := map[string]string{}
	for _, ref := range history.References {
		refs[ref.Path] = ref.SHA256
	}
	checkedSelections := map[string]bool{}
	wanted := map[string]bool{}
	for _, unit := range reopen.Units {
		wanted[unit.UnitID] = true
	}
	base := filepath.Join(root, "data", "retranslation-runs", reopen.Locale)
	entries, err := os.ReadDir(base)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		manifest, err := readRetranslationProcessManifest(filepath.Join(base, entry.Name()), reopen.Locale, entry.Name())
		if err != nil {
			return err
		}
		terminated, err := readRetranslationTermination(root, reopen.Locale, entry.Name())
		if err != nil {
			return err
		}
		if withdrawal != nil && entry.Name() == withdrawal.BatchID && reflect.DeepEqual(terminated, withdrawal) {
			continue
		}
		seen := map[string]bool{}
		checkedReplacement := false
		superseded := false
		for _, record := range manifest.Units {
			if !wanted[record.UnitID] {
				continue
			}
			if seen[record.UnitID] {
				return fmt.Errorf("duplicate Surface export Unit %s", record.UnitID)
			}
			seen[record.UnitID] = true
			// Termination never restores the right to consume the same event.
			if record.PreviousSnapshotID != reopen.PreviousSnapshotID && record.RevisionAuthorizationID != reopen.ReopenID {
				if terminated != nil {
					continue
				}
				if rows := selected[manifest.BatchID][record.UnitID]; len(rows) > 0 {
					path := retranslationBranchPath(manifest.Locale, manifest.BatchID) + "/manifest.json"
					if !checkedSelections[manifest.BatchID] {
						if err := checkHistoricalSelectedBatch(root, manifest, refs, rows); err != nil {
							return err
						}
						checkedSelections[manifest.BatchID] = refs[path] != ""
					}
					continue
				}
				if !checkedReplacement {
					superseded, err = historicalQCExportSuperseded(root, manifest, selected, refs)
					if err != nil {
						return err
					}
					checkedReplacement = true
				}
				if superseded {
					continue
				}
			}
			return fmt.Errorf("Surface reopen Unit %s already has a successor export in %s; continue existing lifecycle", record.UnitID, manifest.BatchID)
		}
	}
	return nil
}

// The Reopen reader already authenticated the complete historical proof and
// the selected current candidate. A branch's consumption only requires a
// sealed Snapshot selection and its exact historical batch manifest.
func checkHistoricalSelectedBatch(root string, manifest *RetranslationBatchManifest, refs map[string]string, rows []QualityCheckSnapshotUnit) error {
	path := retranslationBranchPath(manifest.Locale, manifest.BatchID) + "/manifest.json"
	if refs[path] == "" {
		// Older ordinary finalizations did not always flatten the batch
		// manifest reference. Their bound Snapshot can still prove the exact
		// selected repository tuple without a live source/adapter lookup.
		for _, row := range rows {
			if row.RepresentationReconciliation != nil || row.SelectedBatchID != manifest.BatchID {
				return fmt.Errorf("selected historical branch lacks sealed representation proof: %s", manifest.BatchID)
			}
			e, err := readOrdinarySnapshotUnitRepositoryEvidence(root, manifest.Locale, row)
			if err != nil {
				return err
			}
			found := false
			for _, record := range manifest.Units {
				found = found || reflect.DeepEqual(record, e.record)
			}
			if !found {
				return fmt.Errorf("selected historical branch record changed: %s", manifest.BatchID)
			}
		}
		return nil
	}
	data, err := readCompatibilityReference(root, GlossaryArchiveReference{path, refs[path]})
	if err != nil {
		return fmt.Errorf("selected historical branch manifest: %w", err)
	}
	frozen, err := decodeRetranslationManifest(data)
	if err != nil || !reflect.DeepEqual(frozen, manifest) {
		return fmt.Errorf("selected historical branch identity changed: %s", manifest.BatchID)
	}
	return nil
}

// A selected accepted QC successor can have an earlier, preserved export-only
// branch for the same exact findings. Surface consumes that historical result;
// it must not re-admit the old bridge or treat its zero-output predecessor as
// outstanding language work. Only the complete exact replacement qualifies.
func historicalQCExportSuperseded(root string, old *RetranslationBatchManifest, selected map[string]map[string][]QualityCheckSnapshotUnit, refs map[string]string) (bool, error) {
	if old.ProtectionMode != "default" || old.TransportRecovery != nil {
		return false, nil
	}
	for _, record := range old.Units {
		if record.RevisionFeedbackSource != "quality_check" || record.PreviousSnapshotID == "" {
			return false, nil
		}
	}
	base := retranslationBranchPath(old.Locale, old.BatchID)
	if _, err := os.Lstat(filepath.Join(root, base, "result.json")); !os.IsNotExist(err) {
		return false, err
	}
	ids := make([]string, 0, len(selected))
	for id, units := range selected {
		complete := true
		for _, record := range old.Units {
			if len(units[record.UnitID]) == 0 {
				complete = false
				break
			}
		}
		if complete {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		if id == old.BatchID {
			continue
		}
		next, err := readRetranslationProcessManifest(filepath.Join(root, "data/retranslation-runs", old.Locale, id), old.Locale, id)
		if err != nil {
			return false, err
		}
		if next.TransportRecovery != nil || !supportedBatchProtection(next) {
			continue
		}
		byID := map[string]RetranslationBatchUnit{}
		for _, record := range next.Units {
			byID[record.UnitID] = record
		}
		complete, changed := true, next.ProtectionMode == currentRevisionProtection
		for _, record := range old.Units {
			replacement, ok := byID[record.UnitID]
			if !ok || (record.RepresentationBridge != nil && (replacement.RepresentationBridge == nil || *record.RepresentationBridge == *replacement.RepresentationBridge)) {
				complete = false
				break
			}
			changed = changed || replacement.RepresentationBridge != nil
			record.RepresentationBridge, replacement.RepresentationBridge = nil, nil
			if !reflect.DeepEqual(record, replacement) {
				complete = false
				break
			}
		}
		if !complete || !changed {
			continue
		}
		data, err := readCompatibilityFile(root, base+"/manifest.json")
		var strict RetranslationBatchManifest
		if err != nil || contentidentity.StrictJSON(data, &strict) != nil || !reflect.DeepEqual(old, &strict) {
			return false, fmt.Errorf("historical export-only manifest integrity changed: %s", old.BatchID)
		}
		var rows []QualityCheckSnapshotUnit
		for _, record := range old.Units {
			rows = append(rows, selected[id][record.UnitID]...)
		}
		if err := checkHistoricalSelectedBatch(root, next, refs, rows); err != nil {
			return false, err
		}
		if err := verifyRetranslationTerminationState(root, old); err != nil {
			return false, err
		}
		for _, record := range old.Units {
			if _, err := readCompatibilityReference(root, GlossaryArchiveReference{base + "/" + record.InputPath, record.InputSHA256}); err != nil {
				return false, err
			}
		}
		fresh, err := readCompatibilityFile(root, base+"/manifest.json")
		if err != nil || !bytes.Equal(fresh, data) {
			return false, fmt.Errorf("historical export-only manifest changed during inspection: %s", old.BatchID)
		}
		if _, err := os.Lstat(filepath.Join(root, base, "result.json")); !os.IsNotExist(err) {
			return false, fmt.Errorf("historical export-only branch changed during inspection: %s", old.BatchID)
		}
		return true, nil
	}
	return false, nil
}

// The new bridge has already been independently verified against the selected
// QC Snapshot and exact findings. Only a fully intact, export-only ordinary
// branch with the same predecessor can be superseded; the same bridge cannot
// be exported twice. Keep every older batch and its reserved number intact.
func verifyBridgePriorExports(root string, catalog *Catalog, snapshot *QualityCheckSnapshotManifest, bridge *QualityCheckSurfaceReopen, ref GlossaryArchiveReference, prior map[string]*RetranslationBatchManifest, proposed *RetranslationBatchManifest) error {
	// Every proposed record has already passed current exact QC/source/input
	// admission. The bridge owns only its explicit rows. Ordinary rows may be
	// retained only to replace a complete export-only branch containing one of
	// those bridge rows; no unrelated ordinary re-export is authorized.
	results := &QualityCheckResults{}
	for _, u := range bridge.Units {
		results.Results = append(results.Results, QualityCheckResult{Index: u.Index, UnitID: u.UnitID, Rating: u.PreviousRating, Finding: u.Finding})
	}
	if !exactBridgeRecordScope(proposed.Units, ref, bridge) {
		return fmt.Errorf("bridge revision exact-set mismatch")
	}
	next := map[string]RetranslationBatchUnit{}
	ordinary := map[string]bool{}
	for _, r := range proposed.Units {
		next[r.UnitID] = r
		if r.RepresentationBridge == nil {
			ordinary[r.UnitID] = true
		}
	}
	batchIDs := make([]string, 0, len(prior))
	for id := range prior {
		batchIDs = append(batchIDs, id)
	}
	sort.Strings(batchIDs)
	for _, id := range batchIDs {
		manifest := prior[id]
		base := retranslationBranchPath(manifest.Locale, id)
		data, err := readCompatibilityFile(root, base+"/manifest.json")
		if err != nil {
			return err
		}
		var strict RetranslationBatchManifest
		if err := contentidentity.StrictJSON(data, &strict); err != nil || !reflect.DeepEqual(manifest, &strict) || manifest.TransportRecovery != nil || manifest.ProtectionMode != "default" {
			return fmt.Errorf("bridge prior export %s has invalid ordinary QC provenance", id)
		}
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(base), "result.json")); !os.IsNotExist(err) {
			return fmt.Errorf("bridge prior export %s already has a successor result or unknown state", id)
		}
		if err := verifyRetranslationTerminationState(root, manifest); err != nil {
			return fmt.Errorf("bridge prior export %s is not export-only: %w", id, err)
		}
		oldBridges := map[GlossaryArchiveReference]bool{}
		replaced := false
		for _, record := range manifest.Units {
			replacement, ok := next[record.UnitID]
			if !ok || record.PreviousSnapshotID != snapshot.SnapshotID {
				return fmt.Errorf("bridge prior export %s is outside the exact replacement scope", id)
			}
			if record.RepresentationBridge != nil {
				if replacement.RepresentationBridge == nil || record.RepresentationBridge.Path == ref.Path {
					return fmt.Errorf("revision for Unit %s already consumed predecessor %s in batch %s", record.UnitID, snapshot.SnapshotID, id)
				}
				oldBridges[*record.RepresentationBridge] = true
			}
			replaced = replaced || replacement.RepresentationBridge != nil
			if replacement.RepresentationBridge == nil {
				delete(ordinary, record.UnitID)
			}
			// A zero-output export has no language result. Its record must be
			// byte-equivalent to the newly admitted ordinary QC record except
			// for the exact independently recorded bridge binding.
			record.RepresentationBridge, replacement.RepresentationBridge = nil, nil
			if !reflect.DeepEqual(record, replacement) {
				return fmt.Errorf("bridge prior export %s ordinary QC feedback/input mismatch: %s", id, record.UnitID)
			}
			if _, err := readCompatibilityReference(root, GlossaryArchiveReference{base + "/" + record.InputPath, record.InputSHA256}); err != nil {
				return err
			}
		}
		if !replaced {
			return fmt.Errorf("bridge prior export %s has no exact bridge replacement", id)
		}
		for oldBridge := range oldBridges {
			if err := verifyFrozenQCBridgeExport(root, catalog, manifest, snapshot, results, oldBridge); err != nil {
				return fmt.Errorf("bridge prior export %s: %w", id, err)
			}
		}
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(base), "result.json")); !os.IsNotExist(err) {
			return fmt.Errorf("bridge prior export %s changed during inspection", id)
		}
	}
	if len(ordinary) != 0 {
		return fmt.Errorf("ordinary rows outside complete export-only bridge replacement scope")
	}
	return nil
}

// A receipt must be consumed as its exact whole set of bound records. Other
// records in a lawful replacement batch retain their independent ordinary QC
// authority; they do not inherit this receipt or its edit capability.
func exactBridgeRecordScope(records []RetranslationBatchUnit, ref GlossaryArchiveReference, bridge *QualityCheckSurfaceReopen) bool {
	bound := map[string]bool{}
	for _, r := range records {
		if r.PreviousSnapshotID != bridge.PreviousSnapshotID || r.RevisionFeedbackSource != "quality_check" {
			return false
		}
		if r.RepresentationBridge == nil {
			continue
		}
		if *r.RepresentationBridge != ref || bound[r.UnitID] {
			return false
		}
		bound[r.UnitID] = true
	}
	if len(bound) != bridge.UnitCount {
		return false
	}
	for _, u := range bridge.Units {
		if !bound[u.UnitID] {
			return false
		}
	}
	return true
}

// Verify the frozen QC/manifest provenance of an existing bridge export.
// Termination adds its ancestry and zero-output guards; a passed Snapshot
// adds current candidate/validator and imported invocation checks. New
// Generation admission remains with the current bridge reader.
func verifyFrozenQCBridgeExport(root string, catalog *Catalog, manifest *RetranslationBatchManifest, snapshot *QualityCheckSnapshotManifest, results *QualityCheckResults, ref GlossaryArchiveReference) error {
	r, err := readFrozenSameUnitBridge(root, manifest.Locale, ref)
	if err != nil {
		return err
	}
	a := r.SameUnitBridge
	pkg, identity, _, _, err := translationAuthorizationScope(catalog)
	if err != nil {
		return err
	}
	if snapshot.ContentPackage != nil {
		pkg, identity = snapshot.ContentPackage.ID, snapshot.ContentPackage.AuthoritySHA256
	}
	path := filepath.ToSlash(qualityCheckSnapshotManifestPath("", manifest.Locale, snapshot.SnapshotID))
	b, err := readCompatibilityFile(root, path)
	if err != nil {
		return err
	}
	if r.PreviousSnapshotID != snapshot.SnapshotID || a.Options.PreviousSnapshotID != snapshot.SnapshotID || a.Options.Locale != manifest.Locale ||
		a.Options.BridgeID != r.ReopenID || a.Options.ContentPackage != pkg || a.PackageIdentity != identity || a.Options.SnapshotSHA256 != sum(b) ||
		!exactBridgeRecordScope(manifest.Units, ref, r) || len(a.Options.UnitIDs) != r.UnitCount || len(a.Bindings) != r.UnitCount || len(a.OrderedUnits) != snapshot.UnitCount ||
		r.SurfaceReviewID != "" || r.SurfaceReviewPath != "" || r.SurfaceReviewSHA256 != "" || r.Finding != "" || len(r.Findings) != 0 ||
		r.PreviousFinalizationPath != "" || r.PreviousFinalizationSHA256 != "" {
		return fmt.Errorf("superseded bridge package/predecessor/exclusive QC scope mismatch")
	}
	old := map[string]QualityCheckSnapshotUnit{}
	for i, u := range snapshot.Units {
		if a.OrderedUnits[i] != u.UnitID {
			return fmt.Errorf("superseded bridge ordered Snapshot scope mismatch")
		}
		old[u.UnitID] = u
	}
	frozen := map[string]string{}
	for _, d := range a.FrozenDependencies {
		frozen[d.Path] = d.SHA256 // Reader above freshly verified every exact byte.
	}
	if frozen[path] != sum(b) || !validSHA256(a.Options.ReviewerEvidence.SHA256) || frozen[a.Options.ReviewerEvidence.Path] != a.Options.ReviewerEvidence.SHA256 {
		return fmt.Errorf("superseded bridge lacks frozen Snapshot/Reviewer evidence")
	}
	records := map[string]RetranslationBatchUnit{}
	for _, record := range manifest.Units {
		if record.RepresentationBridge != nil && *record.RepresentationBridge == ref {
			records[record.UnitID] = record
		}
	}
	bindings := map[string]SameUnitBridgeBinding{}
	for _, binding := range a.Bindings {
		if _, exists := bindings[binding.UnitID]; exists {
			return fmt.Errorf("superseded bridge duplicate binding")
		}
		bindings[binding.UnitID] = binding
	}
	for i, u := range r.Units {
		record, exists := records[u.UnitID]
		binding, bound := bindings[u.UnitID]
		s := old[u.UnitID]
		if !exists || !bound || u.Replacement != nil || u.Index != s.Index || a.Options.UnitIDs[i] != u.UnitID || s.UnitKind != UnitKindPage || !qualityCheckSnapshotIdentityMatches(u.Snapshot, s) {
			return fmt.Errorf("superseded bridge exact Unit/Snapshot binding mismatch")
		}
		delete(records, u.UnitID)
		judgment := QualityCheckResult{}
		for _, q := range results.Results {
			if q.UnitID == u.UnitID {
				judgment = q
			}
		}
		// This is a frozen export, not an invocation for all bridge
		// members today. An ordinary member's source and artifacts are
		// bound by the receipt even if its Unit ID has since changed.
		if frozen[s.SourcePath] != s.SourceSHA256 {
			return fmt.Errorf("superseded bridge source not frozen: %s", s.SourcePath)
		}
		var evidence *snapshotUnitRepositoryEvidence
		if s.RepresentationReconciliation == nil {
			evidence, err = readOrdinarySnapshotUnitRepositoryEvidence(root, manifest.Locale, s)
		} else {
			evidence, err = readSnapshotUnitRepositoryEvidence(root, catalog, manifest.Locale, s)
		}
		if err != nil {
			return err
		}
		unit := &TranslationUnit{ID: s.UnitID, Kind: s.UnitKind, SourcePath: s.SourcePath, SourceSHA256: s.SourceSHA256}
		record.RepresentationBridge = nil
		base := filepath.ToSlash(filepath.Join("data/retranslation-runs", manifest.Locale, s.SelectedBatchID)) + "/"
		if u.PreviousRating != judgment.Rating || u.Finding != judgment.Finding || !matchesOrdinaryQCExportProvenance(record, unit, snapshot.SnapshotID, judgment, evidence.record) ||
			binding.FormalInputSHA256 != record.InputSHA256 || binding.ProtectedInput.Path != base+evidence.record.InputPath || binding.ProtectedInput.SHA256 != record.InputSHA256 ||
			binding.OriginalManifest.Path != base+"manifest.json" || binding.OriginalResult.Path != base+"result.json" || binding.Raw.Path != base+evidence.validation.RawResponsePath {
			return fmt.Errorf("superseded bridge ordinary QC feedback/input mismatch")
		}
		for _, d := range []GlossaryArchiveReference{binding.ProtectedInput, binding.OriginalManifest, binding.OriginalResult, binding.Raw, binding.Import, binding.Archive, {Path: s.CandidatePath, SHA256: s.CandidateSHA256}, {Path: s.ValidationPath, SHA256: s.ValidationSHA256}} {
			if !validSHA256(d.SHA256) || frozen[d.Path] != d.SHA256 {
				return fmt.Errorf("superseded bridge invocation dependency not frozen: %s", d.Path)
			}
		}
	}
	return nil
}

func matchesOrdinaryQCExportProvenance(record RetranslationBatchUnit, unit *TranslationUnit, snapshotID string, judgment QualityCheckResult, reviewedInput RetranslationBatchUnit) bool {
	return (judgment.Rating == "B" || judgment.Rating == "C" || judgment.Rating == "D") &&
		judgment.UnitID == unit.ID && strings.TrimSpace(judgment.Finding) != "" &&
		record.UnitID == unit.ID && record.UnitKind == unit.Kind && record.SourcePath == unit.SourcePath && record.SourceSHA256 == unit.SourceSHA256 &&
		record.PreviousSnapshotID == snapshotID && record.RevisionFeedbackSource == "quality_check" &&
		record.PreviousRating == judgment.Rating && record.PreviousFinding == judgment.Finding &&
		record.InputPath == filepath.ToSlash(filepath.Join("inputs", retranslationUnitInputName(unit))) &&
		validSHA256(record.InputSHA256) && record.InputSHA256 == reviewedInput.InputSHA256 &&
		record.ProtectedTokenCount >= 0 && record.ProtectedTokenCount == reviewedInput.ProtectedTokenCount &&
		// Ordinary QC exports have no other authorization/review/recovery origin.
		// Empty issue arrays and nil both mean no legacy review issues.
		record.RepresentationBridge == nil && record.GenerationOrigin == nil && record.RevisionAuthorizationID == "" &&
		record.PreviousReviewDecision == "" && record.PreviousReviewSummary == "" && len(record.PreviousReviewIssues) == 0 &&
		record.PreviousReviewPath == "" && record.PreviousReviewSHA256 == "" && record.ReexportReason == "" &&
		record.PreviousBatchID == "" && record.PreviousInputPath == "" && record.PreviousInputSHA256 == "" && record.PreviousProtectedTokens == 0
}

func selectRetranslationUnits(catalog *Catalog, requested []string, requestedKind UnitKind, exported map[string]exportedRetranslationUnit, statuses map[string]retranslationStatus, limit int, allowReexport bool) ([]*TranslationUnit, error) {
	if len(requested) != 0 {
		seen := map[string]bool{}
		units := make([]*TranslationUnit, 0, len(requested))
		var kind UnitKind
		for _, unitID := range requested {
			if seen[unitID] {
				return nil, fmt.Errorf("duplicate requested translation unit %q", unitID)
			}
			seen[unitID] = true
			unit, err := catalog.Unit(unitID)
			if err != nil {
				return nil, err
			}
			if !catalog.inTranslationScope(unitID) {
				return nil, fmt.Errorf("unit outside selected content scope: %s", unitID)
			}
			if kind != "" && unit.Kind != kind {
				return nil, errors.New("一个重译批次不能混合课程页面单元和示例单元")
			}
			if requestedKind != "" && unit.Kind != requestedKind {
				return nil, fmt.Errorf("翻译单元 %s 的类型为 %s，与 --unit-kind %s 不一致", unit.ID, unit.Kind, requestedKind)
			}
			kind = unit.Kind
			if history := exported[unitID]; history.BatchID != "" && !allowReexport && alreadyExportedForCurrentSource(history, unit, statuses[unitID]) {
				return nil, fmt.Errorf("translation unit %q was already exported in batch %q", unitID, history.BatchID)
			}
			units = append(units, unit)
		}
		return units, nil
	}
	if requestedKind == UnitKindExample {
		units := make([]*TranslationUnit, 0, limit)
		for i := range catalog.Examples {
			example := &catalog.Examples[i]
			if !catalog.inTranslationScope(example.ID) {
				continue
			}
			hasContent, err := hasTranslatableGoExampleComment(example.Source)
			if err != nil {
				return nil, fmt.Errorf("%s: 检查可翻译自然语言注释: %w", example.ID, err)
			}
			if !hasContent {
				continue
			}
			unit, err := catalog.Unit(example.ID)
			if err != nil {
				return nil, err
			}
			if alreadyExportedForCurrentSource(exported[example.ID], unit, statuses[example.ID]) {
				continue
			}
			units = append(units, unit)
			if len(units) == limit {
				break
			}
		}
		return units, nil
	}
	units := make([]*TranslationUnit, 0, limit)
	for _, page := range catalog.Pages {
		if !catalog.inTranslationScope(page.ID) {
			continue
		}
		unit, err := catalog.Unit(page.ID)
		if err != nil {
			return nil, err
		}
		if alreadyExportedForCurrentSource(exported[page.ID], unit, statuses[page.ID]) {
			continue
		}
		units = append(units, unit)
		if len(units) == limit {
			break
		}
	}
	for _, adapted := range catalog.Adapted {
		if len(units) >= limit || len(catalog.TranslationScope) == 0 || !catalog.inTranslationScope(adapted.Unit.ID) {
			continue
		}
		unit, err := catalog.Unit(adapted.Unit.ID)
		if err != nil {
			return nil, err
		}
		if alreadyExportedForCurrentSource(exported[unit.ID], unit, statuses[unit.ID]) {
			continue
		}
		if len(units) > 0 {
			ids := []string{}
			for _, u := range units {
				ids = append(ids, u.ID)
			}
			if catalog.RequireInitialTranslationWorkingSet(append(ids, unit.ID)) != nil {
				break
			}
		}
		units = append(units, unit)
		if len(units) == limit {
			break
		}
	}
	return units, nil
}

// A prior same-kind batch or accepted/stale status preserves its bounded route.
func completeInitialRetranslationUnits(catalog *Catalog, kind UnitKind, exported map[string]exportedRetranslationUnit, statuses map[string]retranslationStatus) ([]*TranslationUnit, error) {
	units, pages, _, err := localeWorkflowUnitList(catalog)
	if err != nil {
		return nil, err
	}
	if kind == UnitKindExample {
		units = units[pages:]
	} else {
		units = units[:pages]
	}
	for _, u := range units {
		if exported[u.ID].BatchID != "" || statuses[u.ID] != (retranslationStatus{}) {
			return nil, nil
		}
	}
	return units, nil
}

// PlanInitialRetranslationPages uses the same current inventory and started
// batch evidence as the normal exporter without creating a batch.
func PlanInitialRetranslationPages(root string, catalog *Catalog, locale string) ([]string, bool, error) {
	progress, err := BuildTranslationUnitProgress(root, catalog, locale)
	if err != nil {
		return nil, false, err
	}
	if progress.RestoreFailed+progress.ValidationFailed+progress.Stale > 0 {
		return nil, false, fmt.Errorf("先恢复精确失败/过期单元，不启动下一批生成")
	}
	base := filepath.Join(root, "data", "retranslation-runs", locale)
	exported, _, err := scanRetranslationBatchesForExport(root, base, locale, catalog, RetranslationExportOptions{}, nil, nil)
	if err != nil {
		return nil, false, err
	}
	statuses, err := retranslationStatuses(root, locale, catalog)
	if err != nil {
		return nil, false, err
	}
	var ids []string
	for _, row := range progress.Units {
		if row.Status == "passed" {
			statuses[row.UnitID] = retranslationStatus{ReadySource: true}
		}
		if row.Status == "missing" && exported[row.UnitID].BatchID == "" && row.UnitKind == UnitKindPage {
			ids = append(ids, row.UnitID)
		}
	}
	if catalog.completeInitialInventory() {
		units, err := completeInitialRetranslationUnits(catalog, UnitKindPage, exported, statuses)
		if err != nil {
			return nil, false, err
		}
		if len(units) > 0 {
			return ids, true, nil
		}
	}
	return ids, false, nil
}

func sameUnitSet(ids []string, units []*TranslationUnit) bool {
	if len(ids) != len(units) {
		return false
	}
	expected := make(map[string]bool, len(units))
	for _, u := range units {
		expected[u.ID] = true
	}
	for _, id := range ids {
		if !expected[id] {
			return false
		}
		delete(expected, id)
	}
	return len(expected) == 0
}

// alreadyExportedForCurrentSource preserves the normal exported-unit guard,
// but a formal status tied to an older source version needs one fresh batch.
func alreadyExportedForCurrentSource(history exportedRetranslationUnit, unit *TranslationUnit, status retranslationStatus) bool {
	if status.ReadySource {
		return true
	}
	if history.BatchID == "" {
		return false
	}
	return !status.StaleSource || history.SourceSHA256 == unit.SourceSHA256
}

func retranslationStatuses(root, locale string, catalog *Catalog) (map[string]retranslationStatus, error) {
	result := map[string]retranslationStatus{}
	statuses, err := ReadStatuses(filepath.Join(root, "locales", locale, "status.tsv"))
	if os.IsNotExist(err) {
		return result, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read formal status for retranslation export: %w", err)
	}
	for _, status := range statuses {
		unit, err := catalog.Unit(status.UnitID)
		if err != nil {
			return nil, fmt.Errorf("formal status references unknown translation unit %q", status.UnitID)
		}
		if status.SourceSHA256 != unit.SourceSHA256 {
			result[unit.ID] = retranslationStatus{StaleSource: true}
			continue
		}
		if status.State == "ready" {
			result[unit.ID] = retranslationStatus{ReadySource: true}
		}
	}
	return result, nil
}

func retranslationUnitInputName(unit *TranslationUnit) string {
	if unit.Kind == UnitKindExample {
		name := strings.ReplaceAll(strings.TrimPrefix(unit.ID, "example:"), "/", "-")
		return strings.TrimSuffix(name, filepath.Ext(name)) + ".txt"
	}
	return flattenedPageArticleName(unit.ID)
}

func retranslationUnitCandidateName(unit *TranslationUnit) string {
	if unit.Kind == UnitKindExample {
		return strings.ReplaceAll(strings.TrimPrefix(unit.ID, "example:"), "/", "-")
	}
	return flattenedPageArticleName(unit.ID)
}

func scanRetranslationBatches(base, locale string, catalog *Catalog) (map[string]exportedRetranslationUnit, int, error) {
	root := filepath.Dir(filepath.Dir(filepath.Dir(base)))
	return scanRetranslationBatchesForExport(root, base, locale, catalog, RetranslationExportOptions{}, nil, nil)
}

func scanRetranslationBatchesForExport(root, base, locale string, catalog *Catalog, options RetranslationExportOptions, historyUnitIDs []string, bridgePriorExports map[string]*RetranslationBatchManifest) (map[string]exportedRetranslationUnit, int, error) {
	exported := map[string]exportedRetranslationUnit{}
	entries, err := os.ReadDir(base)
	if os.IsNotExist(err) {
		return exported, 1, nil
	}
	if err != nil {
		return nil, 0, fmt.Errorf("scan retranslation batches: %w", err)
	}
	known := make(map[string]UnitKind, len(catalog.Pages)+len(catalog.Examples))
	for _, page := range catalog.Pages {
		known[page.ID] = UnitKindPage
	}
	for _, example := range catalog.Examples {
		known[example.ID] = UnitKindExample
	}
	for _, adapted := range catalog.Adapted {
		known[adapted.Unit.ID] = adapted.Unit.Kind
	}
	nextNumber := 1
	seenNumbers := map[int]string{}
	var requestedNumber int
	if match := promotionBatchRE(locale).FindStringSubmatch(options.BatchID); match != nil {
		requestedNumber, err = strconv.Atoi(match[2])
		if err != nil || requestedNumber < 1 {
			return nil, 0, fmt.Errorf("invalid retranslation batch number %q", match[2])
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, entry := range entries {
		if entry.Type()&os.ModeSymlink != 0 {
			return nil, 0, fmt.Errorf("unsafe retranslation batch alias: %s", entry.Name())
		}
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		match := promotionBatchRE(locale).FindStringSubmatch(entry.Name())
		batchNumber := 0
		if match != nil {
			var err error
			batchNumber, err = strconv.Atoi(match[2])
			if err != nil || batchNumber < 1 || seenNumbers[batchNumber] != "" {
				return nil, 0, fmt.Errorf("ambiguous or invalid retranslation batch number %03d", batchNumber)
			}
			if batchNumber == requestedNumber && entry.Name() != options.BatchID {
				return nil, 0, fmt.Errorf("retranslation batch number %03d already reserved by %q", batchNumber, entry.Name())
			}
			seenNumbers[batchNumber] = entry.Name()
			if batchNumber >= nextNumber {
				nextNumber = batchNumber + 1
			}
		}
		terminated, err := readRetranslationTermination(root, locale, entry.Name())
		if err != nil {
			return nil, 0, err
		}
		if terminated != nil {
			if w := terminated.SurfaceWithdrawal; w != nil && options.BatchID == w.SuccessorBatchID &&
				options.SurfaceReopenID == surfaceWithdrawalReopenPrefix+terminated.BatchID {
				continue // The verified successor Reopen still enforces the exact request.
			}
			if options.PreviousSnapshotID != "" {
				manifest, err := readRetranslationProcessManifest(filepath.Join(base, entry.Name()), locale, entry.Name())
				if err != nil {
					return nil, 0, err
				}
				for _, record := range manifest.Units {
					if record.PreviousSnapshotID == options.PreviousSnapshotID && slices.Contains(options.UnitIDs, record.UnitID) {
						return nil, 0, fmt.Errorf("revision for Unit %s already consumed predecessor %s in terminated batch %s", record.UnitID, options.PreviousSnapshotID, manifest.BatchID)
					}
				}
			}
			continue // Keep the batch number reserved.
		}
		manifestPath := filepath.Join(base, entry.Name(), "manifest.json")
		data, err := readCompatibilityFile(base, entry.Name()+"/manifest.json")
		if os.IsNotExist(err) && match == nil {
			continue
		}
		if err != nil {
			return nil, 0, fmt.Errorf("read retranslation manifest %s: %w", filepath.ToSlash(manifestPath), err)
		}
		manifest, err := decodeRetranslationManifest(data)
		if err != nil {
			return nil, 0, fmt.Errorf("parse retranslation manifest %s: %w", filepath.ToSlash(manifestPath), err)
		}
		if manifest.BatchID != entry.Name() {
			return nil, 0, fmt.Errorf("retranslation manifest batch_id %q does not match directory %q", manifest.BatchID, entry.Name())
		}
		if manifest.Locale != locale {
			return nil, 0, fmt.Errorf("retranslation batch %q locale %q does not match %q", entry.Name(), manifest.Locale, locale)
		}
		if manifest.SchemaVersion != 2 || !supportedBatchProtection(manifest) || !supportedRetranslationArtifactEOFPolicy(manifest.ArtifactEOF) || (manifest.UnitKind != UnitKindPage && manifest.UnitKind != UnitKindExample) {
			return nil, 0, fmt.Errorf("retranslation batch %q has incompatible manifest metadata", entry.Name())
		}
		if manifest.UnitCount == 0 {
			return nil, 0, fmt.Errorf("retranslation batch %q has no translation units", entry.Name())
		}
		if manifest.UnitCount != len(manifest.Units) {
			return nil, 0, fmt.Errorf("retranslation batch %q unit_count %d does not match units %d", entry.Name(), manifest.UnitCount, len(manifest.Units))
		}
		if err := validateRetranslationManifestReexportProvenance(manifest); err != nil {
			return nil, 0, fmt.Errorf("retranslation batch %q provenance: %w", entry.Name(), err)
		}
		seen := map[string]bool{}
		for _, record := range manifest.Units {
			if len(historyUnitIDs) != 0 {
				if record.UnitID == "" || seen[record.UnitID] || record.UnitKind != manifest.UnitKind ||
					!validPathForSnapshotReference(record.SourcePath) || !validPathForSnapshotReference(record.InputPath) ||
					!strings.HasPrefix(record.InputPath, "inputs/") || !validSHA256(record.SourceSHA256) ||
					!validSHA256(record.InputSHA256) || record.ProtectedTokenCount < 0 {
					return nil, 0, fmt.Errorf("retranslation batch %q has invalid Unit membership", entry.Name())
				}
				seen[record.UnitID] = true
				if !slices.Contains(historyUnitIDs, record.UnitID) {
					continue
				}
				if options.PreviousSnapshotID != "" && record.PreviousSnapshotID == options.PreviousSnapshotID {
					if bridgePriorExports == nil {
						return nil, 0, fmt.Errorf("revision for Unit %s already consumed predecessor %s in batch %s", record.UnitID, options.PreviousSnapshotID, manifest.BatchID)
					}
					bridgePriorExports[manifest.BatchID] = manifest
				}
			}
			unitID, unitKind := record.UnitID, record.UnitKind
			wantKind, ok := known[unitID]
			if !ok {
				// A content-addressed adapter ID can change when its protected
				// projection changes while the physical source stays identical.
				// Recognize that immutable export only as historical: never alias
				// its candidate, review or exported guard to the successor ID.
				superseded := false
				for _, current := range catalog.Adapted {
					if current.Unit.Kind == unitKind && manifest.UnitKind == unitKind && current.Unit.SourcePath == record.SourcePath && current.Unit.SourceSHA256 == record.SourceSHA256 && sum(current.Unit.Source) == record.SourceSHA256 {
						superseded = true
					}
					if !superseded && catalog.HistoricalSourceUnit != nil && current.Unit.Kind == unitKind && manifest.UnitKind == unitKind && current.Unit.SourcePath == record.SourcePath {
						matched, err := catalog.HistoricalSourceUnit(current, record)
						if err != nil {
							return nil, 0, fmt.Errorf("historical adapted unit %s: %w", unitID, err)
						}
						superseded = matched
					}
				}
				if superseded {
					if record.InputPath != filepath.ToSlash(filepath.Join("inputs", flattenedPageArticleName(unitID))) {
						return nil, 0, fmt.Errorf("historical adapted unit %s has unsafe input path", unitID)
					}
					input, err := readCompatibilityFile(base, entry.Name()+"/"+record.InputPath)
					if err != nil || sum(input) != record.InputSHA256 {
						return nil, 0, fmt.Errorf("historical adapted unit %s input identity mismatch", unitID)
					}
					continue
				}
				return nil, 0, fmt.Errorf("retranslation batch %q has unknown translation unit %q", entry.Name(), unitID)
			}
			if unitKind != wantKind || manifest.UnitKind != unitKind {
				return nil, 0, fmt.Errorf("retranslation batch %q translation unit metadata mismatch for %q", entry.Name(), unitID)
			}
			current, exists := exported[unitID]
			// Formal chatgpt/codex batches share one numeric namespace. Their
			// numeric suffix, not provider-prefix lexical order, decides which
			// export is latest. Preserve the historical lexical behavior when
			// an explicitly named non-formal batch is involved.
			if exists && current.numbered && match != nil && batchNumber < current.batchNumber {
				continue
			}
			exported[unitID] = exportedRetranslationUnit{
				BatchID: entry.Name(), SourceSHA256: record.SourceSHA256,
				batchNumber: batchNumber, numbered: match != nil,
			}
		}
	}
	return exported, nextNumber, nil
}

func ValidateRetranslationGenerator(generator RetranslationGenerator) error {
	switch generator {
	case RetranslationGeneratorCodex, RetranslationGeneratorChatGPT:
		return nil
	default:
		return fmt.Errorf("unsupported retranslation generator %q; use codex or chatgpt", generator)
	}
}

func validateBatchID(batchID string) error {
	if batchID == "" || strings.HasPrefix(batchID, ".") || filepath.Base(batchID) != batchID || batchID == "." || strings.ContainsAny(batchID, `/\\`) {
		return fmt.Errorf("invalid retranslation batch_id %q", batchID)
	}
	return nil
}

func requireMissingBatchDirectory(path string) error {
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("retranslation batch directory already exists: %s", filepath.ToSlash(path))
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect retranslation batch directory: %w", err)
	}
	return nil
}
