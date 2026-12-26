package i18n

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

// The existing batch protection mode distinguishes new, source-owned editors
// from historical response invocations. The codec is a Generation Bundle
// member; neither it nor this mode grants revision or machine authority.
const currentRevisionProtection = "source-owned-current-revision/v1"
const currentRevisionReferences = "formal/current-revision-references.json"

type currentRevisionProjector interface {
	SurfaceTransportAdapter
	CurrentRevisionProjection(TranslationUnitAdapter, []byte, []byte) (SurfaceTransportProjection, TranslationUnitAdapter, error)
}

func currentRevisionMember(id string) string {
	return "formal/current-revision-transport/" + id + ".json"
}

func supportedBatchProtection(m *RetranslationBatchManifest) bool {
	if m.ProtectionMode == "default" {
		return true
	}
	if m.ProtectionMode != currentRevisionProtection || m.UnitKind != UnitKindPage || m.TransportRecovery != nil {
		return false
	}
	for _, r := range m.Units {
		if r.RevisionFeedbackSource != "quality_check" || r.PreviousSnapshotID == "" || r.RepresentationBridge != nil || r.RevisionAuthorizationID != "" || r.ReexportReason != "" || r.GenerationOrigin != nil {
			return false
		}
	}
	return true
}

func readCurrentRevisionDecoder(c *Catalog, g *Glossary, r RetranslationBatchUnit, files map[string][]byte) (protectedTranslation, error) {
	u, err := c.Unit(r.UnitID)
	if err != nil || u.SourceSHA256 != r.SourceSHA256 || u.SourcePath != r.SourcePath || u.Kind != r.UnitKind {
		return protectedTranslation{}, fmt.Errorf("current revision Unit/source identity mismatch: %s", r.UnitID)
	}
	factory, ok := u.Adapter.(currentRevisionProjector)
	if !ok {
		return protectedTranslation{}, fmt.Errorf("current revision source owner unavailable")
	}
	var projection SurfaceTransportProjection
	codec := files[currentRevisionMember(r.UnitID)]
	if len(codec) == 0 {
		return protectedTranslation{}, fmt.Errorf("current revision codec missing: %s", r.UnitID)
	}
	if err := decodeStrictBundleJSON(codec, &projection); err != nil || projection.Kind != "ordinary-current" || len(projection.Codec) == 0 ||
		!bytes.Equal(canonicalizeRetranslationArtifactEOF([]byte(projection.Template)), files["formal/protected-candidates/"+filepath.Base(r.InputPath)]) {
		return protectedTranslation{}, fmt.Errorf("invalid current revision projection: %s", r.UnitID)
	}
	adapter, err := factory.ReadSurfaceTransportProjection(projection.Codec)
	if err != nil {
		return protectedTranslation{}, err
	}
	if capable, ok := adapter.(interface{ CurrentRevisionTransport() bool }); !ok || !capable.CurrentRevisionTransport() {
		return protectedTranslation{}, fmt.Errorf("current revision editor is not an ordinary transport")
	}
	text, tokens, err := adapter.ProtectedInput(g)
	if err != nil || text != projection.Template {
		return protectedTranslation{}, fmt.Errorf("current revision codec/template mismatch: %s", r.UnitID)
	}
	got, err := adapter.Restore(text)
	if err != nil || !bytes.Equal(canonicalizeRetranslationArtifactEOF(got), files["formal/candidates/"+filepath.Base(r.InputPath)]) {
		return protectedTranslation{}, fmt.Errorf("current revision codec/candidate mismatch: %s", r.UnitID)
	}
	return protectedTranslation{Text: text, Tokens: tokens, Adapter: adapter}, nil
}

// Authenticate the passed selected response with its actual archive. An
// already current editor ends representation discovery at this invocation.
// Older restricted representations are composed only at this transition.
func currentRevisionOrigin(root string, c *Catalog, g *Glossary, locale string, r RetranslationBatchUnit, s QualityCheckSnapshotUnit, e *snapshotUnitRepositoryEvidence, read, direct func(string) ([]byte, error), invocations map[string]*selectedImportedInvocation, absentReceipts map[string]bool) (protectedTranslation, []byte, bool, error) {
	rawPath := surfaceTransportRawPath(locale, s, e)
	raw, err := direct(rawPath)
	if err != nil {
		return protectedTranslation{}, nil, false, err
	}
	p, err := prepareTranslationUnitInput(e.unit, g)
	if err != nil {
		return p, nil, false, err
	}
	if e.machine != nil {
		if s.RepresentationReconciliation == nil {
			return p, nil, false, fmt.Errorf("machine reconciliation reference missing")
		}
		b, err := direct(s.RepresentationReconciliation.Path)
		if err != nil || sum(b) != s.RepresentationReconciliation.SHA256 {
			return p, nil, false, fmt.Errorf("machine reconciliation evidence drift")
		}
		p, raw, err = surfaceTransportOrigin(root, c, g, locale, r, s, e, raw, read)
		return p, raw, false, err
	}
	base := "data/retranslation-runs/" + locale + "/" + s.SelectedBatchID + "/"
	if _, err := read(base + "result.json"); err != nil {
		return p, nil, false, err
	}
	for _, path := range []string{base + "manifest.json", base + e.record.InputPath} {
		b, err := direct(path)
		if err != nil || path == base+e.record.InputPath && sum(b) != e.record.InputSHA256 {
			return p, nil, false, fmt.Errorf("selected revision batch evidence drift: %s", path)
		}
	}
	m, err := readRetranslationProcessManifest(e.batchDir, locale, s.SelectedBatchID)
	if err != nil {
		return p, nil, false, err
	}
	// Preserve the existing strict original-input inverse for genuine legacy
	// ordinary invocations without an import receipt. A present receipt, a
	// restricted invocation, or a current editor must use its actual archive;
	// missing/corrupt imported evidence never falls back to this proof.
	if _, err := os.Lstat(selectedInvocationReceiptPath(e.batchDir, e.record, s.Attempt)); os.IsNotExist(err) &&
		m.ProtectionMode == "default" && m.TransportRecovery == nil && e.record.RepresentationBridge == nil && e.record.GenerationOrigin == nil &&
		(e.record.RevisionFeedbackSource == "" || e.record.RevisionFeedbackSource == "quality_check") {
		restored, failures := p.restore(string(raw))
		if len(failures) == 0 && bytes.Equal(canonicalizeRetranslationArtifactEOF([]byte(restored)), e.candidate) &&
			sum(canonicalizeRetranslationArtifactEOF([]byte(p.Text))) == e.record.InputSHA256 && len(p.Tokens) == e.record.ProtectedTokenCount {
			if absentReceipts != nil {
				absentReceipts[selectedInvocationReceiptPath(e.batchDir, e.record, s.Attempt)] = true
			}
			return p, raw, false, nil
		}
		return p, nil, false, fmt.Errorf("legacy ordinary input/response lacks an exact inverse")
	}
	files, receipt, archive, err := whitespaceInvocation(root, m, e.record, s.Attempt, e.validation.RawResponsePath, raw, invocations)
	if err != nil {
		return p, nil, false, err
	}
	for _, ref := range []GlossaryArchiveReference{receipt, archive} {
		b, err := direct(ref.Path)
		if err != nil || sum(b) != ref.SHA256 {
			return p, nil, false, fmt.Errorf("selected revision invocation drift: %s", ref.Path)
		}
	}
	if m.ProtectionMode == currentRevisionProtection && files[attemptWhitespaceMember] == nil {
		if s.Attempt > 1 {
			initialReceipt, initialArchive, err := currentRevisionRetryOrigin(root, m, e.record, files, invocations)
			if err != nil {
				return p, nil, false, err
			}
			for _, ref := range []GlossaryArchiveReference{initialReceipt, initialArchive} {
				b, err := direct(ref.Path)
				if err != nil || sum(b) != ref.SHA256 {
					return p, nil, false, fmt.Errorf("current revision initial editor drift: %s", ref.Path)
				}
			}
			if _, err := direct(base + "raw-responses/" + filepath.Base(e.record.InputPath)); err != nil {
				return p, nil, false, err
			}
		}
		p, err = readCurrentRevisionDecoder(c, g, e.record, files)
		return p, raw, false, err
	}
	// Canonical inverse is sufficient only after the selected invocation has
	// established provenance. No history scan is needed for that decoder.
	restored, failures := p.restore(string(raw))
	if len(failures) == 0 && bytes.Equal(canonicalizeRetranslationArtifactEOF([]byte(restored)), e.candidate) {
		return p, raw, false, nil
	}
	if len(failures) == 0 {
		input, check, err := prepareQCPageBoundaryPredecessor(root, r, m, e, p, raw, []byte(restored))
		if err != nil {
			return p, nil, false, err
		}
		if input != nil {
			if err := check(); err != nil {
				return p, nil, false, err
			}
			if _, err := read(input.repositoryPath); err != nil {
				return p, nil, false, err
			}
			factory, ok := p.Adapter.(interface {
				BridgePageBoundaryRevision([]byte, []byte) (TranslationUnitAdapter, []byte, error)
			})
			if !ok {
				return p, nil, false, fmt.Errorf("Page boundary source owner unavailable")
			}
			adapter, template, err := factory.BridgePageBoundaryRevision(raw, e.candidate)
			if err != nil {
				return p, nil, false, err
			}
			text, tokens, err := adapter.ProtectedInput(g)
			return protectedTranslation{Text: text, Tokens: tokens, Adapter: adapter}, template, false, err
		}
	}
	var adapter TranslationUnitAdapter
	var template []byte
	switch {
	case files[attemptWhitespaceMember] != nil:
		if err := observeWhitespaceBridgeImplementation(read); err != nil {
			return p, nil, false, err
		}
		adapter, template, _, err = whitespaceSameUnitBridgeOutput(root, c, m, e.record, s.Attempt, e.validation.RawResponsePath, raw, e.candidate, files, read)
	case files[surfaceBridgeMember(r.UnitID)] != nil && e.record.RevisionFeedbackSource == "surface_review":
		adapter, template, _, err = surfaceSameUnitBridgeOutput(root, c, locale, e.record, raw, e.candidate, files, read)
	case files[currentValidationBridgeMember(e.record)] != nil:
		adapter, template, _, err = currentValidationSameUnitBridgeOutput(root, c, g, locale, e.record, raw, e.candidate, files, read, read)
	default:
		// An accepted invocation already sealed its exact decoder lineage.
		// Consume that reference directly; walking through intervening QC
		// Snapshots would only rediscover the same archived representation.
		p, err = archivedCurrentRevisionOrigin(root, c, g, locale, e.record, s.SelectedBatchID, files, read)
		if err == nil && p.Adapter != nil {
			adapter, template = p.Adapter, raw
		} else if err == nil {
			p, template, err = surfaceTransportOrigin(root, c, g, locale, r, s, e, raw, read)
			adapter = p.Adapter
		}
	}
	if err != nil {
		return p, nil, false, fmt.Errorf("current revision selected representation: %w", err)
	}
	if adapter == nil {
		return p, nil, false, fmt.Errorf("current revision selected representation unavailable")
	}
	text, tokens, err := adapter.ProtectedInput(g)
	requiresTransition := files[attemptWhitespaceMember] != nil || files[surfaceBridgeMember(r.UnitID)] != nil || files[currentValidationBridgeMember(e.record)] != nil
	if capable, ok := adapter.(interface{ UnrestrictedRevisionTransport() bool }); ok && !capable.UnrestrictedRevisionTransport() {
		requiresTransition = true
	}
	return protectedTranslation{Text: text, Tokens: tokens, Adapter: adapter}, template, requiresTransition, err
}

// Build a new invocation from current QC and exact source-owned projections.
// Map all selected Units once. The historical decoder is needed only for a
// pre-current-transport baseline; no historical grant is inherited.
func currentRevisionInputs(root string, c *Catalog, m *RetranslationBatchManifest, outputs map[string]protectedTranslation) ([]generationBundleInput, map[string]bool, error) {
	if !supportedBatchProtection(m) || m.ProtectionMode != currentRevisionProtection || len(m.Units) == 0 {
		return nil, nil, fmt.Errorf("invalid current revision scope")
	}
	g, err := LoadGlossary(root, m.Locale)
	if err != nil {
		return nil, nil, err
	}
	ev := newQualityCheckEvaluation(root, m.Locale, c)
	s, results, err := ev.loadEffectiveQualityCheckResults(m.Units[0].PreviousSnapshotID, map[string]bool{})
	if err != nil {
		return nil, nil, err
	}
	if len(results) != s.UnitCount {
		return nil, nil, fmt.Errorf("complete QC judgments required")
	}
	byID := map[string]QualityCheckSnapshotUnit{}
	for _, u := range s.Units {
		byID[u.UnitID] = u
	}
	observed := map[string][]byte{}
	directRefs := map[string]bool{}
	read := func(path string) ([]byte, error) {
		if b, ok := observed[path]; ok {
			return b, nil
		}
		b, err := readSnapshotReferencedFile(root, path)
		if err != nil {
			return nil, err
		}
		observed[path] = b
		return b, nil
	}
	direct := func(path string) ([]byte, error) {
		directRefs[path] = true
		return read(path)
	}
	snapshotPath := fmt.Sprintf("data/quality-check-snapshots/%s/%s/manifest.json", m.Locale, s.SnapshotID)
	sb, err := direct(snapshotPath)
	if err != nil {
		return nil, nil, err
	}
	refs, err := qualityCheckFinalizationInputs(root, m.Locale, s.SnapshotID, map[string]bool{})
	if err != nil {
		return nil, nil, err
	}
	for _, ref := range refs {
		b, err := read(ref.Path)
		if strings.HasPrefix(ref.Path, filepath.ToSlash(filepath.Dir(snapshotPath))+"/") {
			directRefs[ref.Path] = true
		}
		if err != nil || (ref.SHA256 != "" && sum(b) != ref.SHA256) {
			return nil, nil, fmt.Errorf("revision QC evidence drift: %s", ref.Path)
		}
	}
	inputs := []generationBundleInput{{"formal/predecessors/" + s.SnapshotID + "/manifest.json", snapshotPath, sb}}
	transitional := map[string]bool{}
	invocations := map[string]*selectedImportedInvocation{}
	absentReceipts := map[string]bool{}
	for _, r := range m.Units {
		u, err := c.Unit(r.UnitID)
		if err != nil {
			return nil, nil, err
		}
		row, ok := byID[r.UnitID]
		q, found := results[r.UnitID]
		if !ok || !found || r.PreviousSnapshotID != s.SnapshotID || q.rating == "A" || q.rating != r.PreviousRating || q.finding == "" || q.finding != r.PreviousFinding || q.rubric != TranslationQualityRubric || !qualityCheckSnapshotIdentityMatches(row, q.unit) || row.SourceSHA256 != r.SourceSHA256 || row.SourcePath != r.SourcePath || row.UnitKind != r.UnitKind {
			return nil, nil, fmt.Errorf("current revision QC/candidate scope mismatch: %s", r.UnitID)
		}
		e, err := ev.readSnapshotUnitRepositoryEvidence(s.SnapshotID, row)
		if err != nil {
			return nil, nil, err
		}
		disk, err := direct(u.SourcePath)
		if err != nil || validateSnapshotSourceIdentity(c, u, disk) != nil {
			return nil, nil, fmt.Errorf("current revision source drift: %s", r.UnitID)
		}
		// Bind the canonical source-side input; the editing projection never
		// replaces the source or current formal protector's identity.
		canonical, err := prepareTranslationUnitInput(u, g)
		if err != nil || sum(canonicalizeRetranslationArtifactEOF([]byte(canonical.Text))) != r.InputSHA256 || len(canonical.Tokens) != r.ProtectedTokenCount {
			return nil, nil, fmt.Errorf("current revision canonical input drift: %s", r.UnitID)
		}
		candidate, err := direct(row.CandidatePath)
		if err != nil || sum(candidate) != row.CandidateSHA256 {
			return nil, nil, fmt.Errorf("current revision candidate drift: %s", r.UnitID)
		}
		validation, err := direct(row.ValidationPath)
		if err != nil || sum(validation) != row.ValidationSHA256 {
			return nil, nil, fmt.Errorf("current revision validation drift: %s", r.UnitID)
		}
		p, raw, legacy, err := currentRevisionOrigin(root, c, g, m.Locale, r, row, e, read, direct, invocations, absentReceipts)
		if err != nil {
			return nil, nil, fmt.Errorf("current revision index %d: %w", row.Index, err)
		}
		factory, ok := u.Adapter.(currentRevisionProjector)
		if !ok {
			return nil, nil, fmt.Errorf("missing current revision source owner")
		}
		projection, adapter, err := factory.CurrentRevisionProjection(p.Adapter, raw, candidate)
		if err != nil {
			return nil, nil, fmt.Errorf("current revision index %d: %w", row.Index, err)
		}
		if projection.Kind != "ordinary-current" || len(projection.Codec) == 0 || adapter == nil {
			return nil, nil, fmt.Errorf("invalid current revision projection")
		}
		text, tokens, err := adapter.ProtectedInput(g)
		if err != nil {
			return nil, nil, err
		}
		if outputs != nil {
			outputs[r.UnitID] = protectedTranslation{Text: text, Tokens: tokens, Adapter: adapter}
		}
		name := filepath.Base(r.InputPath)
		inputs = append(inputs, generationBundleInput{"formal/candidates/" + name, row.CandidatePath, candidate},
			generationBundleInput{"formal/protected-candidates/" + name, "", canonicalizeRetranslationArtifactEOF([]byte(projection.Template))},
			generationBundleInput{currentRevisionMember(r.UnitID), "", mustJSON(projection)},
			generationBundleInput{"formal/predecessors/" + s.SnapshotID + "/validation/" + name + ".json", row.ValidationPath, validation})
		transitional[r.UnitID] = legacy
	}
	// Store exact references as an ordinary Bundle member. Archive bytes are
	// content-addressed already; nesting them would recreate the history chain.
	paths := make([]string, 0, len(observed))
	for path := range observed {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	var evidenceRefs []GlossaryArchiveReference
	for _, path := range paths {
		b, err := readSnapshotReferencedFile(root, path)
		if err != nil || !bytes.Equal(b, observed[path]) {
			return nil, nil, fmt.Errorf("current revision evidence changed before output: %s", path)
		}
		// The newly admitted editor owns the exact selected candidate, source,
		// QC record and imported response. Earlier transitive decoder reads
		// were required during construction, but never become the new
		// invocation's permanent dependency graph.
		if !directRefs[path] {
			continue
		}
		evidenceRefs = append(evidenceRefs, GlossaryArchiveReference{path, sum(b)})
	}
	for path := range absentReceipts {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			return nil, nil, fmt.Errorf("legacy ordinary import state changed during current revision preparation")
		}
	}
	inputs = append(inputs, generationBundleInput{currentRevisionReferences, "", mustJSON(evidenceRefs)})
	return inputs, transitional, nil
}

// A pre-current-transport export can be replaced only as a complete zero
// output branch with identical QC rows and a demonstrated legacy decoder
// transition. The new mode may never replace itself or a consumed branch.
func verifyCurrentRevisionPriorExports(root string, proposed *RetranslationBatchManifest, prior map[string]*RetranslationBatchManifest, transitioned map[string]bool) error {
	next := map[string]RetranslationBatchUnit{}
	for _, r := range proposed.Units {
		next[r.UnitID] = r
	}
	for id, m := range prior {
		if m.ProtectionMode != "default" || m.TransportRecovery != nil {
			return fmt.Errorf("revision predecessor already exported in batch %s", id)
		}
		base := retranslationBranchPath(m.Locale, id)
		data, err := readCompatibilityFile(root, base+"/manifest.json")
		var strict RetranslationBatchManifest
		if err != nil || decodeStrictBundleJSON(data, &strict) != nil || !reflect.DeepEqual(&strict, m) {
			return fmt.Errorf("prior revision manifest integrity changed: %s", id)
		}
		if _, err := os.Lstat(filepath.Join(root, base, "result.json")); !os.IsNotExist(err) {
			return fmt.Errorf("prior revision has a successor result or unknown mutation")
		}
		if err := verifyRetranslationTerminationState(root, m); err != nil {
			return err
		}
		changed := false
		for _, r := range m.Units {
			if n, ok := next[r.UnitID]; !ok || !reflect.DeepEqual(n, r) || r.RepresentationBridge != nil {
				return fmt.Errorf("prior export %s is outside the complete exact QC replacement", id)
			}
			if _, err := readCompatibilityReference(root, GlossaryArchiveReference{base + "/" + r.InputPath, r.InputSHA256}); err != nil {
				return err
			}
			changed = changed || transitioned[r.UnitID]
		}
		if !changed {
			return fmt.Errorf("prior export %s has no demonstrated representation transition", id)
		}
	}
	return nil
}

// An imported current editor is an immutable invocation, already admitted by
// CURRENT on import. Consume its exact archive and dependency hashes. Current
// source, canonical protected input, glossary and validator are still checked
// by the normal process/snapshot boundaries. Never re-admit the old QC edit.
func installedCurrentRevisionInputs(root string, c *Catalog, g *Glossary, m *RetranslationBatchManifest, outputs map[string]protectedTranslation) ([]generationBundleInput, error) {
	selection, files, err := importedApprovedIntervalSelection(root, c, m)
	if err != nil {
		return nil, err
	}
	if selection != nil || files == nil {
		return nil, fmt.Errorf("current revision requires its exact imported invocation")
	}
	if _, err := readCurrentRevisionReferenceInventory(root, m.Locale, files); err != nil {
		return nil, err
	}
	if err := RequireNewLanguageGlossaryReview(root, m.Locale); err != nil {
		return nil, err
	}
	gb, err := readSnapshotReferencedFile(root, glossaryReviewGlossaryPath(m.Locale))
	if err != nil || !bytes.Equal(gb, files["formal/glossary.yaml"]) {
		return nil, fmt.Errorf("current revision glossary changed")
	}
	var inputs []generationBundleInput
	// Retain the exact imported inputs from the existing manifest. All their
	// repository refs were checked above or are checked in invocation verification.
	paths := make([]string, 0, len(files))
	for path := range files {
		if path == currentRevisionReferences || strings.HasPrefix(path, "formal/current-revision-transport/") || strings.HasPrefix(path, "formal/candidates/") || strings.HasPrefix(path, "formal/protected-candidates/") || strings.HasPrefix(path, "formal/predecessors/") {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	var manifest GenerationBundleManifest
	if err := decodeStrictBundleJSON(files["manifest.json"], &manifest); err != nil {
		return nil, err
	}
	repositoryPaths := map[string]string{}
	for _, f := range manifest.Files {
		repositoryPaths[f.BundlePath] = f.RepositoryPath
	}
	for _, path := range paths {
		inputs = append(inputs, generationBundleInput{path, repositoryPaths[path], files[path]})
	}
	for _, r := range m.Units {
		u, err := c.Unit(r.UnitID)
		if err != nil {
			return nil, err
		}
		source, err := readSnapshotReferencedFile(root, u.SourcePath)
		if err != nil || validateSnapshotSourceIdentity(c, u, source) != nil {
			return nil, fmt.Errorf("current revision source identity changed: %s", r.UnitID)
		}
		p, err := prepareTranslationUnitInput(u, g)
		if err != nil || sum(canonicalizeRetranslationArtifactEOF([]byte(p.Text))) != r.InputSHA256 || len(p.Tokens) != r.ProtectedTokenCount {
			return nil, fmt.Errorf("current revision input changed: %s", r.UnitID)
		}
		decoder, err := readCurrentRevisionDecoder(c, g, r, files)
		if err != nil {
			return nil, err
		}
		if outputs != nil {
			outputs[r.UnitID] = decoder
		}
	}
	return inputs, nil
}

// A current editor has one sealed initial mapping. Later historical readers
// consume the archive, exact direct refs and immutable raw inventory, without
// discovering or re-admitting the older bridge/decoder graph.
func frozenCurrentRevisionReferences(root string, m *RetranslationBatchManifest) ([]GlossaryArchiveReference, error) {
	if m.ProtectionMode != currentRevisionProtection || !supportedBatchProtection(m) {
		return nil, fmt.Errorf("invalid frozen current editor manifest")
	}
	invocation, err := readImportedBatchInvocation(root, m)
	if err != nil {
		return nil, err
	}
	refs, err := readCurrentRevisionReferenceInventory(root, m.Locale, invocation.files)
	if err != nil {
		return nil, err
	}
	return append(refs, invocation.receiptRef, invocation.archiveRef), nil
}

func readCurrentRevisionReferenceInventory(root, locale string, files map[string][]byte) ([]GlossaryArchiveReference, error) {
	var refs []GlossaryArchiveReference
	if err := decodeStrictBundleJSON(files[currentRevisionReferences], &refs); err != nil || len(refs) == 0 {
		return nil, fmt.Errorf("current revision reference inventory missing")
	}
	seen := map[string]bool{}
	resolved := make([]GlossaryArchiveReference, 0, len(refs))
	for _, ref := range refs {
		if seen[ref.Path] || !validSHA256(ref.SHA256) {
			return nil, fmt.Errorf("invalid current revision reference")
		}
		seen[ref.Path] = true
		actual, _, err := readHistoricalBridgeReference(root, locale, ref)
		if err != nil {
			return nil, err
		}
		resolved = append(resolved, actual)
	}
	return resolved, nil
}

// The import receipt and complete accepted candidate have already been
// verified by the caller. A recorded lineage is immutable selected-response
// evidence. The original bridge still supplies its existing exact decoder.
func archivedCurrentRevisionOrigin(root string, c *Catalog, g *Glossary, locale string, r RetranslationBatchUnit, batchID string, files map[string][]byte, read func(string) ([]byte, error)) (protectedTranslation, error) {
	var lineage bridgeResponseLineage
	archived := files["formal/representation-lineage/"+r.UnitID+".json"]
	if r.RepresentationBridge != nil {
		lineage.Bridge = *r.RepresentationBridge
	} else if archived != nil {
		if err := decodeStrictBundleJSON(archived, &lineage); err != nil || !validSHA256(lineage.Bridge.SHA256) || len(lineage.Dependencies) == 0 {
			return protectedTranslation{}, fmt.Errorf("invalid archived selected representation lineage")
		}
	} else {
		return protectedTranslation{}, nil
	}
	observe := func(ref GlossaryArchiveReference) error {
		resolved, b, err := readHistoricalBridgeReference(root, locale, ref)
		if err != nil {
			return err
		}
		disk, err := read(resolved.Path)
		if err != nil || !bytes.Equal(disk, b) {
			return fmt.Errorf("archived representation reference drift: %s", ref.Path)
		}
		return nil
	}
	for _, ref := range lineage.Dependencies {
		if err := observe(ref); err != nil {
			return protectedTranslation{}, err
		}
	}
	if err := observe(lineage.Bridge); err != nil {
		return protectedTranslation{}, err
	}
	// A selected inherited-lineage invocation can seal an editor projected
	// from its ancestor. An explicit bridge already names the selected editor.
	// Recover a distinct inherited editor through the existing historical
	// reader and check its template and lineage against the imported archive.
	name := filepath.Base(r.InputPath)
	if ancestor := files["formal/historical-protected-candidates/"+name]; r.RepresentationBridge == nil && len(archived) > 0 && len(ancestor) > 0 && !bytes.Equal(ancestor, files["formal/protected-candidates/"+name]) {
		p, selected, err := inheritedBridgeOutput(root, c, g, locale, r, batchID)
		if err != nil {
			return protectedTranslation{}, err
		}
		if selected == nil || !bytes.Equal(mustJSON(selected), archived) || !bytes.Equal([]byte(p.Text), files["formal/protected-candidates/"+name]) {
			return protectedTranslation{}, fmt.Errorf("archived selected editor or lineage mismatch")
		}
		return p, nil
	}
	if strings.HasPrefix(lineage.Bridge.Path, "data/quality-check-reopens/"+locale+"/") {
		receipt, err := readFrozenSameUnitBridge(root, locale, lineage.Bridge)
		if err != nil {
			return protectedTranslation{}, err
		}
		for _, ref := range receipt.SameUnitBridge.FrozenDependencies {
			if err := observe(ref); err != nil {
				return protectedTranslation{}, err
			}
		}
		for _, q := range receipt.Units {
			if q.UnitID != r.UnitID {
				continue
			}
			if q.Snapshot.SourceSHA256 != r.SourceSHA256 || q.Snapshot.SourcePath != r.SourcePath || q.Snapshot.UnitKind != r.UnitKind {
				return protectedTranslation{}, fmt.Errorf("archived bridge source mismatch")
			}
			record := r
			record.RepresentationBridge = &lineage.Bridge
			record.RevisionFeedbackSource = "quality_check"
			record.PreviousSnapshotID = receipt.PreviousSnapshotID
			record.PreviousRating, record.PreviousFinding = q.PreviousRating, q.Finding
			for _, binding := range receipt.SameUnitBridge.Bindings {
				if binding.UnitID == r.UnitID && binding.FormalInputSHA256 != r.InputSHA256 {
					return protectedTranslation{}, fmt.Errorf("archived bridge formal input mismatch")
				}
			}
			return frozenBridgeOutput(root, c, g, locale, record)
		}
		return protectedTranslation{}, fmt.Errorf("archived bridge has no selected Unit")
	}
	if strings.HasPrefix(lineage.Bridge.Path, "data/surface-revision-transports/"+locale+"/") {
		b, err := read(lineage.Bridge.Path)
		if err != nil {
			return protectedTranslation{}, err
		}
		var authority SurfaceTransportAuthority
		if err := decodeStrictBundleJSON(b, &authority); err != nil {
			return protectedTranslation{}, err
		}
		m, err := readRetranslationProcessManifest(filepath.Join(root, "data/retranslation-runs", locale, authority.Request.BatchID), locale, authority.Request.BatchID)
		if err != nil {
			return protectedTranslation{}, err
		}
		for _, predecessor := range m.Units {
			if predecessor.UnitID == r.UnitID && predecessor.SourceSHA256 == r.SourceSHA256 && predecessor.InputSHA256 == r.InputSHA256 {
				p, checked, err := surfaceTransportOutput(root, c, locale, predecessor)
				if err != nil || checked == nil || checked.Bridge != lineage.Bridge {
					return protectedTranslation{}, fmt.Errorf("archived Surface decoder mismatch: %v", err)
				}
				return p, nil
			}
		}
		return protectedTranslation{}, fmt.Errorf("archived Surface lineage lacks exact selected record")
	}
	return protectedTranslation{}, fmt.Errorf("unknown archived selected representation")
}
