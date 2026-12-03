package i18n

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func sealedEnrichmentFixture(t *testing.T) (string, *Catalog, *CurrentTranslationAuthorization, *historicalInvocationProof) {
	t.Helper()
	root, c, ids := futureContentFixtureSize(t, 1)
	checkpointGenerate(t, root, c, ids)
	const snapshot = "sealed-enrichment-original"
	futureSnapshot(t, root, c, snapshot)
	futureRecord(t, root, c, snapshot, "", "A", "", ids)
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: snapshot}); err != nil {
		t.Fatal(err)
	}
	a, _, err := EstablishCurrentTranslationAuthorization(root, c, "zh-CN", snapshot)
	if err != nil {
		t.Fatal(err)
	}
	bound, err := bindHistoricalInvocationProvenance(root, c, &a.Historical)
	if err != nil {
		t.Fatal(err)
	}
	if len(bound.proof.References) != len(a.Historical.References)+2 {
		t.Fatal("fixture must isolate one import/archive enrichment")
	}
	return root, c, a, bound
}

func publishEnrichmentEpoch(t *testing.T, root string, a CurrentTranslationAuthorization) (string, []byte) {
	t.Helper()
	a.Identity = authorizationIdentity(a)
	path := CurrentTranslationAuthorizationPath(&a)
	data := append(mustJSON(a), '\n')
	if _, err := os.Lstat(filepath.Join(root, path)); !os.IsNotExist(err) {
		t.Fatal("fixture must not overwrite epoch", path, err)
	}
	writeSnapshotSource(t, root, path, data)
	return path, data
}

func TestReattestationPreservesSealedHistoryWithEphemeralEnrichment(t *testing.T) {
	root, c, old, bound := sealedEnrichmentFixture(t)
	original := bytes.Clone(mustJSON(old.Historical))
	if bytes.Equal(original, mustJSON(bound.proof)) {
		t.Fatal("consumer context was not enriched")
	}
	base := c.Adapted[0].Adapter.(futureCardAdapter)
	c.Adapted[0].Adapter = authorizationRepresentationEpoch{futureCardAdapter: base, mode: "response"}
	c.TranslationPackages[0].Units[0].Adapter = c.Adapted[0].Adapter
	a, path, err := EstablishCurrentTranslationAuthorization(root, c, "zh-CN", old.Historical.Finalization.SnapshotID)
	if err != nil || !a.Ready() || a.Units[0].Validation != "passed" {
		t.Fatal(a, err)
	}
	if !bytes.Equal(original, mustJSON(a.Historical)) || a.Identity == old.Identity || a.Units[0].ValidationIdentity == old.Units[0].ValidationIdentity {
		t.Fatal("re-attestation changed historical A or failed to renew current epoch")
	}
	if _, err := CheckCurrentTranslationAuthorization(root, c, path); err != nil {
		t.Fatal(err)
	}
	core, err := loadSealedTranslationHistory(root, c, "zh-CN", old.Historical.Finalization.SnapshotID)
	if err != nil || !bytes.Equal(original, mustJSON(core)) {
		t.Fatal("sealed historical core changed", err)
	}
}

func TestSealedHistoryRecognizesExactInvocationEnrichment(t *testing.T) {
	root, c, old, bound := sealedEnrichmentFixture(t)
	before := map[string][]byte{CurrentTranslationAuthorizationPath(old): mustReadAuthorizationFixture(t, root, CurrentTranslationAuthorizationPath(old))}
	// Three implementation epochs share the original core; the fourth models
	// the old writer that persisted exactly its consumer enrichment.
	for _, name := range []string{"older-machine-a", "older-machine-b"} {
		var a CurrentTranslationAuthorization
		json.Unmarshal(mustJSON(old), &a)
		a.Units[0].AuthoritySHA = sum([]byte(name))
		a.Units[0].ValidationIdentity = sum([]byte(name + "/validation"))
		path, data := publishEnrichmentEpoch(t, root, a)
		before[path] = data
	}
	enriched := *old
	enriched.Historical = *bound.proof
	path, data := publishEnrichmentEpoch(t, root, enriched)
	before[path] = data
	for _, histories := range [][]HistoricalFinalizationIntegrity{{old.Historical, *bound.proof}, {*bound.proof, old.Historical}} {
		core, err := sealedOriginalHistoricalCore(root, c, histories)
		if err != nil || !reflect.DeepEqual(*core, old.Historical) {
			t.Fatal("epoch ordering selected history", err)
		}
	}
	core, err := ReadHistoricalTranslationIntegrity(root, c, "zh-CN", old.Historical.Finalization.SnapshotID)
	if err != nil || !reflect.DeepEqual(*core, old.Historical) {
		t.Fatal("exact enrichment coexistence rejected", err)
	}
	checked, err := CheckCurrentTranslationAuthorization(root, c, path)
	if err != nil || !reflect.DeepEqual(checked.Historical, *bound.proof) {
		t.Fatal("existing enriched receipt was rewritten or rejected", err)
	}
	a, err := AssessCurrentTranslation(root, c, "zh-CN", old.Historical.Finalization.SnapshotID)
	if err != nil || !a.Ready() || !reflect.DeepEqual(a.Historical, old.Historical) {
		t.Fatal("assessment absorbed ephemeral history", a, err)
	}
	entries, err := os.ReadDir(filepath.Dir(filepath.Join(root, path)))
	if err != nil || len(entries) != len(before) {
		t.Fatal("readonly history resolution mutated epochs", err)
	}
	for path, data := range before {
		if !bytes.Equal(data, mustReadAuthorizationFixture(t, root, path)) {
			t.Fatal("immutable epoch changed", path)
		}
	}
}

func TestSealedHistoryVerifiesIdenticalGraphOnce(t *testing.T) {
	root, c, _, snapshot := checkpointFixture(t)
	a, err := AssessCurrentTranslation(root, c, "zh-CN", snapshot)
	if err != nil || !a.Ready() {
		t.Fatal("expected a complete epoch fixture", err)
	}
	frozen := []byte("frozen context pointer")
	pointer := GlossaryArchiveReference{"data/fixture/current.json", sum(frozen)}
	writeSnapshotSource(t, root, pointer.Path, []byte("successor context pointer"))
	a.Historical.References = append(a.Historical.References, pointer)

	for _, name := range []string{"first", "second", "third"} {
		epoch := *a
		epoch.Units = append([]CurrentTranslationAssessmentUnit(nil), a.Units...)
		epoch.Units[0].AuthoritySHA = sum([]byte(name))
		epoch.Units[0].ValidationIdentity = sum([]byte(name + "/validation"))
		publishEnrichmentEpoch(t, root, epoch)
	}
	reads := 0
	c.HistoricalContextReader = func(gotRoot, locale string, ref GlossaryArchiveReference) ([]byte, error) {
		if gotRoot != root || locale != "zh-CN" || ref != pointer {
			return nil, os.ErrNotExist
		}
		reads++
		return frozen, nil
	}
	got, err := ReadHistoricalTranslationIntegrity(root, c, "zh-CN", snapshot)
	if err != nil || reads != 1 || !reflect.DeepEqual(got, &a.Historical) {
		t.Fatalf("expected one exact historical verification, reads=%d err=%v", reads, err)
	}

	t.Run("distinct-epoch-review", func(t *testing.T) {
		bad := *a
		bad.UnifiedReview.SHA256 = sum([]byte("bad Review SHA"))
		path, _ := publishEnrichmentEpoch(t, root, bad)
		t.Cleanup(func() {
			if err := os.Remove(filepath.Join(root, path)); err != nil {
				t.Error(err)
			}
		})
		if _, err := ReadHistoricalTranslationIntegrity(root, c, "zh-CN", snapshot); err == nil || !strings.Contains(err.Error(), "compatibility Review hash mismatch") {
			t.Fatalf("duplicate historical proof concealed an epoch's corrupt Review: %v", err)
		}
	})
	t.Run("fresh-shared-artifact-check", func(t *testing.T) {
		path := a.Historical.Finalization.Units[0].Snapshot.ValidationPath
		writeSnapshotSource(t, root, path, []byte("tampered validation"))
		if _, err := ReadHistoricalTranslationIntegrity(root, c, "zh-CN", snapshot); err == nil || !strings.Contains(err.Error(), path) {
			t.Fatalf("duplicate epochs concealed tampering after the previous read: %v", err)
		}
	})
}

func TestSealedHistoryRejectsUnprovedEnrichment(t *testing.T) {
	for _, mode := range []string{"unrelated-ref", "different-original-history", "reference-order", "archive-SHA", "archive-rehashed", "import-options-rehashed", "import-path"} {
		t.Run(mode, func(t *testing.T) {
			root, c, old, bound := sealedEnrichmentFixture(t)
			var bad CurrentTranslationAuthorization
			json.Unmarshal(mustJSON(old), &bad)
			bad.Historical = *bound.proof
			bad.Historical.References = append([]GlossaryArchiveReference(nil), bound.proof.References...)
			base := map[string]bool{}
			for _, ref := range old.Historical.References {
				base[ref.Path] = true
			}
			switch mode {
			case "unrelated-ref":
				path := "engineering/unrelated-evidence.txt"
				data := []byte("unrelated valid bytes\n")
				writeSnapshotSource(t, root, path, data)
				bad.Historical.References = append(bad.Historical.References, GlossaryArchiveReference{path, sum(data)})
			case "different-original-history":
				bad.Historical = old.Historical
				bad.Historical.References = append([]GlossaryArchiveReference(nil), old.Historical.References...)
				for i, ref := range bad.Historical.References {
					if strings.Contains(ref.Path, "/raw-responses/") {
						data := mustReadAuthorizationFixture(t, root, ref.Path)
						path := "engineering/other-original-response.article"
						writeSnapshotSource(t, root, path, data)
						bad.Historical.References[i] = GlossaryArchiveReference{path, sum(data)}
						break
					}
				}
			case "reference-order":
				bad.Historical = old.Historical
				bad.Historical.References = append([]GlossaryArchiveReference(nil), old.Historical.References...)
				for i, j := 0, len(bad.Historical.References)-1; i < j; i, j = i+1, j-1 {
					bad.Historical.References[i], bad.Historical.References[j] = bad.Historical.References[j], bad.Historical.References[i]
				}
			default:
				for i, ref := range bad.Historical.References {
					if base[ref.Path] {
						continue
					}
					archive := strings.HasSuffix(ref.Path, ".zip")
					if strings.HasPrefix(mode, "archive") != archive {
						continue
					}
					switch mode {
					case "archive-SHA":
						bad.Historical.References[i].SHA256 = sum([]byte("wrong SHA"))
					case "archive-rehashed":
						data := append(mustReadAuthorizationFixture(t, root, ref.Path), ' ')
						writeSnapshotSource(t, root, ref.Path, data)
						bad.Historical.References[i].SHA256 = sum(data)
					case "import-options-rehashed":
						var r GenerationResultBundleManifest
						json.Unmarshal(mustReadAuthorizationFixture(t, root, ref.Path), &r)
						r.InputIdentitySHA256 = sum([]byte("wrong invocation identity"))
						data := mustJSON(r)
						writeSnapshotSource(t, root, ref.Path, data)
						bad.Historical.References[i].SHA256 = sum(data)
					case "import-path":
						path := "engineering/copied-import.json"
						writeSnapshotSource(t, root, path, mustReadAuthorizationFixture(t, root, ref.Path))
						bad.Historical.References[i].Path = path
					}
					break
				}
			}
			if mode != "reference-order" {
				sort.Slice(bad.Historical.References, func(i, j int) bool { return bad.Historical.References[i].Path < bad.Historical.References[j].Path })
			}
			path, _ := publishEnrichmentEpoch(t, root, bad)
			if _, err := loadSealedTranslationHistory(root, c, "zh-CN", old.Historical.Finalization.SnapshotID); err == nil {
				t.Fatal("unproved historical difference accepted")
			} else if (mode == "different-original-history" || mode == "unrelated-ref") && !strings.Contains(err.Error(), "conflicting sealed original A proof") {
				t.Fatal("genuine history conflict was hidden", err)
			}
			if _, err := CheckCurrentTranslationAuthorization(root, c, path); err == nil {
				t.Fatal("direct epoch check bypassed historical conflict")
			}
		})
	}
}

type enrichmentVisibilityTamper struct {
	futureCardAdapter
	root, path string
}

func (a enrichmentVisibilityTamper) GlossaryVisiblePair(candidate []byte) (string, string, error) {
	b, err := os.ReadFile(filepath.Join(a.root, a.path))
	if err != nil {
		return "", "", err
	}
	if err := os.WriteFile(filepath.Join(a.root, a.path), append(b, ' '), 0644); err != nil {
		return "", "", err
	}
	return a.futureCardAdapter.GlossaryVisiblePair(candidate)
}

func TestEphemeralEnrichmentIsRecheckedBeforeAssessmentReturns(t *testing.T) {
	root, c, old, bound := sealedEnrichmentFixture(t)
	base := map[string]bool{}
	for _, ref := range old.Historical.References {
		base[ref.Path] = true
	}
	var path string
	for _, ref := range bound.proof.References {
		if !base[ref.Path] && strings.HasSuffix(ref.Path, ".json") {
			path = ref.Path
		}
	}
	if path == "" {
		t.Fatal("fixture import ref missing")
	}
	c.Adapted[0].Adapter = enrichmentVisibilityTamper{c.Adapted[0].Adapter.(futureCardAdapter), root, path}
	c.TranslationPackages[0].Units[0].Adapter = c.Adapted[0].Adapter
	if _, err := AssessCurrentTranslation(root, c, "zh-CN", old.Historical.Finalization.SnapshotID); err == nil || !strings.Contains(err.Error(), "checkpoint historical evidence missing/changed") {
		t.Fatal("consumer-only ref drift escaped final guard", err)
	}
}
