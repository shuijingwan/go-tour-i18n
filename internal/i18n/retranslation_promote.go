package i18n

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"time"
)

type RetranslationPromoteOptions struct {
	Locale         string
	SnapshotID     string
	Apply          bool
	ReceiptPath    *string // optional in-process observation of a committed native receipt
	Now            func() time.Time
	rename         func(string, string) error
	rollbackRename func(string, string) error
	stageReceipt   func(*TargetSuccessorEvidence, string, string) error
	publishReceipt func(string, string) error
	removeStaging  func(string) error
}

type RetranslationPromotionUnit struct {
	UnitID                 string   `json:"unit_id"`
	UnitKind               UnitKind `json:"unit_kind"`
	BatchID                string   `json:"batch_id"`
	SourceCandidatePath    string   `json:"source_candidate_path"`
	CanonicalCandidatePath string   `json:"canonical_candidate_path"`
	SourceCandidateSHA256  string   `json:"source_candidate_sha256"`
	CandidateSHA256        string   `json:"candidate_sha256"`
	EOFNormalized          bool     `json:"eof_normalized"`
	Changed                bool     `json:"changed"`
}

type RetranslationPromotionPlan struct {
	Locale              string                       `json:"locale"`
	UnitCount           int                          `json:"unit_count"`
	PageCount           int                          `json:"page_count"`
	ExampleCount        int                          `json:"example_count"`
	ChangedCount        int                          `json:"changed_count"`
	UnchangedCount      int                          `json:"unchanged_count"`
	EOFNormalizedCount  int                          `json:"eof_normalized_count"`
	ReviewApprovedCount int                          `json:"review_approved_count"`
	CanApply            bool                         `json:"can_apply"`
	MissingEvidence     []string                     `json:"missing_evidence,omitempty"`
	MissingReview       []string                     `json:"missing_review"`
	RejectedReview      []string                     `json:"rejected_review"`
	InvalidReview       []string                     `json:"invalid_review"`
	Units               []RetranslationPromotionUnit `json:"units"`
}

type promotionReviewGate struct {
	approved int
	missing  []string
	rejected []string
	invalid  []string
}

type preparedPromotion struct {
	plan      RetranslationPromotionUnit
	candidate []byte
	unit      *TranslationUnit
	attempt   int
}

func promotionBatchRE(locale string) *regexp.Regexp {
	return regexp.MustCompile(`^(?:chatgpt|codex)-(` + regexp.QuoteMeta(locale) + `)-([0-9]+)$`)
}

// PromoteRetranslation builds a complete, validated promotion plan and only
// writes canonical files when Apply is explicitly true.
func PromoteRetranslation(root string, catalog *Catalog, options RetranslationPromoteOptions) (*RetranslationPromotionPlan, error) {
	if options.Apply && options.SnapshotID == "" {
		return nil, errors.New("promotion apply requires a finalized Snapshot and native receipt")
	}
	return promoteRetranslation(root, catalog, options)
}

// promoteRetranslation retains read-only legacy preflight and the archived
// internal mutation tests. New callers can only apply through the exported
// finalized-Snapshot/receipt gate above.
func promoteRetranslation(root string, catalog *Catalog, options RetranslationPromoteOptions) (*RetranslationPromotionPlan, error) {
	if catalog == nil {
		return nil, errors.New("retranslation catalog is required")
	}
	if options.Locale == "" {
		return nil, errors.New("retranslation locale is required")
	}
	if err := ValidateLocaleName(options.Locale); err != nil {
		return nil, err
	}
	if err := CheckPromotionTransactionState(root, options.Locale); err != nil {
		return nil, err
	}
	// The CLI requires SnapshotID for every new promotion. The package-level
	// zero value remains a legacy compatibility path for historical evidence
	// validators and their archived callers; it is not exposed as a new CLI
	// authority.
	if options.SnapshotID != "" {
		if err := validateSnapshotID(options.SnapshotID); err != nil {
			return nil, err
		}
		if _, err := VerifyQualityCheckFinalization(root, catalog, options.Locale, options.SnapshotID); err != nil {
			return nil, fmt.Errorf("promotion finalization: %w", err)
		}
		if err := finalizationMatchesLatestPromotionCandidates(root, catalog, options.Locale, options.SnapshotID); err != nil {
			return nil, fmt.Errorf("promotion finalization: %w", err)
		}
	}
	legacyReviewGate := options.SnapshotID == ""
	prepared, missing, reviews, pages, examples, err := preflightUnifiedRetranslationPromotion(root, catalog, options.Locale, legacyReviewGate, options.SnapshotID)
	if err != nil {
		return nil, err
	}
	plan := &RetranslationPromotionPlan{
		Locale: options.Locale, UnitCount: pages + examples, PageCount: pages, ExampleCount: examples,
		ReviewApprovedCount: reviews.approved,
		CanApply:            len(missing) == 0 && (!legacyReviewGate || (len(reviews.missing) == 0 && len(reviews.rejected) == 0 && len(reviews.invalid) == 0)),
		MissingEvidence:     missing, MissingReview: reviews.missing, RejectedReview: reviews.rejected, InvalidReview: reviews.invalid,
		Units: make([]RetranslationPromotionUnit, 0, len(prepared)),
	}
	for _, item := range prepared {
		plan.Units = append(plan.Units, item.plan)
		if item.plan.Changed {
			plan.ChangedCount++
		} else {
			plan.UnchangedCount++
		}
		if item.plan.EOFNormalized {
			plan.EOFNormalizedCount++
		}
	}
	if options.Apply {
		if !plan.CanApply {
			return plan, fmt.Errorf("promotion cannot apply: missing or invalid evidence")
		}
		if err := applyRetranslationPromotion(root, catalog, options, prepared, options.ReceiptPath); err != nil {
			return nil, err
		}
	}
	return plan, nil
}

func finalizationMatchesLatestPromotionCandidates(root string, catalog *Catalog, locale, snapshotID string, verified ...QualityCheckFinalization) error {
	// This function compares selection identity only. Callers that have
	// just verified the exact finalization need only its bound manifest.
	var snapshot *QualityCheckSnapshotManifest
	var err error
	if len(verified) > 0 {
		f := verified[0]
		if f.Locale != locale || f.SnapshotID != snapshotID {
			return fmt.Errorf("verified selection finalization mismatch")
		}
		data, readErr := readCompatibilityReference(root, GlossaryArchiveReference{f.SnapshotManifestPath, f.SnapshotManifestSHA256})
		if readErr != nil {
			return readErr
		}
		snapshot, err = parseQualityCheckSnapshotManifest(locale, snapshotID, data)
		if err == nil {
			err = checkSnapshotPackageBinding(root, nil, snapshot, false)
		}
	} else {
		snapshot, err = readHistoricalSnapshotWithContext(root, locale, snapshotID, catalog)
	}
	if err != nil {
		return err
	}
	sourceSuccessor := snapshot.CurrentRevision != nil && snapshot.CurrentRevision.SourceSuccessor != nil
	latest, err := selectLatestRetranslationUnits(root, catalog, locale, sourceSuccessor)
	if err != nil {
		return err
	}
	if len(snapshot.Units) != len(latest.ordered) {
		return errors.New("finalized Snapshot is not the current complete workflow")
	}
	for _, unit := range snapshot.Units {
		if sourceSuccessor && !sourceSuccessorFresh(snapshot, unit.Index) {
			continue // Current authorization has already verified the exact sealed carry.
		}
		choice, ok := latest.selectedByID[unit.UnitID]
		if !ok || choice.batchID != unit.SelectedBatchID || !selectedRetranslationIdentityMatches(catalogMustUnit(catalog, unit.UnitID), choice) {
			return fmt.Errorf("finalized Snapshot unit %s is no longer current", unit.UnitID)
		}
	}
	return nil
}

func catalogMustUnit(catalog *Catalog, id string) *TranslationUnit {
	unit, _ := catalog.Unit(id)
	return unit
}

func preflightUnifiedRetranslationPromotion(root string, catalog *Catalog, locale string, requireLegacyReviews bool, snapshotID string) ([]preparedPromotion, []string, promotionReviewGate, int, int, error) {
	if snapshotID != "" && !requireLegacyReviews {
		s, err := readQualityCheckSnapshotSelection(root, locale, snapshotID)
		if err != nil {
			return nil, nil, promotionReviewGate{}, 0, 0, err
		}
		if s.CurrentRevision != nil && s.CurrentRevision.SourceSuccessor != nil {
			return preflightSourceSuccessorPromotion(root, catalog, s)
		}
		if s.CurrentReattestation != nil && s.CurrentRevision != nil {
			// The outer promotion gate verified the new A-only finalization
			// and exact latest selection. Reuse the current machine-bound
			// Snapshot projection for unchanged and revised candidates alike.
			s, err = readQualityCheckSnapshotForReview(root, locale, snapshotID, catalog)
			if err != nil {
				return nil, nil, promotionReviewGate{}, 0, 0, err
			}
			return preflightSnapshotPromotion(root, catalog, s)
		}
	}
	glossary, err := LoadGlossary(root, locale)
	if err != nil {
		return nil, nil, promotionReviewGate{}, 0, 0, err
	}
	latest, err := selectLatestRetranslationUnits(root, catalog, locale)
	if err != nil {
		return nil, nil, promotionReviewGate{}, 0, 0, err
	}
	prepared := make([]preparedPromotion, 0, len(latest.ordered))
	missing := make([]string, 0)
	reviews := promotionReviewGate{missing: []string{}, rejected: []string{}, invalid: []string{}}
	compatibility := PrepareGlossaryCompatibility(root, locale, catalog)
	var accepted map[string]*validatedRetranslationCandidate
	var guard func() error
	if !requireLegacyReviews && snapshotID != "" {
		accepted, guard, err = prepareAcceptedNativeCandidates(root, catalog, locale, glossary, latest, snapshotID, nil)
		if err != nil {
			return nil, nil, promotionReviewGate{}, 0, 0, err
		}
	}
	for _, unit := range latest.ordered {
		id := unit.ID
		choice, ok := latest.selectedByID[id]
		if !ok {
			missing = append(missing, id)
			continue
		}
		if !selectedRetranslationIdentityMatches(unit, choice) {
			missing = append(missing, id)
			continue
		}
		if choice.result.Status != "passed" {
			missing = append(missing, fmt.Sprintf("%s (latest %s=%s)", id, choice.batchID, choice.result.Status))
			continue
		}
		evidence := accepted[id]
		if evidence == nil {
			evidence, err = validateSelectedRetranslationCandidate(root, catalog, locale, glossary, unit, choice, compatibility)
			if err != nil {
				return nil, nil, promotionReviewGate{}, 0, 0, err
			}
		}
		if requireLegacyReviews {
			reviewState, err := checkPromotionReview(choice.batchDir, choice.batchID, locale, unit, choice.manifest, choice.result, evidence.validation, evidence.candidate, evidence.attempt)
			if err != nil {
				return nil, nil, promotionReviewGate{}, 0, 0, err
			}
			switch reviewState {
			case "missing":
				reviews.missing = append(reviews.missing, id)
				continue
			case "rejected":
				reviews.rejected = append(reviews.rejected, id)
				continue
			case "invalid":
				reviews.invalid = append(reviews.invalid, id)
				continue
			}
			reviews.approved++
		}
		canonicalCandidate := evidence.candidate
		if unit.Kind == UnitKindPage {
			canonicalCandidate = canonicalizeCandidateEOF(evidence.candidate)
		}
		canonicalPath, err := canonicalTranslationUnitCandidatePath(locale, unit)
		if err != nil {
			return nil, nil, promotionReviewGate{}, 0, 0, err
		}
		existing, readErr := os.ReadFile(filepath.Join(root, filepath.FromSlash(canonicalPath)))
		changed := readErr != nil || !bytes.Equal(existing, canonicalCandidate)
		prepared = append(prepared, preparedPromotion{
			plan: RetranslationPromotionUnit{
				UnitID: id, UnitKind: unit.Kind, BatchID: choice.batchID,
				SourceCandidatePath:    filepath.ToSlash(filepath.Join("data", "retranslation-runs", locale, choice.batchID, evidence.candidatePath)),
				CanonicalCandidatePath: canonicalPath, SourceCandidateSHA256: sum(evidence.candidate), CandidateSHA256: sum(canonicalCandidate),
				EOFNormalized: !bytes.Equal(evidence.candidate, canonicalCandidate), Changed: changed,
			},
			candidate: canonicalCandidate, unit: unit, attempt: evidence.attempt,
		})
	}
	if guard != nil {
		if err := guard(); err != nil {
			return nil, nil, promotionReviewGate{}, 0, 0, err
		}
		if err := finalizationMatchesLatestPromotionCandidates(root, catalog, locale, snapshotID); err != nil {
			return nil, nil, promotionReviewGate{}, 0, 0, err
		}
	}
	return prepared, missing, reviews, latest.pageCount, latest.exampleCount, nil
}

func preflightSourceSuccessorPromotion(root string, c *Catalog, s *QualityCheckSnapshotManifest) ([]preparedPromotion, []string, promotionReviewGate, int, int, error) {
	reviews := promotionReviewGate{missing: []string{}, rejected: []string{}, invalid: []string{}}
	if err := checkSourceSuccessorSnapshot(root, c, s, true); err != nil {
		return nil, nil, reviews, 0, 0, err
	}
	if err := checkSourceSuccessorCarryInstallation(root, c, s); err != nil {
		return nil, nil, reviews, 0, 0, err
	}
	if err := sourceSuccessorLatestDelta(root, c, s); err != nil {
		return nil, nil, reviews, 0, 0, err
	}
	return preflightSnapshotPromotion(root, c, s)
}

func preflightSnapshotPromotion(root string, c *Catalog, s *QualityCheckSnapshotManifest) ([]preparedPromotion, []string, promotionReviewGate, int, int, error) {
	reviews := promotionReviewGate{missing: []string{}, rejected: []string{}, invalid: []string{}}
	prepared := make([]preparedPromotion, 0, s.UnitCount)
	for _, row := range s.Units {
		u, err := c.Unit(row.UnitID)
		if err != nil {
			return nil, nil, reviews, 0, 0, err
		}
		candidate, err := readCompatibilityReference(root, GlossaryArchiveReference{row.CandidatePath, row.CandidateSHA256})
		if err != nil {
			return nil, nil, reviews, 0, 0, err
		}
		canonical := candidate
		if u.Kind == UnitKindPage {
			canonical = canonicalizeCandidateEOF(candidate)
		}
		path, err := canonicalTranslationUnitCandidatePath(s.Locale, u)
		if err != nil {
			return nil, nil, reviews, 0, 0, err
		}
		installed, err := readCompatibilityFile(root, path)
		if err != nil && !os.IsNotExist(err) {
			return nil, nil, reviews, 0, 0, err
		}
		prepared = append(prepared, preparedPromotion{unit: u, candidate: canonical, attempt: row.Attempt, plan: RetranslationPromotionUnit{
			UnitID: u.ID, UnitKind: u.Kind, BatchID: row.SelectedBatchID, SourceCandidatePath: row.CandidatePath,
			CanonicalCandidatePath: path, SourceCandidateSHA256: row.CandidateSHA256, CandidateSHA256: sum(canonical),
			EOFNormalized: !bytes.Equal(candidate, canonical), Changed: !bytes.Equal(installed, canonical),
		}})
	}
	return prepared, []string{}, reviews, s.PageCount, s.ExampleCount, nil
}

func checkPromotionReview(batchDir, batchID, locale string, unit *TranslationUnit, manifest RetranslationBatchUnit, result RetranslationUnitResult, validation *RetranslationValidation, candidate []byte, attempt int) (string, error) {
	path := filepath.Join(batchDir, "review", retranslationReviewName(unit))
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "missing", nil
	}
	if err != nil {
		return "", fmt.Errorf("%s: read promotion review: %w", unit.ID, err)
	}
	review, err := decodeTranslationReview(b)
	if err != nil {
		return "invalid", nil
	}
	validationBytes, err := os.ReadFile(filepath.Join(batchDir, filepath.FromSlash(result.ValidationPath)))
	if err != nil {
		return "", fmt.Errorf("%s: read promotion validation for review: %w", unit.ID, err)
	}
	if review.SchemaVersion != TranslationReviewSchemaVersion || review.BatchID != batchID || review.Locale != locale ||
		review.UnitID != unit.ID || review.UnitKind != unit.Kind || review.SourceSHA256 != manifest.SourceSHA256 ||
		review.Attempt != attempt || review.Attempt != validation.Attempt || review.CandidatePath != result.CandidatePath ||
		review.CandidateSHA256 != sum(candidate) || review.ValidationPath != result.ValidationPath || review.ValidationSHA256 != sum(validationBytes) ||
		review.Reviewer == "" || review.ReviewedAt == "" || review.Rubric != TranslationQualityRubric || review.Summary == "" || review.Issues == nil ||
		(review.Decision != "approved" && review.Decision != "rejected") ||
		(review.Rating != "A" && review.Rating != "B" && review.Rating != "C" && review.Rating != "D") {
		return "invalid", nil
	}
	if review.Decision != "approved" || review.Rating != "A" {
		return "rejected", nil
	}
	return "approved", nil
}

func validateUnifiedPromotionEvidence(root, batchDir string, catalog, current *Catalog, unit *TranslationUnit, manifest RetranslationBatchUnit, validation *RetranslationValidation, glossary *Glossary, candidate []byte, locale string, compatibility *PreparedGlossaryCompatibility, outputs ...*protectedTranslation) (int, error) {
	if validation.CandidateSHA256 != "" && validation.CandidateSHA256 != sum(candidate) {
		return 0, fmt.Errorf("%s: current validated candidate SHA mismatch", unit.ID)
	}
	input, err := os.ReadFile(filepath.Join(batchDir, filepath.FromSlash(manifest.InputPath)))
	if err != nil || sum(input) != manifest.InputSHA256 {
		return 0, fmt.Errorf("%s: input_sha256 mismatch", unit.ID)
	}
	protected, err := prepareTranslationUnitInput(unit, glossary)
	exactInput := err == nil && len(protected.Tokens) == manifest.ProtectedTokenCount && (bytes.Equal(input, []byte(protected.Text)) || bytes.Equal(input, canonicalizeRetranslationArtifactEOF([]byte(protected.Text))))
	if !exactInput {
		if manifest.GenerationOrigin != nil {
			return 0, fmt.Errorf("%s: archived invocation formal input changed; proper recovery required", unit.ID)
		}
		// Constraint removal can change protection without changing accepted
		// language semantics. Restore only through an archived glossary tied to
		// this exact historical candidate and a verified compatible scope.
		protected, err = compatibleHistoricalProtectedInput(root, catalog, locale, unit, manifest, input, candidate, compatibility)
		if err != nil {
			return 0, fmt.Errorf("%s: regenerated protected input differs from saved input: %w", unit.ID, err)
		}
	}
	attempt, err := verifySelectedValidationAttempt(batchDir, unit.ID, manifest, validation)
	if err != nil {
		return 0, err
	}
	raw, err := os.ReadFile(filepath.Join(batchDir, filepath.FromSlash(validation.RawResponsePath)))
	if err != nil {
		return 0, fmt.Errorf("%s: read validation raw response: %w", unit.ID, err)
	}
	if attempt == 1 {
		if err := verifyGenerationOrigin(root, locale, unit, manifest, raw); err != nil {
			// A past invocation keeps its archived glossary. Only an exact
			// accepted candidate with formal current carry authority can use
			// the frozen verifier; input equality alone grants no eligibility.
			if carryErr := compatibility.acceptedCandidateCarry(unit, batchDir, manifest, validation, candidate); carryErr != nil {
				return 0, fmt.Errorf("%w; compatible carry rejected: %v", err, carryErr)
			}
			frozen, ok := unit.Adapter.(FrozenGenerationAdapter)
			if !ok {
				return 0, fmt.Errorf("%s: unsupported frozen generation adapter", unit.ID)
			}
			if err := frozen.VerifyFrozenGenerationOrigin(root, locale, *manifest.GenerationOrigin, raw); err != nil {
				return 0, err
			}
		}
	}
	currentEditor := false
	var currentBatch *RetranslationBatchManifest
	if manifest.RevisionFeedbackSource == "quality_check" {
		currentBatch, err = readRetranslationProcessManifest(batchDir, locale, validation.BatchID)
		if err != nil {
			return 0, err
		}
		currentEditor = currentBatch.ProtectionMode == currentRevisionProtection
	}
	if currentEditor {
		found := false
		for _, record := range currentBatch.Units {
			found = found || reflect.DeepEqual(record, manifest)
		}
		if !found {
			return 0, fmt.Errorf("current editor selected record mismatch")
		}
		if len(outputs) > 0 && outputs[0] != nil && attempt == 1 {
			if capable, ok := outputs[0].Adapter.(interface{ CurrentRevisionTransport() bool }); !ok || !capable.CurrentRevisionTransport() {
				return 0, fmt.Errorf("prepared current revision decoder required")
			}
			protected = *outputs[0]
		} else {
			files, _, _, err := whitespaceInvocation(root, currentBatch, manifest, attempt, validation.RawResponsePath, raw)
			if err != nil {
				return 0, err
			}
			if attempt > 1 && files[attemptWhitespaceMember] != nil {
				p, err := whitespaceAttemptFromFiles(root, catalog, currentBatch, manifest, attempt, files)
				if err != nil || p == nil {
					return 0, fmt.Errorf("selected current editor WS1 proof unavailable: %v", err)
				}
				text, tokens, err := p.ProtectedInput(glossary)
				if err != nil {
					return 0, err
				}
				protected = protectedTranslation{Text: text, Tokens: tokens, Adapter: p}
			} else {
				protected, err = readCurrentRevisionDecoder(catalog, glossary, manifest, files)
				if err != nil {
					return 0, err
				}
			}
		}
	}
	freshSurface := false
	retryCatalog := catalog
	if manifest.RevisionFeedbackSource == "surface_review" {
		batch, err := readRetranslationProcessManifest(batchDir, locale, validation.BatchID)
		if err != nil {
			return 0, err
		}
		archive, _, err := importedFreshSurfaceBundle(root, batch)
		if err != nil {
			return 0, err
		}
		if archive != nil {
			// Fresh Surface rechecks own the full current package, even when
			// the selected candidate is read in a historical membership scope.
			retryCatalog = current
			// Prepared outputs already bind the imported invocation and today's
			// semantic inputs. A completed candidate read has the same proof
			// obligations even without a prepared projection. Unprocessed work
			// and other attempts retain the original strict invocation check.
			if len(outputs) == 0 || outputs[0] == nil {
				var refs []GlossaryArchiveReference
				if validation.Status == "passed" && attempt == 1 {
					refs, err = freshSurfacePassedInitialReferences(root, batch)
					if err != nil {
						return 0, err
					}
				}
				if len(refs) != 0 {
					// Only the historical event reader may use the frozen
					// native predecessor A instead of its current installation.
					inputs, err := freshSurfaceSemanticInputsInWorld(root, current, batch, compatibility.historicalSHA != "")
					if err != nil {
						return 0, err
					}
					if err := checkImportedFreshSurfaceInputs(root, batch, archive, inputs); err != nil {
						return 0, err
					}
				} else if _, _, err := currentGenerationBundle(root, current, archive); err != nil {
					return 0, err
				}
			}
			freshSurface = true
		}
	}
	if !currentEditor && len(outputs) > 0 && outputs[0] != nil {
		if !freshSurface {
			if err := checkSurfaceTransportBatch(root, locale, validation.BatchID, []RetranslationBatchUnit{manifest}, false); err != nil {
				return 0, err
			}
		}
		if !freshSurface && manifest.RevisionFeedbackSource != CurrentValidationRevisionFeedback && manifest.RepresentationBridge == nil && !(manifest.RevisionFeedbackSource == "surface_review" && hasSurfaceTransport(root, locale, manifest.RevisionAuthorizationID)) {
			return 0, fmt.Errorf("prepared revision output requires exact revision transport authority")
		}
		protected = *outputs[0]
	} else if !currentEditor {
		if manifest.RevisionFeedbackSource == CurrentValidationRevisionFeedback || manifest.RepresentationBridge != nil {
			batch, err := readRetranslationProcessManifest(batchDir, locale, validation.BatchID)
			if err != nil {
				return 0, err
			}
			if manifest.RepresentationBridge != nil {
				protected, err = frozenBridgeOutput(root, catalog, glossary, locale, manifest)
			} else {
				protected, err = prepareInvocationRetranslationOutput(root, catalog, glossary, locale, batch.Units, manifest, validation.BatchID)
			}
			if err != nil {
				return 0, err
			}
		}
	}
	if !currentEditor && !freshSurface && manifest.RepresentationBridge == nil && hasInheritedBridgePredecessor(manifest) {
		decoder, lineage, err := surfaceTransportOutput(root, catalog, locale, manifest)
		if err == nil && lineage == nil {
			// The invocation may postdate package composition. Resolve its
			// frozen predecessor from the complete owner even when the candidate
			// evidence is read through a historical member.
			decoder, lineage, err = inheritedBridgeOutput(root, current, glossary, locale, manifest, validation.BatchID)
		}
		if err != nil {
			return 0, err
		}
		if lineage != nil {
			protected = decoder
		}
	}
	var candidatePolicy string
	if !currentEditor && attempt == 1 && (manifest.RevisionFeedbackSource == "quality_check" || initialPageBoundaryUnit(manifest, protected.Adapter)) {
		batch, err := readRetranslationProcessManifest(batchDir, locale, validation.BatchID)
		if err != nil {
			return 0, err
		}
		candidatePolicy, _, err = importedPageBoundaryPolicy(root, batch, manifest, attempt, validation.RawResponsePath, raw, protected.Adapter)
		if err != nil {
			return 0, err
		}
	}
	if !currentEditor && attempt > 1 {
		batch, err := readRetranslationProcessManifest(batchDir, locale, validation.BatchID)
		if err != nil {
			return 0, err
		}
		whitespace, _, err := importedWhitespaceAttempt(root, catalog, batch, manifest, attempt, validation.RawResponsePath, raw)
		if err != nil {
			return 0, err
		}
		candidatePolicy, _, err = importedPageBoundaryPolicy(root, batch, manifest, attempt, validation.RawResponsePath, raw, protected.Adapter)
		if err != nil {
			return 0, err
		}
		if candidatePolicy != "" {
			commentRetry, err := importedSurfaceCommentRetry(root, retryCatalog, glossary, batch, manifest, attempt, validation.RawResponsePath, raw)
			if err != nil {
				return 0, err
			}
			if commentRetry != nil {
				text, tokens, _ := commentRetry.ProtectedInput(glossary)
				protected = protectedTranslation{Adapter: commentRetry, Text: text, Tokens: tokens}
			}
		}
		if whitespace != nil {
			text, tokens, _ := whitespace.ProtectedInput(glossary)
			protected = protectedTranslation{Adapter: whitespace, Text: text, Tokens: tokens}
			if err := validateRetranslationCandidateArtifact(candidate); err != nil {
				return 0, err
			}
		}
	}
	restored, failures := protected.restore(string(raw))
	if len(failures) != 0 {
		return 0, fmt.Errorf("%s: restored candidate does not match saved candidate", unit.ID)
	}
	restoredBytes, err := materializePageBoundaryCandidate(protected.Adapter, candidatePolicy, raw, []byte(restored))
	if err != nil {
		return 0, err
	}
	if !bytes.Equal(restoredBytes, candidate) && !bytes.Equal(canonicalizeRetranslationArtifactEOF(restoredBytes), candidate) {
		return 0, fmt.Errorf("%s: restored candidate does not match saved candidate", unit.ID)
	}
	if currentEditor || candidatePolicy != "" {
		if err := validateRetranslationCandidateArtifact(candidate); err != nil {
			return 0, err
		}
	}
	if bytes.Contains(candidate, []byte("GTI18N")) || containsProtectedTranslationToken(candidate) {
		return 0, fmt.Errorf("%s: candidate contains GTI18N token", unit.ID)
	}
	var validationErr error
	if compatibility.historicalSHA != "" {
		validationErr = validateTranslationUnitRepresentation(root, catalog, unit, locale, candidate, glossary)
	} else {
		validationErr = ValidateTranslationUnitCandidate(root, catalog, unit.ID, locale, candidate)
	}
	if err := validationErr; err != nil {
		return 0, fmt.Errorf("%s: canonical validation: %w", unit.ID, err)
	}
	return attempt, nil
}

// The selected attempt inventory is independent of the response decoder.
func verifySelectedValidationAttempt(batchDir, unitID string, manifest RetranslationBatchUnit, validation *RetranslationValidation) (int, error) {
	extension := filepath.Ext(filepath.Base(manifest.InputPath))
	flatID := strings.TrimSuffix(filepath.Base(manifest.InputPath), extension)
	attempt, err := retryValidationAttemptForExtension(validation.RawResponsePath, flatID, extension)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", unitID, err)
	}
	retryDir := filepath.Join(batchDir, "retries", flatID)
	if attempt == 1 {
		entries, readErr := os.ReadDir(retryDir)
		if readErr != nil && !os.IsNotExist(readErr) {
			return 0, fmt.Errorf("%s: inspect retry history: %w", unitID, readErr)
		}
		if readErr == nil && len(entries) != 0 {
			return 0, fmt.Errorf("%s: validation points to attempt-001 but retry history exists", unitID)
		}
	} else if err := validateRetryAttemptSequenceForExtension(retryDir, attempt, attempt, extension); err != nil {
		return 0, fmt.Errorf("%s: invalid final retry provenance: %w", unitID, err)
	}
	if validation.Attempt != attempt {
		return 0, fmt.Errorf("%s: validation attempt %d does not match final raw response attempt %d", unitID, validation.Attempt, attempt)
	}
	return attempt, nil
}

func canonicalizeCandidateEOF(candidate []byte) []byte {
	return canonicalizeRetranslationArtifactEOF(candidate)
}

func readPromotionResult(batchDir, locale, batchID string, unitCount int) (*RetranslationProcessResult, error) {
	b, err := os.ReadFile(filepath.Join(batchDir, "result.json"))
	if err != nil {
		return nil, fmt.Errorf("read retranslation result for %q: %w", batchID, err)
	}
	result, err := decodeRetranslationProcessResult(b)
	if err != nil {
		return nil, fmt.Errorf("parse retranslation result for %q: %w", batchID, err)
	}
	if result.SchemaVersion != retranslationProcessSchemaVersion || result.BatchID != batchID || result.Locale != locale || result.UnitCount != unitCount || len(result.Units) != unitCount {
		return nil, fmt.Errorf("retranslation batch %q has incompatible process result", batchID)
	}
	return result, nil
}

func readPromotionValidation(batchDir, batchID, locale string, manifest RetranslationBatchUnit, result RetranslationUnitResult) (*RetranslationValidation, error) {
	b, err := readCompatibilityFile(batchDir, result.ValidationPath)
	if err != nil {
		return nil, fmt.Errorf("%s: read promotion validation: %w", manifest.UnitID, err)
	}
	return decodeBoundBatchValidation(b, batchID, locale, manifest, result)
}

func decodeBoundBatchValidation(b []byte, batchID, locale string, manifest RetranslationBatchUnit, result RetranslationUnitResult) (*RetranslationValidation, error) {
	unit := &TranslationUnit{ID: manifest.UnitID, Kind: manifest.UnitKind, SourceSHA256: manifest.SourceSHA256}
	validation, err := decodeRetranslationValidation(b, unit)
	if err != nil {
		return nil, fmt.Errorf("%s: parse promotion validation: %w", manifest.UnitID, err)
	}
	if validation.SchemaVersion != retranslationProcessSchemaVersion || validation.BatchID != batchID || validation.Locale != locale || validation.UnitID != manifest.UnitID || validation.UnitKind != manifest.UnitKind || validation.SourceSHA256 != manifest.SourceSHA256 || validation.InputPath != manifest.InputPath || validation.Status != result.Status || validation.CandidatePath != result.CandidatePath {
		return nil, fmt.Errorf("%s: validation does not match manifest/result.json", manifest.UnitID)
	}
	return validation, nil
}

func applyRetranslationPromotion(root string, catalog *Catalog, options RetranslationPromoteOptions, prepared []preparedPromotion, publishedReceipt *string) (resultErr error) {
	var receipt *TargetSuccessorEvidence
	if options.SnapshotID != "" {
		var err error
		receipt, err = prepareNativePromotionReceipt(root, catalog, options, prepared)
		if err != nil {
			return err
		}
	}
	localeDir := filepath.Join(root, "locales", options.Locale)
	statusPath := filepath.Join(localeDir, "status.tsv")
	statuses, err := ReadStatuses(statusPath)
	if err != nil {
		return fmt.Errorf("read canonical status: %w", err)
	}
	allowStaleSource := make(map[string]bool, len(prepared))
	for _, item := range prepared {
		if item.unit == nil || item.unit.ID != item.plan.UnitID || item.unit.SourceSHA256 == "" || sum(item.unit.Source) != item.unit.SourceSHA256 {
			return fmt.Errorf("invalid current-source promotion preparation for %q", item.plan.UnitID)
		}
		allowStaleSource[item.unit.ID] = true
	}
	if err := checkPromotionStatus(root, options.Locale, catalog, statuses, allowStaleSource); err != nil {
		return fmt.Errorf("check canonical status: %w", err)
	}
	statusByID := map[string]int{}
	for i, status := range statuses {
		if _, exists := statusByID[status.UnitID]; exists {
			return fmt.Errorf("duplicate status unit_id %q", status.UnitID)
		}
		statusByID[status.UnitID] = i
	}
	now := options.Now
	if now == nil {
		now = time.Now
	}
	updated := now().UTC().Format(time.RFC3339)
	// An exclusive fixed staging name serializes mutation even when concurrent
	// callers both completed preflight. A crash leaves the lock AND backups.
	staging := filepath.Join(localeDir, ".promotion-staging-transaction")
	if err := os.Mkdir(staging, 0700); err != nil {
		return err
	}
	cleanupStaging := true
	committed := false
	defer func() {
		if cleanupStaging {
			remove := options.removeStaging
			if remove == nil {
				remove = os.RemoveAll
			}
			if err := remove(staging); err != nil {
				state := "none"
				if committed {
					state = "known"
				}
				resultErr = fmt.Errorf("mutation=%s; committed=%t; retained %s; staging cleanup failed: %v; previous error: %v; inspect transaction before further writes", state, committed, staging, err, resultErr)
			}
		}
	}()
	stagedCandidates := filepath.Join(staging, "candidates")
	canonicalCandidates := filepath.Join(localeDir, "candidates")
	if err := copyDirectory(canonicalCandidates, stagedCandidates); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(stagedCandidates, 0755); err != nil {
		return err
	}
	for _, item := range prepared {
		target := filepath.Join(stagedCandidates, filepath.Base(filepath.FromSlash(item.plan.CanonicalCandidatePath)))
		if err := os.WriteFile(target, item.candidate, 0644); err != nil {
			return err
		}
		i, ok := statusByID[item.plan.UnitID]
		if !ok {
			return fmt.Errorf("status missing unit_id %q", item.plan.UnitID)
		}
		statuses[i].State = "ready"
		statuses[i].Attempts = item.attempt
		statuses[i].SourceSHA256 = item.unit.SourceSHA256
		statuses[i].CandidatePath = item.plan.CanonicalCandidatePath
		statuses[i].UpdatedAt = updated
		statuses[i].Note = fmt.Sprintf("retranslation promoted from %s; passed canonical validator", item.plan.BatchID)
	}
	stagedStatus := filepath.Join(staging, "status.tsv")
	if err := writeStatuses(stagedStatus, statuses); err != nil {
		return err
	}
	receiptPath := ""
	if receipt != nil {
		stage := options.stageReceipt
		if stage == nil {
			stage = stageNativePromotionReceipt
		}
		if err := stage(receipt, filepath.Join(staging, "promotion-receipt.json"), stagedStatus); err != nil {
			return fmt.Errorf("stage native promotion receipt: %w", err)
		}
		if err := checkNativePromotionPrecommit(root, receipt); err != nil {
			return err
		}
		receiptPath, err = successorPath(receipt)
		if err != nil {
			return err
		}
	}
	rename := options.rename
	if rename == nil {
		rename = os.Rename
	}
	backupCandidates := filepath.Join(staging, "old-candidates")
	backupStatus := filepath.Join(staging, "old-status.tsv")
	candidatesBackedUp := false
	// Once mutation starts, even panic unwinding must retain recoverable bytes.
	cleanupStaging = false
	if _, err := os.Stat(canonicalCandidates); err == nil {
		if err := rename(canonicalCandidates, backupCandidates); err != nil {
			cleanupStaging = true
			return fmt.Errorf("backup canonical candidates: %w", err)
		}
		candidatesBackedUp = true
	} else if !os.IsNotExist(err) {
		cleanupStaging = true
		return err
	}
	rollbackRename := options.rollbackRename
	if rollbackRename == nil {
		rollbackRename = os.Rename
	}
	rollbackCandidates := func() error {
		if _, err := os.Stat(canonicalCandidates); err == nil {
			if err := rollbackRename(canonicalCandidates, filepath.Join(staging, "failed-candidates")); err != nil {
				cleanupStaging = false
				return err
			}
		} else if !os.IsNotExist(err) {
			cleanupStaging = false
			return err
		}
		if candidatesBackedUp {
			if err := rollbackRename(backupCandidates, canonicalCandidates); err != nil {
				cleanupStaging = false
				return err
			}
		}
		cleanupStaging = true
		return nil
	}
	if err := rename(stagedCandidates, canonicalCandidates); err != nil {
		if recoveryErr := rollbackCandidates(); recoveryErr != nil {
			return fmt.Errorf("mutation=unknown; retained %s; install: %v; rollback: %w", staging, err, recoveryErr)
		}
		return fmt.Errorf("install canonical candidates: %w", err)
	}
	if err := rename(statusPath, backupStatus); err != nil {
		if recoveryErr := rollbackCandidates(); recoveryErr != nil {
			return fmt.Errorf("mutation=unknown; retained %s; status backup: %v; rollback: %w", staging, err, recoveryErr)
		}
		return fmt.Errorf("backup canonical status: %w", err)
	}
	if err := rename(stagedStatus, statusPath); err != nil {
		statusRecoveryErr := rollbackRename(backupStatus, statusPath)
		candidateRecoveryErr := rollbackCandidates()
		if statusRecoveryErr != nil || candidateRecoveryErr != nil {
			cleanupStaging = false
			return fmt.Errorf("mutation=unknown; retained %s; status install: %v; status rollback: %v; candidate rollback: %v", staging, err, statusRecoveryErr, candidateRecoveryErr)
		}
		return fmt.Errorf("install canonical status: %w", err)
	}
	if receipt != nil {
		publish := options.publishReceipt
		if publish == nil {
			publish = os.Link
		}
		publicationErr := checkInstalledNativePromotion(root, filepath.Join(staging, "promotion-receipt.json"), receipt)
		if publicationErr == nil {
			publicationErr = publish(filepath.Join(staging, "promotion-receipt.json"), filepath.Join(root, filepath.FromSlash(receiptPath)))
		}
		if publicationErr != nil {
			// Restore via recoverable renames; never delete the only old bytes.
			statusRecoveryErr := rollbackRename(statusPath, filepath.Join(staging, "failed-status.tsv"))
			if statusRecoveryErr == nil {
				statusRecoveryErr = rollbackRename(backupStatus, statusPath)
			}
			candidateRecoveryErr := rollbackCandidates()
			if statusRecoveryErr != nil || candidateRecoveryErr != nil {
				cleanupStaging = false
				return fmt.Errorf("mutation=unknown; retained %s; receipt publication: %v; status rollback: %v; candidate rollback: %v", staging, publicationErr, statusRecoveryErr, candidateRecoveryErr)
			}
			return fmt.Errorf("publish native promotion receipt: %w", publicationErr)
		}
	}
	cleanupStaging = true
	committed = true
	if publishedReceipt != nil {
		*publishedReceipt = receiptPath
	}
	return nil
}

// checkPromotionStatus retains CheckStatus's complete locale/status validation
// while allowing only preflighted units to carry an old source hash until this
// atomic promotion installs their current-source candidate and status row.
func checkPromotionStatus(root, locale string, catalog *Catalog, statuses []Status, allowStaleSource map[string]bool) error {
	shadow := *catalog
	shadow.Pages = append([]Page(nil), catalog.Pages...)
	shadow.Examples = append([]Example(nil), catalog.Examples...)
	pageIndex := make(map[string]int, len(shadow.Pages))
	exampleIndex := make(map[string]int, len(shadow.Examples))
	for i := range shadow.Pages {
		pageIndex[shadow.Pages[i].ID] = i
	}
	for i := range shadow.Examples {
		exampleIndex[shadow.Examples[i].ID] = i
	}
	for _, status := range statuses {
		unit, err := catalog.Unit(status.UnitID)
		if err != nil {
			return err
		}
		if status.SourceSHA256 == unit.SourceSHA256 {
			continue
		}
		if !allowStaleSource[status.UnitID] {
			return fmt.Errorf("%s: stale source_sha256 without current-source promotion evidence", status.UnitID)
		}
		switch unit.Kind {
		case UnitKindPage:
			shadow.Pages[pageIndex[unit.ID]].SourceSHA256 = status.SourceSHA256
		case UnitKindExample:
			shadow.Examples[exampleIndex[unit.ID]].SourceSHA256 = status.SourceSHA256
		default:
			return fmt.Errorf("%s: unsupported promotion unit kind %q", unit.ID, unit.Kind)
		}
	}
	return CheckStatus(root, locale, &shadow)
}

func copyDirectory(source, target string) error {
	entries, err := os.ReadDir(source)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(target, 0755); err != nil {
		return err
	}
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("non-regular entry in canonical candidates: %s", entry.Name())
		}
		in, err := os.Open(filepath.Join(source, entry.Name()))
		if err != nil {
			return err
		}
		out, err := os.OpenFile(filepath.Join(target, entry.Name()), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err == nil {
			_, err = io.Copy(out, in)
		}
		closeOut := error(nil)
		if out != nil {
			closeOut = out.Close()
		}
		_ = in.Close()
		if err != nil {
			return err
		}
		if closeOut != nil {
			return closeOut
		}
	}
	return nil
}
