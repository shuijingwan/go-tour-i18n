package i18n

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type generationBundleInput struct {
	path, repositoryPath string
	data                 []byte
}

const representationAuthorityMemberPrefix = "formal/representation-authority/"

func appendRepresentationAuthorityInputs(root string, inputs []generationBundleInput, machine *machineSelection, seen map[string]bool, dependencies *snapshotApprovedDependencies) ([]generationBundleInput, error) {
	refs, err := dependencies.representationReferences(root, machine)
	if err != nil {
		return nil, err
	}
	for _, ref := range refs {
		if seen[ref.SHA256] {
			continue
		}
		data, err := readSnapshotReferencedFile(root, ref.Path)
		if err != nil || sum(data) != ref.SHA256 {
			return nil, fmt.Errorf("machine reconciliation revision authority drift: %s", ref.Path)
		}
		inputs = append(inputs, generationBundleInput{representationAuthorityMemberPrefix + ref.SHA256 + filepath.Ext(ref.Path), ref.Path, data})
		seen[ref.SHA256] = true
	}
	return inputs, nil
}

// Revision feedback applies to the reviewed Snapshot bytes, never a latest
// candidate selected from another batch. Reuse the shared QC evidence boundary.
func revisionGenerationInputs(root string, catalog *Catalog, locale string, selected []RetranslationBatchUnit, transports ...map[string]protectedTranslation) ([]generationBundleInput, error) {
	return revisionGenerationInputsCore(root, catalog, locale, selected, transports, true)
}

func revisionGenerationInputsCore(root string, catalog *Catalog, locale string, selected []RetranslationBatchUnit, transports []map[string]protectedTranslation, surfaceCapability bool, selections ...*ApprovedIntervalSelection) ([]generationBundleInput, error) {
	return revisionGenerationInputsAtPredecessor(root, nil, catalog, locale, selected, transports, surfaceCapability, prepareProcessOutputContext, nil, selections...)
}

// The ordinary entry above always supplies the strict process reader. Snapshot
// owns a separate explicit frozen-decoder reader; this is no caller flag or
// relaxation of process/retry/export currentness. Both paths build current
// projections below and verify the predecessor raw/candidate equality. Only
// Snapshot supplies current for canonical accepted-response membership lookup.
func revisionGenerationInputsAtPredecessor(root string, current, catalog *Catalog, locale string, selected []RetranslationBatchUnit, transports []map[string]protectedTranslation, surfaceCapability bool, predecessorOutput func(string, *Catalog, *Glossary, *RetranslationBatchManifest) (map[string]protectedTranslation, func() error, error), dependencies *snapshotApprovedDependencies, selections ...*ApprovedIntervalSelection) ([]generationBundleInput, error) {
	return revisionGenerationInputsWithBatch(root, current, catalog, locale, "", selected, transports, surfaceCapability, predecessorOutput, dependencies, nil, selections...)
}

func revisionGenerationInputsForBatch(root string, catalog *Catalog, m *RetranslationBatchManifest, transports []map[string]protectedTranslation, surfaceCapability bool, selection *ApprovedIntervalSelection) ([]generationBundleInput, error) {
	if m.ProtectionMode == currentRevisionProtection {
		if selection != nil {
			return nil, fmt.Errorf("current revision does not accept a restricted transport selection")
		}
		var output map[string]protectedTranslation
		if len(transports) > 0 {
			output = transports[0]
		}
		initial := filepath.Join(root, "data/retranslation-runs", m.Locale, m.BatchID, "generation-imports", "initial-manifest.json")
		if _, err := os.Lstat(initial); err == nil {
			g, err := LoadGlossary(root, m.Locale)
			if err != nil {
				return nil, err
			}
			return installedCurrentRevisionInputs(root, catalog, g, m, output)
		} else if !os.IsNotExist(err) {
			return nil, err
		}
		inputs, _, err := currentRevisionInputs(root, catalog, m, output)
		return inputs, err
	}
	if qc033InlineWhitespaceBatch(m.Locale, m.BatchID) && (len(m.Units) != 1 || m.Units[0].RevisionFeedbackSource != "quality_check" || m.Units[0].RepresentationBridge != nil || m.Units[0].RevisionAuthorizationID != "" || selection != nil || m.TransportRecovery != nil) {
		return nil, fmt.Errorf("QC033 inline whitespace requires the exact ordinary QC revision")
	}
	return revisionGenerationInputsWithBatch(root, nil, catalog, m.Locale, m.BatchID, m.Units, transports, surfaceCapability, prepareProcessOutputContext, nil, nil, selection)
}

func revisionGenerationInputsWithBatch(root string, current, catalog *Catalog, locale, batchID string, selected []RetranslationBatchUnit, transports []map[string]protectedTranslation, surfaceCapability bool, predecessorOutput func(string, *Catalog, *Glossary, *RetranslationBatchManifest) (map[string]protectedTranslation, func() error, error), dependencies *snapshotApprovedDependencies, verifiedSurface *verifiedQualityCheckSurfaceReopen, selections ...*ApprovedIntervalSelection) ([]generationBundleInput, error) {
	var inputs []generationBundleInput
	var output map[string]protectedTranslation
	if len(transports) > 0 {
		output = transports[0]
	}
	var approvedSelection *ApprovedIntervalSelection
	if len(selections) > 0 {
		approvedSelection = selections[0]
	}
	if approvedSelection != nil {
		inputs = append(inputs, generationBundleInput{approvedIntervalSelectionMember, "", approvedSelection.bytes})
	}
	evaluation := newQualityCheckEvaluation(root, locale, catalog)
	type predecessorScope struct {
		catalog  *Catalog
		snapshot string
	}
	scopedEvaluations := map[predecessorScope]*qualityCheckEvaluation{}
	var installed *selectedImportedInvocation
	var installedCompatibility *PreparedGlossaryCompatibility
	// Current-validation and integrated Surface consume an immutable, complete
	// frozen A graph. Reuse only within this call and re-observe exact refs
	// before returning. Legacy Surface, ordinary QC and Preview are unchanged.
	type currentScope struct {
		catalog    *Catalog
		receipt    *QualityCheckSurfaceReopen
		evaluation *qualityCheckEvaluation
		integrated *verifiedQualityCheckSurfaceReopen
	}
	currentScopes := map[string]currentScope{}
	bridgeScopes := map[GlossaryArchiveReference]*QualityCheckSurfaceReopen{}
	bridgeOutputs := map[GlossaryArchiveReference]map[string]protectedTranslation{}
	seenSnapshots := map[string]bool{}
	seenSurfaceReferences := map[string]bool{}
	glossary, err := LoadGlossary(root, locale)
	if err != nil {
		return nil, err
	}
	// A QC successor can review several candidates from the same earlier
	// current-validation batch. Reuse the existing process projection boundary,
	// including its final fresh authority reconstruction, once per batch/scope.
	type outputScope struct {
		catalog *Catalog
		batch   string
	}
	predecessorOutputs := map[outputScope]map[string]protectedTranslation{}
	var outputChecks []func() error
	var historicalChecks []*bridgeResponseLineage
	feedbackRefs := map[string][]byte{}
	for _, record := range selected {
		if record.RevisionFeedbackSource != "quality_check" {
			continue
		}
		path := "data/quality-check-snapshots/" + locale + "/" + record.PreviousSnapshotID + "/manifest.json"
		if _, ok := feedbackRefs[path]; ok {
			continue
		}
		refs, err := qualityCheckFinalizationInputs(root, locale, record.PreviousSnapshotID, map[string]bool{})
		if err != nil {
			return nil, err
		}
		for _, ref := range append(refs, QualityCheckFinalizationInput{Path: path}) {
			b, err := readSnapshotReferencedFile(root, ref.Path)
			if err != nil || (ref.SHA256 != "" && sum(b) != ref.SHA256) {
				return nil, fmt.Errorf("QC revision feedback changed: %s", ref.Path)
			}
			feedbackRefs[ref.Path] = b
		}
	}
	for _, record := range selected {
		predecessorID := record.UnitID
		predecessorCatalog := catalog
		var successor *QualityCheckSurfaceReopen
		cached, reused := currentScopes[record.RevisionAuthorizationID]
		var unitEvaluation *qualityCheckEvaluation
		if reused && (record.RevisionFeedbackSource == CurrentValidationRevisionFeedback && cached.integrated == nil ||
			record.RevisionFeedbackSource == "surface_review" && cached.integrated != nil) {
			predecessorCatalog, successor, unitEvaluation = cached.catalog, cached.receipt, cached.evaluation
			predecessorID = successor.predecessorUnitID(record.UnitID)
		} else {
			var integrated *verifiedQualityCheckSurfaceReopen
			if record.RevisionFeedbackSource == "surface_review" {
				checked := verifiedSurface
				if checked == nil {
					checked, err = verifyQualityCheckSurfaceReopen(root, catalog, locale, record.RevisionAuthorizationID, false)
					if err != nil {
						return nil, err
					}
				}
				successor = checked.receipt
				if successor.Locale != locale || successor.ReopenID != record.RevisionAuthorizationID || successor.PreviousSnapshotID != record.PreviousSnapshotID || successor.revisionFeedbackSource() != record.RevisionFeedbackSource {
					return nil, fmt.Errorf("Surface revision verified scope mismatch")
				}
				if successor.IntegratedAuthority != nil {
					if checked.integratedHistory == nil || checked.integratedPredecessor == nil {
						return nil, fmt.Errorf("verified Surface predecessor required")
					}
					integrated = checked
					predecessorCatalog = checked.integratedPredecessor
				} else if verifiedSurface != nil {
					return nil, fmt.Errorf("verified Surface proof is not integrated")
				}
				predecessorID = successor.predecessorUnitID(record.UnitID)
			} else if isReopenFeedback(record.RevisionFeedbackSource) {
				var err error
				predecessorCatalog, successor, err = surfaceRevisionCatalog(root, catalog, locale, record.RevisionAuthorizationID)
				if err != nil {
					return nil, err
				}
				predecessorID = successor.predecessorUnitID(record.UnitID)
			}
			if isFreshRepresentationGeneration(successor) {
				if len(selected) != 1 || approvedSelection != nil {
					return nil, fmt.Errorf("fresh Generation requires one current Page and exclusive authority")
				}
				fresh, err := freshRepresentationGenerationInputs(root, catalog, locale, record, successor, glossary)
				if err != nil {
					return nil, err
				}
				inputs = append(inputs, fresh...)
				continue
			}
			unitEvaluation = evaluation
			if successor != nil && successor.originalQCReplacement() {
				unitEvaluation = newQualityCheckEvaluation(root, locale, predecessorCatalog)
			}
			if successor != nil && !successor.originalQCReplacement() && integrated == nil {
				// Frozen reopen proof was checked above. Resolve its complete package
				// from that exact finalization before reading effective A: an unscoped
				// CLI inventory otherwise looks in Tour's authorization namespace.
				// Reuse the existing evaluation boundary for units of the same scope;
				// never mutate the caller or infer away an explicitly different scope.
				key := predecessorScope{predecessorCatalog, record.PreviousSnapshotID}
				if cached := scopedEvaluations[key]; cached != nil {
					unitEvaluation = cached
				} else {
					scoped, registered, err := SelectFinalizedTranslationPackage(root, predecessorCatalog, locale, record.PreviousSnapshotID)
					if err != nil {
						return nil, err
					}
					if registered {
						predecessorCatalog = scoped
					}
					if predecessorCatalog != catalog {
						unitEvaluation = newQualityCheckEvaluation(root, locale, predecessorCatalog)
					}
					scopedEvaluations[key] = unitEvaluation
				}
			}
			if successor != nil && successor.AuthoritySource == CurrentValidationAuthority {
				// surfaceRevisionCatalog has just verified this receipt's complete
				// frozen A graph. Consume that exact graph rather than rediscovering
				// the same historical finalization for every transport reconstruction.
				// currentScopes below still rechecks all refs before returning.
				assessment, err := decodeCurrentValidationAssessment(successor.CurrentValidation)
				if err != nil {
					return nil, err
				}
				if assessment.Historical.Finalization.SnapshotID != record.PreviousSnapshotID {
					return nil, fmt.Errorf("current-validation original predecessor mismatch")
				}
				if current != nil && dependencies != nil {
					predecessorCatalog, err = bindSnapshotCurrentValidationPredecessor(root, current, predecessorCatalog, successor, assessment)
					if err != nil {
						return nil, err
					}
				}
				unitEvaluation = currentValidationPredecessorEvaluation(root, predecessorCatalog, locale)
				if err := unitEvaluation.materializeOriginalFinalization(&assessment.Historical); err != nil {
					return nil, err
				}
			}
			if integrated != nil {
				// The complete historical A graph was authenticated by the Reopen
				// reader. Only the selected Unit's evidence/decoder is read below.
				unitEvaluation = newQualityCheckEvaluation(root, locale, predecessorCatalog)
				unitEvaluation.originalOnly = true
				if err := unitEvaluation.materializeOriginalFinalization(integrated.integratedHistory); err != nil {
					return nil, err
				}
				currentScopes[record.RevisionAuthorizationID] = currentScope{catalog: predecessorCatalog, receipt: successor, evaluation: unitEvaluation, integrated: integrated}
			}
			if record.RevisionFeedbackSource == CurrentValidationRevisionFeedback {
				if successor == nil || successor.AuthoritySource != CurrentValidationAuthority {
					return nil, fmt.Errorf("current-validation revision authority mismatch")
				}
				currentScopes[record.RevisionAuthorizationID] = currentScope{catalog: predecessorCatalog, receipt: successor, evaluation: unitEvaluation}
			}
		}
		if successor != nil && (successor.PreviousSnapshotID != record.PreviousSnapshotID || successor.ReopenID != record.RevisionAuthorizationID) {
			return nil, fmt.Errorf("revision predecessor scope mismatch")
		}
		var validatedBridge *QualityCheckSurfaceReopen
		var predecessor *QualityCheckSnapshotUnit
		var result effectiveQualityCheckResult
		var ok bool
		if record.RepresentationBridge != nil {
			// The canonical bridge builder already validated the complete QC
			// lineage and these exact predecessor bytes in this invocation.
			// Consume that same graph, not a second independent historical scan.
			validatedBridge = bridgeScopes[*record.RepresentationBridge]
			if validatedBridge == nil {
				var outputs map[string]protectedTranslation
				validatedBridge, outputs, err = readSameUnitBridgeForInvocation(root, catalog, locale, *record.RepresentationBridge, batchID)
				if err != nil {
					return nil, err
				}
				bridgeScopes[*record.RepresentationBridge] = validatedBridge
				bridgeOutputs[*record.RepresentationBridge] = outputs
			}
			if !exactBridgeRecordScope(selected, *record.RepresentationBridge, validatedBridge) {
				return nil, fmt.Errorf("bridge QC scope mismatch")
			}
			p := bridgeOutputs[*record.RepresentationBridge][record.UnitID]
			if p.Adapter == nil {
				return nil, fmt.Errorf("bridge selected decoder missing")
			}
			if output != nil {
				output[record.UnitID] = p
			}
			for _, q := range validatedBridge.Units {
				if q.UnitID == predecessorID {
					copy := q.Snapshot
					predecessor = &copy
					result = effectiveQualityCheckResult{rating: q.PreviousRating, finding: q.Finding, rubric: TranslationQualityRubric, snapshotID: record.PreviousSnapshotID, unit: q.Snapshot}
					ok = true
				}
			}
		} else {
			snapshot, results, err := unitEvaluation.loadEffectiveQualityCheckResults(record.PreviousSnapshotID, map[string]bool{})
			if err != nil {
				return nil, err
			}
			for i := range snapshot.Units {
				if snapshot.Units[i].UnitID == predecessorID {
					predecessor = &snapshot.Units[i]
				}
			}
			result, ok = results[predecessorID]
		}
		if predecessor == nil || predecessor.UnitKind != record.UnitKind || predecessor.SourcePath != record.SourcePath || predecessor.SourceSHA256 != record.SourceSHA256 {
			return nil, fmt.Errorf("%s: revision predecessor source identity mismatch", record.UnitID)
		}
		if !ok || result.rubric != TranslationQualityRubric || !qualityCheckSnapshotIdentityMatches(*predecessor, result.unit) || result.rating != record.PreviousRating {
			return nil, fmt.Errorf("%s: revision finding candidate identity mismatch", record.UnitID)
		}
		switch record.RevisionFeedbackSource {
		case "quality_check":
			if result.rating == "A" || result.finding == "" || result.finding != record.PreviousFinding {
				return nil, fmt.Errorf("%s: revision finding authorization mismatch", record.UnitID)
			}
		case "surface_review", PreviewRevisionFeedback, QCRepresentationFeedback, RepresentationRevisionFeedback, CurrentValidationRevisionFeedback:
			reopen := successor
			ref := reopen.revisionEvidence()
			matches := false
			for _, unit := range reopen.Units {
				if unit.UnitID == record.UnitID && qualityCheckSnapshotIdentityMatches(unit.Snapshot, *predecessor) {
					matches = true
				}
			}
			ratingMatches := result.rating == "A"
			if reopen.AuthoritySource == "quality-check" {
				ratingMatches = (result.rating == "B" || result.rating == "C" || result.rating == "D") && result.finding == record.PreviousFinding
			}
			if !matches || record.RevisionFeedbackSource != reopen.revisionFeedbackSource() || !ratingMatches || reopen.PreviousSnapshotID != record.PreviousSnapshotID || reopen.findingForUnit(record.UnitID) != record.PreviousFinding || ref.Path != record.PreviousReviewPath || ref.SHA256 != record.PreviousReviewSHA256 || reopen.UnitCount != len(selected) {
				return nil, fmt.Errorf("%s: Surface revision authorization mismatch", record.UnitID)
			}
			refs := []GlossaryArchiveReference{{Path: filepath.ToSlash(filepath.Join("data", "quality-check-reopens", locale, reopen.ReopenID+".json"))}}
			if reopen.PreviewFailure != nil {
				refs = append(refs, *reopen.PreviewFailure)
				path := "docs/PREVIEW_TU_FAILURE.md"
				if !seenSurfaceReferences[path] {
					data, err := readSnapshotReferencedFile(root, path)
					if err != nil {
						return nil, err
					}
					inputs = append(inputs, generationBundleInput{"authority/" + path, path, data})
					seenSurfaceReferences[path] = true
				}
			}
			if reopen.ReplacementContext != nil {
				refs = append(refs, reopen.ReplacementContext.HistoricalDocuments)
				if a := reopen.ReplacementContext.QualityCheck; a != nil {
					refs = append(refs, a.Snapshot, a.Results, a.EngineeringProof)
				} else if a := reopen.ReplacementContext.Machine; a != nil {
					refs = append(refs, a.Options.Impact, a.OriginalRaw, a.OriginalManifest, a.OriginalResult)
				} else {
					refs = append(refs, reopen.ReplacementContext.PredecessorReopen)
				}
				path := "docs/TRANSLATION_UNIT_REPLACEMENT.md"
				if !seenSurfaceReferences[path] {
					data, err := readSnapshotReferencedFile(root, path)
					if err != nil {
						return nil, err
					}
					inputs = append(inputs, generationBundleInput{"authority/" + path, path, data})
					seenSurfaceReferences[path] = true
				}
			}
			for _, ref := range refs {
				data, err := readSnapshotReferencedFile(root, ref.Path)
				if err != nil || (ref.SHA256 != "" && sum(data) != ref.SHA256) {
					return nil, fmt.Errorf("replacement/reopen input stale")
				}
				hash := sum(data)
				if !seenSurfaceReferences[hash] {
					inputs = append(inputs, generationBundleInput{"formal/surface-authority/" + hash + ".txt", ref.Path, data})
					seenSurfaceReferences[hash] = true
				}
			}
			if reopen.IntegratedAuthority != nil {
				for _, ref := range surfaceAuthorityReferences(reopen.IntegratedAuthority) {
					if seenSurfaceReferences[ref.SHA256] {
						continue
					}
					data, err := readSnapshotReferencedFile(root, ref.Path)
					if err != nil || sum(data) != ref.SHA256 {
						return nil, fmt.Errorf("Surface authority input stale: %s", ref.Path)
					}
					inputs = append(inputs, generationBundleInput{"formal/surface-authority/" + ref.SHA256 + ".txt", ref.Path, data})
					seenSurfaceReferences[ref.SHA256] = true
				}
			}
		default:
			return nil, fmt.Errorf("%s: missing revision finding authorization", record.UnitID)
		}
		var evidence *snapshotUnitRepositoryEvidence
		var err error
		var sealedOrdinary bool
		if current != nil && dependencies != nil && record.RevisionFeedbackSource == CurrentValidationRevisionFeedback &&
			record.UnitID == predecessor.UnitID && approvedSelection.entry(record.UnitID) == nil &&
			dependencies.archive[currentValidationBridgeMember(record)] == nil &&
			dependencies.archive[commentTransportPath(record)] == nil &&
			dependencies.archive["formal/historical-protected-candidates/"+filepath.Base(record.InputPath)] == nil {
			// The imported archive declares an ordinary baseline for this Unit.
			// Read its sealed predecessor; the ordinary inverse below is still required.
			evidence, err = unitEvaluation.readSealedMachinePredecessor(record.PreviousSnapshotID, *predecessor,
				dependencies.archive["formal/protected-candidates/"+filepath.Base(record.InputPath)])
			sealedOrdinary = evidence != nil
		}
		if err == nil && evidence == nil {
			evidence, err = unitEvaluation.readSnapshotUnitRepositoryEvidence(record.PreviousSnapshotID, *predecessor)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: revision predecessor candidate: %w", record.UnitID, err)
		}
		inputs = append(inputs, generationBundleInput{"formal/candidates/" + filepath.Base(record.InputPath), predecessor.CandidatePath, evidence.candidate})
		// The passed validation identifies the exact raw-response attempt that
		// produced the reviewed candidate. Never reverse-protect restored prose.
		name := filepath.Base(evidence.record.InputPath)
		attempt, err := retryValidationAttemptForExtension(evidence.validation.RawResponsePath, strings.TrimSuffix(name, filepath.Ext(name)), filepath.Ext(name))
		if err != nil || attempt != predecessor.Attempt || evidence.validation.Status != "passed" {
			return nil, fmt.Errorf("%s: predecessor raw response attempt mismatch", record.UnitID)
		}
		rawPath := filepath.ToSlash(filepath.Join("data", "retranslation-runs", locale, predecessor.SelectedBatchID, evidence.validation.RawResponsePath))
		if evidence.machine != nil {
			rawPath = evidence.machine.unit.CurrentRaw.Path
			inputs, err = appendRepresentationAuthorityInputs(root, inputs, evidence.machine, seenSurfaceReferences, dependencies)
			if err != nil {
				return nil, err
			}
		}
		raw, err := readSnapshotReferencedFile(root, rawPath)
		if err != nil {
			return nil, fmt.Errorf("%s: predecessor raw response: %w", record.UnitID, err)
		}
		protected, err := prepareTranslationUnitInput(evidence.unit, glossary)
		if err != nil {
			return nil, err
		}
		restored, failures := protected.restore(string(raw))
		candidate := []byte(restored)
		batch, err := readRetranslationProcessManifest(evidence.batchDir, locale, predecessor.SelectedBatchID)
		if err != nil {
			return nil, err
		}
		if batch.ArtifactEOF == retranslationArtifactEOFSingleLF {
			if err := validateRetranslationArtifactEOF(raw); err != nil {
				return nil, fmt.Errorf("%s: predecessor raw response EOF: %w", record.UnitID, err)
			}
			candidate = canonicalizeRetranslationArtifactEOF(candidate)
		}
		if sealedOrdinary && (len(failures) != 0 || !bytes.Equal(candidate, evidence.candidate)) {
			return nil, fmt.Errorf("%s: archived ordinary predecessor raw does not restore to Snapshot candidate", record.UnitID)
		}
		// Selected WS1 raw has an exact imported-attempt decoder, not ordinary
		// Page tokens. This proves history only: Surface capability below must
		// still replace this deletion-only baseline with its explicit region codec.
		var whitespace *attemptWhitespaceResponse
		if record.RevisionFeedbackSource == "surface_review" && evidence.machine == nil {
			whitespace, _, err = importedWhitespaceAttempt(root, predecessorCatalog, batch, evidence.record, predecessor.Attempt, evidence.validation.RawResponsePath, raw)
			if err != nil {
				return nil, fmt.Errorf("%s: predecessor WS1 invocation: %w", record.UnitID, err)
			}
			if whitespace != nil {
				text, tokens, err := whitespace.ProtectedInput(glossary)
				if err != nil {
					return nil, err
				}
				protected = protectedTranslation{Text: text, Tokens: tokens, Adapter: whitespace}
				restored, failures = protected.restore(string(raw))
				candidate = canonicalizeRetranslationArtifactEOF([]byte(restored))
			}
		}
		// QC and Surface need only this selected predecessor's response baseline.
		// An exact ordinary inverse already proves it; discovering a historical
		// projection would unnecessarily recheck unselected batch siblings. Surface
		// restricted outputs use their selected archived origin below; other
		// feedback retains the complete process reader.
		exactSelectedRestore := (record.RevisionFeedbackSource == "quality_check" || record.RevisionFeedbackSource == "surface_review") && len(failures) == 0 && bytes.Equal(candidate, evidence.candidate)
		if validatedBridge != nil {
			// Reuse the exact old-raw restore established by the full canonical
			// bridge reconstruction above, only after fresh raw/candidate/evidence
			// reads match that immutable binding. This is not prior-PASS carry.
			bound := false
			for _, b := range validatedBridge.SameUnitBridge.Bindings {
				if b.UnitID == record.UnitID && b.Raw.Path == rawPath && b.Raw.SHA256 == sum(raw) && b.FormalInputSHA256 == evidence.record.InputSHA256 && predecessor.Attempt == evidence.validation.Attempt {
					bound = true
				}
			}
			if !bound || sum(evidence.candidate) != predecessor.CandidateSHA256 {
				return nil, fmt.Errorf("bridge predecessor restore binding drift")
			}
			candidate, failures = evidence.candidate, nil
		} else if record.RevisionFeedbackSource == "surface_review" && (evidence.record.RevisionFeedbackSource == CurrentValidationRevisionFeedback || batch.ProtectionMode == currentRevisionProtection) && !exactSelectedRestore {
			// This selected response's sealed archive owns its decoder. The old
			// process entry builds the entire predecessor batch (possibly another
			// 32-Unit scope), which is not this Surface reopen's correction scope.
			read := func(path string) ([]byte, error) {
				b, err := readSnapshotReferencedFile(root, path)
				if err != nil {
					return nil, err
				}
				key := "formal/current-validation-predecessor-dependencies/" + sum([]byte(path+"\n"+sum(b))) + "-" + filepath.Base(path)
				if !seenSurfaceReferences[key] {
					inputs = append(inputs, generationBundleInput{key, path, b})
					seenSurfaceReferences[key] = true
				}
				return b, nil
			}
			var template []byte
			protected, template, err = surfaceTransportOrigin(root, predecessorCatalog, glossary, locale, record, *predecessor, evidence, raw, read)
			if err != nil {
				return nil, err
			}
			restored, failures = protected.restore(string(template))
			candidate = []byte(restored)
			if batch.ArtifactEOF == retranslationArtifactEOFSingleLF {
				candidate = canonicalizeRetranslationArtifactEOF(candidate)
			}
		} else if evidence.record.RevisionFeedbackSource == CurrentValidationRevisionFeedback && !exactSelectedRestore {
			key := outputScope{predecessorCatalog, evidence.batchDir}
			projections, ok := predecessorOutputs[key]
			if !ok {
				var check func() error
				projections, check, err = predecessorOutput(evidence.batchDir, predecessorCatalog, glossary, batch)
				if err != nil {
					return nil, err
				}
				predecessorOutputs[key] = projections
				if check != nil {
					outputChecks = append(outputChecks, check)
				}
			}
			if p := projections[record.UnitID]; p.Adapter != nil {
				protected = p
			}
			restored, failures = protected.restore(string(raw))
			candidate = []byte(restored)
			if batch.ArtifactEOF == retranslationArtifactEOFSingleLF {
				candidate = canonicalizeRetranslationArtifactEOF(candidate)
			}
		}
		inherited := false
		inlineWhitespace := qc033InlineWhitespaceBatch(locale, batchID)
		if whitespace == nil && record.RepresentationBridge == nil && hasInheritedBridgePredecessor(record) && batch.ProtectionMode != currentRevisionProtection {
			lineageCatalog := catalog
			if record.RevisionFeedbackSource == "surface_review" && currentScopes[record.RevisionAuthorizationID].integrated != nil {
				// The verified integrated Reopen owns the historical response
				// world. Use that same owner as the capability builder, not
				// the outer current inventory. Fresh eligibility and all
				// immutable lineage checks remain independent.
				lineageCatalog = predecessorCatalog
			}
			decoder, lineage, err := inheritedBridgeOutput(root, lineageCatalog, glossary, locale, record, batchID)
			if err != nil {
				return nil, err
			}
			if lineage != nil {
				inherited = true
				protected = decoder
				if record.RevisionFeedbackSource == "quality_check" && output != nil {
					output[record.UnitID] = decoder
				}
				response := string(raw)
				if inlineWhitespace {
					response = decoder.Text
				}
				restored, failures = protected.restore(response)
				candidate = []byte(restored)
				if batch.ArtifactEOF == retranslationArtifactEOFSingleLF {
					candidate = canonicalizeRetranslationArtifactEOF(candidate)
				}
				historicalChecks = append(historicalChecks, lineage)
				inputs = append(inputs, generationBundleInput{"formal/representation-lineage/" + record.UnitID + ".json", "", mustJSON(lineage)})
			}
		}
		if len(failures) == 0 && !bytes.Equal(candidate, evidence.candidate) && !inherited && evidence.record.RevisionFeedbackSource != CurrentValidationRevisionFeedback {
			input, check, err := prepareQCPageBoundaryPredecessor(root, record, batch, evidence, protected, raw, []byte(restored))
			if err != nil {
				return nil, err
			}
			if input != nil {
				inputs = append(inputs, *input)
				outputChecks = append(outputChecks, check)
				candidate = evidence.candidate // Normalized bytes were checked against the exact reviewed candidate.
			}
		}
		var approvedProof *ApprovedIntervalTransport
		if approvedSelection.entry(record.UnitID) != nil {
			approvedCatalog := catalog
			if p := predecessorCatalog.snapshotConsumedFresh(); current != nil && dependencies != nil && p != nil && p.bridgeCurrent != nil && p.bridgeSnapshot != nil {
				// Legacy provenance reopens the same historical machine proof.
				// Keep its verified owner without changing this caller's adapters.
				scoped := *catalog
				scoped.CandidateSnapshotConsumedFresh = p
				approvedCatalog = &scoped
			}
			approvedProof, err = buildApprovedIntervalTransport(root, approvedCatalog, glossary, locale, record, successor, *predecessor, evidence, approvedSelection, dependencies)
			if err != nil {
				return nil, err
			}
			candidate, failures = evidence.candidate, nil
		}
		var recovery *CurrentValidationPredecessor
		if (len(failures) != 0 || !bytes.Equal(candidate, evidence.candidate)) && successor != nil && successor.AuthoritySource == CurrentValidationAuthority {
			proof, err := inspectCurrentValidationPredecessor(root, catalog, predecessorCatalog, glossary, locale, selected, record, successor, *predecessor, evidence, current)
			if err != nil {
				return nil, err
			}
			if proof.RecoveryClass != "DETERMINISTIC_REBASE_PASS" {
				return nil, currentValidationTransportFailure(proof, raw)
			}
			recovery = &proof
			candidate, failures = evidence.candidate, nil
		}
		baseline := raw
		baselineRepositoryPath := rawPath
		if (len(failures) != 0 || !bytes.Equal(candidate, evidence.candidate)) && record.RevisionFeedbackSource == "quality_check" &&
			record.RepresentationBridge == nil && !inherited && evidence.machine == nil && evidence.unit.Adapter == nil {
			if installed == nil {
				installed, installedCompatibility, err = installedRevisionCompatibility(root, predecessorCatalog, locale, batchID)
				if err != nil {
					return nil, err
				}
			}
			compatibility := unitEvaluation.compatibility
			if installed != nil {
				compatibility = installedCompatibility
			}
			proof := revisionProtectionProof{selected: *predecessor}
			baseline, err = compatibleRevisionBaseline(root, predecessorCatalog, compatibility, batch, &proof, evidence, glossary, protected, raw)
			if err != nil {
				return nil, fmt.Errorf("%s: predecessor protected raw response does not restore to Snapshot candidate: %w", record.UnitID, err)
			}
			chain := generationBundleInput{revisionCompatibilityPrefix + name + ".json", "", mustJSON(proof.chain)}
			history := generationBundleInput{"formal/historical-protected-candidates/" + name, rawPath, raw}
			if len(proof.chain) == 0 || installed != nil && (!bytes.Equal(installed.files[chain.path], chain.data) ||
				!bytes.Equal(installed.files[history.path], raw) || !bytes.Equal(installed.files["formal/protected-candidates/"+name], baseline)) {
				return nil, fmt.Errorf("%s: missing or changed revision protection evidence", record.UnitID)
			}
			inputs = append(inputs, chain, history)
			baselineRepositoryPath = ""
			restored, failures = protected.restore(string(baseline))
			candidate = []byte(restored)
			if batch.ArtifactEOF == retranslationArtifactEOFSingleLF {
				candidate = canonicalizeRetranslationArtifactEOF(candidate)
			}
		}
		if len(failures) != 0 || !bytes.Equal(candidate, evidence.candidate) {
			return nil, fmt.Errorf("%s: predecessor protected raw response does not restore to Snapshot candidate: %s", record.UnitID, strings.Join(failures, "; "))
		}
		if inlineWhitespace {
			if !inherited {
				return nil, fmt.Errorf("QC033 inline whitespace requires the frozen WS1 lineage")
			}
			baseline, baselineRepositoryPath = []byte(protected.Text), ""
			inputs = append(inputs, generationBundleInput{"formal/historical-protected-candidates/" + filepath.Base(record.InputPath), rawPath, raw})
			for _, path := range []string{"internal/i18n/qc033_inline_whitespace.go", "internal/sitecontent/qc033_inline_whitespace.go"} {
				data, err := readSnapshotReferencedFile(root, path)
				if err != nil {
					return nil, err
				}
				inputs = append(inputs, generationBundleInput{"authority/" + path, path, data})
			}
			if output != nil {
				output[record.UnitID] = protected
			}
		}
		if recovery != nil {
			for _, implementation := range currentValidationPredecessorImplementationPaths {
				key := "formal/current-validation-predecessor-implementation/" + implementation
				if !seenSurfaceReferences[key] {
					b, err := readSnapshotReferencedFile(root, implementation)
					if err != nil {
						return nil, err
					}
					expected := ""
					for _, ref := range recovery.ImplementationInputs {
						if ref.Path == implementation {
							expected = ref.SHA256
						}
					}
					if expected == "" || sum(b) != expected {
						return nil, fmt.Errorf("recovery implementation changed during construction")
					}
					inputs = append(inputs, generationBundleInput{key, implementation, b})
					seenSurfaceReferences[key] = true
				}
			}
			baseline, baselineRepositoryPath = []byte(recovery.Template), ""
			inputs = append(inputs, generationBundleInput{"formal/current-validation-predecessor-transport/" + filepath.Base(record.InputPath) + ".json", "", mustJSON(recovery)})
			inputs = append(inputs, generationBundleInput{"formal/historical-protected-candidates/" + filepath.Base(record.InputPath), rawPath, raw})
			for _, ref := range recovery.Dependencies {
				resolved, data, err := readHistoricalBridgeReference(root, locale, ref)
				if err != nil {
					return nil, err
				}
				key := "formal/current-validation-predecessor-dependencies/" + sum([]byte(ref.Path+"\n"+ref.SHA256)) + "-" + filepath.Base(ref.Path)
				if !seenSurfaceReferences[key] {
					inputs = append(inputs, generationBundleInput{key, resolved.Path, data})
					seenSurfaceReferences[key] = true
				}
			}
			historicalChecks = append(historicalChecks, recovery.lineage)
			if output != nil {
				output[record.UnitID] = recovery.output
			}
		}

		if successor != nil && successor.AuthoritySource == CurrentValidationAuthority {
			current, err := catalog.Unit(record.UnitID)
			if err != nil {
				return nil, err
			}
			projection, err := buildCommentRevisionTransport(root, catalog, glossary, locale, current, successor, evidence.candidate)
			if err != nil {
				return nil, err
			}
			if projection != nil {
				baseline = canonicalizeRetranslationArtifactEOF([]byte(projection.Text))
				baselineRepositoryPath = ""
				inputs = append(inputs, generationBundleInput{commentTransportPath(record), "", mustJSON(projection)})
				if recovery == nil {
					inputs = append(inputs, generationBundleInput{"formal/historical-protected-candidates/" + filepath.Base(record.InputPath), rawPath, raw})
				}
				if output != nil {
					text, tokens, err := projection.ProtectedInput(glossary)
					if err != nil {
						return nil, err
					}
					output[record.UnitID] = protectedTranslation{Text: text, Tokens: tokens, Adapter: projection}
				}
			}
		}
		if predecessorID != record.UnitID {
			current, err := catalog.Unit(record.UnitID)
			if err != nil {
				return nil, err
			}
			a, ok := current.Adapter.(ReplacementRevisionAdapter)
			if !ok {
				return nil, fmt.Errorf("replacement adapter cannot bind current protected predecessor")
			}
			if successor != nil && successor.AuthoritySource == RepresentationMachineAuthority {
				ua, ok := current.Adapter.(RepresentationRevisionAdapter)
				if !ok {
					return nil, fmt.Errorf("missing unbindable revision adapter")
				}
				failure, scaffold, proofErr := ua.UnbindableRevision(evidence.unit.Adapter, raw)
				if proofErr != nil {
					return nil, proofErr
				}
				bound := successor.ReplacementContext.Machine
				if !bytes.Equal(mustJSON(failure), mustJSON(bound.Failure)) || sum(scaffold) != bound.ScaffoldSHA256 {
					return nil, fmt.Errorf("unbindable revision scaffold/finding drift")
				}
				baseline = scaffold
				inputs = append(inputs, generationBundleInput{"formal/representation-revision-scope.json", "", mustJSON(bound)})
			} else {
				baseline, err = a.RebaseRevisionPredecessor(evidence.unit.Adapter, raw)
			}
			if err != nil {
				return nil, err
			}
			inputs = append(inputs, generationBundleInput{"formal/historical-protected-candidates/" + filepath.Base(record.InputPath), rawPath, raw})
			baselineRepositoryPath = "" // deterministic derived input, not archived raw bytes
		}
		if record.RepresentationBridge != nil {
			receipt := validatedBridge
			bound := false
			for _, unit := range receipt.Units {
				if unit.UnitID == record.UnitID && record.RevisionFeedbackSource == "quality_check" && receipt.PreviousSnapshotID == record.PreviousSnapshotID && unit.PreviousRating == record.PreviousRating && unit.Finding == record.PreviousFinding && qualityCheckSnapshotIdentityMatches(unit.Snapshot, *predecessor) {
					bound = true
				}
			}
			if !bound {
				return nil, fmt.Errorf("bridge Bundle per-Unit QC authority mismatch")
			}
			for _, binding := range receipt.SameUnitBridge.Bindings {
				if binding.UnitID == record.UnitID {
					baseline = []byte(binding.Template)
				}
			}
			for _, binding := range receipt.SameUnitBridge.Bindings {
				if binding.UnitID == record.UnitID {
					archive, err := readSnapshotReferencedFile(root, binding.Archive.Path)
					if err != nil || sum(archive) != binding.Archive.SHA256 {
						return nil, fmt.Errorf("bridge archive drift")
					}
					_, files, err := readGenerationBundle(archive)
					if err != nil || sum(files[binding.TransportMember]) != binding.TransportSHA256 {
						return nil, fmt.Errorf("bridge transport member drift")
					}
					inputs = append(inputs, generationBundleInput{"formal/representation-bridge/transport/" + record.UnitID + ".json", "", files[binding.TransportMember]})
				}
			}
			baselineRepositoryPath = ""
			inputs = append(inputs, generationBundleInput{"formal/historical-protected-candidates/" + filepath.Base(record.InputPath), rawPath, raw}, generationBundleInput{"formal/representation-bridge/" + record.UnitID + ".json", record.RepresentationBridge.Path, bridgeReceiptBytes(receipt)})
			// The invocation reader checks the complete receipt once on entry
			// and again before output, including its immutable history.
		}
		if approvedProof != nil {
			baseline, baselineRepositoryPath = []byte(approvedProof.Projection.Text), ""
			inputs = append(inputs, generationBundleInput{approvedIntervalProofMember(record.UnitID), "", mustJSON(approvedProof)}, generationBundleInput{"formal/historical-protected-candidates/" + filepath.Base(record.InputPath), rawPath, raw})
			if output != nil {
				output[record.UnitID] = approvedProof.output
			}
		}
		validation, err := readSnapshotReferencedFile(root, predecessor.ValidationPath)
		if err != nil || sum(validation) != predecessor.ValidationSHA256 {
			return nil, fmt.Errorf("%s: predecessor validation identity mismatch", record.UnitID)
		}
		inputs = append(inputs,
			generationBundleInput{"formal/protected-candidates/" + filepath.Base(record.InputPath), baselineRepositoryPath, baseline},
			generationBundleInput{"formal/predecessors/" + record.PreviousSnapshotID + "/validation/" + filepath.Base(record.InputPath) + ".json", predecessor.ValidationPath, validation},
		)
		if !seenSnapshots[record.PreviousSnapshotID] {
			path := filepath.ToSlash(filepath.Join("data", "quality-check-snapshots", locale, record.PreviousSnapshotID, "manifest.json"))
			data, err := readSnapshotReferencedFile(root, path)
			if err != nil {
				return nil, err
			}
			inputs = append(inputs, generationBundleInput{"formal/predecessors/" + record.PreviousSnapshotID + "/manifest.json", path, data})
			seenSnapshots[record.PreviousSnapshotID] = true
		}
	}
	if surfaceCapability {
		inputs, err = applySurfaceTransport(root, catalog, locale, selected, inputs)
		if err != nil {
			return nil, err
		}
	}
	for _, p := range historicalChecks {
		if err := p.check(root, locale); err != nil {
			return nil, err
		}
	}
	for _, check := range outputChecks {
		if err := check(); err != nil {
			return nil, err
		}
	}
	for path, want := range feedbackRefs {
		got, err := readSnapshotReferencedFile(root, path)
		if err != nil || !bytes.Equal(got, want) {
			return nil, fmt.Errorf("QC revision feedback changed during projection: %s", path)
		}
	}
	if len(predecessorOutputs) > 0 || len(selected) > 0 {
		for _, input := range inputs {
			if input.repositoryPath == "" {
				continue
			}
			got, err := readSnapshotReferencedFile(root, input.repositoryPath)
			if err != nil || !bytes.Equal(got, input.data) {
				return nil, fmt.Errorf("revision predecessor changed during projection: %s", input.repositoryPath)
			}
		}
	}
	checkedBridgeScopes := map[GlossaryArchiveReference]bool{}
	for _, record := range selected {
		if record.RepresentationBridge != nil {
			if checkedBridgeScopes[*record.RepresentationBridge] {
				continue
			}
			checkedBridgeScopes[*record.RepresentationBridge] = true
			if _, _, err := readSameUnitBridgeForInvocation(root, catalog, locale, *record.RepresentationBridge, batchID); err != nil {
				return nil, err
			}
			b, err := readSnapshotReferencedFile(root, record.RepresentationBridge.Path)
			if err != nil || sum(b) != record.RepresentationBridge.SHA256 {
				return nil, fmt.Errorf("bridge receipt changed before output")
			}
			var receipt QualityCheckSurfaceReopen
			if err := decodeStrictCourseSourceDescriptionReviewJSON(b, &receipt); err != nil || receipt.SameUnitBridge == nil {
				return nil, fmt.Errorf("bridge receipt invalid before output")
			}
		}
	}
	for id, scope := range currentScopes {
		if scope.integrated != nil {
			if err := scope.integrated.recheckIntegratedHistory(root); err != nil {
				return nil, err
			}
			continue
		}
		path := qualityCheckSurfaceReopenPath(root, locale, id)
		raw, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(raw, currentValidationReopenBytes(scope.receipt)) {
			return nil, fmt.Errorf("current-validation receipt changed during projection")
		}
		// Includes all frozen candidate/source/input/validation/QC/finalization
		// hashes and assessment/scope bindings, not just the receipt JSON.
		if err := verifyCurrentValidationReopen(root, scope.catalog, scope.receipt, false); err != nil {
			return nil, err
		}
	}
	if err := checkApprovedIntervalInputs(root, inputs); err != nil {
		return nil, err
	}
	return inputs, nil
}

// Snapshot historical-PASS reconstruction supplies a separate current owner.
// A frozen predecessor may use the same package authority and source paths
// with a different ordered inventory. Keep its binding in its own Snapshot.
func bindSnapshotCurrentValidationPredecessor(root string, current, predecessor *Catalog, reopen *QualityCheckSurfaceReopen, assessment *CurrentTranslationAuthorization) (*Catalog, error) {
	history := predecessor.snapshotConsumedFresh()
	if history == nil || history.predecessor == nil || len(predecessor.TranslationScope) != 51 {
		return predecessor, nil
	}
	owner := current.snapshotConsumedFresh()
	if owner == nil || owner.proof == nil || owner.proof != history.proof || owner.verifiedRoot != root || history.verifiedRoot != root ||
		owner.verifiedRef != history.verifiedRef || owner.predecessor != history.predecessor ||
		owner.proof.Locale != reopen.Locale || owner.proof.Package.ID != assessment.Package ||
		owner.proof.Package.AuthoritySHA256 != assessment.PackageAuthoritySHA || owner.proof.Package.ScopeIdentitySHA256 != assessment.ScopeIdentity {
		return nil, fmt.Errorf("Snapshot current-validation predecessor continuation owner mismatch")
	}
	f := assessment.Historical.Finalization
	ref := reopen.CurrentValidation.Snapshot
	if ref != (GlossaryArchiveReference{f.SnapshotManifestPath, f.SnapshotManifestSHA256}) {
		return nil, fmt.Errorf("Snapshot current-validation predecessor finalization binding mismatch")
	}
	data, err := readCompatibilityReference(root, ref)
	if err != nil {
		return nil, err
	}
	frozen, _, err := decodeQualityCheckSnapshot(root, reopen.Locale, f.SnapshotID, data, false, predecessor, nil)
	if err != nil {
		return nil, err
	}
	return consumedFreshBridgeCatalog(predecessor, current, owner, frozen), nil
}
