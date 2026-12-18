package i18n

import (
	"reflect"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

func TestSourceSuccessorCarryProofAndInstallationAreIndependent(t *testing.T) {
	root, c, _, previous := checkpointFixture(t)
	const locale = "zh-CN"
	a, _, err := EstablishCurrentTranslationAuthorization(root, c, locale, previous)
	if err != nil {
		t.Fatal(err)
	}
	installCheckpointTargets(t, root, c, a)
	a, _, err = EstablishCurrentTranslationAuthorization(root, c, locale, previous, true)
	if err != nil {
		t.Fatal(err)
	}
	ordered, _, _, err := localeWorkflowUnitList(c)
	if err != nil {
		t.Fatal(err)
	}
	// The unchanged part of a source successor has no new Generation rows.
	latest := &latestRetranslationUnits{ordered: ordered}
	s := &QualityCheckSnapshotManifest{Locale: locale, CurrentRevision: &QualityCheckSnapshotRevision{}}
	units, delta, refs, err := sourceSuccessorSnapshotUnits(root, c, s, a, nil, latest)
	if err != nil {
		t.Fatal(err)
	}
	s.Units, s.CurrentRevision.Delta = units, delta
	if err := checkSourceSuccessorCarryInstallation(root, c, s); err != nil {
		t.Fatal(err)
	}
	path, err := canonicalTranslationUnitCandidatePath(locale, ordered[0])
	if err != nil {
		t.Fatal(err)
	}
	writeSnapshotSource(t, root, path, []byte("different installed bytes\n"))
	got, gotDelta, gotRefs, err := sourceSuccessorSnapshotUnits(root, c, s, a, nil, latest)
	if err != nil || !reflect.DeepEqual(got, units) || !reflect.DeepEqual(gotDelta, delta) || !reflect.DeepEqual(gotRefs, refs) {
		t.Fatal("current installation changed the predecessor machine evidence", err)
	}
	if err := checkSourceSuccessorCarryInstallation(root, c, s); err == nil {
		t.Fatal("new source successor admission accepted a different installation")
	}
	if _, err := currentAuthorizationCanonicalTargets(root, c, a); err == nil {
		t.Fatal("old checkpoint still authorized differing live bytes")
	}
	a.Canonical[0].SHA256 = sum([]byte("wrong predecessor binding"))
	if _, _, _, err := sourceSuccessorSnapshotUnits(root, c, s, a, nil, latest); err == nil {
		t.Fatal("machine proof accepted a corrupted sealed canonical binding")
	}
}

func TestSourceSuccessorSnapshotRejectsNonExactMapping(t *testing.T) {
	old := QualityCheckSnapshotUnit{Index: 1, UnitID: "old", UnitKind: UnitKindPage, SourcePath: "_content/doc/example.md", SourceSHA256: sum([]byte("old"))}
	fresh := old
	fresh.UnitID, fresh.SourceSHA256 = "new", sum([]byte("new"))
	s := &QualityCheckSnapshotManifest{Units: []QualityCheckSnapshotUnit{fresh}, CurrentRevision: &QualityCheckSnapshotRevision{Delta: []QualityCheckSnapshotUnit{fresh}}}
	a := &CurrentTranslationAuthorization{Package: "registered", Units: []CurrentTranslationAssessmentUnit{{Snapshot: old}}}
	valid := sourcestorage.SourceUnitChange{Package: a.Package, Index: 1, Before: old.UnitID, After: fresh.UnitID, OldSHA: old.SourceSHA256, NewSHA: fresh.SourceSHA256}
	if err := verifySourceSuccessorMapping([]sourcestorage.SourceUnitChange{valid}, s, a); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name   string
		mutate func(*sourcestorage.SourceUnitChange)
	}{
		{"foreign package", func(r *sourcestorage.SourceUnitChange) { r.Package = "other" }},
		{"wrong source", func(r *sourcestorage.SourceUnitChange) { r.NewSHA = r.OldSHA }},
		{"wrong predecessor", func(r *sourcestorage.SourceUnitChange) { r.Before = "other" }},
		{"wrong stable index", func(r *sourcestorage.SourceUnitChange) { r.Index++ }},
	} {
		t.Run(test.name, func(t *testing.T) {
			row := valid
			test.mutate(&row)
			if err := verifySourceSuccessorMapping([]sourcestorage.SourceUnitChange{row}, s, a); err == nil {
				t.Fatal("accepted mismatching source evidence")
			}
		})
	}
	if err := verifySourceSuccessorMapping([]sourcestorage.SourceUnitChange{valid, valid}, s, a); err == nil {
		t.Fatal("accepted duplicate delta")
	}
}
