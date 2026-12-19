package i18n

import (
	"fmt"
	"reflect"
)

// The source provider has already verified package-membership-successor/v1.
// Consume that explicit ordered predecessor projection, never a path union or
// count-derived scope. These catalogs decode evidence, not future scheduling.
func snapshotMembershipCatalogs(root string, c *Catalog) (map[string]*Catalog, func() error, error) {
	out := map[string]*Catalog{}
	if c == nil || len(c.TranslationScope) == 0 {
		return out, nil, nil
	}
	pkg, authority, _, ordered, err := translationAuthorizationScope(c)
	if err != nil {
		return nil, nil, err
	}
	var membership *TranslationPackageMembership
	for _, d := range c.TranslationPackages {
		if d.ID == pkg && d.AuthoritySHA256 == authority {
			membership = d.Membership
		}
	}
	if membership == nil {
		return out, nil, nil
	}
	if len(membership.Predecessors) < 2 || len(membership.References) == 0 {
		return nil, nil, fmt.Errorf("Snapshot membership predecessor authority missing")
	}
	declared := *membership
	declared.Predecessors = append([]TranslationPackagePredecessor(nil), membership.Predecessors...)
	declared.References = append([]GlossaryArchiveReference(nil), membership.References...)
	check := func() error {
		if !reflect.DeepEqual(*membership, declared) {
			return fmt.Errorf("Snapshot membership declaration changed")
		}
		for _, r := range declared.References {
			b, err := readSnapshotReferencedFile(root, r.Path)
			if err != nil || !validSHA256(r.SHA256) || sum(b) != r.SHA256 {
				return fmt.Errorf("Snapshot membership dependency changed: %s", r.Path)
			}
		}
		return nil
	}
	if err := check(); err != nil {
		return nil, nil, err
	}
	next := 0
	seen := map[string]bool{}
	for _, p := range declared.Predecessors {
		key := p.ID + ":" + p.AuthoritySHA256
		if seen[key] {
			return nil, nil, fmt.Errorf("duplicate Snapshot membership predecessor")
		}
		seen[key] = true
		h, err := HistoricalTranslationPackageCatalog(c, p.ID, p.AuthoritySHA256)
		if err != nil {
			return nil, nil, err
		}
		_, _, _, members, err := translationAuthorizationScope(h)
		if err != nil {
			return nil, nil, err
		}
		for _, u := range members {
			if next >= len(ordered) || out[u.ID] != nil {
				return nil, nil, fmt.Errorf("Snapshot membership overlap/extra Unit")
			}
			current := ordered[next]
			if current.ID != u.ID || current.Kind != u.Kind || current.SourcePath != u.SourcePath || current.SourceSHA256 != u.SourceSHA256 {
				return nil, nil, fmt.Errorf("Snapshot membership predecessor ordered source mismatch")
			}
			out[u.ID] = h
			next++
		}
	}
	if next != len(ordered) {
		return nil, nil, fmt.Errorf("Snapshot membership predecessor incomplete exact set")
	}
	return out, check, nil
}

func snapshotEvidenceCatalog(scopes map[string]*Catalog, current *Catalog, id string) *Catalog {
	if c := scopes[id]; c != nil {
		return c
	}
	return current
}

// Current-validation and representation-bridge revisions retain the complete
// package of their frozen Snapshot. A membership child is authority for
// historical candidate evidence, not a substitute scope for that revision's
// decoder or invocation validation.
func snapshotRevisionEvidenceCatalog(root string, current *Catalog, locale string, choice selectedRetranslationUnit, fallback *Catalog, checks ...*[]func() error) (*Catalog, error) {
	if choice.machine != nil || (choice.manifest.RevisionFeedbackSource != CurrentValidationRevisionFeedback && choice.manifest.RepresentationBridge == nil) {
		return fallback, nil
	}
	inventory := *current
	inventory.TranslationScope = nil
	snapshot, err := current.readHistoricalQualityCheckSnapshot(root, locale, choice.manifest.PreviousSnapshotID)
	if err != nil {
		return nil, err
	}
	if snapshot.ContentPackage == nil {
		// Batch 051's record-only decoder lookup carries its exact reopen even
		// when the caller has not supplied the batch ID.
		if locale == consumedFreshLocale && snapshot.SnapshotID == "learn-docs-v1-qc-017" &&
			choice.manifest.RevisionFeedbackSource == CurrentValidationRevisionFeedback &&
			choice.manifest.RevisionAuthorizationID == "learn-docs-qc017-current-validation-code-comments" &&
			(choice.batchID == "chatgpt-zh-CN-051" || choice.batchID == "") {
			frozen, check, err := acceptedResponseCatalog(root, current, locale, choice.manifest)
			if err != nil {
				return nil, err
			}
			if len(checks) > 0 && check != nil {
				*checks[0] = append(*checks[0], check)
			}
			return frozen, nil
		}
		frozen, _, err := selectSnapshotPackageScope(root, &inventory, snapshot, false)
		return frozen, err
	}
	frozen, err := HistoricalTranslationPackageCatalog(&inventory, snapshot.ContentPackage.ID, snapshot.ContentPackage.AuthoritySHA256)
	if err != nil {
		return nil, err
	}
	frozen, refs, err := snapshotRepresentationEvidenceCatalog(root, frozen, locale, snapshot)
	if err != nil {
		return nil, err
	}
	if err := checkSnapshotPackageBinding(root, frozen, snapshot, false); err != nil {
		return nil, err
	}
	if len(checks) > 0 && len(refs) > 0 {
		*checks[0] = append(*checks[0], func() error { return checkFrozenRepresentationReferences(root, refs) })
	}
	return frozen, nil
}

// Assess the complete historical member, then consume eligibility per carried
// Unit. A replaced historical candidate need not remain current-compatible;
// its successor receives no rating or A carry from this assessment.
func snapshotMembershipAssessments(root, locale string, current *Catalog, members map[string]*Catalog, latest *latestRetranslationUnits, required ...map[*Catalog]string) (map[*Catalog]*currentTranslationAssessment, func() error, error) {
	proofs := map[*Catalog]*currentTranslationAssessment{}
	if len(members) == 0 {
		return proofs, func() error { return nil }, nil
	}
	currentID, _, _, _, err := translationAuthorizationScope(current)
	if err != nil {
		return nil, nil, err
	}
	provenanceOwners := map[*Catalog]*Catalog{}
	for _, c := range members {
		if _, done := proofs[c]; done {
			continue
		}
		id, _, scope, _, err := translationAuthorizationScope(c)
		if err != nil {
			return nil, nil, err
		}
		// A registered membership edge can retain the package ID while
		// extending its source scope. Only that same package owns the
		// current provenance proof. Distinct member packages keep their owner.
		if id == currentID {
			provenanceOwners[c] = current
		}
		previous := ""
		if len(required) > 0 {
			previous = required[0][c]
		}
		for id, choice := range latest.selectedByID {
			r := choice.manifest
			if members[id] != c || choice.machine != nil || r.RevisionFeedbackSource != "surface_review" {
				continue
			}
			inventory := *c
			inventory.TranslationScope = nil
			h, registered, err := SelectFinalizedTranslationPackage(root, &inventory, locale, r.PreviousSnapshotID)
			if err != nil {
				return nil, nil, err
			}
			_, _, selected, _, err := translationAuthorizationScope(h)
			if err != nil {
				return nil, nil, err
			}
			if !registered || selected != scope {
				continue
			}
			if previous != "" && previous != r.PreviousSnapshotID {
				return nil, nil, fmt.Errorf("ambiguous membership Surface finalized predecessor")
			}
			previous = r.PreviousSnapshotID
		}
		proofs[c] = nil
		if previous != "" {
			a, err := prepareCurrentTranslationForSnapshot(root, c, locale, previous, provenanceOwners[c])
			if err != nil {
				return nil, nil, err
			}
			proofs[c] = a
		} else {
			// A sibling without a revision selects only an exact complete accepted
			// candidate set through the existing Snapshot re-attestation reader.
			memberLatest := *latest
			memberLatest.ordered, memberLatest.pageCount, memberLatest.exampleCount, err = localeWorkflowUnitList(c)
			if err != nil {
				return nil, nil, err
			}
			a, err := selectedSnapshotAssessment(root, c, locale, &memberLatest, provenanceOwners[c])
			if err != nil {
				return nil, nil, err
			}
			proofs[c] = a
		}
	}
	return proofs, func() error {
		for c, a := range proofs {
			if a == nil {
				continue
			}
			fresh, err := prepareCurrentTranslationForSnapshot(root, c, locale, a.authorization.Historical.Finalization.SnapshotID, provenanceOwners[c])
			if err != nil || !reflect.DeepEqual(fresh.authorization, a.authorization) || !reflect.DeepEqual(fresh.historical.proof, a.historical.proof) {
				return fmt.Errorf("Snapshot membership current authorization changed: %v", err)
			}
		}
		return nil
	}, nil
}

func validateSnapshotMembershipCandidate(root string, current *Catalog, locale string, g *Glossary, u *TranslationUnit, choice selectedRetranslationUnit, output *protectedTranslation, members map[string]*Catalog, proofs map[*Catalog]*currentTranslationAssessment, compatibility *PreparedGlossaryCompatibility) (*validatedRetranslationCandidate, error) {
	c := snapshotEvidenceCatalog(members, current, u.ID)
	if c == current {
		if v, _, err := snapshotBoundCurrentValidationCandidate(root, current, locale, u, choice); err != nil || v != nil {
			return v, err
		}
		return validateSelectedRetranslationCandidateWithOutput(root, c, locale, g, u, choice, output, compatibility)
	}
	if prepared := proofs[c]; prepared != nil {
		a := prepared.authorization
		var old QualityCheckSnapshotUnit
		if choice.machine != nil {
			old = choice.machine.snapshot(1)
		}
		matched := false
		reviewerGlossary := ""
		for _, accepted := range a.Units {
			old.Index = accepted.Snapshot.Index
			match := choice.machine != nil && qualityCheckSnapshotIdentityMatches(old, accepted.Snapshot)
			if choice.machine == nil {
				match = choiceMatchesSnapshot(locale, choice, accepted.Snapshot) && accepted.Snapshot.UnitID == u.ID
			}
			if match {
				if accepted.Classification != "compatible" || accepted.Validation != "passed" {
					return nil, fmt.Errorf("Snapshot membership carry ineligible: unit=%s classification=%s validation=%s", u.ID, accepted.Classification, accepted.Validation)
				}
				old = accepted.Snapshot
				reviewerGlossary = accepted.ReviewerGlossarySHA
				matched = true
				break
			}
		}
		if !matched && choice.machine != nil {
			return nil, fmt.Errorf("Snapshot machine candidate differs from membership current authorization")
		}
		if !matched && (choice.manifest.PreviousSnapshotID == "" || (choice.manifest.RevisionFeedbackSource != "quality_check" && !isReopenFeedback(choice.manifest.RevisionFeedbackSource))) {
			return nil, fmt.Errorf("Snapshot membership replacement requires authorized revision lineage")
		}
		if matched {
			if !selectedRetranslationIdentityMatches(u, choice) || (choice.machine == nil && choice.result.Status != "passed") {
				return nil, fmt.Errorf("Snapshot accepted selection source/status changed")
			}
			candidate, err := readSnapshotReferencedFile(root, old.CandidatePath)
			if err != nil || sum(candidate) != old.CandidateSHA256 {
				return nil, fmt.Errorf("Snapshot membership accepted candidate changed")
			}
			machines := map[string]*machineSelection{}
			owner := c
			if choice.machine != nil {
				machines[choice.machine.ref.SHA256+u.ID] = choice.machine
				// A membership assessment supplies the original A.
				// The installed machine receipt belongs to the current owner.
				owner = current
			}
			if err := verifyAcceptedFrozenInputMode(root, locale, u, old, candidate, reviewerGlossary, machines, true, prepared.historical.legacy, prepared.historical.currentEditors, owner); err != nil {
				return nil, err
			}
			if err := ValidateTranslationUnitCandidate(root, current, u.ID, locale, candidate); err != nil {
				return nil, err
			}
			vb, err := readSnapshotReferencedFile(root, old.ValidationPath)
			if err != nil || sum(vb) != old.ValidationSHA256 {
				return nil, fmt.Errorf("Snapshot membership accepted validation changed")
			}
			return &validatedRetranslationCandidate{candidatePath: choice.result.CandidatePath, validationPath: choice.result.ValidationPath, candidate: candidate, validationData: vb, attempt: old.Attempt}, nil
		}
	}
	if choice.manifest.RevisionFeedbackSource == "surface_review" {
		// A replaced old candidate need not be Ready, but a Surface successor
		// must still prove its exact reopen, findings and complete revision scope.
		// Verify the frozen reopen against the full current package owner. The
		// historical member remains the candidate evidence catalog below.
		m, err := readRetranslationProcessManifest(choice.batchDir, locale, choice.batchID)
		if err != nil {
			return nil, err
		}
		_, reopen, err := surfaceRevisionCatalog(root, current, locale, choice.manifest.RevisionAuthorizationID)
		if err != nil {
			return nil, err
		}
		if reopen.UnitCount != len(m.Units) || len(reopen.Units) != len(m.Units) {
			return nil, fmt.Errorf("Snapshot membership Surface revision scope mismatch")
		}
		// Manifest order is process provenance; reopen order belongs to the
		// frozen Surface scope. Join their exact sets by identity, not position.
		frozenByID := make(map[string]QualityCheckSurfaceReopenUnit, len(reopen.Units))
		for _, frozen := range reopen.Units {
			if _, duplicate := frozenByID[frozen.UnitID]; duplicate {
				return nil, fmt.Errorf("Snapshot membership Surface revision duplicate Unit: %s", frozen.UnitID)
			}
			frozenByID[frozen.UnitID] = frozen
		}
		ref := reopen.revisionEvidence()
		for _, record := range m.Units {
			frozen, found := frozenByID[record.UnitID]
			if !found {
				return nil, fmt.Errorf("Snapshot membership Surface revision frozen lineage mismatch")
			}
			delete(frozenByID, record.UnitID)
			old := frozen.Snapshot
			if record.UnitID != frozen.UnitID || record.UnitKind != old.UnitKind || record.SourcePath != old.SourcePath || record.SourceSHA256 != old.SourceSHA256 || record.PreviousSnapshotID != reopen.PreviousSnapshotID || record.RevisionAuthorizationID != reopen.ReopenID || record.RevisionFeedbackSource != reopen.revisionFeedbackSource() || record.PreviousRating != "A" || record.PreviousFinding != reopen.findingForUnit(record.UnitID) || record.PreviousReviewPath != ref.Path || record.PreviousReviewSHA256 != ref.SHA256 {
				return nil, fmt.Errorf("Snapshot membership Surface revision frozen lineage mismatch")
			}
		}
		if len(frozenByID) != 0 {
			return nil, fmt.Errorf("Snapshot membership Surface revision scope mismatch")
		}
	}
	evidenceCatalog, err := snapshotRevisionEvidenceCatalog(root, current, locale, choice, c)
	if err != nil {
		return nil, err
	}
	v, _, err := snapshotBoundCurrentValidationCandidate(root, current, locale, u, choice)
	if err == nil && v == nil {
		v, err = validateSelectedRetranslationCandidateWithOwner(root, evidenceCatalog, current, locale, g, u, choice, output, compatibility)
	}
	if err != nil {
		return nil, err
	}
	if err := ValidateTranslationUnitCandidate(root, current, u.ID, locale, v.candidate); err != nil {
		return nil, err
	}
	return v, nil
}
