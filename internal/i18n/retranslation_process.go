package i18n

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

const (
	retranslationProcessSchemaVersion = 2
	retranslationArtifactEOFSingleLF  = "single_lf"
)

// canonicalizeRetranslationArtifactEOF gives text artifacts exactly one final
// LF without changing any non-EOF bytes.
func canonicalizeRetranslationArtifactEOF(data []byte) []byte {
	trimmed := bytes.TrimRight(data, "\n")
	out := make([]byte, len(trimmed)+1)
	copy(out, trimmed)
	out[len(out)-1] = '\n'
	return out
}

func validateRetranslationArtifactEOF(data []byte) error {
	if !bytes.Equal(data, canonicalizeRetranslationArtifactEOF(data)) {
		return fmt.Errorf("must end with exactly one LF and no blank line at EOF")
	}
	return nil
}

func supportedRetranslationArtifactEOFPolicy(policy string) bool {
	return policy == "" || policy == retranslationArtifactEOFSingleLF
}

type RetranslationProcessOptions struct {
	Locale  string
	BatchID string
}

type RetranslationUnitResult struct {
	UnitID         string   `json:"unit_id"`
	UnitKind       UnitKind `json:"unit_kind"`
	Status         string   `json:"status"`
	CandidatePath  string   `json:"candidate_path,omitempty"`
	ValidationPath string   `json:"validation_path"`
	Error          string   `json:"error,omitempty"`
}

type RetranslationProcessResult struct {
	SchemaVersion    int                       `json:"schema_version"`
	BatchID          string                    `json:"batch_id"`
	Locale           string                    `json:"locale"`
	UnitCount        int                       `json:"unit_count"`
	RestorePassed    int                       `json:"restore_passed"`
	RestoreFailed    int                       `json:"restore_failed"`
	ValidationPassed int                       `json:"validation_passed"`
	ValidationFailed int                       `json:"validation_failed"`
	Units            []RetranslationUnitResult `json:"units"`
	NoPendingBatches bool                      `json:"no_pending_batches,omitempty"`
	RetryAttempt     int                       `json:"-"`
}

type RetranslationValidation struct {
	SchemaVersion   int      `json:"schema_version"`
	BatchID         string   `json:"batch_id"`
	Locale          string   `json:"locale"`
	UnitID          string   `json:"unit_id"`
	UnitKind        UnitKind `json:"unit_kind"`
	SourceSHA256    string   `json:"source_sha256"`
	Attempt         int      `json:"attempt"`
	Status          string   `json:"status"`
	InputPath       string   `json:"input_path"`
	RawResponsePath string   `json:"raw_response_path"`
	CandidatePath   string   `json:"candidate_path,omitempty"`
	CandidateSHA256 string   `json:"candidate_sha256,omitempty"`
	Error           string   `json:"error,omitempty"`
}

type preparedRetranslationPage struct {
	manifest           RetranslationBatchUnit
	unit               *TranslationUnit
	protected          protectedTranslation
	raw                []byte
	checkOutputContext func() error
	candidatePolicy    string
	policyIdentity     string
}

// ProcessRetranslationBatch restores protected raw responses into isolated
// batch candidates and validates them with the canonical candidate validator.
func ProcessRetranslationBatch(root string, catalog *Catalog, options RetranslationProcessOptions) (*RetranslationProcessResult, error) {
	if catalog == nil {
		return nil, errors.New("retranslation catalog is required")
	}
	if options.Locale == "" {
		return nil, errors.New("retranslation locale is required")
	}
	if err := ValidateLocaleName(options.Locale); err != nil {
		return nil, err
	}
	scopedAtEntry := len(catalog.TranslationScope) > 0
	if scopedAtEntry {
		if err := RequireNewLanguageGlossaryReview(root, options.Locale); err != nil {
			return nil, err
		}
	}
	base := filepath.Join(root, "data", "retranslation-runs", options.Locale)
	unlock, err := lockRetranslationBatchNamespace(root)
	if err != nil {
		return nil, err
	}
	defer unlock()
	batchID, noPending, err := selectRetranslationProcessBatch(root, base, options.Locale, options.BatchID)
	if err != nil {
		return nil, err
	}
	if noPending {
		return &RetranslationProcessResult{Locale: options.Locale, NoPendingBatches: true}, nil
	}
	batchDir := filepath.Join(base, batchID)
	if err := ensureNoGenerationImportPending(batchDir); err != nil {
		return nil, err
	}
	manifest, err := readRetranslationProcessManifest(batchDir, options.Locale, batchID)
	if err != nil {
		return nil, err
	}
	catalog, err = reconstructImportedApprovedIntervalPackage(root, catalog, manifest)
	if err != nil {
		return nil, err
	}
	if !scopedAtEntry && len(catalog.TranslationScope) > 0 {
		if err := RequireNewLanguageGlossaryReview(root, options.Locale); err != nil {
			return nil, err
		}
	}
	if _, err := os.Lstat(filepath.Join(batchDir, "result.json")); err == nil {
		return nil, fmt.Errorf("retranslation batch %q is already processed", batchID)
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("inspect retranslation result: %w", err)
	}
	for _, name := range []string{"candidates", "validation"} {
		if _, err := os.Lstat(filepath.Join(batchDir, name)); err == nil {
			return nil, fmt.Errorf("retranslation batch %q has incomplete existing process output %q", batchID, name)
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("inspect retranslation process output: %w", err)
		}
	}
	glossary, err := LoadGlossary(root, options.Locale)
	if err != nil {
		return nil, err
	}
	prepared, err := preflightRetranslationProcess(batchDir, catalog, glossary, manifest)
	if err != nil {
		return nil, err
	}

	staging, err := os.MkdirTemp(batchDir, ".process-staging-")
	if err != nil {
		return nil, fmt.Errorf("create retranslation process staging: %w", err)
	}
	defer os.RemoveAll(staging)
	if err := os.Mkdir(filepath.Join(staging, "candidates"), 0755); err != nil {
		return nil, err
	}
	if err := os.Mkdir(filepath.Join(staging, "validation"), 0755); err != nil {
		return nil, err
	}
	result := &RetranslationProcessResult{
		SchemaVersion: retranslationProcessSchemaVersion, BatchID: batchID, Locale: options.Locale,
		UnitCount: len(prepared), Units: make([]RetranslationUnitResult, 0, len(prepared)),
	}
	for _, item := range prepared {
		name := filepath.Base(filepath.FromSlash(item.manifest.InputPath))
		rawPath := filepath.ToSlash(filepath.Join("raw-responses", name))
		candidateName := retranslationUnitCandidateName(item.unit)
		candidatePath := filepath.ToSlash(filepath.Join("candidates", candidateName))
		validationPath := filepath.ToSlash(filepath.Join("validation", strings.TrimSuffix(name, filepath.Ext(name))+".json"))
		evidence := RetranslationValidation{
			SchemaVersion: retranslationProcessSchemaVersion, BatchID: batchID, Locale: options.Locale,
			UnitID: item.unit.ID, UnitKind: item.unit.Kind, SourceSHA256: item.unit.SourceSHA256,
			Attempt: 1, InputPath: item.manifest.InputPath, RawResponsePath: rawPath,
		}
		unitResult := RetranslationUnitResult{UnitID: item.unit.ID, UnitKind: item.unit.Kind, ValidationPath: validationPath}
		restored, failures := item.protected.restore(string(item.raw))
		if len(failures) != 0 {
			evidence.Status = "restore_failed"
			evidence.Error = strings.Join(failures, "; ")
			unitResult.Status = evidence.Status
			unitResult.Error = evidence.Error
			result.RestoreFailed++
		} else {
			result.RestorePassed++
			candidate, err := materializePageBoundaryCandidate(item.protected.Adapter, item.candidatePolicy, item.raw, []byte(restored))
			if err != nil {
				return nil, err
			}
			if manifest.ArtifactEOF == retranslationArtifactEOFSingleLF {
				candidate = canonicalizeRetranslationArtifactEOF(candidate)
			}
			if err := os.WriteFile(filepath.Join(staging, "candidates", candidateName), candidate, 0644); err != nil {
				return nil, fmt.Errorf("write staged candidate for %s: %w", item.unit.ID, err)
			}
			evidence.CandidatePath = candidatePath
			unitResult.CandidatePath = candidatePath
			validationErr := validateRetranslationCandidateArtifactWithSource(candidate, item.unit.Adapter)
			if validationErr == nil {
				validationErr = ValidateTranslationUnitCandidate(root, catalog, item.unit.ID, options.Locale, candidate)
			}
			if validationErr != nil {
				evidence.Status = "validation_failed"
				evidence.Error = validationErr.Error()
				unitResult.Error = evidence.Error
				result.ValidationFailed++
			} else {
				evidence.Status = "passed"
				evidence.CandidateSHA256 = sum(candidate)
				result.ValidationPassed++
			}
			unitResult.Status = evidence.Status
		}
		if err := writeTranslationJSON(filepath.Join(staging, filepath.FromSlash(validationPath)), evidence); err != nil {
			return nil, fmt.Errorf("write validation for %s: %w", item.unit.ID, err)
		}
		result.Units = append(result.Units, unitResult)
	}
	if err := checkPreparedRetranslationContext(prepared); err != nil {
		return nil, err
	}
	for _, item := range prepared {
		if item.candidatePolicy == "" {
			continue
		}
		policy, identity, err := importedPageBoundaryPolicy(root, manifest, item.manifest, 1, "raw-responses/"+filepath.Base(item.manifest.InputPath), item.raw, item.protected.Adapter)
		if err != nil || policy != item.candidatePolicy || identity != item.policyIdentity {
			return nil, fmt.Errorf("%s: Page boundary invocation changed before process publication: %v", item.unit.ID, err)
		}
	}
	if err := writeTranslationJSON(filepath.Join(staging, "result.json"), result); err != nil {
		return nil, fmt.Errorf("write retranslation result: %w", err)
	}
	committed := []string{}
	rollback := func() {
		for i := len(committed) - 1; i >= 0; i-- {
			_ = os.RemoveAll(filepath.Join(batchDir, committed[i]))
		}
	}
	for _, name := range []string{"candidates", "validation", "result.json"} {
		if err := os.Rename(filepath.Join(staging, name), filepath.Join(batchDir, name)); err != nil {
			rollback()
			return nil, fmt.Errorf("commit retranslation process output %s: %w", name, err)
		}
		committed = append(committed, name)
	}
	return result, nil
}

func selectRetranslationProcessBatch(root, base, locale, explicit string) (string, bool, error) {
	if _, err := LocalTransportPath(filepath.Join(base, ".inventory")); err != nil {
		return "", false, err
	}
	if explicit != "" {
		if err := validateBatchID(explicit); err != nil {
			return "", false, err
		}
		if info, err := os.Lstat(filepath.Join(base, explicit)); err != nil || !info.IsDir() {
			if err == nil {
				err = errors.New("not a directory")
			}
			return "", false, fmt.Errorf("inspect retranslation batch %q: %w", explicit, err)
		}
		return explicit, false, requireActiveRetranslationBranch(root, locale, explicit)
	}
	entries, err := os.ReadDir(base)
	if os.IsNotExist(err) {
		return "", true, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("scan retranslation batches: %w", err)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, entry := range entries {
		if entry.Type()&os.ModeSymlink != 0 {
			return "", false, fmt.Errorf("unsafe retranslation batch alias: %s", entry.Name())
		}
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		terminated, err := readRetranslationTermination(root, locale, entry.Name())
		if err != nil {
			return "", false, err
		}
		if terminated != nil {
			continue
		}
		batchDir := filepath.Join(base, entry.Name())
		if _, err := readRetranslationProcessManifest(batchDir, locale, entry.Name()); err != nil {
			return "", false, err
		}
		if info, err := os.Lstat(filepath.Join(batchDir, "result.json")); err == nil {
			if !info.Mode().IsRegular() {
				return "", false, fmt.Errorf("nonregular retranslation result: %s", entry.Name())
			}
			continue
		} else if !os.IsNotExist(err) {
			return "", false, err
		}
		return entry.Name(), false, nil
	}
	return "", true, nil
}

func readRetranslationProcessManifest(batchDir, locale, batchID string) (*RetranslationBatchManifest, error) {
	manifest, err := readRetranslationManifestIdentity(batchDir, locale, batchID)
	if err != nil {
		return nil, err
	}
	for _, row := range manifest.Units {
		if _, corrected := surfaceWithdrawalBatch(row.RevisionAuthorizationID); corrected {
			root := filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(batchDir))))
			if err := verifySurfaceWithdrawalSuccessorBatch(root, manifest, row.RevisionAuthorizationID); err != nil {
				return nil, err
			}
			break
		}
	}
	return manifest, nil
}

func readRetranslationManifestIdentity(batchDir, locale, batchID string) (*RetranslationBatchManifest, error) {
	data, err := ReadLocalTransportFile(filepath.Join(batchDir, "manifest.json"))
	if err != nil {
		return nil, fmt.Errorf("read retranslation manifest for %q: %w", batchID, err)
	}
	manifest, err := decodeRetranslationManifest(data)
	if err != nil {
		return nil, fmt.Errorf("parse retranslation manifest for %q: %w", batchID, err)
	}
	if manifest.SchemaVersion != 2 || manifest.BatchID != batchID || manifest.Locale != locale || !supportedBatchProtection(manifest) || !supportedRetranslationArtifactEOFPolicy(manifest.ArtifactEOF) || (manifest.UnitKind != UnitKindPage && manifest.UnitKind != UnitKindExample) {
		return nil, fmt.Errorf("retranslation batch %q has incompatible manifest metadata", batchID)
	}
	if manifest.UnitCount < 1 || manifest.UnitCount != len(manifest.Units) {
		return nil, fmt.Errorf("retranslation batch %q unit_count %d does not match units %d", batchID, manifest.UnitCount, len(manifest.Units))
	}
	if err := validateRetranslationManifestReexportProvenance(manifest); err != nil {
		return nil, fmt.Errorf("retranslation batch %q provenance: %w", batchID, err)
	}
	return manifest, nil
}

func validateRetranslationManifestReexportProvenance(manifest *RetranslationBatchManifest) error {
	mode := ""
	seenOrdinary := false
	for _, unit := range manifest.Units {
		if unit.RepresentationBridge != nil {
			if unit.UnitKind != UnitKindPage || unit.RevisionFeedbackSource != "quality_check" || unit.PreviousSnapshotID == "" || unit.RevisionAuthorizationID != "" || unit.ReexportReason != "" || !validSHA256(unit.RepresentationBridge.SHA256) {
				return fmt.Errorf("%s: bridge requires exclusive ordinary QC Page authority", unit.UnitID)
			}
		}
		switch unit.ReexportReason {
		case transportRecoveryReason:
			if manifest.TransportRecovery == nil || seenOrdinary || (mode != "" && mode != transportRecoveryReason) || unit.RevisionFeedbackSource != CurrentValidationRevisionFeedback || unit.PreviousSnapshotID == "" || unit.RevisionAuthorizationID == "" || unit.PreviousBatchID == "" || unit.PreviousBatchID == manifest.BatchID || unit.PreviousInputSHA256 != unit.InputSHA256 || unit.PreviousInputPath != unit.InputPath || unit.PreviousProtectedTokens != unit.ProtectedTokenCount {
				return fmt.Errorf("%s: incomplete transport recovery revision lineage", unit.UnitID)
			}
			mode = transportRecoveryReason
		case "":
			seenOrdinary = true
			if unit.PreviousBatchID != "" || unit.PreviousInputPath != "" || unit.PreviousInputSHA256 != "" || unit.PreviousProtectedTokens != 0 {
				return fmt.Errorf("%s has previous input provenance without reexport_reason", unit.UnitID)
			}
		case RetranslationReexportReasonGlossaryInputStale:
			if seenOrdinary {
				return errors.New("batch mixes glossary-stale recovery and ordinary exports")
			}
			if mode == "" {
				mode = unit.ReexportReason
			}
			if mode != unit.ReexportReason {
				return errors.New("batch mixes re-export provenance modes")
			}
			if unit.PreviousBatchID == "" || validateBatchID(unit.PreviousBatchID) != nil || unit.PreviousBatchID == manifest.BatchID ||
				unit.PreviousInputPath == "" || !validSHA256(unit.PreviousInputSHA256) || unit.PreviousProtectedTokens < 0 {
				return fmt.Errorf("%s has incomplete glossary-stale previous input provenance", unit.UnitID)
			}
			if unit.PreviousSnapshotID != "" || unit.RevisionFeedbackSource != "" || unit.RevisionAuthorizationID != "" || unit.PreviousRating != "" || unit.PreviousFinding != "" ||
				unit.PreviousReviewDecision != "" || unit.PreviousReviewSummary != "" || len(unit.PreviousReviewIssues) != 0 || unit.PreviousReviewPath != "" || unit.PreviousReviewSHA256 != "" {
				return fmt.Errorf("%s mixes glossary-stale provenance with Quality Check or Surface Review feedback", unit.UnitID)
			}
		default:
			return fmt.Errorf("%s has unsupported reexport_reason %q", unit.UnitID, unit.ReexportReason)
		}
		if mode != "" && unit.ReexportReason == "" {
			return errors.New("batch mixes glossary-stale recovery and ordinary exports")
		}
	}
	if (manifest.TransportRecovery != nil) != (mode == transportRecoveryReason) {
		return fmt.Errorf("transport recovery ref requires exclusive full batch recovery lineage")
	}
	return nil
}

// legacyRetranslationManifest is the single compatibility boundary for the
// immutable Page-only Batch 001-011 audit evidence.
type legacyRetranslationManifest struct {
	SchemaVersion   int    `json:"schema_version"`
	BatchID         string `json:"batch_id"`
	Locale          string `json:"locale"`
	ProtectionMode  string `json:"protection_mode"`
	TranslationUnit string `json:"translation_unit"`
	PageCount       int    `json:"page_count"`
	Pages           []struct {
		PageID              string `json:"page_id"`
		Article             string `json:"article"`
		SectionNumber       int    `json:"section_number"`
		Route               string `json:"route"`
		SourceSHA256        string `json:"source_sha256"`
		InputPath           string `json:"input_path"`
		InputSHA256         string `json:"input_sha256"`
		ProtectedTokenCount int    `json:"protected_token_count"`
	} `json:"pages"`
}

// All batch readers apply the same strict member checks. Probe a legacy
// version only on a current-schema decode failure. The probe never supplies
// evidence, and the legacy shape must pass its own complete strict decode.
func decodeRetranslationDocument(data []byte, current, legacy any) (isLegacy bool, err error) {
	err = contentidentity.StrictJSON(data, current)
	if err == nil {
		return false, nil
	}
	var version struct {
		SchemaVersion int `json:"schema_version"`
	}
	if json.Unmarshal(data, &version) != nil || version.SchemaVersion != 1 {
		return false, err
	}
	return true, contentidentity.StrictJSON(data, legacy)
}

func decodeRetranslationManifest(data []byte) (*RetranslationBatchManifest, error) {
	var current RetranslationBatchManifest
	var legacy legacyRetranslationManifest
	old, err := decodeRetranslationDocument(data, &current, &legacy)
	if err != nil {
		return nil, err
	}
	if !old && current.SchemaVersion == 2 {
		return &current, nil
	}
	if legacy.SchemaVersion != 1 || legacy.TranslationUnit != "present.Section" || legacy.PageCount != len(legacy.Pages) {
		return nil, errors.New("unsupported legacy retranslation manifest")
	}
	normalized := &RetranslationBatchManifest{
		SchemaVersion: 2, BatchID: legacy.BatchID, Locale: legacy.Locale,
		ProtectionMode: legacy.ProtectionMode, UnitKind: UnitKindPage,
		UnitCount: legacy.PageCount, Units: make([]RetranslationBatchUnit, 0, legacy.PageCount),
	}
	for _, page := range legacy.Pages {
		normalized.Units = append(normalized.Units, RetranslationBatchUnit{
			UnitID: page.PageID, UnitKind: UnitKindPage,
			SourcePath:   filepath.ToSlash(filepath.Join("_content", "tour", page.Article)),
			SourceSHA256: page.SourceSHA256, InputPath: page.InputPath,
			InputSHA256: page.InputSHA256, ProtectedTokenCount: page.ProtectedTokenCount,
		})
	}
	return normalized, nil
}

type legacyRetranslationProcessResult struct {
	SchemaVersion    int    `json:"schema_version"`
	BatchID          string `json:"batch_id"`
	Locale           string `json:"locale"`
	PageCount        int    `json:"page_count"`
	RestorePassed    int    `json:"restore_passed"`
	RestoreFailed    int    `json:"restore_failed"`
	ValidationPassed int    `json:"validation_passed"`
	ValidationFailed int    `json:"validation_failed"`
	Pages            []struct {
		PageID         string `json:"page_id"`
		Status         string `json:"status"`
		CandidatePath  string `json:"candidate_path"`
		ValidationPath string `json:"validation_path"`
	} `json:"pages"`
}

func decodeRetranslationProcessResult(data []byte) (*RetranslationProcessResult, error) {
	var current RetranslationProcessResult
	var legacy legacyRetranslationProcessResult
	old, err := decodeRetranslationDocument(data, &current, &legacy)
	if err != nil {
		return nil, err
	}
	if !old && current.SchemaVersion == retranslationProcessSchemaVersion {
		return &current, nil
	}
	if legacy.SchemaVersion != 1 || legacy.PageCount != len(legacy.Pages) {
		return nil, errors.New("unsupported legacy retranslation process result")
	}
	normalized := &RetranslationProcessResult{
		SchemaVersion: retranslationProcessSchemaVersion, BatchID: legacy.BatchID, Locale: legacy.Locale,
		UnitCount: legacy.PageCount, RestorePassed: legacy.RestorePassed, RestoreFailed: legacy.RestoreFailed,
		ValidationPassed: legacy.ValidationPassed, ValidationFailed: legacy.ValidationFailed,
		Units: make([]RetranslationUnitResult, 0, legacy.PageCount),
	}
	for _, page := range legacy.Pages {
		normalized.Units = append(normalized.Units, RetranslationUnitResult{
			UnitID: page.PageID, UnitKind: UnitKindPage, Status: page.Status,
			CandidatePath: page.CandidatePath, ValidationPath: page.ValidationPath,
		})
	}
	return normalized, nil
}

type legacyRetranslationValidation struct {
	SchemaVersion   int    `json:"schema_version"`
	BatchID         string `json:"batch_id"`
	Locale          string `json:"locale"`
	PageID          string `json:"page_id"`
	Status          string `json:"status"`
	InputPath       string `json:"input_path"`
	RawResponsePath string `json:"raw_response_path"`
	CandidatePath   string `json:"candidate_path"`
	Error           string `json:"error"`
}

func decodeRetranslationValidation(data []byte, unit *TranslationUnit) (*RetranslationValidation, error) {
	var current RetranslationValidation
	var legacy legacyRetranslationValidation
	old, err := decodeRetranslationDocument(data, &current, &legacy)
	if err != nil {
		return nil, err
	}
	if !old && current.SchemaVersion == retranslationProcessSchemaVersion {
		if current.CandidateSHA256 != "" && (!validSHA256(current.CandidateSHA256) || current.CandidatePath == "") {
			return nil, errors.New("invalid validation candidate SHA binding")
		}
		return &current, nil
	}
	if legacy.SchemaVersion != 1 || unit == nil || legacy.PageID != unit.ID || unit.Kind != UnitKindPage {
		return nil, errors.New("unsupported legacy retranslation validation")
	}
	name := retranslationUnitInputName(unit)
	extension := filepath.Ext(name)
	flatID := strings.TrimSuffix(name, extension)
	attempt, err := retryValidationAttemptForExtension(legacy.RawResponsePath, flatID, extension)
	if err != nil {
		return nil, fmt.Errorf("legacy retranslation validation: %w", err)
	}
	return &RetranslationValidation{
		SchemaVersion: retranslationProcessSchemaVersion, BatchID: legacy.BatchID, Locale: legacy.Locale,
		UnitID: unit.ID, UnitKind: unit.Kind, SourceSHA256: unit.SourceSHA256, Attempt: attempt,
		Status: legacy.Status, InputPath: legacy.InputPath, RawResponsePath: legacy.RawResponsePath,
		CandidatePath: legacy.CandidatePath, Error: legacy.Error,
	}, nil
}

func preflightRetranslationProcess(batchDir string, catalog *Catalog, glossary *Glossary, manifest *RetranslationBatchManifest) ([]preparedRetranslationPage, error) {
	rawDir := filepath.Join(batchDir, "raw-responses")
	if _, err := compatibilityPath(batchDir, "raw-responses/.inventory", false); err != nil {
		return nil, fmt.Errorf("read raw responses: %w", err)
	}
	entries, err := os.ReadDir(rawDir)
	if err != nil {
		return nil, fmt.Errorf("read raw responses: %w", err)
	}
	expectedRaw := make(map[string]bool, len(manifest.Units))
	projections, checkContext, err := prepareProcessOutputContext(batchDir, catalog, glossary, manifest)
	if err != nil {
		return nil, err
	}
	seenUnits := map[string]bool{}
	prepared := make([]preparedRetranslationPage, 0, len(manifest.Units))
	for _, record := range manifest.Units {
		unitID, unitKind := record.UnitID, record.UnitKind
		if unitID == "" {
			return nil, errors.New("retranslation manifest has empty translation unit id")
		}
		if seenUnits[unitID] {
			return nil, fmt.Errorf("duplicate manifest translation unit %q", unitID)
		}
		seenUnits[unitID] = true
		unit, err := catalog.Unit(unitID)
		if err != nil {
			return nil, fmt.Errorf("manifest translation unit %q: %w", unitID, err)
		}
		if unit.Kind != unitKind || manifest.UnitKind != unitKind {
			return nil, fmt.Errorf("%s: manifest unit_kind %q does not match Catalog kind %q", unitID, unitKind, unit.Kind)
		}
		if unit.SourceSHA256 != record.SourceSHA256 || sum(unit.Source) != record.SourceSHA256 {
			return nil, fmt.Errorf("%s: manifest source metadata does not match current Catalog", unitID)
		}
		if record.SourcePath != unit.SourcePath {
			return nil, fmt.Errorf("%s: manifest source_path %q does not match %q", unitID, record.SourcePath, unit.SourcePath)
		}
		name := filepath.Base(filepath.FromSlash(record.InputPath))
		wantInputPath := filepath.ToSlash(filepath.Join("inputs", retranslationUnitInputName(unit)))
		if name == "." || record.InputPath != wantInputPath {
			return nil, fmt.Errorf("%s: unsafe or non-canonical input_path %q", unitID, record.InputPath)
		}
		input, err := readCompatibilityFile(batchDir, record.InputPath)
		if err != nil {
			return nil, fmt.Errorf("%s: read saved input: %w", unitID, err)
		}
		if sum(input) != record.InputSHA256 {
			return nil, fmt.Errorf("%s: input_sha256 mismatch", unitID)
		}
		protected, err := prepareTranslationUnitInput(unit, glossary)
		if err != nil {
			return nil, fmt.Errorf("%s: prepare protected input: %w", unitID, err)
		}
		expectedInput := []byte(protected.Text)
		if manifest.ArtifactEOF == retranslationArtifactEOFSingleLF {
			expectedInput = canonicalizeRetranslationArtifactEOF(expectedInput)
		}
		if !bytes.Equal(expectedInput, input) {
			if unit.Kind == UnitKindPage {
				return nil, fmt.Errorf("%s: regenerated Default protected input differs from saved input", unitID)
			}
			return nil, fmt.Errorf("%s: regenerated protected input differs from saved input", unitID)
		}
		if len(protected.Tokens) != record.ProtectedTokenCount {
			return nil, fmt.Errorf("%s: protected_token_count %d, regenerated %d", unitID, record.ProtectedTokenCount, len(protected.Tokens))
		}
		rawName := name
		expectedRaw[rawName] = true
		raw, err := readCompatibilityFile(batchDir, "raw-responses/"+rawName)
		if err != nil {
			return nil, fmt.Errorf("%s: read raw response: %w", unitID, err)
		}
		if manifest.ArtifactEOF == retranslationArtifactEOFSingleLF {
			if err := validateRetranslationArtifactEOF(raw); err != nil {
				return nil, fmt.Errorf("%s: raw response %s %w", unitID, rawName, err)
			}
		}
		if err := verifyGenerationOrigin(filepath.Clean(filepath.Join(batchDir, "../../../..")), manifest.Locale, unit, record, raw); err != nil {
			return nil, err
		}
		// The prepared context has already verified the complete current receipt
		// and will recheck it before publication. Reconstruct only if it did not
		// supply this selected decoder.
		if record.RepresentationBridge != nil && projections[record.UnitID].Adapter == nil {
			protected, err = bridgeOutputForInvocation(filepath.Clean(filepath.Join(batchDir, "../../../..")), catalog, glossary, manifest.Locale, record, manifest.BatchID)
			if err != nil {
				return nil, err
			}
		}
		if record.RepresentationBridge == nil && hasInheritedBridgePredecessor(record) && projections[record.UnitID].Adapter == nil {
			root := filepath.Clean(filepath.Join(batchDir, "../../../.."))
			decoder, lineage, err := surfaceTransportOutput(root, catalog, manifest.Locale, record)
			if err == nil && lineage == nil {
				decoder, lineage, err = inheritedBridgeOutput(root, catalog, glossary, manifest.Locale, record)
			}
			if err != nil {
				return nil, err
			}
			if lineage != nil {
				protected = decoder
			}
		}
		if p := projections[record.UnitID]; p.Adapter != nil {
			protected = p
		}
		var policy, identity string
		if record.RevisionFeedbackSource == "quality_check" || initialPageBoundaryUnit(record, protected.Adapter) {
			root := filepath.Clean(filepath.Join(batchDir, "../../../.."))
			policy, identity, err = importedPageBoundaryPolicy(root, manifest, record, 1, "raw-responses/"+rawName, raw, protected.Adapter)
			if err != nil {
				return nil, err
			}
		}
		prepared = append(prepared, preparedRetranslationPage{manifest: record, unit: unit, protected: protected, raw: raw, checkOutputContext: checkContext,
			candidatePolicy: policy, policyIdentity: identity})
	}
	actual := map[string]bool{}
	for _, entry := range entries {
		if entry.IsDir() {
			return nil, fmt.Errorf("unexpected raw response directory %q", entry.Name())
		}
		if actual[entry.Name()] {
			return nil, fmt.Errorf("duplicate raw response %q", entry.Name())
		}
		actual[entry.Name()] = true
		if !expectedRaw[entry.Name()] {
			return nil, fmt.Errorf("unexpected raw response %q", entry.Name())
		}
	}
	if len(actual) != len(expectedRaw) {
		return nil, fmt.Errorf("raw response count %d, want %d", len(actual), len(expectedRaw))
	}
	return prepared, nil
}

func validateRetranslationResultSet(m *RetranslationBatchManifest, result *RetranslationProcessResult) error {
	if result.NoPendingBatches || result.UnitCount != len(m.Units) || len(result.Units) != len(m.Units) || result.RestorePassed+result.RestoreFailed != m.UnitCount || result.ValidationPassed+result.ValidationFailed != result.RestorePassed {
		return fmt.Errorf("current candidate binding result counts mismatch")
	}
	copy := *result
	recountRetranslationResult(&copy)
	if !reflect.DeepEqual(copy, *result) {
		return fmt.Errorf("current candidate binding result status/count mismatch")
	}
	seen := map[string]bool{}
	for i, record := range m.Units {
		got := result.Units[i]
		if seen[record.UnitID] || record.UnitID != got.UnitID || record.UnitKind != got.UnitKind {
			return fmt.Errorf("current candidate binding manifest/result exact set mismatch")
		}
		seen[record.UnitID] = true
	}
	return nil
}

// A single retry or revalidation also republishes every *other* result row.
// Bind that inventory to its validations without decoding sibling generation
// contexts, rerunning validators, or requiring their sources to be current.
func checkRetranslationResultUpdate(batchDir string, m *RetranslationBatchManifest, result *RetranslationProcessResult) error {
	if err := validateRetranslationResultSet(m, result); err != nil {
		return err
	}
	for i, record := range m.Units {
		item := result.Units[i]
		ext := filepath.Ext(record.InputPath)
		flat := strings.TrimSuffix(filepath.Base(record.InputPath), ext)
		unit := &TranslationUnit{ID: record.UnitID, Kind: record.UnitKind, SourceSHA256: record.SourceSHA256}
		candidate := "candidates/" + retranslationUnitCandidateName(unit)
		if item.Status == "restore_failed" {
			candidate = ""
		}
		if item.ValidationPath != "validation/"+flat+".json" || item.CandidatePath != candidate {
			return fmt.Errorf("%s: result candidate/validation path mismatch", record.UnitID)
		}
		b, err := readCompatibilityFile(batchDir, item.ValidationPath)
		if err != nil {
			return err
		}
		v, err := decodeBoundBatchValidation(b, m.BatchID, m.Locale, record, item)
		if err != nil {
			return err
		}
		attempt, err := retryValidationAttemptForExtension(v.RawResponsePath, flat, ext)
		if err != nil || v.Attempt != attempt {
			return fmt.Errorf("%s: validation attempt provenance mismatch", record.UnitID)
		}
		if v.Error != item.Error {
			// Legacy page results did not store errors. Their validation
			// bytes stay v1 even after another unit's first v2 update.
			var version struct {
				Schema int `json:"schema_version"`
			}
			if item.Error != "" || json.Unmarshal(b, &version) != nil || version.Schema != 1 {
				return fmt.Errorf("%s: batch result error differs from validation", record.UnitID)
			}
		}
	}
	return nil
}
