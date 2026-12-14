package i18n

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestHistoricalProtectedInputScope(t *testing.T) {
	const locale = "zh-CN"
	root, catalog, oldSHA := compatibilityFixture(t)
	compatibilityChange(t, root, strings.Replace(compatibilityFixtureGlossary, "  - gofmt\n", "", 1), "relaxed-scope")
	if _, _, err := AssessGlossaryCompatibility(root, locale, oldSHA, catalog); err != nil {
		t.Fatal(err)
	}
	base, err := readQualityCheckSnapshot(root, locale, "qc-001", false)
	if err != nil {
		t.Fatal(err)
	}
	unit, err := catalog.Unit("lesson/1")
	if err != nil {
		t.Fatal(err)
	}
	latest, err := selectLatestRetranslationUnits(root, catalog, locale)
	if err != nil {
		t.Fatal(err)
	}
	choice := latest.selectedByID[unit.ID]
	input, err := readCompatibilityFile(root, "data/retranslation-runs/"+locale+"/"+choice.batchID+"/"+choice.manifest.InputPath)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := readCompatibilityFile(root, base.Units[0].CandidatePath)
	if err != nil {
		t.Fatal(err)
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		t.Fatal(err)
	}
	ordinary, err := prepareTranslationUnitInput(unit, g)
	if err != nil || bytes.Equal(input, []byte(ordinary.Text)) {
		t.Fatal("fixture must require historical protection", err)
	}
	prepared := PrepareGlossaryCompatibility(root, locale, catalog)
	resolve := func() error {
		_, err := compatibleHistoricalProtectedInput(root, catalog, locale, unit, choice.manifest, input, candidate, prepared)
		return err
	}
	if err := resolve(); err != nil {
		t.Fatal("baseline historical input", err)
	}
	foreign := *base
	foreign.SnapshotID = "a-foreign"
	foreign.UnitCount, foreign.PageCount, foreign.ExampleCount = 1, 1, 0
	foreign.ConsumedFreshSurfaceAuthority = &GlossaryArchiveReference{Path: consumedFreshTarget, SHA256: sum([]byte("missing historical dependency"))}
	path := filepath.ToSlash(qualityCheckSnapshotManifestPath("", locale, foreign.SnapshotID))
	writeForeign := func(u QualityCheckSnapshotUnit) {
		u.Index = 1
		foreign.Units = []QualityCheckSnapshotUnit{u}
		foreign.ContentPackage = &QualityCheckSnapshotPackage{
			ID: "learn-docs-v1", AuthoritySHA256: sum([]byte("foreign package")),
			ScopeIdentitySHA256: sum(mustJSON([]string{"learn-docs-v1", string(u.UnitKind) + ":" + u.SourcePath})),
			UnitIDs:             []string{u.UnitID},
			AuthorityReferences: []GlossaryArchiveReference{{Path: u.SourcePath, SHA256: u.SourceSHA256}},
		}
		writeSnapshotSource(t, root, path, append(mustJSON(foreign), '\n'))
	}
	// Relevant evidence must not bypass the original dependency reader.
	writeForeign(base.Units[0])
	if err := resolve(); err == nil || !strings.Contains(err.Error(), "evidence reference stale") {
		t.Fatal("matching Snapshot with broken evidence was accepted", err)
	}
	// An unrelated package's broken dependency cannot supply or block this proof.
	writeForeign(base.Units[1])
	if _, err := readQualityCheckSnapshot(root, locale, foreign.SnapshotID, false); err == nil || !strings.Contains(err.Error(), "evidence reference stale") {
		t.Fatal("fixture did not reach historical dependency check", err)
	}
	if err := resolve(); err != nil {
		t.Fatal("unrelated Snapshot blocked exact historical input", err)
	}
}
