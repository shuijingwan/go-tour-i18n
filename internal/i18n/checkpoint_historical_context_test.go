package i18n

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

func TestCheckpointFlatHistoricalContext(t *testing.T) {
	root, c, _, snapshot := checkpointFixture(t)
	p, err := VerifyHistoricalQualityCheckFinalization(root, "zh-CN", snapshot, c)
	if err != nil {
		t.Fatal(err)
	}
	path := "data/synthetic-representation/current.json"
	frozen := []byte("sealed pointer bytes\n")
	ref := GlossaryArchiveReference{Path: path, SHA256: sum(frozen)}
	writeSnapshotSource(t, root, path, frozen)
	p.References = append(p.References, ref)
	if err := checkFlatHistoricalIntegrity(root, c, p); err != nil {
		t.Fatal(err)
	}
	writeSnapshotSource(t, root, path, []byte("current successor pointer bytes\n"))
	if err := checkFlatHistoricalIntegrity(root, c, p); err == nil {
		t.Fatal("changed pointer accepted without historical proof")
	}
	c.HistoricalContextReader = func(_ string, locale string, want GlossaryArchiveReference) ([]byte, error) {
		if locale != "zh-CN" || want != ref {
			return nil, fmt.Errorf("not the sealed representation context")
		}
		return frozen, nil // Exact lifecycle proof is tested in sitecontent.
	}
	if err := checkFlatHistoricalIntegrity(root, c, p); err != nil {
		t.Fatal("flat checkpoint did not consume the historical context reader", err)
	}
	if got, err := ReadHistoricalTranslationReference(root, c, p, ref); err != nil || string(got) != string(frozen) {
		t.Fatal("verified historical reference lost its frozen bytes", err)
	}
	outside := ref
	outside.SHA256 = sum([]byte("current successor pointer bytes\n"))
	if _, err := ReadHistoricalTranslationReference(root, c, p, outside); err == nil {
		t.Fatal("current bytes accepted as an unsealed historical reference")
	}
	// This exception cannot hide corrupt original independent Reviewer proof.
	qc := p.Finalization.QCResults[0].Path
	original, err := readCompatibilityFile(root, qc)
	if err != nil {
		t.Fatal(err)
	}
	writeSnapshotSource(t, root, qc, []byte("corrupt independent Reviewer evidence"))
	if err := checkFlatHistoricalIntegrity(root, c, p); err == nil {
		t.Fatal("historical context reader hid corrupt Reviewer evidence")
	}
	writeSnapshotSource(t, root, qc, original)
	c.HistoricalContextReader = func(string, string, GlossaryArchiveReference) ([]byte, error) {
		return []byte("current successor pointer bytes\n"), nil
	}
	if err := checkFlatHistoricalIntegrity(root, c, p); err == nil {
		t.Fatal("current bytes substituted for sealed pointer SHA")
	}
}

func TestCheckpointFlatHistoricalSharedOriginStaysExact(t *testing.T) {
	root, c, _, snapshot := checkpointFixture(t)
	p, err := VerifyHistoricalQualityCheckFinalization(root, "zh-CN", snapshot, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Finalization.Units) < 2 || p.Finalization.Units[0].SourceSnapshotID != snapshot || p.Finalization.Units[1].SourceSnapshotID != snapshot {
		t.Fatal("fixture must use the same origin for multiple Reviewer judgments")
	}
	if err := checkFlatHistoricalIntegrity(root, c, p); err != nil {
		t.Fatal(err)
	}
	t.Run("per-unit-reviewer-glossary", func(t *testing.T) {
		wrong := *p
		wrong.ReviewerGlossaries = append([]string(nil), p.ReviewerGlossaries...)
		wrong.ReviewerGlossaries[1] = sum([]byte("another Reviewer glossary"))
		if err := checkFlatHistoricalIntegrity(root, c, &wrong); err == nil || !strings.Contains(err.Error(), "checkpoint original Reviewer glossary mismatch") {
			t.Fatal("shared origin concealed a per-Unit mismatch", err)
		}
	})
	t.Run("origin-sha-rebound", func(t *testing.T) {
		path := p.Finalization.SnapshotManifestPath
		before, err := readCompatibilityFile(root, path)
		if err != nil {
			t.Fatal(err)
		}
		defer writeSnapshotSource(t, root, path, before)
		// A generic historical context reader must not substitute bytes for an
		// immutable origin manifest whose physical content changed.
		owner := *c
		fallbackCalled := false
		owner.HistoricalContextReader = func(_ string, _ string, ref GlossaryArchiveReference) ([]byte, error) {
			if ref.Path != path || ref.SHA256 != sum(before) {
				return nil, fmt.Errorf("unrelated historical context")
			}
			fallbackCalled = true
			return before, nil
		}
		writeSnapshotSource(t, root, path, append(append([]byte(nil), before...), '\n'))
		if err := checkFlatHistoricalIntegrity(root, &owner, p); err == nil || !strings.Contains(err.Error(), path) {
			t.Fatal("accepted changed origin manifest with an unchanged glossary", err)
		}
		if fallbackCalled {
			t.Fatal("immutable manifest reached the historical context reader")
		}
	})
	t.Run("origin-changes-after-reference-check", func(t *testing.T) {
		path := p.Finalization.SnapshotManifestPath
		before, err := readCompatibilityFile(root, path)
		if err != nil {
			t.Fatal(err)
		}
		defer writeSnapshotSource(t, root, path, before)

		// Put a recoverable mutable ref after the manifest in the first pass.
		// Its reader changes the on-disk manifest before the origin is parsed.
		pointer := GlossaryArchiveReference{Path: "data/synthetic-representation/current.json", SHA256: sum([]byte("sealed pointer"))}
		writeSnapshotSource(t, root, pointer.Path, []byte("current pointer"))
		proof := *p
		proof.References = append(append([]GlossaryArchiveReference(nil), p.References...), pointer)
		owner := *c
		mutated := false
		owner.HistoricalContextReader = func(_ string, locale string, ref GlossaryArchiveReference) ([]byte, error) {
			if locale != "zh-CN" || ref != pointer {
				return nil, fmt.Errorf("unrelated historical context")
			}
			mutated = true
			writeSnapshotSource(t, root, path, append(append([]byte(nil), before...), '\n'))
			return []byte("sealed pointer"), nil
		}
		err = checkFlatHistoricalIntegrity(root, &owner, &proof)
		if !mutated || err == nil || !strings.Contains(err.Error(), path) {
			t.Fatalf("did not rebind origin manifest bytes before parsing: mutated=%t err=%v", mutated, err)
		}
	})
}

func TestMaterializeOriginalFinalizationExactManifest(t *testing.T) {
	root, c, _, snapshot := checkpointFixture(t)
	proof, err := VerifyHistoricalQualityCheckFinalization(root, "zh-CN", snapshot, c)
	if err != nil {
		t.Fatal(err)
	}
	materialize := func(p *HistoricalFinalizationIntegrity) error {
		e := currentValidationPredecessorEvaluation(root, c, "zh-CN")
		return e.materializeOriginalFinalization(p)
	}
	if err := materialize(proof); err != nil {
		t.Fatal("verified original A proof rejected", err)
	}
	t.Run("missing-exact-manifest-reference", func(t *testing.T) {
		wrong := *proof
		wrong.References = nil
		for _, ref := range proof.References {
			if ref.Path != proof.Finalization.SnapshotManifestPath {
				wrong.References = append(wrong.References, ref)
			}
		}
		if err := materialize(&wrong); err == nil {
			t.Fatal("unbound original Snapshot accepted")
		}
	})
	t.Run("wrong-finalization-unit", func(t *testing.T) {
		wrong := *proof
		wrong.Finalization.Units = slices.Clone(proof.Finalization.Units)
		wrong.Finalization.Units[0].Rating = "B"
		if err := materialize(&wrong); err == nil {
			t.Fatal("non-A row materialized")
		}
	})
	t.Run("changed-manifest-after-proof", func(t *testing.T) {
		path := proof.Finalization.SnapshotManifestPath
		before, err := readCompatibilityFile(root, path)
		if err != nil {
			t.Fatal(err)
		}
		defer writeSnapshotSource(t, root, path, before)
		writeSnapshotSource(t, root, path, append(append([]byte(nil), before...), '\n'))
		if err := materialize(proof); err == nil {
			t.Fatal("changed manifest materialized from prior proof")
		}
	})
}

// Exercise the exact QC binding without a Catalog or any representation
// resolver. The existing independent review and finalization are produced
// by the normal fixture lifecycle; the test does not create a judgment.
func TestHistoricalReviewerInputExactManifest(t *testing.T) {
	root, c, _, snapshot := checkpointFixture(t)
	proof, err := VerifyHistoricalQualityCheckFinalization(root, "zh-CN", snapshot, c)
	if err != nil {
		t.Fatal(err)
	}
	ref := proof.Finalization.QCResults[0]
	bind := func(path, sha string) ([]byte, error) {
		return readCompatibilityReference(root, GlossaryArchiveReference{Path: path, SHA256: sha})
	}
	s, r, err := readHistoricalReviewerInput(root, "zh-CN", ref, bind)
	if err != nil || s.SnapshotID != ref.SnapshotID || r.SnapshotManifestSHA256 != proof.Finalization.SnapshotManifestSHA256 || len(r.Results) != len(s.Units) {
		t.Fatal("exact original Reviewer origin rejected", err)
	}
	wrong := ref
	wrong.SHA256 = sum([]byte("wrong QC"))
	if _, _, err := readHistoricalReviewerInput(root, "zh-CN", wrong, bind); err == nil {
		t.Fatal("wrong QC hash admitted")
	}
	path := filepath.ToSlash(qualityCheckSnapshotManifestPath("", "zh-CN", ref.SnapshotID))
	before := mustReadAuthorizationFixture(t, root, path)
	defer writeSnapshotSource(t, root, path, before)
	writeSnapshotSource(t, root, path, append(append([]byte(nil), before...), '\n'))
	if _, _, err := readHistoricalReviewerInput(root, "zh-CN", ref, bind); err == nil {
		t.Fatal("changed manifest admitted by original QC")
	}
}

// Real immutable QC origins include consumed Surface Snapshots whose full
// historical execution environment is not required to read a Reviewer row.
func TestHistoricalReviewerInputQC038Origins(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	b, err := readCompatibilityFile(root, "data/quality-check-snapshots/zh-CN/learn-docs-v1-qc-038/finalization.json")
	if err != nil {
		t.Fatal(err)
	}
	var f QualityCheckFinalization
	if err := contentidentity.StrictJSON(b, &f); err != nil {
		t.Fatal(err)
	}
	count := 0
	bind := func(path, sha string) ([]byte, error) {
		return readCompatibilityReference(root, GlossaryArchiveReference{Path: path, SHA256: sha})
	}
	for _, ref := range f.QCResults {
		if strings.HasPrefix(ref.Path, qualityCheckCorrectionDir(f.Locale, ref.SnapshotID)+"/") {
			continue
		}
		s, r, err := readHistoricalReviewerInput(root, f.Locale, ref, bind)
		if err != nil {
			t.Fatal(ref.SnapshotID, err)
		}
		if s.SnapshotID != r.SnapshotID {
			t.Fatal("QC origin mismatch")
		}
		count++
	}
	if count == 0 {
		t.Fatal("no original QC origins verified")
	}
	t.Logf("QC_ORIGINS=%d", count)
}
