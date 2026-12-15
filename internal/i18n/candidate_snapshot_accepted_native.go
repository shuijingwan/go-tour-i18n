package i18n

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

// Snapshot carry of a finalized, unchanged ordinary native Page consumes
// the accepted input/response relation, not the original Generation invocation.
// Select this proof by operation and exact identity, never by ZIP availability.
func prepareSnapshotAcceptedNativeCandidates(root string, c *Catalog, locale string, g *Glossary, latest *latestRetranslationUnits) (map[string]*validatedRetranslationCandidate, func() error, error) {
	return prepareAcceptedNativeCandidates(root, c, locale, g, latest, "", nil)
}

// Promotion uses its explicit finalized Snapshot, never a discovered successor.
// A native receipt is an historical event: use its archived glossary and
// original representation proof, not today's mutable language policy.
func prepareAcceptedNativeCandidates(root string, c *Catalog, locale string, g *Glossary, latest *latestRetranslationUnits, snapshotID string, eventGlossary []byte) (map[string]*validatedRetranslationCandidate, func() error, error) {
	if len(c.TranslationScope) != 0 {
		return nil, nil, nil
	}
	// Discover ordinary native Pages. Imported history keeps its receipt;
	// manual history needs the accepted inverse only when current protection
	// cannot reproduce the original input. Special representations stay strict.
	// An empty value denotes an actual absent import receipt, not an invented one.
	imports := map[string]string{}
	for _, u := range latest.ordered {
		choice := latest.selectedByID[u.ID]
		r := choice.manifest
		if choice.machine != nil || (r.RevisionFeedbackSource != "" && r.RevisionFeedbackSource != "quality_check") || r.RepresentationBridge != nil || r.GenerationOrigin != nil || choice.result.Status != "passed" || !nativeAcceptedPage(c, u.ID) {
			continue
		}
		path := "data/retranslation-runs/" + locale + "/" + choice.batchID + "/generation-imports/initial-manifest.json"
		if _, err := readCompatibilityFile(root, path); os.IsNotExist(err) {
			input, err := readCompatibilityFile(root, "data/retranslation-runs/"+locale+"/"+choice.batchID+"/"+r.InputPath)
			if err != nil || sum(input) != r.InputSHA256 {
				return nil, nil, fmt.Errorf("native manual historical protected input mismatch: %s", u.ID)
			}
			p, err := prepareTranslationUnitInput(u, g)
			if err != nil {
				return nil, nil, err
			}
			if len(p.Tokens) == r.ProtectedTokenCount && (bytes.Equal(input, []byte(p.Text)) || bytes.Equal(input, canonicalizeRetranslationArtifactEOF([]byte(p.Text)))) {
				continue // No historical inverse is needed for this manual input.
			}
			imports[u.ID] = ""
			continue
		} else if err != nil {
			return nil, nil, err
		}
		imports[u.ID] = path
	}
	if len(imports) == 0 {
		return nil, nil, nil
	}
	// The ordinary Snapshot CLI has no predecessor argument. Use the existing
	// finalized-Snapshot discovery order, selecting only the newest complete
	// ordered scope. Header selection grants no authority, and a mismatch in
	// that selected finalization must not fall back to older A candidates.
	ids := []string{snapshotID}
	if snapshotID == "" {
		var err error
		ids, err = qualityCheckFinalizedSnapshotIDs(root, locale, c)
		if err != nil {
			return nil, nil, err
		}
	}
	var baseline *QualityCheckFinalization
	for i := len(ids) - 1; i >= 0; i-- {
		path := filepath.ToSlash(filepath.Join("data/quality-check-snapshots", locale, ids[i], "finalization.json"))
		b, err := readCompatibilityFile(root, path)
		if err != nil {
			return nil, nil, err
		}
		var f QualityCheckFinalization
		if err := contentidentity.StrictJSON(b, &f); err != nil {
			return nil, nil, err
		}
		if len(f.Units) != len(latest.ordered) {
			continue
		}
		match := true
		for j, accepted := range f.Units {
			u := latest.ordered[j]
			if accepted.UnitID != u.ID || accepted.Snapshot.UnitKind != u.Kind || accepted.Snapshot.SourcePath != u.SourcePath {
				match = false
				break
			}
		}
		if match {
			baseline = &f
			break
		}
	}
	if baseline == nil {
		return nil, nil, nil // New work has no accepted predecessor.
	}
	// The header is only routing information. Changed selections never enter
	// accepted carry. All admitted identities are authenticated below.
	selected := map[string]string{}
	for i, accepted := range baseline.Units {
		u := latest.ordered[i]
		old, choice := accepted.Snapshot, latest.selectedByID[u.ID]
		path, ok := imports[u.ID]
		if !ok || (snapshotID != "" && accepted.SourceSnapshotID == snapshotID) || old.Attempt != 1 || old.RepresentationReconciliation != nil || old.SourceSHA256 != u.SourceSHA256 || !selectedRetranslationIdentityMatches(u, choice) || !choiceMatchesSnapshot(locale, choice, old) {
			continue
		}
		v, err := readPromotionValidation(choice.batchDir, choice.batchID, locale, choice.manifest, choice.result)
		if err != nil {
			return nil, nil, err
		}
		if v.Attempt != 1 {
			continue // Retry stays on its own strict contract.
		}
		selected[u.ID] = path
	}
	if len(selected) == 0 {
		return nil, nil, nil
	}
	glossaryPath := glossaryReviewGlossaryPath(locale)
	current := eventGlossary
	var err error
	if current == nil {
		current, err = readCompatibilityFile(root, glossaryPath)
		if err != nil {
			return nil, nil, err
		}
	}
	// Keep the ordinary successor Snapshot's exact-glossary carry contract.
	// Other glossary epochs retain their own strict reader.
	if baseline.GlossarySHA256 != sum(current) {
		return nil, nil, nil
	}
	var p *HistoricalFinalizationIntegrity
	if eventGlossary == nil {
		p, err = ReadHistoricalTranslationIntegrity(root, c, locale, baseline.SnapshotID)
	} else {
		p, err = VerifyHistoricalQualityCheckFinalization(root, locale, baseline.SnapshotID, c)
	}
	if err != nil {
		return nil, nil, err
	}
	if !reflect.DeepEqual(p.Finalization, *baseline) || len(p.ReviewerGlossaries) != len(latest.ordered) {
		return nil, nil, fmt.Errorf("native historical accepted scope mismatch")
	}
	if err := CheckPromotionTransactionState(root, locale); err != nil {
		return nil, nil, err
	}
	var checkReview func() error
	if eventGlossary == nil {
		review, err := RequireUnifiedGlossaryReview(root, locale)
		if err != nil {
			return nil, nil, err
		}
		checkReview = func() error {
			if _, err := readCompatibilityReference(root, GlossaryArchiveReference{Path: glossaryPath, SHA256: sum(current)}); err != nil {
				return err
			}
			freshReview, err := RequireUnifiedGlossaryReview(root, locale)
			if err != nil || freshReview != review {
				return fmt.Errorf("native historical accepted glossary Review changed: %v", err)
			}
			return nil
		}
	}
	out := map[string]*validatedRetranslationCandidate{}
	authorities := map[string]string{}
	receipts := map[string]GlossaryArchiveReference{}
	manual := map[string]string{}
	checkAttemptHistory := func(id string) error {
		choice := latest.selectedByID[id]
		if err := ensureNoGenerationImportPending(choice.batchDir); err != nil {
			return err
		}
		name := filepath.Base(choice.manifest.InputPath)
		flat := strings.TrimSuffix(name, filepath.Ext(name))
		retries, err := os.ReadDir(filepath.Join(choice.batchDir, "retries", flat))
		if (err != nil && !os.IsNotExist(err)) || len(retries) != 0 {
			return fmt.Errorf("native historical attempt-001 has retry history: %s", id)
		}
		return nil
	}
	for i, accepted := range p.Finalization.Units {
		u := latest.ordered[i]
		old := accepted.Snapshot
		if accepted.UnitID != u.ID || old.UnitID != u.ID || old.UnitKind != u.Kind || old.SourcePath != u.SourcePath {
			return nil, nil, fmt.Errorf("native historical accepted ordered scope mismatch")
		}
		path, ok := selected[u.ID]
		if !ok {
			continue
		}
		choice := latest.selectedByID[u.ID]
		if accepted.Rating != "A" || old.RepresentationReconciliation != nil || old.Attempt != 1 || old.SourceSHA256 != u.SourceSHA256 || !selectedRetranslationIdentityMatches(u, choice) || !choiceMatchesSnapshot(locale, choice, old) || choice.result.Status != "passed" {
			return nil, nil, fmt.Errorf("native historical carry lacks exact accepted latest candidate: %s", u.ID)
		}
		e, err := readSnapshotUnitRepositoryEvidence(root, c, locale, old)
		if err != nil {
			return nil, nil, err
		}
		if !reflect.DeepEqual(e.record, choice.manifest) || !reflect.DeepEqual(e.result, choice.result) {
			return nil, nil, fmt.Errorf("native historical accepted selection changed: %s", u.ID)
		}
		batch, err := readRetranslationProcessManifest(choice.batchDir, locale, choice.batchID)
		if err != nil {
			return nil, nil, err
		}
		native, err := nativeAcceptedOrdinaryInput(root, c, batch, e.record, *e.validation)
		if err != nil {
			return nil, nil, err
		}
		if !native {
			continue // Special invocation/decoder proof remains strict.
		}
		if path != "" {
			// Authenticate the surviving import and retain its actual bytes for the
			// exit guard. Do not assert the old ZIP inventory or invocation CURRENT.
			b, err := readCompatibilityFile(root, path)
			if err != nil {
				return nil, nil, err
			}
			var imported GenerationResultBundleManifest
			if err := contentidentity.StrictJSON(b, &imported); err != nil {
				return nil, nil, err
			}
			raw, err := readCompatibilityFile(root, filepath.ToSlash(filepath.Join("data/retranslation-runs", locale, choice.batchID, e.validation.RawResponsePath)))
			if err != nil {
				return nil, nil, err
			}
			if err := verifyNativeAcceptedImport(batch, e.record, *e.validation, raw, imported); err != nil {
				return nil, nil, err
			}
			receipts[u.ID] = GlossaryArchiveReference{Path: path, SHA256: sum(b)}
		} else {
			// No import receipt was issued for this old manual attempt. The
			// existing historical proof and assessment still require the exact
			// frozen input/raw inverse; never synthesize invocation provenance.
			manual[u.ID] = "data/retranslation-runs/" + locale + "/" + choice.batchID + "/generation-imports/initial-manifest.json"
		}
		if err := checkAttemptHistory(u.ID); err != nil {
			return nil, nil, err
		}
		if eventGlossary == nil {
			x, err := assessCurrentTranslationUnit(root, c, locale, u, old, p.ReviewerGlossaries[i], current, g, map[string]*machineSelection{})
			if err != nil {
				return nil, nil, err
			}
			if x.Classification != "compatible" || x.Validation != "passed" {
				return nil, nil, fmt.Errorf("native historical accepted candidate ineligible: %s classification=%s validation=%s", u.ID, x.Classification, x.Validation)
			}
			authorities[u.ID] = x.AuthoritySHA
		} else {
			// The exact historical A/receipt and the original decoder are
			// independent of current language eligibility. Keep the event's
			// representation validation and semantic glossary comparison.
			if err := verifyAcceptedFrozenInput(root, locale, u, old, e.candidate, p.ReviewerGlossaries[i], c); err != nil {
				return nil, nil, err
			}
			if err := validateTranslationUnitRepresentation(root, c, u, locale, e.candidate, g); err != nil {
				return nil, nil, err
			}
			original, err := readArchivedGlossary(root, locale, p.ReviewerGlossaries[i])
			if err != nil {
				return nil, nil, err
			}
			delta, err := glossarySemanticDelta(locale, original, current)
			if err != nil {
				return nil, nil, err
			}
			src, target, err := currentTranslationVisiblePair(u, e.candidate)
			if err != nil {
				return nil, nil, err
			}
			if compatible, _ := classifyGlossaryContext(GlossaryCompatibilityContext{Parser: "plain-visible/v1", Source: src, Target: target}, delta); !compatible {
				return nil, nil, fmt.Errorf("native historical event glossary incompatible: %s", u.ID)
			}
		}
		// Retain the ordinary candidate reader's token and canonical path gates.
		if bytes.Contains(e.candidate, []byte("GTI18N")) || containsProtectedTranslationToken(e.candidate) {
			return nil, nil, fmt.Errorf("%s: candidate contains GTI18N token", u.ID)
		}
		name := filepath.Base(filepath.FromSlash(choice.manifest.InputPath))
		if choice.result.CandidatePath != filepath.ToSlash(filepath.Join("candidates", retranslationUnitCandidateName(u))) || choice.result.ValidationPath != filepath.ToSlash(filepath.Join("validation", strings.TrimSuffix(name, filepath.Ext(name))+".json")) {
			return nil, nil, fmt.Errorf("%s: result candidate/validation path mismatch", u.ID)
		}

		vb, err := readCompatibilityReference(root, GlossaryArchiveReference{Path: old.ValidationPath, SHA256: old.ValidationSHA256})
		if err != nil {
			return nil, nil, err
		}
		out[u.ID] = &validatedRetranslationCandidate{candidatePath: choice.result.CandidatePath, validationPath: choice.result.ValidationPath, candidate: e.candidate, validationData: vb, validation: e.validation, attempt: old.Attempt}
	}
	if len(out) == 0 {
		return nil, nil, nil
	}
	check := func() error {
		if err := checkFlatHistoricalIntegrity(root, c, p); err != nil {
			return err
		}
		if checkReview != nil {
			if err := checkReview(); err != nil {
				return err
			}
		}
		if err := CheckPromotionTransactionState(root, locale); err != nil {
			return err
		}
		for id, path := range manual {
			if _, err := readCompatibilityFile(root, path); !os.IsNotExist(err) {
				return fmt.Errorf("native historical manual import state changed: %s", id)
			}
		}
		for _, ref := range receipts {
			if _, err := readCompatibilityReference(root, ref); err != nil {
				return err
			}
		}
		for id := range out {
			if err := checkAttemptHistory(id); err != nil {
				return err
			}
		}
		for id, want := range authorities {
			u, err := c.Unit(id)
			if err != nil {
				return err
			}
			a, err := currentTranslationAuthority(root, u, locale)
			if err != nil || a != want {
				return fmt.Errorf("native historical accepted validator changed: %s", id)
			}
		}
		return nil
	}
	return out, check, nil
}
