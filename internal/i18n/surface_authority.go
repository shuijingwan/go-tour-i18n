package i18n

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
)

const SurfaceTranslationUnitLanguage = "translation-unit-language"

// SurfaceCandidateArtifact is representation-neutral. Snapshot evidence binds
// the actual restored canonical bytes, never the protected model response.
type SurfaceCandidateArtifact struct {
	SnapshotID string                   `json:"snapshot_id"`
	Unit       QualityCheckSnapshotUnit `json:"unit"`
}
type SurfaceLanguageFinding struct {
	ID        string                     `json:"id"`
	Finding   string                     `json:"finding"`
	Class     string                     `json:"class,omitempty"`
	Artifacts []SurfaceCandidateArtifact `json:"artifacts,omitempty"`
}

// A read-only projection of an independent Surface receipt. The reader checks
// the original receipt/session/scope; shared code alone authorizes exact TUs.
type SurfaceReviewAuthority struct {
	Locale          string                     `json:"locale"`
	ReviewID        string                     `json:"review_id"`
	Stage           string                     `json:"stage"`
	Receipt         GlossaryArchiveReference   `json:"receipt"`
	ReceiptIdentity string                     `json:"receipt_identity"`
	ScopeIdentity   string                     `json:"scope_identity"`
	Evidence        GlossaryArchiveReference   `json:"evidence"`
	Context         []GlossaryArchiveReference `json:"context"`
	Findings        []SurfaceLanguageFinding   `json:"findings"`

	ReadHistoricalTourCandidate HistoricalContextReader `json:"-"`
}
type SurfaceAuthorityReader func(root, locale, reviewID string, current bool, inventory *Catalog) (*SurfaceReviewAuthority, error)

func (a *SurfaceReviewAuthority) sealed() *SurfaceReviewAuthority {
	if a == nil || a.ReadHistoricalTourCandidate == nil {
		return a
	}
	copy := *a
	copy.ReadHistoricalTourCandidate = nil
	return &copy
}

// ExactSourceTranslationUnit maps an explicit frozen source identity, not a
// route, fuzzy name or latest candidate. Tour section hashes disambiguate a
// multi-section physical article; identical matches are still rejected.
func (c *Catalog) ExactSourceTranslationUnit(path string, kind UnitKind, sha string) (*TranslationUnit, error) {
	if c == nil || path == "" || sha == "" {
		return nil, fmt.Errorf("exact source identity required")
	}
	// Inspect inventory directly: default Tour scheduling deliberately excludes
	// adapted packages. Scheduling must not hide mapping ambiguity.
	units := []*TranslationUnit{}
	for _, p := range c.Pages {
		units = append(units, &TranslationUnit{ID: p.ID, Kind: UnitKindPage, SourcePath: "_content/tour/" + p.Article, SourceSHA256: p.SourceSHA256, Source: p.Source})
	}
	for _, a := range c.Adapted {
		u := a.Unit
		u.Adapter = a.Adapter
		units = append(units, &u)
	}
	for _, e := range c.Examples {
		units = append(units, &TranslationUnit{ID: e.ID, Kind: UnitKindExample, SourcePath: e.SourcePath, SourceSHA256: e.SourceSHA256, Source: e.Source})
	}
	var found *TranslationUnit
	matches := 0
	for _, u := range units {
		if u.SourcePath == path && u.Kind == kind && u.SourceSHA256 == sha {
			found = u
			matches++
		}
	}
	if matches != 1 {
		return nil, fmt.Errorf("exact source mapping requires one TranslationUnit, got %d: %s", matches, path)
	}
	return found, nil
}

// ValidateSurfaceCandidateArtifact never trusts an artifact's claimed UnitID:
// exact source mapping and immutable Snapshot/validation prove it first.
func ValidateSurfaceCandidateArtifact(root string, c *Catalog, locale string, a SurfaceCandidateArtifact) error {
	return validateSurfaceCandidateArtifact(root, c, locale, a, nil, false)
}

// ValidateSurfaceCandidatePackageArtifacts binds a complete current inventory
// to its original Snapshot artifacts. Frozen provenance is not current language
// authorization: the Surface caller must also verify its current package closure.
func ValidateSurfaceCandidatePackageArtifacts(root string, c *Catalog, locale string, artifacts []SurfaceCandidateArtifact) error {
	_, _, _, units, err := translationAuthorizationScope(c)
	if err != nil || len(units) != len(artifacts) || len(units) == 0 {
		return fmt.Errorf("complete explicit registered package scope required for Surface candidates")
	}
	byID := map[string]QualityCheckSnapshotUnit{}
	for _, a := range artifacts {
		if _, duplicate := byID[a.Unit.UnitID]; duplicate {
			return fmt.Errorf("duplicate Surface candidate Unit")
		}
		byID[a.Unit.UnitID] = a.Unit
	}
	for _, u := range units {
		a, ok := byID[u.ID]
		if !ok || a.UnitKind != u.Kind || a.SourcePath != u.SourcePath || a.SourceSHA256 != u.SourceSHA256 {
			return fmt.Errorf("Surface candidate current package exact-set mismatch: %s", u.ID)
		}
	}
	if err := validateSurfaceCandidateArtifacts(root, c, locale, artifacts, true, false); err != nil {
		return err
	}
	return RequireCurrentGlossaryReview(root, locale)
}

// ValidateSurfaceCandidateArtifacts shares reconciliation preparation and frozen
// Snapshot/package resolution only for this call. Every artifact still passes
// exact mapping, Snapshot membership and the native per-Unit machine proof.
// Reused references are rechecked; no validation result survives the call.
func ValidateSurfaceCandidateArtifacts(root string, c *Catalog, locale string, artifacts []SurfaceCandidateArtifact) error {
	return validateSurfaceCandidateArtifacts(root, c, locale, artifacts, false, false)
}

// ValidateReviewedSurfaceCandidateArtifacts replays a sealed review's original
// artifacts. Changed Unit IDs require native successor evidence. Authorization
// of the Units selected by a reopen still uses exact current membership.
func ValidateReviewedSurfaceCandidateArtifacts(root string, c *Catalog, locale string, artifacts []SurfaceCandidateArtifact) error {
	return validateSurfaceCandidateArtifacts(root, c, locale, artifacts, false, true)
}

func validateSurfaceCandidateArtifacts(root string, c *Catalog, locale string, artifacts []SurfaceCandidateArtifact, historical, reviewed bool) error {
	machines := map[string]*machineSelection{}
	snapshots := map[string]surfaceSnapshotEvidence{}
	for _, a := range artifacts {
		if err := validateSurfaceCandidateArtifactInWorld(root, c, locale, a, machines, historical, reviewed, snapshots); err != nil {
			return err
		}
	}
	// Preparation reads frozen and mutable inputs. Rebind them before returning
	// so shared preparation cannot conceal a change during the batch.
	dependencies := map[GlossaryArchiveReference]bool{}
	contexts := map[*machineReconciliationContext]bool{}
	for _, m := range machines {
		refs := append(machineAuthorityReferences(m),
			GlossaryArchiveReference{Path: m.unit.Predecessor.CandidatePath, SHA256: m.unit.Predecessor.CandidateSHA256},
			GlossaryArchiveReference{Path: m.unit.Predecessor.ValidationPath, SHA256: m.unit.Predecessor.ValidationSHA256})
		for _, q := range m.receipt.QCInputs {
			refs = append(refs, GlossaryArchiveReference{Path: q.Path, SHA256: q.SHA256})
		}
		for _, ref := range refs {
			dependencies[ref] = true
		}
		contexts[m.ctx] = true
	}
	for ref := range dependencies {
		b, err := readSnapshotReferencedFile(root, ref.Path)
		if err != nil || sum(b) != ref.SHA256 {
			return fmt.Errorf("Surface machine dependency changed: %s", ref.Path)
		}
	}
	for ctx := range contexts {
		var b []byte
		var err error
		if historical {
			b, err = readArchivedGlossary(root, locale, ctx.currentGlossarySHA)
		} else {
			b, err = readSnapshotReferencedFile(root, glossaryReviewGlossaryPath(locale))
		}
		if err != nil || sum(b) != ctx.currentGlossarySHA {
			return fmt.Errorf("Surface machine glossary changed during invocation")
		}
		latest, err := selectLatestRetranslationUnits(root, ctx.resolution.HistoricalCatalog, locale, true)
		if err != nil || !reflect.DeepEqual(latest.selectedByID, ctx.oldLatest.selectedByID) {
			return fmt.Errorf("Surface machine historical selection changed during invocation: %v", err)
		}
	}
	if len(machines) > 0 && !historical {
		if err := RequireCurrentGlossaryReview(root, locale); err != nil {
			return err
		}
	}
	for _, snapshot := range snapshots {
		if err := checkFrozenRepresentationReferences(root, snapshot.refs); err != nil {
			return err
		}
		if snapshot.machineFacts.original != nil {
			if err := checkFlatHistoricalIntegrity(root, c, snapshot.machineFacts.original); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateSurfaceCandidateArtifact(root string, c *Catalog, locale string, a SurfaceCandidateArtifact, machines map[string]*machineSelection, historical bool, snapshots ...map[string]surfaceSnapshotEvidence) error {
	return validateSurfaceCandidateArtifactInWorld(root, c, locale, a, machines, historical, false, snapshots...)
}

func validateSurfaceCandidateArtifactInWorld(root string, c *Catalog, locale string, a SurfaceCandidateArtifact, machines map[string]*machineSelection, historical, reviewed bool, snapshots ...map[string]surfaceSnapshotEvidence) error {
	u, err := c.ExactSourceTranslationUnit(a.Unit.SourcePath, a.Unit.UnitKind, a.Unit.SourceSHA256)
	if reviewed && c != nil && c.sameUnitProvenanceCatalog != nil {
		owner := c.sameUnitProvenanceCatalog
		_, _, _, selected, scopeErr := translationAuthorizationScope(owner)
		if scopeErr != nil || len(owner.TranslationScope) == 0 {
			return fmt.Errorf("Surface artifact successor requires its explicit current package: %s", a.Unit.UnitID)
		}
		// An unchanged artifact from another package still belongs to its
		// historical inventory. Look at the selected owner's source coordinates
		// before choosing the successor path, and then require the exact SHA.
		inOwner := false
		for _, candidate := range selected {
			if candidate.SourcePath == a.Unit.SourcePath && candidate.Kind == a.Unit.UnitKind {
				inOwner = true
				break
			}
		}
		if inOwner || (err == nil && u.ID != a.Unit.UnitID) {
			current, currentErr := owner.ExactSourceTranslationUnit(a.Unit.SourcePath, a.Unit.UnitKind, a.Unit.SourceSHA256)
			if currentErr != nil {
				return currentErr
			}
			if current.ID != a.Unit.UnitID {
				return validateFrozenReviewedSurfaceCandidate(root, owner, locale, a, current)
			}
		}
	}
	if err != nil {
		return err
	}
	if u.ID != a.Unit.UnitID {
		if reviewed && c.sameUnitProvenanceCatalog == nil {
			return validateFrozenReviewedSurfaceCandidate(root, c, locale, a, u)
		}
		return fmt.Errorf("Surface artifact UnitID differs from exact source mapping")
	}
	return validateHistoricalSurfaceCandidateArtifact(root, c, locale, a, machines, historical, snapshots...)
}

func validateFrozenReviewedSurfaceCandidate(root string, c *Catalog, locale string, a SurfaceCandidateArtifact, current *TranslationUnit) error {
	if err := ValidateLocaleName(locale); err != nil {
		return err
	}
	if err := validateSnapshotID(a.SnapshotID); err != nil {
		return err
	}
	pkg, authority, _, _, err := translationAuthorizationScope(c)
	if err != nil || len(c.TranslationScope) == 0 || !c.inTranslationScope(current.ID) {
		return fmt.Errorf("Surface artifact successor requires its explicit current package: %s", a.Unit.UnitID)
	}
	if _, _, err := snapshotPackageCatalog(c, pkg); err != nil {
		return fmt.Errorf("Surface artifact successor package authority mismatch: %s: %w", a.Unit.UnitID, err)
	}
	path := "data/quality-check-snapshots/" + locale + "/" + a.SnapshotID + "/manifest.json"
	ref, err := successorReference(root, path)
	if err != nil {
		return err
	}
	s, err := readQualityCheckSnapshot(root, locale, a.SnapshotID, false)
	if err != nil {
		return err
	}
	if !surfaceSnapshotContainsArtifact(s, a) {
		return fmt.Errorf("Surface artifact differs from reviewed Snapshot")
	}
	if b := s.ContentPackage; b != nil && (b.ID != pkg || b.AuthoritySHA256 != authority) {
		return fmt.Errorf("Surface artifact successor package authority mismatch: %s", a.Unit.UnitID)
	}
	frozen, refs, err := frozenRepresentationSnapshotCatalogWithMembership(root, c, locale, s, pkg, authority, s.ContentPackage == nil)
	if err != nil {
		return fmt.Errorf("Surface artifact UnitID differs from exact source mapping: %w", err)
	}
	if err := validateSurfaceCandidateArtifact(root, frozen, locale, a, nil, true); err != nil {
		return err
	}
	return checkFrozenRepresentationReferences(root, append(refs, ref))
}

// This validates original membership/bytes against an explicitly reconstructed
// historical inventory. It never grants current authorization or aliases IDs.
func ValidateHistoricalSurfaceCandidateArtifact(root string, c *Catalog, locale string, a SurfaceCandidateArtifact) error {
	return validateHistoricalSurfaceCandidateArtifact(root, c, locale, a, nil, true)
}

func validateHistoricalSurfaceCandidateArtifact(root string, c *Catalog, locale string, a SurfaceCandidateArtifact, machines map[string]*machineSelection, historical bool, snapshots ...map[string]surfaceSnapshotEvidence) error {
	context := map[string]surfaceSnapshotEvidence{}
	if len(snapshots) > 0 && snapshots[0] != nil {
		context = snapshots[0]
	}
	s, representationRefs, err := surfaceCandidateSnapshot(root, c, locale, a.SnapshotID, context)
	if err != nil {
		return err
	}
	if !surfaceSnapshotContainsArtifact(s, a) {
		return fmt.Errorf("Surface artifact differs from reviewed Snapshot")
	}
	if a.Unit.RepresentationReconciliation != nil {
		// A warm context never replaces verification of the claimed receipt.
		if _, err := readMachineReceipt(root, *a.Unit.RepresentationReconciliation); err != nil {
			return err
		}
		facts := context[a.SnapshotID].machineFacts
		if facts.original != nil {
			// The unchanged Unit is part of the machine baseline's sealed
			// finalization, verified once for this invocation. Its exact
			// candidate/validation/receipt and source identity remain bound;
			// no historical replacement construction is needed for a Surface
			// artifact. The caller's closure and finding gates own currentness.
			i := a.Unit.Index - 1
			if i < 0 || i >= len(facts.snapshot.Units) || !reflect.DeepEqual(facts.snapshot.Units[i], a.Unit) || !slices.Contains(facts.original.References, *a.Unit.RepresentationReconciliation) {
				return fmt.Errorf("Surface candidate differs from sealed machine predecessor")
			}
			if !historical {
				evaluation := newQualityCheckEvaluation(root, locale, c)
				var evidence *snapshotUnitRepositoryEvidence
				evidence, err = evaluation.readMachineFacts(facts, a.Unit, nil)
				if err == nil && evidence == nil {
					_, _, err = machineSnapshotEvidenceInWorld(root, c, locale, a.Unit, machines, false)
				}
			}
		} else {
			_, _, err = machineSnapshotEvidenceInWorld(root, c, locale, a.Unit, machines, historical)
		}
	} else {
		_, err = readSnapshotUnitRepositoryEvidence(root, c, locale, a.Unit)
	}
	if err != nil {
		return err
	}
	return checkFrozenRepresentationReferences(root, representationRefs)
}

func surfaceSnapshotContainsArtifact(s *QualityCheckSnapshotManifest, a SurfaceCandidateArtifact) bool {
	index := a.Unit.Index
	return index > 0 && index <= len(s.Units) && reflect.DeepEqual(s.Units[index-1], a.Unit)
}

type surfaceSnapshotEvidence struct {
	manifest     *QualityCheckSnapshotManifest
	refs         []GlossaryArchiveReference
	machineFacts effectiveQualityCheckMaterialization
}

// One batch owns this map under a fixed root/locale/current Catalog. Only the
// frozen representation world is reused, never artifact or language approval.
func surfaceCandidateSnapshot(root string, c *Catalog, locale, snapshotID string, contexts ...map[string]surfaceSnapshotEvidence) (*QualityCheckSnapshotManifest, []GlossaryArchiveReference, error) {
	var snapshots map[string]surfaceSnapshotEvidence
	if len(contexts) > 0 {
		snapshots = contexts[0]
	}
	if cached, ok := snapshots[snapshotID]; ok {
		if err := checkFrozenRepresentationReferences(root, cached.refs); err != nil {
			return nil, nil, err
		}
		return cached.manifest, cached.refs, nil
	}
	var manifestRef GlossaryArchiveReference
	if snapshots != nil {
		manifestRef.Path = "data/quality-check-snapshots/" + locale + "/" + snapshotID + "/manifest.json"
		b, err := readSnapshotReferencedFile(root, manifestRef.Path)
		if err != nil {
			return nil, nil, err
		}
		manifestRef.SHA256 = sum(b)
	}
	// An integrated receipt can include several packages' immutable Snapshots.
	// Artifact identity lookup is inventory-wide; reopen/finalization separately
	// enforce the selected complete lifecycle scope.
	s, err := readHistoricalSnapshotWithContext(root, locale, snapshotID, c)
	if err != nil {
		return nil, nil, err
	}
	var representationRefs []GlossaryArchiveReference
	if s.ContentPackage != nil {
		// Resolve exactly the Snapshot's registered package era. An unscoped
		// inventory cannot validate package metadata, and today's membership
		// must not replace a predecessor's complete ordered scope.
		inventory, err := HistoricalTranslationPackageCatalog(c, s.ContentPackage.ID, s.ContentPackage.AuthoritySHA256)
		if err != nil {
			return nil, nil, err
		}
		// This binding belongs to the immutable Snapshot's representation era.
		// The caller's current exact-source mapping/owner remains c above/below.
		inventory, representationRefs, err = snapshotRepresentationEvidenceCatalog(root, inventory, locale, s)
		if err != nil {
			return nil, nil, err
		}
		s, err = readQualityCheckSnapshot(root, locale, snapshotID, false, inventory)
		if err != nil {
			return nil, nil, err
		}
	}
	if snapshots != nil {
		representationRefs = append(representationRefs, manifestRef)
		if err := checkFrozenRepresentationReferences(root, representationRefs); err != nil {
			return nil, nil, err
		}
		var facts effectiveQualityCheckMaterialization
		if s.CurrentReattestation != nil && slices.ContainsFunc(s.Units, func(u QualityCheckSnapshotUnit) bool { return u.RepresentationReconciliation != nil }) {
			if err := checkFlatHistoricalIntegrity(root, c, &s.CurrentReattestation.Historical); err != nil {
				return nil, nil, err
			}
			e := newQualityCheckEvaluation(root, locale, c)
			if err := e.bindAcceptedMachineFacts(s); err != nil {
				return nil, nil, err
			}
			facts = e.acceptedMachineFacts[s.SnapshotID]
		}
		snapshots[snapshotID] = surfaceSnapshotEvidence{manifest: s, refs: representationRefs, machineFacts: facts}
	}
	return s, representationRefs, nil
}

func surfaceAuthorityReferences(a *SurfaceReviewAuthority) []GlossaryArchiveReference {
	return append([]GlossaryArchiveReference{a.Receipt, a.Evidence}, a.Context...)
}
func verifySurfaceAuthorityFiles(root string, c *Catalog, a *SurfaceReviewAuthority, current bool) error {
	for i, ref := range surfaceAuthorityReferences(a) {
		b, err := readSnapshotReferencedFile(root, ref.Path)
		if err != nil || sum(b) != ref.SHA256 {
			// Only context (after receipt and Markdown), only consumed historical
			// proof, and only an explicit adapter may prove the exact transition.
			if i >= 2 && !current {
				if a.ReadHistoricalTourCandidate != nil {
					frozen, err := a.ReadHistoricalTourCandidate(root, a.Locale, ref)
					if err == nil && sum(frozen) == ref.SHA256 {
						continue
					}
				}
				if _, err := readHistoricalContextReference(root, c, a.Locale, ref); err == nil {
					continue
				}
			}
			return fmt.Errorf("Surface authority reference stale: %s", ref.Path)
		}
	}
	return nil
}

type surfaceReopenResolution struct {
	authority    *SurfaceReviewAuthority
	unitFindings map[string]string
	catalog      *Catalog
	history      *HistoricalFinalizationIntegrity
	historyRefs  []GlossaryArchiveReference
}

// Select only the predecessor's complete package era. The caller's explicit
// package remains a constraint; its newer membership is not historical QC.
func surfaceReopenPredecessorCatalog(root string, c *Catalog, locale, snapshot string, authority *SurfaceReviewAuthority) (*Catalog, error) {
	inventory := *c
	inventory.TranslationScope = nil
	manifest, err := readQualityCheckSnapshot(root, locale, snapshot, false)
	if err != nil {
		return nil, err
	}
	var membership *Catalog
	var representationRefs []GlossaryArchiveReference
	if b := manifest.ContentPackage; b != nil {
		membership, err = HistoricalTranslationPackageCatalog(&inventory, b.ID, b.AuthoritySHA256)
		if err != nil {
			return nil, err
		}
		frozen, refs, err := snapshotRepresentationEvidenceCatalog(root, membership, locale, manifest)
		if err != nil {
			return nil, err
		}
		inventory, representationRefs = *frozen, refs
		inventory.TranslationScope = nil
	}
	scoped, _, err := SelectFinalizedTranslationPackage(root, &inventory, locale, snapshot)
	if err != nil {
		return nil, err
	}
	if membership == nil {
		membership = scoped
	}
	if len(c.TranslationScope) > 0 {
		pkg, _, _, current, err := translationAuthorizationScope(c)
		if err != nil {
			return nil, err
		}
		// Constrain the registered predecessor package's current representation
		// to the explicit owner. Its old IDs were separately proved by the native
		// applied successor above, never inferred from these source coordinates.
		selected, _, _, historical, err := translationAuthorizationScope(membership)
		if err != nil {
			return nil, err
		}
		if selected != pkg {
			// A membership composition can retain a sibling's historical package
			// name. The already validated Surface reader proves the complete
			// current closure/composition and its exact Snapshot artifacts; this
			// check constrains that proof to the caller's explicit current owner.
			bound := false
			if authority != nil {
				for _, ref := range authority.Context {
					if strings.HasPrefix(ref.Path, "data/site-workflow/"+locale+"/"+pkg+"/closure/") {
						bound = true
					}
				}
			}
			if !bound || len(historical) >= len(current) {
				return nil, fmt.Errorf("Surface predecessor package differs from explicit content package")
			}
		}
		members := map[string]*TranslationUnit{}
		for _, u := range current {
			members[u.ID] = u
		}
		for _, old := range historical {
			u := members[old.ID]
			if u == nil || u.Kind != old.Kind || u.SourcePath != old.SourcePath || u.SourceSHA256 != old.SourceSHA256 {
				return nil, fmt.Errorf("Surface predecessor Unit outside explicit current package membership: %s", old.ID)
			}
		}
	}
	if err := checkFrozenRepresentationReferences(root, representationRefs); err != nil {
		return nil, err
	}
	return scoped, nil
}

func resolveSurfaceReopenAuthority(root string, c *Catalog, o QualityCheckSurfaceReopenOptions, current bool) (*surfaceReopenResolution, error) {
	findings, err := surfaceReopenSelectedFindings(o)
	if err != nil {
		return nil, err
	}
	if c == nil || c.SurfaceAuthorityReader == nil {
		return nil, fmt.Errorf("Integrated Surface authority reader required")
	}
	a, err := c.SurfaceAuthorityReader(root, o.Locale, o.SurfaceReviewID, current, c)
	if err != nil {
		return nil, err
	}
	if a == nil || a.Locale != o.Locale || a.ReviewID != o.SurfaceReviewID || a.Stage != "failed" || a.ReceiptIdentity == "" || a.ScopeIdentity == "" {
		return nil, fmt.Errorf("Integrated Surface receipt identity/stage mismatch")
	}
	if a.Receipt.Path != "data/locale-language/"+o.Locale+"/surface/"+o.SurfaceReviewID+".json" {
		return nil, fmt.Errorf("Integrated Surface receipt path mismatch")
	}
	if err := verifySurfaceAuthorityFiles(root, c, a, current); err != nil {
		return nil, err
	}
	// The reader is scoped to this verification. Reopen authority compares
	// the sealed fields with the original on-disk receipt.
	a = a.sealed()
	scoped, err := surfaceReopenPredecessorCatalog(root, c, o.Locale, o.PreviousSnapshotID, a)
	if err != nil {
		return nil, err
	}
	var history *HistoricalFinalizationIntegrity
	if current {
		authorization, err := RequireCurrentTranslationAuthorization(root, scoped, o.Locale, o.PreviousSnapshotID)
		if err != nil {
			return nil, fmt.Errorf("Integrated Surface predecessor current authorization: %w", err)
		}
		history = &authorization.Historical
	} else {
		// The legacy member keeps its registered scope. Its historical machine
		// reader needs the complete owner to verify the prepared continuation.
		if p := c.snapshotConsumedFresh(); o.Locale == consumedFreshLocale && p != nil && p.predecessor != nil &&
			scoped.snapshotConsumedFresh() == p && scoped.sameUnitProvenanceCatalog == nil &&
			len(c.TranslationScope) == 51 && len(scoped.TranslationScope) == 49 {
			pkg, _, _, _, err := translationAuthorizationScope(scoped)
			if err != nil {
				return nil, err
			}
			if pkg == consumedFreshPackage {
				member := *scoped
				member.sameUnitProvenanceCatalog = c
				scoped = &member
			}
		}
		history, err = ReadHistoricalTranslationIntegrity(root, scoped, o.Locale, o.PreviousSnapshotID)
		if err != nil {
			return nil, err
		}
	}
	// Artifact rechecks need the finalized Snapshot's event-time resolver.
	// The authorization reader prepares that context on its own Catalog copy.
	artifactCatalog, historyRefs, err := PrepareFinalizationHistoryCatalog(root, scoped, history.Finalization)
	if err != nil {
		return nil, err
	}
	selected := map[string]bool{}
	for _, id := range o.UnitIDs {
		if selected[id] {
			return nil, fmt.Errorf("duplicate affected UnitID")
		}
		selected[id] = true
	}
	affected := map[string]bool{}
	unitFindings := map[string]string{}
	requested := map[string]bool{}
	matched := map[string]bool{}
	for _, finding := range findings {
		requested[finding] = true
	}
	for _, f := range a.Findings {
		if !requested[f.Finding] {
			continue
		}
		if f.Class != SurfaceTranslationUnitLanguage || len(f.Artifacts) == 0 {
			return nil, fmt.Errorf("non-TU Surface finding remains a package/Surface blocker")
		}
		matched[f.Finding] = true
		for _, artifact := range f.Artifacts {
			if artifact.Unit.SourcePath != f.ID || artifact.SnapshotID != o.PreviousSnapshotID || affected[artifact.Unit.UnitID] {
				return nil, fmt.Errorf("Surface finding exact source/Snapshot/affected scope mismatch")
			}
			u, err := c.ExactSourceTranslationUnit(artifact.Unit.SourcePath, artifact.Unit.UnitKind, artifact.Unit.SourceSHA256)
			// The historical Surface reader already verified any successor. Keep
			// the reviewed ID for the original Snapshot and exact affected scope.
			if err != nil || (current && u.ID != artifact.Unit.UnitID) {
				return nil, fmt.Errorf("Surface artifact differs from exact current source mapping: %v", err)
			}
			if err := ValidateHistoricalSurfaceCandidateArtifact(root, artifactCatalog, o.Locale, artifact); err != nil {
				return nil, err
			}
			affected[artifact.Unit.UnitID] = true
			unitFindings[artifact.Unit.UnitID] = f.Finding
		}
	}
	if len(matched) != len(requested) || len(affected) == 0 || !reflect.DeepEqual(selected, affected) {
		return nil, fmt.Errorf("Surface finding requires exact explicit affected TU scope and exact findings")
	}
	if current {
		if err := finalizationMatchesLatestPromotionCandidates(root, scoped, o.Locale, o.PreviousSnapshotID); err != nil {
			return nil, err
		}
	}
	if err := checkFrozenRepresentationReferences(root, historyRefs); err != nil {
		return nil, err
	}
	return &surfaceReopenResolution{authority: a, unitFindings: unitFindings, catalog: scoped, history: history, historyRefs: historyRefs}, nil
}
