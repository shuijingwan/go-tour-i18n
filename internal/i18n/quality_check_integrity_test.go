package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestQualityCheckConflictingEvidenceNeverFinalizes(t *testing.T) {
	for _, key := range []string{"rating", "Rating"} {
		t.Run(key, func(t *testing.T) {
			root, c, _ := makeRetranslationReviewBatchFixture(t, 1, "qc-001")
			recordQualityCheckRatings(t, root, c, "qc-001", "", "A", []string{c.Pages[0].ID})
			path := qualityCheckResultsPath(root, "zh-CN", "qc-001")
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			bad := bytes.Replace(b, []byte(`"rating": "A"`), []byte(`"`+key+`":"B","rating":"A"`), 1)
			if bytes.Equal(bad, b) {
				t.Fatal("fixture has no judgment")
			}
			if err := os.WriteFile(path, bad, 0644); err != nil {
				t.Fatal(err)
			}
			if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: "qc-001"}); err == nil {
				t.Error("ambiguous rating admitted as A")
			}
			if _, err := os.Lstat(qualityCheckFinalizationPath(root, "zh-CN", "qc-001")); !os.IsNotExist(err) {
				t.Fatal("ambiguous input published Finalization", err)
			}
		})
	}
}

func TestQualityCheckNativeSnapshotRejectsAmbiguousJSON(t *testing.T) {
	root, _, _ := makeRetranslationReviewBatchFixture(t, 1, "qc-001")
	b, err := readQualityCheckSnapshotManifest(root, "zh-CN", "qc-001")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"locale", "Locale", "snapshot_id", "Snapshot_ID"} {
		bad := bytes.Replace(b, []byte("{"), []byte(`{"`+key+`":"wrong",`), 1)
		if _, err := parseQualityCheckSnapshotManifest("zh-CN", "qc-001", bad); err == nil {
			t.Errorf("duplicate or noncanonical field accepted: %s", key)
		}
	}
}

func TestQualityCheckEvidenceIsolation(t *testing.T) {
	root, c, _ := makeRetranslationReviewBatchFixture(t, 1, "qc-001")
	recordQualityCheckRatings(t, root, c, "qc-001", "", "A", []string{c.Pages[0].ID})
	s, err := readQualityCheckSnapshot(root, "zh-CN", "qc-001", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"manifest.json", "quality-check-results.json"} {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(root, "data/quality-check-snapshots/zh-CN/qc-001", name)
			other := filepath.Join(t.TempDir(), name)
			if err := os.Rename(p, other); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := os.Rename(other, p); err != nil {
					t.Fatal(err)
				}
			}()
			if err := os.Symlink(other, p); err != nil {
				t.Fatal(err)
			}
			if _, err := readOriginalQualityCheckResults(root, "zh-CN", s); err == nil {
				t.Error("accepted symlink evidence")
			}
		})
	}
	parent := filepath.Join(root, "data", "quality-check-snapshots")
	other := filepath.Join(t.TempDir(), "snapshots")
	if err := os.Rename(parent, other); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, parent); err != nil {
		t.Fatal(err)
	}
	if _, err := qualityCheckFinalizedSnapshotIDs(root, "zh-CN", c); err == nil {
		t.Error("followed linked history directory")
	}
	if _, _, err := CreateQualityCheckCandidateSnapshot(root, c, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "qc-002"}); err == nil {
		t.Error("published outside repository")
	}
	if _, err := os.Lstat(filepath.Join(other, "zh-CN", "qc-002")); !os.IsNotExist(err) {
		t.Error("unexpected linked write", err)
	}
}

func TestQualityCheckFinalizedCarryIsImmutable(t *testing.T) {
	const previous, next = "qc-001", "qc-002"
	root, c, _ := makeRetranslationReviewBatchFixture(t, 1, previous)
	recordQualityCheckRatings(t, root, c, previous, "", "A", []string{c.Pages[0].ID})
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: previous}); err != nil {
		t.Fatal(err)
	}
	futureSnapshot(t, root, c, next)
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: next, PreviousSnapshotID: previous}); err != nil {
		t.Fatal(err)
	}
	p := qualityCheckResultsPath(root, "zh-CN", next)
	if _, err := os.Lstat(p); !os.IsNotExist(err) {
		t.Fatal("all-carry fixture must have no local results")
	}
	if _, err := RecordQualityCheckResultBatch(root, c, QualityCheckRecordBatchOptions{Locale: "zh-CN", SnapshotID: next, PreviousSnapshotID: previous, Rating: "B", Finding: "late finding"}); err == nil {
		t.Error("accepted new rating after A-only finalization")
	}
	if _, err := os.Lstat(p); !os.IsNotExist(err) {
		t.Error("published late results", err)
	}
	if _, err := VerifyQualityCheckFinalization(root, c, "zh-CN", next); err != nil {
		t.Fatal("late write invalidated A", err)
	}
}

func TestRetranslationAmbiguousMachineEvidence(t *testing.T) {
	u := &TranslationUnit{ID: "lesson/1", Kind: UnitKindPage}
	for _, variant := range []string{"schema_version", "Schema_Version"} {
		bad := []byte("{\"" + variant + "\":1,\"schema_version\":2}")
		if _, err := decodeRetranslationManifest(bad); err == nil {
			t.Error("ambiguous batch schema", variant)
		}
		if _, err := decodeRetranslationProcessResult(bad); err == nil {
			t.Error("ambiguous result schema", variant)
		}
		if _, err := decodeRetranslationValidation(bad, u); err == nil {
			t.Error("ambiguous validation schema", variant)
		}
	}
	if _, err := decodeRetranslationProcessResult([]byte(`{"schema_version":2,"units":[{"status":"restore_failed","status":"passed"}]}`)); err == nil {
		t.Error("ambiguous unit result")
	}
	for _, invalid := range []string{`{"schema_version":2,"units":[{"input_path":"old","input_path":"new"}]}`, `{"schema_version":2,"transport_recovery":{},"transport_recovery":null}`, `{"schema_version":1,"translation_unit":"present.Section","page_count":1,"pages":[{"page_id":"x","PAGE_ID":"y"}]}`} {
		if _, err := decodeRetranslationManifest([]byte(invalid)); err == nil {
			t.Error("ambiguous manifest", invalid)
		}
	}
}
