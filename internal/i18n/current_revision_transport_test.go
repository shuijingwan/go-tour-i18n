package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCurrentRevisionPriorExportRequiresExactCapabilityTransition(t *testing.T) {
	root, c, _ := makeRetranslationReviewBatchFixture(t, 2, "qc-001")
	ids := []string{"lesson/1", "lesson/2"}
	recordQualityCheckRatings(t, root, c, "qc-001", "", "C", ids)
	x, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: "zh-CN", UnitIDs: ids, UnitKind: UnitKindPage, AllowReexport: true, PreviousSnapshotID: "qc-001"})
	if err != nil {
		t.Fatal(err)
	}
	old := readRetranslationManifest(t, root, x.BatchID)
	proposed := old
	proposed.ProtectionMode = currentRevisionProtection
	proposed.BatchID = "codex-zh-CN-099"
	prior := map[string]*RetranslationBatchManifest{x.BatchID: &old}
	proved := map[string]bool{ids[0]: true}
	if err := verifyCurrentRevisionPriorExports(root, &proposed, prior, proved); err != nil {
		t.Fatal(err)
	}
	if err := verifyCurrentRevisionPriorExports(root, &proposed, prior, nil); err == nil {
		t.Fatal("duplicate ordinary export accepted without capability transition")
	}
	partial := proposed
	partial.Units = partial.Units[:1]
	if err := verifyCurrentRevisionPriorExports(root, &partial, prior, proved); err == nil {
		t.Fatal("partial prior scope accepted")
	}
	forged := proposed
	forged.Units = append([]RetranslationBatchUnit(nil), proposed.Units...)
	forged.Units[0].PreviousFinding = "different fixture finding"
	if err := verifyCurrentRevisionPriorExports(root, &forged, prior, proved); err == nil {
		t.Fatal("different QC finding accepted")
	}
	dir := filepath.Join(root, x.BatchPath)
	if err := os.Mkdir(filepath.Join(dir, "raw-responses"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := verifyCurrentRevisionPriorExports(root, &proposed, prior, proved); err == nil {
		t.Fatal("partial mutation accepted")
	}
	if err := os.Remove(filepath.Join(dir, "raw-responses")); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(dir, "manifest.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, []byte("{"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := verifyCurrentRevisionPriorExports(root, &proposed, prior, proved); err == nil {
		t.Fatal("damaged historical manifest accepted")
	}
	if err := os.WriteFile(manifestPath, data, 0644); err != nil {
		t.Fatal(err)
	}
	// New current export cannot supersede another current export.
	old.ProtectionMode = currentRevisionProtection
	if err := verifyCurrentRevisionPriorExports(root, &proposed, prior, proved); err == nil {
		t.Fatal("duplicate current revision accepted")
	}
}

func TestCurrentRevisionConsumesStrictLegacyInverse(t *testing.T) {
	root, c, _ := makeRetranslationReviewBatchFixture(t, 1, "qc-manual")
	s, err := readQualityCheckSnapshotForReview(root, "zh-CN", "qc-manual", c)
	if err != nil {
		t.Fatal(err)
	}
	row := s.Units[0]
	e, err := readSnapshotUnitRepositoryEvidence(root, c, "zh-CN", row)
	if err != nil {
		t.Fatal(err)
	}
	g, err := LoadGlossary(root, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	read := func(path string) ([]byte, error) { return readSnapshotReferencedFile(root, path) }
	absent := map[string]bool{}
	p, raw, _, err := currentRevisionOrigin(root, c, g, "zh-CN", e.record, row, e, read, read, nil, absent)
	if err != nil {
		t.Fatal(err)
	}
	got, failures := p.restore(string(raw))
	if len(failures) != 0 || !bytes.Equal(canonicalizeRetranslationArtifactEOF([]byte(got)), e.candidate) || len(absent) != 1 {
		t.Fatal("legacy exact original inverse did not bind", failures, absent)
	}
	path := selectedInvocationReceiptPath(e.batchDir, e.record, row.Attempt)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	// A present receipt is an imported invocation. Its missing archive must
	// fail closed even if the raw would otherwise restore with the old codec.
	if err := os.WriteFile(path, mustJSON(GenerationResultBundleManifest{GenerationBundleSHA256: strings.Repeat("a", 64)}), 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := currentRevisionOrigin(root, c, g, "zh-CN", e.record, row, e, read, read, nil, nil); err == nil {
		t.Fatal("missing imported archive accepted as a manual invocation")
	}
}
