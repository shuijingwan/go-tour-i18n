package sitecontent

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestTeachingCommentNounRepresentationSuccessor(t *testing.T) {
	const sourcePath = "_content/doc/database/prepared-statements.md"
	const predecessor = "chatgpt-zh-CN-087"
	const oldID = "dd353848a883a0ce4efa4a6c72b49d08551f13701c8b98b35520092d45c6ebbe"
	const candidateSHA = "aa591f4077193cd85c860dbaec96f30e22ba3434e9ceecd13093ed77bad01eaf"
	const snapshotID = "learn-docs-v1-qc-034"
	const finding = "Go 教学注释第 33 行：当前译文 `// AlbumByID 获取指定的 album。` 中 `album` 是普通自然语言名词，而不是必须保留的 Go identifier，未翻译造成不必要的中英文混杂。应保留 `AlbumByID`，但该普通名词属于本次翻译缺陷。同类扫描已完成，本 Unit 仅发现此 1 处。"
	repo := repositoryRoot(t)
	source := mustReadFixture(t, repo, sourcePath)
	var inventory HistoricalPageRepresentations
	if err := StrictJSON(mustReadFixture(t, repo, "docs/protected-representation-evidence/docs-entry-qc028-historical-representations.json"), &inventory); err != nil {
		t.Fatal(err)
	}
	var frozen Document
	for _, d := range inventory.Documents {
		if d.StableIndex == 26 {
			frozen = d
		}
	}
	if frozen.Path != sourcePath || len(frozen.Units) != 1 || frozen.Units[0].ID != oldID || frozen.SourceSHA != digest(source) {
		t.Fatal("unexpected frozen Index 26 identity")
	}
	current, err := ParseWorkflowDocument(documentSource(frozen), source, frozen.StableIndex)
	if err != nil {
		t.Fatal(err)
	}
	old, next := PageAdapter{frozen, source}, PageAdapter{*current, source}
	oldInput := old.Document.Units[0]
	newInput := next.Document.Units[0]
	batchPath := "data/retranslation-runs/zh-CN/" + predecessor + "/"
	name := oldID + ".article"
	if !bytes.Equal(mustReadFixture(t, repo, batchPath+"inputs/"+name), []byte(oldInput.Source+"\n")) {
		t.Fatal("frozen protected source differs from 087 input")
	}
	raw := mustReadFixture(t, repo, batchPath+"raw-responses/"+name)
	candidate := mustReadFixture(t, repo, batchPath+"candidates/"+name)
	before, err := old.Restore(string(raw))
	if err != nil || digest(candidate) != candidateSHA || !bytes.Equal(before, candidate) {
		t.Fatal("087 candidate byte identity", err)
	}
	if _, err := old.Restore(strings.Replace(string(raw), "⟦P48⟧", "album", 1)); err == nil {
		t.Fatal("historical decoder accepted a missing P48")
	}
	if newInput.ID == oldID || len(newInput.Protected)+1 != len(oldInput.Protected) {
		t.Fatal("expected exactly one removed atom and a new Unit identity")
	}
	for i, p := range oldInput.Protected {
		if i == 48 {
			if p.Token != "⟦P48⟧" || p.Role != "atom" || p.Raw != "album" {
				t.Fatal("unexpected released atom", p)
			}
			continue
		}
		j := i
		if i > 48 {
			j--
		}
		q := newInput.Protected[j]
		p.Token = q.Token
		if !reflect.DeepEqual(p, q) {
			t.Fatalf("protected payload or binding changed at %d", i)
		}
	}
	baseline, err := next.RebaseRevisionPredecessor(old, raw)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := next.Restore(string(baseline)); err != nil || !bytes.Equal(got, candidate) {
		t.Fatal("rebased candidate byte identity", err)
	}
	const phrase = "获取指定的 album。"
	if bytes.Count(baseline, []byte(phrase)) != 1 || !bytes.Contains(baseline, []byte("⟦P47⟧ "+phrase)) {
		t.Fatal("expected the exact editable noun beside the protected AlbumByID")
	}
	translated := bytes.Replace(baseline, []byte(phrase), []byte("获取指定的专辑。"), 1)
	if got, err := next.Restore(string(translated)); err != nil || !bytes.Equal(got, bytes.Replace(candidate, []byte(phrase), []byte("获取指定的专辑。"), 1)) {
		t.Fatal("the noun edit changed outside reviewed locality", err)
	}
	for _, edit := range [][2]string{{"AlbumByID", "OtherAPI"}, {"var album Album", "var other Album"}, {"SELECT * FROM album", "DELETE FROM album"}, {"return album, nil", "return nil"}} {
		found := false
		for _, p := range newInput.Protected {
			if !strings.Contains(p.Raw, edit[0]) {
				continue
			}
			found = true
			bad := strings.Replace(string(translated), p.Token, strings.Replace(p.Raw, edit[0], edit[1], 1), 1)
			if _, err := next.Restore(bad); err == nil {
				t.Fatalf("protected edit accepted: %q", edit[0])
			}
		}
		if !found {
			t.Fatalf("fixture has no protected occurrence of %q", edit[0])
		}
	}
	if _, err := next.Restore(strings.Replace(string(translated), "获取指定的专辑。", "获取指定的 album()。", 1)); err == nil {
		t.Fatal("the noun slot admitted a new call expression")
	}

	// Exercise the ordinary QC successor contract in an isolated fixture
	// with the frozen 087 Page, its exact raw/candidate, and the QC034 finding.
	root := siteFixture(t, "current-authorization-fresh-fixture", "docs/RETRANSLATION_RUNBOOK.md", "docs/TRANSLATION_QUALITY_REVIEW.md", "docs/TRANSLATION_UNIT_REPLACEMENT.md", "docs/LANGUAGE_DEFECT_EXHAUSTION.md")
	writeFixture(t, root, sourcePath, source)
	const pkg = "teaching-replacement-fixture"
	pkgSHA := digest([]byte(pkg))
	catalog := func(a PageAdapter) *i18n.Catalog {
		c := &i18n.Catalog{}
		u := i18n.TranslationUnit{ID: a.Document.Units[0].ID, Kind: i18n.UnitKindPage, SourcePath: sourcePath, SourceSHA256: frozen.SourceSHA, Source: source}
		if err := c.RegisterTranslationPackage(i18n.TranslationPackageDescriptor{ID: pkg, AuthoritySHA256: pkgSHA, Units: []i18n.AdaptedTranslationUnit{{Unit: u, Adapter: a, StableIndex: 26, Route: frozen.Route}}}); err != nil {
			t.Fatal(err)
		}
		if err := c.UseTranslationPackage(pkg); err != nil {
			t.Fatal(err)
		}
		AttachPageReplacementResolver(c)
		return c
	}
	previousCatalog, currentCatalog := catalog(old), catalog(next)
	if _, err := i18n.ExportRetranslationBatch(root, previousCatalog, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, BatchID: predecessor, UnitIDs: []string{oldID}}); err != nil {
		t.Fatal(err)
	}
	original, _, err := i18n.ExportTranslationUnitGenerationBundle(root, previousCatalog, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: predecessor})
	if err != nil {
		t.Fatal(err)
	}
	surfaceImport(t, root, previousCatalog, original, map[string][]byte{oldID: raw})
	if p, err := i18n.ProcessRetranslationBatch(root, previousCatalog, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: predecessor}); err != nil || p.ValidationPassed != 1 {
		t.Fatal(p, err)
	}
	if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, previousCatalog, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: snapshotID}); err != nil {
		t.Fatal(err)
	}
	if _, err := i18n.RecordQualityCheckResults(root, previousCatalog, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: snapshotID, ReviewerSession: "synthetic-independent-reviewer", UnitIDs: []string{oldID}, Rating: "B", Finding: finding}); err != nil {
		t.Fatal(err)
	}
	historical := freezeReplacementFixture(t, root, HistoricalPageRepresentations{Package: pkg, PackageSHA256: pkgSHA, Documents: []Document{frozen}})
	resolution, err := resolvePageReplacements(root, currentCatalog, historical)
	if err != nil {
		t.Fatal(err)
	}
	mapping := resolution.Units[oldID]
	proof := i18n.RepresentationNecessityProof{Reason: "protected-natural-language-unrepresentable", Units: []i18n.RepresentationNecessityUnit{{Replacement: mapping, Rating: "B", FindingSHA256: digest([]byte(finding))}}}
	proofBytes, err := json.Marshal(proof)
	if err != nil {
		t.Fatal(err)
	}
	const proofPath = "engineering/teaching-noun-necessity.json"
	writeFixture(t, root, proofPath, proofBytes)
	const reopenID = "teaching-noun-successor"
	ids := []string{newInput.ID}
	receipt, _, err := i18n.RecordQualityCheckSurfaceReopen(root, currentCatalog, i18n.QualityCheckSurfaceReopenOptions{AuthoritySource: "quality-check", Locale: "zh-CN", ReopenID: reopenID, PreviousSnapshotID: snapshotID, PreviousRating: "B", Finding: finding, UnitIDs: ids, HistoricalDocuments: historical, RepresentationProof: i18n.GlossaryArchiveReference{Path: proofPath, SHA256: digest(proofBytes)}})
	if err != nil {
		t.Fatal(err)
	}
	if len(receipt.Units) != 1 || receipt.PreviousSnapshotID != snapshotID {
		t.Fatal("changed QC predecessor scope", receipt)
	}
	entry := receipt.Units[0]
	if entry.UnitID != newInput.ID || entry.PreviousRating != "B" || entry.Finding != finding || entry.Snapshot.UnitID != oldID || entry.Snapshot.SelectedBatchID != predecessor || entry.Snapshot.Attempt != 1 || entry.Snapshot.CandidateSHA256 != candidateSHA {
		t.Fatal("lost QC finding or 087 predecessor identity", entry)
	}
	successor, err := i18n.ExportRetranslationBatch(root, currentCatalog, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, BatchID: "chatgpt-zh-CN-090", UnitIDs: ids, AllowReexport: true, PreviousSnapshotID: snapshotID, SurfaceReopenID: reopenID})
	if err != nil {
		t.Fatal(err)
	}
	bundle, manifest, err := i18n.ExportTranslationUnitGenerationBundle(root, currentCatalog, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: successor.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.ExpectedOutputs) != 1 || manifest.ExpectedOutputs[0].UnitID != newInput.ID {
		t.Fatal("successor Bundle scope changed", manifest.ExpectedOutputs)
	}
	files, err := i18n.ReadTransportBundle(bundle, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	name = filepath.Base(manifest.ExpectedOutputs[0].BundlePath)
	if !bytes.Equal(files["formal/protected-candidates/"+name], baseline) || !bytes.Equal(files["formal/historical-protected-candidates/"+name], raw) || !bytes.Equal(files["formal/candidates/"+name], candidate) {
		t.Fatal("successor Bundle lost exact rebase or historical bytes")
	}
	if checked, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, currentCatalog, bundle); err != nil || checked.InputIdentitySHA256 != manifest.InputIdentitySHA256 {
		t.Fatal("successor Bundle current-check disagrees with export", err)
	}
}
