package i18n

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Duplicate and case-folded keys must not disagree between the JSON received
// from the generator, the reviewed source and the formal readers.
func TestCourseExactJSONMembers(t *testing.T) {
	root, c, base := courseV2GenerationBundleFixture(t)
	raw := marshalCourseMetadata(t, base)
	src, err := os.ReadFile(CourseSourceDescriptionsPath(root))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"page_id", "Page_ID"} {
		alter := func(b []byte) []byte {
			x := bytes.Replace(b, []byte(`"page_id":`), []byte(`"`+key+`":"wrong","page_id":`), 1)
			if bytes.Equal(x, b) {
				t.Fatal("missing fixture key")
			}
			return x
		}
		if _, err := parseCourseDescriptions(alter(marshalCourseDescriptions(t, c))); err == nil {
			t.Error("accepted ambiguous generated descriptions", key)
		}
		if _, err := validateCourseSourceDescriptions(alter(src), c); err == nil {
			t.Error("accepted ambiguous source descriptions", key)
		}
		b := alter(raw)
		if _, err := loadCourseMetadataBytes(root, base.Locale, c, b); err == nil {
			t.Error("accepted ambiguous localized metadata", key)
		}
		if _, err := CurrentCourseMetadataStalePages(root, base.Locale, c, b); err == nil {
			t.Error("accepted ambiguous maintenance base", key)
		}
	}
	b := bytes.Replace(marshalCourseDescriptions(t, c), []byte("complete"), []byte{0xff}, 1)
	if _, err := parseCourseDescriptions(b); err == nil {
		t.Error("invalid UTF-8 silently replaced")
	}
}

func TestCourseNoWorkRequiresValidCurrentMetadata(t *testing.T) {
	for _, fixture := range []struct {
		name  string
		build func(*testing.T) (string, *Catalog, *CourseMetadata)
	}{{"v1", courseV1MaintenanceFixture}, {"v2", courseV2GenerationBundleFixture}} {
		t.Run(fixture.name, func(t *testing.T) {
			root, c, base := fixture.build(t)
			o := CourseMaintenanceGenerationBundleOptions{Locale: base.Locale, TaskKind: "refresh"}
			if _, _, err := ExportCourseMaintenanceGenerationBundle(root, c, o); !errors.Is(err, ErrNoStaleCoursePages) {
				t.Fatalf("valid base: %v", err)
			}
			check := func(label string) {
				t.Helper()
				if b, _, err := ExportCourseMaintenanceGenerationBundle(root, c, o); err == nil || errors.Is(err, ErrNoStaleCoursePages) || b != nil {
					t.Errorf("%s was not rejected: %v", label, err)
				}
			}
			original := base.Pages[0]
			base.Pages[0].Description = base.Pages[1].Description
			writeCourseMetadataFixture(t, root, base.Locale, base)
			check("duplicate current description")
			base.Pages[0] = original
			base.Pages[0].Generation.Model = ""
			writeCourseMetadataFixture(t, root, base.Locale, base)
			check("missing model")
			base.Pages[0] = original
			writeCourseMetadataFixture(t, root, base.Locale, base)
			promotion := filepath.Join(root, "locales", base.Locale, ".promotion-staging-incomplete")
			if err := os.Mkdir(promotion, 0700); err != nil {
				t.Fatal(err)
			}
			check("unresolved promotion")
			if err := os.Remove(promotion); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(filepath.Join(root, "locales", base.Locale, ".course-refresh-staging-transaction"), 0700); err != nil {
				t.Fatal(err)
			}
			check("unresolved transaction")
			if _, _, err := ReviseCourseMetadata(root, c, CourseMetadataRevisionOptions{Locale: base.Locale, Provider: "fixture", Model: "fixture-model", GeneratedAt: "2026-12-20T01:00:00Z", Descriptions: marshalCourseRevisionDescriptions(t, []string{original.PageID})}); err == nil {
				t.Error("revision consumed a pending transaction")
			}
		})
	}
}

func TestCourseMaintenanceFindingBoundToRepository(t *testing.T) {
	root, c, base := courseV2GenerationBundleFixture(t)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "finding.md"), []byte("Other repository"), 0600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "outside")
	if err := os.Symlink(outside, alias); err != nil {
		t.Fatal(err)
	}
	o := CourseMaintenanceGenerationBundleOptions{Locale: base.Locale, TaskKind: "revise", PageIDs: []string{base.Pages[0].PageID}, FindingPath: filepath.Join(alias, "finding.md")}
	if b, _, err := ExportCourseMaintenanceGenerationBundle(root, c, o); err == nil || b != nil {
		t.Error("finding escaped through parent symlink")
	}
	o.FindingPath = filepath.Join(root, "finding.md")
	if err := os.WriteFile(o.FindingPath, []byte(" \n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ExportCourseMaintenanceGenerationBundle(root, c, o); err == nil {
		t.Error("empty finding accepted")
	}
}

func TestCourseV2SuccessiveExactMaintenance(t *testing.T) {
	root, c, base := courseV2GenerationBundleFixture(t)
	// Two consecutive canonical source updates, then an independent ordinary
	// revision. Each update selects a different Page.
	changed := map[string]string{}
	for i, index := range []int{1, 0} {
		selected := c.Pages[index].ID
		changed[selected] = "new source " + selected
		writeCourseSourceDescriptionAsset(t, root, c, changed)
		if _, _, err := ExportCourseMaintenanceGenerationBundle(root, c, CourseMaintenanceGenerationBundleOptions{Locale: base.Locale, TaskKind: "refresh"}); err == nil || !strings.Contains(err.Error(), "stale") {
			t.Fatal("unreviewed canonical descriptions accepted", err)
		}
		writeCourseSourceDescriptionReview(t, root, c, []string{"successor-one", "successor-two"}[i])
		z, m, err := ExportCourseMaintenanceGenerationBundle(root, c, CourseMaintenanceGenerationBundleOptions{Locale: base.Locale, TaskKind: "refresh"})
		if err != nil || !reflect.DeepEqual(m.SelectedPageIDs, []string{selected}) {
			t.Fatal("wrong incremental selection", m.SelectedPageIDs, err)
		}
		if _, err := VerifyCurrentCourseMaintenanceGenerationBundle(root, c, z); err != nil {
			t.Fatal(err)
		}
		o := CourseMetadataRefreshOptions{Locale: base.Locale, SchemaVersion: 2, Provider: "fixture", Model: "fixture-model", GeneratedAt: "2026-12-21T00:00:00Z", Descriptions: marshalCourseRevisionDescriptions(t, []string{selected})}
		out, ids, err := RefreshCourseMetadata(root, c, o)
		if err != nil || !reflect.DeepEqual(m.SelectedPageIDs, ids) {
			t.Fatal(ids, err)
		}
		writeSnapshotSource(t, root, courseMetadataRelativePath(base.Locale), out)
		next, err := LoadCourseMetadata(root, base.Locale, c)
		if err != nil {
			t.Fatal(err)
		}
		for j, page := range next.Pages {
			if (j != index) != reflect.DeepEqual(page, base.Pages[j]) {
				t.Fatal("changed wrong Page", page.PageID)
			}
		}
		if _, err := VerifyCurrentCourseMaintenanceGenerationBundle(root, c, z); err == nil {
			t.Fatal("obsolete Bundle accepted")
		}
		base = next
	}
	b, ids, err := ReviseCourseMetadata(root, c, CourseMetadataRevisionOptions{Locale: base.Locale, SchemaVersion: 2, Provider: "fixture", Model: "fixture-model", GeneratedAt: "2026-12-22T01:00:00Z", Descriptions: marshalCourseRevisionDescriptions(t, []string{c.Pages[2].ID})})
	if err != nil || !reflect.DeepEqual(ids, []string{c.Pages[2].ID}) {
		t.Fatal(ids, err)
	}
	current, err := loadCourseMetadataBytes(root, base.Locale, c, b)
	if err != nil || !reflect.DeepEqual(current.Pages[:2], base.Pages[:2]) || reflect.DeepEqual(current.Pages[2], base.Pages[2]) {
		t.Fatal("incremental revision consumption", err)
	}
}

func TestCourseSurfaceProofSeparatesReviewFromPageStaleness(t *testing.T) {
	root, c, base := courseV2GenerationBundleFixture(t)
	b, err := readCompatibilityFile(root, courseMetadataRelativePath(base.Locale))
	if err != nil {
		t.Fatal(err)
	}
	before, err := AssessCourseMetadata(root, base.Locale, c, b)
	if err != nil || len(before.Stale) != 0 || before.SourceSHA256 == "" || before.ReviewSHA256 == "" {
		t.Fatal(before, err)
	}
	glossary, err := readCompatibilityFile(root, glossaryReviewGlossaryPath(base.Locale))
	if err != nil {
		t.Fatal(err)
	}
	in := LocaleSurfaceReviewAInputs{CourseMetadataSHA256: sum(b), GlossarySHA256: sum(glossary), CourseSourceDescriptionsSHA256: before.SourceSHA256, CourseSourceDescriptionReviewSHA256: before.ReviewSHA256}
	if !before.MatchesSurfaceInputs(in, sum(b), sum(glossary)) {
		t.Fatal("matching proof rejected")
	}
	writeCourseSourceDescriptionReview(t, root, c, "synthetic-reissued-approval")
	after, err := AssessCourseMetadata(root, base.Locale, c, b)
	if err != nil || len(after.Stale) != 0 || before.SourceSHA256 != after.SourceSHA256 || before.ReviewSHA256 == after.ReviewSHA256 {
		t.Fatal(after, err)
	}
	if after.MatchesSurfaceInputs(in, sum(b), sum(glossary)) {
		t.Fatal("old review reauthorized")
	}
	in.CourseSourceDescriptionReviewSHA256 = after.ReviewSHA256
	if !after.MatchesSurfaceInputs(in, sum(b), sum(glossary)) {
		t.Fatal("new exact proof rejected")
	}
	if _, _, err := ExportCourseMaintenanceGenerationBundle(root, c, CourseMaintenanceGenerationBundleOptions{Locale: base.Locale, TaskKind: "refresh"}); !errors.Is(err, ErrNoStaleCoursePages) {
		t.Fatal("review alone caused regeneration", err)
	}
	if after.MatchesSurfaceInputs(in, sum(b), sum(nil)) || after.MatchesSurfaceInputs(in, sum(nil), sum(glossary)) {
		t.Fatal("file drift accepted")
	}
	in.CourseSourceDescriptionsSHA256 = sum(nil)
	if after.MatchesSurfaceInputs(in, sum(b), sum(glossary)) {
		t.Fatal("wrong English authority accepted")
	}
}
