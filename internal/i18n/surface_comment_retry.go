package i18n

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const teachingCommentCarry = "non-English teaching-comment exact source carry"

// The existing projection copies the already normalized predecessor's
// non-comment bytes. Its inverse must not reapply Page-token normalization.
type normalizedSurfaceCommentRetry struct{ *CommentRevisionTransport }

func (normalizedSurfaceCommentRetry) NormalizePageBoundaryCandidate(_, restored []byte) ([]byte, error) {
	return restored, nil
}

func surfaceCommentRetryTemplate(r RetranslationBatchUnit) string {
	return "formal/protected-candidates/" + filepath.Base(r.InputPath)
}

func surfaceCommentRetryProjectionPresent(files map[string][]byte, name string) bool {
	_, present := files["formal/comment-revision-transport/"+name+".json"]
	return present
}

// This separate admission does not manufacture current-validation authority.
// The selected failed ordinary attempt and its original Surface reopen supply
// the candidate and scope; today's exact gate supplies the editable bodies.
func buildSurfaceCommentRetry(root string, c *Catalog, g *Glossary, m *RetranslationBatchManifest, r RetranslationBatchUnit, v *RetranslationValidation, raw []byte) (*CommentRevisionTransport, error) {
	return buildSurfaceCommentRetryWithReopen(root, c, g, m, r, v, raw, nil)
}

func buildSurfaceCommentRetryWithReopen(root string, c *Catalog, g *Glossary, m *RetranslationBatchManifest, r RetranslationBatchUnit, v *RetranslationValidation, raw []byte, sealed *QualityCheckSurfaceReopen) (*CommentRevisionTransport, error) {
	if r.RevisionFeedbackSource != "surface_review" || r.RepresentationBridge != nil || m.TransportRecovery != nil ||
		v.Status != "validation_failed" || v.CandidatePath != "candidates/"+filepath.Base(r.InputPath) {
		return nil, fmt.Errorf("comment retry requires a restored fresh Surface failure")
	}
	u, err := c.Unit(r.UnitID)
	if err != nil {
		return nil, err
	}
	if u.Adapter == nil || u.Kind != UnitKindPage || r.UnitKind != u.Kind || u.SourcePath != r.SourcePath || u.SourceSHA256 != r.SourceSHA256 {
		return nil, fmt.Errorf("comment retry Unit/source mismatch")
	}
	disk, err := readCompatibilityFile(root, r.SourcePath)
	if err != nil || validateSnapshotSourceIdentity(c, u, disk) != nil {
		return nil, fmt.Errorf("comment retry physical source changed: %v", err)
	}
	policy, _, err := importedPageBoundaryPolicy(root, m, r, v.Attempt, v.RawResponsePath, raw, u.Adapter)
	if err != nil || policy != pageBoundaryCandidateV1 {
		return nil, fmt.Errorf("comment retry requires exact imported Page byte policy: %v", err)
	}
	restored, err := u.Adapter.Restore(string(raw))
	if err != nil {
		return nil, fmt.Errorf("comment retry predecessor must use the ordinary Page inverse: %w", err)
	}
	candidate, err := materializePageBoundaryCandidate(u.Adapter, policy, raw, restored)
	if err != nil {
		return nil, err
	}
	candidate = canonicalizeRetranslationArtifactEOF(candidate)
	if err := validateRetranslationCandidateArtifact(candidate); err != nil {
		return nil, err
	}
	if err := validateTranslationUnitRepresentation(root, c, u, m.Locale, candidate, g); err != nil {
		return nil, err
	}
	rows, gateErr := ValidateTranslationUnitCommentCoverage(root, c, u, m.Locale, candidate)
	var gate *CommentGateError
	if !errors.As(gateErr, &gate) || gate.Reason != teachingCommentCarry || gateErr.Error() != v.Error {
		return nil, fmt.Errorf("comment retry requires exact current teaching-comment carry failure")
	}
	reopen := sealed
	if reopen == nil {
		reopen, err = readCurrentQualityCheckSurfaceReopen(root, c, m.Locale, r.RevisionAuthorizationID)
		if err != nil {
			return nil, err
		}
	}
	if reopen.IntegratedAuthority == nil || reopen.ReplacementContext != nil || reopen.AuthoritySource != "" ||
		reopen.PreviousSnapshotID != r.PreviousSnapshotID || reopen.findingForUnit(r.UnitID) != r.PreviousFinding ||
		reopen.SurfaceReviewPath != r.PreviousReviewPath || reopen.SurfaceReviewSHA256 != r.PreviousReviewSHA256 {
		return nil, fmt.Errorf("comment retry Surface reopen scope mismatch")
	}
	found := false
	for _, item := range reopen.Units {
		if item.UnitID == r.UnitID && item.Replacement == nil && item.Snapshot.SourcePath == r.SourcePath &&
			item.Snapshot.SourceSHA256 == r.SourceSHA256 && item.Snapshot.UnitKind == r.UnitKind {
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("comment retry Unit outside exact Surface reopen")
	}
	pkg, _, _, _, err := translationAuthorizationScope(c)
	if err != nil {
		return nil, err
	}
	var bad []CommentSlotComparison
	for _, row := range rows {
		if row.ReviewRequired {
			bad = append(bad, row)
		}
	}
	if len(bad) == 0 || len(bad) != len(gate.SlotIDs) {
		return nil, fmt.Errorf("comment retry requires exact nonempty teaching-comment scope")
	}
	reopenPath := "data/quality-check-reopens/" + m.Locale + "/" + reopen.ReopenID + ".json"
	disk, err = readCompatibilityFile(root, reopenPath)
	if err != nil {
		return nil, err
	}
	return projectCommentRevisionTransport(g, u, pkg, GlossaryArchiveReference{Path: reopenPath, SHA256: sum(disk)}, bad, candidate)
}

func surfaceCommentRetryFromFiles(root string, c *Catalog, g *Glossary, m *RetranslationBatchManifest, r RetranslationBatchUnit, attempt int, files map[string][]byte) (*normalizedSurfaceCommentRetry, error) {
	return surfaceCommentRetryFromFilesWithReopen(root, c, g, m, r, attempt, files, nil)
}

func surfaceCommentRetryFromFilesWithReopen(root string, c *Catalog, g *Glossary, m *RetranslationBatchManifest, r RetranslationBatchUnit, attempt int, files map[string][]byte, sealed *QualityCheckSurfaceReopen) (*normalizedSurfaceCommentRetry, error) {
	member := commentTransportPath(r)
	if _, ok := files[member]; !ok {
		return nil, nil
	}
	var ctx generationContext
	if err := decodeStrictBundleJSON(files["generation-context.json"], &ctx); err != nil {
		return nil, err
	}
	_, ws1 := files[attemptWhitespaceMember]
	if ctx.CandidateBytePolicy != pageBoundaryCandidateV1 || ctx.FreshSurfaceRetry || ws1 || !ctx.CurrentInputs ||
		ctx.SchemaVersion != GenerationBundleSchemaVersion || ctx.Kind != "go-tour-i18n/generation-context" ||
		ctx.UnitKind != UnitKindPage || ctx.RevisionTransportCapable || ctx.TaskKind != "translation-unit-retry" ||
		ctx.BatchID != m.BatchID || ctx.Locale != m.Locale || ctx.Attempt != attempt || len(ctx.UnitIDs) != 1 || ctx.UnitIDs[0] != r.UnitID {
		return nil, fmt.Errorf("comment retry invocation context mismatch")
	}
	u, err := c.Unit(r.UnitID)
	if err != nil {
		return nil, err
	}
	previous, err := whitespaceValidation(root, u, m, r, files["formal/retry/current-validation.json"])
	if err != nil || previous.Attempt+1 != attempt {
		return nil, fmt.Errorf("comment retry predecessor validation mismatch: %v", err)
	}
	predecessor, err := ordinaryRetryPredecessorInputs(root, m, r, previous)
	if err != nil || len(predecessor) != 2 {
		return nil, fmt.Errorf("comment retry predecessor provenance unavailable: %v", err)
	}
	for _, input := range predecessor {
		if !bytes.Equal(files[input.path], input.data) {
			return nil, fmt.Errorf("comment retry archived predecessor changed: %s", input.path)
		}
	}
	p, err := buildSurfaceCommentRetryWithReopen(root, c, g, m, r, previous, predecessor[0].data, sealed)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(mustJSON(p), files[member]) ||
		!bytes.Equal(canonicalizeRetranslationArtifactEOF([]byte(p.Text)), files[surfaceCommentRetryTemplate(r)]) {
		return nil, fmt.Errorf("comment retry archived projection changed")
	}
	return &normalizedSurfaceCommentRetry{p}, nil
}

func importedSurfaceCommentRetry(root string, c *Catalog, g *Glossary, m *RetranslationBatchManifest, r RetranslationBatchUnit, attempt int, rawPath string, raw []byte) (*normalizedSurfaceCommentRetry, error) {
	if r.RevisionFeedbackSource != "surface_review" || attempt <= 1 {
		return nil, nil
	}
	request := GenerationBundleManifest{TaskKind: "translation-unit-retry", Attempt: attempt, ExpectedOutputs: []GenerationBundleExpectedOutput{{BundlePath: "outputs/" + filepath.Base(r.InputPath)}}}
	dir := filepath.Join(root, "data/retranslation-runs", m.Locale, m.BatchID)
	if _, err := os.Lstat(generationImportReceiptPath(dir, request)); os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	files, _, _, err := whitespaceInvocation(root, m, r, attempt, rawPath, raw)
	if err != nil {
		return nil, err
	}
	return surfaceCommentRetryFromFiles(root, c, g, m, r, attempt, files)
}

func isSurfaceCommentRetryOutput(m GenerationBundleManifest, files map[string][]byte, expected GenerationBundleExpectedOutput) (bool, error) {
	if m.TaskKind != "translation-unit-retry" || !surfaceCommentRetryProjectionPresent(files, filepath.Base(expected.BundlePath)) {
		return false, nil
	}
	var ctx generationContext
	if err := decodeStrictBundleJSON(files["generation-context.json"], &ctx); err != nil {
		return false, err
	}
	return ctx.CandidateBytePolicy == pageBoundaryCandidateV1, nil
}

type surfaceCommentRetryBridgeAdapter interface {
	BridgeSurfaceCommentRetryRevision(ordinaryRaw, previousCandidate, reviewedCandidate, restrictedRaw []byte, transport *CommentRevisionTransport) (TranslationUnitAdapter, []byte, error)
}

func isSurfaceCommentBridgePredecessor(r RetranslationBatchUnit, attempt int, files map[string][]byte) bool {
	return r.RevisionFeedbackSource == "surface_review" && attempt > 1 && files[commentTransportPath(r)] != nil
}

// The archive supplies only the historical inverse. The caller's independent
// QC receipt and current bridge checks authorize a new ordinary revision.
func surfaceCommentBridgeOutput(root string, c *Catalog, g *Glossary, m *RetranslationBatchManifest, r RetranslationBatchUnit, s QualityCheckSnapshotUnit, rawPath string, raw, reviewed []byte, files map[string][]byte, importRef, archiveRef GlossaryArchiveReference, read func(string) ([]byte, error)) (TranslationUnitAdapter, []byte, []byte, error) {
	if !isSurfaceCommentBridgePredecessor(r, s.Attempt, files) || m.BatchID != s.SelectedBatchID ||
		r.UnitID != s.UnitID || r.UnitKind != s.UnitKind || r.SourcePath != s.SourcePath || r.SourceSHA256 != s.SourceSHA256 ||
		m.ArtifactEOF != retranslationArtifactEOFSingleLF || sum(reviewed) != s.CandidateSHA256 {
		return nil, nil, nil, fmt.Errorf("Surface comment bridge Snapshot/attempt/source mismatch")
	}
	if err := sameUnitBridgeRepresentationUnambiguous(files, r); err != nil {
		return nil, nil, nil, err
	}
	if err := validateRetranslationArtifactEOF(raw); err != nil {
		return nil, nil, nil, err
	}
	verified, imported, archived, err := whitespaceInvocation(root, m, r, s.Attempt, rawPath, raw)
	if err != nil || imported != importRef || archived != archiveRef || !bytes.Equal(verified[commentTransportPath(r)], files[commentTransportPath(r)]) {
		return nil, nil, nil, fmt.Errorf("Surface comment bridge import/archive drift: %v", err)
	}
	initial, refs, err := importedFreshSurfaceBundle(root, m)
	if err != nil || initial == nil {
		return nil, nil, nil, fmt.Errorf("Surface comment bridge initial invocation unavailable: %v", err)
	}
	_, original, err := readGenerationBundle(initial)
	if err != nil {
		return nil, nil, nil, err
	}
	// The actual initial import and the exact passed retry both seal the same
	// Surface reopen. The historical projection uses that authorization as
	// evidence, while the selected Unit's comment gate is rebuilt below.
	// Ordinary retry admission still uses the current Reopen reader.
	reopenPath := "data/quality-check-reopens/" + m.Locale + "/" + r.RevisionAuthorizationID + ".json"
	reopenMember := historicalBridgeSurfacePrefix + reopenPath
	reopenBytes, err := read(reopenPath)
	var sealed QualityCheckSurfaceReopen
	if err != nil || !bytes.Equal(reopenBytes, original[reopenMember]) || !bytes.Equal(reopenBytes, verified[reopenMember]) ||
		decodeStrictBundleJSON(reopenBytes, &sealed) != nil || sealed.SchemaVersion != qualityCheckSurfaceReopenSchemaVersion || sealed.EvidenceType != qualityCheckSurfaceReopenEvidenceType || sealed.Locale != m.Locale || sealed.ReopenID != r.RevisionAuthorizationID || sealed.UnitCount < 1 || sealed.UnitCount != len(sealed.Units) {
		return nil, nil, nil, fmt.Errorf("Surface comment bridge archived reopen mismatch")
	}
	if err := verifySealedSurfaceCommentPredecessor(r, &sealed, read); err != nil {
		return nil, nil, nil, err
	}
	p, err := surfaceCommentRetryFromFilesWithReopen(root, c, g, m, r, s.Attempt, verified, &sealed)
	if err != nil || p == nil {
		return nil, nil, nil, fmt.Errorf("Surface comment bridge historical projection unavailable: %v", err)
	}
	if p.Reopen != (GlossaryArchiveReference{Path: reopenPath, SHA256: sum(reopenBytes)}) {
		return nil, nil, nil, fmt.Errorf("Surface comment bridge projected reopen mismatch")
	}
	for _, ref := range append(refs, p.Reopen, imported, archived, GlossaryArchiveReference{Path: r.PreviousReviewPath, SHA256: r.PreviousReviewSHA256}) {
		b, err := read(ref.Path)
		if err != nil || sum(b) != ref.SHA256 {
			return nil, nil, nil, fmt.Errorf("Surface comment bridge dependency drift: %s", ref.Path)
		}
	}
	got, err := p.Restore(string(raw))
	if err != nil || !bytes.Equal(canonicalizeRetranslationArtifactEOF(got), reviewed) {
		return nil, nil, nil, fmt.Errorf("Surface comment bridge restricted restore differs from reviewed candidate: %v", err)
	}
	u, err := c.Unit(r.UnitID)
	if err != nil {
		return nil, nil, nil, err
	}
	factory, ok := u.Adapter.(surfaceCommentRetryBridgeAdapter)
	if !ok {
		return nil, nil, nil, fmt.Errorf("Surface comment bridge requires the source-owned Page byte policy")
	}
	ancestor := verified["formal/retry/predecessor-response.article"]
	before, err := u.Adapter.Restore(string(ancestor))
	if err == nil {
		before, err = materializePageBoundaryCandidate(u.Adapter, pageBoundaryCandidateV1, ancestor, before)
	}
	before = canonicalizeRetranslationArtifactEOF(before)
	if err != nil || sum(before) != p.CandidateSHA256 {
		return nil, nil, nil, fmt.Errorf("Surface comment bridge ordinary ancestor drift: %v", err)
	}
	decoder, template, err := factory.BridgeSurfaceCommentRetryRevision(ancestor, before, reviewed, raw, p.CommentRevisionTransport)
	if err != nil || decoder == nil {
		return nil, nil, nil, fmt.Errorf("Surface comment bridge ordinary source composition unavailable: %v", err)
	}
	return decoder, template, ancestor, nil
}

// Preserve the original immutable language authorities without reconstructing
// the whole former integrated Surface (which included mutable Tour targets,
// source and implementation context). Both imported archives bind the reopen.
func verifySealedSurfaceCommentPredecessor(r RetranslationBatchUnit, reopen *QualityCheckSurfaceReopen, read func(string) ([]byte, error)) error {
	a := reopen.IntegratedAuthority
	if a == nil || a.Locale != reopen.Locale || a.ReviewID != reopen.SurfaceReviewID ||
		a.Receipt != (GlossaryArchiveReference{Path: reopen.SurfaceReviewPath, SHA256: reopen.SurfaceReviewSHA256}) {
		return fmt.Errorf("Surface comment bridge sealed review authority mismatch")
	}
	for _, ref := range []GlossaryArchiveReference{a.Receipt, a.Evidence} {
		b, err := read(ref.Path)
		if err != nil || !validSHA256(ref.SHA256) || sum(b) != ref.SHA256 {
			return fmt.Errorf("Surface comment bridge immutable review evidence drift: %s", ref.Path)
		}
	}
	path := filepath.ToSlash(qualityCheckFinalizationPath("", reopen.Locale, reopen.PreviousSnapshotID))
	b, err := read(path)
	var f QualityCheckFinalization
	if err != nil || reopen.PreviousFinalizationPath != path || sum(b) != reopen.PreviousFinalizationSHA256 || decodeStrictBundleJSON(b, &f) != nil || f.SchemaVersion != QualityCheckFinalizationSchemaVersion || f.EvidenceType != QualityCheckFinalizationEvidenceType || f.Locale != reopen.Locale || f.SnapshotID != reopen.PreviousSnapshotID || f.Rubric != TranslationQualityRubric {
		return fmt.Errorf("Surface comment bridge original finalization drift")
	}
	manifest := filepath.ToSlash(qualityCheckSnapshotManifestPath("", reopen.Locale, f.SnapshotID))
	b, err = read(manifest)
	if err != nil || manifest != f.SnapshotManifestPath || sum(b) != f.SnapshotManifestSHA256 {
		return fmt.Errorf("Surface comment bridge original Snapshot drift")
	}
	var matches int
	for _, u := range reopen.Units {
		if u.UnitID != r.UnitID {
			continue
		}
		for _, accepted := range f.Units {
			if accepted.UnitID == u.UnitID && accepted.Rating == "A" && qualityCheckSnapshotIdentityMatches(accepted.Snapshot, u.Snapshot) {
				matches++
			}
		}
	}
	if matches != 1 {
		return fmt.Errorf("Surface comment bridge original A selection mismatch")
	}
	return nil
}

func frozenSurfaceCommentBridgeOutput(root string, c *Catalog, g *Glossary, locale string, record RetranslationBatchUnit, s QualityCheckSnapshotUnit, binding SameUnitBridgeBinding, files map[string][]byte) (protectedTranslation, error) {
	if record.UnitID != s.UnitID || record.UnitKind != s.UnitKind || record.SourcePath != s.SourcePath || record.SourceSHA256 != s.SourceSHA256 {
		return protectedTranslation{}, fmt.Errorf("frozen Surface comment bridge Unit/source mismatch")
	}
	read := func(path string) ([]byte, error) { return readSnapshotReferencedFile(root, path) }
	e, err := readSnapshotUnitRepositoryEvidence(root, c, locale, s)
	if err != nil {
		return protectedTranslation{}, err
	}
	mb, err := read(binding.OriginalManifest.Path)
	if err != nil || sum(mb) != binding.OriginalManifest.SHA256 || !bytes.Equal(mb, files["formal/manifest.json"]) ||
		e.record.InputSHA256 != record.InputSHA256 || record.InputSHA256 != binding.FormalInputSHA256 ||
		sum(files[binding.TransportMember]) != binding.TransportSHA256 {
		return protectedTranslation{}, fmt.Errorf("frozen Surface comment bridge manifest/input/mapping drift")
	}
	m, err := decodeRetranslationManifest(mb)
	if err != nil {
		return protectedTranslation{}, err
	}
	if m.Locale != locale || e.validation.Attempt != s.Attempt || binding.Raw.Path != "data/retranslation-runs/"+locale+"/"+m.BatchID+"/"+e.validation.RawResponsePath {
		return protectedTranslation{}, fmt.Errorf("frozen Surface comment bridge selected attempt mismatch")
	}
	raw, err := read(binding.Raw.Path)
	if err != nil || sum(raw) != binding.Raw.SHA256 {
		return protectedTranslation{}, fmt.Errorf("frozen Surface comment bridge raw drift")
	}
	decoder, template, ancestor, err := surfaceCommentBridgeOutput(root, c, g, m, e.record, s, e.validation.RawResponsePath, raw, e.candidate, files, binding.Import, binding.Archive, read)
	if err != nil || !bytes.Equal(template, []byte(binding.Template)) || sum(template) != binding.TemplateSHA256 || sum(ancestor) != binding.OrdinaryAncestorSHA256 {
		return protectedTranslation{}, fmt.Errorf("frozen Surface comment bridge reconstruction mismatch: %v", err)
	}
	got, err := decoder.Restore(string(template))
	if err != nil || !bytes.Equal(canonicalizeRetranslationArtifactEOF(got), e.candidate) {
		return protectedTranslation{}, fmt.Errorf("frozen Surface comment bridge ordinary inverse mismatch: %v", err)
	}
	text, tokens, err := decoder.ProtectedInput(g)
	return protectedTranslation{Text: text, Tokens: tokens, Adapter: decoder}, err
}
