package i18n

import (
	"fmt"
	"sort"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

// A same-Unit receipt records surviving ordinary response facts. Zero-valued
// reconciliation/semantic fields mean no replacement occurred; they grant no
// mapping, language approval or permission to replay a missing Generation ZIP.
func buildSameUnitLegacyGenerationProvenance(root string, c *Catalog, o LegacyGenerationProvenanceOptions) (*LegacyGenerationProvenance, error) {
	if o.UnitID != o.CurrentUnitID {
		return nil, fmt.Errorf("ordinary legacy provenance requires the same Unit")
	}
	c, err := SelectCurrentValidationReopenPackage(c, o.ContentPackage)
	if err != nil {
		return nil, err
	}
	_, authority, scope, ordered, err := translationAuthorizationScope(c)
	if err != nil {
		return nil, err
	}
	refs := map[string]LegacyProvenanceDependency{}
	bind := func(path, expected string) ([]byte, error) {
		b, err := readCompatibilityFile(root, path)
		if err != nil {
			return nil, err
		}
		ref := LegacyProvenanceDependency{path, sum(b), int64(len(b))}
		if expected != "" && expected != ref.SHA256 {
			return nil, fmt.Errorf("same-unit legacy dependency SHA mismatch: %s", path)
		}
		if old, ok := refs[path]; ok && old != ref {
			return nil, fmt.Errorf("same-unit legacy dependency changed: %s", path)
		}
		refs[path] = ref
		return b, nil
	}
	for _, unit := range ordered {
		if _, err := bind(unit.SourcePath, unit.SourceSHA256); err != nil {
			return nil, err
		}
	}
	snapshotRef := GlossaryArchiveReference{"data/quality-check-snapshots/" + o.Locale + "/" + o.PreviousSnapshotID + "/manifest.json", o.SnapshotSHA256}
	data, err := bind(snapshotRef.Path, snapshotRef.SHA256)
	if err != nil {
		return nil, err
	}
	var snapshot QualityCheckSnapshotManifest
	if err := contentidentity.StrictJSON(data, &snapshot); err != nil {
		return nil, err
	}
	if snapshot.SchemaVersion != QualityCheckSnapshotSchemaVersion || snapshot.Locale != o.Locale || snapshot.SnapshotID != o.PreviousSnapshotID || (snapshot.ContentPackage != nil && snapshot.ContentPackage.ID != o.ContentPackage) {
		return nil, fmt.Errorf("same-unit legacy historical Snapshot/package mismatch")
	}
	if snapshot.ContentPackage != nil {
		historical, err := HistoricalTranslationPackageCatalog(c, o.ContentPackage, snapshot.ContentPackage.AuthoritySHA256)
		if err != nil {
			return nil, err
		}
		historical, representationRefs, err := snapshotRepresentationEvidenceCatalog(root, historical, o.Locale, &snapshot)
		if err != nil {
			return nil, err
		}
		if err := checkSnapshotPackageBinding(root, historical, &snapshot, false); err != nil {
			return nil, err
		}
		for _, ref := range append(representationRefs, snapshot.ContentPackage.AuthorityReferences...) {
			if _, err := bind(ref.Path, ref.SHA256); err != nil {
				return nil, err
			}
		}
	}
	q, review, err := sameUnitHistoricalAJudgment(root, o.Locale, &snapshot, o.UnitID)
	if err != nil {
		return nil, err
	}
	if q.SelectedBatchID != o.BatchID || q.Attempt != o.Attempt {
		return nil, fmt.Errorf("same-unit legacy historical invocation mismatch")
	}
	qcPath := "data/quality-check-snapshots/" + o.Locale + "/" + snapshot.SnapshotID + "/quality-check-results.json"
	if _, err := bind(qcPath, ""); err != nil {
		return nil, err
	}
	if _, err := readArchivedGlossary(root, o.Locale, snapshot.GlossarySHA256); err != nil {
		return nil, err
	}
	gp, err := glossaryArchivePath(o.Locale, snapshot.GlossarySHA256)
	if err != nil {
		return nil, err
	}
	if _, err := bind(gp, snapshot.GlossarySHA256); err != nil {
		return nil, err
	}
	if err := bindHistoricalGlossaryReview(root, o.Locale, snapshot.GlossarySHA256, review.ReviewerSession, bind); err != nil {
		return nil, err
	}
	e, err := readSnapshotUnitRepositoryEvidence(root, c, o.Locale, q)
	if err != nil {
		return nil, err
	}
	base := "data/retranslation-runs/" + o.Locale + "/" + o.BatchID + "/"
	manifest, err := readRetranslationProcessManifest(e.batchDir, o.Locale, o.BatchID)
	if err != nil {
		return nil, err
	}
	r := e.record
	if manifest.TransportRecovery != nil || r.GenerationOrigin != nil || r.RepresentationBridge != nil || r.RevisionAuthorizationID != "" || (r.RevisionFeedbackSource != "" && r.RevisionFeedbackSource != "quality_check") || (o.TaskKind == "translation-unit-revision") != (r.RevisionFeedbackSource == "quality_check") || r.InputPath != "inputs/"+o.UnitID+".article" {
		return nil, fmt.Errorf("same-unit legacy requires an ordinary Page attempt-1 invocation")
	}
	if err := ensureNoGenerationImportPending(e.batchDir); err != nil {
		return nil, err
	}
	for _, ref := range []GlossaryArchiveReference{{base + "manifest.json", ""}, {base + r.InputPath, r.InputSHA256}, {base + "result.json", ""}, {q.CandidatePath, q.CandidateSHA256}, {q.ValidationPath, q.ValidationSHA256}} {
		if _, err := bind(ref.Path, ref.SHA256); err != nil {
			return nil, err
		}
	}
	importBytes, err := bind(o.ImportReceipt.Path, o.ImportReceipt.SHA256)
	if err != nil {
		return nil, err
	}
	var imported GenerationResultBundleManifest
	if err := contentidentity.StrictJSON(importBytes, &imported); err != nil {
		return nil, err
	}
	if imported.SchemaVersion != GenerationResultBundleSchemaVersion || imported.Kind != "go-tour-i18n/generation-result-bundle" || imported.Locale != o.Locale || imported.BatchID != o.BatchID || imported.TaskKind != o.TaskKind || imported.Attempt != 1 || imported.GenerationBundleSHA256 != o.OriginalBundleSHA256 || !validSHA256(imported.InputIdentitySHA256) || imported.GenerationManifest.BundlePath != "generation-manifest.json" || imported.GenerationManifest.RepositoryPath != "" || !validSHA256(imported.GenerationManifest.SHA256) || imported.GenerationManifest.Size <= 0 || len(imported.Outputs) != manifest.UnitCount {
		return nil, fmt.Errorf("same-unit legacy imported invocation identity mismatch")
	}
	if err := requireFormalGenerationIdentity(imported.Provider, imported.Model, imported.BatchID); err != nil {
		return nil, err
	}
	install := "raw-responses/" + o.UnitID + ".article"
	if e.validation.RawResponsePath != install || e.validation.Attempt != 1 || e.validation.Status != "passed" {
		return nil, fmt.Errorf("same-unit legacy exact passed raw selection required")
	}
	raw, err := bind(base+install, "")
	if err != nil {
		return nil, err
	}
	if err := validateGenerationOutputBytes(raw); err != nil {
		return nil, err
	}
	seen, matched := map[string]bool{}, 0
	output := NewTransportBundleFile("outputs/"+o.UnitID+".article", "", raw)
	for _, out := range imported.Outputs {
		if validateGenerationInstallPath(out.BundlePath) != nil || !strings.HasPrefix(out.BundlePath, "outputs/") || seen[out.BundlePath] || out.RepositoryPath != "" || !validSHA256(out.SHA256) || out.Size <= 0 {
			return nil, fmt.Errorf("same-unit legacy invalid imported output inventory")
		}
		seen[out.BundlePath] = true
		if out == output {
			matched++
		}
	}
	if matched != 1 {
		return nil, fmt.Errorf("same-unit legacy imported raw hash/size mismatch")
	}
	// The existing source-owned inverse proves input/raw/candidate exactly; no
	// current exporter, Protect(candidate), or invented ZIP member is involved.
	if err := verifyAcceptedFrozenInput(root, o.Locale, e.unit, q, e.candidate, snapshot.GlossarySHA256, c); err != nil {
		return nil, err
	}
	input, err := prepareTranslationUnitInput(e.unit, &Glossary{})
	if err != nil {
		return nil, err
	}
	ref := func(path string) GlossaryArchiveReference { return GlossaryArchiveReference{path, refs[path].SHA256} }
	proof := &LegacyGenerationProvenance{Schema: LegacyGenerationProvenanceSchema, Capability: LegacyGenerationProvenanceCapability, ConsumerContract: "historical-response/v1", ProofAlgorithm: "ordinary-same-unit-surviving-import/v1", HistoricalFacts: []string{"import-provider-model-task-batch-attempt", "exact-imported-raw", "formal-source-input", "accepted-candidate-lineage", "independent-historical-A"}, UnknownFacts: []string{"original-generation-manifest-bytes", "original-member-inventory", "original-authority-context-bytes", "original-glossary-bytes", "original-input-member-equality", "original-editable-predecessor-baseline"}, OriginalArchiveUnavailable: true, Options: o, PackageAuthority: authority, PackageScope: scope, Provider: imported.Provider, Model: imported.Model, InputIdentitySHA256: imported.InputIdentitySHA256, GenerationManifest: imported.GenerationManifest, Output: output, InstallPath: install, HistoricalManifest: ref(base + "manifest.json"), HistoricalInput: ref(base + r.InputPath), Raw: refs[base+install], Candidate: ref(q.CandidatePath), Validation: ref(q.ValidationPath), Result: ref(base + "result.json"), Snapshot: snapshotRef, HistoricalSnapshot: snapshotRef, CurrentSource: ref(e.unit.SourcePath), CurrentInputSHA256: sum(canonicalizeRetranslationArtifactEOF([]byte(input.Text)))}
	for _, d := range refs {
		proof.Dependencies = append(proof.Dependencies, d)
	}
	sort.Slice(proof.Dependencies, func(i, j int) bool { return proof.Dependencies[i].Path < proof.Dependencies[j].Path })
	proof.Identity = legacyProvenanceIdentity(*proof)
	proof.AuthorityID = proof.Identity
	if err := verifyLegacyDependencies(root, proof); err != nil {
		return nil, err
	}
	return proof, nil
}

// Read a real A row, never an effective carry or a finalization-created rating.
func sameUnitHistoricalAJudgment(root, locale string, s *QualityCheckSnapshotManifest, id string) (QualityCheckSnapshotUnit, *QualityCheckResults, error) {
	var q QualityCheckSnapshotUnit
	loaded, err := readQualityCheckSnapshot(root, locale, s.SnapshotID, false)
	if err != nil {
		return q, nil, err
	}
	if string(mustJSON(loaded)) != string(mustJSON(s)) {
		return q, nil, fmt.Errorf("same-unit historical Snapshot changed while reading")
	}
	for _, u := range s.Units {
		if u.UnitID == id {
			if q.UnitID != "" {
				return q, nil, fmt.Errorf("duplicate same-unit historical selection")
			}
			q = u
		}
	}
	if q.UnitID == "" || q.UnitKind != UnitKindPage || q.Attempt != 1 || q.RepresentationReconciliation != nil {
		return q, nil, fmt.Errorf("same-unit legacy requires ordinary unreconciled Page attempt 1")
	}
	qc, err := readOriginalQualityCheckResults(root, locale, s)
	if err != nil {
		return q, nil, err
	}
	if qc != nil && qc.Rubric == TranslationQualityRubric {
		for _, row := range qc.Results {
			if row.UnitID == id && row.Rating == "A" {
				return q, qc, nil
			}
		}
	}
	return q, nil, fmt.Errorf("same-unit legacy requires independent historical A in the exact source Snapshot")
}
