package i18n

import (
	"fmt"
	"reflect"
)

// The finalized predecessor supplies immutable A evidence. Only exact
// source, protector and current-validation successors can displace it.
// This prepares a new Snapshot without consulting its old ratings for QC carry.
func prepareRereviewSnapshot(root string, c *Catalog, options QualityCheckSnapshotOptions, pkg *QualityCheckSnapshotPackage, commitChecks ...*[]func() error) (*QualityCheckSnapshotManifest, error) {
	if err := validateSnapshotID(options.PreviousSnapshotID); err != nil {
		return nil, err
	}
	assessment, err := prepareCurrentTranslationForSnapshot(root, c, options.Locale, options.PreviousSnapshotID, nil)
	if err != nil {
		return nil, err
	}
	a := assessment.authorization
	latest, revision, err := selectAssessedCandidates(root, c, a, true)
	if err != nil {
		return nil, err
	}
	units, failures, err := assessedSelection(a, revision)
	if err != nil {
		return nil, err
	}
	if len(failures) != 0 {
		return nil, fmt.Errorf("full rereview requires complete current machine validation: %s", units[failures[0]].UnitID)
	}
	s := &QualityCheckSnapshotManifest{
		SchemaVersion: QualityCheckSnapshotSchemaVersion, SnapshotID: options.SnapshotID, Locale: options.Locale,
		GlossaryPath: a.Glossary.Path, GlossarySHA256: a.Glossary.SHA256,
		ContentPackage: pkg, CurrentReattestation: a, UnitCount: len(units),
		CurrentRevision: revision, Units: units, PageCount: latest.pageCount, ExampleCount: latest.exampleCount,
	}
	selection, err := snapshotSelectionCheck(root, c, options.Locale, latest, s)
	if err != nil {
		return nil, err
	}
	checks, err := bindSnapshotPackageAndConsumedAuthority(root, c, s, nil, nil)
	if err != nil {
		return nil, err
	}
	checks = append(checks, selection, func() error {
		for _, ref := range revision.Evidence {
			if _, err := readCompatibilityReference(root, ref); err != nil {
				return err
			}
		}
		return assessment.verify(root, c)
	})
	if len(commitChecks) > 0 {
		*commitChecks[0] = append(*commitChecks[0], checks...)
	} else {
		for _, check := range checks {
			if err := check(); err != nil {
				return nil, err
			}
		}
	}
	return s, nil
}

func (s *QualityCheckSnapshotManifest) rereviewRoot() bool {
	p := s.CurrentRevision
	return s.CurrentReattestation != nil && p != nil && p.SourceSuccessor == nil && p.Delta != nil && p.Baseline.Path == s.CurrentReattestation.Historical.Finalization.SnapshotManifestPath
}

// Discovery is only an identity selection. A matching accepted set must pass
// shared historical integrity and current re-attestation before it can replace
// fresh Generation validation. No compatibility inventory is consulted.
func selectedSnapshotAssessment(root string, c *Catalog, locale string, latest *latestRetranslationUnits, currentPackage *Catalog) (*currentTranslationAssessment, error) {
	candidates, err := finalizedSnapshotCandidates(root, locale, c)
	if err != nil {
		return nil, err
	}
	// Native maintenance within one glossary epoch retains its legacy
	// reader. It need not migrate untouched history into an assessment.
	var nativeGlossary string
	if len(c.TranslationScope) == 0 {
		g, err := readCompatibilityFile(root, glossaryReviewGlossaryPath(locale))
		if err != nil {
			return nil, err
		}
		nativeGlossary = sum(g)
	}
	for _, candidate := range candidates {
		f := &candidate.finalization
		if len(f.Units) != len(latest.ordered) {
			continue
		}
		s, err := readQualityCheckSnapshotSelection(root, locale, f.SnapshotID)
		if err != nil {
			return nil, err
		}
		if len(s.Units) != len(latest.ordered) {
			continue
		}
		match := true
		for j, old := range s.Units {
			// Legacy machine receipts without a package-bound Snapshot
			// still require the original representation reader.
			if old.RepresentationReconciliation != nil && s.ContentPackage == nil {
				match = false
				break
			}
			u := latest.ordered[j]
			if old.Index != j+1 || old.UnitID != u.ID || old.SourceSHA256 != u.SourceSHA256 || old.SourcePath != u.SourcePath || old.UnitKind != u.Kind || !selectedAcceptedUnit(locale, latest, old) {
				match = false
				break
			}
		}
		if !match {
			continue
		}
		if s.GlossarySHA256 == nativeGlossary {
			return nil, nil
		}
		a, err := prepareCurrentTranslationForSnapshot(root, c, locale, f.SnapshotID, currentPackage)
		if err != nil {
			return nil, err
		}
		if err := requireSnapshotReattestation(a.authorization); err != nil {
			return nil, err
		}
		return a, nil
	}
	return nil, nil
}

// A completed native reopen is historical. If this selection was installed,
// the checkpoint's successor bytes (not its displaced predecessor) must still
// be canonical when we publish the new Snapshot.
func verifySnapshotAssessment(root string, c *Catalog, latest *latestRetranslationUnits, assessment *currentTranslationAssessment) error {
	if err := assessment.verify(root, c); err != nil {
		return err
	}
	if err := verifyAcceptedSelection(root, c, latest, assessment, true); err != nil {
		return err
	}
	if len(c.TranslationScope) != 0 {
		return nil
	}
	a := assessment.authorization
	receipts, err := scopeAuthorizationReceipts(root, c, a.Locale)
	if err != nil {
		return err
	}
	for _, r := range receipts {
		prior := r.authorization
		if len(prior.Canonical) == 0 || prior.Historical.Finalization.SnapshotID != a.Historical.Finalization.SnapshotID {
			continue
		}
		installed, err := currentAuthorizationCanonicalTargets(root, c, a)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(installed, prior.Canonical) {
			return fmt.Errorf("canonical checkpoint exact-set mismatch")
		}
	}
	return nil
}

// The member Catalog owns history and eligibility. Its private context supplies
// the current package to reviewed Surface successors and same-package provenance.
func prepareCurrentTranslationForSnapshot(root string, c *Catalog, locale, snapshot string, currentPackage *Catalog) (*currentTranslationAssessment, error) {
	if currentPackage != nil {
		member := *c
		member.sameUnitProvenanceCatalog = currentPackage
		c = &member
	}
	history, err := ReadHistoricalTranslationIntegrity(root, c, locale, snapshot)
	if err != nil {
		return nil, err
	}
	return prepareCurrentTranslationAssessment(root, c, locale, *history, map[string]*machineSelection{})
}

func requireSnapshotReattestation(a *CurrentTranslationAuthorization) error {
	if a.Schema != CurrentTranslationAuthorizationSchema || a.Identity != authorizationIdentity(*a) || len(a.Units) == 0 || a.Compatible+a.Affected != len(a.Units) || a.Stale != 0 || a.Unknown != 0 || len(a.Canonical) != 0 {
		return fmt.Errorf("Snapshot current re-attestation is not a complete machine-valid reviewable scope")
	}
	for _, u := range a.Units {
		if (u.Classification != "compatible" && u.Classification != "affected") || u.Validation != "passed" {
			return fmt.Errorf("Snapshot current re-attestation rejected: unit=%s classification=%s validation=%s", u.Snapshot.UnitID, u.Classification, u.Validation)
		}
	}
	return nil
}

// This optional Snapshot binding reuses the assessment wire format; it is not
// stored as an authorization. Historic readers check its immutable structure;
// current review/scope/bundle readers also independently revalidate it today.
func checkSnapshotReattestation(root string, c *Catalog, s *QualityCheckSnapshotManifest, current bool, reviewLineage ...map[string]bool) error {
	if current && len(reviewLineage) > 0 && reviewLineage[0][sum(mustJSON(s))] {
		return nil
	}
	a := s.CurrentReattestation
	if a == nil {
		if s.CurrentRevision != nil {
			return checkMixedSnapshot(root, c, s, current, map[string]bool{}, reviewLineage...)
		}
		return nil
	}
	if a.Schema != CurrentTranslationAuthorizationSchema || a.Identity != authorizationIdentity(*a) || a.Locale != s.Locale || a.Glossary.Path != s.GlossaryPath || a.Glossary.SHA256 != s.GlossarySHA256 || a.Historical.Finalization.SnapshotID == s.SnapshotID || len(a.Units) != len(s.Units) {
		return fmt.Errorf("Snapshot current re-attestation binding mismatch")
	}
	if s.rereviewRoot() {
		selected, failures, err := assessedSelection(a, s.CurrentRevision)
		if err != nil || len(failures) != 0 || !reflect.DeepEqual(selected, s.Units) {
			return fmt.Errorf("full rereview Snapshot machine baseline identity mismatch: %v", err)
		}
	} else if s.CurrentRevision != nil {
		return checkMixedSnapshot(root, c, s, current, map[string]bool{}, reviewLineage...)
	} else {
		if err := requireSnapshotReattestation(a); err != nil {
			return err
		}
		for i, u := range a.Units {
			if !reflect.DeepEqual(u.Snapshot, s.Units[i]) {
				return fmt.Errorf("Snapshot current re-attestation candidate set mismatch")
			}
		}
	}
	if !current || c == nil {
		return nil
	}
	if err := checkFlatHistoricalIntegrity(root, c, &a.Historical); err != nil {
		return err
	}
	want, err := assessCurrentTranslationProof(root, c, s.Locale, a.Historical)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(a, want) {
		return fmt.Errorf("Snapshot current re-attestation stale")
	}
	if s.rereviewRoot() {
		// Later revisions must still be able to read this exact selection.
		// Never substitute future latest batches for the recorded candidates.
		ordered, _, _, err := localeWorkflowUnitList(c)
		if err != nil {
			return err
		}
		changes := map[int]selectedRetranslationUnit{}
		for _, u := range s.CurrentRevision.Delta {
			e, err := readSnapshotUnitRepositoryEvidence(root, c, s.Locale, u)
			if err != nil {
				return err
			}
			changes[u.Index-1] = selectedRetranslationUnit{batchID: u.SelectedBatchID, batchDir: e.batchDir, manifest: e.record, result: e.result}
		}
		p, err := assessedSuccessors(root, c, a, ordered, changes, true)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(p, s.CurrentRevision) {
			return fmt.Errorf("full rereview successor proof changed")
		}
	}
	if len(reviewLineage) > 0 {
		reviewLineage[0][sum(mustJSON(s))] = true
	}
	return nil
}
