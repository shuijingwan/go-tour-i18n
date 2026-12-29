package i18n

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type RetranslationRetryOptions struct {
	Locale  string
	BatchID string
	UnitID  string
}

// ProcessRetranslationRetry processes the next pre-existing protected retry
// response for one failed page. It never writes a raw response itself.
func ProcessRetranslationRetry(root string, catalog *Catalog, options RetranslationRetryOptions) (*RetranslationProcessResult, error) {
	return processRetranslationRetries(root, catalog, options.Locale, options.BatchID, []string{options.UnitID}, 0)
}

// ProcessRetranslationRetryBatch stages one exact set of next attempts against
// a single unmodified batch, then publishes their updates together.
func ProcessRetranslationRetryBatch(root string, catalog *Catalog, locale, batchID string, unitIDs []string, attempt int) (*RetranslationProcessResult, error) {
	if len(unitIDs) < 2 || len(unitIDs) > MaxRetranslationExportLimit || attempt < 2 || attempt > 999 {
		return nil, fmt.Errorf("retry batch requires 2–%d Unit IDs and an attempt in 2–999", MaxRetranslationExportLimit)
	}
	return processRetranslationRetries(root, catalog, locale, batchID, unitIDs, attempt)
}

func processRetranslationRetries(root string, catalog *Catalog, locale, batchID string, unitIDs []string, attempt int) (*RetranslationProcessResult, error) {
	if catalog == nil {
		return nil, errors.New("retranslation catalog is required")
	}
	if locale == "" || batchID == "" {
		return nil, errors.New("retranslation retry locale and batch_id are required")
	}
	seen := make(map[string]bool, len(unitIDs))
	for _, id := range unitIDs {
		if id == "" || seen[id] {
			return nil, fmt.Errorf("empty or duplicate retry Unit ID %q", id)
		}
		seen[id] = true
	}
	var result *RetranslationProcessResult
	var updates []retranslationFileUpdate
	var checkResult func() error
	var pending []preparedRetryUpdate
	var batchDir string
	err := withReadonlyGenerationInputs(root, catalog, func(catalog *Catalog) error {
		if err := ValidateLocaleName(locale); err != nil {
			return err
		}
		scopedAtEntry := len(catalog.TranslationScope) > 0
		if scopedAtEntry {
			if err := RequireNewLanguageGlossaryReview(root, locale); err != nil {
				return err
			}
		}
		if err := validateBatchID(batchID); err != nil {
			return err
		}
		if err := requireActiveRetranslationBranch(root, locale, batchID); err != nil {
			return err
		}
		batchDir = filepath.Join(root, "data", "retranslation-runs", locale, batchID)
		if err := ensureNoGenerationImportPending(batchDir); err != nil {
			return err
		}
		manifestPath := filepath.Join(batchDir, "manifest.json")
		manifestData, err := ReadLocalTransportFile(manifestPath)
		if err != nil {
			return err
		}
		manifest, err := readRetranslationProcessManifest(batchDir, locale, batchID)
		if err != nil {
			return err
		}
		if attempt != 0 {
			_, _, _, units, err := translationAuthorizationScope(catalog)
			if err != nil {
				return err
			}
			members := make(map[string]bool, len(units))
			for _, unit := range units {
				members[unit.ID] = true
			}
			for _, record := range manifest.Units {
				if !members[record.UnitID] {
					return fmt.Errorf("retry batch Unit outside selected complete package: %s", record.UnitID)
				}
			}
		}
		catalog, err = reconstructImportedApprovedIntervalPackage(root, catalog, manifest)
		if err != nil {
			return err
		}
		if !scopedAtEntry && len(catalog.TranslationScope) > 0 {
			if err := RequireNewLanguageGlossaryReview(root, locale); err != nil {
				return err
			}
		}
		resultPath := filepath.Join(batchDir, "result.json")
		resultData, err := ReadLocalTransportFile(resultPath)
		if err != nil {
			return fmt.Errorf("read retranslation result for %q: %w", batchID, err)
		}
		resultPtr, err := decodeRetranslationProcessResult(resultData)
		if err != nil {
			return fmt.Errorf("parse retranslation result for %q: %w", batchID, err)
		}
		result = resultPtr
		if result.SchemaVersion != retranslationProcessSchemaVersion || result.BatchID != batchID || result.Locale != locale || result.UnitCount != len(result.Units) || result.UnitCount != manifest.UnitCount {
			return fmt.Errorf("retranslation batch %q has incompatible process result", batchID)
		}
		if attempt != 0 {
			if _, err := verifyRetryBatchResult(batchDir, catalog, manifest, resultData, false); err != nil {
				return err
			}
		}
		glossaryPath := filepath.Join(root, filepath.FromSlash(glossaryReviewGlossaryPath(locale)))
		glossaryData, err := ReadLocalTransportFile(glossaryPath)
		if err != nil {
			return err
		}
		glossary, err := parseGlossary(locale, bytes.NewReader(glossaryData))
		if err != nil {
			return err
		}
		prepared, err := preflightRetranslationProcess(batchDir, catalog, glossary, manifest)
		if err != nil {
			return err
		}
		if attempt == 0 {
			if err := checkRetranslationResultUpdate(batchDir, manifest, result); err != nil {
				return err
			}
		}
		items := make(map[string]preparedRetranslationPage, len(prepared))
		for _, item := range prepared {
			items[item.unit.ID] = item
		}
		for _, unitID := range unitIDs {
			item, ok := items[unitID]
			if !ok {
				return fmt.Errorf("translation unit %q is not in retranslation batch %q", unitID, batchID)
			}
			retry, err := prepareRetranslationRetry(root, batchDir, catalog, glossary, manifest, item, result, attempt)
			if err != nil {
				return fmt.Errorf("retry %s: %w", unitID, err)
			}
			pending = append(pending, retry)
			updates = append(updates, retry.updates...)
		}
		// Close the same native dependency proof once after every Unit has
		// finished validation. The readonly owner's guard closes after this.
		if err := checkPreparedRetranslationContext(prepared); err != nil {
			return err
		}
		for _, retry := range pending {
			if err := retry.checkImport(); err != nil {
				return fmt.Errorf("retry %s: %w", retry.unitID, err)
			}
		}
		recountRetranslationResult(result)
		newResult, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		updates = append(updates, retranslationFileUpdate{target: resultPath, data: append(newResult, '\n')})
		checkResult = func() error {
			if err := ensureNoGenerationImportPending(batchDir); err != nil {
				return err
			}
			for _, file := range []struct {
				path string
				data []byte
			}{{resultPath, resultData}, {manifestPath, manifestData}, {glossaryPath, glossaryData}} {
				if err := checkRetryFile(file.path, file.data); err != nil {
					return err
				}
			}
			rawDir := filepath.Join(batchDir, "raw-responses")
			entries, err := os.ReadDir(rawDir)
			if err != nil || len(entries) != len(prepared) {
				return fmt.Errorf("retry original raw inventory changed: %v", err)
			}
			for _, item := range prepared {
				if err := checkRetryFile(filepath.Join(rawDir, filepath.Base(item.manifest.InputPath)), item.raw); err != nil {
					return err
				}
				input, err := ReadLocalTransportFile(filepath.Join(batchDir, filepath.FromSlash(item.manifest.InputPath)))
				if err != nil || sum(input) != item.manifest.InputSHA256 {
					return fmt.Errorf("retry saved input changed: %s: %v", item.unit.ID, err)
				}
			}
			return nil
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	unlock, err := lockRetranslationBatchNamespace(root)
	if err != nil {
		return nil, err
	}
	defer unlock()
	if err := requireActiveRetranslationBranch(root, locale, batchID); err != nil {
		return nil, err
	}
	if err := checkResult(); err != nil {
		return nil, err
	}
	for _, retry := range pending {
		if err := retry.checkTarget(); err != nil {
			return nil, err
		}
	}
	if err := commitRetranslationFileUpdates(batchDir, updates); err != nil {
		return nil, fmt.Errorf("retry publication failed (mutation may be unknown): %w", err)
	}
	return result, nil
}

func checkRetryFile(path string, want []byte) error {
	got, err := ReadLocalTransportFile(path)
	if want == nil && os.IsNotExist(err) {
		return nil
	}
	if err != nil || !bytes.Equal(got, want) {
		return fmt.Errorf("retry evidence changed before publication: %s: %v", path, err)
	}
	return nil
}

type preparedRetryUpdate struct {
	unitID      string
	updates     []retranslationFileUpdate
	checkTarget func() error
	checkImport func() error
}

func prepareRetranslationRetry(root, batchDir string, catalog *Catalog, glossary *Glossary, manifest *RetranslationBatchManifest, item preparedRetranslationPage, result *RetranslationProcessResult, attempt int) (preparedRetryUpdate, error) {
	unitID := item.unit.ID
	name := filepath.Base(filepath.FromSlash(item.manifest.InputPath))
	extension := filepath.Ext(name)
	flatID := strings.TrimSuffix(name, extension)
	resultIndex := -1
	for i := range result.Units {
		if result.Units[i].UnitID == unitID {
			if resultIndex != -1 {
				return preparedRetryUpdate{}, fmt.Errorf("duplicate result translation unit %q", unitID)
			}
			resultIndex = i
		}
	}
	if resultIndex == -1 {
		return preparedRetryUpdate{}, fmt.Errorf("translation unit %q is not in retranslation batch %q", unitID, manifest.BatchID)
	}
	if result.Units[resultIndex].Status != "restore_failed" && result.Units[resultIndex].Status != "validation_failed" {
		return preparedRetryUpdate{}, fmt.Errorf("translation unit %q status %q is not retryable", unitID, result.Units[resultIndex].Status)
	}

	validationPath := filepath.Join(batchDir, "validation", flatID+".json")
	validationData, err := ReadLocalTransportFile(validationPath)
	if err != nil {
		return preparedRetryUpdate{}, fmt.Errorf("read current validation for %s: %w", unitID, err)
	}
	currentPtr, err := decodeRetranslationValidation(validationData, item.unit)
	if err != nil {
		return preparedRetryUpdate{}, fmt.Errorf("parse current validation for %s: %w", unitID, err)
	}
	current := *currentPtr
	if current.SchemaVersion != retranslationProcessSchemaVersion || current.BatchID != manifest.BatchID || current.Locale != manifest.Locale || current.UnitID != unitID || current.Status != result.Units[resultIndex].Status {
		return preparedRetryUpdate{}, fmt.Errorf("current validation for %s does not match result.json", unitID)
	}
	currentAttempt, err := retryValidationAttemptForExtension(current.RawResponsePath, flatID, extension)
	if err != nil {
		return preparedRetryUpdate{}, fmt.Errorf("%s: %w", unitID, err)
	}
	nextAttempt := currentAttempt + 1
	if current.Attempt != currentAttempt || nextAttempt > 999 || (attempt != 0 && nextAttempt != attempt) {
		return preparedRetryUpdate{}, fmt.Errorf("requested attempt %03d is not the next unconsumed attempt", attempt)
	}
	result.RetryAttempt = nextAttempt
	retryDirRelative := filepath.ToSlash(filepath.Join("retries", flatID))
	retryRawRelative := filepath.ToSlash(filepath.Join(retryDirRelative, fmt.Sprintf("attempt-%03d%s", nextAttempt, extension)))
	retryRawPath := filepath.Join(batchDir, filepath.FromSlash(retryRawRelative))
	retryRaw, err := ReadLocalTransportFile(retryRawPath)
	if err != nil {
		return preparedRetryUpdate{}, fmt.Errorf("read next retry raw response %s: %w", retryRawRelative, err)
	}
	if manifest.ArtifactEOF == retranslationArtifactEOFSingleLF {
		if err := validateRetranslationArtifactEOF(retryRaw); err != nil {
			return preparedRetryUpdate{}, fmt.Errorf("retry raw response %s %w", retryRawRelative, err)
		}
	}
	if err := validateRetryAttemptSequenceForExtension(filepath.Join(batchDir, filepath.FromSlash(retryDirRelative)), currentAttempt, nextAttempt, extension); err != nil {
		return preparedRetryUpdate{}, err
	}
	retryImportIdentity, err := importedApprovedIntervalRetryIdentity(root, catalog, manifest, item.manifest, nextAttempt, retryRawRelative, retryRaw)
	if err != nil {
		return preparedRetryUpdate{}, err
	}
	whitespace, whitespaceIdentity, err := importedWhitespaceAttempt(root, catalog, manifest, item.manifest, nextAttempt, retryRawRelative, retryRaw)
	if err != nil {
		return preparedRetryUpdate{}, err
	}
	freshSourceRetry, freshSourceIdentity, err := importedFreshSurfaceRetry(root, manifest, item.manifest, nextAttempt, retryRawRelative, retryRaw, validationData)
	if err != nil {
		return preparedRetryUpdate{}, err
	}
	candidatePolicy, candidatePolicyIdentity, err := importedPageBoundaryPolicy(root, manifest, item.manifest, nextAttempt, retryRawRelative, retryRaw, item.protected.Adapter)
	if err != nil {
		return preparedRetryUpdate{}, err
	}
	var commentRetry *normalizedSurfaceCommentRetry
	if candidatePolicy != "" {
		commentRetry, err = importedSurfaceCommentRetry(root, catalog, glossary, manifest, item.manifest, nextAttempt, retryRawRelative, retryRaw)
		if err != nil {
			return preparedRetryUpdate{}, err
		}
	}
	if whitespace != nil {
		if freshSourceRetry {
			return preparedRetryUpdate{}, fmt.Errorf("mixed fresh Surface/whitespace retry")
		}
		text, tokens, _ := whitespace.ProtectedInput(glossary)
		item.protected = protectedTranslation{Adapter: whitespace, Text: text, Tokens: tokens}
	} else if candidatePolicy != "" {
		if item.manifest.RevisionFeedbackSource == "quality_check" || initialPageBoundaryUnit(item.manifest, item.protected.Adapter) {
			oldRaw, err := readCompatibilityFile(root, "data/retranslation-runs/"+manifest.Locale+"/"+manifest.BatchID+"/"+current.RawResponsePath)
			if err != nil {
				return preparedRetryUpdate{}, err
			}
			policy, _, err := importedPageBoundaryPolicy(root, manifest, item.manifest, current.Attempt, current.RawResponsePath, oldRaw, item.protected.Adapter)
			if err != nil || policy != candidatePolicy {
				return preparedRetryUpdate{}, fmt.Errorf("ordinary Page boundary retry predecessor changed: %v", err)
			}
		} else {
			policy, err := preparePageBoundaryRetry(root, manifest, item.manifest, item.unit, &current)
			if err != nil || policy != candidatePolicy {
				return preparedRetryUpdate{}, fmt.Errorf("Page boundary retry admission changed: %v", err)
			}
		}
		if commentRetry != nil {
			text, tokens, _ := commentRetry.ProtectedInput(glossary)
			item.protected = protectedTranslation{Adapter: commentRetry, Text: text, Tokens: tokens}
		}
	} else if !freshSourceRetry {
		if _, err := prepareWhitespaceRetry(root, catalog, manifest, item.manifest, &current, validationData, false); err != nil {
			return preparedRetryUpdate{}, err
		}
	}
	historyRelative := filepath.ToSlash(filepath.Join(retryDirRelative, fmt.Sprintf("attempt-%03d-validation.json", currentAttempt)))
	historyPath := filepath.Join(batchDir, filepath.FromSlash(historyRelative))
	if _, err := os.Lstat(historyPath); err == nil {
		return preparedRetryUpdate{}, fmt.Errorf("retry validation history already exists: %s", historyRelative)
	} else if !os.IsNotExist(err) {
		return preparedRetryUpdate{}, fmt.Errorf("inspect retry validation history: %w", err)
	}

	candidateRelative := filepath.ToSlash(filepath.Join("candidates", retranslationUnitCandidateName(item.unit)))
	candidatePath := filepath.Join(batchDir, filepath.FromSlash(candidateRelative))
	previousCandidate, err := ReadLocalTransportFile(candidatePath)
	if err != nil && !os.IsNotExist(err) {
		return preparedRetryUpdate{}, err
	}

	evidence := RetranslationValidation{
		SchemaVersion: retranslationProcessSchemaVersion, BatchID: manifest.BatchID, Locale: manifest.Locale,
		UnitID: item.unit.ID, UnitKind: item.unit.Kind, SourceSHA256: item.unit.SourceSHA256,
		Attempt: nextAttempt, InputPath: item.manifest.InputPath, RawResponsePath: retryRawRelative,
	}
	unitResult := &result.Units[resultIndex]
	unitResult.CandidatePath = ""
	unitResult.Error = ""
	restored, failures := item.protected.restore(string(retryRaw))
	var candidate []byte
	if len(failures) != 0 {
		evidence.Status = "restore_failed"
		evidence.Error = strings.Join(failures, "; ")
		unitResult.Status = evidence.Status
		unitResult.Error = evidence.Error
	} else {
		candidate, err = materializePageBoundaryCandidate(item.protected.Adapter, candidatePolicy, retryRaw, []byte(restored))
		if err != nil {
			return preparedRetryUpdate{}, err
		}
		if manifest.ArtifactEOF == retranslationArtifactEOFSingleLF {
			candidate = canonicalizeRetranslationArtifactEOF(candidate)
		}
		evidence.CandidatePath = candidateRelative
		unitResult.CandidatePath = candidateRelative
		validationErr := validateRetranslationCandidateArtifactWithSource(candidate, item.unit.Adapter)
		if validationErr == nil {
			validationErr = ValidateTranslationUnitCandidate(root, catalog, unitID, manifest.Locale, candidate)
		}
		if validationErr != nil {
			evidence.Status = "validation_failed"
			evidence.Error = validationErr.Error()
			unitResult.Error = evidence.Error
		} else {
			evidence.Status = "passed"
			evidence.CandidateSHA256 = sum(candidate)
		}
		unitResult.Status = evidence.Status
	}
	newValidation, err := json.MarshalIndent(evidence, "", "  ")
	if err != nil {
		return preparedRetryUpdate{}, err
	}
	newValidation = append(newValidation, '\n')
	updates := []retranslationFileUpdate{
		{target: historyPath, data: validationData, requireMissing: true},
	}
	if candidate != nil {
		updates = append(updates, retranslationFileUpdate{target: filepath.Join(batchDir, filepath.FromSlash(candidateRelative)), data: candidate})
	}
	updates = append(updates, retranslationFileUpdate{target: validationPath, data: newValidation})
	checkTarget := func() error {
		for _, input := range []struct {
			path string
			data []byte
		}{
			{validationPath, validationData}, {candidatePath, previousCandidate}, {retryRawPath, retryRaw}, {historyPath, nil},
		} {
			if err := checkRetryFile(input.path, input.data); err != nil {
				return err
			}
		}
		return validateRetryAttemptSequenceForExtension(filepath.Join(batchDir, filepath.FromSlash(retryDirRelative)), currentAttempt, nextAttempt, extension)
	}
	checkImport := func() error {
		freshImportIdentity, err := importedApprovedIntervalRetryIdentity(root, catalog, manifest, item.manifest, nextAttempt, retryRawRelative, retryRaw)
		if err != nil {
			return err
		}
		if freshImportIdentity != retryImportIdentity {
			return fmt.Errorf("approved retry imported invocation changed during validation")
		}
		_, freshWhitespaceIdentity, err := importedWhitespaceAttempt(root, catalog, manifest, item.manifest, nextAttempt, retryRawRelative, retryRaw)
		if err != nil || freshWhitespaceIdentity != whitespaceIdentity {
			return fmt.Errorf("whitespace attempt imported evidence drift: %v", err)
		}
		policy, identity, err := importedPageBoundaryPolicy(root, manifest, item.manifest, nextAttempt, retryRawRelative, retryRaw, item.protected.Adapter)
		if err != nil || policy != candidatePolicy || identity != candidatePolicyIdentity {
			return fmt.Errorf("Page candidate byte contract changed before publication: %v", err)
		}
		if commentRetry != nil {
			fresh, err := importedSurfaceCommentRetry(root, catalog, glossary, manifest, item.manifest, nextAttempt, retryRawRelative, retryRaw)
			if err != nil || !bytes.Equal(mustJSON(fresh), mustJSON(commentRetry)) {
				return fmt.Errorf("comment retry evidence changed before publication: %v", err)
			}
		}
		if freshSourceRetry {
			fresh, identity, err := importedFreshSurfaceRetry(root, manifest, item.manifest, nextAttempt, retryRawRelative, retryRaw, validationData)
			if err != nil || !fresh || identity != freshSourceIdentity {
				return fmt.Errorf("fresh Surface retry import changed before publication: %v", err)
			}
		}
		return nil
	}
	return preparedRetryUpdate{unitID, updates, checkTarget, checkImport}, nil
}

func retryValidationAttempt(rawPath, flatID string) (int, error) {
	return retryValidationAttemptForExtension(rawPath, flatID, ".article")
}

func retryValidationAttemptForExtension(rawPath, flatID, extension string) (int, error) {
	if rawPath == filepath.ToSlash(filepath.Join("raw-responses", flatID+extension)) {
		return 1, nil
	}
	retryRE := regexp.MustCompile(`^retries/([^/]+)/attempt-([0-9]{3})` + regexp.QuoteMeta(extension) + `$`)
	match := retryRE.FindStringSubmatch(rawPath)
	if match == nil || match[1] != flatID {
		return 0, fmt.Errorf("validation raw_response_path %q is not a recognized attempt", rawPath)
	}
	attempt, err := strconv.Atoi(match[2])
	if err != nil || attempt < 2 {
		return 0, fmt.Errorf("invalid retry attempt in raw_response_path %q", rawPath)
	}
	return attempt, nil
}

func validateRetryAttemptSequence(dir string, current, next int) error {
	return validateRetryAttemptSequenceForExtension(dir, current, next, ".article")
}

func validateRetryAttemptSequenceForExtension(dir string, current, next int, extension string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read retry directory: %w", err)
	}
	attemptRE := regexp.MustCompile(`^attempt-([0-9]{3})` + regexp.QuoteMeta(extension) + `$`)
	validationRE := regexp.MustCompile(`^attempt-([0-9]{3})-validation\.json$`)
	found := map[int]bool{}
	history := map[int]bool{}
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			return fmt.Errorf("unexpected retry directory or nonregular file %q", entry.Name())
		}
		match := attemptRE.FindStringSubmatch(entry.Name())
		if match == nil {
			validationMatch := validationRE.FindStringSubmatch(entry.Name())
			if validationMatch == nil {
				return fmt.Errorf("unexpected retry file %q", entry.Name())
			}
			attempt, _ := strconv.Atoi(validationMatch[1])
			if attempt < 1 || attempt >= current {
				return fmt.Errorf("unexpected retry validation history attempt %03d", attempt)
			}
			history[attempt] = true
			continue
		}
		attempt, _ := strconv.Atoi(match[1])
		if attempt < 2 || attempt > next {
			return fmt.Errorf("unexpected retry attempt %03d; next expected attempt is %03d", attempt, next)
		}
		found[attempt] = true
	}
	for attempt := 2; attempt <= next; attempt++ {
		if !found[attempt] {
			return fmt.Errorf("missing retry attempt-%03d%s", attempt, extension)
		}
	}
	for attempt := 1; attempt < current; attempt++ {
		if !history[attempt] {
			return fmt.Errorf("missing retry attempt-%03d-validation.json", attempt)
		}
	}
	return nil
}

func recountRetranslationResult(result *RetranslationProcessResult) {
	result.RestorePassed = 0
	result.RestoreFailed = 0
	result.ValidationPassed = 0
	result.ValidationFailed = 0
	for _, unit := range result.Units {
		switch unit.Status {
		case "restore_failed":
			result.RestoreFailed++
		case "validation_failed":
			result.RestorePassed++
			result.ValidationFailed++
		case "passed":
			result.RestorePassed++
			result.ValidationPassed++
		}
	}
}

type retranslationFileUpdate struct {
	target         string
	data           []byte
	requireMissing bool
}

const retranslationUpdateStagingPrefix = ".update-staging-"

// Retry and revalidation share the same publication boundary. Prepare every
// new file before touching existing evidence. If rollback fails, keep backups
// for inspection instead of removing the only surviving copy.
func commitRetranslationFileUpdates(batchDir string, updates []retranslationFileUpdate) (retErr error) {
	if err := ensureNoGenerationImportPending(batchDir); err != nil {
		return err
	}
	seen := make(map[string]bool, len(updates))
	for _, u := range updates {
		rel, err := filepath.Rel(batchDir, u.target)
		if err != nil || filepath.Clean(u.target) != u.target || seen[rel] || validateGenerationInstallPath(filepath.ToSlash(rel)) != nil {
			return fmt.Errorf("invalid or duplicate retry destination %q", u.target)
		}
		seen[rel] = true
		if err := checkGenerationInstallParents(batchDir, filepath.ToSlash(rel)); err != nil {
			return err
		}
		if info, err := os.Lstat(u.target); err == nil {
			if u.requireMissing || !info.Mode().IsRegular() {
				return fmt.Errorf("evidence already exists or is unsafe: %s", u.target)
			}
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	staging, err := os.MkdirTemp(batchDir, retranslationUpdateStagingPrefix)
	if err != nil {
		return fmt.Errorf("create retry staging: %w", err)
	}
	type committedUpdate struct{ target, backup string }
	var committed []committedUpdate
	defer func() {
		var rollbackErr error
		if retErr != nil {
			for i := len(committed) - 1; i >= 0; i-- {
				write := committed[i]
				if write.backup != "" {
					rollbackErr = errors.Join(rollbackErr, os.Rename(write.backup, write.target))
				} else {
					rollbackErr = errors.Join(rollbackErr, os.Remove(write.target))
				}
			}
		}
		if rollbackErr != nil {
			retErr = errors.Join(retErr, fmt.Errorf("rollback failed; preserve %s: %w", staging, rollbackErr))
			return
		}
		retErr = errors.Join(retErr, os.RemoveAll(staging))
	}()
	staged := make([]string, len(updates))
	for i, u := range updates {
		staged[i] = filepath.Join(staging, fmt.Sprintf("new-%03d", i))
		if err := os.WriteFile(staged[i], u.data, 0644); err != nil {
			return err
		}
	}
	for i, u := range updates {
		rel, _ := filepath.Rel(batchDir, u.target)
		if err := createGenerationInstallParents(batchDir, filepath.ToSlash(rel)); err != nil {
			return err
		}
		if info, err := os.Lstat(u.target); err == nil {
			if u.requireMissing || !info.Mode().IsRegular() {
				return fmt.Errorf("evidence already exists or is unsafe: %s", u.target)
			}
			backup := filepath.Join(staging, fmt.Sprintf("old-%03d", i))
			if err := os.Rename(u.target, backup); err != nil {
				return err
			}
			committed = append(committed, committedUpdate{u.target, backup})
			if err := os.Rename(staged[i], u.target); err != nil {
				return err
			}
		} else if os.IsNotExist(err) {
			if err := os.Link(staged[i], u.target); err != nil {
				return err
			}
			committed = append(committed, committedUpdate{target: u.target})
		} else {
			return err
		}
	}
	return nil
}
