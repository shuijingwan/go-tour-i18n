package i18n

import (
	"bytes"
	"fmt"
)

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
