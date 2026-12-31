package i18n

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

// ImportedBatchReopenReference returns the single reopen sealed by the initial
// import, if any. It binds evidence for review without replaying the lifecycle
// or requiring an already consumed authorization to be current again.
func ImportedBatchReopenReference(root string, m *RetranslationBatchManifest, manifestSHA, importSHA string) (*GlossaryArchiveReference, error) {
	needed := false
	for _, u := range m.Units {
		needed = needed || isReopenFeedback(u.RevisionFeedbackSource) || u.RevisionAuthorizationID != "" || strings.HasPrefix(u.PreviousReviewPath, "data/quality-check-reopens/")
	}
	if !needed {
		return nil, nil
	}
	id := m.Units[0].RevisionAuthorizationID
	if !ValidReviewID(id) || ValidateLocaleName(m.Locale) != nil || validateBatchID(m.BatchID) != nil {
		return nil, fmt.Errorf("invalid reopen batch identity")
	}
	base := "data/retranslation-runs/" + m.Locale + "/" + m.BatchID + "/"
	inv, err := readSelectedImportedInvocation(root, m.Locale, base+"generation-imports/initial-manifest.json")
	if err != nil {
		return nil, err
	}
	gm := inv.manifest
	if gm.Locale != m.Locale || gm.BatchID != m.BatchID || gm.UnitKind != m.UnitKind || gm.Attempt != 1 ||
		inv.receiptRef.SHA256 != importSHA || sum(inv.files["formal/manifest.json"]) != manifestSHA {
		return nil, fmt.Errorf("reopen batch %s differs from sealed import", m.BatchID)
	}

	// Other reopen sources point PreviousReviewPath at the underlying review
	// or failure. Only the archived authority member identifies the receipt
	// itself across all sources. Never select predecessor dependencies.
	path := filepath.ToSlash(qualityCheckSurfaceReopenPath("", m.Locale, id))
	var member *TransportBundleFile
	for i, f := range gm.Files {
		if f.RepositoryPath != path || !strings.HasPrefix(f.BundlePath, "formal/surface-authority/") {
			continue
		}
		if member != nil {
			return nil, fmt.Errorf("ambiguous sealed reopen %s for batch %s", id, m.BatchID)
		}
		member = &gm.Files[i]
	}
	if member == nil {
		return nil, fmt.Errorf("missing sealed reopen %s for batch %s", id, m.BatchID)
	}
	var r QualityCheckSurfaceReopen
	if err := contentidentity.StrictJSON(inv.files[member.BundlePath], &r); err != nil {
		return nil, err
	}
	ref := GlossaryArchiveReference{Path: path, SHA256: member.SHA256}
	if err := matchImportedReopen(m, &r, ref); err != nil {
		return nil, err
	}
	return &ref, nil
}

func matchImportedReopen(m *RetranslationBatchManifest, r *QualityCheckSurfaceReopen, ref GlossaryArchiveReference) error {
	if r.SchemaVersion != qualityCheckSurfaceReopenSchemaVersion || r.EvidenceType != qualityCheckSurfaceReopenEvidenceType ||
		r.Locale != m.Locale || r.ReopenID != m.Units[0].RevisionAuthorizationID || validateSnapshotID(r.PreviousSnapshotID) != nil ||
		r.UnitCount != len(r.Units) || r.UnitCount != len(m.Units) {
		return fmt.Errorf("invalid reopen identity or scope for batch %s", m.BatchID)
	}
	if a := r.CurrentValidation; a != nil || r.AuthoritySource == CurrentValidationAuthority {
		if a == nil || r.AuthoritySource != CurrentValidationAuthority || a.Identity != currentValidationReopenIdentity(r) ||
			a.Package == "" || (a.Package == tourNativeTranslationPackage) != strings.HasPrefix(m.Units[0].SourcePath, "_content/tour/") {
			return fmt.Errorf("invalid current-validation reopen identity for batch %s", m.BatchID)
		}
	}
	evidence := r.revisionEvidence()
	if r.CurrentValidation != nil && evidence != ref {
		return fmt.Errorf("current-validation reopen digest mismatch")
	}
	// Surface exports can use a different order from the predecessor Snapshot.
	units := make(map[string]QualityCheckSurfaceReopenUnit, len(r.Units))
	for _, u := range r.Units {
		units[u.UnitID] = u
	}
	for i, u := range m.Units {
		old, ok := units[u.UnitID]
		if !ok || u.UnitKind != old.Snapshot.UnitKind || u.RevisionAuthorizationID != r.ReopenID ||
			u.PreviousSnapshotID != r.PreviousSnapshotID || u.RevisionFeedbackSource != r.revisionFeedbackSource() ||
			u.PreviousReviewPath != evidence.Path || u.PreviousReviewSHA256 != evidence.SHA256 || u.PreviousFinding != r.findingForUnit(u.UnitID) {
			return fmt.Errorf("reopen %s does not bind revision unit %s", r.ReopenID, u.UnitID)
		}
		if r.CurrentValidation != nil && (r.Units[i].UnitID != u.UnitID || u.PreviousRating != "A" ||
			u.SourcePath != old.Snapshot.SourcePath || u.SourceSHA256 != old.Snapshot.SourceSHA256) {
			return fmt.Errorf("current-validation reopen predecessor mismatch for %s", u.UnitID)
		}
		delete(units, u.UnitID)
	}
	return nil
}

// This post-import guard has no pre-import/current-Bundle fallback. Initial
// raw responses remain immutable even when a later retry has its own output.
func checkImportedSurfaceOutputHashes(root string, m *RetranslationBatchManifest) error {
	needed := m.ProtectionMode == currentRevisionProtection || qc033InlineWhitespaceBatch(m.Locale, m.BatchID)
	for _, r := range m.Units {
		needed = needed || (r.RevisionFeedbackSource == "surface_review" && hasSurfaceTransport(root, m.Locale, r.RevisionAuthorizationID))
	}
	if !needed {
		return nil
	}
	_, err := readImportedBatchInvocation(root, m)
	return err
}

// The initial imported response is an immutable complete batch invocation.
// Current editors and existing Surface readers share its exact output audit.
func readImportedBatchInvocation(root string, m *RetranslationBatchManifest) (*selectedImportedInvocation, error) {
	base := "data/retranslation-runs/" + m.Locale + "/" + m.BatchID
	invocation, err := readSelectedImportedInvocation(root, m.Locale, base+"/generation-imports/initial-manifest.json")
	if err != nil {
		return nil, fmt.Errorf("revision process requires sealed import: %w", err)
	}
	gm := invocation.manifest
	if gm.Locale != m.Locale || gm.BatchID != m.BatchID || gm.Attempt != 1 || gm.TaskKind != "translation-unit-revision" || len(gm.ExpectedOutputs) != m.UnitCount {
		return nil, fmt.Errorf("revision initial import batch/attempt mismatch")
	}
	manifest, err := readSnapshotReferencedFile(root, base+"/manifest.json")
	if err != nil || !bytes.Equal(manifest, invocation.files["formal/manifest.json"]) {
		return nil, fmt.Errorf("revision initial import manifest mismatch")
	}
	outputs := map[string]TransportBundleFile{}
	for _, o := range invocation.receipt.Outputs {
		if _, ok := outputs[o.BundlePath]; ok {
			return nil, fmt.Errorf("duplicate revision imported output")
		}
		outputs[o.BundlePath] = o
	}
	for _, expected := range gm.ExpectedOutputs {
		if err := validateGenerationInstallPath(expected.InstallPath); err != nil {
			return nil, err
		}
		raw, err := readSnapshotReferencedFile(root, base+"/"+expected.InstallPath)
		if err != nil || outputs[expected.BundlePath] != NewTransportBundleFile(expected.BundlePath, "", raw) {
			return nil, fmt.Errorf("revision imported raw output provenance mismatch: %s", expected.UnitID)
		}
	}
	return invocation, nil
}
