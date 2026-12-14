package i18n

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

// An imported invocation is immutable evidence, not a ZIP to re-export with
// today's documentation/transport implementation. Its source-only task has no
// historical decoder: prove its exact sealed inputs in the current world.
// The public Bundle CURRENT verifier still requires canonical ZIP equality.
func checkImportedFreshSurfaceInputs(root string, m *RetranslationBatchManifest, archive []byte, current []generationBundleInput) error {
	gm, files, err := readGenerationBundle(archive)
	if err != nil {
		return err
	}
	var context generationContext
	if err := decodeStrictBundleJSON(files["generation-context.json"], &context); err != nil {
		return err
	}
	ids := make([]string, 0, len(m.Units))
	for _, r := range m.Units {
		ids = append(ids, r.UnitID)
	}
	if gm.TaskKind != surfaceFreshGenerationTask || gm.Locale != m.Locale || gm.BatchID != m.BatchID || gm.Attempt != 1 || gm.UnitKind != m.UnitKind || len(gm.ExpectedOutputs) != len(ids) || context.SchemaVersion != GenerationBundleSchemaVersion || context.Kind != "go-tour-i18n/generation-context" || !context.CurrentInputs || context.RevisionTransportCapable || context.FreshSurfaceRetry || context.TaskKind != gm.TaskKind || context.Locale != m.Locale || context.BatchID != m.BatchID || context.Attempt != 1 || context.UnitKind != m.UnitKind || !reflect.DeepEqual(context.UnitIDs, ids) {
		return fmt.Errorf("imported fresh Surface semantic task/scope mismatch")
	}
	manifest, err := readSnapshotReferencedFile(root, "data/retranslation-runs/"+m.Locale+"/"+m.BatchID+"/manifest.json")
	if err != nil || !bytes.Equal(manifest, files["formal/manifest.json"]) {
		return fmt.Errorf("imported fresh Surface manifest bytes changed")
	}
	glossary, err := readSnapshotReferencedFile(root, glossaryReviewGlossaryPath(m.Locale))
	if err != nil || !bytes.Equal(glossary, files["formal/glossary.yaml"]) {
		return fmt.Errorf("imported fresh Surface glossary changed")
	}
	for i, r := range m.Units {
		name := filepath.Base(r.InputPath)
		if gm.ExpectedOutputs[i] != (GenerationBundleExpectedOutput{UnitID: r.UnitID, BundlePath: "outputs/" + name, InstallPath: "raw-responses/" + name}) {
			return fmt.Errorf("imported fresh Surface output identity changed")
		}
		authority := files["formal/current-source-authority/"+r.UnitID+".txt"]
		if len(authority) != 65 || authority[64] != '\n' || !validSHA256(string(authority[:64])) {
			return fmt.Errorf("imported fresh Surface historical source authority invalid: %s", r.UnitID)
		}
		input, err := readSnapshotReferencedFile(root, "data/retranslation-runs/"+m.Locale+"/"+m.BatchID+"/"+r.InputPath)
		if err != nil || sum(input) != r.InputSHA256 || !bytes.Equal(input, files["formal/"+r.InputPath]) {
			return fmt.Errorf("imported fresh Surface protected source changed")
		}
	}
	for _, input := range current {
		// Executable/docs bytes describe the past invocation. Current source,
		// protector/validator identity and every sealed authority stay exact.
		if strings.HasPrefix(input.path, "authority/") {
			continue
		}
		if !bytes.Equal(input.data, files[input.path]) {
			return fmt.Errorf("imported fresh Surface current semantic authority changed: %s", input.path)
		}
	}
	for path := range files {
		if strings.HasPrefix(path, "formal/candidates/") || strings.HasPrefix(path, "formal/protected-candidates/") || strings.HasPrefix(path, "formal/historical-protected-candidates/") || strings.HasPrefix(path, "formal/surface-transport/") {
			return fmt.Errorf("imported fresh Surface contains a target editing baseline")
		}
	}
	return nil
}

// Dispatch only a sealed imported attempt, never a runtime flag or error text.
func importedFreshSurfaceRetry(root string, m *RetranslationBatchManifest, r RetranslationBatchUnit, attempt int, rawPath string, raw, validation []byte) (bool, string, error) {
	if r.RevisionFeedbackSource != "surface_review" {
		return false, "", nil
	}
	probe := GenerationBundleManifest{TaskKind: "translation-unit-retry", Attempt: attempt, ExpectedOutputs: []GenerationBundleExpectedOutput{{BundlePath: "outputs/" + filepath.Base(r.InputPath)}}}
	if _, err := os.Lstat(generationImportReceiptPath(filepath.Join(root, "data/retranslation-runs", m.Locale, m.BatchID), probe)); os.IsNotExist(err) {
		return false, "", nil
	} else if err != nil {
		return false, "", err
	}
	files, receipt, archive, err := whitespaceInvocation(root, m, r, attempt, rawPath, raw)
	if err != nil {
		return false, "", err
	}
	var context generationContext
	if err := decodeStrictBundleJSON(files["generation-context.json"], &context); err != nil {
		return false, "", err
	}
	if !context.FreshSurfaceRetry {
		return false, "", nil
	}
	origin, _, err := importedFreshSurfaceBundle(root, m)
	if err != nil {
		return false, "", err
	}
	if origin == nil || attempt < 2 || context.TaskKind != "translation-unit-retry" || context.Locale != m.Locale || context.BatchID != m.BatchID || context.Attempt != attempt || len(context.UnitIDs) != 1 || context.UnitIDs[0] != r.UnitID || len(files[attemptWhitespaceMember]) != 0 || !bytes.Equal(files["formal/retry/current-validation.json"], validation) {
		return false, "", fmt.Errorf("imported fresh Surface retry scope/previous validation mismatch")
	}
	var previous RetranslationValidation
	if err := decodeStrictBundleJSON(validation, &previous); err != nil {
		return false, "", err
	}
	if previous.Status != "validation_failed" || previous.Attempt+1 != attempt || previous.UnitID != r.UnitID || previous.CandidatePath != "candidates/"+filepath.Base(r.InputPath) {
		return false, "", fmt.Errorf("imported fresh Surface retry predecessor is not restored validation failure")
	}
	base := "data/retranslation-runs/" + m.Locale + "/" + m.BatchID + "/"
	candidate, err := readSnapshotReferencedFile(root, base+previous.CandidatePath)
	if err != nil || !bytes.Equal(candidate, files["formal/retry/fresh-evidence/candidate"+filepath.Ext(r.InputPath)]) {
		return false, "", fmt.Errorf("imported fresh Surface retry failed candidate audit changed")
	}
	return true, receipt.SHA256 + "/" + archive.SHA256, nil
}

// This opt-in branch never classifies an arbitrary error as admission and
// never calls a target editing/repair codec. It proves a genuine restored
// validation failure and freezes audit bytes; Generation receives source only.
func freshSurfaceRetryInputs(root string, c *Catalog, g *Glossary, m *RetranslationBatchManifest, r RetranslationBatchUnit, v *RetranslationValidation, validation, result []byte) ([]generationBundleInput, error) {
	base := "data/retranslation-runs/" + m.Locale + "/" + m.BatchID + "/"
	dir := filepath.Join(root, filepath.FromSlash(base))
	u, err := c.Unit(r.UnitID)
	if err != nil {
		return nil, err
	}
	if v.Status != "validation_failed" || v.Error == "" || v.CandidatePath != "candidates/"+filepath.Base(r.InputPath) {
		return nil, fmt.Errorf("fresh Surface retry requires restore PASS and current validation_failed")
	}
	if _, err := whitespaceValidation(root, u, m, r, validation); err != nil {
		return nil, err
	}
	for path, want := range map[string][]byte{base + "validation/" + strings.TrimSuffix(filepath.Base(r.InputPath), filepath.Ext(r.InputPath)) + ".json": validation, base + "result.json": result} {
		b, err := readSnapshotReferencedFile(root, path)
		if err != nil || !bytes.Equal(b, want) {
			return nil, fmt.Errorf("fresh Surface retry current evidence changed: %s", path)
		}
	}
	if _, err := verifyRetryBatchResult(dir, c, m, result, false); err != nil {
		return nil, err
	}
	flat, ext := strings.TrimSuffix(filepath.Base(r.InputPath), filepath.Ext(r.InputPath)), filepath.Ext(r.InputPath)
	retryDir := filepath.Join(dir, "retries", flat)
	if v.Attempt == 1 {
		entries, err := os.ReadDir(retryDir)
		if !os.IsNotExist(err) && (err != nil || len(entries) != 0) {
			return nil, fmt.Errorf("fresh Surface retry has discontinuous attempt history")
		}
	} else if err := validateRetryAttemptSequenceForExtension(retryDir, v.Attempt, v.Attempt, ext); err != nil {
		return nil, err
	}
	next := GenerationBundleManifest{TaskKind: "translation-unit-retry", Attempt: v.Attempt + 1, ExpectedOutputs: []GenerationBundleExpectedOutput{{UnitID: r.UnitID, BundlePath: "outputs/" + filepath.Base(r.InputPath)}}}
	for _, path := range []string{filepath.Join(retryDir, fmt.Sprintf("attempt-%03d%s", v.Attempt+1, ext)), generationImportReceiptPath(dir, next)} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			return nil, fmt.Errorf("fresh Surface retry output/provenance already exists")
		}
	}
	raw, err := readSnapshotReferencedFile(root, base+v.RawResponsePath)
	if err != nil {
		return nil, err
	}
	_, previousImport, _, err := whitespaceInvocation(root, m, r, v.Attempt, v.RawResponsePath, raw)
	if err != nil {
		return nil, err
	}
	p, err := prepareTranslationUnitInput(u, g)
	if err != nil {
		return nil, err
	}
	restored, failures := p.restore(string(raw))
	if len(failures) != 0 {
		return nil, fmt.Errorf("fresh Surface retry predecessor restore failed")
	}
	candidate := []byte(restored)
	if m.ArtifactEOF == retranslationArtifactEOFSingleLF {
		candidate = canonicalizeRetranslationArtifactEOF(candidate)
	}
	saved, err := readSnapshotReferencedFile(root, base+v.CandidatePath)
	if err != nil || !bytes.Equal(saved, candidate) {
		return nil, fmt.Errorf("fresh Surface retry restored candidate changed")
	}
	validationErr := validateRetranslationCandidateArtifact(candidate)
	if validationErr == nil {
		validationErr = ValidateTranslationUnitCandidate(root, c, u.ID, m.Locale, candidate)
	}
	if validationErr == nil {
		return nil, fmt.Errorf("fresh Surface retry candidate no longer fails current validation")
	}
	// Prefer an expressible existing transport. A failed probe is never the
	// authority: the explicit opt-in and independent proofs above/below are.
	if _, err := prepareWhitespaceRetry(root, c, m, r, v, validation, false); err == nil {
		return nil, fmt.Errorf("ordinary retry is available; fresh Surface retry is not required")
	}
	if _, err := prepareWhitespaceRetry(root, c, m, r, v, validation, true); err == nil {
		return nil, fmt.Errorf("protected-whitespace retry is available; fresh Surface retry is not required")
	}
	inputs := []generationBundleInput{{"formal/retry/fresh-evidence/candidate" + ext, base + v.CandidatePath, candidate}}
	for _, item := range []struct{ member, path string }{{"initial-import.json", base + "generation-imports/initial-manifest.json"}, {"previous-import.json", previousImport.Path}} {
		b, err := readSnapshotReferencedFile(root, item.path)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, generationBundleInput{"formal/retry/fresh-evidence/" + item.member, item.path, b})
	}
	implementation, err := readSnapshotReferencedFile(root, "internal/i18n/surface_fresh_retry.go")
	if err != nil {
		return nil, err
	}
	return append(inputs, generationBundleInput{"authority/internal/i18n/surface_fresh_retry.go", "internal/i18n/surface_fresh_retry.go", implementation}), nil
}
