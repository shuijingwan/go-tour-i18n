package i18n

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

// Invocation-local selectors, obtained only from an authenticated bridge's
// frozen approved-interval request. Never discover an authority by Unit/batch.
type historicalLegacyInvocation struct {
	ref     GlossaryArchiveReference
	options LegacyGenerationProvenanceOptions
	// The current registered package used by a derived same-unit request.
	// An explicit frozen bridge request still uses its caller's catalog.
	catalog *Catalog
}

type historicalInvocationProof struct {
	proof          *HistoricalFinalizationIntegrity
	legacy         []historicalLegacyInvocation
	currentEditors map[string]*selectedImportedInvocation
}

// Only the accepted set is enriched here. Do not add an unconditional archive
// gate to recursive historical A readers: their frozen machine/bridge proofs
// retain their own provenance sources and may predate archive persistence.
func bindHistoricalInvocationProvenance(root string, c *Catalog, p *HistoricalFinalizationIntegrity) (*historicalInvocationProof, error) {
	refs := map[string]GlossaryArchiveReference{}
	for _, ref := range p.References {
		refs[ref.Path] = ref
	}
	currentEditors := map[string]*selectedImportedInvocation{}
	checkedCurrentReferences := map[string]string{}
	bind := func(path, sha string) ([]byte, error) {
		b, err := readHistoricalContextReference(root, c, p.Finalization.Locale, GlossaryArchiveReference{path, sha})
		if err != nil {
			return nil, err
		}
		if old, ok := refs[path]; ok && old.SHA256 != sum(b) {
			return nil, fmt.Errorf("historical invocation reference conflict: %s", path)
		}
		refs[path] = GlossaryArchiveReference{path, sum(b)}
		return b, nil
	}
	var units []QualityCheckSnapshotUnit
	for _, accepted := range p.Finalization.Units {
		units = append(units, accepted.Snapshot)
	}
	legacy, err := historicalBridgeLegacyInvocations(root, p.Finalization.Locale, c, units, bind)
	if err != nil {
		return nil, err
	}
	for _, request := range legacy {
		v, err := VerifyLegacyGenerationProvenance(root, c, request.ref, request.options)
		if err != nil {
			return nil, err
		}
		if v.Authority.ConsumerContract != "historical-response/v1" || v.Authority.Capability != LegacyGenerationProvenanceCapability {
			return nil, fmt.Errorf("unsupported historical legacy provenance contract")
		}
		for _, ref := range v.Dependencies {
			if _, err := bind(ref.Path, ref.SHA256); err != nil {
				return nil, err
			}
		}
	}
	for index, s := range units {
		if s.RepresentationReconciliation != nil {
			continue // Existing exact machine-history reader owns this relation.
		}
		base := filepath.Join(root, "data/retranslation-runs", p.Finalization.Locale, s.SelectedBatchID)
		m, err := readRetranslationProcessManifest(base, p.Finalization.Locale, s.SelectedBatchID)
		if err != nil {
			return nil, err
		}
		for _, r := range m.Units {
			if r.UnitID != s.UnitID {
				continue
			}
			probe := GenerationBundleManifest{Attempt: s.Attempt}
			if s.Attempt > 1 {
				probe.TaskKind = "translation-unit-retry"
				probe.ExpectedOutputs = []GenerationBundleExpectedOutput{{BundlePath: "outputs/" + filepath.Base(r.InputPath)}}
			}
			if _, err := os.Lstat(generationImportReceiptPath(base, probe)); os.IsNotExist(err) {
				if m.ProtectionMode == currentRevisionProtection {
					return nil, fmt.Errorf("current editor selected import receipt missing: %s", r.UnitID)
				}
				continue // Legacy/manual input still uses the strict inverse below.
			} else if err != nil {
				return nil, err
			}
			b, err := readCompatibilityFile(root, s.ValidationPath)
			if err != nil {
				return nil, err
			}
			v, err := decodeRetranslationValidation(b, &TranslationUnit{ID: s.UnitID, Kind: s.UnitKind})
			if err != nil {
				return nil, err
			}
			raw, err := readCompatibilityFile(root, filepath.ToSlash(filepath.Join("data/retranslation-runs", m.Locale, m.BatchID, v.RawResponsePath)))
			if err != nil {
				return nil, err
			}
			ib, err := readCompatibilityFile(root, filepath.ToSlash(filepath.Join("data/retranslation-runs", m.Locale, m.BatchID, "generation-imports", filepath.Base(generationImportReceiptPath(base, probe)))))
			if err != nil {
				return nil, err
			}
			var imported GenerationResultBundleManifest
			if err := contentidentity.StrictJSON(ib, &imported); err != nil {
				return nil, err
			}
			if !validSHA256(imported.GenerationBundleSHA256) {
				return nil, fmt.Errorf("invalid historical invocation archive SHA")
			}
			native, err := nativeAcceptedOrdinaryInput(root, c, m, r, *v)
			if err != nil {
				return nil, err
			}
			var archiveMissing bool
			if !native {
				_, archiveErr := readCompatibilityFile(root, importedGenerationArchive(m.Locale, imported.GenerationBundleSHA256))
				if archiveErr != nil && !os.IsNotExist(archiveErr) {
					return nil, archiveErr
				}
				archiveMissing = os.IsNotExist(archiveErr)
			}
			if m.ProtectionMode == currentRevisionProtection && archiveMissing {
				return nil, fmt.Errorf("current editor selected archive missing: %s", r.UnitID)
			}
			if native || archiveMissing {
				if native || nativeAcceptedPage(c, s.UnitID) {
					// Ordinary accepted native history owns its exact source/input
					// inverse regardless of archive availability. Other legacy
					// native cases retain their pre-existing missing-ZIP contract.
					if err := verifyNativeAcceptedImport(m, r, *v, raw, imported); err != nil {
						return nil, err
					}
					u, err := c.Unit(s.UnitID)
					if err != nil {
						return nil, err
					}
					candidate, err := readCompatibilityFile(root, s.CandidatePath)
					if err != nil {
						return nil, err
					}
					if err := verifyAcceptedFrozenInput(root, m.Locale, u, s, candidate, p.ReviewerGlossaries[index], c); err != nil {
						return nil, err
					}
					path, err := repositoryRelativePath(root, generationImportReceiptPath(base, probe))
					if err != nil {
						return nil, err
					}
					if _, err := bind(path, sum(ib)); err != nil {
						return nil, err
					}
					continue
				}
				selected := false
				for _, request := range legacy {
					selected = selected || (request.options.BatchID == m.BatchID && request.options.UnitID == r.UnitID && request.options.Attempt == v.Attempt)
				}
				if !selected {
					request, err := sameUnitFinalizationLegacyInvocation(root, c, p, p.Finalization.Units[index], imported)
					if err != nil {
						return nil, err
					}
					legacy = append(legacy, request)
				}
			}
			invocation, err := historicalImportedInvocationReferences(root, c, m, r, *v, raw, legacy, currentEditors)
			if err != nil {
				return nil, err
			}
			for _, ref := range invocation {
				if m.ProtectionMode == currentRevisionProtection && checkedCurrentReferences[ref.Path] == ref.SHA256 {
					continue
				}
				if _, err := bind(ref.Path, ref.SHA256); err != nil {
					return nil, err
				}
				if m.ProtectionMode == currentRevisionProtection {
					checkedCurrentReferences[ref.Path] = ref.SHA256
				}
			}
		}
	}
	result := *p
	result.References = nil
	for _, ref := range refs {
		result.References = append(result.References, ref)
	}
	sort.Slice(result.References, func(i, j int) bool { return result.References[i].Path < result.References[j].Path })
	return &historicalInvocationProof{proof: &result, legacy: legacy, currentEditors: currentEditors}, nil
}

// Source-owned native Page authority, not a package/locale/ID spelling test.
// An unknown or adapted Unit cannot acquire this historical inverse route.
func nativeAcceptedPage(c *Catalog, id string) bool {
	if c == nil {
		return false
	}
	u, err := c.Unit(id)
	if err != nil || u.Kind != UnitKindPage || u.Adapter != nil {
		return false
	}
	p, err := c.Page(id)
	return err == nil && u.SourceSHA256 == p.SourceSHA256 && sum(u.Source) == p.SourceSHA256 && u.SourcePath == filepath.ToSlash(filepath.Join("_content/tour", p.Article))
}

// Match an actual native workflow Unit. The Example spelling alone is not
// authority: require the source inventory, exact path, bytes and translatable
// comment. This is only for ordinary accepted work, never a legacy selector.
func nativeAcceptedUnit(c *Catalog, id string) bool {
	if c == nil {
		return false
	}
	u, err := c.Unit(id)
	if err != nil || u.Adapter != nil {
		return false
	}
	if u.Kind == UnitKindPage {
		return nativeAcceptedPage(c, id)
	}
	name, ok := strings.CutPrefix(id, "example:")
	if u.Kind != UnitKindExample || !ok || !filepath.IsLocal(name) || filepath.Clean(name) != name || strings.Contains(name, "\\") || filepath.Ext(name) != ".go" || u.SourcePath != "_content/tour/"+name || sum(u.Source) != u.SourceSHA256 {
		return false
	}
	for _, ex := range c.Examples {
		if ex.ID == id && ex.SourcePath == u.SourcePath && ex.SourceSHA256 == u.SourceSHA256 && (!ex.EligibilityKnown || ex.EligibleTranslation) {
			ok, err := hasTranslatableGoExampleComment(ex.Source)
			return err == nil && ok && sum(ex.Source) == ex.SourceSHA256
		}
	}
	return false
}

// Select the existing native inverse by the historical accepted operation's
// evidence needs, not the archive's presence. Both accepted-set enrichment and
// current eligibility use this boundary. Other invocation/decoder domains keep
// their own provenance reader; inherited bridge dependencies remain required.
func nativeAcceptedOrdinaryInput(root string, c *Catalog, m *RetranslationBatchManifest, r RetranslationBatchUnit, v RetranslationValidation) (bool, error) {
	if !nativeAcceptedUnit(c, r.UnitID) || v.Attempt != 1 || m.ProtectionMode == currentRevisionProtection || m.TransportRecovery != nil || r.GenerationOrigin != nil || r.RepresentationBridge != nil || (r.RevisionFeedbackSource != "" && r.RevisionFeedbackSource != "quality_check") {
		return false, nil
	}
	if hasInheritedBridgePredecessor(r) {
		refs, err := frozenSuccessorBridgeReferences(root, m.Locale, c, r, m.BatchID, v.Attempt)
		if err != nil || len(refs) != 0 {
			return false, err
		}
	}
	return true, nil
}

// Supplement the sealed native A + exact original-input inverse with surviving
// import facts. No ZIP inventory or reconstructed invocation is claimed.
func verifyNativeAcceptedImport(m *RetranslationBatchManifest, r RetranslationBatchUnit, v RetranslationValidation, raw []byte, imported GenerationResultBundleManifest) error {
	task := "translation-unit-initial"
	for _, record := range m.Units {
		if record.ReexportReason == RetranslationReexportReasonGlossaryInputStale {
			task = "translation-unit-glossary-stale-recovery"
			break
		}
		if record.RevisionFeedbackSource != "" {
			task = "translation-unit-revision"
			break
		}
	}
	if m.TransportRecovery != nil || v.Attempt != 1 || imported.SchemaVersion != GenerationResultBundleSchemaVersion || imported.Kind != "go-tour-i18n/generation-result-bundle" || imported.Locale != m.Locale || imported.BatchID != m.BatchID || imported.Attempt != v.Attempt || imported.TaskKind != task || !validSHA256(imported.GenerationBundleSHA256) || !validSHA256(imported.InputIdentitySHA256) || imported.GenerationManifest.BundlePath != "generation-manifest.json" || imported.GenerationManifest.RepositoryPath != "" || !validSHA256(imported.GenerationManifest.SHA256) || imported.GenerationManifest.Size <= 0 || len(imported.Outputs) != m.UnitCount || v.RawResponsePath != "raw-responses/"+filepath.Base(r.InputPath) {
		return fmt.Errorf("native accepted import invocation identity mismatch")
	}
	if err := requireFormalGenerationIdentity(imported.Provider, imported.Model, imported.BatchID); err != nil {
		return err
	}
	expected := make(map[string]bool, len(m.Units))
	for _, unit := range m.Units {
		expected["outputs/"+filepath.Base(unit.InputPath)] = true
	}
	if len(expected) != m.UnitCount || len(m.Units) != m.UnitCount {
		return fmt.Errorf("native accepted import ambiguous output inventory")
	}
	matched := 0
	want := NewTransportBundleFile("outputs/"+filepath.Base(r.InputPath), "", raw)
	for _, out := range imported.Outputs {
		if validateGenerationInstallPath(out.BundlePath) != nil || !expected[out.BundlePath] || out.RepositoryPath != "" || !validSHA256(out.SHA256) || out.Size <= 0 {
			return fmt.Errorf("native accepted import invalid output inventory")
		}
		delete(expected, out.BundlePath)
		if out == want {
			matched++
		}
	}
	if matched != 1 {
		return fmt.Errorf("native accepted import raw hash/size mismatch")
	}
	return nil
}

// The sole implicit selector is a deterministic derivation from already
// verified A-only history. It checks one content-addressed path, never a
// namespace, and cannot create an authority or use the current Snapshot as A.
func sameUnitFinalizationLegacyInvocation(root string, c *Catalog, p *HistoricalFinalizationIntegrity, accepted QualityCheckFinalizationUnit, imported GenerationResultBundleManifest) (historicalLegacyInvocation, error) {
	var zero historicalLegacyInvocation
	id := accepted.SourceSnapshotID
	if accepted.Rating != "A" || id == "" || id == p.Finalization.SnapshotID {
		return zero, fmt.Errorf("same-unit legacy selector requires non-circular source_snapshot_id")
	}
	path := "data/quality-check-snapshots/" + p.Finalization.Locale + "/" + id + "/manifest.json"
	refs := map[string]string{}
	for _, ref := range p.References {
		refs[ref.Path] = ref.SHA256
	}
	if !validSHA256(refs[path]) {
		return zero, fmt.Errorf("historical A Snapshot is not frozen in finalization: %s", path)
	}
	b, err := readCompatibilityReference(root, GlossaryArchiveReference{path, refs[path]})
	if err != nil {
		return zero, err
	}
	var source QualityCheckSnapshotManifest
	if err := contentidentity.StrictJSON(b, &source); err != nil {
		return zero, err
	}
	if source.SnapshotID != id || source.Locale != p.Finalization.Locale {
		return zero, fmt.Errorf("historical A selector Snapshot identity mismatch")
	}
	q, _, err := sameUnitHistoricalAJudgment(root, p.Finalization.Locale, &source, accepted.UnitID)
	if err != nil {
		return zero, err
	}
	if !qualityCheckSnapshotIdentityMatches(q, accepted.Snapshot) {
		return zero, fmt.Errorf("historical A selector differs from accepted candidate/invocation")
	}
	qc := "data/quality-check-snapshots/" + p.Finalization.Locale + "/" + id + "/quality-check-results.json"
	if !validSHA256(refs[qc]) {
		return zero, fmt.Errorf("historical A judgment is not frozen in finalization")
	}
	if _, err := readCompatibilityReference(root, GlossaryArchiveReference{qc, refs[qc]}); err != nil {
		return zero, err
	}
	pkg, _, _, _, err := translationAuthorizationScope(c)
	if err != nil {
		return zero, err
	}
	ip := "data/retranslation-runs/" + p.Finalization.Locale + "/" + q.SelectedBatchID + "/generation-imports/initial-manifest.json"
	ib, err := readCompatibilityFile(root, ip)
	if err != nil {
		return zero, err
	}
	want := LegacyGenerationProvenanceOptions{Locale: p.Finalization.Locale, ContentPackage: pkg, BatchID: q.SelectedBatchID, UnitID: q.UnitID, CurrentUnitID: q.UnitID, Attempt: q.Attempt, TaskKind: imported.TaskKind, ImportReceipt: GlossaryArchiveReference{ip, sum(ib)}, OriginalBundleSHA256: imported.GenerationBundleSHA256, PreviousSnapshotID: id, SnapshotSHA256: refs[path]}
	owner := c
	var provenanceCatalog *Catalog
	if current := c.sameUnitProvenanceCatalog; current != nil {
		currentPackage, _, _, _, err := translationAuthorizationScope(current)
		if err != nil {
			return zero, err
		}
		if currentPackage == pkg {
			if !current.inTranslationScope(q.UnitID) {
				return zero, fmt.Errorf("same-unit legacy authority outside the current package scope")
			}
			owner, provenanceCatalog = current, current
		}
	}
	planned, err := buildLegacyGenerationProvenance(root, owner, want)
	if err != nil {
		return zero, err
	}
	ref := GlossaryArchiveReference{legacyProvenancePath(want.Locale, planned.Identity), sum(append(mustJSON(planned), '\n'))}
	data, err := readCompatibilityFile(root, ref.Path)
	if os.IsNotExist(err) {
		return zero, fmt.Errorf("missing deterministic same-unit legacy authority: path=%s identity=%s options=%s", ref.Path, planned.Identity, mustJSON(want))
	} else if err != nil {
		return zero, err
	}
	if sum(data) != ref.SHA256 {
		return zero, fmt.Errorf("deterministic same-unit legacy authority SHA mismatch: %s", ref.Path)
	}
	return historicalLegacyInvocation{ref: ref, options: want, catalog: provenanceCatalog}, nil
}

func historicalBridgeLegacyInvocations(root, locale string, c *Catalog, units []QualityCheckSnapshotUnit, bind func(string, string) ([]byte, error)) ([]historicalLegacyInvocation, error) {
	var requests []historicalLegacyInvocation
	seen := map[struct {
		ref  GlossaryArchiveReference
		unit string
	}]bool{}
	for _, unit := range units {
		if unit.RepresentationReconciliation != nil {
			continue
		}
		m, err := readRetranslationProcessManifest(filepath.Join(root, "data/retranslation-runs", locale, unit.SelectedBatchID), locale, unit.SelectedBatchID)
		if err != nil {
			return nil, err
		}
		if m.ProtectionMode == currentRevisionProtection {
			continue
		}
		for _, record := range m.Units {
			if record.UnitID != unit.UnitID {
				continue
			}
			var refs []GlossaryArchiveReference
			if record.RepresentationBridge != nil {
				refs = []GlossaryArchiveReference{*record.RepresentationBridge}
			} else if hasInheritedBridgePredecessor(record) {
				refs, err = frozenSuccessorBridgeReferences(root, locale, c, record, unit.SelectedBatchID, unit.Attempt)
				if err != nil {
					return nil, err
				}
			}
			for _, ref := range refs {
				key := struct {
					ref  GlossaryArchiveReference
					unit string
				}{ref, unit.UnitID}
				if seen[key] || !strings.HasPrefix(ref.Path, "data/quality-check-reopens/"+locale+"/") {
					continue
				}
				data, err := bind(ref.Path, ref.SHA256)
				if err != nil {
					return nil, err
				}
				var reopen QualityCheckSurfaceReopen
				if err := contentidentity.StrictJSON(data, &reopen); err != nil {
					return nil, err
				}
				if reopen.SameUnitBridge == nil {
					continue
				}
				bridge, err := readFrozenSameUnitBridge(root, locale, ref)
				if err != nil {
					return nil, err
				}
				seen[key] = true
				for _, binding := range bridge.SameUnitBridge.Bindings {
					if binding.UnitID != unit.UnitID || binding.TransportMember != approvedIntervalProofMember(binding.UnitID) {
						continue
					}
					frozen := map[string]string{}
					for _, dep := range bridge.SameUnitBridge.FrozenDependencies {
						frozen[dep.Path] = dep.SHA256
					}
					read := func(r GlossaryArchiveReference) ([]byte, error) {
						if !validSHA256(r.SHA256) || frozen[r.Path] != r.SHA256 {
							return nil, fmt.Errorf("legacy request is not frozen in bridge: %s", r.Path)
						}
						return bind(r.Path, r.SHA256)
					}
					archive, err := read(binding.Archive)
					if err != nil {
						return nil, err
					}
					_, files, err := readGenerationBundle(archive)
					if err != nil {
						return nil, err
					}
					var p ApprovedIntervalTransport
					if err := contentidentity.StrictJSON(files[binding.TransportMember], &p); err != nil {
						return nil, err
					}
					if sum(files[binding.TransportMember]) != binding.TransportSHA256 || p.Schema != ApprovedIntervalTransportSchema || p.Identity != approvedIntervalIdentity(p) || p.Record.UnitID != unit.UnitID || p.Record.InputSHA256 != binding.FormalInputSHA256 || p.Record.SourcePath != record.SourcePath || p.Record.SourceSHA256 != record.SourceSHA256 {
						return nil, fmt.Errorf("frozen legacy request transport mismatch")
					}
					if p.LegacyReference == nil {
						continue
					}
					if _, err := read(*p.LegacyReference); err != nil {
						return nil, err
					}
					want, err := historicalApprovedLegacyOptions(locale, p, frozen, read)
					if err != nil {
						return nil, err
					}
					requests = append(requests, historicalLegacyInvocation{ref: *p.LegacyReference, options: want})
				}
			}
		}
	}
	return requests, nil
}

// Re-derive the request from the frozen language Snapshot, reconciliation and
// surviving import, rather than taking selector fields from the legacy receipt.
func historicalApprovedLegacyOptions(locale string, p ApprovedIntervalTransport, frozen map[string]string, read func(GlossaryArchiveReference) ([]byte, error)) (LegacyGenerationProvenanceOptions, error) {
	var zero LegacyGenerationProvenanceOptions
	b, err := read(p.Reopen)
	if err != nil {
		return zero, err
	}
	var reopen QualityCheckSurfaceReopen
	if err := contentidentity.StrictJSON(b, &reopen); err != nil {
		return zero, err
	}
	if reopen.Locale != locale || reopen.CurrentValidation == nil || reopen.PreviousSnapshotID != p.Record.PreviousSnapshotID || p.Snapshot.RepresentationReconciliation == nil {
		return zero, fmt.Errorf("legacy request frozen language scope mismatch")
	}
	b, err = read(reopen.CurrentValidation.Snapshot)
	if err != nil {
		return zero, err
	}
	var snapshot QualityCheckSnapshotManifest
	if err := contentidentity.StrictJSON(b, &snapshot); err != nil {
		return zero, err
	}
	matched := false
	for _, q := range snapshot.Units {
		matched = matched || qualityCheckSnapshotIdentityMatches(q, p.Snapshot)
	}
	if !matched || snapshot.SnapshotID != p.Record.PreviousSnapshotID || snapshot.Locale != locale {
		return zero, fmt.Errorf("legacy request Snapshot selection mismatch")
	}
	b, err = read(*p.Snapshot.RepresentationReconciliation)
	if err != nil {
		return zero, err
	}
	var reconciliation RepresentationReconciliation
	if err := contentidentity.StrictJSON(b, &reconciliation); err != nil {
		return zero, err
	}
	var oldID string
	matches := 0
	for _, u := range reconciliation.Units {
		if u.Replacement.CurrentUnitID == p.Record.UnitID && u.Predecessor.SelectedBatchID == p.Snapshot.SelectedBatchID && u.Predecessor.Attempt == p.Snapshot.Attempt && u.Predecessor.SourceSHA256 == p.Snapshot.SourceSHA256 {
			oldID = u.Predecessor.UnitID
			matches++
		}
	}
	if matches != 1 || p.Snapshot.UnitID != p.Record.UnitID {
		return zero, fmt.Errorf("legacy request reconciliation selection mismatch")
	}
	path := "data/retranslation-runs/" + locale + "/" + p.Snapshot.SelectedBatchID + "/generation-imports/initial-manifest.json"
	// The SHA is independently frozen by the bridge, not the legacy authority.
	// Its canonical path follows the selected invocation's attempt-1 contract.
	importRef := GlossaryArchiveReference{Path: path, SHA256: frozen[path]}
	b, err = read(importRef)
	if err != nil {
		return zero, err
	}
	var imported GenerationResultBundleManifest
	if err := contentidentity.StrictJSON(b, &imported); err != nil {
		return zero, err
	}
	want := LegacyGenerationProvenanceOptions{Locale: locale, ContentPackage: reopen.CurrentValidation.Package, BatchID: p.Snapshot.SelectedBatchID, UnitID: oldID, CurrentUnitID: p.Record.UnitID, Attempt: p.Snapshot.Attempt, TaskKind: imported.TaskKind, ImportReceipt: importRef, OriginalBundleSHA256: imported.GenerationBundleSHA256, PreviousSnapshotID: snapshot.SnapshotID, SnapshotSHA256: reopen.CurrentValidation.Snapshot.SHA256}
	if want != p.RequestedOptions || validateLegacyProvenanceOptions(want) != nil {
		return zero, fmt.Errorf("legacy request differs from frozen invocation/Snapshot")
	}
	return want, nil
}

func historicalImportedInvocationReferences(root string, c *Catalog, m *RetranslationBatchManifest, r RetranslationBatchUnit, v RetranslationValidation, raw []byte, legacy []historicalLegacyInvocation, currentEditors ...map[string]*selectedImportedInvocation) ([]GlossaryArchiveReference, error) {
	var verified *VerifiedLegacyGenerationProvenance
	var selected *historicalLegacyInvocation
	for i := range legacy {
		request := &legacy[i]
		o := request.options
		if o.Locale != m.Locale || o.BatchID != m.BatchID || o.UnitID != r.UnitID || o.Attempt != v.Attempt {
			continue
		}
		if selected != nil && *selected != *request {
			return nil, fmt.Errorf("conflicting frozen legacy invocation requests")
		}
		selected = request
	}
	var refs []GlossaryArchiveReference
	if selected != nil {
		var err error
		owner := c
		if selected.catalog != nil {
			owner = selected.catalog
		}
		verified, err = VerifyLegacyGenerationProvenance(root, owner, selected.ref, selected.options)
		if err != nil {
			return nil, err
		}
		if verified.Authority.ConsumerContract != "historical-response/v1" || verified.Authority.Capability != LegacyGenerationProvenanceCapability || verified.Authority.Raw.Path != "data/retranslation-runs/"+m.Locale+"/"+m.BatchID+"/"+v.RawResponsePath || verified.Authority.Raw.SHA256 != sum(raw) {
			return nil, fmt.Errorf("legacy historical response binding mismatch")
		}
		refs = append(refs, selected.ref)
		for _, dep := range verified.Dependencies {
			refs = append(refs, GlossaryArchiveReference{dep.Path, dep.SHA256})
		}
		if verified.ProvenanceSource == "legacy-recorded" {
			return refs, nil
		}
	}
	// A present but corrupt archive never falls back. The verifier above also
	// compares covered facts when the stronger normal archive has reappeared.
	if m.ProtectionMode != currentRevisionProtection {
		currentEditors = nil
	}
	_, receipt, archive, err := whitespaceInvocation(root, m, r, v.Attempt, v.RawResponsePath, raw, currentEditors...)
	if err != nil {
		return nil, err
	}
	return append(refs, receipt, archive), nil
}

// Older native Page inputs also protected capitalized keep terms at line
// starts when the glossary contained both spellings. Reinsert exactly those
// spans, once and as a set. Structural tokens, restoration and numbering stay
// with the shared protector. Never derive a mapping from the response or the
// stored input: the caller must still prove the full input and raw inverse.
func historicalPageInitialKeep(u *TranslationUnit, g *Glossary, p protectedTranslation) protectedTranslation {
	omitted := func(text string, codes []presentInlineCode) []protectedSpan {
		return translationKeepProtectionSpans(text, g, presentEmphasisDelimiterSpans(text), func(start, end int) bool {
			return !withinInlineCode(start, end, codes) && !pageKeepProtectionAllowed(text, g, start, end, nil)
		})
	}
	src := string(u.Source)
	original := omitted(src, append(presentInlineCodes(src), linkLabelInlineCodes(src)...))
	spans := omitted(p.Text, nil)
	if len(original) == 0 || len(spans) != len(original) {
		return p
	}
	for i, span := range spans {
		if src[original[i].start:original[i].end] != p.Text[span.start:span.end] {
			return p
		}
	}
	tokens := translationTokenRE.FindAllStringIndex(p.Text, -1)
	if len(tokens) != len(p.Tokens) {
		return p
	}
	content := map[string]string{}
	for _, pair := range p.InlinePairs {
		content[pair.Open] = pair.Content
	}
	for i, pos := range tokens {
		if p.Text[pos[0]:pos[1]] != p.Tokens[i] {
			return p
		}
		spans = append(spans, protectedSpan{start: pos[0], end: pos[1], restore: p.Values[i],
			kind: p.Kinds[i], inlineBoundaries: p.InlineBoundaries[i], inlineContent: content[p.Tokens[i]]})
	}
	return protectedTranslationFromSpans(p.Text, u.SourceSHA256, spans)
}
