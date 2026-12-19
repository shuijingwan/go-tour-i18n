package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

func importedGenerationArchive(locale, sha string) string {
	return "data/generation-archives/" + locale + "/" + sha + ".zip"
}

// Preserve the actual imported invocation, never rebuild it using today's
// mutable authority. Recovery archives an existing ZIP against its receipt.
func ArchiveImportedGenerationBundle(root string, bundle []byte) (string, error) {
	m, files, err := readGenerationBundle(bundle)
	if err != nil {
		return "", err
	}
	if err := ValidateLocaleName(m.Locale); err != nil {
		return "", err
	}
	if err := validateBatchID(m.BatchID); err != nil {
		return "", err
	}
	dir := filepath.Join(root, "data/retranslation-runs", m.Locale, m.BatchID)
	b, err := readSnapshotReferencedFile(root, filepath.ToSlash(filepath.Join("data/retranslation-runs", m.Locale, m.BatchID, "generation-imports", filepath.Base(generationImportReceiptPath(dir, m)))))
	if err != nil {
		return "", err
	}
	var receipt GenerationResultBundleManifest
	if err := contentidentity.StrictJSON(b, &receipt); err != nil {
		return "", err
	}
	if err := checkImportedGenerationIdentity(receipt, m, bundle, files); err != nil {
		return "", err
	}
	p := importedGenerationArchive(m.Locale, sum(bundle))
	return p, writeCompatibilityImmutable(root, p, bundle)
}

func checkImportedGenerationIdentity(r GenerationResultBundleManifest, m GenerationBundleManifest, bundle []byte, files map[string][]byte) error {
	if r.SchemaVersion != GenerationResultBundleSchemaVersion || r.Kind != "go-tour-i18n/generation-result-bundle" || r.Locale != m.Locale || r.BatchID != m.BatchID || r.TaskKind != m.TaskKind || r.Attempt != m.Attempt || r.GenerationBundleSHA256 != sum(bundle) || r.InputIdentitySHA256 != m.InputIdentitySHA256 || r.GenerationManifest.BundlePath != "generation-manifest.json" || r.GenerationManifest.SHA256 != sum(files["manifest.json"]) || r.GenerationManifest.Size != int64(len(files["manifest.json"])) || len(r.Outputs) != len(m.ExpectedOutputs) {
		return fmt.Errorf("imported Generation provenance/input identity mismatch")
	}
	return requireFormalGenerationIdentity(r.Provider, r.Model, r.BatchID)
}

func verifyImportedRevisionInvocation(root string, c *Catalog, locale string, choice selectedRetranslationUnit, v *validatedRetranslationCandidate) ([]GlossaryArchiveReference, error) {
	m, err := readRetranslationProcessManifest(choice.batchDir, locale, choice.batchID)
	if err != nil {
		return nil, err
	}
	archive, _, err := importedFreshSurfaceBundle(root, m)
	if err != nil {
		return nil, err
	}
	if archive != nil {
		return verifyImportedFreshSurfaceInvocation(root, c, locale, choice, v, m)
	}
	if m.TransportRecovery != nil {
		if err := verifyRecoveryInstalledExecution(root, c, m); err != nil {
			return nil, err
		}
	}
	// Existing authorization algorithm checks exact source, predecessor
	// candidate, independent B/C/D or Surface finding and protected baseline.
	selection, _, err := importedApprovedIntervalSelection(root, c, m)
	if err != nil {
		return nil, err
	}
	var inputs []generationBundleInput
	if m.ProtectionMode == currentRevisionProtection {
		g, loadErr := LoadGlossary(root, locale)
		if loadErr != nil {
			return nil, loadErr
		}
		inputs, err = installedCurrentRevisionInputs(root, c, g, m, nil)
	} else {
		inputs, err = revisionGenerationInputsForBatch(root, c, m, nil, true, selection)
	}
	if err != nil {
		return nil, err
	}
	if m.TransportRecovery != nil {
		inputs, err = recoveryGenerationInputs(root, c, m, inputs)
		if err != nil {
			return nil, err
		}
	}
	return verifyImportedRevisionInvocationInputs(root, c, locale, choice, v, m, inputs)
}

// The Snapshot-only historical-PASS reader supplies inputs only after proving
// complete installed integrity and exact current semantic equivalence. Ordinary
// callers above continue to require current invocation reproduction.
func verifyImportedRevisionInvocationInputs(root string, c *Catalog, locale string, choice selectedRetranslationUnit, v *validatedRetranslationCandidate, m *RetranslationBatchManifest, inputs []generationBundleInput) ([]GlossaryArchiveReference, error) {
	return verifyImportedRevisionInvocationSnapshotInputs(root, c, locale, choice, v, m, inputs, nil)
}

// Ordinary callers pass no Snapshot admission and retain exact repository byte
// equality. Snapshot can use only members already bound by typed equivalence;
// the immutable archive still binds the original bytes, inventory and identity.
func verifyImportedRevisionInvocationSnapshotInputs(root string, c *Catalog, locale string, choice selectedRetranslationUnit, v *validatedRetranslationCandidate, m *RetranslationBatchManifest, inputs []generationBundleInput, admission *snapshotApprovedPass) ([]GlossaryArchiveReference, error) {
	refs := []GlossaryArchiveReference{}
	fresh, _, err := importedFreshSurfaceBundle(root, m)
	if err != nil {
		return nil, err
	}
	for _, attempt := range []int{1, v.attempt} {
		if attempt == 1 && v.attempt == 1 && len(refs) > 0 {
			continue
		}
		gm := GenerationBundleManifest{TaskKind: "translation-unit-revision", Attempt: 1}
		if fresh != nil {
			gm.TaskKind = surfaceFreshGenerationTask
		}
		if m.TransportRecovery != nil {
			gm.TaskKind = TransportRecoveryTaskKind
		}
		if attempt > 1 {
			gm.TaskKind = "translation-unit-retry"
			gm.Attempt = attempt
			gm.ExpectedOutputs = []GenerationBundleExpectedOutput{{UnitID: choice.manifest.UnitID, BundlePath: filepath.ToSlash(filepath.Join("outputs", filepath.Base(choice.manifest.InputPath)))}}
		}
		p := filepath.ToSlash(filepath.Join("data/retranslation-runs", locale, choice.batchID, "generation-imports", filepath.Base(generationImportReceiptPath(choice.batchDir, gm))))
		b, err := readCompatibilityFile(root, p)
		if err != nil {
			return nil, err
		}
		receiptSHA := sum(b)
		var receipt GenerationResultBundleManifest
		if err := contentidentity.StrictJSON(b, &receipt); err != nil {
			return nil, err
		}
		canonical, err := json.MarshalIndent(receipt, "", "  ")
		if err != nil || !bytes.Equal(b, append(canonical, '\n')) {
			return nil, fmt.Errorf("revision import receipt encoding changed: %s", p)
		}
		if !validSHA256(receipt.GenerationBundleSHA256) || !validSHA256(receipt.InputIdentitySHA256) {
			return nil, fmt.Errorf("invalid revision provenance identity")
		}
		archive := importedGenerationArchive(locale, receipt.GenerationBundleSHA256)
		bundle, err := readCompatibilityFile(root, archive)
		if err != nil {
			return nil, fmt.Errorf("original imported Generation Bundle archive required: %s: %w", archive, err)
		}
		original, files, err := readGenerationBundle(bundle)
		if err != nil {
			return nil, err
		}
		if err := checkImportedGenerationIdentity(receipt, original, bundle, files); err != nil {
			return nil, err
		}
		if original.TaskKind != gm.TaskKind || original.Attempt != attempt || original.Locale != locale || original.BatchID != choice.batchID {
			return nil, fmt.Errorf("revision invocation/attempt mismatch")
		}
		glossary, err := readCompatibilityFile(root, glossaryReviewGlossaryPath(locale))
		if err != nil || !bytes.Equal(glossary, files["formal/glossary.yaml"]) {
			return nil, fmt.Errorf("revision invocation current glossary mismatch")
		}
		ws1 := attempt > 1 && files[attemptWhitespaceMember] != nil
		if ws1 {
			decoded, err := whitespaceAttemptFromFiles(root, c, m, choice.manifest, attempt, files)
			if err != nil || decoded == nil {
				return nil, fmt.Errorf("revision retry lacks exact WS1 origin proof: %v", err)
			}
			base := "data/retranslation-runs/" + locale + "/" + choice.batchID + "/"
			history, err := whitespaceHistoryReferences(root, base, choice.manifest, decoded, files)
			if err != nil {
				return nil, err
			}
			refs = append(refs, history...)
		}
		for _, input := range inputs {
			if _, present := files[input.path]; ws1 && !present {
				// The initial archive was verified above; the deletion-only
				// retry binds it through the exact original invocation codec.
				continue
			}
			if !bytes.Equal(input.data, files[input.path]) {
				return nil, fmt.Errorf("revision predecessor/finding input changed: %s", input.path)
			}
		}
		for _, f := range original.Files {
			if f.RepositoryPath == "" || strings.HasPrefix(f.BundlePath, "authority/") || strings.HasPrefix(f.BundlePath, "formal/retry/") {
				continue
			}
			b, err := readCompatibilityFile(root, f.RepositoryPath)
			if admission != nil {
				if ref, ok := admission.predecessorMembers[f.BundlePath]; ok {
					if err != nil || f.RepositoryPath != ref.path || sum(b) != ref.currentSHA || sum(files[f.BundlePath]) != ref.historicalSHA {
						return nil, fmt.Errorf("Snapshot predecessor invocation implementation binding changed: %s", f.BundlePath)
					}
					continue
				}
			}
			if err != nil || !bytes.Equal(b, files[f.BundlePath]) {
				return nil, fmt.Errorf("revision Generation input changed: %s", f.BundlePath)
			}
		}
		if original.TaskKind == "translation-unit-retry" {
			if _, err := verifyRetryBatchResult(choice.batchDir, c, m, files["formal/retry/result.json"], true); err != nil {
				return nil, err
			}
		}
		outputs := map[string]TransportBundleFile{}
		for _, out := range receipt.Outputs {
			if _, ok := outputs[out.BundlePath]; ok {
				return nil, fmt.Errorf("duplicate revision output provenance")
			}
			outputs[out.BundlePath] = out
		}
		selectedOutput := false
		for _, out := range original.ExpectedOutputs {
			f, ok := outputs[out.BundlePath]
			p := filepath.ToSlash(filepath.Join("data/retranslation-runs", locale, choice.batchID, out.InstallPath))
			b, err := readCompatibilityFile(root, p)
			if !ok || err != nil || sum(b) != f.SHA256 || int64(len(b)) != f.Size {
				return nil, fmt.Errorf("revision output provenance mismatch")
			}
			if out.UnitID == choice.manifest.UnitID {
				if selectedOutput || (attempt == v.attempt && out.InstallPath != v.validation.RawResponsePath) {
					return nil, fmt.Errorf("revision output does not bind selected final attempt")
				}
				selectedOutput = true
			}
			refs = append(refs, GlossaryArchiveReference{p, sum(b)})
		}
		if !selectedOutput {
			return nil, fmt.Errorf("revision invocation lacks selected Unit output")
		}
		refs = append(refs, GlossaryArchiveReference{p, receiptSHA}, GlossaryArchiveReference{archive, sum(bundle)})
		if v.attempt == 1 {
			break
		}
	}
	return refs, nil
}

func whitespaceHistoryReferences(root, base string, record RetranslationBatchUnit, p *attemptWhitespaceResponse, files map[string][]byte) ([]GlossaryArchiveReference, error) {
	refs := []GlossaryArchiveReference{p.codec.OriginImport, p.codec.OriginArchive, p.codec.PreviousImport, p.codec.PreviousArchive}
	for _, member := range []string{"origin-validation.json", "previous-validation.json"} {
		var v RetranslationValidation
		if err := decodeStrictBundleJSON(files[attemptWhitespacePrefix+member], &v); err != nil {
			return nil, err
		}
		path := base + "retries/" + strings.TrimSuffix(filepath.Base(record.InputPath), filepath.Ext(record.InputPath)) + fmt.Sprintf("/attempt-%03d-validation.json", v.Attempt)
		data, err := readCompatibilityFile(root, path)
		if err != nil || !bytes.Equal(data, files[attemptWhitespacePrefix+member]) {
			return nil, fmt.Errorf("revision successor WS1 history mismatch")
		}
		refs = append(refs, GlossaryArchiveReference{path, sum(data)})
	}
	return refs, nil
}

// Check installed ordinary revisions against the invocation's predecessor and
// the existing effective QC lineage. Historical Snapshot decoding does not
// call this writer-side check, so predecessors can be read without cycles or
// replaying their own successor admission.
func verifyOrdinarySnapshotSuccessors(root string, c, surfaceOwner *Catalog, s *QualityCheckSnapshotManifest, originals []consumedFreshUnitProof, revisedIDs ...string) ([]GlossaryArchiveReference, error) {
	original := make(map[string]string, len(originals))
	for _, p := range originals {
		original[p.Selection.UnitID] = p.Selection.SelectedBatchID
	}
	for _, id := range revisedIDs {
		original[id] = "" // Verify this selected revision regardless of the original batch.
	}
	evaluation := newQualityCheckEvaluation(root, s.Locale, c)
	feedback := map[string]bool{}
	var refs []GlossaryArchiveReference
	for _, selected := range s.Units {
		batch, seen := original[selected.UnitID]
		if !seen || selected.SelectedBatchID == batch {
			continue
		}
		e, err := readOrdinarySnapshotUnitRepositoryEvidence(root, s.Locale, selected)
		if err != nil {
			return nil, err
		}
		r := e.record
		if r.RevisionFeedbackSource == "surface_review" {
			bound, err := verifySealedSurfaceSnapshotSuccessor(root, surfaceOwner, s.Locale, selected, e)
			if err != nil {
				return nil, fmt.Errorf("Surface successor %s: %w", selected.UnitID, err)
			}
			refs = append(refs, bound...)
			continue
		}
		if r.RevisionFeedbackSource != "quality_check" || r.RevisionAuthorizationID != "" || r.GenerationOrigin != nil ||
			validateSnapshotID(r.PreviousSnapshotID) != nil || e.validation.CandidateSHA256 != selected.CandidateSHA256 {
			return nil, fmt.Errorf("ordinary successor lacks exact QC/validation binding: %s", selected.UnitID)
		}
		prior, judgments, err := evaluation.loadEffectiveQualityCheckResults(r.PreviousSnapshotID, map[string]bool{s.SnapshotID: true})
		if err != nil {
			return nil, err
		}
		j, ok := judgments[r.UnitID]
		if !ok || j.rubric != TranslationQualityRubric || (j.rating != "B" && j.rating != "C" && j.rating != "D") ||
			j.rating != r.PreviousRating || j.finding == "" || j.finding != r.PreviousFinding ||
			!reflect.DeepEqual(prior.ContentPackage, s.ContentPackage) ||
			j.unit.UnitID != selected.UnitID || j.unit.UnitKind != selected.UnitKind || j.unit.SourcePath != selected.SourcePath || j.unit.SourceSHA256 != selected.SourceSHA256 {
			return nil, fmt.Errorf("ordinary successor requires exact effective B/C/D finding: %s", selected.UnitID)
		}
		matches := false
		for _, p := range prior.Units {
			if p.UnitID == r.UnitID {
				matches = qualityCheckSnapshotIdentityMatches(p, j.unit)
				break
			}
		}
		if !matches || j.unit.SelectedBatchID == selected.SelectedBatchID {
			return nil, fmt.Errorf("ordinary successor predecessor identity mismatch: %s", selected.UnitID)
		}
		if !feedback[prior.SnapshotID] {
			inputs, err := c.qualityCheckFinalizationInputs(root, s.Locale, prior.SnapshotID, map[string]bool{s.SnapshotID: true})
			if err != nil {
				return nil, err
			}
			for _, in := range inputs {
				refs = append(refs, GlossaryArchiveReference{Path: in.Path, SHA256: in.SHA256})
			}
			feedback[prior.SnapshotID] = true
		}
		if err := ensureNoGenerationImportPending(e.batchDir); err != nil {
			return nil, err
		}
		m, err := readRetranslationProcessManifest(e.batchDir, s.Locale, selected.SelectedBatchID)
		if err != nil || m.TransportRecovery != nil {
			return nil, fmt.Errorf("ordinary successor batch identity: %s: %v", selected.UnitID, err)
		}
		name := filepath.Base(r.InputPath)
		prefix := "formal/predecessors/" + prior.SnapshotID + "/"
		priorPath := filepath.ToSlash(qualityCheckSnapshotManifestPath("", s.Locale, prior.SnapshotID))
		batchPath := "data/retranslation-runs/" + s.Locale + "/" + selected.SelectedBatchID + "/"
		var archiveInputs []generationBundleInput
		for _, in := range []struct{ member, path, sha string }{
			{prefix + "manifest.json", priorPath, ""},
			{"formal/candidates/" + name, j.unit.CandidatePath, j.unit.CandidateSHA256},
			{prefix + "validation/" + name + ".json", j.unit.ValidationPath, j.unit.ValidationSHA256},
			{"formal/manifest.json", batchPath + "manifest.json", ""},
			{"formal/inputs/" + name, batchPath + r.InputPath, r.InputSHA256},
		} {
			b, err := readSnapshotReferencedFile(root, in.path)
			if err != nil || (in.sha != "" && sum(b) != in.sha) {
				return nil, fmt.Errorf("ordinary successor evidence changed: %s", in.path)
			}
			archiveInputs = append(archiveInputs, generationBundleInput{in.member, in.path, b})
			refs = append(refs, GlossaryArchiveReference{Path: in.path, SHA256: sum(b)})
		}
		if r.RepresentationBridge != nil {
			bridge, err := readFrozenSameUnitBridge(root, s.Locale, *r.RepresentationBridge)
			if err != nil {
				return nil, err
			}
			bound := false
			for _, unit := range bridge.Units {
				if unit.UnitID == r.UnitID && unit.PreviousRating == j.rating && unit.Finding == j.finding &&
					qualityCheckSnapshotIdentityMatches(unit.Snapshot, j.unit) {
					bound = true
					break
				}
			}
			if bridge.PreviousSnapshotID != prior.SnapshotID || !bound {
				return nil, fmt.Errorf("ordinary successor bridge QC lineage mismatch: %s", selected.UnitID)
			}
			b, err := readCompatibilityReference(root, *r.RepresentationBridge)
			if err != nil {
				return nil, err
			}
			archiveInputs = append(archiveInputs, generationBundleInput{"formal/representation-bridge/" + r.UnitID + ".json", r.RepresentationBridge.Path, b})
			refs = append(refs, *r.RepresentationBridge)
			refs = append(refs, bridge.SameUnitBridge.FrozenDependencies...)
		}
		choice := selectedRetranslationUnit{batchID: selected.SelectedBatchID, batchDir: e.batchDir, manifest: r, result: e.result}
		v := &validatedRetranslationCandidate{validation: e.validation, attempt: selected.Attempt}
		bound, err := verifyImportedRevisionInvocationInputs(root, c, s.Locale, choice, v, m, archiveInputs)
		if err != nil {
			return nil, fmt.Errorf("ordinary successor %s: %w", selected.UnitID, err)
		}
		refs = append(refs, bound...)
	}
	return refs, nil
}

// A bounded Surface revision already consumed its exact reopen through the
// sealed initial import. Keep that representation world distinct from the
// historical B/C/D owner of an older consumed-fresh Snapshot. The current
// complete owner still owns source, input, glossary and active validation.
func verifySealedSurfaceSnapshotSuccessor(root string, c *Catalog, locale string, selected QualityCheckSnapshotUnit, e *snapshotUnitRepositoryEvidence) ([]GlossaryArchiveReference, error) {
	r := e.record
	if c == nil || r.RevisionFeedbackSource != "surface_review" || r.PreviousRating != "A" || r.GenerationOrigin != nil || r.RepresentationBridge != nil || validateSnapshotID(r.PreviousSnapshotID) != nil || e.validation.CandidateSHA256 != selected.CandidateSHA256 {
		return nil, fmt.Errorf("Surface successor lacks exact reopen/validation binding")
	}
	if err := ensureNoGenerationImportPending(e.batchDir); err != nil {
		return nil, err
	}
	if err := requireActiveRetranslationBranch(root, locale, selected.SelectedBatchID); err != nil {
		return nil, err
	}
	m, err := readRetranslationProcessManifest(e.batchDir, locale, selected.SelectedBatchID)
	if err != nil || m.TransportRecovery != nil {
		return nil, fmt.Errorf("Surface successor batch identity: %v", err)
	}
	u, err := c.Unit(r.UnitID)
	if err != nil || u.Kind != r.UnitKind || u.SourcePath != r.SourcePath || u.SourceSHA256 != r.SourceSHA256 || sum(u.Source) != r.SourceSHA256 {
		return nil, fmt.Errorf("Surface successor current source identity mismatch")
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		return nil, err
	}
	if err := RequireNewLanguageGlossaryReview(root, locale); err != nil {
		return nil, err
	}
	input, err := prepareTranslationUnitInput(u, g)
	if err != nil || sum(canonicalizeRetranslationArtifactEOF([]byte(input.Text))) != r.InputSHA256 {
		return nil, fmt.Errorf("Surface successor current protected input mismatch: %v", err)
	}
	decoder, lineage, err := surfaceTransportOutput(root, c, locale, r)
	if err != nil || lineage == nil {
		return nil, fmt.Errorf("Surface successor sealed decoder unavailable: %v", err)
	}
	var refs []GlossaryArchiveReference
	for _, ref := range lineage.Dependencies {
		bound, _, err := readHistoricalBridgeReference(root, locale, ref)
		if err != nil {
			return nil, err
		}
		refs = append(refs, bound)
	}
	b, err := readCompatibilityReference(root, lineage.Bridge)
	if err != nil {
		return nil, err
	}
	var a SurfaceTransportAuthority
	if err := decodeStrictCourseSourceDescriptionReviewJSON(b, &a); err != nil || a.Request.BatchID != selected.SelectedBatchID {
		return nil, fmt.Errorf("Surface successor capability batch mismatch")
	}
	rb, err := readCompatibilityReference(root, a.Reopen)
	if err != nil {
		return nil, err
	}
	var reopen QualityCheckSurfaceReopen
	if err := decodeStrictCourseSourceDescriptionReviewJSON(rb, &reopen); err != nil {
		return nil, err
	}
	review := reopen.revisionEvidence()
	if a.Reopen.Path != "data/quality-check-reopens/"+locale+"/"+r.RevisionAuthorizationID+".json" || reopen.SchemaVersion != qualityCheckSurfaceReopenSchemaVersion || reopen.EvidenceType != qualityCheckSurfaceReopenEvidenceType || reopen.Locale != locale || reopen.ReopenID != r.RevisionAuthorizationID || reopen.PreviousSnapshotID != r.PreviousSnapshotID || reopen.revisionFeedbackSource() != r.RevisionFeedbackSource || reopen.findingForUnit(r.UnitID) != r.PreviousFinding || review.Path != r.PreviousReviewPath || review.SHA256 != r.PreviousReviewSHA256 {
		return nil, fmt.Errorf("Surface successor exact reopen/finding mismatch")
	}
	// Surface reopen rows carry the original Snapshot identity and finding,
	// not an explicit rating. A is proved by the hash-bound finalization.
	finalRef := GlossaryArchiveReference{Path: reopen.PreviousFinalizationPath, SHA256: reopen.PreviousFinalizationSHA256}
	if finalRef.Path != filepath.ToSlash(qualityCheckFinalizationPath("", locale, r.PreviousSnapshotID)) {
		return nil, fmt.Errorf("Surface successor finalization path mismatch")
	}
	fb, err := readCompatibilityReference(root, finalRef)
	if err != nil {
		return nil, err
	}
	var final QualityCheckFinalization
	if err := contentidentity.StrictJSON(fb, &final); err != nil || final.Locale != locale || final.SnapshotID != r.PreviousSnapshotID || final.Rubric != TranslationQualityRubric {
		return nil, fmt.Errorf("Surface successor original finalization mismatch: %v", err)
	}
	refs = append(refs, finalRef)
	matched := 0
	for _, binding := range a.Bindings {
		if binding.UnitID != r.UnitID {
			continue
		}
		for _, row := range reopen.Units {
			if row.UnitID == r.UnitID && row.PreviousRating == "" && qualityCheckSnapshotIdentityMatches(row.Snapshot, binding.Predecessor) && row.Snapshot.SourceSHA256 == r.SourceSHA256 {
				for _, accepted := range final.Units {
					if accepted.UnitID == r.UnitID && accepted.Rating == "A" && qualityCheckSnapshotIdentityMatches(accepted.Snapshot, row.Snapshot) {
						matched++
					}
				}
			}
		}
	}
	if matched != 1 {
		return nil, fmt.Errorf("Surface successor predecessor mismatch")
	}
	base := "data/retranslation-runs/" + locale + "/" + selected.SelectedBatchID + "/"
	glossary, err := readCompatibilityFile(root, glossaryReviewGlossaryPath(locale))
	if err != nil {
		return nil, err
	}
	// Bind the initial exact raw and every selected retry invocation.
	originPath := "raw-responses/" + filepath.Base(r.InputPath)
	raw, err := readCompatibilityFile(root, base+originPath)
	if err != nil {
		return nil, err
	}
	initial, ir, ar, err := whitespaceInvocation(root, m, r, 1, originPath, raw)
	if err != nil || !bytes.Equal(initial["formal/glossary.yaml"], glossary) || !bytes.Equal(initial[surfaceBridgeMember(r.UnitID)], b) {
		return nil, fmt.Errorf("Surface successor initial invocation mismatch: %v", err)
	}
	refs = append(refs, ir, ar, GlossaryArchiveReference{base + originPath, sum(raw)}, a.Reopen, review)
	if selected.Attempt > 1 {
		raw, err = readCompatibilityFile(root, base+e.validation.RawResponsePath)
		if err != nil {
			return nil, err
		}
		files, ir, ar, err := whitespaceInvocation(root, m, r, selected.Attempt, e.validation.RawResponsePath, raw)
		if err != nil || !bytes.Equal(files["formal/glossary.yaml"], glossary) {
			return nil, fmt.Errorf("Surface successor retry invocation mismatch: %v", err)
		}
		p, err := whitespaceAttemptFromFiles(root, c, m, r, selected.Attempt, files)
		if err != nil || p == nil {
			return nil, fmt.Errorf("Surface successor requires supported exact retry decoder: %v", err)
		}
		decoder = protectedTranslation{Adapter: p}
		refs = append(refs, ir, ar, GlossaryArchiveReference{base + e.validation.RawResponsePath, sum(raw)})
		// The existing WS1 codec reader proves the origin and previous attempts.
		// Observe the immutable refs it consumed for the final exit check.
		history, err := whitespaceHistoryReferences(root, base, r, p, files)
		if err != nil {
			return nil, err
		}
		refs = append(refs, history...)
	} else if e.validation.RawResponsePath != originPath {
		return nil, fmt.Errorf("Surface successor initial raw path mismatch")
	}
	got, err := decoder.Adapter.Restore(string(raw))
	if err != nil || !bytes.Equal(canonicalizeRetranslationArtifactEOF(got), e.candidate) {
		return nil, fmt.Errorf("Surface successor exact candidate inverse mismatch: %v", err)
	}
	if err := validateRetranslationCandidateArtifact(e.candidate); err != nil {
		return nil, err
	}
	if err := ValidateTranslationUnitCandidate(root, c, r.UnitID, locale, e.candidate); err != nil {
		return nil, err
	}
	refs = append(refs, GlossaryArchiveReference{selected.CandidatePath, selected.CandidateSHA256}, GlossaryArchiveReference{selected.ValidationPath, selected.ValidationSHA256})
	return refs, nil
}

// InspectTranslationUnitGenerationBundle reads the existing transport contract.
// It grants neither currentness nor import eligibility.
func InspectTranslationUnitGenerationBundle(bundle []byte) (GenerationBundleManifest, error) {
	m, _, err := readGenerationBundle(bundle)
	return m, err
}

// GenerationImportReceiptReferencePath returns the existing receipt location
// for an inspected, exact Generation manifest. It does not verify receipt
// content or confer import authority.
func GenerationImportReceiptReferencePath(m GenerationBundleManifest) (string, error) {
	if err := ValidateLocaleName(m.Locale); err != nil {
		return "", err
	}
	if err := validateBatchID(m.BatchID); err != nil {
		return "", err
	}
	if m.TaskKind == "translation-unit-retry" && len(m.ExpectedOutputs) != 1 {
		return "", fmt.Errorf("single retry output required")
	}
	dir := filepath.Join("data", "retranslation-runs", m.Locale, m.BatchID)
	return filepath.ToSlash(generationImportReceiptPath(dir, m)), nil
}

// VerifyImportedTranslationUnitGenerationBundle is the read-only continuation
// of an already committed import. The processor still owns current validation.
func VerifyImportedTranslationUnitGenerationBundle(root string, bundle []byte) (*GenerationImportResult, error) {
	m, files, err := readGenerationBundle(bundle)
	if err != nil {
		return nil, err
	}
	if err := ValidateLocaleName(m.Locale); err != nil {
		return nil, err
	}
	if err := validateBatchID(m.BatchID); err != nil {
		return nil, err
	}
	base := "data/retranslation-runs/" + m.Locale + "/" + m.BatchID + "/"
	dir := filepath.Join(root, filepath.FromSlash(base))
	if err := ensureNoGenerationImportPending(dir); err != nil {
		return nil, err
	}
	p, err := GenerationImportReceiptReferencePath(m)
	if err != nil {
		return nil, err
	}
	raw, err := readCompatibilityFile(root, p)
	if err != nil {
		return nil, err
	}
	var r GenerationResultBundleManifest
	if err := contentidentity.StrictJSON(raw, &r); err != nil {
		return nil, err
	}
	if err := checkImportedGenerationIdentity(r, m, bundle, files); err != nil {
		return nil, err
	}
	archive, err := readCompatibilityReference(root, GlossaryArchiveReference{importedGenerationArchive(m.Locale, sum(bundle)), sum(bundle)})
	if err != nil || !bytes.Equal(archive, bundle) {
		return nil, fmt.Errorf("imported Generation archive differs: %v", err)
	}
	byPath := map[string]TransportBundleFile{}
	for _, out := range r.Outputs {
		if _, ok := byPath[out.BundlePath]; ok {
			return nil, fmt.Errorf("duplicate imported output provenance")
		}
		byPath[out.BundlePath] = out
	}
	x := &GenerationImportResult{Locale: m.Locale, BatchID: m.BatchID, TaskKind: m.TaskKind, Attempt: m.Attempt, Provider: r.Provider, Model: r.Model, InputIdentitySHA256: m.InputIdentitySHA256, GenerationBundleSHA256: r.GenerationBundleSHA256}
	for _, out := range m.ExpectedOutputs {
		f, ok := byPath[out.BundlePath]
		path := base + out.InstallPath
		b, err := readCompatibilityReference(root, GlossaryArchiveReference{path, f.SHA256})
		if !ok || err != nil || int64(len(b)) != f.Size {
			return nil, fmt.Errorf("imported output differs: %s", path)
		}
		x.InstalledPaths = append(x.InstalledPaths, path)
	}
	return x, nil
}
