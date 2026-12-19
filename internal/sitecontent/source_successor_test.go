package sitecontent

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

func TestSourceSuccessorPublicationRequiresExactInput(t *testing.T) {
	root, manifest, legacy := sourceAuthorityFixture(t)
	opts := SourceSuccessorOptions{WebsiteRoot: t.TempDir(), Prior: strings.Repeat("1", 64), Target: strings.Repeat("2", 40), Paths: []string{manifest.Files[0].Path}}
	if _, err := SourceSuccessor(root, opts); err == nil || !strings.Contains(err.Error(), "predecessor CAS") {
		t.Fatalf("wrong predecessor: %v", err)
	}
	opts.Apply = true
	if _, err := SourceSuccessor(root, opts); err == nil || !strings.Contains(err.Error(), "preflight") {
		t.Fatalf("unreviewed write: %v", err)
	}
	got, err := ReadSourceSnapshot(root)
	if err != nil || digest(got) != digest(legacy) {
		t.Fatalf("predecessor changed: %v", err)
	}
}

func TestAdoptedSourceHistoryAndUnknownMutation(t *testing.T) {
	root, manifest, legacy := sourceAuthorityFixture(t)
	catalog := &i18n.Catalog{}
	if adopted, err := AttachSourceSuccessorHistory(root, catalog); err != nil || adopted || catalog.HistoricalPackageReader != nil {
		t.Fatalf("unexpected source successor before adoption: %t %v", adopted, err)
	}
	original, err := readRegular(root, SourceManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	originalRef := sourcestorage.HistoryReference(original)
	legacyRef := sourcestorage.HistoryReference(legacy)
	for _, a := range []struct {
		ref  Reference
		data []byte
	}{{originalRef, original}, {legacyRef, legacy}} {
		if err := SaveArtifact(root, a.ref.Path, a.data); err != nil {
			t.Fatal(err)
		}
	}
	manifest.Commit = strings.Repeat("2", 40)
	manifest.Adoption = &sourcestorage.AdoptedProjection{
		LegacyManifest: originalRef, PredecessorManifest: originalRef, Scope: originalRef,
		PageRegistry: Reference{Path: PageRegistryPath, SHA256: originalRef.SHA256},
		LegacyScope:  Reference{Path: GlobalPath, SHA256: originalRef.SHA256},
	}
	manifest.Adoption.Units = []sourcestorage.SourceUnitChange{{Package: "learn-docs-v1", Route: "/doc/tutorial", Index: 1, Before: "a", After: "b", OldSHA: originalRef.SHA256, NewSHA: originalRef.SHA256}}
	sealSourceManifest(&manifest)
	if err := validateSourceManifest(manifest); err == nil {
		t.Fatal("accepted a mapping that claims changed source with the same SHA")
	}
	manifest.Adoption.Units = nil
	sealSourceManifest(&manifest)
	payload, err := Encode(manifest)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, SourceManifestPath, payload)
	writeFixture(t, root, manifest.Files[0].Path, []byte("new physical bytes"))
	got, err := ReadSourceSnapshot(root)
	if err != nil || digest(got) != legacyRef.SHA256 {
		t.Fatalf("original source unavailable: %v", err)
	}
	if _, err := readAdoptedScope(root); err == nil {
		t.Fatal("accepted an invalid current Content Scope")
	}
	if adopted, err := AttachSourceSuccessorHistory(root, catalog); err != nil || !adopted || catalog.HistoricalPackageReader == nil ||
		len(catalog.TranslationPackages) != 0 || len(catalog.TranslationScope) != 0 {
		t.Fatalf("native source history must be available without constructing current packages: %t %v", adopted, err)
	}
	writeFixture(t, root, legacyRef.Path, []byte("altered history"))
	if _, err := ReadSourceSnapshot(root); err == nil {
		t.Fatal("accepted altered immutable history")
	}
	if err := os.WriteFile(pathJoin(root, sourcestorage.MigrationLock), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadSourceManifest(root); err == nil || !strings.Contains(err.Error(), "mutation=unknown") {
		t.Fatalf("source reader missed pending transaction: %v", err)
	}
	if _, err := AttachSourceSuccessorHistory(root, &i18n.Catalog{}); err == nil || !strings.Contains(err.Error(), "mutation=unknown") {
		t.Fatalf("native source history attachment missed pending transaction: %v", err)
	}
}

func TestSourceSuccessorPackageClosureAndSurface(t *testing.T) {
	sourceSuccessorPackageClosureAndSurface(t, false)
}

func TestCurrentRevisionThenSourceSuccessor(t *testing.T) {
	sourceSuccessorPackageClosureAndSurface(t, true)
}

func sourceSuccessorPackageClosureAndSurface(t *testing.T, currentEditor bool) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, old, ids := surfaceFixture(t, "learn-docs", 2)
	var previous *i18n.QualityCheckFinalization
	if !currentEditor {
		previous = surfaceStart(t, root, old, ids)
	} else {
		bindingGenerateFixture(t, root, old, ids)
		const initial = "engineering-source-initial"
		if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, old, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: initial}); err != nil {
			t.Fatal(err)
		}
		for i, id := range ids {
			rating, finding := "A", ""
			if i == 0 {
				rating, finding = "B", "Engineering fixture: change the first Page's ordinary text."
			}
			if _, err := i18n.RecordQualityCheckResults(root, old, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: initial, ReviewerSession: "engineering-fixture", UnitIDs: []string{id}, Rating: rating, Finding: finding}); err != nil {
				t.Fatal(err)
			}
		}
		exp, err := i18n.ExportRetranslationBatch(root, old, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitKind: i18n.UnitKindPage, UnitIDs: ids[:1], AllowReexport: true, PreviousSnapshotID: initial})
		if err != nil {
			t.Fatal(err)
		}
		bundle, m, err := i18n.ExportTranslationUnitGenerationBundle(root, old, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: exp.BatchID})
		if err != nil {
			t.Fatal(err)
		}
		files, err := i18n.ReadTransportBundle(bundle, 8192, 64<<20)
		if err != nil || files["formal/current-revision-transport/"+ids[0]+".json"] == nil {
			t.Fatal("current editor missing", err)
		}
		raw := files["formal/protected-candidates/"+filepath.Base(m.ExpectedOutputs[0].BundlePath)]
		edited := bytes.Replace(raw, []byte("Read this message."), []byte("Read the retained fixture message."), 1)
		if bytes.Equal(raw, edited) {
			t.Fatal("real fixture candidate edit missing")
		}
		surfaceImport(t, root, old, bundle, map[string][]byte{ids[0]: edited})
		if r, err := i18n.ProcessRetranslationBatch(root, old, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: exp.BatchID}); err != nil || r.ValidationPassed != 1 {
			t.Fatal(r, err)
		}
		previous = surfaceFinalize(t, root, old, "engineering-source-current-editor", initial, ids[:1])
	}
	before := old.TranslationPackages[0]
	changed := before.Units[1]
	prior := changed.Unit
	page := changed.Adapter.(PageAdapter)
	raw := bytes.ReplaceAll(prior.Source, []byte("Read this message."), []byte("Read the updated message."))
	source := documentSource(page.Document)
	source.SHA256 = digest(raw)
	doc, err := ParseWorkflowDocument(source, raw, changed.StableIndex)
	if err != nil {
		t.Fatal(err)
	}
	changed.Unit.ID = doc.Units[0].ID
	if changed.Unit.ID == prior.ID {
		t.Fatal("source update left the Page identity unchanged")
	}
	changed.Unit.Source, changed.Unit.SourceSHA256, changed.Adapter = raw, source.SHA256, PageAdapter{*doc, raw}
	writeFixture(t, root, prior.SourcePath, raw)
	current := &i18n.Catalog{}
	if err := current.RegisterTranslationPackage(i18n.TranslationPackageDescriptor{ID: before.ID, AuthoritySHA256: digest(raw), Units: []i18n.AdaptedTranslationUnit{before.Units[0], changed}}); err != nil {
		t.Fatal(err)
	}
	if err := current.UseTranslationPackage(before.ID); err != nil {
		t.Fatal(err)
	}
	current.HistoricalPackageReader = func(id, sha string) (*i18n.TranslationPackageDescriptor, error) {
		if id == before.ID && sha == before.AuthoritySHA256 {
			return &before, nil
		}
		return nil, nil
	}
	current.HistoricalSourceUnit = func(u i18n.AdaptedTranslationUnit, r i18n.RetranslationBatchUnit) (bool, error) {
		return u.Unit.ID == changed.Unit.ID && r.UnitID == prior.ID && r.UnitKind == prior.Kind && r.SourcePath == prior.SourcePath && r.SourceSHA256 == prior.SourceSHA256, nil
	}
	selected := []string{changed.Unit.ID}
	bindingGenerateFixture(t, root, current, selected)
	finalized := surfaceFinalize(t, root, current, "source-updated", previous.SnapshotID, selected)
	if finalized.Units[0].Snapshot != previous.Units[0].Snapshot {
		t.Fatal("unrelated current editor candidate did not survive source successor")
	}
	closure := surfaceDescriptorClosure(t, root, current, finalized.SnapshotID)
	build := surfaceBuilder(t, root, current, &finalized)
	scope, err := build(root, "zh-CN", []Reference{closure})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, assets := range [][]SurfaceAsset{scope.Reviewed, scope.Carried} {
		for _, asset := range assets {
			if asset.Package == before.ID {
				for _, artifact := range asset.CandidateArtifacts {
					seen[artifact.Unit.SourcePath] = artifact.Unit.SourceSHA256
				}
			}
		}
	}
	if len(seen) != 2 || seen[prior.SourcePath] != source.SHA256 || seen[before.Units[0].Unit.SourcePath] != before.Units[0].Unit.SourceSHA256 {
		t.Fatalf("Surface scope lost the exact current Page sources: %v", seen)
	}
}
