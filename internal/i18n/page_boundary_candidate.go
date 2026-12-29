package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const pageBoundaryCandidateV1 = "page-boundary-ascii-space/v1"

type pageBoundaryCandidateNormalizer interface {
	NormalizePageBoundaryCandidate(raw, restored []byte) ([]byte, error)
}

type pageBoundaryEditableWhitespaceProver interface {
	ProveEditablePageBoundaryWhitespace(raw, restored, normalized []byte) error
}

// Apply after the ordinary inverse and before the independently selected EOF
// policy. The ordinary inverse stays byte-exact for historical invocations.
func materializePageBoundaryCandidate(adapter TranslationUnitAdapter, policy string, raw, restored []byte) ([]byte, error) {
	if policy == "" {
		return restored, nil
	}
	a, ok := adapter.(pageBoundaryCandidateNormalizer)
	if policy != pageBoundaryCandidateV1 || !ok {
		return nil, fmt.Errorf("unsupported Page candidate byte contract %q", policy)
	}
	return a.NormalizePageBoundaryCandidate(raw, restored)
}

func initialPageBoundaryUnit(r RetranslationBatchUnit, adapter TranslationUnitAdapter) bool {
	if r.UnitKind != UnitKindPage || r.RevisionFeedbackSource != "" || r.ReexportReason != "" || r.RepresentationBridge != nil || r.GenerationOrigin != nil {
		return false
	}
	a, ok := adapter.(interface{ HasPageBoundarySpace() bool })
	return ok && a.HasPageBoundarySpace()
}

// A mixed batch has one context. Only the proved source Pages use its
// policy. Legacy imports without a marker retain the byte-exact inverse.
func initialPageBoundaryPolicy(m *RetranslationBatchManifest, r RetranslationBatchUnit, gm GenerationBundleManifest, files map[string][]byte) (string, error) {
	var ctx generationContext
	if err := decodeStrictBundleJSON(files["generation-context.json"], &ctx); err != nil || ctx.CandidateBytePolicy == "" {
		return "", err
	}
	task := "translation-unit-initial"
	if gm.Attempt > 1 {
		task = "translation-unit-retry"
		if len(gm.ExpectedOutputs) != 1 || gm.ExpectedOutputs[0].UnitID != r.UnitID {
			return "", fmt.Errorf("initial Page boundary retry scope mismatch")
		}
	}
	if m.TransportRecovery != nil || m.ArtifactEOF != retranslationArtifactEOFSingleLF || m.ProtectionMode != "default" ||
		ctx.CandidateBytePolicy != pageBoundaryCandidateV1 || !ctx.CurrentInputs || ctx.FreshSurfaceRetry || ctx.RevisionTransportCapable ||
		ctx.Kind != "go-tour-i18n/generation-context" || ctx.SchemaVersion != GenerationBundleSchemaVersion ||
		ctx.BatchID != m.BatchID || ctx.BatchID != gm.BatchID || ctx.Locale != m.Locale || ctx.Locale != gm.Locale ||
		ctx.Attempt != gm.Attempt || ctx.UnitKind != UnitKindPage || ctx.UnitKind != gm.UnitKind || ctx.TaskKind != task || gm.TaskKind != task ||
		!slices.Contains(ctx.UnitIDs, r.UnitID) || files[attemptWhitespaceMember] != nil || files[commentTransportPath(r)] != nil ||
		files[qcPageBoundaryPredecessorMember(r.UnitID)] != nil || files["formal/representation-lineage/"+r.UnitID+".json"] != nil ||
		files["authority/internal/i18n/page_boundary_candidate.go"] == nil || files["authority/internal/sitecontent/page_boundary_candidate.go"] == nil {
		return "", fmt.Errorf("initial Page boundary invocation mismatch: %s", r.UnitID)
	}
	return ctx.CandidateBytePolicy, nil
}

func importedPageBoundaryPolicy(root string, m *RetranslationBatchManifest, r RetranslationBatchUnit, attempt int, rawPath string, raw []byte, adapter TranslationUnitAdapter) (string, string, error) {
	initial := initialPageBoundaryUnit(r, adapter)
	ordinaryQC := r.RevisionFeedbackSource == "quality_check"
	if r.UnitKind != UnitKindPage || (!initial && !ordinaryQC && (attempt <= 1 || r.RevisionFeedbackSource != "surface_review")) {
		return "", "", nil
	}
	dir := filepath.Join(root, "data/retranslation-runs", m.Locale, m.BatchID)
	if _, err := os.Lstat(pageBoundaryImportReceiptPath(dir, r, attempt)); os.IsNotExist(err) {
		return "", "", nil // Preserve the genuine legacy/manual path.
	} else if err != nil {
		return "", "", err
	}
	files, receipt, archive, err := whitespaceInvocation(root, m, r, attempt, rawPath, raw)
	if err != nil {
		return "", "", err
	}
	var ctx generationContext
	if err := decodeStrictBundleJSON(files["generation-context.json"], &ctx); err != nil {
		return "", "", err
	}
	if ordinaryQC || initial {
		var gm GenerationBundleManifest
		if err := decodeStrictBundleJSON(files["manifest.json"], &gm); err != nil {
			return "", "", err
		}
		var policy string
		if initial {
			policy, err = initialPageBoundaryPolicy(m, r, gm, files)
		} else {
			policy, err = qcPageBoundaryPolicy(root, m, r, gm, files)
		}
		if err != nil || policy == "" {
			return "", "", err
		}
		return policy, receipt.SHA256 + "/" + archive.SHA256, nil
	}
	if ctx.CandidateBytePolicy == "" {
		return "", "", nil
	}
	_, ws1 := files[attemptWhitespaceMember]
	if ctx.CandidateBytePolicy != pageBoundaryCandidateV1 || ctx.FreshSurfaceRetry || ws1 || !ctx.CurrentInputs ||
		ctx.SchemaVersion != GenerationBundleSchemaVersion || ctx.Kind != "go-tour-i18n/generation-context" || ctx.RevisionTransportCapable ||
		ctx.TaskKind != "translation-unit-retry" || ctx.Locale != m.Locale || ctx.BatchID != m.BatchID || ctx.Attempt != attempt ||
		ctx.UnitKind != UnitKindPage || len(ctx.UnitIDs) != 1 || ctx.UnitIDs[0] != r.UnitID || m.ArtifactEOF != retranslationArtifactEOFSingleLF {
		return "", "", fmt.Errorf("Page candidate byte contract invocation mismatch")
	}
	fresh, _, err := importedFreshSurfaceBundle(root, m)
	if err != nil || fresh == nil {
		return "", "", fmt.Errorf("Page candidate byte contract requires exact fresh Surface origin: %v", err)
	}
	return ctx.CandidateBytePolicy, receipt.SHA256 + "/" + archive.SHA256, nil
}

const qcPageBoundaryPredecessorPrefix = "formal/page-boundary-predecessors/"

func qcPageBoundaryPredecessorMember(unitID string) string {
	return qcPageBoundaryPredecessorPrefix + unitID + ".json"
}

func pageBoundaryImportReceiptPath(dir string, r RetranslationBatchUnit, attempt int) string {
	request := GenerationBundleManifest{Attempt: attempt}
	if attempt > 1 {
		request.TaskKind = "translation-unit-retry"
		request.ExpectedOutputs = []GenerationBundleExpectedOutput{{BundlePath: "outputs/" + filepath.Base(r.InputPath)}}
	}
	return generationImportReceiptPath(dir, request)
}

func decodePageBoundaryPredecessorImport(b []byte) (GenerationResultBundleManifest, error) {
	var prior GenerationResultBundleManifest
	if err := decodeStrictBundleJSON(b, &prior); err != nil {
		return prior, err
	}
	canonical, err := json.MarshalIndent(prior, "", "  ")
	if err != nil || !bytes.Equal(b, append(canonical, '\n')) {
		return prior, fmt.Errorf("non-canonical QC Page boundary predecessor import")
	}
	return prior, nil
}

// The canonical exporter binds the selected predecessor import as a normal
// Bundle input. Read it through the current invocation's verified inventory.
func qcPageBoundaryPolicy(root string, m *RetranslationBatchManifest, r RetranslationBatchUnit, gm GenerationBundleManifest, files map[string][]byte) (string, error) {
	member := qcPageBoundaryPredecessorMember(r.UnitID)
	b, ok := files[member]
	if !ok {
		return "", nil
	}
	var ctx generationContext
	if err := decodeStrictBundleJSON(files["generation-context.json"], &ctx); err != nil {
		return "", err
	}
	if r.RevisionFeedbackSource != "quality_check" || r.UnitKind != UnitKindPage || r.RepresentationBridge != nil || r.GenerationOrigin != nil ||
		m.TransportRecovery != nil || m.ArtifactEOF != retranslationArtifactEOFSingleLF ||
		ctx.CandidateBytePolicy != pageBoundaryCandidateV1 || !ctx.CurrentInputs || ctx.FreshSurfaceRetry || ctx.RevisionTransportCapable ||
		ctx.Kind != "go-tour-i18n/generation-context" || ctx.SchemaVersion != GenerationBundleSchemaVersion ||
		ctx.BatchID != m.BatchID || ctx.BatchID != gm.BatchID || ctx.Locale != m.Locale || ctx.Locale != gm.Locale ||
		ctx.Attempt != gm.Attempt || ctx.UnitKind != UnitKindPage || ctx.UnitKind != gm.UnitKind || ctx.TaskKind != gm.TaskKind ||
		(gm.TaskKind != "translation-unit-revision" && gm.TaskKind != "translation-unit-retry") {
		return "", fmt.Errorf("ordinary QC Page boundary invocation mismatch: %s", r.UnitID)
	}
	// A retry retains the original batch inputs. Only its expected output
	// may consume the policy, and it may not combine with another decoder.
	if gm.TaskKind == "translation-unit-retry" {
		if len(gm.ExpectedOutputs) != 1 {
			return "", fmt.Errorf("ordinary QC Page boundary retry requires one output")
		}
		if gm.ExpectedOutputs[0].UnitID != r.UnitID {
			return "", nil
		}
	}
	if !slices.Contains(ctx.UnitIDs, r.UnitID) {
		return "", fmt.Errorf("ordinary QC Page boundary Unit outside context: %s", r.UnitID)
	}
	if files[attemptWhitespaceMember] != nil || files[commentTransportPath(r)] != nil || files["formal/representation-lineage/"+r.UnitID+".json"] != nil {
		return "", fmt.Errorf("ordinary QC Page boundary policy requires the ordinary decoder: %s", r.UnitID)
	}
	prior, err := decodePageBoundaryPredecessorImport(b)
	if err != nil || prior.Locale != m.Locale || !validSHA256(prior.GenerationBundleSHA256) || validateBatchID(prior.BatchID) != nil {
		return "", fmt.Errorf("invalid QC Page boundary predecessor import: %s", r.UnitID)
	}
	var snapshot QualityCheckSnapshotManifest
	base := "formal/predecessors/" + r.PreviousSnapshotID + "/"
	if err := decodeStrictBundleJSON(files[base+"manifest.json"], &snapshot); err != nil || snapshot.SnapshotID != r.PreviousSnapshotID || snapshot.Locale != m.Locale {
		return "", fmt.Errorf("invalid QC Page boundary predecessor Snapshot: %s", r.UnitID)
	}
	name := filepath.Base(r.InputPath)
	var selected bool
	for _, u := range snapshot.Units {
		if u.UnitID == r.UnitID && u.UnitKind == r.UnitKind && u.SourcePath == r.SourcePath && u.SourceSHA256 == r.SourceSHA256 &&
			u.SelectedBatchID == prior.BatchID && u.Attempt == prior.Attempt &&
			u.CandidateSHA256 == sum(files["formal/candidates/"+name]) && u.ValidationSHA256 == sum(files[base+"validation/"+name+".json"]) {
			selected = true
			break
		}
	}
	if !selected {
		return "", fmt.Errorf("ordinary QC Page boundary predecessor selection changed: %s", r.UnitID)
	}
	template := NewTransportBundleFile("outputs/"+name, "", files["formal/protected-candidates/"+name])
	matched := false
	for _, out := range prior.Outputs {
		if out == template {
			matched = true
			break
		}
	}
	if !matched {
		return "", fmt.Errorf("ordinary QC Page boundary raw template differs from predecessor import: %s", r.UnitID)
	}
	dir := filepath.Join("data/retranslation-runs", prior.Locale, prior.BatchID)
	receiptPath := filepath.ToSlash(pageBoundaryImportReceiptPath(dir, r, prior.Attempt))
	for _, f := range gm.Files {
		if f.BundlePath != member {
			continue
		}
		if f != NewTransportBundleFile(member, receiptPath, b) {
			break
		}
		if _, err := readCompatibilityReference(root, GlossaryArchiveReference{Path: f.RepositoryPath, SHA256: f.SHA256}); err != nil {
			return "", err
		}
		oldArchive, err := readCompatibilityReference(root, GlossaryArchiveReference{Path: importedGenerationArchive(m.Locale, prior.GenerationBundleSHA256), SHA256: prior.GenerationBundleSHA256})
		if err != nil {
			return "", err
		}
		oldManifest, oldFiles, err := readGenerationBundle(oldArchive)
		if err != nil {
			return "", err
		}
		if err := checkImportedGenerationIdentity(prior, oldManifest, oldArchive, oldFiles); err != nil {
			return "", err
		}
		var oldContext generationContext
		if err := decodeStrictBundleJSON(oldFiles["generation-context.json"], &oldContext); err != nil || oldContext.CandidateBytePolicy != pageBoundaryCandidateV1 ||
			!slices.Contains(oldContext.UnitIDs, r.UnitID) || oldContext.FreshSurfaceRetry || oldContext.RevisionTransportCapable ||
			oldFiles[attemptWhitespaceMember] != nil || oldFiles[commentTransportPath(r)] != nil {
			return "", fmt.Errorf("ordinary QC predecessor lacks its original Page boundary policy: %s", r.UnitID)
		}
		if oldFiles[member] == nil {
			var oldBatch RetranslationBatchManifest
			if err := decodeStrictBundleJSON(oldFiles["formal/manifest.json"], &oldBatch); err != nil ||
				oldBatch.Locale != prior.Locale || oldBatch.BatchID != prior.BatchID {
				return "", fmt.Errorf("ordinary QC predecessor Page boundary batch changed: %s", r.UnitID)
			}
			for _, u := range oldBatch.Units {
				if u.UnitID == r.UnitID && u.UnitKind == r.UnitKind && u.SourcePath == r.SourcePath && u.SourceSHA256 == r.SourceSHA256 &&
					u.InputSHA256 == r.InputSHA256 && u.RevisionFeedbackSource == "" && u.ReexportReason == "" && u.RepresentationBridge == nil && u.GenerationOrigin == nil {
					return initialPageBoundaryPolicy(&oldBatch, u, oldManifest, oldFiles)
				}
			}
			if oldManifest.TaskKind != "translation-unit-retry" || len(oldManifest.ExpectedOutputs) != 1 || oldManifest.ExpectedOutputs[0].UnitID != r.UnitID ||
				!slices.ContainsFunc(oldBatch.Units, func(u RetranslationBatchUnit) bool {
					return u.UnitID == r.UnitID && u.RevisionFeedbackSource == "surface_review"
				}) {
				return "", fmt.Errorf("ordinary QC predecessor Page boundary scope changed: %s", r.UnitID)
			}
			if fresh, _, err := importedFreshSurfaceBundle(root, &oldBatch); err != nil || fresh == nil {
				return "", fmt.Errorf("ordinary QC Page boundary policy requires exact predecessor origin: %v", err)
			}
		}
		return ctx.CandidateBytePolicy, nil
	}
	return "", fmt.Errorf("ordinary QC Page boundary policy lacks exact predecessor import: %s", r.UnitID)
}

// The caller has already verified the QC finding and performed a strict
// Restore. Only an exact policy from the selected imported attempt can
// authorize a normalized ordinary template.
func prepareQCPageBoundaryPredecessor(root string, r RetranslationBatchUnit, batch *RetranslationBatchManifest, e *snapshotUnitRepositoryEvidence, p protectedTranslation, raw, restored []byte) (*generationBundleInput, func() error, error) {
	if r.RevisionFeedbackSource != "quality_check" || r.UnitKind != UnitKindPage || r.RepresentationBridge != nil ||
		r.GenerationOrigin != nil || e.machine != nil || batch.ArtifactEOF != retranslationArtifactEOFSingleLF {
		return nil, nil, nil
	}
	v := e.validation
	policy, identity, err := importedPageBoundaryPolicy(root, batch, e.record, v.Attempt, v.RawResponsePath, raw, p.Adapter)
	if err != nil || policy == "" {
		return nil, nil, err
	}
	candidate, err := materializePageBoundaryCandidate(p.Adapter, policy, raw, restored)
	if err != nil {
		return nil, nil, err
	}
	if !bytes.Equal(canonicalizeRetranslationArtifactEOF(candidate), e.candidate) {
		return nil, nil, fmt.Errorf("%s: normalized predecessor does not restore to Snapshot candidate", r.UnitID)
	}
	if e.record.UnitID != r.UnitID || e.record.SourcePath != r.SourcePath || e.record.SourceSHA256 != r.SourceSHA256 ||
		e.record.InputSHA256 != r.InputSHA256 || e.record.ProtectedTokenCount != r.ProtectedTokenCount ||
		r.InputSHA256 != sum(canonicalizeRetranslationArtifactEOF([]byte(p.Text))) || len(p.Tokens) != r.ProtectedTokenCount ||
		v.CandidateSHA256 != sum(e.candidate) {
		return nil, nil, fmt.Errorf("%s: ordinary QC Page boundary source/input/validation binding changed", r.UnitID)
	}
	if err := validateRetranslationCandidateArtifact(e.candidate); err != nil {
		return nil, nil, err
	}
	dir := filepath.Join("data/retranslation-runs", batch.Locale, batch.BatchID)
	path := filepath.ToSlash(pageBoundaryImportReceiptPath(dir, e.record, v.Attempt))
	b, err := readCompatibilityFile(root, path)
	receiptSHA, _, _ := strings.Cut(identity, "/")
	if err != nil || sum(b) != receiptSHA {
		return nil, nil, fmt.Errorf("%s: ordinary QC Page boundary receipt changed: %v", r.UnitID, err)
	}
	if _, err := decodePageBoundaryPredecessorImport(b); err != nil {
		return nil, nil, err
	}
	check := func() error {
		got, fresh, err := importedPageBoundaryPolicy(root, batch, e.record, v.Attempt, v.RawResponsePath, raw, p.Adapter)
		if err != nil || got != policy || fresh != identity {
			return fmt.Errorf("%s: ordinary QC Page boundary predecessor changed: %v", r.UnitID, err)
		}
		return nil
	}
	return &generationBundleInput{qcPageBoundaryPredecessorMember(r.UnitID), path, b}, check, nil
}

// Adopt the contract only if the current imported failure can be reproduced,
// then prove the exact source-owned deletion independently of the error text.
func preparePageBoundaryRetry(root string, m *RetranslationBatchManifest, r RetranslationBatchUnit, unit *TranslationUnit, v *RetranslationValidation) (string, error) {
	if r.UnitKind != UnitKindPage || m.ArtifactEOF != retranslationArtifactEOFSingleLF ||
		v.Status != "validation_failed" || v.CandidatePath != "candidates/"+filepath.Base(r.InputPath) {
		return "", nil
	}
	a, ok := unit.Adapter.(pageBoundaryCandidateNormalizer)
	if !ok {
		return "", nil
	}
	base := "data/retranslation-runs/" + m.Locale + "/" + m.BatchID + "/"
	raw, err := readCompatibilityFile(root, base+v.RawResponsePath)
	if err != nil {
		return "", err
	}
	old, _, err := importedPageBoundaryPolicy(root, m, r, v.Attempt, v.RawResponsePath, raw, unit.Adapter)
	if err != nil {
		return "", err
	}
	restored, err := unit.Adapter.Restore(string(raw))
	if err != nil {
		if old != "" {
			return "", err
		}
		return "", nil
	}
	normalized, err := a.NormalizePageBoundaryCandidate(raw, restored)
	if err != nil {
		return "", err
	}
	if bytes.Equal(restored, normalized) && old == "" {
		return "", nil
	}
	if _, _, _, err := whitespaceInvocation(root, m, r, v.Attempt, v.RawResponsePath, raw); err != nil {
		return "", err
	}
	want := restored
	if old != "" {
		want = normalized
	}
	saved, err := readCompatibilityFile(root, base+v.CandidatePath)
	if err != nil || !bytes.Equal(canonicalizeRetranslationArtifactEOF(want), saved) {
		return "", fmt.Errorf("Page candidate byte contract previous candidate mismatch: %v", err)
	}
	if err := validateRetranslationCandidateArtifact(canonicalizeRetranslationArtifactEOF(normalized)); err != nil {
		if old == "" {
			return "", nil // Initial adoption still requires complete whitespace hygiene.
		}
		prover, ok := unit.Adapter.(pageBoundaryEditableWhitespaceProver)
		if !ok {
			return "", fmt.Errorf("Page candidate byte contract continuation requires editable whitespace proof: %w", err)
		}
		if err := prover.ProveEditablePageBoundaryWhitespace(raw, restored, normalized); err != nil {
			return "", fmt.Errorf("Page candidate byte contract continuation: %w", err)
		}
	}
	return pageBoundaryCandidateV1, nil
}

// Reconstruct a selected attempt with the byte contract bound to its import.
// The caller still owns source, candidate, result, validation and QC checks.
func materializeImportedPageCandidate(root string, m *RetranslationBatchManifest, record RetranslationBatchUnit, v *RetranslationValidation, adapter TranslationUnitAdapter, raw, restored []byte) ([]byte, error) {
	policy, _, err := importedPageBoundaryPolicy(root, m, record, v.Attempt, v.RawResponsePath, raw, adapter)
	if err != nil {
		return nil, err
	}
	candidate, err := materializePageBoundaryCandidate(adapter, policy, raw, restored)
	if err != nil || policy == "" {
		return candidate, err
	}
	return candidate, validateRetranslationCandidateArtifact(candidate)
}
