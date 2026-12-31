package i18n

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

const (
	GenerationBundleSchemaVersion       = 1
	GenerationResultBundleSchemaVersion = 1
	FormalGenerationModel               = "gpt-6.2-sol-high"
	FormalCodexExtraHighModel           = "gpt-6.2-sol-xhigh"
	FormalChatGPTGenerationModel        = FormalGenerationModel
	FormalReviewerModel                 = FormalGenerationModel
	PreviousSolHighModel                = "gpt-5.6-sol-high"
	PreviousCodexGenerationModel        = "gpt-6-luna-high"
)

// TranslationUnitGenerationBundleMaxFiles includes manifest.json. The ZIP
// carries the exact batch (complete initial or bounded revision/retry), plus
// its source/representation/provenance closure. Every constituent reader uses
// the same finite transport budget.
const (
	TranslationUnitGenerationBundleMaxFiles       = 8192
	TranslationUnitGenerationBundleMaxBytes int64 = 128 << 20
)

func DefaultGenerationModelForProvider(provider string) (string, error) {
	switch provider {
	case string(RetranslationGeneratorChatGPT):
		return FormalChatGPTGenerationModel, nil
	case string(RetranslationGeneratorCodex):
		return FormalGenerationModel, nil
	default:
		return "", fmt.Errorf("provider must be chatgpt or codex")
	}
}

// IsFormalSolHighModel accepts both Sol High identities for existing artifacts
// and results from invocations already in progress.
func IsFormalSolHighModel(model string) bool {
	return model == FormalGenerationModel || model == PreviousSolHighModel
}

// IsFormalSolGenerationModel admits the explicit Codex Extra High identity
// alongside current and historical Sol High Generation. Reviewer admission
// continues to use IsFormalSolHighModel.
func IsFormalSolGenerationModel(provider, model string) bool {
	return (provider == "chatgpt" || provider == "codex") &&
		(IsFormalSolHighModel(model) || provider == "codex" && model == FormalCodexExtraHighModel)
}

var translationUnitGenerationAuthorityPaths = []string{
	"docs/LANGUAGE_DEFECT_EXHAUSTION.md",
	"docs/SURFACE_REVISION_TRANSPORT.md",
	"internal/i18n/surface_transport.go",
	"internal/i18n/surface_transport_origin.go",
	"internal/sitecontent/surface_transport.go",
	"internal/i18n/bridge_successor.go",
	"internal/i18n/same_unit_bridge.go",
	"internal/sitecontent/same_unit_bridge.go",
	"internal/i18n/surface_same_unit_bridge.go",
	"internal/sitecontent/surface_same_unit_bridge.go",
	"internal/i18n/comment_revision_transport.go",
	"internal/sitecontent/comment_revision_transport.go",
	"internal/i18n/attempt_whitespace_codec.go",
	"internal/i18n/attempt_whitespace_workflow.go",
	"internal/sitecontent/attempt_whitespace.go",
	"AGENTS.md",
	"docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md",
	"docs/WORKFLOW_HANDOFF.md",
	"docs/CHATGPT_LANGUAGE_GENERATION.md",
	"docs/CODEX_TRANSLATION.md",
	"docs/RETRANSLATION_RUNBOOK.md",
	"docs/TRANSLATION_TASK_SPEC.md",
	"docs/TRANSLATION_WORKFLOW.md",
}

type GenerationBundleOptions struct {
	Locale                     string
	BatchID                    string
	UnitID                     string
	ApprovedIntervalSelection  string
	ProtectedWhitespaceRepair  bool
	FreshSurfaceGeneration     bool    // Explicit source-only admission for an unconsumed sealed Surface batch.
	FreshSurfaceRetry          bool    // Explicit source-only next attempt for a restored, validation-failed fresh Surface Unit.
	freshSurfaceReconstruction bool    // Only an exact imported source-only archive may reconstruct after consumption.
	approvedIntervalSelection  []byte  // Only canonical reconstruction consumes frozen ZIP bytes.
	candidateBytePolicy        *string // nil selects new-invocation admission; a ZIP supplies its exact policy.
	frozenCommentRetry         *bool   // A canonical check preserves the original Bundle projection choice.
	frozenLanguageFirst        bool
}

type GenerationBundleExpectedOutput struct {
	BundlePath  string `json:"bundle_path"`
	InstallPath string `json:"install_path"`
	UnitID      string `json:"unit_id"`
}

type GenerationBundleManifest struct {
	SchemaVersion       int                              `json:"schema_version"`
	Kind                string                           `json:"kind"`
	TaskKind            string                           `json:"task_kind"`
	Locale              string                           `json:"locale"`
	BatchID             string                           `json:"batch_id"`
	UnitKind            UnitKind                         `json:"unit_kind"`
	Attempt             int                              `json:"attempt"`
	InputIdentitySHA256 string                           `json:"input_identity_sha256"`
	Files               []TransportBundleFile            `json:"files"`
	ExpectedOutputs     []GenerationBundleExpectedOutput `json:"expected_outputs"`
}

type GenerationResultBundleManifest struct {
	RecoveryExecution      *RecoveryExecutionReceipt `json:"recovery_generation_execution,omitempty"`
	SchemaVersion          int                       `json:"schema_version"`
	Kind                   string                    `json:"kind"`
	TaskKind               string                    `json:"task_kind"`
	Locale                 string                    `json:"locale"`
	BatchID                string                    `json:"batch_id"`
	Attempt                int                       `json:"attempt"`
	GenerationBundleSHA256 string                    `json:"generation_bundle_sha256"`
	InputIdentitySHA256    string                    `json:"input_identity_sha256"`
	Provider               string                    `json:"provider"`
	Model                  string                    `json:"model"`
	GenerationManifest     TransportBundleFile       `json:"generation_manifest"`
	Outputs                []TransportBundleFile     `json:"outputs"`
}

type GenerationImportResult struct {
	RecoveryIdentity            string   `json:"recovery_identity,omitempty"`
	GenerationExecutionIdentity string   `json:"generation_execution_identity,omitempty"`
	Locale                      string   `json:"locale"`
	BatchID                     string   `json:"batch_id"`
	TaskKind                    string   `json:"task_kind"`
	Attempt                     int      `json:"attempt"`
	Provider                    string   `json:"provider"`
	Model                       string   `json:"model"`
	InstalledPaths              []string `json:"installed_paths"`
	InputIdentitySHA256         string   `json:"input_identity_sha256"`
	GenerationBundleSHA256      string   `json:"generation_bundle_sha256"`
}

type generationContext struct {
	CandidateBytePolicy      string   `json:"candidate_byte_policy,omitempty"`
	FreshSurfaceRetry        bool     `json:"fresh_surface_retry,omitempty"`
	CurrentInputs            bool     `json:"current_inputs"`
	RevisionTransportCapable bool     `json:"revision_transport_capable,omitempty"`
	SchemaVersion            int      `json:"schema_version"`
	Kind                     string   `json:"kind"`
	TaskKind                 string   `json:"task_kind"`
	Locale                   string   `json:"locale"`
	BatchID                  string   `json:"batch_id"`
	UnitKind                 UnitKind `json:"unit_kind"`
	Attempt                  int      `json:"attempt"`
	Instruction              string   `json:"instruction"`
	UnitIDs                  []string `json:"unit_ids"`
}

func ExportTranslationUnitGenerationBundle(root string, catalog *Catalog, options GenerationBundleOptions) ([]byte, GenerationBundleManifest, error) {
	var data []byte
	var manifest GenerationBundleManifest
	err := withReadonlyGenerationInputs(root, catalog, func(scoped *Catalog) error {
		var err error
		data, manifest, err = exportTranslationUnitGenerationBundle(root, scoped, options)
		return err
	})
	return data, manifest, err
}

func exportTranslationUnitGenerationBundle(root string, catalog *Catalog, options GenerationBundleOptions) ([]byte, GenerationBundleManifest, error) {
	common, err := prepareGenerationBundleCommon(root, catalog, options.Locale, options.BatchID)
	if err != nil {
		return nil, GenerationBundleManifest{}, err
	}
	return buildTranslationUnitGenerationBundle(root, catalog, options, common, nil)
}

type generationBundleCommon struct {
	batchDir      string
	manifest      *RetranslationBatchManifest
	manifestEntry generationBundleInput
	importedFresh []byte
	importRefs    []GlossaryArchiveReference
	glossary      *Glossary
}

func prepareGenerationBundleCommon(root string, catalog *Catalog, locale, batchID string) (*generationBundleCommon, error) {
	if _, _, err := LoadLanguageAuditPolicy(root, locale, nil); err != nil {
		return nil, err
	}
	if catalog == nil {
		return nil, errors.New("generation bundle catalog is required")
	}
	if err := ValidateLocaleName(locale); err != nil {
		return nil, err
	}
	if err := validateBatchID(batchID); err != nil {
		return nil, err
	}
	if err := RequireNewLanguageGlossaryReview(root, locale); err != nil {
		return nil, fmt.Errorf("generation bundle requires current Glossary Review coverage: %w", err)
	}
	if err := requireActiveRetranslationBranch(root, locale, batchID); err != nil {
		return nil, err
	}
	batchDir := filepath.Join(root, "data", "retranslation-runs", locale, batchID)
	if err := ensureNoGenerationImportPending(batchDir); err != nil {
		return nil, err
	}
	manifest, err := readRetranslationProcessManifest(batchDir, locale, batchID)
	if err != nil {
		return nil, err
	}
	importedFresh, importRefs, err := importedFreshSurfaceBundle(root, manifest)
	if err != nil {
		return nil, err
	}
	// Prove the complete caller-selected package before historical revision
	// readers derive their own predecessor catalogs. A receipt must never turn
	// an explicitly wrong package into the right one or infer scope from a batch.
	_, _, _, ordered, err := translationAuthorizationScope(catalog)
	if err != nil {
		return nil, fmt.Errorf("generation bundle requires complete package scope: %w", err)
	}
	packageMembers := map[string]bool{}
	for _, unit := range ordered {
		packageMembers[unit.ID] = true
	}
	// Immutable saved inputs are transport evidence, not current source
	// authority. Rebuild every formal input before declaring a bundle current.
	glossary, err := LoadGlossary(root, locale)
	if err != nil {
		return nil, err
	}
	for _, record := range manifest.Units {
		if !packageMembers[record.UnitID] {
			return nil, fmt.Errorf("generation batch Unit outside selected complete package scope: %s", record.UnitID)
		}
		unit, err := catalog.Unit(record.UnitID)
		if err != nil {
			return nil, fmt.Errorf("stale formal unit: %w", err)
		}
		if unit.Kind != record.UnitKind || unit.SourcePath != record.SourcePath || unit.SourceSHA256 != record.SourceSHA256 || sum(unit.Source) != record.SourceSHA256 {
			return nil, fmt.Errorf("%s: stale formal source identity", record.UnitID)
		}
		protected, err := prepareTranslationUnitInput(unit, glossary)
		if err != nil {
			return nil, err
		}
		input := []byte(protected.Text)
		if manifest.ArtifactEOF == retranslationArtifactEOFSingleLF {
			input = canonicalizeRetranslationArtifactEOF(input)
		}
		if sum(input) != record.InputSHA256 || len(protected.Tokens) != record.ProtectedTokenCount {
			return nil, fmt.Errorf("%s: stale protected input", record.UnitID)
		}
	}
	manifestRepo := filepath.ToSlash(filepath.Join("data", "retranslation-runs", locale, batchID, "manifest.json"))
	manifestData, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(manifestRepo)))
	if err != nil {
		return nil, err
	}

	return &generationBundleCommon{batchDir, manifest, generationBundleInput{"formal/manifest.json", manifestRepo, manifestData}, importedFresh, importRefs, glossary}, nil
}

func buildTranslationUnitGenerationBundle(root string, catalog *Catalog, options GenerationBundleOptions, common *generationBundleCommon, batch *retryHandoffPreparation) ([]byte, GenerationBundleManifest, error) {
	batchDir, manifest, importedFresh, glossary := common.batchDir, common.manifest, common.importedFresh, common.glossary
	var err error
	if options.ProtectedWhitespaceRepair && (options.UnitID == "" || options.ApprovedIntervalSelection != "" || len(options.approvedIntervalSelection) != 0) {
		return nil, GenerationBundleManifest{}, fmt.Errorf("protected whitespace repair requires a single ordinary retry Unit")
	}
	freshSurface := options.FreshSurfaceGeneration || importedFresh != nil
	if freshSurface && manifest.TransportRecovery != nil {
		return nil, GenerationBundleManifest{}, fmt.Errorf("fresh Surface Generation cannot use recovery authority")
	}
	if options.FreshSurfaceGeneration && (options.UnitID != "" || options.ProtectedWhitespaceRepair || options.ApprovedIntervalSelection != "" || len(options.approvedIntervalSelection) != 0) {
		return nil, GenerationBundleManifest{}, fmt.Errorf("fresh Surface Generation requires the complete unconsumed batch without another transport mode")
	}
	if options.FreshSurfaceRetry && (importedFresh == nil || options.UnitID == "" || options.FreshSurfaceGeneration || options.ProtectedWhitespaceRepair || options.ApprovedIntervalSelection != "" || len(options.approvedIntervalSelection) != 0) {
		return nil, GenerationBundleManifest{}, fmt.Errorf("fresh-surface-retry requires one failed Unit of an imported fresh Surface batch without another transport mode")
	}
	if freshSurface && options.UnitID == "" && !options.freshSurfaceReconstruction {
		if err := requireUnconsumedFreshSurfaceBatch(batchDir); err != nil {
			return nil, GenerationBundleManifest{}, err
		}
	}
	var recoveryEvaluation *recoveryInvocationEvaluation
	if manifest.TransportRecovery != nil && options.ApprovedIntervalSelection == "" {
		recoveryEvaluation, err = prepareRecoveryInvocationEvaluation(root, catalog, manifest)
		if err != nil {
			return nil, GenerationBundleManifest{}, err
		}
	}
	selection, err := generationApprovedIntervalSelectionInRecovery(root, catalog, manifest, options, recoveryEvaluation)
	if err != nil {
		return nil, GenerationBundleManifest{}, err
	}
	if !freshSurface {
		if err := checkSurfaceTransportBatch(root, options.Locale, options.BatchID, manifest.Units, true); err != nil {
			return nil, GenerationBundleManifest{}, err
		}
	}
	taskKind := "translation-unit-initial"
	for _, unit := range manifest.Units {
		if unit.ReexportReason == RetranslationReexportReasonGlossaryInputStale {
			taskKind = "translation-unit-glossary-stale-recovery"
			break
		}
		if unit.RevisionFeedbackSource != "" {
			taskKind = "translation-unit-revision"
			break
		}
	}
	if freshSurface {
		taskKind = surfaceFreshGenerationTask
	}
	originTaskKind := taskKind // Machine retry retains the original semantic task.
	if manifest.TransportRecovery != nil {
		taskKind = TransportRecoveryTaskKind
		originTaskKind = "translation-unit-revision"
	}
	attempt := 1
	selected := manifest.Units
	var whitespaceInputs []generationBundleInput
	var checkWhitespace func() error
	candidateBytePolicy := ""
	priorOrdinaryPageBoundary := ""
	qcPageBoundary := false
	var commentRetry *CommentRevisionTransport
	var languageFirst string
	var retryPredecessor []generationBundleInput
	var checkRetryPredecessor func() error
	var freshRetryInputs []generationBundleInput
	var retryEvidence []struct {
		bundle, repository string
		data               []byte
	}
	if options.UnitID == "" && !options.freshSurfaceReconstruction {
		if _, err := os.Lstat(filepath.Join(batchDir, "raw-responses")); err == nil {
			return nil, GenerationBundleManifest{}, fmt.Errorf("formal raw-responses already exists for batch %s", options.BatchID)
		} else if !os.IsNotExist(err) {
			return nil, GenerationBundleManifest{}, err
		}
	} else if options.UnitID != "" {
		taskKind = "translation-unit-retry"
		var record *RetranslationBatchUnit
		for i := range manifest.Units {
			if manifest.Units[i].UnitID == options.UnitID {
				record = &manifest.Units[i]
				break
			}
		}
		if record == nil {
			return nil, GenerationBundleManifest{}, fmt.Errorf("translation unit %q is not in batch %s", options.UnitID, options.BatchID)
		}
		selected = []RetranslationBatchUnit{*record}
		unit, err := catalog.Unit(record.UnitID)
		if err != nil {
			return nil, GenerationBundleManifest{}, err
		}
		validationName := strings.TrimSuffix(filepath.Base(record.InputPath), filepath.Ext(record.InputPath)) + ".json"
		validationRepo := filepath.ToSlash(filepath.Join("data", "retranslation-runs", options.Locale, options.BatchID, "validation", validationName))
		validationData, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(validationRepo)))
		if err != nil {
			return nil, GenerationBundleManifest{}, fmt.Errorf("read current retry validation: %w", err)
		}
		validation, err := decodeRetranslationValidation(validationData, unit)
		if err != nil || validation.SchemaVersion != retranslationProcessSchemaVersion || validation.BatchID != options.BatchID || validation.Locale != options.Locale || validation.UnitID != options.UnitID ||
			(validation.Status != "restore_failed" && validation.Status != "validation_failed") {
			return nil, GenerationBundleManifest{}, fmt.Errorf("translation unit %q is not in retryable restore_failed/validation_failed state", options.UnitID)
		}
		resultRepo := filepath.ToSlash(filepath.Join("data", "retranslation-runs", options.Locale, options.BatchID, "result.json"))
		resultData, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(resultRepo)))
		if err != nil {
			return nil, GenerationBundleManifest{}, err
		}
		result, err := decodeRetranslationProcessResult(resultData)
		if err != nil || result.SchemaVersion != retranslationProcessSchemaVersion || result.BatchID != options.BatchID || result.Locale != options.Locale || result.UnitCount != len(result.Units) || result.UnitCount != manifest.UnitCount {
			return nil, GenerationBundleManifest{}, fmt.Errorf("retranslation batch %q has incompatible process result", options.BatchID)
		}
		matches := 0
		for _, item := range result.Units {
			if item.UnitID == options.UnitID {
				matches++
				if item.Status != validation.Status {
					return nil, GenerationBundleManifest{}, fmt.Errorf("current validation for %s does not match result.json", options.UnitID)
				}
			}
		}
		if matches != 1 {
			return nil, GenerationBundleManifest{}, fmt.Errorf("result.json must contain exactly one %s", options.UnitID)
		}
		name := filepath.Base(record.InputPath)
		currentAttempt, err := retryValidationAttemptForExtension(validation.RawResponsePath, strings.TrimSuffix(name, filepath.Ext(name)), filepath.Ext(name))
		if err != nil || currentAttempt != validation.Attempt {
			return nil, GenerationBundleManifest{}, fmt.Errorf("current retry attempt identity mismatch for %s", options.UnitID)
		}
		attempt = currentAttempt + 1
		if options.FreshSurfaceRetry {
			freshRetryInputs, err = freshSurfaceRetryInputs(root, catalog, glossary, manifest, *record, validation, validationData, resultData)
			if err != nil {
				return nil, GenerationBundleManifest{}, err
			}
			checkRetryPredecessor = func() error {
				fresh, err := freshSurfaceRetryInputs(root, catalog, glossary, manifest, *record, validation, validationData, resultData)
				if err != nil || !reflect.DeepEqual(fresh, freshRetryInputs) {
					return fmt.Errorf("fresh Surface retry evidence changed: %v", err)
				}
				return nil
			}
		} else {
			if record.RevisionFeedbackSource == "quality_check" || initialPageBoundaryUnit(*record, unit.Adapter) {
				raw, err := readCompatibilityFile(root, filepath.ToSlash(filepath.Join("data/retranslation-runs", manifest.Locale, manifest.BatchID, validation.RawResponsePath)))
				if err != nil {
					return nil, GenerationBundleManifest{}, err
				}
				priorOrdinaryPageBoundary, _, err = importedPageBoundaryPolicy(root, manifest, *record, validation.Attempt, validation.RawResponsePath, raw, unit.Adapter)
				if err != nil {
					return nil, GenerationBundleManifest{}, err
				}
				if priorOrdinaryPageBoundary != "" && options.ProtectedWhitespaceRepair {
					return nil, GenerationBundleManifest{}, fmt.Errorf("Page boundary policy requires ordinary retry")
				}
			}
			if importedFresh != nil && !options.ProtectedWhitespaceRepair && (options.candidateBytePolicy == nil || *options.candidateBytePolicy != "") {
				candidateBytePolicy, err = preparePageBoundaryRetry(root, manifest, *record, unit, validation)
				if err != nil {
					return nil, GenerationBundleManifest{}, err
				}
				if options.candidateBytePolicy != nil && *options.candidateBytePolicy != candidateBytePolicy {
					return nil, GenerationBundleManifest{}, fmt.Errorf("Page candidate byte contract is stale or unsupported")
				}
			}
			if candidateBytePolicy == "" && priorOrdinaryPageBoundary == "" {
				whitespaceInputs, err = prepareWhitespaceRetry(root, catalog, manifest, *record, validation, validationData, options.ProtectedWhitespaceRepair)
				if err != nil {
					return nil, GenerationBundleManifest{}, err
				}
			}
			if len(whitespaceInputs) > 0 {
				checkWhitespace = func() error {
					data, err := readCompatibilityFile(root, validationRepo)
					if err != nil || !bytes.Equal(data, validationData) {
						return fmt.Errorf("whitespace retry validation changed during export")
					}
					fresh, err := prepareWhitespaceRetry(root, catalog, manifest, *record, validation, validationData, true)
					if err != nil || len(fresh) != len(whitespaceInputs) {
						return fmt.Errorf("whitespace retry inputs changed: %v", err)
					}
					for i := range fresh {
						if fresh[i].path != whitespaceInputs[i].path || !bytes.Equal(fresh[i].data, whitespaceInputs[i].data) {
							return fmt.Errorf("whitespace retry input drift")
						}
					}
					return nil
				}
			} else {
				retryPredecessor, err = ordinaryRetryPredecessorInputs(root, manifest, *record, validation)
				if err != nil {
					return nil, GenerationBundleManifest{}, err
				}
				if len(retryPredecessor) > 0 {
					onCommentCarry := candidateBytePolicy == pageBoundaryCandidateV1 && strings.HasPrefix(validation.Error, "code-comment gate: "+teachingCommentCarry+":")
					chooseEditor := onCommentCarry && (options.frozenCommentRetry == nil || *options.frozenCommentRetry || options.frozenLanguageFirst)
					if chooseEditor {
						commentRetry, languageFirst, err = selectSurfaceCommentRetry(root, catalog, glossary, manifest, *record, validation, retryPredecessor[0].data, options.frozenCommentRetry)
						if err != nil {
							return nil, GenerationBundleManifest{}, err
						}
					}
					checkRetryPredecessor = func() error {
						for path, want := range map[string][]byte{validationRepo: validationData, resultRepo: resultData} {
							fresh, err := readCompatibilityFile(root, path)
							if err != nil || !bytes.Equal(fresh, want) {
								return fmt.Errorf("ordinary retry validation/result changed during export")
							}
						}
						if importedFresh != nil && candidateBytePolicy != "" {
							policy, err := preparePageBoundaryRetry(root, manifest, *record, unit, validation)
							if err != nil || policy != candidateBytePolicy {
								return fmt.Errorf("Page candidate byte contract evidence changed: %v", err)
							}
						}
						fresh, err := ordinaryRetryPredecessorInputs(root, manifest, *record, validation)
						if err != nil || !reflect.DeepEqual(fresh, retryPredecessor) {
							return fmt.Errorf("ordinary retry predecessor changed during export: %v", err)
						}
						if chooseEditor {
							projection, instruction, err := selectSurfaceCommentRetry(root, catalog, glossary, manifest, *record, validation, fresh[0].data, options.frozenCommentRetry)
							if err != nil || !bytes.Equal(mustJSON(projection), mustJSON(commentRetry)) || instruction != languageFirst {
								return fmt.Errorf("Surface retry editor evidence changed: %v", err)
							}
						}
						return nil
					}
				}
			}
		}
		retryEvidence = append(retryEvidence,
			struct {
				bundle, repository string
				data               []byte
			}{"formal/retry/current-validation.json", validationRepo, validationData},
			struct {
				bundle, repository string
				data               []byte
			}{"formal/retry/result.json", resultRepo, resultData},
		)
	}

	type entry = generationBundleInput
	entries := []entry{common.manifestEntry}
	var freshSurfaceInputs []generationBundleInput
	if freshSurface {
		if batch != nil {
			freshSurfaceInputs = batch.surfaceInputs
		} else {
			freshSurfaceInputs, err = prepareGenerationBundleSurface(root, catalog, common)
			if err != nil {
				return nil, GenerationBundleManifest{}, err
			}
		}
		entries = append(entries, freshSurfaceInputs...)
	}
	entries = append(entries, whitespaceInputs...)
	entries = append(entries, retryPredecessor...)
	entries = append(entries, freshRetryInputs...)
	if commentRetry != nil {
		entries = append(entries,
			entry{commentTransportPath(selected[0]), "", mustJSON(commentRetry)},
			entry{surfaceCommentRetryTemplate(selected[0]), "", canonicalizeRetranslationArtifactEOF([]byte(commentRetry.Text))},
		)
	}
	// An admitted deletion-only WS1 retry has its own exact imported origin.
	// The initial revision capability is historical: the retry never needs
	// another language editor. Complete batch/source/glossary identity and the
	// WS1 builder's sealed origin/deletion checks remain required.
	revisionWS1 := originTaskKind == "translation-unit-revision" && len(whitespaceInputs) > 0 && len(selected) == 1
	surfaceWS1 := revisionWS1 && selected[0].RevisionFeedbackSource == "surface_review"
	if originTaskKind == "translation-unit-revision" && !revisionWS1 {
		prepared := map[string]protectedTranslation{}
		revisionInputs, err := revisionGenerationInputsForBatch(root, catalog, manifest, []map[string]protectedTranslation{prepared}, true, selection)
		if err != nil {
			return nil, GenerationBundleManifest{}, err
		}
		if err := validateOrdinaryQCRevisionTemplates(root, catalog, glossary, manifest, revisionInputs, prepared); err != nil {
			return nil, GenerationBundleManifest{}, err
		}
		for _, input := range revisionInputs {
			if !strings.HasPrefix(input.path, qcPageBoundaryPredecessorPrefix) {
				continue
			}
			if !qcPageBoundary && (candidateBytePolicy != "" || manifest.TransportRecovery != nil) {
				return nil, GenerationBundleManifest{}, fmt.Errorf("mixed Page boundary policy authority")
			}
			if options.UnitID != "" && input.path == qcPageBoundaryPredecessorMember(options.UnitID) {
				if priorOrdinaryPageBoundary != pageBoundaryCandidateV1 || len(whitespaceInputs) > 0 {
					return nil, GenerationBundleManifest{}, fmt.Errorf("ordinary QC Page boundary retry lacks its previous policy")
				}
				priorOrdinaryPageBoundary = "" // The selected output retained its exact marker.
			}
			qcPageBoundary, candidateBytePolicy = true, pageBoundaryCandidateV1
		}
		if priorOrdinaryPageBoundary != "" {
			return nil, GenerationBundleManifest{}, fmt.Errorf("ordinary QC Page boundary retry lost its predecessor policy")
		}
		entries = append(entries, revisionInputs...)
	}
	if manifest.TransportRecovery != nil {
		entries, err = recoveryGenerationInputsFromAuthority(root, catalog, manifest, entries, recoveryEvaluation.authority, recoveryEvaluation.members)
		if err != nil {
			return nil, GenerationBundleManifest{}, err
		}
	}
	if selection != nil && originTaskKind != "translation-unit-revision" {
		return nil, GenerationBundleManifest{}, fmt.Errorf("approved interval selection requires current-validation revision")
	}
	// Ordinary retries inherit the selected attempt's exact import policy.
	// Never infer it from today's source for a legacy or manual attempt.
	if originTaskKind == "translation-unit-initial" && taskKind == "translation-unit-retry" {
		candidateBytePolicy = priorOrdinaryPageBoundary
	} else if originTaskKind == "translation-unit-initial" && manifest.ArtifactEOF == retranslationArtifactEOFSingleLF && manifest.ProtectionMode == "default" && len(whitespaceInputs) == 0 {
		for _, record := range selected {
			unit, err := catalog.Unit(record.UnitID)
			if err != nil {
				return nil, GenerationBundleManifest{}, err
			}
			if initialPageBoundaryUnit(record, unit.Adapter) {
				candidateBytePolicy = pageBoundaryCandidateV1
				break
			}
		}
	}
	unitIDs := make([]string, 0, len(selected))
	expected := make([]GenerationBundleExpectedOutput, 0, len(selected))
	for _, record := range manifest.Units { // complete formal batch input is indivisible, including retry.
		data, err := os.ReadFile(filepath.Join(batchDir, filepath.FromSlash(record.InputPath)))
		if err != nil {
			return nil, GenerationBundleManifest{}, err
		}
		if sum(data) != record.InputSHA256 {
			return nil, GenerationBundleManifest{}, fmt.Errorf("%s: input hash mismatch", record.UnitID)
		}
		entries = append(entries, entry{filepath.ToSlash(filepath.Join("formal", record.InputPath)), filepath.ToSlash(filepath.Join("data", "retranslation-runs", options.Locale, options.BatchID, record.InputPath)), data})
	}
	for _, record := range selected {
		unitIDs = append(unitIDs, record.UnitID)
		name := filepath.Base(record.InputPath)
		install := filepath.ToSlash(filepath.Join("raw-responses", name))
		if taskKind == "translation-unit-retry" {
			ext := filepath.Ext(name)
			flat := strings.TrimSuffix(name, ext)
			install = filepath.ToSlash(filepath.Join("retries", flat, fmt.Sprintf("attempt-%03d%s", attempt, ext)))
		}
		expected = append(expected, GenerationBundleExpectedOutput{BundlePath: filepath.ToSlash(filepath.Join("outputs", name)), InstallPath: install, UnitID: record.UnitID})
	}
	for _, item := range retryEvidence {
		entries = append(entries, entry{item.bundle, item.repository, item.data})
	}
	glossaryRepo := filepath.ToSlash(filepath.Join("locales", options.Locale, "glossary.yaml"))
	glossaryData, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(glossaryRepo)))
	if err != nil {
		return nil, GenerationBundleManifest{}, err
	}
	entries = append(entries, entry{"formal/glossary.yaml", glossaryRepo, glossaryData})
	context := generationContext{
		CandidateBytePolicy: candidateBytePolicy,
		FreshSurfaceRetry:   options.FreshSurfaceRetry,
		CurrentInputs:       true,
		SchemaVersion:       GenerationBundleSchemaVersion, Kind: "go-tour-i18n/generation-context",
		TaskKind: taskKind, Locale: options.Locale, BatchID: options.BatchID, UnitKind: manifest.UnitKind,
		Attempt: attempt, UnitIDs: unitIDs,
		Instruction: "Generate only the exact expected output files. Preserve protected tokens exactly and uniquely; add no explanation or Markdown fence; every output must be UTF-8 and end with exactly one LF.",
	}
	if selection != nil {
		context.Instruction += " Approved-interval mode: formal/approved-interval-selection.json explicitly selects opaque whole approved intervals. Use ONLY the supplied formal/protected-candidates projection and its distinct GTI18N_AI1 tokens, exact/unique and in order. Preserve the entire opaque parent. Source children inventory does not grant target leaf mapping. Never translate or reconstruct opaque bytes or ordinary P tokens. Active canonical validation and independent re-QC remain mandatory."
	}
	freshRepresentationGeneration := false
	for _, entry := range entries {
		if entry.path == representationFreshGenerationMember {
			freshRepresentationGeneration = true
		}
	}
	revisionInstructionBase := context.Instruction
	if originTaskKind == "translation-unit-revision" && !revisionWS1 {
		for _, r := range manifest.Units {
			if r.RevisionFeedbackSource == "surface_review" {
				context.RevisionTransportCapable = true
				break
			}
		}
		template := "the validated predecessor protected raw response"
		for _, entry := range entries {
			if strings.HasPrefix(entry.path, revisionCompatibilityPrefix) {
				template = "the validated predecessor template with CURRENT tokens. Where keep protection was removed, formal/historical-protected-candidates is evidence only. Edit released text only within the authorized finding scope"
				break
			}
		}
		context.Instruction += " Semantic task: translation-unit-revision. formal/inputs contains protected English/source input; formal/candidates contains the exact reviewed restored candidate for semantic, structure and finding closure comparison only. Edit formal/protected-candidates/<input basename>, " + template + ". Outputs must remain protected raw responses with every protected token exactly and uniquely preserved; never output the restored candidate, reconstruct token mapping, retranslate the whole Unit from English, or fetch another candidate from the repository. Close every authorized finding and its affected locality."
		if qc033InlineWhitespaceBatch(options.Locale, options.BatchID) {
			context.Instruction += " For QC033 index 9, whitespace immediately following tokens P13, P67, P89, P92, P116, P153 and P170 is exposed exactly for the corresponding seven findings. Keep each token in place. Remove the entire exposed LF and indentation when closing its finding. Keep every other response byte unchanged, including the final LF. The ordinary Han–Latin spacing at P156 remains protected."
		}
		if context.RevisionTransportCapable {
			context.Instruction += " Surface revision transport capability is separately bound by formal/surface-transport-authority and formal/surface-transport. When kind is surface-source-region-projection, formal/protected-candidates is the supplied revision-only bounded editor, not the old raw: edit ONLY its exposed regions, preserving all boundary tokens exactly and in order. All other prose, comments, code, identifiers, directives, literals and link structure remain opaque. Teaching-comment prose and any explicitly exposed natural-language occurrence are separate regions; preserve the identifier tokens even when an editable occurrence has the same spelling. A source-bound inline API descriptor grants only its natural-language payload, never the adjacent API identity or code delimiters. formal/historical-protected-candidates retains exact passed raw. No new representation mapping may be invented. The authority does not approve language quality or grant QC/other-Unit scope."
		}
		context.Instruction += " For current-validation comment authority, formal/comment-revision-transport contains a deterministic candidate-specific projection: formal/protected-candidates exposes ONLY the exact authorized teaching-comment bodies and their source-owned bindings; all unrelated prose, code, delimiters, directives and other comments are opaque boundaries. Edit those exposed bodies, retain every projection token exactly and uniquely in its own slot, and use only this projection token set. formal/historical-protected-candidates preserves the original passed raw for reference. The importer/process restores the complete candidate; do not reconstruct token mappings."
		for _, record := range manifest.Units {
			if record.RepresentationBridge != nil {
				context.Instruction += " An explicit same-Unit representation bridge authorizes the ordinary protected revision template in formal/protected-candidates. It restores to the exact same reviewed candidate under the existing artifact framing; formal/representation-bridge freezes its immutable QC, historical restricted raw, original mapping, ordinary ancestor and machine construction authority. Edit this supplied template only, preserve its tokens exactly and uniquely, and follow each unchanged QC rating/finding locally. Do not reconstruct mappings, re-protect candidate prose, treat the bridge as a language result, or expand the finding scope."
				break
			}
		}
		boundedTeaching := false
		for _, record := range selected {
			if record.RepresentationBridge == nil {
				continue
			}
			for _, item := range entries {
				if item.path != qcTeachingBridgeMember(record.UnitID) {
					continue
				}
				var receipt QualityCheckSurfaceReopen
				if err := decodeStrictCourseSourceDescriptionReviewJSON(item.data, &receipt); err != nil || receipt.SameUnitBridge == nil {
					return nil, GenerationBundleManifest{}, fmt.Errorf("QC teaching bridge instruction receipt mismatch: %v", err)
				}
				for _, binding := range receipt.SameUnitBridge.Bindings {
					if binding.UnitID == record.UnitID && len(binding.TeachingRegions) > 0 {
						boundedTeaching = true
					}
				}
			}
		}
		if boundedTeaching {
			context.Instruction += " QC teaching projection v1: only a Unit whose own formal/representation-bridge receipt binding contains qc_teaching_regions_v1 and qc_teaching_projection_sha256 uses this bounded teaching editor. Edit ONLY the exposed payloads in that Unit's supplied formal/protected-candidates template; all GTI18N tokens must remain exact, unique and ordered. Keep the independently bound technical identities even when an editable ordinary noun has the same source spelling. Never use formal/inputs P tokens as output tokens or reconstruct a whole restored candidate. Other Units keep their original ordinary representation. Existing Independent QC and A-only gates remain mandatory."
		}
		context.Instruction += " If formal/current-validation-predecessor-transport is present, it is a deterministic representation-only capability: use the supplied formal/protected-candidates template and preserve its exact tokens. The sealed Surface/QC ancestor supplies only the decoder; the unchanged current-validation reopen supplies this revision's A predecessor, exact Unit set and machine finding. Historical raw is preserved separately. Do not infer target-language mappings, reuse an ancestor QC finding as current authority, or treat this transport as candidate approval."

		context.Instruction += " For an explicitly reconciled replacement, formal/protected-candidates is a deterministic source-coordinate rebase that restores byte-exactly to the historical candidate; formal/historical-protected-candidates retains the original raw response. The immutable successor reopen and frozen representation proof are in formal/surface-authority. Use only the current token set for outputs."
		for _, record := range manifest.Units {
			if record.RevisionFeedbackSource == RepresentationRevisionFeedback {
				context.Instruction += " Exception for representation_machine authority: formal/protected-candidates is an explicitly INCOMPLETE revision scaffold, not the reviewed candidate. Only the exact unbindable prose intervals listed in formal/representation-revision-scope.json contain verbatim source text. Use formal/candidates and formal/historical-protected-candidates for the actual frozen reviewed translation. Generate a locally complete revision of those intervals and necessary adjacent grammar, preserving original meaning and unrelated reviewed prose. Do not treat source scaffolding as an approved translation or guess a historical protected-token occurrence. Output normal current protected raw with every current token exact and unique; validation and independent re-QC remain mandatory."
				break
			}
		}
		if freshRepresentationGeneration {
			context.Instruction = revisionInstructionBase + " Semantic task: fresh Generation for the ONE current Page explicitly authorized by formal/representation-fresh-generation-scope.json. Generate the complete Page from formal/inputs and its identical source-only formal/protected-candidates template, using every current protected token exactly and uniquely. The predecessor candidate/raw is historical reference only; its A is NOT carried and there is no reviewed target-language editing baseline. Do not reconstruct the historical decoder, guess target token mappings, or expand to any other Page. This machine admission asserts no language defect or approval. Current validation and independent re-QC are mandatory."
		}
		if taskKind == "translation-unit-retry" {
			context.Instruction += fmt.Sprintf(" This is machine retry attempt %d for only the selected restore_failed/validation_failed Unit; retain the original exact revision semantics and finding closure contract.", attempt)
		}
	}
	if len(retryPredecessor) > 0 && commentRetry == nil {
		context.Instruction += " Ordinary retry editing baseline: ONLY " + retryPredecessor[0].path + " is the frozen current previous-attempt raw response to edit; it overrides every original revision editor/template instruction above. Make the smallest locally complete successor edit for the current validation failure, retaining prior corrections and the original semantic task, revision finding closure and authorized region/slot bounds. formal/protected-candidates remains the original reviewed revision reference, not the current retry editing baseline; never revert to that older template. Preserve the supplied protected token semantics exactly and uniquely; do not rebuild token mapping. The predecessor and its import evidence are not language approval; normal restore/validation and independent QC remain required."
	}
	if freshSurface {
		context.Instruction += " Semantic task: translation-unit-surface-fresh-generation. Generate every complete selected Unit from current protected English/source formal/inputs and formal/glossary.yaml. formal/surface-authority seals the exact reopen and findings to close; it is audit evidence, never a target-language editing baseline or token mapping. No predecessor A is carried. Current automatic validation and fresh independent re-QC are mandatory."
	}
	if options.FreshSurfaceRetry {
		context.Instruction += " Explicit fresh_surface_retry: generate the complete ONE expected Unit anew from formal/inputs and the current formal/glossary.yaml. Do NOT edit or recover any previous target raw or candidate. formal/retry/fresh-evidence is immutable failure/provenance audit only, never an editing baseline or token mapping. Preserve the original exact Surface reopen/finding semantics. The next attempt must pass restore and active automatic validation, followed by independent re-QC; no predecessor A is carried."
	}
	if manifest.ProtectionMode == currentRevisionProtection && !revisionWS1 {
		if options.UnitID == "" {
			context.Instruction += " Ordinary current revision: edit the exact full protected candidate in formal/protected-candidates for this Unit."
		} else {
			context.Instruction += " Ordinary current revision retry: repair the exact failed protected response in formal/retry/predecessor-response.article; retain the accepted language edits. The original protected candidate is reference material."
		}
		context.Instruction += " The source-owned current revision transport JSON identifies any additional teaching-comment body and separately editable natural noun regions. Preserve every ordinary token and its slot membership; preserve every teaching-section boundary token exactly once and in order. If a teaching section exists for a body, edit that body only in its teaching section; keep its original ordinary response bytes. The teaching section is required output material, not extra prose. Keep executable code, technical identities, literals and all unrelated qualified language intact. Independent QC finding is the editing authorization; current validation and independent re-QC remain mandatory."
		for _, path := range []string{"internal/i18n/current_revision_transport.go", "internal/sitecontent/current_revision_roles.go", "internal/sitecontent/surface_transport_comments.go"} {
			data, err := readCompatibilityFile(root, path)
			if err != nil {
				return nil, GenerationBundleManifest{}, err
			}
			entries = append(entries, entry{"authority/" + path, path, data})
		}
	}
	if surfaceWS1 {
		context.Instruction += " Semantic task: translation-unit-revision, exact failed Surface Unit retry. The original imported Surface invocation remains sealed historical provenance; no Surface editor or new language finding is authorized."
	} else if revisionWS1 {
		context.Instruction += " Semantic task: translation-unit-revision, exact failed Unit retry. The original imported revision remains sealed historical provenance; no new language editor or finding is authorized."
	}
	if len(whitespaceInputs) > 0 {
		context.Instruction += " Protected structural-whitespace attempt codec: ONLY formal/whitespace-attempt/response.article is the output baseline for this Unit; it overrides all ordinary revision templates. All language, code, link/API/directive/literal and structural bytes are opaque. Preserve every WS1 boundary token exactly/uniquely and in order; delete only the exposed trailing ASCII whitespace. Do not write, relocate or regenerate prose, remap ordinary tokens, edit formal inputs, or treat this failed baseline/codec as language approval. Original raw/candidate/validation remain immutable. Normal restore, artifact hygiene, current validation and Independent re-QC remain required."
	}
	if candidateBytePolicy != "" {
		if originTaskKind == "translation-unit-initial" {
			context.Instruction += " Preserve all protected tokens exactly. Only proved source-owned paragraph boundary spaces are normalized after Restore. Avoid all editable trailing whitespace, including before tokens that start a new line."
		} else {
			context.Instruction += " Preserve all protected tokens exactly. The machine normalizes only proved source-owned paragraph boundary spaces after Restore. Continue to repair the language findings; do not add trailing whitespace."
		}
		if qcPageBoundary {
			context.Instruction += " This policy applies only to a Unit with its own import evidence in formal/page-boundary-predecessors. Keep its ordinary protected template and every token."
		}
		for _, path := range []string{"internal/i18n/page_boundary_candidate.go", "internal/sitecontent/page_boundary_candidate.go"} {
			data, err := readCompatibilityFile(root, path)
			if err != nil {
				return nil, GenerationBundleManifest{}, err
			}
			entries = append(entries, entry{"authority/" + path, path, data})
		}
	}
	if languageFirst != "" {
		context.Instruction = languageFirst
		for _, implementation := range []string{"internal/i18n/surface_retry_language_first.go", "internal/sitecontent/surface_retry_spacing.go"} {
			data, err := readCompatibilityFile(root, implementation)
			if err != nil {
				return nil, GenerationBundleManifest{}, err
			}
			entries = append(entries, entry{"authority/" + implementation, implementation, data})
		}
	}
	if commentRetry != nil {
		context.Instruction = "Edit ONLY the exact teaching-comment bodies exposed in " + surfaceCommentRetryTemplate(selected[0]) + ". This supplied template is the required output representation. Preserve every boundary and identifier token exactly and uniquely in its own slot. Other prose, code, directives, literals, delimiters and comments are opaque. Keep the original Surface finding scope. The previous protected raw is audit evidence. Restore copies the already normalized non-comment bytes. Current validation and independent re-QC remain mandatory."
		implementation := "internal/i18n/surface_comment_retry.go"
		data, err := readCompatibilityFile(root, implementation)
		if err != nil {
			return nil, GenerationBundleManifest{}, err
		}
		entries = append(entries, entry{"authority/" + implementation, implementation, data})
	}
	contextData, err := json.MarshalIndent(context, "", "  ")
	if err != nil {
		return nil, GenerationBundleManifest{}, err
	}
	contextData = append(contextData, '\n')
	entries = append(entries, entry{"generation-context.json", "", contextData})
	for _, repoPath := range append(append([]string(nil), translationUnitGenerationAuthorityPaths...), "locales/"+options.Locale+"/locale.json") {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(repoPath)))
		if err != nil {
			return nil, GenerationBundleManifest{}, fmt.Errorf("read generation authority %s: %w", repoPath, err)
		}
		entries = append(entries, entry{filepath.ToSlash(filepath.Join("authority", repoPath)), repoPath, data})
	}
	contextRefs := map[string]string{}
	for _, id := range unitIDs {
		unit, err := catalog.Unit(id)
		if err != nil {
			return nil, GenerationBundleManifest{}, err
		}
		context, err := translationGenerationContexts(root, options.Locale, unit.Adapter)
		if err != nil {
			return nil, GenerationBundleManifest{}, err
		}
		{
			for _, ref := range context {
				if sha, seen := contextRefs[ref.Path]; seen {
					if sha != ref.SHA256 {
						return nil, GenerationBundleManifest{}, fmt.Errorf("generation context reference conflict")
					}
					continue
				}
				data, err := readCompatibilityFile(root, ref.Path)
				if err != nil || sum(data) != ref.SHA256 {
					return nil, GenerationBundleManifest{}, fmt.Errorf("generation context hash mismatch: %s", ref.Path)
				}
				contextRefs[ref.Path] = ref.SHA256
				entries = append(entries, entry{"context/" + ref.Path, ref.Path, data})
			}
		}
	}
	entries, err = freezeApprovedConstructionDependencies(root, entries)
	if err != nil {
		return nil, GenerationBundleManifest{}, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].path < entries[j].path })
	files := make([]TransportBundleFile, 0, len(entries))
	zipEntries := make([]TransportBundleEntry, 0, len(entries))
	var identity strings.Builder
	for _, item := range entries {
		file := NewTransportBundleFile(item.path, item.repositoryPath, item.data)
		files = append(files, file)
		zipEntries = append(zipEntries, TransportBundleEntry{Path: item.path, Data: item.data})
		identity.WriteString(file.BundlePath + "\x00" + file.SHA256 + "\x00")
	}
	manifestOut := GenerationBundleManifest{
		SchemaVersion: GenerationBundleSchemaVersion, Kind: "go-tour-i18n/generation-bundle",
		TaskKind: taskKind, Locale: options.Locale, BatchID: options.BatchID, UnitKind: manifest.UnitKind,
		Attempt: attempt, InputIdentitySHA256: sum([]byte(identity.String())), Files: files, ExpectedOutputs: expected,
	}
	manifestOutData, err := json.MarshalIndent(manifestOut, "", "  ")
	if err != nil {
		return nil, GenerationBundleManifest{}, err
	}
	manifestOutData = append(manifestOutData, '\n')
	if len(zipEntries)+1 > TranslationUnitGenerationBundleMaxFiles {
		return nil, GenerationBundleManifest{}, fmt.Errorf("generation bundle file count %d exceeds %d", len(zipEntries)+1, TranslationUnitGenerationBundleMaxFiles)
	}
	remaining := TranslationUnitGenerationBundleMaxBytes - int64(len(manifestOutData))
	if remaining < 0 {
		return nil, GenerationBundleManifest{}, fmt.Errorf("generation bundle exceeds %d bytes", TranslationUnitGenerationBundleMaxBytes)
	}
	for _, item := range zipEntries {
		if int64(len(item.Data)) > remaining {
			return nil, GenerationBundleManifest{}, fmt.Errorf("generation bundle exceeds %d bytes", TranslationUnitGenerationBundleMaxBytes)
		}
		remaining -= int64(len(item.Data))
	}
	bundle, err := writeTranslationUnitGenerationBundle(manifestOutData, zipEntries)
	if err != nil {
		return nil, GenerationBundleManifest{}, err
	}
	// Fresh entry/exit proof for Surface capability, including newly selected
	// Review/registered-owner heads; a stored receipt is never a cached PASS.
	checkedSurface := map[string]bool{}
	for _, r := range manifest.Units {
		if freshSurface || revisionWS1 {
			break
		}
		if r.RevisionFeedbackSource == "surface_review" && !checkedSurface[r.RevisionAuthorizationID] {
			if _, _, err := readSurfaceTransport(root, catalog, options.Locale, r.RevisionAuthorizationID); err != nil {
				return nil, GenerationBundleManifest{}, err
			}
			checkedSurface[r.RevisionAuthorizationID] = true
		}
	}
	if freshSurface && batch == nil {
		fresh, err := freshSurfaceGenerationInputs(root, catalog, manifest)
		if err != nil || !reflect.DeepEqual(freshSurfaceInputs, fresh) {
			return nil, GenerationBundleManifest{}, fmt.Errorf("fresh Surface Generation authority changed: %v", err)
		}
		if options.UnitID == "" && !options.freshSurfaceReconstruction {
			if err := requireUnconsumedFreshSurfaceBatch(batchDir); err != nil {
				return nil, GenerationBundleManifest{}, err
			}
		}
	}
	checkMember := func() error {
		if err := checkApprovedIntervalInputs(root, entries); err != nil {
			return err
		}
		if options.ApprovedIntervalSelection != "" {
			b, err := readCompatibilityFile(root, options.ApprovedIntervalSelection)
			if err != nil || !bytes.Equal(b, selection.bytes) {
				return fmt.Errorf("approved interval selection changed during export")
			}
		}
		if recoveryEvaluation != nil {
			if err := recoveryEvaluation.check(root, catalog, manifest); err != nil {
				return err
			}
		}
		if checkWhitespace != nil {
			if err := checkWhitespace(); err != nil {
				return err
			}
		}
		if checkRetryPredecessor != nil {
			if err := checkRetryPredecessor(); err != nil {
				return err
			}
		}
		return nil
	}
	if batch != nil {
		batch.members = append(batch.members, preparedRetryHandoffMember{manifestOut, entries, checkMember})
	} else if err := checkMember(); err != nil {
		return nil, GenerationBundleManifest{}, err
	}
	return bundle, manifestOut, nil
}

// Freeze an imported ordinary response, never derive it from the reviewed
// revision template. The existing codec invocation reader already proves the
// exact batch/input/attempt, import receipt/archive and output hash bindings.
func ordinaryRetryPredecessorInputs(root string, m *RetranslationBatchManifest, r RetranslationBatchUnit, v *RetranslationValidation) ([]generationBundleInput, error) {
	dir := filepath.Join(root, "data/retranslation-runs", m.Locale, m.BatchID)
	// Preserve the existing manual/legacy initial-response retry contract.
	// Multi-attempt Generation requires an exact imported predecessor.
	if v.Attempt == 1 {
		_, err := os.Lstat(generationImportReceiptPath(dir, GenerationBundleManifest{Attempt: 1}))
		if os.IsNotExist(err) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
	}
	rawRepo := filepath.ToSlash(filepath.Join("data/retranslation-runs", m.Locale, m.BatchID, v.RawResponsePath))
	raw, err := readCompatibilityFile(root, rawRepo)
	if err != nil {
		return nil, fmt.Errorf("ordinary retry predecessor raw: %w", err)
	}
	_, receipt, _, err := whitespaceInvocation(root, m, r, v.Attempt, v.RawResponsePath, raw)
	if err != nil {
		return nil, fmt.Errorf("ordinary retry predecessor import: %w", err)
	}
	importData, err := readCompatibilityFile(root, receipt.Path)
	if err != nil || sum(importData) != receipt.SHA256 {
		return nil, fmt.Errorf("ordinary retry predecessor import changed")
	}
	return []generationBundleInput{
		{"formal/retry/predecessor-response" + filepath.Ext(r.InputPath), rawRepo, raw},
		{"formal/retry/predecessor-import.json", receipt.Path, importData},
	}, nil
}

func writeTranslationUnitGenerationBundle(manifest []byte, entries []TransportBundleEntry) ([]byte, error) {
	return writeDeterministicTransportBundle(manifest, entries, zip.Deflate)
}

func decodeGenerationBundle(data []byte) (GenerationBundleManifest, map[string][]byte, error) {
	files, err := ReadTransportBundle(data, TranslationUnitGenerationBundleMaxFiles, TranslationUnitGenerationBundleMaxBytes)
	if err != nil {
		return GenerationBundleManifest{}, nil, err
	}
	var manifest GenerationBundleManifest
	if err := decodeStrictBundleJSON(files["manifest.json"], &manifest); err != nil {
		return manifest, nil, fmt.Errorf("parse generation bundle manifest: %w", err)
	}
	if manifest.SchemaVersion != GenerationBundleSchemaVersion || manifest.Kind != "go-tour-i18n/generation-bundle" || manifest.Locale == "" || manifest.BatchID == "" || len(manifest.ExpectedOutputs) == 0 {
		return manifest, nil, errors.New("generation bundle has incompatible contract")
	}
	if err := ValidateTransportBundleInventory(files, manifest.Files, true); err != nil {
		return manifest, nil, err
	}
	seen := map[string]bool{}
	for _, output := range manifest.ExpectedOutputs {
		if err := validateTransportBundlePath(output.BundlePath); err != nil {
			return manifest, nil, err
		}
		if !strings.HasPrefix(output.BundlePath, "outputs/") || output.UnitID == "" || output.InstallPath == "" || seen[output.BundlePath] {
			return manifest, nil, errors.New("generation bundle has invalid expected output contract")
		}
		seen[output.BundlePath] = true
	}
	return manifest, files, nil
}

func PackGenerationResultBundle(root string, catalog *Catalog, generationBundleData []byte, provider, model, inputDir string) ([]byte, GenerationResultBundleManifest, error) {
	manifest, files, err := currentGenerationBundle(root, catalog, generationBundleData)
	if err != nil {
		return nil, GenerationResultBundleManifest{}, err
	}
	if err := requireFormalGenerationIdentity(provider, model, manifest.BatchID); err != nil {
		return nil, GenerationResultBundleManifest{}, err
	}
	var batch RetranslationBatchManifest
	if err := decodeStrictBundleJSON(files["formal/manifest.json"], &batch); err != nil {
		return nil, GenerationResultBundleManifest{}, err
	}
	if batch.TransportRecovery != nil {
		return nil, GenerationResultBundleManifest{}, fmt.Errorf("recovery only supports directory import with Generation execution evidence")
	}
	outputBytes, err := readExactGenerationOutputDirectory(inputDir, manifest.ExpectedOutputs)
	if err != nil {
		return nil, GenerationResultBundleManifest{}, err
	}
	outputs := make([]TransportBundleFile, 0, len(outputBytes))
	zipEntries := []TransportBundleEntry{{Path: "generation-manifest.json", Data: files["manifest.json"]}}
	glossary, err := LoadGlossary(root, manifest.Locale)
	if err != nil {
		return nil, GenerationResultBundleManifest{}, err
	}
	for _, expected := range manifest.ExpectedOutputs {
		name := filepath.Base(expected.BundlePath)
		data := outputBytes[name]
		if err := validateGenerationOutputBytes(data); err != nil {
			return nil, GenerationResultBundleManifest{}, fmt.Errorf("%s: %w", name, err)
		}
		protected, surface, err := preimportSurfaceGenerationOutput(catalog, glossary, manifest, files, expected.UnitID)
		if err != nil {
			return nil, GenerationResultBundleManifest{}, fmt.Errorf("%s: %w", name, err)
		}
		if surface {
			err = validatePreparedGenerationOutput(root, catalog, manifest.Locale, expected.UnitID, data, protected, batch.ArtifactEOF, "")
		} else {
			err = validateTranslationUnitGenerationOutput(root, catalog, glossary, manifest.Locale, manifest.BatchID, expected.UnitID, data, files)
		}
		if err != nil {
			return nil, GenerationResultBundleManifest{}, fmt.Errorf("%s: %w", name, err)
		}
		file := NewTransportBundleFile(expected.BundlePath, "", data)
		outputs = append(outputs, file)
		zipEntries = append(zipEntries, TransportBundleEntry{Path: expected.BundlePath, Data: data})
	}
	sort.Slice(outputs, func(i, j int) bool { return outputs[i].BundlePath < outputs[j].BundlePath })
	resultManifest := GenerationResultBundleManifest{
		SchemaVersion: GenerationResultBundleSchemaVersion, Kind: "go-tour-i18n/generation-result-bundle",
		TaskKind: manifest.TaskKind, Locale: manifest.Locale, BatchID: manifest.BatchID, Attempt: manifest.Attempt,
		GenerationBundleSHA256: sum(generationBundleData), InputIdentitySHA256: manifest.InputIdentitySHA256,
		Provider: provider, Model: model,
		GenerationManifest: NewTransportBundleFile("generation-manifest.json", "", files["manifest.json"]), Outputs: outputs,
	}
	manifestData, err := json.MarshalIndent(resultManifest, "", "  ")
	if err != nil {
		return nil, GenerationResultBundleManifest{}, err
	}
	manifestData = append(manifestData, '\n')
	bundle, err := WriteDeterministicTransportBundle(manifestData, zipEntries)
	if err != nil {
		return nil, GenerationResultBundleManifest{}, err
	}
	if err := checkPreimportSurfaceGenerationContext(root, catalog, manifest, files); err != nil {
		return nil, GenerationResultBundleManifest{}, err
	}
	return bundle, resultManifest, nil
}

func ImportGenerationResultBundle(root string, catalog *Catalog, generationBundleData, resultBundleData []byte) (*GenerationImportResult, error) {
	manifest, generationFiles, err := currentGenerationBundle(root, catalog, generationBundleData)
	if err != nil {
		return nil, &GenerationImportError{Mutation: "none", Err: err}
	}
	resultFiles, err := ReadTransportBundle(resultBundleData, 256, 64<<20)
	if err != nil {
		return nil, &GenerationImportError{Mutation: "none", Err: err}
	}
	var resultManifest GenerationResultBundleManifest
	if err := decodeStrictBundleJSON(resultFiles["manifest.json"], &resultManifest); err != nil {
		return nil, &GenerationImportError{Mutation: "none", Err: fmt.Errorf("parse generation result manifest: %w", err)}
	}
	outputs, err := validateGenerationResult(root, catalog, generationBundleData, manifest, generationFiles, resultFiles, resultManifest)
	if err != nil {
		return nil, &GenerationImportError{Mutation: "none", Err: err}
	}
	return installGenerationOutputs(root, manifest, generationBundleData, generationFiles["manifest.json"], resultManifest.Provider, resultManifest.Model, outputs)
}

// ImportGenerationOutputDirectory validates and installs local generation
// outputs without creating an intermediate Result Bundle ZIP.
func ImportGenerationOutputDirectory(root string, catalog *Catalog, generationBundleData []byte, provider, model, inputDir string) (*GenerationImportResult, error) {
	manifest, generationFiles, err := currentGenerationBundle(root, catalog, generationBundleData)
	if err != nil {
		return nil, &GenerationImportError{Mutation: "none", Err: err}
	}
	if err := requireFormalGenerationIdentity(provider, model, manifest.BatchID); err != nil {
		return nil, &GenerationImportError{Mutation: "none", Err: err}
	}
	outputBytes, err := readExactGenerationOutputDirectory(inputDir, manifest.ExpectedOutputs)
	if err != nil {
		return nil, &GenerationImportError{Mutation: "none", Err: err}
	}
	outputs := make(map[string][]byte, len(outputBytes))
	for _, expected := range manifest.ExpectedOutputs {
		outputs[expected.BundlePath] = outputBytes[filepath.Base(expected.BundlePath)]
	}
	if err := validateGenerationOutputSet(root, catalog, manifest, outputs, generationFiles); err != nil {
		return nil, &GenerationImportError{Mutation: "none", Err: err}
	}
	return installGenerationOutputs(root, manifest, generationBundleData, generationFiles["manifest.json"], provider, model, outputs)
}

func currentGenerationBundle(root string, catalog *Catalog, generationBundleData []byte) (GenerationBundleManifest, map[string][]byte, error) {
	manifest, files, err := readGenerationBundle(generationBundleData)
	if err != nil {
		return manifest, nil, err
	}
	_, whitespace := files[attemptWhitespaceMember]
	var context generationContext
	if err := decodeStrictBundleJSON(files["generation-context.json"], &context); err != nil {
		return manifest, nil, err
	}
	if context.FreshSurfaceRetry && (manifest.TaskKind != "translation-unit-retry" || len(manifest.ExpectedOutputs) != 1 || whitespace) {
		return manifest, nil, fmt.Errorf("fresh Surface retry requires exact single retry invocation")
	}
	if whitespace && (manifest.TaskKind != "translation-unit-retry" || len(manifest.ExpectedOutputs) != 1) {
		return manifest, nil, fmt.Errorf("whitespace codec requires exact retry invocation")
	}
	fresh := manifest.TaskKind == surfaceFreshGenerationTask
	reconstruct := false
	if fresh {
		m, err := readRetranslationProcessManifest(filepath.Join(root, "data/retranslation-runs", manifest.Locale, manifest.BatchID), manifest.Locale, manifest.BatchID)
		if err != nil {
			return manifest, nil, err
		}
		installed, _, err := importedFreshSurfaceBundle(root, m)
		if err != nil {
			return manifest, nil, err
		}
		if installed != nil {
			if !bytes.Equal(installed, generationBundleData) {
				return manifest, nil, fmt.Errorf("fresh Surface imported invocation changed")
			}
			reconstruct = true
		}
	}
	commentRetry := manifest.TaskKind == "translation-unit-retry" && len(manifest.ExpectedOutputs) == 1 &&
		surfaceCommentRetryProjectionPresent(files, filepath.Base(manifest.ExpectedOutputs[0].BundlePath))
	current, _, err := ExportTranslationUnitGenerationBundle(root, catalog, GenerationBundleOptions{Locale: manifest.Locale, BatchID: manifest.BatchID, UnitID: retryUnitID(manifest), approvedIntervalSelection: files[approvedIntervalSelectionMember], ProtectedWhitespaceRepair: whitespace, FreshSurfaceGeneration: fresh, freshSurfaceReconstruction: reconstruct, FreshSurfaceRetry: context.FreshSurfaceRetry, candidateBytePolicy: &context.CandidateBytePolicy, frozenCommentRetry: &commentRetry, frozenLanguageFirst: isSurfaceLanguageFirst(context)})
	if err != nil {
		return manifest, nil, fmt.Errorf("generation bundle is stale: %w", err)
	}
	if manifest.TaskKind == "translation-unit-retry" {
		current, err = canonicalRetryBundleWithOriginalResult(root, catalog, manifest, files, current)
		if err != nil {
			return manifest, nil, fmt.Errorf("generation bundle is stale: %w", err)
		}
	}
	if !bytes.Equal(current, generationBundleData) {
		return manifest, nil, errors.New("generation bundle is stale or non-canonical")
	}
	return manifest, files, nil
}

func validateGenerationResult(root string, catalog *Catalog, generationBundleData []byte, manifest GenerationBundleManifest, generationFiles, resultFiles map[string][]byte, resultManifest GenerationResultBundleManifest) (map[string][]byte, error) {
	if resultManifest.SchemaVersion != GenerationResultBundleSchemaVersion || resultManifest.Kind != "go-tour-i18n/generation-result-bundle" ||
		resultManifest.TaskKind != manifest.TaskKind || resultManifest.Locale != manifest.Locale || resultManifest.BatchID != manifest.BatchID || resultManifest.Attempt != manifest.Attempt ||
		resultManifest.GenerationBundleSHA256 != sum(generationBundleData) || resultManifest.InputIdentitySHA256 != manifest.InputIdentitySHA256 {
		return nil, errors.New("generation result bundle identity does not match generation bundle")
	}
	if err := requireFormalGenerationIdentity(resultManifest.Provider, resultManifest.Model, manifest.BatchID); err != nil {
		return nil, err
	}
	if resultManifest.GenerationManifest.BundlePath != "generation-manifest.json" || resultManifest.GenerationManifest.SHA256 != sum(generationFiles["manifest.json"]) || resultManifest.GenerationManifest.Size != int64(len(generationFiles["manifest.json"])) {
		return nil, errors.New("generation result bundle embedded manifest identity mismatch")
	}
	inventory := append([]TransportBundleFile{resultManifest.GenerationManifest}, resultManifest.Outputs...)
	if err := ValidateTransportBundleInventory(resultFiles, inventory, true); err != nil {
		return nil, err
	}
	if !bytes.Equal(resultFiles["generation-manifest.json"], generationFiles["manifest.json"]) {
		return nil, errors.New("generation result bundle embeds a different generation manifest")
	}
	outputByPath := make(map[string][]byte, len(resultManifest.Outputs))
	for _, output := range resultManifest.Outputs {
		outputByPath[output.BundlePath] = resultFiles[output.BundlePath]
	}
	if err := validateGenerationOutputSet(root, catalog, manifest, outputByPath, generationFiles); err != nil {
		return nil, err
	}
	return outputByPath, nil
}

func validateGenerationOutputSet(root string, catalog *Catalog, manifest GenerationBundleManifest, outputs map[string][]byte, inputs ...map[string][]byte) error {
	if len(outputs) != len(manifest.ExpectedOutputs) {
		return errors.New("generation result bundle output set mismatch")
	}
	for _, expected := range manifest.ExpectedOutputs {
		data, ok := outputs[expected.BundlePath]
		if !ok {
			return fmt.Errorf("generation result is missing %s", expected.BundlePath)
		}
		if err := validateGenerationOutputBytes(data); err != nil {
			return fmt.Errorf("%s: %w", expected.BundlePath, err)
		}
		if len(inputs) > 0 {
			commentRetry, err := isSurfaceCommentRetryOutput(manifest, inputs[0], expected)
			if err != nil {
				return err
			}
			_, whitespace := inputs[0][attemptWhitespaceMember]
			if whitespace || commentRetry || qc033InlineWhitespaceBatch(manifest.Locale, manifest.BatchID) {
				g, err := LoadGlossary(root, manifest.Locale)
				if err != nil {
					return err
				}
				if err := validateTranslationUnitGenerationOutput(root, catalog, g, manifest.Locale, manifest.BatchID, expected.UnitID, data, inputs[0]); err != nil {
					return err
				}
			}
		}
		// Semantic failures belong to process/retry, where every independent
		// Unit is retained and receives its own validation evidence.
		if err := validateGenerationInstallPath(expected.InstallPath); err != nil {
			return err
		}
	}
	return nil
}

func readExactGenerationOutputDirectory(inputDir string, expected []GenerationBundleExpectedOutput) (map[string][]byte, error) {
	inputDir, err := LocalTransportPath(inputDir)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(inputDir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("generation input must be a real directory")
	}
	entries, err := os.ReadDir(inputDir)
	if err != nil {
		return nil, err
	}
	want := make(map[string]bool, len(expected))
	for _, item := range expected {
		name := filepath.Base(item.BundlePath)
		if name == "." || name == string(filepath.Separator) || want[name] {
			return nil, errors.New("generation bundle has invalid expected output names")
		}
		want[name] = true
	}
	if len(entries) != len(want) {
		return nil, fmt.Errorf("generation output file set mismatch: got %d entries, want %d", len(entries), len(want))
	}
	outputs := make(map[string][]byte, len(want))
	for _, entry := range entries {
		name := entry.Name()
		if !want[name] || entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("unexpected or non-regular generation output entry %q", name)
		}
		path := filepath.Join(inputDir, name)
		before, err := os.Lstat(path)
		if err != nil || !before.Mode().IsRegular() || before.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("generation output %q is not a regular non-symlink file", name)
		}
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		opened, statErr := file.Stat()
		if statErr != nil || !opened.Mode().IsRegular() || !os.SameFile(before, opened) {
			file.Close()
			return nil, fmt.Errorf("generation output %q changed while opening", name)
		}
		data, readErr := io.ReadAll(file)
		after, afterErr := file.Stat()
		closeErr := file.Close()
		if readErr != nil {
			return nil, readErr
		}
		if afterErr != nil || closeErr != nil || !os.SameFile(opened, after) || after.Size() != int64(len(data)) {
			return nil, fmt.Errorf("generation output %q changed while reading", name)
		}
		outputs[name] = data
	}
	return outputs, nil
}

func validateGenerationInstallPath(path string) error {
	if validateTransportBundlePath(path) != nil {
		return fmt.Errorf("unsafe install path %q", path)
	}
	return nil
}

func installGenerationOutputs(root string, manifest GenerationBundleManifest, generationBundleData, generationManifestData []byte, provider, model string, outputs map[string][]byte, executions ...*recoveryExecutionInstall) (*GenerationImportResult, error) {
	_, frozen, err := readGenerationBundle(generationBundleData)
	if err != nil {
		return nil, err
	}
	batch, err := decodeRetranslationManifest(frozen["formal/manifest.json"])
	if err != nil {
		return nil, err
	}
	if (manifest.TaskKind == TransportRecoveryTaskKind && batch.TransportRecovery == nil) || (batch.TransportRecovery != nil && manifest.TaskKind != TransportRecoveryTaskKind && manifest.TaskKind != "translation-unit-retry") {
		return nil, fmt.Errorf("recovery task/authority mismatch")
	}
	var execution *recoveryExecutionInstall
	if len(executions) == 1 {
		execution = executions[0]
	}
	if execution != nil && execution.Check == nil {
		return nil, fmt.Errorf("recovery import requires publication CAS guard")
	}
	if (batch.TransportRecovery != nil) != (execution != nil) || len(executions) > 1 {
		return nil, fmt.Errorf("recovery import requires exact new Generation execution provenance")
	}
	unlock, err := lockRetranslationBatchNamespace(root)
	if err != nil {
		return nil, err
	}
	defer unlock()
	if err := requireActiveRetranslationBranch(root, manifest.Locale, manifest.BatchID); err != nil {
		return nil, err
	}
	batchDir := filepath.Join(root, "data", "retranslation-runs", manifest.Locale, manifest.BatchID)
	if err := ensureNoGenerationImportPending(batchDir); err != nil {
		return nil, err
	}
	batchInfo, err := os.Lstat(batchDir)
	if err != nil || !batchInfo.IsDir() || batchInfo.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("generation batch install root must be a real directory")
	}
	if manifest.TaskKind != "translation-unit-retry" {
		for _, name := range []string{"raw-responses", "candidates", "validation", "result.json"} {
			path := filepath.Join(batchDir, name)
			if _, err := os.Lstat(path); err == nil {
				return nil, fmt.Errorf("formal generation batch state %q already exists; refusing import", name)
			} else if !os.IsNotExist(err) {
				return nil, err
			}
		}
	}
	for _, expected := range manifest.ExpectedOutputs {
		if err := validateGenerationInstallPath(expected.InstallPath); err != nil {
			return nil, err
		}
		if err := checkGenerationInstallParents(batchDir, expected.InstallPath); err != nil {
			return nil, err
		}
		destination := filepath.Join(batchDir, filepath.FromSlash(expected.InstallPath))
		if _, err := os.Lstat(destination); err == nil {
			return nil, fmt.Errorf("formal generation output already exists: %s", expected.InstallPath)
		} else if !os.IsNotExist(err) {
			return nil, err
		}
	}
	receipt := GenerationResultBundleManifest{
		SchemaVersion: GenerationResultBundleSchemaVersion, Kind: "go-tour-i18n/generation-result-bundle", TaskKind: manifest.TaskKind,
		Locale: manifest.Locale, BatchID: manifest.BatchID, Attempt: manifest.Attempt,
		GenerationBundleSHA256: sum(generationBundleData), InputIdentitySHA256: manifest.InputIdentitySHA256,
		Provider: provider, Model: model,
		GenerationManifest: NewTransportBundleFile("generation-manifest.json", "", generationManifestData),
	}
	if execution != nil {
		receipt.RecoveryExecution = &execution.Receipt
		for path := range execution.Members {
			if err := recoveryRequireAbsent(root, path); err != nil {
				return nil, err
			}
		}
	}
	for _, expected := range manifest.ExpectedOutputs {
		receipt.Outputs = append(receipt.Outputs, NewTransportBundleFile(expected.BundlePath, "", outputs[expected.BundlePath]))
	}
	sort.Slice(receipt.Outputs, func(i, j int) bool { return receipt.Outputs[i].BundlePath < receipt.Outputs[j].BundlePath })
	receiptData, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		return nil, err
	}
	receiptData = append(receiptData, '\n')
	receiptPath := generationImportReceiptPath(batchDir, manifest)
	if _, err := os.Lstat(receiptPath); err == nil {
		return nil, fmt.Errorf("generation import provenance already exists: %s; inspect batch state before retrying", filepath.Base(receiptPath))
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if err := writeCompatibilityImmutable(root, importedGenerationArchive(manifest.Locale, sum(generationBundleData)), generationBundleData); err != nil {
		return nil, err
	}
	var installed []string
	var installedRawInfo os.FileInfo
	if err := ensureGenerationImportDirectory(batchDir); err != nil {
		return nil, err
	}
	pendingPath := filepath.Join(batchDir, "generation-imports", "import.pending")
	if err := writeNewGenerationFile(pendingPath, receiptData); err != nil {
		return nil, fmt.Errorf("another generation import may be in progress; inspect batch state: %w", err)
	}
	keepPending := false
	defer func() {
		if !keepPending {
			_ = os.Remove(pendingPath)
		}
	}()
	if execution != nil {
		// This evidence and the outputs share the existing pending marker. Until
		// the final receipt commits, no process/retry consumer may observe a
		// successful import; an interrupted install is retained for diagnosis.
		keepPending = true
		var paths []string
		for path := range execution.Members {
			paths = append(paths, path)
		}
		sort.Strings(paths)
		for _, path := range paths {
			if err := publishRecoverySealedFile(root, path, execution.Members[path], false); err != nil {
				return nil, err
			}
		}
		if err := execution.Check(); err != nil {
			return nil, fmt.Errorf("mutation=unknown: recovery import CAS failed; pending=%s: %w", pendingPath, err)
		}
	}
	rollback := func() error {
		if manifest.TaskKind != "translation-unit-retry" {
			finalDir := filepath.Join(batchDir, "raw-responses")
			info, err := os.Lstat(finalDir)
			if os.IsNotExist(err) {
				return nil
			}
			if err != nil || installedRawInfo == nil || !os.SameFile(installedRawInfo, info) || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				return errors.New("formal raw-responses changed after install; refusing unsafe rollback")
			}
			entries, err := os.ReadDir(finalDir)
			if err != nil || len(entries) != len(manifest.ExpectedOutputs) {
				return errors.New("formal raw-responses inventory changed after install; refusing unsafe rollback")
			}
			for _, expected := range manifest.ExpectedOutputs {
				name := filepath.Base(expected.InstallPath)
				fileInfo, err := os.Lstat(filepath.Join(finalDir, name))
				if err != nil || !fileInfo.Mode().IsRegular() || fileInfo.Mode()&os.ModeSymlink != 0 {
					return errors.New("formal raw-response file changed after install; refusing unsafe rollback")
				}
				data, err := os.ReadFile(filepath.Join(finalDir, name))
				if err != nil || !bytes.Equal(data, outputs[expected.BundlePath]) {
					return errors.New("formal raw-response bytes changed after install; refusing unsafe rollback")
				}
			}
			return os.RemoveAll(finalDir)
		}
		for _, path := range installed {
			fullPath := filepath.Join(batchDir, filepath.FromSlash(path))
			info, err := os.Lstat(fullPath)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("retry output %s changed after install; refusing unsafe rollback", path)
			}
			data, err := os.ReadFile(fullPath)
			if err != nil || !bytes.Equal(data, outputs[manifest.ExpectedOutputs[0].BundlePath]) {
				return fmt.Errorf("retry output %s bytes changed after install; refusing unsafe rollback", path)
			}
			if err := os.Remove(fullPath); err != nil {
				return err
			}
		}
		return nil
	}
	if manifest.TaskKind == "translation-unit-retry" {
		expected := manifest.ExpectedOutputs[0]
		destination := filepath.Join(batchDir, filepath.FromSlash(expected.InstallPath))
		if err := createGenerationInstallParents(batchDir, expected.InstallPath); err != nil {
			return nil, err
		}
		if err := writeNewGenerationFile(destination, outputs[expected.BundlePath]); err != nil {
			return nil, err
		}
		installed = append(installed, expected.InstallPath)
	} else {
		finalDir := filepath.Join(batchDir, "raw-responses")
		staging, err := os.MkdirTemp(batchDir, ".raw-responses.import-*")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(staging)
		for _, expected := range manifest.ExpectedOutputs {
			name := filepath.Base(expected.InstallPath)
			if err := writeNewGenerationFile(filepath.Join(staging, name), outputs[expected.BundlePath]); err != nil {
				return nil, err
			}
			installed = append(installed, expected.InstallPath)
		}
		installed = installed[:0]
		if _, err := os.Lstat(finalDir); err == nil {
			return nil, fmt.Errorf("formal raw-responses already exists for batch %s", manifest.BatchID)
		} else if !os.IsNotExist(err) {
			return nil, err
		}
		if err := renameGenerationDirNoReplace(staging, finalDir); err != nil {
			if os.IsExist(err) {
				return nil, fmt.Errorf("formal raw-responses already exists for batch %s", manifest.BatchID)
			}
			return nil, err
		}
		installedRawInfo, err = os.Lstat(finalDir)
		if err != nil {
			keepPending = true
			return nil, fmt.Errorf("raw-responses installed but its state could not be confirmed; inspect before retrying: %w", err)
		}
		for _, expected := range manifest.ExpectedOutputs {
			installed = append(installed, expected.InstallPath)
		}
	}
	if execution != nil {
		if err := execution.Check(); err != nil {
			return nil, fmt.Errorf("mutation=unknown: recovery import CAS failed; pending=%s: %w", pendingPath, err)
		}
	}
	if err := writeNewGenerationFile(receiptPath, receiptData); err != nil {
		if rollbackErr := rollback(); rollbackErr != nil {
			keepPending = true
			return nil, fmt.Errorf("install provenance failed (%v); formal output rollback is incomplete; inspect pending import state: %w", err, rollbackErr)
		}
		return nil, fmt.Errorf("install generation provenance: %w", err)
	}
	if err := os.Remove(pendingPath); err != nil {
		keepPending = true
		return nil, fmt.Errorf("generation outputs and provenance were installed but pending marker remains; inspect actual batch state before retrying: %w", err)
	}
	keepPending = true // already removed; suppress deferred cleanup.
	installedPaths := make([]string, 0, len(installed))
	for _, path := range installed {
		installedPaths = append(installedPaths, filepath.ToSlash(filepath.Join("data", "retranslation-runs", manifest.Locale, manifest.BatchID, path)))
	}
	sort.Strings(installedPaths)
	imported := &GenerationImportResult{
		Locale: manifest.Locale, BatchID: manifest.BatchID, TaskKind: manifest.TaskKind, Attempt: manifest.Attempt,
		Provider: provider, Model: model, InstalledPaths: installedPaths, InputIdentitySHA256: manifest.InputIdentitySHA256, GenerationBundleSHA256: sum(generationBundleData),
	}
	if execution != nil {
		imported.RecoveryIdentity = batch.TransportRecovery.Identity
		imported.GenerationExecutionIdentity = execution.Receipt.Identity
	}
	return imported, nil
}

func ensureNoGenerationImportPending(batchDir string) error {
	pending, err := LocalTransportPath(filepath.Join(batchDir, "generation-imports", "import.pending"))
	if err != nil {
		return err
	}
	if _, err := os.Lstat(pending); err == nil {
		return errors.New("generation import has pending or unknown mutation state; inspect raw responses, retries, and provenance before continuing")
	} else if !os.IsNotExist(err) {
		return err
	}
	// An interrupted retry/revalidation can leave the only original
	// evidence in its staging directory. Do not guess which writes landed.
	entries, err := os.ReadDir(batchDir)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), retranslationUpdateStagingPrefix) {
			return fmt.Errorf("batch update has pending or unknown mutation state; preserve and inspect %s", filepath.Join(batchDir, entry.Name()))
		}
	}
	return nil
}

func ensureGenerationImportDirectory(batchDir string) error {
	directory := filepath.Join(batchDir, "generation-imports")
	if err := os.Mkdir(directory, 0755); err != nil && !os.IsExist(err) {
		return err
	}
	info, err := os.Lstat(directory)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("generation import provenance path must be a real directory")
	}
	return nil
}

func generationImportReceiptPath(batchDir string, manifest GenerationBundleManifest) string {
	if manifest.TaskKind == "translation-unit-retry" {
		expected := manifest.ExpectedOutputs[0]
		name := filepath.Base(filepath.FromSlash(expected.BundlePath))
		flatID := strings.TrimSuffix(name, filepath.Ext(name))
		return filepath.Join(batchDir, "generation-imports", fmt.Sprintf("%s-attempt-%03d-manifest.json", flatID, manifest.Attempt))
	}
	return filepath.Join(batchDir, "generation-imports", "initial-manifest.json")
}

func checkGenerationInstallParents(batchDir, relative string) error {
	parts := strings.Split(filepath.ToSlash(filepath.Dir(filepath.FromSlash(relative))), "/")
	current := batchDir
	for _, part := range parts {
		if part == "." || part == "" {
			continue
		}
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("unsafe install parent %q", current)
		}
	}
	return nil
}

func createGenerationInstallParents(batchDir, relative string) error {
	parts := strings.Split(filepath.ToSlash(filepath.Dir(filepath.FromSlash(relative))), "/")
	current := batchDir
	for _, part := range parts {
		if part == "." || part == "" {
			continue
		}
		current = filepath.Join(current, part)
		if err := os.Mkdir(current, 0755); err != nil && !os.IsExist(err) {
			return err
		}
		info, err := os.Lstat(current)
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("unsafe install parent %q", current)
		}
	}
	return nil
}

func writeNewGenerationFile(destination string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(destination), ".generation-import-*")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if _, err = temporary.Write(data); err == nil {
		err = temporary.Chmod(0644)
	}
	if closeErr := temporary.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := os.Link(temporaryPath, destination); err != nil {
		if os.IsExist(err) {
			return fmt.Errorf("formal generation output already exists: %s", destination)
		}
		return err
	}
	return nil
}

func retryUnitID(manifest GenerationBundleManifest) string {
	if manifest.TaskKind == "translation-unit-retry" && len(manifest.ExpectedOutputs) == 1 {
		return manifest.ExpectedOutputs[0].UnitID
	}
	return ""
}

func requireFormalGenerationIdentity(provider, model, batchID string) error {
	if provider != string(RetranslationGeneratorChatGPT) && provider != string(RetranslationGeneratorCodex) {
		return fmt.Errorf("provider must be chatgpt or codex")
	}
	modelAccepted := IsFormalSolGenerationModel(provider, model) || provider == string(RetranslationGeneratorCodex) && model == PreviousCodexGenerationModel
	if !modelAccepted {
		return fmt.Errorf("model %s is not an accepted formal model for provider %s", model, provider)
	}
	if strings.HasPrefix(batchID, "chatgpt-") && provider != "chatgpt" || strings.HasPrefix(batchID, "codex-") && provider != "codex" {
		return fmt.Errorf("provider %s does not match batch provenance %s", provider, batchID)
	}
	return nil
}

func validateGenerationOutputBytes(data []byte) error {
	if !utf8.Valid(data) || bytes.HasPrefix(data, []byte{0xef, 0xbb, 0xbf}) {
		return errors.New("output must be UTF-8 without BOM")
	}
	if bytes.ContainsRune(data, '\x00') {
		return errors.New("output must not contain NUL")
	}
	if err := validateRetranslationArtifactEOF(data); err != nil {
		return err
	}
	return nil
}

func validateTranslationUnitGenerationOutput(root string, catalog *Catalog, glossary *Glossary, locale, batchID, unitID string, data []byte, inputs ...map[string][]byte) error {
	unit, err := catalog.Unit(unitID)
	if err != nil {
		return err
	}
	batchDir := filepath.Join(root, "data", "retranslation-runs", locale, batchID)
	batchManifest, err := readRetranslationProcessManifest(batchDir, locale, batchID)
	if err != nil {
		return err
	}
	var record *RetranslationBatchUnit
	for i := range batchManifest.Units {
		if batchManifest.Units[i].UnitID == unit.ID {
			record = &batchManifest.Units[i]
		}
	}
	if record == nil {
		return fmt.Errorf("output Unit absent from batch")
	}
	policy := ""
	if len(inputs) > 0 {
		var gm GenerationBundleManifest
		if err := decodeStrictBundleJSON(inputs[0]["manifest.json"], &gm); err != nil {
			return err
		}
		if initialPageBoundaryUnit(*record, unit.Adapter) {
			policy, err = initialPageBoundaryPolicy(batchManifest, *record, gm, inputs[0])
		} else {
			policy, err = qcPageBoundaryPolicy(root, batchManifest, *record, gm, inputs[0])
		}
		if err != nil {
			return err
		}
		if gm.TaskKind == "translation-unit-retry" && len(gm.ExpectedOutputs) == 1 {
			commentRetry, err := isSurfaceCommentRetryOutput(gm, inputs[0], gm.ExpectedOutputs[0])
			if err != nil {
				return err
			}
			if commentRetry {
				p, err := surfaceCommentRetryFromFiles(root, catalog, glossary, batchManifest, *record, gm.Attempt, inputs[0])
				if err != nil {
					return err
				}
				if p == nil {
					return fmt.Errorf("comment retry requires exact projected decoder")
				}
				candidate, err := p.Restore(string(data))
				if err != nil {
					return err
				}
				candidate = canonicalizeRetranslationArtifactEOF(candidate)
				if err := validateRetranslationCandidateArtifact(candidate); err != nil {
					return err
				}
				return ValidateTranslationUnitCandidate(root, catalog, unitID, locale, candidate)
			}
		}
		if _, present := inputs[0][attemptWhitespaceMember]; present {
			if gm.TaskKind != "translation-unit-retry" || len(gm.ExpectedOutputs) != 1 || gm.ExpectedOutputs[0].UnitID != unitID {
				return fmt.Errorf("whitespace output wrong retry scope")
			}
			p, err := whitespaceAttemptFromFiles(root, catalog, batchManifest, *record, gm.Attempt, inputs[0])
			if err != nil {
				return err
			}
			restored, err := p.Restore(string(data))
			if err != nil {
				return err
			}
			if err := validateRetranslationCandidateArtifact(restored); err != nil {
				return err
			}
			return ValidateTranslationUnitCandidate(root, catalog, unitID, locale, restored)
		}
	}
	protected, err := prepareInvocationRetranslationOutput(root, catalog, glossary, locale, batchManifest.Units, *record, batchID)
	if err != nil {
		return err
	}
	if qc033InlineWhitespaceBatch(locale, batchID) {
		if len(inputs) == 0 || !bytes.Equal(inputs[0][qc033InlineTemplatePath(*record)], []byte(protected.Text)) {
			return fmt.Errorf("QC033 inline whitespace output is missing its bound template")
		}
	}
	return validatePreparedGenerationOutput(root, catalog, locale, unitID, data, protected, batchManifest.ArtifactEOF, policy)
}

func validatePreparedGenerationOutput(root string, catalog *Catalog, locale, unitID string, data []byte, protected protectedTranslation, artifactEOF, policy string) error {
	restored, failures := protected.restore(string(data))
	if len(failures) != 0 {
		return fmt.Errorf("protected output validation failed: %s", strings.Join(failures, "; "))
	}
	candidate, err := materializePageBoundaryCandidate(protected.Adapter, policy, data, []byte(restored))
	if err != nil {
		return err
	}
	if artifactEOF == retranslationArtifactEOFSingleLF {
		candidate = canonicalizeRetranslationArtifactEOF(candidate)
	}
	if policy != "" {
		if err := validateRetranslationCandidateArtifact(candidate); err != nil {
			return err
		}
	}
	if err := ValidateTranslationUnitCandidate(root, catalog, unitID, locale, candidate); err != nil {
		return fmt.Errorf("staged output machine validation failed: %w", err)
	}
	return nil
}

func decodeStrictBundleJSON(data []byte, target any) error {
	return contentidentity.StrictJSON(data, target)
}

func pathWithinRoot(root, candidate string) bool {
	relative, err := filepath.Rel(root, candidate)
	return err == nil && relative != "." && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) && !filepath.IsAbs(relative)
}
