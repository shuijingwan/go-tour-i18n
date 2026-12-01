package i18n

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
)

func verifyConsumedFreshAttempts(root string, c *Catalog, m *RetranslationBatchManifest, r RetranslationBatchUnit, u *TranslationUnit, v *validatedRetranslationCandidate, protected protectedTranslation, glossary []byte, originalInputs []generationBundleInput, observe func(string) ([]byte, error), archives map[string]string) error {
	base := filepath.Join(root, consumedFreshBatchPath)
	name := filepath.Base(r.InputPath)
	dir := "retries/" + strings.TrimSuffix(name, filepath.Ext(name))
	rawPath := "raw-responses/" + name
	raw, err := observe(consumedFreshBatchPath + rawPath)
	if err != nil {
		return err
	}
	_, initialRef, _, err := whitespaceInvocation(root, m, r, 1, rawPath, raw)
	if err != nil {
		return err
	}
	initial, err := observe(initialRef.Path)
	if err != nil || sum(initial) != initialRef.SHA256 {
		return fmt.Errorf("consumed Fresh Surface initial import changed")
	}
	priorImport := initial
	for attempt := 2; attempt <= v.attempt; attempt++ {
		oldRaw := raw
		oldValidation, err := observe(consumedFreshBatchPath + dir + fmt.Sprintf("/attempt-%03d-validation.json", attempt-1))
		if err != nil {
			return err
		}
		prior, err := whitespaceValidation(root, u, m, r, oldValidation)
		if err != nil || prior.Attempt != attempt-1 || prior.RawResponsePath != rawPath {
			return fmt.Errorf("consumed Fresh Surface retry previous validation mismatch: %s attempt %d: %v", r.UnitID, attempt, err)
		}
		rawPath = dir + fmt.Sprintf("/attempt-%03d%s", attempt, filepath.Ext(name))
		raw, err = observe(consumedFreshBatchPath + rawPath)
		if err != nil {
			return err
		}
		files, receipt, archive, err := whitespaceInvocation(root, m, r, attempt, rawPath, raw)
		if err != nil {
			return err
		}
		var ctx generationContext
		if err := decodeStrictBundleJSON(files["generation-context.json"], &ctx); err != nil || !ctx.CurrentInputs || ctx.RevisionTransportCapable || ctx.SchemaVersion != GenerationBundleSchemaVersion || ctx.Kind != "go-tour-i18n/generation-context" || ctx.Locale != m.Locale || ctx.BatchID != m.BatchID || ctx.TaskKind != "translation-unit-retry" || ctx.UnitKind != UnitKindPage || ctx.Attempt != attempt || !reflect.DeepEqual(ctx.UnitIDs, []string{r.UnitID}) {
			return fmt.Errorf("consumed Fresh Surface retry context changed: %s attempt %d", r.UnitID, attempt)
		}
		if !bytes.Equal(files["formal/glossary.yaml"], glossary) || !bytes.Equal(files["formal/retry/current-validation.json"], oldValidation) {
			return fmt.Errorf("consumed Fresh Surface retry glossary/validation changed: %s attempt %d", r.UnitID, attempt)
		}
		for _, input := range originalInputs {
			if !strings.HasPrefix(input.path, "authority/") && !bytes.Equal(files[input.path], input.data) {
				return fmt.Errorf("consumed Fresh Surface retry input changed: %s attempt %d: %s", r.UnitID, attempt, input.path)
			}
		}
		result, err := verifyRetryBatchResult(base, c, m, files["formal/retry/result.json"], true)
		if err != nil {
			return fmt.Errorf("consumed Fresh Surface retry result: %w", err)
		}
		for _, item := range result.Units {
			if item.UnitID == r.UnitID && (item.Status != prior.Status || item.CandidatePath != prior.CandidatePath || item.Error != prior.Error) {
				return fmt.Errorf("consumed Fresh Surface prior result mismatch: %s attempt %d", r.UnitID, attempt)
			}
		}
		if ctx.FreshSurfaceRetry {
			// A failed legacy validation omitted candidate_sha256. Prove the
			// frozen candidate by restoring the exact predecessor response.
			restored, failures := protected.restore(string(oldRaw))
			candidate := files["formal/retry/fresh-evidence/candidate"+filepath.Ext(name)]
			if prior.Status != "validation_failed" || len(failures) != 0 ||
				(!bytes.Equal(candidate, []byte(restored)) && !bytes.Equal(candidate, canonicalizeRetranslationArtifactEOF([]byte(restored)))) ||
				(prior.CandidateSHA256 != "" && prior.CandidateSHA256 != sum(candidate)) ||
				!bytes.Equal(files["formal/retry/fresh-evidence/initial-import.json"], initial) ||
				!bytes.Equal(files["formal/retry/fresh-evidence/previous-import.json"], priorImport) {
				return fmt.Errorf("consumed Fresh Surface source-only retry evidence mismatch: %s attempt %d", r.UnitID, attempt)
			}
		} else if !bytes.Equal(files["formal/retry/predecessor-import.json"], priorImport) || !bytes.Equal(files["formal/retry/predecessor-response"+filepath.Ext(name)], oldRaw) {
			return fmt.Errorf("consumed Fresh Surface retry previous response mismatch: %s attempt %d", r.UnitID, attempt)
		}
		priorImport, err = observe(receipt.Path)
		if err != nil || sum(priorImport) != receipt.SHA256 {
			return fmt.Errorf("consumed Fresh Surface retry import receipt changed: %s", receipt.Path)
		}
		b, err := observe(archive.Path)
		if err != nil || sum(b) != archive.SHA256 || archives[archive.Path] != "" {
			return fmt.Errorf("consumed Fresh Surface retry archive missing, changed or reused: %s", archive.Path)
		}
		archives[archive.Path] = archive.SHA256
	}
	if v.validation == nil || rawPath != v.validation.RawResponsePath {
		return fmt.Errorf("consumed Fresh Surface final attempt mismatch: %s", r.UnitID)
	}
	return nil
}

func checkConsumedFreshAttemptInventory(root string, p *consumedFreshAuthorityReceipt) error {
	batchDir := filepath.Join(root, consumedFreshBatchPath)
	if err := ensureNoGenerationImportPending(batchDir); err != nil {
		return err
	}
	dir := filepath.Join(batchDir, "generation-imports")
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != len(p.Archives) {
		return fmt.Errorf("consumed Fresh Surface import receipt exact-set changed: %v", err)
	}
	paths := map[string]bool{}
	for _, ref := range p.References {
		if strings.HasPrefix(ref.Path, consumedFreshBatchPath+"generation-imports/") {
			paths[filepath.Base(ref.Path)] = true
		}
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !paths[entry.Name()] {
			return fmt.Errorf("consumed Fresh Surface unexpected import entry: %s", entry.Name())
		}
	}
	for _, proof := range p.Units {
		u := proof.Selection
		retry := filepath.Join(batchDir, "retries", u.UnitID)
		if u.Attempt == 1 {
			if entries, err := os.ReadDir(retry); !os.IsNotExist(err) && (err != nil || len(entries) != 0) {
				return fmt.Errorf("consumed Fresh Surface attempt inventory changed: %s", u.UnitID)
			}
		} else if err := validateRetryAttemptSequenceForExtension(retry, u.Attempt, u.Attempt, ".article"); err != nil {
			return err
		}
	}
	return nil
}

func prepareConsumedFreshSnapshotContinuation(root string, current *Catalog, locale string, latest *latestRetranslationUnits, p *consumedFreshAuthorityReceipt, ref GlossaryArchiveReference) (*consumedFreshPrepared, *GlossaryArchiveReference, error) {
	_, scope, err := snapshotPackageCatalog(current, p.Package.ID)
	if err != nil || len(latest.selectedByID) != len(p.Package.UnitIDs) || scope.AuthoritySHA256 != p.Package.AuthoritySHA256 ||
		scope.ScopeIdentitySHA256 != p.Package.ScopeIdentitySHA256 || !slices.Equal(scope.UnitIDs, p.Package.UnitIDs) {
		return nil, nil, fmt.Errorf("consumed Fresh Surface continuation requires the complete registered package")
	}
	priorBytes, prior, err := readConsumedFreshReviewedSnapshot(root, p, ref)
	if err != nil {
		return nil, nil, err
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		return nil, nil, err
	}
	outputs := map[string]protectedTranslation{}
	for _, proof := range p.Units {
		id := proof.Selection.UnitID
		choice, ok := latest.selectedByID[id]
		if !ok || choice.machine != nil || choice.result.Status != "passed" {
			return nil, nil, fmt.Errorf("consumed Fresh Surface continuation lacks a passed selection: %s", id)
		}
		if choice.batchID != p.BatchID {
			continue
		}
		if consumedFreshBatchPath+choice.result.CandidatePath != proof.Selection.CandidatePath ||
			consumedFreshBatchPath+choice.result.ValidationPath != proof.Selection.ValidationPath {
			return nil, nil, fmt.Errorf("consumed Fresh Surface retained selection changed: %s", id)
		}
		unit, err := current.Unit(id)
		if err != nil {
			return nil, nil, err
		}
		output, err := prepareTranslationUnitInput(unit, g)
		if err != nil {
			return nil, nil, err
		}
		input := []byte(output.Text)
		if choice.artifactEOF == retranslationArtifactEOFSingleLF {
			input = canonicalizeRetranslationArtifactEOF(input)
		}
		if sum(input) != proof.ProtectedInput.SHA256 || len(output.Tokens) != choice.manifest.ProtectedTokenCount {
			return nil, nil, fmt.Errorf("consumed Fresh Surface retained protected input changed: %s", id)
		}
		outputs[id] = output
	}
	if len(outputs) == 0 {
		return nil, nil, fmt.Errorf("consumed Fresh Surface continuation exact-set changed")
	}
	refs, err := consumedFreshHistoricalReferences(p)
	if err != nil {
		return nil, nil, err
	}
	if len(outputs) == len(p.Units) {
		qc, qcRef, err := consumedFreshReviewedResults(root, p.Locale, prior, priorBytes)
		if err != nil {
			return nil, nil, err
		}
		if len(qc.Results) == 0 {
			return nil, nil, fmt.Errorf("consumed Fresh Surface continuation lacks Independent QC results")
		}
		refs = append(refs, qcRef, GlossaryArchiveReference{
			Path: filepath.ToSlash(qualityCheckSnapshotManifestPath("", p.Locale, prior.SnapshotID)), SHA256: sum(priorBytes),
		})
	}
	return &consumedFreshPrepared{proof: p, outputs: outputs, verifiedRoot: root, verifiedRef: ref, check: func() error {
		if _, err := readCompatibilityReference(root, ref); err != nil {
			return err
		}
		if err := checkConsumedFreshAttemptInventory(root, p); err != nil {
			return err
		}
		return checkFrozenRepresentationReferences(root, refs)
	}}, &ref, nil
}

func readConsumedFreshReviewedSnapshot(root string, p *consumedFreshAuthorityReceipt, receipt GlossaryArchiveReference) ([]byte, *QualityCheckSnapshotManifest, error) {
	path := filepath.ToSlash(qualityCheckSnapshotManifestPath("", p.Locale, consumedFreshReviewed))
	b, err := readSnapshotReferencedFile(root, path)
	if err != nil {
		return nil, nil, err
	}
	prior, _, err := decodeQualityCheckSnapshot(root, p.Locale, consumedFreshReviewed, b, false, nil, nil)
	if err != nil {
		return nil, nil, err
	}
	if prior.ConsumedFreshSurfaceAuthority == nil || *prior.ConsumedFreshSurfaceAuthority != receipt {
		return nil, nil, fmt.Errorf("consumed Fresh Surface continuation differs from the reviewed original Snapshot/receipt")
	}
	return b, prior, nil
}

func consumedFreshReviewedResults(root, locale string, prior *QualityCheckSnapshotManifest, priorBytes []byte) (*QualityCheckResults, GlossaryArchiveReference, error) {
	qcPath := filepath.ToSlash(qualityCheckResultsPath("", locale, prior.SnapshotID))
	qcBytes, err := readSnapshotReferencedFile(root, qcPath)
	if err != nil {
		return nil, GlossaryArchiveReference{}, err
	}
	qc, err := readOriginalQualityCheckResults(root, locale, prior)
	if err != nil || qc == nil || qc.Rubric != TranslationQualityRubric || strings.TrimSpace(qc.ReviewerSession) == "" {
		return nil, GlossaryArchiveReference{}, fmt.Errorf("consumed Fresh Surface continuation requires original independent QC: %v", err)
	}
	var observed QualityCheckResults
	if err := decodeStrictBundleJSON(qcBytes, &observed); err != nil || !reflect.DeepEqual(&observed, qc) || qc.SnapshotManifestSHA256 != sum(priorBytes) {
		return nil, GlossaryArchiveReference{}, fmt.Errorf("consumed Fresh Surface original Independent QC evidence changed")
	}
	return qc, GlossaryArchiveReference{Path: qcPath, SHA256: sum(qcBytes)}, nil
}
