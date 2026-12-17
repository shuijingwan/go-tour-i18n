package i18n

import (
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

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
