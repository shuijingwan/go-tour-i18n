package i18n

import (
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
)

// Re-attestation describes the original A set, even when the selected batch
// has moved on. Only a proved successor can replace a row. The same projection
// feeds machine repair (remaining failures) and full review (none remaining).
func selectAssessedCandidates(root string, c *Catalog, a *CurrentTranslationAuthorization, review bool) (*latestRetranslationUnits, *QualityCheckSnapshotRevision, error) {
	// Only an uncheckpointed native first upgrade may cross a source epoch
	// here. Installed predecessors keep the separate source-successor gate.
	if a.Stale != 0 {
		if a.Package != tourNativeTranslationPackage {
			return nil, nil, fmt.Errorf("source changes require the source predecessor workflow")
		}
		if _, err := checkQualityCheckSnapshotScope(root, c, a.Locale, a.Historical.Finalization.SnapshotID, a.Package, true); err != nil {
			return nil, nil, err
		}
	}
	latest, err := selectLatestRetranslationUnits(root, c, a.Locale)
	if err != nil {
		return nil, nil, err
	}
	if len(latest.ordered) != len(a.Units) {
		return nil, nil, fmt.Errorf("current validation baseline exact-set count mismatch")
	}
	exported, _, err := scanRetranslationBatches(filepath.Join(root, "data/retranslation-runs", a.Locale), a.Locale, c)
	if err != nil {
		return nil, nil, err
	}
	changes := map[int]selectedRetranslationUnit{}
	for i, u := range latest.ordered {
		old := a.Units[i].Snapshot
		choice, ok := latest.selectedByID[u.ID]
		if !ok || choice.result.Status != "passed" || !selectedRetranslationIdentityMatches(u, choice) {
			return nil, nil, fmt.Errorf("missing or conflicting current selection: %s", u.ID)
		}
		if e := exported[u.ID]; e.BatchID != "" && e.BatchID != choice.batchID {
			return nil, nil, fmt.Errorf("Unit already exported to conflicting successor: %s", u.ID)
		}
		if choiceMatchesSnapshot(a.Locale, choice, old) {
			if old.UnitID != u.ID || old.SourceSHA256 != u.SourceSHA256 {
				return nil, nil, fmt.Errorf("current source differs from selected predecessor: %s", u.ID)
			}
			continue
		}
		changes[i] = choice
	}
	p, err := assessedSuccessors(root, c, a, latest.ordered, changes, review)
	return latest, p, err
}

// This proof contains no language decisions. In particular a source delta
// needs an adopted mapping, glossary recovery needs actual protector drift,
// and only a completed machine repair may consume a validation finding.
func assessedSuccessors(root string, c *Catalog, a *CurrentTranslationAuthorization, ordered []*TranslationUnit, changes map[int]selectedRetranslationUnit, review bool) (*QualityCheckSnapshotRevision, error) {
	f := a.Historical.Finalization
	p := &QualityCheckSnapshotRevision{
		Baseline: GlossaryArchiveReference{f.SnapshotManifestPath, f.SnapshotManifestSHA256},
		Delta:    []QualityCheckSnapshotUnit{}, Evidence: []GlossaryArchiveReference{},
	}
	g, err := LoadGlossary(root, a.Locale)
	if err != nil {
		return nil, err
	}
	if len(ordered) != len(a.Units) || a.Unknown != 0 {
		return nil, fmt.Errorf("machine selection membership mismatch")
	}
	var repairs QualityCheckSnapshotRevision
	var repair *QualityCheckSurfaceReopen
	var repairBatch string
	invocations := map[string]*selectedImportedInvocation{}
	for i, u := range ordered {
		choice, changed := changes[i]
		if !changed {
			continue
		}
		x := a.Units[i]
		source, err := readTranslationUnitSource(root, u)
		if err != nil || validateSnapshotSourceIdentity(c, u, source) != nil {
			return nil, fmt.Errorf("physical successor source differs: %s", u.ID)
		}
		authority, err := currentTranslationAuthority(root, u, a.Locale)
		if err != nil || !validSHA256(authority) {
			return nil, fmt.Errorf("unknown successor authority: %s", u.ID)
		}
		old, r := x.Snapshot, choice.manifest
		if choice.machine != nil || choice.batchID == old.SelectedBatchID || !selectedRetranslationIdentityMatches(u, choice) ||
			u.SourcePath != old.SourcePath || u.Kind != old.UnitKind || x.CurrentSourceSHA != u.SourceSHA256 ||
			choice.result.Status != "passed" || r.GenerationOrigin != nil || r.RepresentationBridge != nil || x.Classification == "unknown" {
			return nil, fmt.Errorf("conflicting current candidate: %s", u.ID)
		}
		input, err := prepareTranslationUnitInput(u, g)
		if err != nil {
			return nil, err
		}
		current := canonicalizeRetranslationArtifactEOF([]byte(input.Text))
		if r.InputSHA256 != sum(current) || r.InputPath != "inputs/"+retranslationUnitInputName(u) || r.ProtectedTokenCount != len(input.Tokens) {
			return nil, fmt.Errorf("successor protected input mismatch: %s", u.ID)
		}
		m, err := readRetranslationProcessManifest(choice.batchDir, a.Locale, choice.batchID)
		if err != nil {
			return nil, err
		}
		next, target := old, p
		switch {
		case x.Classification == "stale":
			ref, rows, err := sourceSuccessorInventory(root, c)
			if err != nil {
				return nil, err
			}
			row, ok := rows[i+1]
			if !ok || row.Before != old.UnitID || row.OldSHA != old.SourceSHA256 || old.SourceSHA256 == u.SourceSHA256 ||
				!slices.Equal(x.Reasons, []string{"source_identity_changed"}) || r.ReexportReason != "" || r.PreviousSnapshotID != "" || r.RevisionFeedbackSource != "" {
				return nil, fmt.Errorf("unproved source successor: %s", u.ID)
			}
			p.Evidence = append(p.Evidence, ref)
			next.UnitID, next.SourceSHA256 = u.ID, u.SourceSHA256
			if old.PageSection != nil {
				page, err := c.Page(u.ID)
				if err != nil {
					return nil, err
				}
				next.PageSection = &QualityCheckPageSectionIdentity{page.Article, page.SectionNumber, page.SourceTitle, page.Route}
			}
		case r.ReexportReason == RetranslationReexportReasonGlossaryInputStale && r.RevisionFeedbackSource == "" && r.PreviousSnapshotID == "":
			if err := checkAssessedGlossaryRecovery(root, c, a.Locale, u, old, r, current); err != nil {
				return nil, err
			}
		case review && x.Classification == "affected" && x.Validation == "failed" && r.RevisionFeedbackSource == CurrentValidationRevisionFeedback && r.PreviousSnapshotID == f.SnapshotID:
			// A single exact invocation must cover the entire authorized set.
			if repair == nil {
				repair, err = currentValidationCandidateReopen(root, c, m)
				if err != nil {
					return nil, err
				}
				repairBatch = choice.batchID
				repairs.Evidence = append(repairs.Evidence, repair.revisionEvidence())
			}
			if repairBatch != choice.batchID || r.RevisionAuthorizationID != repair.ReopenID {
				return nil, fmt.Errorf("conflicting machine repairs: %s", u.ID)
			}
			target = &repairs
		default:
			return nil, fmt.Errorf("unauthorized latest replacement: %s", u.ID)
		}
		if err := bindAssessedCandidate(root, c, a, g, u, choice, m, next, target, invocations); err != nil {
			return nil, err
		}
	}
	sealAssessedSuccessors(p)
	if repair != nil {
		// The source/glossary successors selected at reopen must be exactly
		// those now selected alongside its machine repairs, including archives.
		before := repair.CurrentValidation.Successors
		if repair.CurrentValidation.AssessmentIdentity != a.Identity || repair.UnitCount != len(repairs.Delta) ||
			(before == nil && len(p.Delta) != 0) || (before != nil && !reflect.DeepEqual(p, before)) {
			return nil, fmt.Errorf("machine repair assessment or successor set changed")
		}
		p.Delta = append(p.Delta, repairs.Delta...)
		slices.SortFunc(p.Delta, func(a, b QualityCheckSnapshotUnit) int { return a.Index - b.Index })
		p.Evidence = append(p.Evidence, repairs.Evidence...)
		sealAssessedSuccessors(p)
	}
	return p, nil
}

func checkAssessedGlossaryRecovery(root string, c *Catalog, locale string, u *TranslationUnit, old QualityCheckSnapshotUnit, r RetranslationBatchUnit, current []byte) error {
	e, err := readSnapshotUnitRepositoryEvidence(root, c, locale, old)
	if err != nil {
		return err
	}
	batch, err := readRetranslationProcessManifest(e.batchDir, locale, old.SelectedBatchID)
	if err != nil {
		return err
	}
	prior := selectedRetranslationUnit{batchID: old.SelectedBatchID, batchDir: e.batchDir, artifactEOF: batch.ArtifactEOF, manifest: e.record, result: e.result}
	provenance, err := validateGlossaryStalePredecessor(locale, u, current, prior)
	if err != nil || provenance != (glossaryStaleProvenance{r.PreviousBatchID, r.PreviousInputPath, r.PreviousInputSHA256, r.PreviousProtectedTokens}) {
		return fmt.Errorf("glossary successor predecessor mismatch: %s: %v", u.ID, err)
	}
	return nil
}

// Verify the selected response against its actual import, independently
// of the reason that authorized this successor. Never rebuild an old ZIP.
func bindAssessedCandidate(root string, c *Catalog, a *CurrentTranslationAuthorization, g *Glossary, u *TranslationUnit, choice selectedRetranslationUnit, m *RetranslationBatchManifest, next QualityCheckSnapshotUnit, target *QualityCheckSnapshotRevision, invocations map[string]*selectedImportedInvocation) error {
	r := choice.manifest
	v, err := validateSelectedRetranslationCandidate(root, c, a.Locale, g, u, choice)
	if err != nil {
		return err
	}
	base := "data/retranslation-runs/" + a.Locale + "/" + choice.batchID + "/"
	raw, err := readCompatibilityFile(root, base+v.validation.RawResponsePath)
	if err != nil {
		return err
	}
	files, receipt, archive, err := whitespaceInvocation(root, m, r, v.attempt, v.validation.RawResponsePath, raw, invocations)
	if err != nil {
		return fmt.Errorf("successor requires exact Generation provenance: %s: %w", u.ID, err)
	}
	if sum(files["formal/glossary.yaml"]) != a.Glossary.SHA256 || v.validation.CandidateSHA256 != sum(v.candidate) {
		return fmt.Errorf("successor glossary/candidate binding mismatch: %s", u.ID)
	}
	target.Evidence = append(target.Evidence, receipt, archive)
	for _, path := range []string{"manifest.json", "result.json", r.InputPath, v.validation.RawResponsePath, v.candidatePath, v.validationPath} {
		ref, err := successorReference(root, base+path)
		if err != nil {
			return err
		}
		target.Evidence = append(target.Evidence, ref)
	}
	next.SelectedBatchID, next.Attempt, next.RepresentationReconciliation = choice.batchID, v.attempt, nil
	next.CandidatePath, next.CandidateSHA256 = base+v.candidatePath, sum(v.candidate)
	next.ValidationPath, next.ValidationSHA256 = base+v.validationPath, sum(v.validationData)
	target.Delta = append(target.Delta, next)
	return nil
}

func sealAssessedSuccessors(p *QualityCheckSnapshotRevision) {
	slices.SortFunc(p.Evidence, func(a, b GlossaryArchiveReference) int { return strings.Compare(a.Path, b.Path) })
	p.Evidence = slices.Compact(p.Evidence)
	p.Identity = snapshotRevisionIdentity(*p)
}

// Validate the frozen partition without consulting future latest batches.
// A semantic impact alone is review work. It cannot authorize a repair.
func assessedSelection(a *CurrentTranslationAuthorization, p *QualityCheckSnapshotRevision) ([]QualityCheckSnapshotUnit, []int, error) {
	f := a.Historical.Finalization
	if a.Unknown != 0 || a.Compatible+a.Affected+a.Stale != len(a.Units) || len(f.Units) != len(a.Units) || len(a.Units) == 0 || len(a.Canonical) != 0 ||
		p.SourceSuccessor != nil || p.Baseline != (GlossaryArchiveReference{f.SnapshotManifestPath, f.SnapshotManifestSHA256}) || p.Identity != snapshotRevisionIdentity(*p) || p.Delta == nil || p.Evidence == nil {
		return nil, nil, fmt.Errorf("incomplete machine assessment or invalid successor proof")
	}
	refs := map[string]string{}
	for _, ref := range p.Evidence {
		if !validSHA256(ref.SHA256) || refs[ref.Path] != "" {
			return nil, nil, fmt.Errorf("conflicting successor reference: %s", ref.Path)
		}
		refs[ref.Path] = ref.SHA256
	}
	var selected []QualityCheckSnapshotUnit
	var failures []int
	delta, compatible, affected, stale := 0, 0, 0, 0
	for i, x := range a.Units {
		old := x.Snapshot
		if old.Index != i+1 || f.Units[i].Rating != "A" || !reflect.DeepEqual(f.Units[i].Snapshot, old) {
			return nil, nil, fmt.Errorf("assessment historical A mismatch: %s", old.UnitID)
		}
		if x.ValidationIdentity != translationValidationIdentity(x, a.Glossary.SHA256) {
			return nil, nil, fmt.Errorf("invalid assessment validation binding: %s", old.UnitID)
		}
		switch x.Classification {
		case "compatible":
			compatible++
		case "affected":
			affected++
		case "stale":
			stale++
			if x.Validation != "not_run" || !slices.Equal(x.Reasons, []string{"source_identity_changed"}) {
				return nil, nil, fmt.Errorf("unresolved stale assessment: %s", old.UnitID)
			}
		default:
			return nil, nil, fmt.Errorf("unknown assessment: %s", old.UnitID)
		}
		if x.Classification != "stale" && (x.CurrentSourceSHA != old.SourceSHA256 || !validSHA256(x.ProtectedInputSHA) || !validSHA256(x.AuthoritySHA) ||
			(x.Validation != "passed" && !(x.Classification == "affected" && x.Validation == "failed"))) {
			return nil, nil, fmt.Errorf("invalid machine assessment: %s", old.UnitID)
		}
		if delta < len(p.Delta) && p.Delta[delta].Index == i+1 {
			n := p.Delta[delta]
			base := "data/retranslation-runs/" + a.Locale + "/" + n.SelectedBatchID + "/"
			if !strings.HasPrefix(n.CandidatePath, base+"candidates/") || !strings.HasPrefix(n.ValidationPath, base+"validation/") ||
				refs[base+"manifest.json"] == "" || refs[base+"result.json"] == "" || !validSHA256(n.CandidateSHA256) || !validSHA256(n.ValidationSHA256) ||
				refs[n.CandidatePath] != n.CandidateSHA256 || refs[n.ValidationPath] != n.ValidationSHA256 || n.Attempt < 1 ||
				old.SelectedBatchID == n.SelectedBatchID || n.SourcePath != old.SourcePath || n.UnitKind != old.UnitKind || n.SourceSHA256 != x.CurrentSourceSHA || x.Classification != "stale" && n.UnitID != old.UnitID {
				return nil, nil, fmt.Errorf("invalid successor identity: %s", n.UnitID)
			}
			selected = append(selected, n)
			delta++
			continue
		}
		if x.Classification == "stale" {
			return nil, nil, fmt.Errorf("source successor required: %s", old.UnitID)
		}
		if x.Validation == "failed" {
			failures = append(failures, i)
		}
		selected = append(selected, old)
	}
	if delta != len(p.Delta) || compatible != a.Compatible || affected != a.Affected || stale != a.Stale {
		return nil, nil, fmt.Errorf("successor scope/order mismatch")
	}
	return selected, failures, nil
}
