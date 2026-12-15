package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

// An existing Bundle task, not a package authorization or a recovery receipt.
// The imported archive preserves this source-only semantic task permanently.
const surfaceFreshGenerationTask = "translation-unit-surface-fresh-generation"

func requireUnconsumedFreshSurfaceBatch(dir string) error {
	if err := ensureNoGenerationImportPending(dir); err != nil {
		return err
	}
	for _, name := range []string{"generation-imports", "raw-responses", "candidates", "validation", "result.json", "retries"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			return fmt.Errorf("fresh Surface Generation requires a completely unconsumed batch: %s", name)
		}
	}
	return nil
}

// Validate the sealed reopen and current source inputs, never a historical
// response decoder or target-language editing template. Historical A remains
// audit evidence only; every generated candidate requires independent QC.
func freshSurfaceGenerationInputs(root string, c *Catalog, m *RetranslationBatchManifest) ([]generationBundleInput, error) {
	inputs, err := freshSurfaceSemanticInputs(root, c, m)
	if err != nil {
		return nil, err
	}
	for _, record := range m.Units {
		u, err := c.Unit(record.UnitID)
		if err != nil {
			return nil, err
		}
		authority, err := currentTranslationAuthority(root, u, m.Locale)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, generationBundleInput{"formal/current-source-authority/" + u.ID + ".txt", "", []byte(authority + "\n")})
	}
	implementation, err := readSnapshotReferencedFile(root, "internal/i18n/surface_fresh_generation.go")
	if err != nil {
		return nil, err
	}
	inputs = append(inputs, generationBundleInput{"authority/internal/i18n/surface_fresh_generation.go", "internal/i18n/surface_fresh_generation.go", implementation})
	sort.Slice(inputs, func(i, j int) bool { return inputs[i].path < inputs[j].path })
	return inputs, nil
}

// The consumed path shares the live source, glossary and reopen checks.
// Implementation fingerprints belong to the invocation that exported them.
func freshSurfaceSemanticInputs(root string, c *Catalog, m *RetranslationBatchManifest) ([]generationBundleInput, error) {
	return freshSurfaceSemanticInputsInWorld(root, c, m, false)
}

func freshSurfaceSemanticInputsInWorld(root string, c *Catalog, m *RetranslationBatchManifest, historicalNative bool) ([]generationBundleInput, error) {
	pkg, _, _, ordered, err := translationAuthorizationScope(c)
	if err != nil {
		return nil, err
	}
	members := map[string]bool{}
	for _, u := range ordered {
		members[u.ID] = true
	}
	for _, r := range m.Units {
		if !members[r.UnitID] {
			return nil, fmt.Errorf("fresh Surface Unit outside current complete package")
		}
	}
	if len(m.Units) == 0 || m.TransportRecovery != nil {
		return nil, fmt.Errorf("exact Surface fresh Generation batch required")
	}
	first := m.Units[0]
	if first.RevisionFeedbackSource != "surface_review" || first.RevisionAuthorizationID == "" {
		return nil, fmt.Errorf("fresh Generation requires a sealed Surface reopen")
	}
	checked, err := verifyQualityCheckSurfaceReopenInWorld(root, c, m.Locale, first.RevisionAuthorizationID, false, historicalNative && pkg == tourNativeTranslationPackage && len(c.TranslationScope) == 0)
	if err != nil {
		return nil, err
	}
	r := checked.receipt
	if r.ReplacementContext != nil || r.AuthoritySource != "" || r.UnitCount != len(m.Units) || r.PreviousSnapshotID != first.PreviousSnapshotID {
		return nil, fmt.Errorf("fresh Surface Generation exact reopen mismatch")
	}
	// Native Tour uses the verified legacy Markdown reopen and its complete
	// current finalized predecessor, not a registered Integrated authority.
	// Preview/replacement and foreign scopes cannot enter this admission.
	var surfaceRefs []GlossaryArchiveReference
	if r.IntegratedAuthority != nil {
		surfaceRefs = surfaceAuthorityReferences(r.IntegratedAuthority)
	} else {
		if pkg != tourNativeTranslationPackage || len(c.TranslationScope) != 0 || r.PreviewFailure != nil || r.CurrentValidation != nil || r.SameUnitBridge != nil || r.SurfaceReviewPath == "" || !validSHA256(r.SurfaceReviewSHA256) {
			return nil, fmt.Errorf("fresh Surface Generation requires exact native Tour Markdown or integrated reopen")
		}
		for _, u := range ordered {
			if u.Adapter != nil {
				return nil, fmt.Errorf("fresh Surface native Tour scope contains foreign adapter")
			}
		}
		surfaceRefs = []GlossaryArchiveReference{{Path: r.SurfaceReviewPath, SHA256: r.SurfaceReviewSHA256}}
	}
	if err := RequireNewLanguageGlossaryReview(root, m.Locale); err != nil {
		return nil, err
	}
	review, err := RequireUnifiedGlossaryReview(root, m.Locale)
	if err != nil {
		return nil, err
	}
	g, err := LoadGlossary(root, m.Locale)
	if err != nil {
		return nil, err
	}
	base := "data/retranslation-runs/" + m.Locale + "/" + m.BatchID + "/"
	reopenPath := "data/quality-check-reopens/" + m.Locale + "/" + r.ReopenID + ".json"
	refs := append(surfaceRefs,
		GlossaryArchiveReference{Path: reopenPath},
		GlossaryArchiveReference{Path: r.PreviousFinalizationPath, SHA256: r.PreviousFinalizationSHA256},
		GlossaryArchiveReference{Path: "data/quality-check-snapshots/" + m.Locale + "/" + r.PreviousSnapshotID + "/manifest.json"},
		GlossaryArchiveReference{Path: review.Path, SHA256: review.SHA256})
	inputs := []generationBundleInput{}
	seen := map[string]bool{}
	for _, record := range m.Units {
		if seen[record.UnitID] {
			return nil, fmt.Errorf("duplicate fresh Surface Unit")
		}
		seen[record.UnitID] = true
		var old *QualityCheckSurfaceReopenUnit
		for i := range r.Units {
			if r.Units[i].UnitID == record.UnitID {
				old = &r.Units[i]
				break
			}
		}
		if old == nil || old.Replacement != nil || record.RepresentationBridge != nil || record.RevisionFeedbackSource != "surface_review" || record.RevisionAuthorizationID != r.ReopenID || record.PreviousSnapshotID != r.PreviousSnapshotID || record.PreviousFinding != r.findingForUnit(record.UnitID) || record.PreviousReviewPath != r.SurfaceReviewPath || record.PreviousReviewSHA256 != r.SurfaceReviewSHA256 || record.PreviousRating != "A" || record.PreviousReviewDecision != "reopened" || record.PreviousReviewSummary != r.ReopenID {
			return nil, fmt.Errorf("fresh Surface Generation exact Unit/finding/reopen mismatch")
		}
		u, err := c.Unit(record.UnitID)
		if err != nil {
			return nil, err
		}
		if u.Kind != record.UnitKind || u.SourcePath != record.SourcePath || u.SourceSHA256 != record.SourceSHA256 || old.Snapshot.UnitID != u.ID || old.Snapshot.UnitKind != u.Kind || old.Snapshot.SourcePath != u.SourcePath || old.Snapshot.SourceSHA256 != u.SourceSHA256 {
			return nil, fmt.Errorf("fresh Surface current source identity mismatch")
		}
		disk, err := readSnapshotReferencedFile(root, u.SourcePath)
		if err != nil || validateSnapshotSourceIdentity(c, u, disk) != nil {
			return nil, fmt.Errorf("fresh Surface physical source changed")
		}
		p, err := prepareTranslationUnitInput(u, g)
		if err != nil {
			return nil, err
		}
		input := []byte(p.Text)
		if m.ArtifactEOF == retranslationArtifactEOFSingleLF {
			input = canonicalizeRetranslationArtifactEOF(input)
		}
		saved, err := readSnapshotReferencedFile(root, base+record.InputPath)
		if err != nil || !bytes.Equal(input, saved) || sum(saved) != record.InputSHA256 || len(p.Tokens) != record.ProtectedTokenCount {
			return nil, fmt.Errorf("fresh Surface frozen protected input changed")
		}
	}
	paths := map[string]string{}
	for _, ref := range refs {
		b, err := readSnapshotReferencedFile(root, ref.Path)
		if err != nil || (ref.SHA256 != "" && sum(b) != ref.SHA256) {
			return nil, fmt.Errorf("fresh Surface authority reference changed: %s", ref.Path)
		}
		if _, ok := paths[ref.Path]; ok {
			continue
		}
		paths[ref.Path] = sum(b)
		// Path-based member names retain every authority reference even if two
		// independently required files happen to contain identical bytes.
		inputs = append(inputs, generationBundleInput{"formal/surface-authority/" + ref.Path, ref.Path, b})
	}
	return inputs, nil
}

// Absence is not admission. Only an exact initial import receipt + archive
// selects source-only decoding in process, retry and Snapshot consumers.
func importedFreshSurfaceBundle(root string, m *RetranslationBatchManifest) ([]byte, []GlossaryArchiveReference, error) {
	if len(m.Units) == 0 || m.Units[0].RevisionFeedbackSource != "surface_review" {
		return nil, nil, nil
	}
	base := "data/retranslation-runs/" + m.Locale + "/" + m.BatchID + "/"
	path := base + "generation-imports/initial-manifest.json"
	b, err := readCompatibilityFile(root, path)
	if os.IsNotExist(err) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	var receipt GenerationResultBundleManifest
	if err := decodeStrictBundleJSON(b, &receipt); err != nil {
		return nil, nil, err
	}
	if receipt.TaskKind != surfaceFreshGenerationTask {
		return nil, nil, nil
	}
	canonical, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil || !bytes.Equal(b, append(canonical, '\n')) {
		return nil, nil, fmt.Errorf("non-canonical fresh Surface import receipt")
	}
	if !validSHA256(receipt.GenerationBundleSHA256) {
		return nil, nil, fmt.Errorf("fresh Surface import archive identity invalid")
	}
	archivePath := importedGenerationArchive(m.Locale, receipt.GenerationBundleSHA256)
	archive, err := readSnapshotReferencedFile(root, archivePath)
	if err != nil {
		return nil, nil, err
	}
	gm, files, err := readGenerationBundle(archive)
	if err != nil {
		return nil, nil, err
	}
	if err := checkImportedGenerationIdentity(receipt, gm, archive, files); err != nil {
		return nil, nil, err
	}
	if gm.TaskKind != surfaceFreshGenerationTask || gm.Attempt != 1 || gm.BatchID != m.BatchID || gm.Locale != m.Locale {
		return nil, nil, fmt.Errorf("fresh Surface imported task mismatch")
	}
	var original RetranslationBatchManifest
	if err := decodeStrictBundleJSON(files["formal/manifest.json"], &original); err != nil || !reflect.DeepEqual(&original, m) {
		return nil, nil, fmt.Errorf("fresh Surface imported batch changed")
	}
	refs := []GlossaryArchiveReference{{Path: path, SHA256: sum(b)}, {Path: archivePath, SHA256: sum(archive)}}
	for _, expected := range gm.ExpectedOutputs {
		found := false
		for _, out := range receipt.Outputs {
			if out.BundlePath != expected.BundlePath {
				continue
			}
			if found || validateGenerationInstallPath(expected.InstallPath) != nil {
				return nil, nil, fmt.Errorf("fresh Surface output provenance invalid")
			}
			found = true
			raw, err := readSnapshotReferencedFile(root, base+expected.InstallPath)
			if err != nil || sum(raw) != out.SHA256 || int64(len(raw)) != out.Size {
				return nil, nil, fmt.Errorf("fresh Surface imported raw changed")
			}
			refs = append(refs, GlossaryArchiveReference{Path: base + expected.InstallPath, SHA256: sum(raw)})
		}
		if !found {
			return nil, nil, fmt.Errorf("fresh Surface imported output missing")
		}
	}
	return archive, refs, nil
}

func prepareFreshSurfaceOutputContext(root string, c *Catalog, g *Glossary, m *RetranslationBatchManifest, snapshot bool) (map[string]protectedTranslation, func() error, error) {
	archive, refs, err := importedFreshSurfaceBundle(root, m)
	if err != nil || archive == nil {
		return nil, nil, err
	}
	readInputs := freshSurfaceGenerationInputs
	// The caller's operation selects the proof. Do not turn a first Process
	// or an actual Retry into a historical admission. Only a completed
	// attempt-one batch may use the source-only semantic proof here; the
	// ordinary selected-candidate validator still checks exact restoration
	// and active validation for each selected Unit.
	var processedRefs []GlossaryArchiveReference
	authorities := map[string]string{}
	if snapshot {
		processedRefs, err = freshSurfacePassedInitialReferences(root, m)
		if err != nil {
			return nil, nil, err
		}
		if len(processedRefs) != 0 {
			readInputs = freshSurfaceSemanticInputs
			for _, r := range m.Units {
				u, err := c.Unit(r.UnitID)
				if err != nil {
					return nil, nil, err
				}
				authority, err := currentTranslationAuthority(root, u, m.Locale)
				if err != nil {
					return nil, nil, err
				}
				authorities[r.UnitID] = authority
			}
		}
	}
	inputs, err := readInputs(root, c, m)
	if err != nil {
		return nil, nil, err
	}
	if err := checkImportedFreshSurfaceInputs(root, m, archive, inputs); err != nil {
		return nil, nil, err
	}
	currentGlossary, err := LoadGlossary(root, m.Locale)
	if err != nil || !reflect.DeepEqual(g, currentGlossary) {
		return nil, nil, fmt.Errorf("fresh Surface process glossary changed")
	}
	outputs := map[string]protectedTranslation{}
	for _, r := range m.Units {
		u, err := c.Unit(r.UnitID)
		if err != nil {
			return nil, nil, err
		}
		p, err := prepareTranslationUnitInput(u, g)
		if err != nil {
			return nil, nil, err
		}
		outputs[r.UnitID] = p
	}
	return outputs, func() error {
		got, freshRefs, err := importedFreshSurfaceBundle(root, m)
		if err != nil || !bytes.Equal(archive, got) || !reflect.DeepEqual(refs, freshRefs) {
			return fmt.Errorf("fresh Surface import changed: %v", err)
		}
		if err := ensureNoGenerationImportPending(filepath.Join(root, "data/retranslation-runs", m.Locale, m.BatchID)); err != nil {
			return err
		}
		if err := checkFrozenRepresentationReferences(root, processedRefs); err != nil {
			return err
		}
		for id, identity := range authorities {
			u, err := c.Unit(id)
			if err != nil {
				return err
			}
			got, err := currentTranslationAuthority(root, u, m.Locale)
			if err != nil || got != identity {
				return fmt.Errorf("fresh Surface active validator authority changed: %s", id)
			}
		}
		fresh, err := readInputs(root, c, m)
		if err != nil || !reflect.DeepEqual(inputs, fresh) {
			return fmt.Errorf("fresh Surface current inputs changed: %v", err)
		}
		return checkImportedFreshSurfaceInputs(root, m, archive, fresh)
	}, nil
}

// Observe the existing completed batch evidence, not a new receipt. Missing
// or malformed records fail; other attempts keep their existing strict path.
func freshSurfacePassedInitialReferences(root string, m *RetranslationBatchManifest) ([]GlossaryArchiveReference, error) {
	base := "data/retranslation-runs/" + m.Locale + "/" + m.BatchID + "/"
	b, err := readCompatibilityFile(root, base+"result.json")
	if err != nil {
		return nil, err
	}
	result, err := decodeRetranslationProcessResult(b)
	if err != nil || result.SchemaVersion != retranslationProcessSchemaVersion || result.Locale != m.Locale || result.BatchID != m.BatchID || result.UnitCount != len(m.Units) || len(result.Units) != len(m.Units) {
		return nil, fmt.Errorf("fresh Surface processed result identity mismatch")
	}
	refs := []GlossaryArchiveReference{{Path: base + "result.json", SHA256: sum(b)}}
	for i, r := range m.Units {
		row := result.Units[i]
		if row.UnitID != r.UnitID || row.UnitKind != r.UnitKind {
			return nil, fmt.Errorf("fresh Surface processed Unit identity mismatch: %s", r.UnitID)
		}
		if row.Status != "passed" {
			return nil, nil
		}
		name := strings.TrimSuffix(filepath.Base(r.InputPath), filepath.Ext(r.InputPath))
		if row.ValidationPath != "validation/"+name+".json" {
			return nil, fmt.Errorf("fresh Surface processed validation path mismatch: %s", r.UnitID)
		}
		vb, err := readCompatibilityFile(root, base+row.ValidationPath)
		if err != nil {
			return nil, err
		}
		v, err := decodeRetranslationValidation(vb, &TranslationUnit{ID: r.UnitID, Kind: r.UnitKind, SourceSHA256: r.SourceSHA256})
		if err != nil || v.BatchID != m.BatchID || v.Locale != m.Locale || v.UnitID != r.UnitID || v.UnitKind != r.UnitKind || v.SourceSHA256 != r.SourceSHA256 || v.InputPath != r.InputPath || v.Status != row.Status || v.CandidatePath != row.CandidatePath {
			return nil, fmt.Errorf("fresh Surface processed validation identity mismatch: %s", r.UnitID)
		}
		if v.Attempt != 1 {
			return nil, nil
		}
		if v.RawResponsePath != "raw-responses/"+filepath.Base(r.InputPath) || !validSHA256(v.CandidateSHA256) {
			return nil, fmt.Errorf("fresh Surface processed initial response identity mismatch: %s", r.UnitID)
		}
		refs = append(refs, GlossaryArchiveReference{Path: base + row.ValidationPath, SHA256: sum(vb)})
	}
	return refs, nil
}

func verifyImportedFreshSurfaceInvocation(root string, c *Catalog, locale string, choice selectedRetranslationUnit, v *validatedRetranslationCandidate, m *RetranslationBatchManifest) ([]GlossaryArchiveReference, error) {
	archive, _, err := importedFreshSurfaceBundle(root, m)
	if err != nil {
		return nil, err
	}
	if archive == nil {
		return nil, fmt.Errorf("fresh Surface imported invocation required")
	}
	readInputs := freshSurfaceGenerationInputs
	if v.attempt == 1 && v.validation != nil && v.validation.Status == "passed" {
		refs, err := freshSurfacePassedInitialReferences(root, m)
		if err != nil {
			return nil, err
		}
		if len(refs) != 0 {
			readInputs = freshSurfaceSemanticInputs
		}
	}
	inputs, err := readInputs(root, c, m)
	if err != nil {
		return nil, err
	}
	if err := checkImportedFreshSurfaceInputs(root, m, archive, inputs); err != nil {
		return nil, err
	}
	semantic := make([]generationBundleInput, 0, len(inputs))
	for _, input := range inputs {
		if !strings.HasPrefix(input.path, "authority/") {
			semantic = append(semantic, input)
		}
	}
	return verifyImportedRevisionInvocationSnapshotInputs(root, c, locale, choice, v, m, semantic, nil)
}
