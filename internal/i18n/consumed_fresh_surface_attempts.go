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
	if err != nil || len(latest.selectedByID) != len(p.Package.UnitIDs) {
		return nil, nil, fmt.Errorf("consumed Fresh Surface continuation requires the complete registered package")
	}
	changed, err := consumedFreshReplacementIndex(scope, p)
	if err != nil {
		return nil, nil, err
	}
	priorBytes, prior, err := readConsumedFreshReviewedSnapshot(root, current, p, ref)
	if err != nil {
		return nil, nil, err
	}
	prepared := &consumedFreshPrepared{proof: p, verifiedRoot: root, verifiedRef: ref}
	if changed >= 0 {
		id := scope.UnitIDs[changed]
		u, err := current.Unit(id)
		choice := latest.selectedByID[id]
		old := prior.Units[changed]
		if err != nil || u.Kind != old.UnitKind || u.SourcePath != old.SourcePath || u.SourceSHA256 != old.SourceSHA256 ||
			!selectedRetranslationIdentityMatches(u, choice) || choice.machine != nil || choice.result.Status != "passed" {
			return nil, nil, fmt.Errorf("consumed Fresh Surface continuation lacks exact QC representation selection: %s", id)
		}
		validation, err := readPromotionValidation(choice.batchDir, choice.batchID, locale, choice.manifest, choice.result)
		if err != nil {
			return nil, nil, err
		}
		base := "data/retranslation-runs/" + locale + "/" + choice.batchID + "/"
		v, err := successorReference(root, base+choice.result.ValidationPath)
		if err != nil {
			return nil, nil, err
		}
		scope.AuthorityReferences = p.Package.AuthorityReferences
		selected := *prior
		selected.SnapshotID, selected.ContentPackage = "", scope
		selected.Units = slices.Clone(prior.Units)
		selected.Units[changed] = QualityCheckSnapshotUnit{Index: old.Index, UnitID: id, UnitKind: u.Kind,
			SourcePath: u.SourcePath, SourceSHA256: u.SourceSHA256, SelectedBatchID: choice.batchID, Attempt: validation.Attempt,
			CandidatePath: base + choice.result.CandidatePath, CandidateSHA256: validation.CandidateSHA256, ValidationPath: v.Path, ValidationSHA256: v.SHA256}
		_, reopen, refs, err := consumedFreshRepresentationSuccessor(root, current, &selected, p, changed)
		if err != nil {
			return nil, nil, err
		}
		owner := *current
		owner.CandidateSnapshotConsumedFresh = prepared
		history, verified, err := surfaceRevisionCatalog(root, &owner, locale, reopen.ReopenID)
		if err != nil {
			return nil, nil, err
		}
		if !reflect.DeepEqual(verified, reopen) {
			return nil, nil, fmt.Errorf("consumed Fresh Surface continuation reopen does not bind changed membership")
		}
		_, binding, err := snapshotPackageCatalog(history, p.Package.ID)
		if err != nil || !slices.Equal(binding.UnitIDs, p.Package.UnitIDs) {
			return nil, nil, fmt.Errorf("consumed Fresh Surface reopen does not restore the complete predecessor package")
		}
		prepared.predecessor = history
		prepared.predecessorRefs = refs
		if err := checkFrozenRepresentationReferences(root, prepared.predecessorRefs); err != nil {
			return nil, nil, err
		}
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		return nil, nil, err
	}
	outputs := map[string]protectedTranslation{}
	for _, proof := range p.Units {
		id := proof.Selection.UnitID
		if changed >= 0 && id == p.Package.UnitIDs[changed] {
			// The successor is validated with its own active decoder. The
			// original selection remains bound by the reviewed receipt.
			continue
		}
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
	prepared.outputs = outputs
	refs = append(refs, prepared.predecessorRefs...)
	prepared.check = func() error {
		if _, err := readCompatibilityReference(root, ref); err != nil {
			return err
		}
		if err := checkConsumedFreshAttemptInventory(root, p); err != nil {
			return err
		}
		return checkFrozenRepresentationReferences(root, refs)
	}
	return prepared, &ref, nil
}

// This continuation admits one representation revision of a consumed slot.
// Package authority, ordered source scope, and cardinality stay exact. The
// changed slot still requires the installed reopen and invocation proof.
func consumedFreshReplacementIndex(scope *QualityCheckSnapshotPackage, p *consumedFreshAuthorityReceipt) (int, error) {
	if scope == nil || scope.ID != p.Package.ID || scope.AuthoritySHA256 != p.Package.AuthoritySHA256 ||
		scope.ScopeIdentitySHA256 != p.Package.ScopeIdentitySHA256 || len(scope.UnitIDs) != 51 || len(p.Package.UnitIDs) != 51 {
		return -1, fmt.Errorf("consumed Fresh Surface continuation requires the complete registered package")
	}
	changed := -1
	for i, id := range scope.UnitIDs {
		if id == p.Package.UnitIDs[i] {
			continue
		}
		if changed >= 0 || slices.Contains(p.Package.UnitIDs, id) {
			return -1, fmt.Errorf("consumed Fresh Surface continuation ordered membership changed")
		}
		for _, original := range p.Units {
			if original.Selection.UnitID == p.Package.UnitIDs[i] {
				changed = i
				break
			}
		}
		if changed < 0 {
			return -1, fmt.Errorf("consumed Fresh Surface continuation changed an unrelated Unit")
		}
	}
	return changed, nil
}

// A same-Unit revision links to its predecessor through the manifest bytes
// frozen in its original Generation import. Follow that selection until the
// representation edge, without asking ordinary descendants to own a reopen.
func consumedFreshRepresentationOrigin(root string, s *QualityCheckSnapshotManifest, index int) (*QualityCheckSnapshotManifest, *snapshotUnitRepositoryEvidence, []GlossaryArchiveReference, error) {
	var refs []GlossaryArchiveReference
	seen := map[string]bool{}
	for {
		if seen[s.SnapshotID] {
			return nil, nil, nil, fmt.Errorf("consumed Fresh Surface ordinary revision lineage cycle")
		}
		seen[s.SnapshotID] = true
		selected := s.Units[index]
		e, err := readOrdinarySnapshotUnitRepositoryEvidence(root, s.Locale, selected)
		if err != nil {
			return nil, nil, nil, err
		}
		r := e.record
		if r.RevisionFeedbackSource != "quality_check" {
			return s, e, refs, nil
		}
		if validateSnapshotID(r.PreviousSnapshotID) != nil || r.RevisionAuthorizationID != "" || r.GenerationOrigin != nil ||
			selected.RepresentationReconciliation != nil || e.validation.CandidateSHA256 != selected.CandidateSHA256 {
			return nil, nil, nil, fmt.Errorf("consumed Fresh Surface ordinary revision identity mismatch: %s", selected.UnitID)
		}
		if err := ensureNoGenerationImportPending(e.batchDir); err != nil {
			return nil, nil, nil, err
		}
		m, err := readRetranslationProcessManifest(e.batchDir, s.Locale, selected.SelectedBatchID)
		if err != nil || m.TransportRecovery != nil {
			return nil, nil, nil, fmt.Errorf("consumed Fresh Surface ordinary revision batch mismatch: %v", err)
		}
		name := filepath.Base(r.InputPath)
		base := "data/retranslation-runs/" + s.Locale + "/" + selected.SelectedBatchID + "/"
		inputRef := GlossaryArchiveReference{base + r.InputPath, r.InputSHA256}
		if _, err := readCompatibilityReference(root, inputRef); err != nil {
			return nil, nil, nil, err
		}
		var initial map[string][]byte
		for _, attempt := range []int{1, selected.Attempt} {
			path := e.validation.RawResponsePath
			if attempt == 1 && selected.Attempt > 1 {
				path = "raw-responses/" + name
			}
			raw, err := readCompatibilityFile(root, base+path)
			if err != nil {
				return nil, nil, nil, err
			}
			files, receipt, archive, err := whitespaceInvocation(root, m, r, attempt, path, raw)
			if err != nil {
				return nil, nil, nil, err
			}
			refs = append(refs, receipt, archive, GlossaryArchiveReference{base + path, sum(raw)})
			if attempt == 1 {
				initial = files
				if selected.Attempt == 1 {
					break
				}
			}
		}
		var ctx generationContext
		if err := decodeStrictBundleJSON(initial["generation-context.json"], &ctx); err != nil || ctx.TaskKind != "translation-unit-revision" || !slices.Contains(ctx.UnitIDs, selected.UnitID) {
			return nil, nil, nil, fmt.Errorf("consumed Fresh Surface ordinary revision invocation identity mismatch")
		}
		prefix := "formal/predecessors/" + r.PreviousSnapshotID + "/"
		b := initial[prefix+"manifest.json"]
		priorRef := GlossaryArchiveReference{filepath.ToSlash(qualityCheckSnapshotManifestPath("", s.Locale, r.PreviousSnapshotID)), sum(b)}
		if _, err := readCompatibilityReference(root, priorRef); err != nil {
			return nil, nil, nil, err
		}
		var prior QualityCheckSnapshotManifest
		if err := decodeStrictBundleJSON(b, &prior); err != nil || prior.SchemaVersion != QualityCheckSnapshotSchemaVersion || prior.SnapshotID != r.PreviousSnapshotID || prior.Locale != s.Locale ||
			prior.UnitCount != len(s.Units) || len(prior.Units) != prior.UnitCount || !reflect.DeepEqual(prior.ContentPackage, s.ContentPackage) ||
			prior.ConsumedFreshSurfaceAuthority == nil || *prior.ConsumedFreshSurfaceAuthority != *s.ConsumedFreshSurfaceAuthority {
			return nil, nil, nil, fmt.Errorf("consumed Fresh Surface ordinary revision predecessor package mismatch")
		}
		if err := checkSnapshotPackageBinding(root, nil, &prior, false); err != nil {
			return nil, nil, nil, err
		}
		old := prior.Units[index]
		if old.Index != selected.Index || old.UnitID != selected.UnitID || old.UnitKind != selected.UnitKind ||
			old.SourcePath != selected.SourcePath || old.SourceSHA256 != selected.SourceSHA256 || old.SelectedBatchID == selected.SelectedBatchID ||
			sum(initial["formal/candidates/"+name]) != old.CandidateSHA256 || sum(initial[prefix+"validation/"+name+".json"]) != old.ValidationSHA256 {
			return nil, nil, nil, fmt.Errorf("consumed Fresh Surface ordinary revision predecessor candidate mismatch: %s", selected.UnitID)
		}
		refs = append(refs, priorRef, inputRef, GlossaryArchiveReference{selected.CandidatePath, selected.CandidateSHA256}, GlossaryArchiveReference{selected.ValidationPath, selected.ValidationSHA256})
		s = &prior
	}
}

// Bind a changed slot to the original reopen and invocation. Ordinary
// descendants carry the same representation without a new authority.
func consumedFreshRepresentationSuccessor(root string, historical *Catalog, s *QualityCheckSnapshotManifest, p *consumedFreshAuthorityReceipt, index int) (*QualityCheckSnapshotManifest, *QualityCheckSurfaceReopen, []GlossaryArchiveReference, error) {
	s, e, lineageRefs, err := consumedFreshRepresentationOrigin(root, s, index)
	if err != nil {
		return nil, nil, nil, err
	}
	selected := s.Units[index]
	r := e.record
	if r.RevisionFeedbackSource != QCRepresentationFeedback || validateSnapshotID(r.PreviousSnapshotID) != nil || r.PreviousSnapshotID == s.SnapshotID ||
		!reviewIDPattern.MatchString(r.RevisionAuthorizationID) || r.GenerationOrigin != nil || r.RepresentationBridge != nil ||
		selected.Attempt != 1 || e.validation.CandidateSHA256 != selected.CandidateSHA256 {
		return nil, nil, nil, fmt.Errorf("consumed Fresh Surface requires exact QC representation authorization: %s", selected.UnitID)
	}
	priorBytes, prior, err := readConsumedFreshPredecessorSnapshot(root, historical, p, *s.ConsumedFreshSurfaceAuthority, r.PreviousSnapshotID)
	if err != nil {
		return nil, nil, nil, err
	}
	old := prior.Units[index]
	m, err := readRetranslationProcessManifest(e.batchDir, s.Locale, selected.SelectedBatchID)
	if err != nil || m.TransportRecovery != nil || len(m.Units) != 1 {
		return nil, nil, nil, fmt.Errorf("consumed Fresh Surface representation batch scope mismatch: %v", err)
	}
	if err := ensureNoGenerationImportPending(e.batchDir); err != nil {
		return nil, nil, nil, err
	}
	reopenPath := filepath.ToSlash(filepath.Join("data", "quality-check-reopens", s.Locale, r.RevisionAuthorizationID+".json"))
	b, err := readCompatibilityFile(root, reopenPath)
	if err != nil {
		return nil, nil, nil, err
	}
	var reopen QualityCheckSurfaceReopen
	if err := decodeStrictBundleJSON(b, &reopen); err != nil {
		return nil, nil, nil, err
	}
	context := reopen.ReplacementContext
	if reopen.SchemaVersion != qualityCheckSurfaceReopenSchemaVersion || reopen.EvidenceType != qualityCheckSurfaceReopenEvidenceType ||
		reopen.Locale != s.Locale || reopen.ReopenID != r.RevisionAuthorizationID || reopen.PreviousSnapshotID != prior.SnapshotID ||
		reopen.AuthoritySource != "quality-check" || reopen.UnitCount != 1 || len(reopen.Units) != 1 || context == nil || context.QualityCheck == nil {
		return nil, nil, nil, fmt.Errorf("consumed Fresh Surface QC representation reopen identity mismatch")
	}
	a, row := context.QualityCheck, reopen.Units[0]
	snapshotRef := GlossaryArchiveReference{filepath.ToSlash(qualityCheckSnapshotManifestPath("", s.Locale, prior.SnapshotID)), sum(priorBytes)}
	qc, resultsRef, err := consumedFreshReviewedResults(root, s.Locale, prior, priorBytes)
	if err != nil {
		return nil, nil, nil, err
	}
	mapping := row.Replacement
	if mapping == nil || row.Index != selected.Index || row.UnitID != selected.UnitID || !reflect.DeepEqual(row.Snapshot, old) ||
		mapping.OldUnitID != old.UnitID || mapping.CurrentUnitID != selected.UnitID || mapping.StableIndex != selected.Index ||
		mapping.SourcePath != selected.SourcePath || mapping.SourceSHA256 != selected.SourceSHA256 ||
		mapping.Package != p.Package.ID || mapping.PackageSHA256 != p.Package.AuthoritySHA256 || mapping.CurrentInputSHA256 != r.InputSHA256 ||
		a.Snapshot != snapshotRef || a.Results != resultsRef || a.Results.Path != r.PreviousReviewPath || a.Results.SHA256 != r.PreviousReviewSHA256 ||
		row.Finding == "" || row.Finding != r.PreviousFinding || row.PreviousRating != r.PreviousRating {
		return nil, nil, nil, fmt.Errorf("consumed Fresh Surface representation predecessor binding mismatch")
	}
	found := false
	for _, j := range qc.Results {
		if j.Index == old.Index && j.UnitID == old.UnitID && (j.Rating == "B" || j.Rating == "C" || j.Rating == "D") &&
			j.Rating == row.PreviousRating && j.Finding == row.Finding {
			found = true
		}
	}
	if !found {
		return nil, nil, nil, fmt.Errorf("consumed Fresh Surface replacement lacks the original independent finding")
	}
	base := "data/retranslation-runs/" + s.Locale + "/" + selected.SelectedBatchID + "/"
	rawRef, err := successorReference(root, base+e.validation.RawResponsePath)
	if err != nil {
		return nil, nil, nil, err
	}
	raw, err := readCompatibilityReference(root, rawRef)
	if err != nil {
		return nil, nil, nil, err
	}
	files, invocation, archive, err := whitespaceInvocation(root, m, r, selected.Attempt, e.validation.RawResponsePath, raw)
	if err != nil {
		return nil, nil, nil, err
	}
	var ctx generationContext
	if err := decodeStrictBundleJSON(files["generation-context.json"], &ctx); err != nil || ctx.TaskKind != "translation-unit-revision" || !slices.Equal(ctx.UnitIDs, []string{selected.UnitID}) {
		return nil, nil, nil, fmt.Errorf("consumed Fresh Surface representation invocation scope mismatch")
	}
	refs := []GlossaryArchiveReference{invocation, archive, rawRef, snapshotRef, {selected.CandidatePath, selected.CandidateSHA256}, {selected.ValidationPath, selected.ValidationSHA256}}
	reopenRef := GlossaryArchiveReference{reopenPath, sum(b)}
	for _, ref := range []GlossaryArchiveReference{reopenRef, snapshotRef, resultsRef, context.HistoricalDocuments, a.EngineeringProof} {
		data, err := readCompatibilityReference(root, ref)
		member := "formal/surface-authority/" + ref.SHA256 + ".txt"
		if err != nil || !bytes.Equal(data, files[member]) {
			return nil, nil, nil, fmt.Errorf("consumed Fresh Surface representation invocation authority changed: %s", ref.Path)
		}
		refs = append(refs, ref)
	}
	name := filepath.Base(r.InputPath)
	for _, in := range []struct {
		ref    GlossaryArchiveReference
		member string
	}{
		{snapshotRef, "formal/predecessors/" + prior.SnapshotID + "/manifest.json"},
		{GlossaryArchiveReference{old.CandidatePath, old.CandidateSHA256}, "formal/candidates/" + name},
		{GlossaryArchiveReference{old.ValidationPath, old.ValidationSHA256}, "formal/predecessors/" + prior.SnapshotID + "/validation/" + name + ".json"},
		{GlossaryArchiveReference{base + r.InputPath, r.InputSHA256}, "formal/inputs/" + name},
	} {
		data, err := readCompatibilityReference(root, in.ref)
		if err != nil || !bytes.Equal(data, files[in.member]) {
			return nil, nil, nil, fmt.Errorf("consumed Fresh Surface representation invocation input changed: %s", in.ref.Path)
		}
		refs = append(refs, in.ref)
	}
	return prior, &reopen, append(refs, lineageRefs...), nil
}

// This resolves the archived representation edge only. It does not replay
// the predecessor's effective QC or evaluate today's candidate eligibility.
func consumedFreshHistoricalPredecessor(root string, c *Catalog, prior *QualityCheckSnapshotManifest, reopen *QualityCheckSurfaceReopen, refs []GlossaryArchiveReference) (*Catalog, []GlossaryArchiveReference, error) {
	context := reopen.ReplacementContext
	if context.Machine != nil || context.PredecessorReopen != (GlossaryArchiveReference{}) {
		return nil, nil, fmt.Errorf("QC replacement requires exclusive authority")
	}
	r, err := replacementResolutionInWorld(root, c, context, true)
	if err != nil {
		return nil, nil, err
	}
	row := reopen.Units[0]
	mapping, ok := r.Units[row.Snapshot.UnitID]
	if !ok || !reflect.DeepEqual(mapping, *row.Replacement) {
		return nil, nil, fmt.Errorf("consumed Fresh Surface historical representation mapping mismatch")
	}
	if err := checkSnapshotPackageBinding(root, r.HistoricalCatalog, prior, false); err != nil {
		return nil, nil, err
	}
	b, err := readCompatibilityReference(root, context.QualityCheck.EngineeringProof)
	if err != nil {
		return nil, nil, err
	}
	var proof RepresentationNecessityProof
	want := RepresentationNecessityUnit{Replacement: mapping, Rating: row.PreviousRating, FindingSHA256: sum([]byte(row.Finding))}
	if err := decodeStrictCourseSourceDescriptionReviewJSON(b, &proof); err != nil ||
		proof.Reason != "protected-natural-language-unrepresentable" || !reflect.DeepEqual(proof.Units, []RepresentationNecessityUnit{want}) {
		return nil, nil, fmt.Errorf("consumed Fresh Surface historical engineering proof mismatch: %v", err)
	}
	e, err := readOrdinarySnapshotUnitRepositoryEvidence(root, prior.Locale, row.Snapshot)
	if err != nil || e.record.InputSHA256 != mapping.OldInputSHA256 {
		return nil, nil, fmt.Errorf("consumed Fresh Surface historical protected input mismatch: %v", err)
	}
	refs = slices.Concat(refs, r.SuccessorReferences)
	if err := checkFrozenRepresentationReferences(root, refs); err != nil {
		return nil, nil, err
	}
	return r.HistoricalCatalog, refs, nil
}

func verifyConsumedFreshSnapshotSuccessors(root string, c *Catalog, s *QualityCheckSnapshotManifest, p *consumedFreshAuthorityReceipt) ([]GlossaryArchiveReference, error) {
	index, err := consumedFreshReplacementIndex(s.ContentPackage, p)
	if err != nil {
		return nil, err
	}
	if index < 0 {
		return verifyOrdinarySnapshotSuccessors(root, c, c, s, p.Units)
	}
	prior, reopen, refs, err := consumedFreshRepresentationSuccessor(root, c, s, p, index)
	if err != nil {
		return nil, err
	}
	prepared := c.snapshotConsumedFresh()
	if prepared != nil && (prepared.verifiedRoot != root || prepared.proof != p || prepared.verifiedRef != *s.ConsumedFreshSurfaceAuthority) {
		prepared = nil
	}
	var historical *Catalog
	var predecessorRefs []GlossaryArchiveReference
	if prepared != nil && prepared.predecessor != nil && len(prepared.predecessorRefs) != 0 &&
		slices.Contains(refs, prepared.predecessorRefs[0]) {
		historical = prepared.predecessor
	} else {
		if err := verifyQualityCheckReplacement(root, c, reopen); err != nil {
			return nil, err
		}
		r, err := replacementResolution(root, c, reopen.ReplacementContext)
		if err != nil {
			return nil, err
		}
		historical = r.HistoricalCatalog
		if prepared != nil && prepared.predecessor == nil {
			if err := checkSnapshotPackageBinding(root, historical, prior, false); err != nil {
				return nil, err
			}
			predecessorRefs = slices.Concat(refs, r.SuccessorReferences)
			if err := checkFrozenRepresentationReferences(root, predecessorRefs); err != nil {
				return nil, err
			}
		}
	}
	// Unchanged IDs can have revisions on either side of the representation
	// transition. The selecting predecessor's complete frozen package, not
	// the unchanged Unit ID, determines which QC evaluation owns the finding.
	ordinary := *s
	ordinary.ContentPackage = prior.ContentPackage
	ordinary.Units = append([]QualityCheckSnapshotUnit(nil), s.Units...)
	ordinary.Units[index] = prior.Units[index]
	historicalUnits, currentUnits, err := consumedFreshSuccessorPartitions(root, &ordinary, s, p.Units)
	if err != nil {
		return nil, err
	}
	refsOrdinary, err := verifyOrdinarySnapshotSuccessors(root, historical, c, &ordinary, historicalUnits)
	if err != nil {
		return nil, err
	}
	// Scope validates the current rows after this check. Keep the verified
	// predecessor available to its historical machine receipt readers.
	if len(predecessorRefs) != 0 {
		prepared.predecessor = historical
		prepared.predecessorRefs = predecessorRefs
	}
	selected := s.Units[index]
	e, err := readOrdinarySnapshotUnitRepositoryEvidence(root, s.Locale, selected)
	if err != nil {
		return nil, err
	}
	var revisedIDs []string
	if e.record.RevisionFeedbackSource == "quality_check" {
		revisedIDs = append(revisedIDs, selected.UnitID)
	}
	if len(currentUnits) != 0 || len(revisedIDs) != 0 {
		// All current-world revisions share one native effective-QC evaluation
		// and its installed invocation checks, including the changed slot.
		ordinaryRefs, err := verifyOrdinarySnapshotSuccessors(root, c, c, s, currentUnits, revisedIDs...)
		if err != nil {
			return nil, err
		}
		refsOrdinary = append(refsOrdinary, ordinaryRefs...)
	}
	return append(refs, refsOrdinary...), nil
}

// Route only the already-selected consumed Units. This is not admission or
// a saved QC verdict: the native successor verifier still checks the complete
// predecessor binding, effective B/C/D, archive, final attempt and bytes.
// The original representation row remains in the historical world; Surface
// revisions keep their existing explicit current owner.
func consumedFreshSuccessorPartitions(root string, historical, current *QualityCheckSnapshotManifest, originals []consumedFreshUnitProof) (oldUnits, newUnits []consumedFreshUnitProof, err error) {
	if historical.ContentPackage == nil || current.ContentPackage == nil ||
		!sameSnapshotPackageSourceMembership(historical.ContentPackage, current.ContentPackage) ||
		len(historical.Units) != len(current.Units) {
		return nil, nil, fmt.Errorf("consumed Fresh Surface successor package worlds mismatch")
	}
	byID := make(map[string]QualityCheckSnapshotUnit, len(historical.Units))
	for _, u := range historical.Units {
		byID[u.UnitID] = u
	}
	for _, original := range originals {
		selected, ok := byID[original.Selection.UnitID]
		if !ok {
			return nil, nil, fmt.Errorf("consumed Fresh Surface successor missing historical selection: %s", original.Selection.UnitID)
		}
		if selected.SelectedBatchID == original.Selection.SelectedBatchID {
			oldUnits = append(oldUnits, original)
			continue
		}
		e, err := readOrdinarySnapshotUnitRepositoryEvidence(root, historical.Locale, selected)
		if err != nil {
			return nil, nil, err
		}
		r := e.record
		if r.RevisionFeedbackSource != "quality_check" {
			oldUnits = append(oldUnits, original)
			continue
		}
		if err := validateSnapshotID(r.PreviousSnapshotID); err != nil {
			return nil, nil, err
		}
		path := filepath.ToSlash(qualityCheckSnapshotManifestPath("", historical.Locale, r.PreviousSnapshotID))
		b, err := readSnapshotReferencedFile(root, path)
		if err != nil {
			return nil, nil, err
		}
		var prior QualityCheckSnapshotManifest
		if err := decodeStrictBundleJSON(b, &prior); err != nil || prior.SnapshotID != r.PreviousSnapshotID || prior.Locale != historical.Locale {
			return nil, nil, fmt.Errorf("consumed Fresh Surface successor predecessor identity mismatch: %s: %v", path, err)
		}
		switch {
		case reflect.DeepEqual(prior.ContentPackage, historical.ContentPackage):
			oldUnits = append(oldUnits, original)
		case reflect.DeepEqual(prior.ContentPackage, current.ContentPackage):
			// A current-world unchanged-ID revision must be the exact row in
			// the real current Snapshot, never the old representation row.
			if selected.Index < 1 || selected.Index > len(current.Units) || !reflect.DeepEqual(selected, current.Units[selected.Index-1]) {
				return nil, nil, fmt.Errorf("consumed Fresh Surface successor current selection mismatch: %s", selected.UnitID)
			}
			newUnits = append(newUnits, original)
		default:
			return nil, nil, fmt.Errorf("consumed Fresh Surface successor predecessor outside exact package worlds: %s", r.PreviousSnapshotID)
		}
	}
	return oldUnits, newUnits, nil
}

func readConsumedFreshReviewedSnapshot(root string, historical *Catalog, p *consumedFreshAuthorityReceipt, receipt GlossaryArchiveReference) ([]byte, *QualityCheckSnapshotManifest, error) {
	return readConsumedFreshPredecessorSnapshot(root, historical, p, receipt, consumedFreshReviewed)
}

func readConsumedFreshPredecessorSnapshot(root string, historical *Catalog, p *consumedFreshAuthorityReceipt, receipt GlossaryArchiveReference, snapshotID string) ([]byte, *QualityCheckSnapshotManifest, error) {
	path := filepath.ToSlash(qualityCheckSnapshotManifestPath("", p.Locale, snapshotID))
	b, err := readSnapshotReferencedFile(root, path)
	if err != nil {
		return nil, nil, err
	}
	// Check the exact original membership before decoding so a proposed
	// replacement cannot make historical validation follow a successor chain.
	var bound QualityCheckSnapshotManifest
	if err := decodeStrictBundleJSON(b, &bound); err != nil || bound.ContentPackage == nil ||
		!reflect.DeepEqual(*bound.ContentPackage, p.Package) || bound.ConsumedFreshSurfaceAuthority == nil || *bound.ConsumedFreshSurfaceAuthority != receipt {
		return nil, nil, fmt.Errorf("consumed Fresh Surface continuation differs from the reviewed original Snapshot/receipt")
	}
	prior, _, err := decodeSnapshotWithHistoricalContext(root, p.Locale, snapshotID, b, false, nil, nil, historical)
	if err != nil {
		return nil, nil, err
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
