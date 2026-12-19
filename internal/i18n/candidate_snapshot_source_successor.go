package i18n

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

// Source-successor machine evidence belongs to the existing mixed Snapshot.
// It references the adopted source manifest and a sealed, already accepted
// authorization. Neither reference is a new acceptance decision.
type snapshotSourceSuccessor struct {
	Projection    GlossaryArchiveReference `json:"source_manifest"`
	Authorization GlossaryArchiveReference `json:"predecessor_authorization"`
}

func sourceSuccessorInventory(root string, c *Catalog) (GlossaryArchiveReference, map[int]sourcestorage.SourceUnitChange, error) {
	if c.HistoricalPackageReader == nil {
		return GlossaryArchiveReference{}, nil, nil
	}
	ref, projection, err := readAdoptedSourceProjection(root)
	if err != nil || projection == nil {
		return ref, nil, err
	}
	pkg, _, _, ordered, err := translationAuthorizationScope(c)
	if err != nil {
		return ref, nil, err
	}
	out := map[int]sourcestorage.SourceUnitChange{}
	for _, row := range projection.Units {
		if row.Package != pkg {
			continue
		}
		if row.Index < 1 || row.Index > len(ordered) {
			return ref, nil, fmt.Errorf("source successor index outside current package: %d", row.Index)
		}
		u := ordered[row.Index-1]
		if u.ID != row.After || u.Kind != UnitKindPage || u.SourceSHA256 != row.NewSHA || sum(u.Source) != row.NewSHA || out[row.Index].After != "" {
			return ref, nil, fmt.Errorf("source successor mapping does not match the current ordered Page: %s", row.After)
		}
		var route string
		if u.Adapter == nil {
			page, err := c.Page(u.ID)
			if err != nil {
				return ref, nil, err
			}
			route = "/tour" + page.Route
		} else {
			for _, member := range c.Adapted {
				if member.Unit.ID == u.ID && member.StableIndex == row.Index {
					route = member.Route
					break
				}
			}
		}
		if route != row.Route {
			return ref, nil, fmt.Errorf("source successor route mismatch: %s", row.After)
		}
		out[row.Index] = row
	}
	return ref, out, nil
}

// A source successor consumer opens the same current, canonical adoption
// bytes before interpreting its own exact ordered membership.
func readAdoptedSourceProjection(root string) (GlossaryArchiveReference, *sourcestorage.AdoptedProjection, error) {
	m, err := sourcestorage.LoadManifest(root)
	if os.IsNotExist(err) {
		return GlossaryArchiveReference{}, nil, nil
	}
	if err != nil {
		return GlossaryArchiveReference{}, nil, err
	}
	if m.Adoption == nil {
		return GlossaryArchiveReference{}, nil, nil
	}
	ref, err := successorReference(root, sourcestorage.ManifestPath)
	if err != nil {
		return ref, nil, err
	}
	raw, err := readCompatibilityReference(root, ref)
	if err != nil {
		return ref, nil, err
	}
	check, err := sourcestorage.ParseManifest(raw)
	if err != nil || check.Identity != m.Identity {
		return ref, nil, fmt.Errorf("adopted source identity changed during selection: %v", err)
	}
	return ref, check.Adoption, nil
}

func readSourcePredecessor(root, locale string, c *Catalog, ref GlossaryArchiveReference) (*CurrentTranslationAuthorization, error) {
	b, err := readCompatibilityReference(root, ref)
	if err != nil {
		return nil, err
	}
	var a CurrentTranslationAuthorization
	if err := contentidentity.StrictJSON(b, &a); err != nil {
		return nil, err
	}
	pkg, _, scope, ordered, err := translationAuthorizationScope(c)
	f := &a.Historical.Finalization
	if err != nil || a.Schema != CurrentTranslationAuthorizationSchema || a.Locale != locale || f.Locale != locale ||
		a.Package != pkg || a.ScopeIdentity != scope || !a.Ready() || !validSHA256(a.PackageAuthoritySHA) ||
		a.Algorithm != glossaryImpactAlgorithmVersion || a.Normalization != glossaryNormalizationVersion ||
		ref.Path != CurrentTranslationAuthorizationPath(&a) || a.Identity != authorizationIdentity(a) ||
		a.Compatible != len(ordered) || len(a.Units) != len(ordered) || len(f.Units) != len(ordered) {
		return nil, fmt.Errorf("source predecessor requires exact ready authorization for the complete package")
	}
	if err := validateCompatibilityReview(root, locale, a.Glossary.SHA256, a.UnifiedReview); err != nil {
		return nil, err
	}
	if err := checkFlatHistoricalIntegrity(root, c, &a.Historical); err != nil {
		return nil, err
	}
	if pkg == tourNativeTranslationPackage && len(a.Canonical) != len(ordered) {
		return nil, fmt.Errorf("native source predecessor requires its complete installed canonical checkpoint")
	}
	return &a, nil
}

func prepareSourceSuccessorSnapshot(root string, c *Catalog, o QualityCheckSnapshotOptions, pkg *QualityCheckSnapshotPackage, commitChecks ...*[]func() error) (*QualityCheckSnapshotManifest, error) {
	ref, err := successorReference(root, o.SourcePredecessor)
	if err != nil {
		return nil, err
	}
	projection, changes, err := sourceSuccessorInventory(root, c)
	if err != nil {
		return nil, err
	}
	if len(changes) == 0 {
		return nil, fmt.Errorf("no adopted source successor for selected package")
	}
	a, err := readSourcePredecessor(root, o.Locale, c, ref)
	if err != nil {
		return nil, err
	}
	checkActivePredecessor := func() error {
		if pkg == nil || c.SourcePredecessorFinalization == nil {
			return nil
		}
		active, err := c.SourcePredecessorFinalization(o.Locale, pkg.ID)
		if err != nil || !slices.Contains(a.Historical.References, active) || active.Path != filepath.ToSlash(qualityCheckFinalizationPath("", o.Locale, a.Historical.Finalization.SnapshotID)) {
			return fmt.Errorf("source predecessor does not match the active package Finalization: %v", err)
		}
		return nil
	}
	if err := checkActivePredecessor(); err != nil {
		return nil, err
	}
	latest, err := selectLatestRetranslationUnits(root, c, o.Locale, true)
	if err != nil {
		return nil, err
	}
	s := &QualityCheckSnapshotManifest{
		SchemaVersion: QualityCheckSnapshotSchemaVersion, SnapshotID: o.SnapshotID, Locale: o.Locale,
		UnitCount: len(latest.ordered), PageCount: latest.pageCount, ExampleCount: latest.exampleCount, ContentPackage: pkg,
		GlossaryPath: a.Glossary.Path, GlossarySHA256: a.Glossary.SHA256,
	}
	s.CurrentRevision = &QualityCheckSnapshotRevision{
		Baseline:        GlossaryArchiveReference{a.Historical.Finalization.SnapshotManifestPath, a.Historical.Finalization.SnapshotManifestSHA256},
		SourceSuccessor: &snapshotSourceSuccessor{Projection: projection, Authorization: ref},
	}
	s.Units, s.CurrentRevision.Delta, s.CurrentRevision.Evidence, err = sourceSuccessorSnapshotUnits(root, c, s, a, changes, latest)
	if err != nil {
		return nil, err
	}
	checkInstalledPredecessor := func() error {
		if len(a.Canonical) == 0 {
			return nil
		}
		return checkSourceSuccessorCarryInstallation(root, c, s)
	}
	if err := checkInstalledPredecessor(); err != nil {
		return nil, err
	}
	s.CurrentRevision.Identity = snapshotRevisionIdentity(*s.CurrentRevision)
	checks, err := bindSnapshotPackageAndConsumedAuthority(root, c, s, nil, nil)
	if err != nil {
		return nil, err
	}
	checks = append(checks, func() error {
		if err := checkActivePredecessor(); err != nil {
			return err
		}
		if err := checkSourceSuccessorSnapshot(root, c, s, true); err != nil {
			return err
		}
		if err := checkInstalledPredecessor(); err != nil {
			return err
		}
		return sourceSuccessorLatestDelta(root, c, s)
	})
	if len(commitChecks) != 0 {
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

func sourceSuccessorLatestDelta(root string, c *Catalog, s *QualityCheckSnapshotManifest) error {
	latest, err := selectLatestRetranslationUnits(root, c, s.Locale, true)
	if err != nil {
		return err
	}
	for _, row := range s.CurrentRevision.Delta {
		u, err := c.Unit(row.UnitID)
		choice := latest.selectedByID[row.UnitID]
		if err != nil || !selectedRetranslationIdentityMatches(u, choice) || !choiceMatchesSnapshot(s.Locale, choice, row) || choice.result.Status != "passed" {
			return fmt.Errorf("source successor latest delta changed: %s", row.UnitID)
		}
	}
	return nil
}

func verifyFrozenSourceSuccessorMapping(raw []byte, s *QualityCheckSnapshotManifest, a *CurrentTranslationAuthorization) error {
	m, err := sourcestorage.ParseManifest(raw)
	if err != nil || m.Adoption == nil {
		return fmt.Errorf("invalid frozen source successor manifest: %v", err)
	}
	return verifySourceSuccessorMapping(m.Adoption.Units, s, a)
}

func verifySourceSuccessorMapping(rows []sourcestorage.SourceUnitChange, s *QualityCheckSnapshotManifest, a *CurrentTranslationAuthorization) error {
	if len(s.Units) != len(a.Units) {
		return fmt.Errorf("frozen source successor membership changed")
	}
	seen := map[int]bool{}
	count := 0
	for _, row := range rows {
		if row.Package != a.Package {
			continue
		}
		count++
		if row.Index < 1 || row.Index > len(s.Units) || seen[row.Index] || !sourceSuccessorFresh(s, row.Index) {
			return fmt.Errorf("frozen source successor delta not exact")
		}
		seen[row.Index] = true
		old, current := a.Units[row.Index-1].Snapshot, s.Units[row.Index-1]
		if row.Before != old.UnitID || row.After != current.UnitID || row.OldSHA != old.SourceSHA256 || row.NewSHA != current.SourceSHA256 ||
			old.UnitKind != UnitKindPage || current.UnitKind != UnitKindPage || current.SourcePath != old.SourcePath {
			return fmt.Errorf("frozen source successor mapping differs: %s", row.After)
		}
	}
	if count != len(s.CurrentRevision.Delta) {
		return fmt.Errorf("frozen source successor delta count differs")
	}
	return nil
}

func sourceSuccessorSnapshotUnits(root string, c *Catalog, s *QualityCheckSnapshotManifest, a *CurrentTranslationAuthorization, changes map[int]sourcestorage.SourceUnitChange, latest *latestRetranslationUnits) ([]QualityCheckSnapshotUnit, []QualityCheckSnapshotUnit, []GlossaryArchiveReference, error) {
	if err := CheckPromotionTransactionState(root, s.Locale); err != nil {
		return nil, nil, nil, err
	}
	_, err := readCompatibilityReference(root, a.Glossary)
	if err != nil || a.Glossary.Path != glossaryReviewGlossaryPath(s.Locale) {
		return nil, nil, nil, fmt.Errorf("source successor predecessor glossary changed: %v", err)
	}
	g, err := LoadGlossary(root, s.Locale)
	if err != nil {
		return nil, nil, nil, err
	}
	review, err := RequireUnifiedGlossaryReview(root, s.Locale)
	if err != nil {
		return nil, nil, nil, err
	}
	refs := []GlossaryArchiveReference{review}
	canonical := map[string]string{}
	for _, r := range a.Canonical {
		canonical[r.Path] = r.SHA256
	}
	units := make([]QualityCheckSnapshotUnit, 0, len(latest.ordered))
	delta := make([]QualityCheckSnapshotUnit, 0, len(changes))
	for i, u := range latest.ordered {
		f, accepted := a.Historical.Finalization.Units[i], a.Units[i]
		old := f.Snapshot
		if f.Rating != "A" || f.Index != i+1 || old.Index != i+1 || f.UnitID != old.UnitID ||
			!reflect.DeepEqual(old, accepted.Snapshot) || old.UnitKind != u.Kind || old.SourcePath != u.SourcePath ||
			accepted.Classification != "compatible" || accepted.Validation != "passed" || accepted.CurrentSourceSHA != old.SourceSHA256 ||
			accepted.ReviewerGlossarySHA != a.Historical.ReviewerGlossaries[i] {
			return nil, nil, nil, fmt.Errorf("source successor predecessor ordered A binding differs: %s", u.ID)
		}
		source, err := readTranslationUnitSource(root, u)
		if err != nil || validateSnapshotSourceIdentity(c, u, source) != nil {
			return nil, nil, nil, fmt.Errorf("source successor current source differs: %s", u.ID)
		}
		row, changed := changes[i+1]
		if changed {
			if row.Before != old.UnitID || row.OldSHA != old.SourceSHA256 || row.After != u.ID {
				return nil, nil, nil, fmt.Errorf("source successor predecessor mapping differs: %s", u.ID)
			}
			choice, ok := latest.selectedByID[u.ID]
			if !ok || !selectedRetranslationIdentityMatches(u, choice) {
				return nil, nil, nil, fmt.Errorf("source successor Page requires new current-source machine evidence: %s", u.ID)
			}
			v, err := validateSelectedRetranslationCandidate(root, c, s.Locale, g, u, choice)
			if err != nil {
				return nil, nil, nil, err
			}
			batch, err := readRetranslationProcessManifest(choice.batchDir, s.Locale, choice.batchID)
			if err != nil {
				return nil, nil, nil, err
			}
			base := "data/retranslation-runs/" + s.Locale + "/" + choice.batchID + "/"
			next := old
			next.UnitID, next.SourceSHA256, next.SelectedBatchID, next.Attempt = u.ID, u.SourceSHA256, choice.batchID, v.attempt
			next.RepresentationReconciliation = nil
			next.CandidatePath, next.CandidateSHA256 = base+v.candidatePath, sum(v.candidate)
			next.ValidationPath, next.ValidationSHA256 = base+v.validationPath, sum(v.validationData)
			if old.PageSection != nil {
				page, err := c.Page(u.ID)
				if err != nil {
					return nil, nil, nil, err
				}
				next.PageSection = &QualityCheckPageSectionIdentity{page.Article, page.SectionNumber, page.SourceTitle, page.Route}
			}
			for _, path := range []string{base + "manifest.json", base + "result.json", base + choice.manifest.InputPath, base + v.validation.RawResponsePath} {
				r, err := successorReference(root, path)
				if err != nil {
					return nil, nil, nil, err
				}
				if !slices.Contains(refs, r) {
					refs = append(refs, r)
				}
			}
			raw, err := readCompatibilityFile(root, base+v.validation.RawResponsePath)
			if err != nil {
				return nil, nil, nil, err
			}
			if _, err := historicalImportedInvocationReferences(root, c, batch, choice.manifest, *v.validation, raw, nil); err != nil {
				return nil, nil, nil, fmt.Errorf("source successor requires exact new Generation provenance: %w", err)
			}
			units, delta = append(units, next), append(delta, next)
			continue
		}
		if old.UnitID != u.ID || old.SourceSHA256 != u.SourceSHA256 {
			return nil, nil, nil, fmt.Errorf("source change outside the adopted successor mapping: %s", u.ID)
		}
		candidate, err := readCompatibilityReference(root, GlossaryArchiveReference{old.CandidatePath, old.CandidateSHA256})
		if err != nil {
			return nil, nil, nil, err
		}
		if len(canonical) != 0 {
			path, err := canonicalTranslationUnitCandidatePath(s.Locale, u)
			if err != nil {
				return nil, nil, nil, err
			}
			want := candidate
			if u.Kind == UnitKindPage {
				want = canonicalizeCandidateEOF(candidate)
			}
			// The predecessor's canonical binding is immutable evidence of its
			// installation. A later authorized revision may replace live bytes.
			if canonical[path] != sum(want) {
				return nil, nil, nil, fmt.Errorf("sealed canonical binding differs from source predecessor: %s", u.ID)
			}
		}
		protected, err := prepareTranslationUnitInput(u, g)
		if err != nil || sum([]byte(protected.Text)) != accepted.ProtectedInputSHA {
			return nil, nil, nil, fmt.Errorf("source successor unchanged Page has new protected input: %s", u.ID)
		}
		if err := validateTranslationUnitWithGlossary(root, c, u, s.Locale, candidate, g); err != nil {
			return nil, nil, nil, fmt.Errorf("source successor unchanged candidate is not currently valid: %s: %w", u.ID, err)
		}
		units = append(units, old)
	}
	slices.SortFunc(refs, func(a, b GlossaryArchiveReference) int { return strings.Compare(a.Path, b.Path) })
	return units, delta, refs, nil
}

func checkSourceSuccessorSnapshot(root string, c *Catalog, s *QualityCheckSnapshotManifest, current bool) error {
	p := s.CurrentRevision
	if s.CurrentReattestation != nil || s.ConsumedFreshSurfaceAuthority != nil || p.SourceSuccessor.Projection.Path != sourcestorage.ManifestPath ||
		!validSHA256(p.SourceSuccessor.Projection.SHA256) || !validSHA256(p.SourceSuccessor.Authorization.SHA256) ||
		!validPathForSnapshotReference(p.SourceSuccessor.Authorization.Path) {
		return fmt.Errorf("invalid source successor Snapshot binding")
	}
	if !current || c == nil {
		return nil
	}
	projection, changes, err := sourceSuccessorInventory(root, c)
	if err != nil || projection != p.SourceSuccessor.Projection || len(changes) != len(p.Delta) {
		return fmt.Errorf("source successor Snapshot source projection changed: %v", err)
	}
	a, err := readSourcePredecessor(root, s.Locale, c, p.SourceSuccessor.Authorization)
	if err != nil {
		return err
	}
	if p.Baseline != (GlossaryArchiveReference{a.Historical.Finalization.SnapshotManifestPath, a.Historical.Finalization.SnapshotManifestSHA256}) ||
		s.GlossaryPath != a.Glossary.Path || s.GlossarySHA256 != a.Glossary.SHA256 {
		return fmt.Errorf("source successor Snapshot predecessor identity differs")
	}
	ordered, pages, examples, err := localeWorkflowUnitList(c)
	if err != nil || len(ordered) != s.UnitCount || pages != s.PageCount || examples != s.ExampleCount {
		return fmt.Errorf("source successor Snapshot must bind complete current membership: %v", err)
	}
	latest := &latestRetranslationUnits{ordered: ordered, selectedByID: map[string]selectedRetranslationUnit{}}
	for _, u := range p.Delta {
		e, err := readOrdinarySnapshotUnitRepositoryEvidence(root, s.Locale, u)
		if err != nil {
			return err
		}
		m, err := readRetranslationProcessManifest(e.batchDir, s.Locale, u.SelectedBatchID)
		if err != nil {
			return err
		}
		latest.selectedByID[u.UnitID] = selectedRetranslationUnit{batchID: u.SelectedBatchID, batchDir: e.batchDir, artifactEOF: m.ArtifactEOF, manifest: e.record, result: e.result}
	}
	units, delta, refs, err := sourceSuccessorSnapshotUnits(root, c, s, a, changes, latest)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(units, s.Units) || !reflect.DeepEqual(delta, p.Delta) || !reflect.DeepEqual(refs, p.Evidence) {
		return fmt.Errorf("source successor Snapshot exact evidence set differs")
	}
	return nil
}

// Source successor creation and its direct promotion must still observe the
// unchanged predecessor installation. Historical/current machine readers do
// not repeat this admission; a canonical authorization independently checks
// the exact targets of the Finalization it is establishing or consuming.
func checkSourceSuccessorCarryInstallation(root string, c *Catalog, s *QualityCheckSnapshotManifest) error {
	for _, u := range s.Units {
		if sourceSuccessorFresh(s, u.Index) {
			continue
		}
		if _, err := currentAuthorizationCanonicalTarget(root, c, s.Locale, u); err != nil {
			return fmt.Errorf("installed canonical candidate differs from source predecessor: %s: %w", u.UnitID, err)
		}
	}
	return nil
}

func validPathForSnapshotReference(path string) bool {
	return filepath.IsLocal(path) && filepath.ToSlash(filepath.Clean(path)) == path
}

func sourceSuccessorFresh(s *QualityCheckSnapshotManifest, index int) bool {
	return slices.ContainsFunc(s.CurrentRevision.Delta, func(u QualityCheckSnapshotUnit) bool { return u.Index == index })
}

func (e *qualityCheckEvaluation) sourceSuccessorCarry(s *QualityCheckSnapshotManifest, previous string) (*QualityCheckSnapshotManifest, map[string]effectiveQualityCheckResult, error) {
	p := s.CurrentRevision
	if p.Baseline.Path != filepath.ToSlash(qualityCheckSnapshotManifestPath("", s.Locale, previous)) {
		return nil, nil, fmt.Errorf("source successor QC requires the bound predecessor")
	}
	a, err := readSourcePredecessor(e.root, s.Locale, e.catalog, p.SourceSuccessor.Authorization)
	if err != nil {
		return nil, nil, err
	}
	if a.Historical.Finalization.SnapshotID != previous || a.Historical.Finalization.SnapshotManifestSHA256 != p.Baseline.SHA256 {
		return nil, nil, fmt.Errorf("source successor QC predecessor identity differs")
	}
	recorded := newQualityCheckEvaluation(e.root, e.locale, e.catalog)
	recorded.originalOnly = true
	if err := recorded.materializeOriginalFinalization(&a.Historical); err != nil {
		return nil, nil, err
	}
	m := recorded.effective[previous]
	carried := map[string]effectiveQualityCheckResult{}
	for i, u := range s.Units {
		if sourceSuccessorFresh(s, i+1) {
			continue
		}
		prior, ok := m.results[u.UnitID]
		if !ok || !reflect.DeepEqual(prior.unit, u) {
			return nil, nil, fmt.Errorf("source successor QC carry differs from original A: %s", u.UnitID)
		}
		prior.currentReattested = true
		prior.compatibilityChain = a.Historical.Finalization.Units[i].CompatibilityChain
		carried[u.UnitID] = prior
	}
	return m.snapshot, carried, nil
}

func readSourceSuccessorCarryEvidence(root string, c *Catalog, u QualityCheckSnapshotUnit) (*snapshotUnitRepositoryEvidence, error) {
	unit, err := c.Unit(u.UnitID)
	if err != nil || unit.Kind != u.UnitKind || unit.SourcePath != u.SourcePath || unit.SourceSHA256 != u.SourceSHA256 {
		return nil, fmt.Errorf("source successor carry Unit identity differs: %s", u.UnitID)
	}
	candidate, err := readCompatibilityReference(root, GlossaryArchiveReference{u.CandidatePath, u.CandidateSHA256})
	if err != nil {
		return nil, err
	}
	if _, err := readCompatibilityReference(root, GlossaryArchiveReference{u.ValidationPath, u.ValidationSHA256}); err != nil {
		return nil, err
	}
	return &snapshotUnitRepositoryEvidence{unit: unit, candidate: candidate}, nil
}

// Re-attest the selected machine-valid portfolio after its new independent A.
// A carry remains tied to the Snapshot's sealed predecessor. Fresh entries
// retain their ordinary still-current Generation and attempt checks.
func assessMachineBoundFinalization(root string, c *Catalog, s *QualityCheckSnapshotManifest, proof HistoricalFinalizationIntegrity) (*currentTranslationAssessment, error) {
	if len(proof.Finalization.Units) != s.UnitCount || len(proof.ReviewerGlossaries) != s.UnitCount {
		return nil, fmt.Errorf("incomplete machine-bound Finalization")
	}
	if err := checkSnapshotReattestation(root, c, s, true); err != nil {
		return nil, err
	}
	pkg, authority, scope, ordered, err := translationAuthorizationScope(c)
	if err != nil {
		return nil, err
	}
	review, err := RequireUnifiedGlossaryReview(root, s.Locale)
	if err != nil {
		return nil, err
	}
	g, err := LoadGlossary(root, s.Locale)
	if err != nil {
		return nil, err
	}
	a := &CurrentTranslationAuthorization{
		Schema: CurrentTranslationAuthorizationSchema, Locale: s.Locale, Package: pkg, PackageAuthoritySHA: authority, ScopeIdentity: scope,
		Historical: proof, Glossary: GlossaryArchiveReference{s.GlossaryPath, s.GlossarySHA256}, UnifiedReview: review,
		Algorithm: glossaryImpactAlgorithmVersion, Normalization: glossaryNormalizationVersion,
	}
	for i, u := range ordered {
		f := proof.Finalization.Units[i]
		if f.Rating != "A" || !reflect.DeepEqual(f.Snapshot, s.Units[i]) {
			return nil, fmt.Errorf("machine-bound finalization lacks exact A: %s", u.ID)
		}
		authority, err := currentTranslationAuthority(root, u, s.Locale)
		if err != nil || !validSHA256(authority) {
			return nil, fmt.Errorf("machine-bound current adapter authority: %s: %v", u.ID, err)
		}
		input, err := prepareTranslationUnitInput(u, g)
		if err != nil {
			return nil, err
		}
		x := CurrentTranslationAssessmentUnit{
			Snapshot: f.Snapshot, ReviewerGlossarySHA: proof.ReviewerGlossaries[i], CurrentSourceSHA: u.SourceSHA256,
			AuthoritySHA: authority, ProtectedInputSHA: sum([]byte(input.Text)), Classification: "compatible", Reasons: []string{}, Validation: "passed",
		}
		x.ValidationIdentity = translationValidationIdentity(x, s.GlossarySHA256)
		a.Units = append(a.Units, x)
		a.Compatible++
	}
	a.Identity = authorizationIdentity(*a)
	result := &currentTranslationAssessment{authorization: a, historical: &historicalInvocationProof{proof: &proof}, ordered: ordered}
	if err := result.verify(root, c); err != nil {
		return nil, err
	}
	return result, nil
}
