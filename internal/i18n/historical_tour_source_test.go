package i18n

import (
	"encoding/xml"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

func TestHistoricalPackageProjectionKeepsStableOrderAcrossSourceVersions(t *testing.T) {
	_, c, _ := futureContentFixtureSize(t, 3)
	p := c.TranslationPackages[0]
	current := append([]AdaptedTranslationUnit(nil), p.Units...)
	current[1].Unit.ID = "changed"
	c.Adapted = current
	c.TranslationPackages = []TranslationPackageDescriptor{{ID: p.ID, AuthoritySHA256: strings.Repeat("f", 64), Units: current}}
	c.HistoricalPackageReader = func(id, sha string) (*TranslationPackageDescriptor, error) {
		if id == p.ID && sha == p.AuthoritySHA256 {
			return &p, nil
		}
		return nil, nil
	}
	old, err := HistoricalTranslationPackageCatalog(c, p.ID, p.AuthoritySHA256)
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, ordered, err := translationAuthorizationScope(old)
	if err != nil || len(ordered) != 3 || ordered[1].ID != p.Units[1].Unit.ID {
		t.Fatalf("historic descriptor order changed: %+v %v", ordered, err)
	}
}

func TestHistoricalTourCatalogReadsExactArchivedSection(t *testing.T) {
	root := t.TempDir()
	prior := retranslationTestCatalog(2)
	current := retranslationTestCatalog(2)
	current.Pages[0].Source = []byte("* Page 1\n\nUpdated native source.\n")
	current.Pages[0].SourceSHA256 = sum(current.Pages[0].Source)
	prior.Pages[0].SourceTitle = pageTitle(prior.Pages[0].Source)
	current.Pages[0].SourceTitle = pageTitle(current.Pages[0].Source)
	s := &QualityCheckSnapshotManifest{}
	for i, p := range prior.Pages {
		u, err := prior.Unit(p.ID)
		if err != nil {
			t.Fatal(err)
		}
		s.Units = append(s.Units, QualityCheckSnapshotUnit{
			Index: i + 1, UnitID: p.ID, UnitKind: UnitKindPage, SourcePath: u.SourcePath, SourceSHA256: u.SourceSHA256,
			PageSection: &QualityCheckPageSectionIdentity{p.Article, p.SectionNumber, p.SourceTitle, p.Route},
		})
	}
	oldBytes := prior.Pages[0].Source
	history := sourcestorage.HistoryReference(oldBytes)
	base := contentidentity.Reference{Path: "_content/tour/lesson.article", SHA256: history.SHA256}
	m := sourcestorage.FrozenSourceManifest{
		Schema: sourcestorage.ManifestSchema, Repository: "https://github.com/golang/website.git", Commit: strings.Repeat("a", 40),
		Files:    []sourcestorage.FrozenSourceFile{{Path: base.Path, UpstreamPath: base.Path, GitMode: "100644", LocalMode: 0644, Role: "website-source", Classification: "upstream-exact", Size: int64(len(oldBytes)), SHA256: history.SHA256, UpstreamSHA256: history.SHA256, UpstreamBlob: strings.Repeat("b", 40), Provenance: "fixture"}},
		Legacy:   sourcestorage.LegacySourceSubset{Path: sourcestorage.LegacyZIPPath, SHA256: history.SHA256, Encoding: "go-zip-deflate-0644-v1", Paths: []string{base.Path}},
		Adoption: &sourcestorage.AdoptedProjection{PredecessorManifest: history, LegacyManifest: history, LegacyScope: base, Scope: history, PageRegistry: base},
	}
	sourcestorage.SealManifest(&m)
	raw, err := sourcestorage.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	writeSnapshotSource(t, root, sourcestorage.ManifestPath, raw)
	writeSnapshotSource(t, root, history.Path, oldBytes)
	frozen, err := historicalNativeSourceCatalog(root, current, s)
	if err != nil || !reflect.DeepEqual(frozen.Pages, prior.Pages) {
		t.Fatalf("source history reconstruction: %v", err)
	}
	if current.Pages[0].SourceSHA256 == prior.Pages[0].SourceSHA256 {
		t.Fatal("rewrote current source catalog")
	}
	s.Units[0].PageSection.Route = "/wrong"
	if _, err := historicalNativeSourceCatalog(root, current, s); err == nil {
		t.Fatal("wrong historical mapping admitted")
	}
}

func TestSourceVersionUsesSharedGenerationSnapshotAndReview(t *testing.T) {
	root, old, ids := futureContentFixtureSize(t, 2)
	old.TranslationPackages[0].AuthoritySHA256 = strings.Repeat("1", 64)
	before := old.TranslationPackages[0]
	generate := func(c *Catalog, id string) {
		t.Helper()
		e, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: "zh-CN", Generator: RetranslationGeneratorChatGPT, UnitIDs: []string{id}})
		if err != nil {
			t.Fatal(err)
		}
		b, m, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID})
		if err != nil || len(m.ExpectedOutputs) != 1 || m.ExpectedOutputs[0].UnitID != id {
			t.Fatalf("generation scope %v: %v", m.ExpectedOutputs, err)
		}
		_, members, err := readGenerationBundle(b)
		if err != nil {
			t.Fatal(err)
		}
		out := m.ExpectedOutputs[0]
		futureImport(t, root, c, b, map[string][]byte{id: members["formal/inputs/"+filepath.Base(out.BundlePath)]})
		r, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: "zh-CN", BatchID: e.BatchID})
		if err != nil || r.ValidationPassed != 1 {
			t.Fatalf("process: %+v %v", r, err)
		}
	}
	for _, id := range ids {
		generate(old, id)
	}
	snapshot := func(c *Catalog, name string) {
		t.Helper()
		if _, _, err := CreateQualityCheckCandidateSnapshot(root, c, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: name, ContentPackage: before.ID}); err != nil {
			t.Fatal(err)
		}
	}
	snapshot(old, "before-source")
	for _, id := range ids {
		futureRecord(t, root, old, "before-source", "", "A", "", []string{id})
	}
	if _, _, err := FinalizeQualityCheck(root, old, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: "before-source"}); err != nil {
		t.Fatal(err)
	}
	changed := before.Units[1]
	adapter := changed.Adapter.(futureCardAdapter)
	adapter.source.Message = "Source update for the second card."
	raw, err := xml.Marshal(adapter.source)
	if err != nil {
		t.Fatal(err)
	}
	raw = append(raw, '\n')
	changed.Unit.ID += "-successor"
	changed.Unit.Source, changed.Unit.SourceSHA256, changed.Adapter = raw, sum(raw), adapter
	writeSnapshotSource(t, root, changed.Unit.SourcePath, raw)
	current := &Catalog{}
	if err := current.RegisterTranslationPackage(TranslationPackageDescriptor{ID: before.ID, AuthoritySHA256: strings.Repeat("2", 64), Units: []AdaptedTranslationUnit{before.Units[0], changed}}); err != nil {
		t.Fatal(err)
	}
	if err := current.UseTranslationPackage(before.ID); err != nil {
		t.Fatal(err)
	}
	current.HistoricalPackageReader = func(id, sha string) (*TranslationPackageDescriptor, error) {
		if id == before.ID && sha == before.AuthoritySHA256 {
			return &before, nil
		}
		return nil, nil
	}
	current.HistoricalSourceUnit = func(u AdaptedTranslationUnit, r RetranslationBatchUnit) (bool, error) {
		x := before.Units[1].Unit
		return u.Unit.ID == changed.Unit.ID && r.UnitID == x.ID && r.UnitKind == x.Kind && r.SourcePath == x.SourcePath && r.SourceSHA256 == x.SourceSHA256, nil
	}
	generate(current, changed.Unit.ID)
	snapshot(current, "after-source")
	q := QualityCheckReviewerBundleOptions{Locale: "zh-CN", SnapshotID: "after-source", PreviousSnapshotID: "before-source"}
	b, m, err := ExportQualityCheckReviewerBundle(root, current, q)
	if err != nil || m.UnitCount != 1 {
		t.Fatalf("expected one fresh judgment, got %d: %v", m.UnitCount, err)
	}
	if _, err := VerifyCurrentQualityCheckReviewerBundle(root, current, b); err != nil {
		t.Fatal(err)
	}
	futureRecord(t, root, current, "after-source", "before-source", "A", "", []string{changed.Unit.ID})
	f, _, err := FinalizeQualityCheck(root, current, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: "after-source", PreviousSnapshotID: "before-source"})
	if err != nil || len(f.Units) != 2 || f.Units[0].SourceSnapshotID != "before-source" || f.Units[1].SourceSnapshotID != "after-source" {
		t.Fatalf("finalization after source change: %+v %v", f, err)
	}
}
