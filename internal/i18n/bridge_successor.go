package i18n

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

// Representation lineage is derived from immutable selected Snapshot attempts.
// It is not revision authorization: the caller must independently validate the
// current revision's QC/Surface authority. No manifest or receipt is manufactured.
type bridgeResponseLineage struct {
	Bridge       GlossaryArchiveReference   `json:"bridge"`
	Dependencies []GlossaryArchiveReference `json:"dependencies"`
	// Current catalog-selection checks do not rewrite archived lineage JSON.
	scopeChecks []func() error
}

// Resolve sanctioned glossary and adopted-source archives in the historical read domain.
// The original lineage refs stay byte-identical; flattened historical proofs
// bind the immutable path instead of turning a mutable path into a SHA oracle.
func readHistoricalBridgeReference(root, locale string, ref GlossaryArchiveReference) (GlossaryArchiveReference, []byte, error) {
	var b []byte
	var err error
	switch {
	case ref.Path == glossaryReviewGlossaryPath(locale), strings.HasPrefix(ref.Path, "data/glossary-history/"):
		path, pathErr := glossaryArchivePath(locale, ref.SHA256)
		if pathErr != nil {
			return ref, nil, pathErr
		}
		if ref.Path != glossaryReviewGlossaryPath(locale) && ref.Path != path {
			return ref, nil, fmt.Errorf("historical glossary archive scope/path mismatch: %s", ref.Path)
		}
		b, err = readArchivedGlossary(root, locale, ref.SHA256)
		ref.Path = path
	case strings.HasPrefix(ref.Path, "locales/") && strings.HasSuffix(ref.Path, "/glossary.yaml"):
		return ref, nil, fmt.Errorf("historical glossary locale mismatch: %s", ref.Path)
	default:
		b, err = readSnapshotReferencedFile(root, ref.Path)
		if err != nil || sum(b) != ref.SHA256 {
			// A sealed historical source reference may have a legal successor.
			// The existing source reader constrains the path and the adopted
			// manifest, and verifies the exact content-addressed history bytes.
			if frozen, historyErr := sourcestorage.ReadHistoricalSource(root, contentidentity.Reference(ref)); historyErr == nil {
				return GlossaryArchiveReference(sourcestorage.HistoryReference(frozen)), frozen, nil
			}
		}
	}
	if err != nil {
		return ref, nil, err
	}
	if sum(b) != ref.SHA256 {
		return ref, nil, fmt.Errorf("historical reference hash mismatch: %s", ref.Path)
	}
	return ref, b, nil
}

func (p *bridgeResponseLineage) check(root, locale string) error {
	for _, ref := range p.Dependencies {
		if _, _, err := readHistoricalBridgeReference(root, locale, ref); err != nil {
			return fmt.Errorf("historical representation dependency drift: %s: %w", ref.Path, err)
		}
	}
	for _, check := range p.scopeChecks {
		if err := check(); err != nil {
			return err
		}
	}
	return nil
}

// The same invocation-owned reconstruction abstraction has separate current
// authorization and historical-decoder domains. A frozen result can never be
// reused as a current bridge authorization PASS. Every lookup rechecks disk.
func historicalBridgeDecoder(root string, c *Catalog, g *Glossary, locale string, record RetranslationBatchUnit) (protectedTranslation, *bridgeResponseLineage, error) {
	ref := *record.RepresentationBridge
	r, err := readFrozenSameUnitBridge(root, locale, ref)
	if err != nil {
		return protectedTranslation{}, nil, err
	}
	var historicalRefs []GlossaryArchiveReference
	if p := c.snapshotConsumedFresh(); p != nil && p.predecessor != nil && p.verifiedRoot == root && p.proof != nil && p.proof.Locale == locale {
		// The archived bridge still checks its entire Surface scope. Read
		// it starting from the authorized pre-replacement package. The bridge
		// readers still select each exact older invocation in that package.
		current := c
		if p.bridgeCurrent != nil {
			current = p.bridgeCurrent
		} else if c.sameUnitProvenanceCatalog != nil {
			current = c.sameUnitProvenanceCatalog
		}
		if current.snapshotConsumedFresh() != p {
			return protectedTranslation{}, nil, fmt.Errorf("historical bridge continuation owner mismatch")
		}
		_, scope, err := snapshotPackageCatalog(current, p.proof.Package.ID)
		if err != nil {
			return protectedTranslation{}, nil, err
		}
		if _, err := consumedFreshReplacementIndex(scope, p.proof); err != nil {
			return protectedTranslation{}, nil, err
		}
		c, historicalRefs = consumedFreshBridgeCatalog(p.predecessor, current, p, nil), p.predecessorRefs
		if err := checkFrozenRepresentationReferences(root, historicalRefs); err != nil {
			return protectedTranslation{}, nil, err
		}
	}
	bound := false
	for _, q := range r.Units {
		if q.UnitID == record.UnitID && record.RevisionFeedbackSource == "quality_check" && record.PreviousSnapshotID == r.PreviousSnapshotID && record.PreviousRating == q.PreviousRating && record.PreviousFinding == q.Finding {
			if bound {
				return protectedTranslation{}, nil, fmt.Errorf("duplicate historical bridge Unit")
			}
			bound = true
		}
	}
	for _, b := range r.SameUnitBridge.Bindings {
		if b.UnitID == record.UnitID && b.FormalInputSHA256 != record.InputSHA256 {
			return protectedTranslation{}, nil, fmt.Errorf("historical bridge formal input drift")
		}
	}
	if !bound {
		return protectedTranslation{}, nil, fmt.Errorf("historical bridge record mismatch")
	}
	build := func() (*SameUnitBridgeResolution, error) {
		result := &SameUnitBridgeResolution{Receipt: r, Adapters: map[string]TranslationUnitAdapter{}}
		for _, q := range r.Units {
			// Verify every original manifest/record identity, but reconstruct
			// a decoder only for the requested historical response. An unrelated
			// superseded sibling is not a dependency on today's parser.
			var historical *RetranslationBatchUnit
			for _, binding := range r.SameUnitBridge.Bindings {
				if binding.UnitID != q.UnitID {
					continue
				}
				_, data, err := readHistoricalBridgeReference(root, locale, binding.OriginalManifest)
				if err != nil {
					return nil, err
				}
				manifest, err := decodeRetranslationManifest(data)
				if err != nil {
					return nil, err
				}
				if manifest.Locale != locale || manifest.BatchID != q.Snapshot.SelectedBatchID {
					return nil, fmt.Errorf("historical bridge predecessor manifest identity mismatch: %s", q.UnitID)
				}
				for _, predecessor := range manifest.Units {
					if predecessor.UnitID == q.UnitID {
						if historical != nil {
							return nil, fmt.Errorf("ambiguous historical bridge predecessor: %s", q.UnitID)
						}
						copy := predecessor
						historical = &copy
					}
				}
			}
			if historical == nil {
				return nil, fmt.Errorf("historical bridge predecessor missing: %s", q.UnitID)
			}
			if q.UnitID != record.UnitID {
				continue
			}
			historical.RepresentationBridge = &ref
			historical.PreviousSnapshotID = r.PreviousSnapshotID
			historical.PreviousRating, historical.PreviousFinding = q.PreviousRating, q.Finding
			historical.RevisionFeedbackSource = "quality_check"
			p, err := frozenBridgeOutput(root, c, g, locale, *historical)
			if err != nil {
				return nil, err
			}
			result.Adapters[q.UnitID] = p.Adapter
		}
		return result, nil
	}
	var result *SameUnitBridgeResolution
	if c != nil && c.BridgeResolver != nil {
		result, err = c.BridgeResolver(root, c, "historical:"+record.UnitID, ref, build)
	} else {
		result, err = build()
	}
	if err != nil {
		return protectedTranslation{}, nil, err
	}
	if result == nil || !reflect.DeepEqual(r, result.Receipt) || len(result.Adapters) != 1 || result.Adapters[record.UnitID] == nil {
		return protectedTranslation{}, nil, fmt.Errorf("historical bridge reconstruction differs")
	}
	a := result.Adapters[record.UnitID]
	text, tokens, err := a.ProtectedInput(g)
	if err != nil {
		return protectedTranslation{}, nil, err
	}
	p := &bridgeResponseLineage{Bridge: ref, Dependencies: append([]GlossaryArchiveReference{ref}, r.SameUnitBridge.FrozenDependencies...)}
	if err := p.check(root, locale); err != nil {
		return protectedTranslation{}, nil, err
	}
	if err := checkFrozenRepresentationReferences(root, historicalRefs); err != nil {
		return protectedTranslation{}, nil, err
	}
	return protectedTranslation{Text: text, Tokens: tokens, Adapter: a}, p, nil
}

// Keep the owner and its proof paired without changing either shared catalog.
func consumedFreshBridgeCatalog(frozen, current *Catalog, p *consumedFreshPrepared, snapshot *QualityCheckSnapshotManifest) *Catalog {
	historical, owner, prepared := *frozen, *current, *p
	owner.CandidateSnapshotConsumedFresh = &prepared
	prepared.bridgeCurrent, prepared.bridgeSnapshot = &owner, snapshot
	historical.CandidateSnapshotConsumedFresh = &prepared
	return &historical
}

func inheritedBridgeOutput(root string, c *Catalog, g *Glossary, locale string, record RetranslationBatchUnit, batches ...string) (protectedTranslation, *bridgeResponseLineage, error) {
	// Native source owners have no alternate Page codec. An ordinary native
	// QC response uses its exact shared protector, never registered Page
	// representation history.
	if record.RepresentationBridge == nil && record.RevisionFeedbackSource == "quality_check" {
		if u, err := c.Unit(record.UnitID); err == nil && u.Adapter == nil && u.Kind == record.UnitKind && u.SourcePath == record.SourcePath && u.SourceSHA256 == record.SourceSHA256 {
			return protectedTranslation{}, nil, nil
		}
	}
	var batch string
	if len(batches) != 0 {
		batch = batches[0]
	}
	return walkBridgeResponseLineage(root, c, g, locale, batch, record, map[string]bool{})
}

// QC and Surface feedback authorize different revisions, but the same-ID
// predecessor's response representation comes from its immutable lineage.
// This predicate grants no bridge or revision authority on its own.
func hasInheritedBridgePredecessor(record RetranslationBatchUnit) bool {
	return record.PreviousSnapshotID != "" && (record.RevisionFeedbackSource == "quality_check" || record.RevisionFeedbackSource == "surface_review")
}

func walkBridgeResponseLineage(root string, c *Catalog, g *Glossary, locale, batchID string, record RetranslationBatchUnit, seen map[string]bool) (protectedTranslation, *bridgeResponseLineage, error) {
	if record.RepresentationBridge != nil {
		return historicalBridgeDecoder(root, c, g, locale, record)
	}
	// Restricted current-validation transports and replacement Units do not
	// become ordinary editors through this path. Only same-ID QC/Surface chains.
	if !hasInheritedBridgePredecessor(record) {
		return protectedTranslation{}, nil, nil
	}
	key := record.PreviousSnapshotID + ":" + record.UnitID
	if seen[key] {
		return protectedTranslation{}, nil, fmt.Errorf("cyclic historical representation lineage")
	}
	seen[key] = true
	s, err := c.readHistoricalQualityCheckSnapshot(root, locale, record.PreviousSnapshotID)
	if err != nil {
		return protectedTranslation{}, nil, err
	}
	var selected *QualityCheckSnapshotUnit
	for i := range s.Units {
		if s.Units[i].UnitID == record.UnitID {
			selected = &s.Units[i]
		}
	}
	if selected == nil || selected.RepresentationReconciliation != nil {
		return protectedTranslation{}, nil, nil
	}
	// Discover a bridge along immutable same-ID manifests before consulting
	// current source adapters. Unrelated pre-replacement history must continue
	// through its existing representation-machine reader, never this decoder.
	ancestorBatch, err := readRetranslationProcessManifest(filepath.Join(root, "data/retranslation-runs", locale, selected.SelectedBatchID), locale, selected.SelectedBatchID)
	if err != nil {
		return protectedTranslation{}, nil, err
	}
	var ancestor *RetranslationBatchUnit
	for i := range ancestorBatch.Units {
		if ancestorBatch.Units[i].UnitID == record.UnitID {
			ancestor = &ancestorBatch.Units[i]
		}
	}
	if ancestor == nil {
		return protectedTranslation{}, nil, fmt.Errorf("historical selected manifest Unit missing")
	}
	// Retries keep their initial semantic task. A verified source-only
	// invocation ends decoder inheritance, even if its Surface finding
	// refers to a candidate that used a different historical codec.
	freshArchive, freshRefs, err := importedFreshSurfaceBundle(root, ancestorBatch)
	if err != nil {
		return protectedTranslation{}, nil, err
	}
	fresh := freshArchive != nil
	var p protectedTranslation
	var lineage *bridgeResponseLineage
	if fresh {
		// Reuse the selected-attempt integrity checks below without exposing
		// these dependencies as a response decoder or emitting a mapping.
		lineage = &bridgeResponseLineage{}
	} else {
		p, lineage, err = surfaceTransportOutput(root, c, locale, *ancestor)
		if err == nil && lineage == nil {
			p, lineage, err = walkBridgeResponseLineage(root, c, g, locale, ancestorBatch.BatchID, *ancestor, seen)
		}
		if err != nil || lineage == nil {
			return p, lineage, err
		}
	}
	// Resolve the exact selected same-ID attempt in its predecessor Catalog.
	// Non-same-ID replacements retain their separate frozen invocation codec.
	historical, scopeCheck, err := acceptedBridgeResponseCatalog(root, c, locale, batchID, record, s)
	if err != nil {
		return protectedTranslation{}, nil, err
	}
	e, err := readSnapshotUnitRepositoryEvidence(root, historical, locale, *selected)
	if err != nil {
		return protectedTranslation{}, nil, err
	}
	if !reflect.DeepEqual(*ancestor, e.record) || record.UnitKind != e.record.UnitKind || record.SourcePath != e.record.SourcePath || record.SourceSHA256 != e.record.SourceSHA256 || record.InputSHA256 != e.record.InputSHA256 {
		return protectedTranslation{}, nil, fmt.Errorf("historical bridge successor source/input identity mismatch")
	}
	refs := map[string]string{}
	for _, r := range lineage.Dependencies {
		refs[r.Path] = r.SHA256
	}
	bind := func(path, sha string) ([]byte, error) {
		var b []byte
		var err error
		if sha != "" {
			_, b, err = readHistoricalBridgeReference(root, locale, GlossaryArchiveReference{Path: path, SHA256: sha})
		} else {
			b, err = readSnapshotReferencedFile(root, path)
		}
		if err != nil || (sha != "" && sum(b) != sha) {
			return nil, fmt.Errorf("historical predecessor reference drift: %s", path)
		}
		if old, ok := refs[path]; ok && old != sum(b) {
			return nil, fmt.Errorf("historical predecessor changed: %s", path)
		}
		refs[path] = sum(b)
		return b, nil
	}
	for _, ref := range freshRefs {
		if _, err := bind(ref.Path, ref.SHA256); err != nil {
			return protectedTranslation{}, nil, err
		}
	}
	base := "data/retranslation-runs/" + locale + "/" + selected.SelectedBatchID
	for path, sha := range map[string]string{
		"data/quality-check-snapshots/" + locale + "/" + record.PreviousSnapshotID + "/manifest.json": "",
		base + "/manifest.json": "", base + "/result.json": "", base + "/" + e.record.InputPath: e.record.InputSHA256,
		selected.CandidatePath: selected.CandidateSHA256, selected.ValidationPath: selected.ValidationSHA256,
	} {
		if _, err := bind(path, sha); err != nil {
			return protectedTranslation{}, nil, err
		}
	}
	if err := ensureNoGenerationImportPending(e.batchDir); err != nil {
		return protectedTranslation{}, nil, err
	}
	raw, err := bind(base+"/"+e.validation.RawResponsePath, "")
	if err != nil {
		return protectedTranslation{}, nil, err
	}
	// Verify the actual imported invocation/archive, not today's reconstruction
	// of its old command policy. Its inventory binds the bridge ref and template.
	gm := GenerationBundleManifest{TaskKind: "translation-unit-revision", Attempt: 1}
	if fresh {
		gm.TaskKind = surfaceFreshGenerationTask
	}
	if selected.Attempt > 1 {
		gm.TaskKind = "translation-unit-retry"
		gm.Attempt = selected.Attempt
		gm.ExpectedOutputs = []GenerationBundleExpectedOutput{{BundlePath: filepath.Base(e.record.InputPath)}}
	}
	receiptPath, err := repositoryRelativePath(root, generationImportReceiptPath(e.batchDir, gm))
	if err != nil {
		return protectedTranslation{}, nil, err
	}
	b, err := bind(receiptPath, "")
	if err != nil {
		return protectedTranslation{}, nil, err
	}
	var receipt GenerationResultBundleManifest
	if err := decodeStrictCourseSourceDescriptionReviewJSON(b, &receipt); err != nil {
		return protectedTranslation{}, nil, err
	}
	if !validSHA256(receipt.GenerationBundleSHA256) {
		return protectedTranslation{}, nil, fmt.Errorf("invalid historical archive identity")
	}
	archive, err := bind(importedGenerationArchive(locale, receipt.GenerationBundleSHA256), receipt.GenerationBundleSHA256)
	if err != nil {
		return protectedTranslation{}, nil, err
	}
	original, files, err := readGenerationBundle(archive)
	if err != nil {
		return protectedTranslation{}, nil, err
	}
	if err := checkImportedGenerationIdentity(receipt, original, archive, files); err != nil {
		return protectedTranslation{}, nil, err
	}
	if original.Locale != locale || original.BatchID != selected.SelectedBatchID || original.Attempt != selected.Attempt || original.TaskKind != gm.TaskKind {
		return protectedTranslation{}, nil, fmt.Errorf("historical bridge invocation/attempt mismatch")
	}
	batch, err := readRetranslationProcessManifest(e.batchDir, locale, selected.SelectedBatchID)
	if err != nil {
		return protectedTranslation{}, nil, err
	}
	// Inventory equality covers manifest, source, protected input, candidate and
	// mapping bytes. Mutable command policy and prior retry status stay historical.
	if err := checkHistoricalBridgeImportedInputs(root, batch, original, files, bind); err != nil {
		return protectedTranslation{}, nil, err
	}
	if !fresh && e.record.RepresentationBridge == nil && !(e.record.RevisionFeedbackSource == "surface_review" && hasSurfaceTransport(root, locale, e.record.RevisionAuthorizationID)) && !bytes.Equal(files["formal/representation-lineage/"+record.UnitID+".json"], mustJSON(lineage)) {
		return protectedTranslation{}, nil, fmt.Errorf("historical representation lineage mapping drift")
	}
	if qc033InlineWhitespaceBatch(locale, batch.BatchID) {
		if err := checkQC033InlineArchivedOutput(p, lineage, e.record, files); err != nil {
			return protectedTranslation{}, nil, err
		}
	}
	manifestBytes, err := bind(base+"/manifest.json", "")
	if err != nil || !bytes.Equal(files["formal/manifest.json"], manifestBytes) {
		return protectedTranslation{}, nil, fmt.Errorf("historical imported manifest mismatch")
	}
	matched := false
	for _, out := range original.ExpectedOutputs {
		if out.UnitID != record.UnitID {
			continue
		}
		if out.InstallPath != e.validation.RawResponsePath {
			return protectedTranslation{}, nil, fmt.Errorf("historical selected attempt/raw mismatch")
		}
		for _, f := range receipt.Outputs {
			if f.BundlePath == out.BundlePath && f.SHA256 == sum(raw) && f.Size == int64(len(raw)) {
				if matched {
					return protectedTranslation{}, nil, fmt.Errorf("duplicate historical output")
				}
				matched = true
			}
		}
	}
	if !matched {
		return protectedTranslation{}, nil, fmt.Errorf("historical raw provenance mismatch")
	}
	if batch.ArtifactEOF == retranslationArtifactEOFSingleLF {
		if err := validateRetranslationArtifactEOF(raw); err != nil {
			return protectedTranslation{}, nil, err
		}
	}
	if !fresh {
		restored, failures := p.restore(string(raw))
		candidate := []byte(restored)
		if batch.ArtifactEOF == retranslationArtifactEOFSingleLF {
			candidate = canonicalizeRetranslationArtifactEOF(candidate)
		}
		if len(failures) != 0 || !bytes.Equal(candidate, e.candidate) {
			return protectedTranslation{}, nil, fmt.Errorf("historical bridge raw does not restore selected candidate")
		}
	}
	lineage.Dependencies = nil
	for path, sha := range refs {
		lineage.Dependencies = append(lineage.Dependencies, GlossaryArchiveReference{Path: path, SHA256: sha})
	}
	sort.Slice(lineage.Dependencies, func(i, j int) bool { return lineage.Dependencies[i].Path < lineage.Dependencies[j].Path })
	if scopeCheck != nil {
		lineage.scopeChecks = append(lineage.scopeChecks, scopeCheck)
	}
	if err := lineage.check(root, locale); err != nil {
		return protectedTranslation{}, nil, err
	}
	if fresh {
		// The caller's ordinary decoder must still restore the exact candidate.
		return protectedTranslation{}, nil, nil
	}
	if qc033InlineWhitespaceBatch(locale, batchID) {
		p, err = projectQC033InlineWhitespace(p, lineage, record, selected, raw, e.candidate)
		if err != nil {
			return protectedTranslation{}, nil, err
		}
	}
	return p, lineage, nil
}

// A source-adopted package can retain a sealed same-ID invocation even when
// an unrelated former representation is no longer constructible. The original
// imported Bundle pins the complete old Snapshot and formal source scope. Its
// selected Unit must still have the exact current identity. No new admission or
// language carry is derived from this historical reader.
func acceptedBridgeResponseCatalog(root string, current *Catalog, locale, batchID string, record RetranslationBatchUnit, s *QualityCheckSnapshotManifest) (*Catalog, func() error, error) {
	if current != nil && len(current.TranslationScope) > 0 && batchID != "" {
		pkg, authority, scope, ordered, err := translationAuthorizationScope(current)
		if err != nil {
			return nil, nil, err
		}
		binding := s.ContentPackage
		// Older unbound Snapshots can precede registered package membership.
		// A sealed invocation itself proves that old complete scope. Only use
		// this exact reader when its ordered source coordinates belong to the
		// explicit current package and the selected formal Unit is unchanged.
		legacyMember := binding == nil && current.HistoricalPackageReader != nil && len(s.Units) <= len(ordered)
		if legacyMember {
			pos := 0
			for _, u := range ordered {
				if pos < len(s.Units) && u.Kind == s.Units[pos].UnitKind && u.SourcePath == s.Units[pos].SourcePath {
					pos++
				}
			}
			legacyMember = pos == len(s.Units)
		}
		sourceEra := binding != nil && binding.ID == pkg && binding.ScopeIdentitySHA256 == scope && binding.AuthoritySHA256 != authority
		if sourceEra || legacyMember {
			u, err := current.Unit(record.UnitID)
			if err != nil || !current.inTranslationScope(record.UnitID) || u.Kind != record.UnitKind || u.SourcePath != record.SourcePath || u.SourceSHA256 != record.SourceSHA256 || sum(u.Source) != record.SourceSHA256 {
				return nil, nil, fmt.Errorf("historical selected response current Unit/source mismatch")
			}
			disk, err := readTranslationUnitSource(root, u)
			if err != nil || validateSnapshotSourceIdentity(current, u, disk) != nil {
				return nil, nil, fmt.Errorf("historical selected response physical source mismatch")
			}
			if err := validateBatchID(batchID); err != nil {
				return nil, nil, err
			}
			base := retranslationBranchPath(locale, batchID)
			manifest, err := readSnapshotReferencedFile(root, base+"/manifest.json")
			if err != nil {
				return nil, nil, err
			}
			m, err := decodeRetranslationManifest(manifest)
			if err != nil || m.Locale != locale || m.BatchID != batchID {
				return nil, nil, fmt.Errorf("historical selected response batch identity mismatch")
			}
			matched := false
			for _, r := range m.Units {
				matched = matched || reflect.DeepEqual(r, record)
			}
			if !matched {
				return nil, nil, fmt.Errorf("historical selected response record mismatch")
			}
			importPath := base + "/generation-imports/initial-manifest.json"
			ib, err := readSnapshotReferencedFile(root, importPath)
			if os.IsNotExist(err) && legacyMember {
				// Legacy manual or unimported invocations retain the strict reader.
				return strictAcceptedBridgeResponseCatalog(root, current, locale, record)
			}
			if err != nil {
				return nil, nil, err
			}
			var receipt GenerationResultBundleManifest
			if err := contentidentity.StrictJSON(ib, &receipt); err != nil || !validSHA256(receipt.GenerationBundleSHA256) {
				return nil, nil, fmt.Errorf("historical selected response import identity mismatch")
			}
			archivePath := importedGenerationArchive(locale, receipt.GenerationBundleSHA256)
			archive, err := readSnapshotReferencedFile(root, archivePath)
			if err != nil {
				return nil, nil, err
			}
			gm, files, err := readGenerationBundle(archive)
			if err != nil {
				return nil, nil, err
			}
			if err := checkImportedGenerationIdentity(receipt, gm, archive, files); err != nil {
				return nil, nil, err
			}
			path := filepath.ToSlash(qualityCheckSnapshotManifestPath("", locale, s.SnapshotID))
			before, err := readSnapshotReferencedFile(root, path)
			if err != nil {
				return nil, nil, err
			}
			observed, err := parseQualityCheckSnapshotManifest(locale, s.SnapshotID, before)
			if err != nil || !reflect.DeepEqual(observed, s) || gm.Locale != locale || gm.BatchID != batchID || gm.Attempt != 1 || !bytes.Equal(files["formal/manifest.json"], manifest) || !bytes.Equal(files["formal/predecessors/"+s.SnapshotID+"/manifest.json"], before) {
				return nil, nil, fmt.Errorf("historical selected response Snapshot differs from sealed import")
			}
			refs := []GlossaryArchiveReference{{Path: path, SHA256: sum(before)}, {Path: base + "/manifest.json", SHA256: sum(manifest)}, {Path: importPath, SHA256: sum(ib)}, {Path: archivePath, SHA256: receipt.GenerationBundleSHA256}}
			check := func() error {
				return checkFrozenRepresentationReferences(root, refs)
			}
			return current, check, check()
		}
	}
	return strictAcceptedBridgeResponseCatalog(root, current, locale, record)
}

func strictAcceptedBridgeResponseCatalog(root string, current *Catalog, locale string, record RetranslationBatchUnit) (*Catalog, func() error, error) {
	historical, check, err := acceptedResponseCatalog(root, current, locale, record)
	if err != nil {
		return nil, nil, err
	}
	if _, err := readQualityCheckSnapshot(root, locale, record.PreviousSnapshotID, false, historical); err != nil {
		return nil, nil, err
	}
	return historical, check, nil
}

const historicalBridgeSurfacePrefix = "formal/surface-authority/"

// Called only after archive inventory and exact imported invocation verification.
func checkHistoricalBridgeImportedInputs(root string, batch *RetranslationBatchManifest, original GenerationBundleManifest, files map[string][]byte, bind func(string, string) ([]byte, error)) error {
	var initialSurface map[string]TransportBundleFile
	if original.TaskKind == "translation-unit-retry" {
		if batch == nil || batch.Locale != original.Locale || batch.BatchID != original.BatchID {
			return fmt.Errorf("historical bridge retry batch identity mismatch")
		}
		var err error
		initialSurface, err = historicalBridgeFreshRetrySurfaceInventory(root, batch, bind)
		if err != nil {
			return err
		}
	}
	for _, f := range original.Files {
		if strings.HasPrefix(f.BundlePath, historicalBridgeSurfacePrefix) {
			// Ordinary revision context uses the content hash as its member name.
			// Fresh Surface Generation instead seals the exact repository path.
			// The verified archive/import is their historical proof;
			// RepositoryPath is provenance, not today's SHA oracle (for example,
			// a later native promotion may advance a canonical candidate there).
			// Bridge/lineage dependencies and selected raw/candidate remain bound
			// independently; current Surface eligibility belongs to the caller.
			expected := historicalBridgeSurfacePrefix + f.SHA256 + ".txt"
			if original.TaskKind == surfaceFreshGenerationTask || initialSurface != nil {
				if err := validateGenerationInstallPath(f.RepositoryPath); err != nil {
					return fmt.Errorf("historical bridge archived Surface input identity mismatch: %s: %w", f.BundlePath, err)
				}
				expected = historicalBridgeSurfacePrefix + f.RepositoryPath
			}
			b, exists := files[f.BundlePath]
			if !exists || f.BundlePath != expected || sum(b) != f.SHA256 || int64(len(b)) != f.Size {
				return fmt.Errorf("historical bridge archived Surface input identity mismatch: %s", f.BundlePath)
			}
			if initialSurface != nil {
				if initial, ok := initialSurface[f.BundlePath]; !ok || initial != f {
					return fmt.Errorf("historical bridge retry Surface inventory differs from initial archive: %s", f.BundlePath)
				}
				delete(initialSurface, f.BundlePath)
			}
			continue
		}
		if f.RepositoryPath == "" || strings.HasPrefix(f.BundlePath, "authority/") || strings.HasPrefix(f.BundlePath, "formal/retry/") {
			continue
		}
		got, err := bind(f.RepositoryPath, f.SHA256)
		if err != nil || !bytes.Equal(got, files[f.BundlePath]) {
			return fmt.Errorf("historical bridge imported input drift: %s", f.BundlePath)
		}
	}
	if len(initialSurface) != 0 {
		return fmt.Errorf("historical bridge retry Surface inventory is missing initial archive members")
	}
	return nil
}

func historicalBridgeFreshRetrySurfaceInventory(root string, batch *RetranslationBatchManifest, bind func(string, string) ([]byte, error)) (map[string]TransportBundleFile, error) {
	archive, refs, err := importedFreshSurfaceBundle(root, batch)
	if err != nil || archive == nil {
		return nil, err
	}
	initial, _, err := readGenerationBundle(archive)
	if err != nil {
		return nil, err
	}
	inventory := map[string]TransportBundleFile{}
	for _, f := range initial.Files {
		if strings.HasPrefix(f.BundlePath, historicalBridgeSurfacePrefix) {
			inventory[f.BundlePath] = f
		}
	}
	if len(inventory) == 0 {
		return nil, fmt.Errorf("historical bridge Fresh Surface initial archive lacks Surface inventory")
	}
	// Keep the receipt, archive and original raw outputs in the lineage recheck.
	for _, ref := range refs {
		if _, err := bind(ref.Path, ref.SHA256); err != nil {
			return nil, err
		}
	}
	return inventory, nil
}

// Historical A binds the imported proof without replaying today's glossary,
// validator or QC policy. Current eligibility remains the separate caller gate.
func frozenSuccessorBridgeReferences(root, locale string, historical *Catalog, record RetranslationBatchUnit, batch string, attempt int) ([]GlossaryArchiveReference, error) {
	if record.RevisionFeedbackSource == "surface_review" && hasSurfaceTransport(root, locale, record.RevisionAuthorizationID) {
		return frozenSurfaceTransportReferences(root, locale, record, batch)
	}
	originalRecord := record
	sameInput := true
	seen := map[string]bool{}
	for record.RepresentationBridge == nil {
		if !hasInheritedBridgePredecessor(record) {
			return nil, nil
		}
		if seen[record.PreviousSnapshotID] {
			return nil, fmt.Errorf("cyclic frozen representation lineage")
		}
		seen[record.PreviousSnapshotID] = true
		s, err := readHistoricalSnapshotWithContext(root, locale, record.PreviousSnapshotID, historical)
		if err != nil {
			return nil, err
		}
		var selected *QualityCheckSnapshotUnit
		for i := range s.Units {
			if s.Units[i].UnitID == record.UnitID {
				selected = &s.Units[i]
			}
		}
		if selected == nil || selected.RepresentationReconciliation != nil {
			return nil, nil
		}
		m, err := readRetranslationProcessManifest(filepath.Join(root, "data/retranslation-runs", locale, selected.SelectedBatchID), locale, selected.SelectedBatchID)
		if err != nil {
			return nil, err
		}
		var next *RetranslationBatchUnit
		for i := range m.Units {
			if m.Units[i].UnitID == record.UnitID {
				next = &m.Units[i]
			}
		}
		if next == nil {
			return nil, fmt.Errorf("frozen representation Unit missing")
		}
		// A real replacement is handled by its existing representation authority.
		if next.UnitKind != record.UnitKind || next.SourcePath != record.SourcePath || next.SourceSHA256 != record.SourceSHA256 || next.InputSHA256 != record.InputSHA256 {
			sameInput = false
		}
		if m.ProtectionMode == currentRevisionProtection {
			if !sameInput {
				return nil, fmt.Errorf("frozen current editor successor source/input drift")
			}
			return frozenCurrentRevisionReferences(root, m)
		}
		record = *next
	}
	if !sameInput {
		return nil, fmt.Errorf("frozen successor source/input drift")
	}
	rootReceipt, err := readFrozenSameUnitBridge(root, locale, *record.RepresentationBridge)
	if err != nil {
		return nil, err
	}
	matched := false
	for _, q := range rootReceipt.Units {
		if q.UnitID == record.UnitID && record.PreviousSnapshotID == rootReceipt.PreviousSnapshotID && record.PreviousRating == q.PreviousRating && record.PreviousFinding == q.Finding && record.RevisionFeedbackSource == "quality_check" {
			matched = true
		}
	}
	if !matched {
		return nil, fmt.Errorf("frozen successor root bridge QC binding drift")
	}
	dir := filepath.Join(root, "data/retranslation-runs", locale, batch)
	gm := GenerationBundleManifest{TaskKind: "translation-unit-revision", Attempt: 1}
	if attempt > 1 {
		gm.TaskKind = "translation-unit-retry"
		gm.Attempt = attempt
		gm.ExpectedOutputs = []GenerationBundleExpectedOutput{{BundlePath: filepath.Base(originalRecord.InputPath)}}
	}
	path, err := repositoryRelativePath(root, generationImportReceiptPath(dir, gm))
	if err != nil {
		return nil, err
	}
	b, err := readSnapshotReferencedFile(root, path)
	if err != nil {
		return nil, err
	}
	var receipt GenerationResultBundleManifest
	if err := decodeStrictCourseSourceDescriptionReviewJSON(b, &receipt); err != nil {
		return nil, err
	}
	if !validSHA256(receipt.GenerationBundleSHA256) {
		return nil, fmt.Errorf("invalid historical lineage archive SHA")
	}
	archivePath := importedGenerationArchive(locale, receipt.GenerationBundleSHA256)
	archive, err := readSnapshotReferencedFile(root, archivePath)
	if err != nil {
		return nil, err
	}
	original, files, err := readGenerationBundle(archive)
	if err != nil {
		return nil, err
	}
	if err := checkImportedGenerationIdentity(receipt, original, archive, files); err != nil {
		return nil, err
	}
	var lineage bridgeResponseLineage
	if err := decodeStrictCourseSourceDescriptionReviewJSON(files["formal/representation-lineage/"+record.UnitID+".json"], &lineage); err != nil {
		return nil, err
	}
	if original.BatchID != batch || original.Locale != locale || original.Attempt != attempt || original.TaskKind != gm.TaskKind || lineage.Bridge != *record.RepresentationBridge {
		return nil, fmt.Errorf("passed successor imported representation lineage mismatch")
	}
	if err := lineage.check(root, locale); err != nil {
		return nil, err
	}
	refs := map[string]string{}
	for _, r := range lineage.Dependencies {
		if refs[r.Path] != "" {
			return nil, fmt.Errorf("duplicate frozen successor dependency")
		}
		refs[r.Path] = r.SHA256
	}
	for _, r := range append([]GlossaryArchiveReference{lineage.Bridge}, rootReceipt.SameUnitBridge.FrozenDependencies...) {
		if refs[r.Path] != r.SHA256 {
			return nil, fmt.Errorf("incomplete frozen successor bridge proof")
		}
	}
	// Do not rewrite the imported lineage. Its consumers bind resolved immutable
	// refs so their later disk checks remain in the same historical domain.
	resolved := make([]GlossaryArchiveReference, 0, len(lineage.Dependencies)+2)
	for _, ref := range lineage.Dependencies {
		r, _, err := readHistoricalBridgeReference(root, locale, ref)
		if err != nil {
			return nil, err
		}
		resolved = append(resolved, r)
	}
	return append(resolved, GlossaryArchiveReference{Path: path, SHA256: sum(b)}, GlossaryArchiveReference{Path: archivePath, SHA256: sum(archive)}), nil
}
