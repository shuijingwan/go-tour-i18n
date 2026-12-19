package sitecontent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/languageaudit"
)

type surfaceCommentRetryFixturePage struct {
	boundaryRetryFixturePage
	auditUnavailable *bool
}

func (a surfaceCommentRetryFixturePage) BridgeContextReferences(root string) ([]i18n.GlossaryArchiveReference, error) {
	ref, err := ReferenceFile(root, a.Document.Path)
	if err != nil {
		return nil, err
	}
	return []i18n.GlossaryArchiveReference{{Path: ref.Path, SHA256: ref.SHA256}}, nil
}

func (a surfaceCommentRetryFixturePage) LanguageAuditDocuments(candidate []byte) (languageaudit.Document, languageaudit.Document, error) {
	if *a.auditUnavailable {
		return languageaudit.Document{}, languageaudit.Document{}, fmt.Errorf("fixture language audit unavailable")
	}
	return a.PageAdapter.LanguageAuditDocuments(candidate)
}

func (a surfaceCommentRetryFixturePage) ProveOrdinaryRetrySpacing(raw, _, candidate []byte, defects []languageaudit.Diagnostic) ([]byte, error) {
	// The synthetic boundary space is absent from the underlying Page inverse.
	restored, err := a.PageAdapter.Restore(string(raw))
	if err != nil {
		return nil, err
	}
	return a.PageAdapter.ProveOrdinaryRetrySpacing(raw, restored, candidate, defects)
}

func TestSurfaceCommentRetryInvocation(t *testing.T) {
	t.Run("comment only", func(t *testing.T) { testSurfaceCommentRetryInvocation(t, false, "") })
	t.Run("masked language defect", func(t *testing.T) { testSurfaceCommentRetryInvocation(t, true, "") })
}

func TestSurfaceCommentRetryOrdinaryBridge(t *testing.T) {
	for _, kind := range []string{"mapped-token", "boundary-only"} {
		t.Run(kind, func(t *testing.T) { testSurfaceCommentRetryInvocation(t, false, kind) })
	}
}

func testSurfaceCommentRetryInvocation(t *testing.T, maskedDefect bool, bridgeKind string) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	finish := contentidentity.BeginMemoization()
	defer finish()
	const locale = "zh-CN"
	source := "# Comment retry\n\nUnrelated prose remains unchanged.\n\nRead [Go](/doc/) for details.\n\n```go\npackage p\nconst message = \"literal\"\nvar name string\n// Associate message with name.\n// Capture connection properties.\n//go:generate echo keep\nfunc f() string { return message }\n```\n"
	oldBody, newBody, bodyPrefix := "Associate message with name.", "将 message 与 name.", "Associate "
	if bridgeKind == "boundary-only" {
		source = strings.Replace(source, oldBody, "Explain the selected value.", 1)
		oldBody, newBody, bodyPrefix = "Explain the selected value.", "说明选中的值。", "Explain "
	}
	root, _, c, _ := replacementPageFixtureSize(t, 1, 1, func(int, []byte) []byte { return []byte(source) })
	for _, p := range []string{"internal/i18n/surface_fresh_generation.go", "internal/i18n/page_boundary_candidate.go", "internal/sitecontent/page_boundary_candidate.go", "internal/i18n/surface_comment_retry.go", "internal/i18n/surface_retry_language_first.go", "internal/sitecontent/surface_retry_spacing.go"} {
		writeFixture(t, root, p, mustReadFixture(t, repositoryRoot(t), p))
	}
	if bridgeKind != "" {
		for _, p := range []string{"internal/i18n/same_unit_bridge.go", "internal/sitecontent/same_unit_bridge.go", "internal/i18n/surface_same_unit_bridge.go", "internal/sitecontent/surface_same_unit_bridge.go", "internal/sitecontent/comment_revision_transport.go"} {
			writeFixture(t, root, p, mustReadFixture(t, repositoryRoot(t), p))
		}
	}
	id := c.TranslationScope[0]
	auditUnavailable := false
	a := surfaceCommentRetryFixturePage{boundaryRetryFixturePage{c.Adapted[0].Adapter.(PageAdapter)}, &auditUnavailable}
	c.Adapted[0].Adapter, c.TranslationPackages[0].Units[0].Adapter = a, a
	seed, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: locale, Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}})
	if err != nil {
		t.Fatal(err)
	}
	readBundle := func(b []byte) map[string][]byte {
		t.Helper()
		f, err := i18n.ReadTransportBundle(b, i18n.TranslationUnitGenerationBundleMaxFiles, i18n.TranslationUnitGenerationBundleMaxBytes)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	b, m, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: locale, BatchID: seed.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	name := filepath.Base(m.ExpectedOutputs[0].BundlePath)
	input := "formal/inputs/" + name
	sourceRaw := readBundle(b)[input]
	secondary := bytes.Replace(sourceRaw, []byte("Capture connection properties."), []byte("保留另一条说明。"), 1)
	seedRaw := bytes.Replace(secondary, []byte("Associate "), []byte("将 "), 1)
	seedRaw = bytes.Replace(seedRaw, []byte(" with "), []byte(" 与 "), 1)
	if bridgeKind == "boundary-only" {
		seedRaw = bytes.Replace(secondary, []byte(oldBody), []byte(newBody), 1)
	}
	surfaceImport(t, root, c, b, map[string][]byte{id: seedRaw})
	if result, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: locale, BatchID: seed.BatchID}); err != nil || result.ValidationPassed != 1 {
		t.Fatal("accepted seed", result, err)
	}
	f := surfaceFinalize(t, root, c, "comment-retry-seed", "", []string{id})
	build := surfaceBuilder(t, root, c, &f)
	attachIntegratedSurfaceAuthority(c, build)
	closure := surfaceDescriptorClosure(t, root, c, f.SnapshotID)
	const finding = "Complete the teaching comment."
	review, _ := surfaceReceipt(t, root, c, build, []Reference{closure}, "comment-retry-surface-review", "failed", []SurfaceFinding{{
		ID: f.Units[0].Snapshot.SourcePath, Finding: finding, Class: i18n.SurfaceTranslationUnitLanguage,
		Artifacts: []i18n.SurfaceCandidateArtifact{{SnapshotID: f.SnapshotID, Unit: f.Units[0].Snapshot}},
	}})
	const reopenID = "comment-retry-surface-reopen"
	if _, _, err := i18n.RecordQualityCheckSurfaceReopen(root, c, i18n.QualityCheckSurfaceReopenOptions{
		Locale: locale, ReopenID: reopenID, PreviousSnapshotID: f.SnapshotID,
		SurfaceReviewID: review.ReviewID, Finding: finding, UnitIDs: []string{id}, IntegratedSurface: true,
	}); err != nil {
		t.Fatal(err)
	}
	batch, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{
		Locale: locale, Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id},
		PreviousSnapshotID: f.SnapshotID, SurfaceReopenID: reopenID, AllowReexport: true, UnitKind: i18n.UnitKindPage,
	})
	if err != nil {
		t.Fatal(err)
	}
	b, _, err = i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: locale, BatchID: batch.BatchID, FreshSurfaceGeneration: true})
	if err != nil {
		t.Fatal(err)
	}
	failedRaw := bytes.Replace(secondary, []byte("Unrelated prose remains unchanged."), []byte("Fixture boundary sentence."), 1)
	if maskedDefect {
		failedRaw = bytes.Replace(failedRaw, []byte("Read "), []byte("参阅"), 1)
		failedRaw = bytes.Replace(failedRaw, []byte(" for details."), []byte(" 了解细节。"), 1)
	}
	surfaceImport(t, root, c, b, map[string][]byte{id: failedRaw})
	if result, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: locale, BatchID: batch.BatchID}); err != nil || result.ValidationFailed != 1 {
		t.Fatal("initial boundary failure", result, err)
	}

	target := []i18n.RetryHandoffTarget{{UnitID: id, Mode: "ordinary"}}
	handoff, _, err := i18n.ExportRetryHandoffForUnits(root, c, locale, batch.BatchID, 2, target)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeFixture(t, dir, name, failedRaw)
	if _, err := i18n.ImportRetryHandoffOutputDirectory(root, c, handoff, "chatgpt", i18n.FormalChatGPTGenerationModel, dir); err != nil {
		t.Fatal(err)
	}
	retry := i18n.RetranslationRetryOptions{Locale: locale, BatchID: batch.BatchID, UnitID: id}
	if result, err := i18n.ProcessRetranslationRetry(root, c, retry); err != nil || result.ValidationFailed != 1 ||
		!strings.Contains(result.Units[0].Error, "non-English teaching-comment exact source carry") {
		t.Fatal("expected the exact comment carry after v1 normalization", result, err)
	}
	baseline := mustReadFixture(t, root, batch.BatchPath+"/candidates/"+name)
	if !bytes.Contains(baseline, []byte("Fixture boundary sentence.\n\n")) {
		t.Fatal("previous candidate was not normalized")
	}

	next := 3
	candidatePath := batch.BatchPath + "/candidates/" + name
	if maskedDefect {
		options := i18n.GenerationBundleOptions{Locale: locale, BatchID: batch.BatchID, UnitID: id}
		auditUnavailable = true
		if _, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, options); err == nil || !strings.Contains(err.Error(), "fixture language audit unavailable") {
			t.Fatal("failed audit must stop editor selection", err)
		}
		auditUnavailable = false
		writeFixture(t, root, candidatePath, append(bytes.Clone(baseline), ' '))
		if _, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, options); err == nil {
			t.Fatal("changed candidate must stop editor selection")
		}
		writeFixture(t, root, candidatePath, baseline)

		handoff, _, err := i18n.ExportRetryHandoffForUnits(root, c, locale, batch.BatchID, next, target)
		if err != nil {
			t.Fatal(err)
		}
		_, bundles, err := i18n.ReadRetryHandoff(handoff)
		if err != nil || len(bundles) != 1 {
			t.Fatal("language-first retry Handoff", err)
		}
		member := readBundle(bundles[0])
		context := string(member["generation-context.json"])
		if member["formal/comment-revision-transport/"+name+".json"] != nil ||
			!strings.Contains(context, "Language-first ordinary Page retry") ||
			!strings.Contains(context, "script-adjacency") ||
			!strings.Contains(context, "page-boundary-ascii-space/v1") ||
			!bytes.Equal(member["formal/retry/predecessor-response.article"], failedRaw) ||
			!bytes.Equal(member[input], sourceRaw) {
			t.Fatal("masked prose defect did not select the exact ordinary editor", context)
		}
		if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, bundles[0]); err != nil {
			t.Fatal("language-first member currentness", err)
		}
		writeFixture(t, dir, name, bytes.Replace(failedRaw, []byte("参阅"), []byte("参阅 "), 1))
		if _, err := i18n.ImportRetryHandoffOutputDirectory(root, c, handoff, "chatgpt", i18n.FormalChatGPTGenerationModel, dir); err != nil {
			t.Fatal("ordinary Import must allow the remaining comment failure", err)
		}
		result, err := i18n.ProcessRetranslationRetry(root, c, retry)
		if err != nil || result.ValidationFailed != 1 ||
			!strings.Contains(result.Units[0].Error, "non-English teaching-comment exact source carry") {
			t.Fatal("ordinary retry must record the remaining comment failure", result, err)
		}
		want := bytes.Replace(baseline, []byte("参阅"), []byte("参阅 "), 1)
		baseline = mustReadFixture(t, root, candidatePath)
		if !bytes.Equal(baseline, want) {
			t.Fatal("ordinary retry changed other candidate bytes")
		}
		next++
	}

	handoff, h, err := i18n.ExportRetryHandoffForUnits(root, c, locale, batch.BatchID, next, target)
	if err != nil {
		t.Fatal(err)
	}
	_, bundles, err := i18n.ReadRetryHandoff(handoff)
	if err != nil || len(bundles) != 1 {
		t.Fatal("comment retry transport", err)
	}
	if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, bundles[0]); err != nil {
		t.Fatal("comment retry member currentness", err)
	}
	frozen := readBundle(bundles[0])
	if !bytes.Equal(frozen[input], sourceRaw) || !bytes.Contains(frozen["generation-context.json"], []byte("page-boundary-ascii-space/v1")) {
		t.Fatal("frozen input or byte policy changed")
	}
	var p i18n.CommentRevisionTransport
	if err := json.Unmarshal(frozen["formal/comment-revision-transport/"+name+".json"], &p); err != nil ||
		len(p.Slots) != 1 || (len(p.Slots[0].Tokens) == 0) != (bridgeKind == "boundary-only") || p.CandidateSHA256 != digest(baseline) ||
		!strings.Contains(p.Reopen.Path, reopenID) || !strings.Contains(p.Slots[0].Text, bodyPrefix) ||
		strings.Contains(p.Text, "保留另一条说明") {
		t.Fatal("unexpected body projection", err, p.Slots)
	}
	// Editing the sole slot retains its existing identifier tokens.
	slot := strings.Replace(p.Slots[0].Text, "Associate ", "将 ", 1)
	slot = strings.Replace(slot, " with ", " 与 ", 1)
	if bridgeKind == "boundary-only" {
		slot = newBody
	}
	response := []byte(p.Boundaries[0] + slot + p.Boundaries[1] + "\n")
	badOutputs := [][]byte{
		append([]byte("outside"), response...),
		[]byte(strings.Replace(string(response), p.Boundaries[1], "attempt to replace other code", 1)),
	}
	if len(p.Slots[0].Tokens) > 0 {
		badOutputs = append(badOutputs, []byte(strings.Replace(string(response), p.Slots[0].Tokens[0], "changedIdentifier", 1)))
	}
	for _, bad := range badOutputs {
		writeFixture(t, dir, name, bad)
		if _, err := i18n.ImportRetryHandoffOutputDirectory(root, c, handoff, "chatgpt", i18n.FormalChatGPTGenerationModel, dir); err == nil {
			t.Fatal("invalid comment projection output imported")
		}
	}
	writeFixture(t, dir, name, response)
	previousValidation := mustReadFixture(t, root, batch.BatchPath+"/validation/"+id+".json")
	previousPath := fmt.Sprintf("%s/retries/%s/attempt-%03d", batch.BatchPath, id, next-1)
	previousRaw := mustReadFixture(t, root, previousPath+".article")
	imported, err := i18n.ImportRetryHandoffOutputDirectory(root, c, handoff, "chatgpt", i18n.FormalChatGPTGenerationModel, dir)
	if err != nil || len(imported) != 1 || imported[0].GenerationBundleSHA256 != h.Members[0].BundleSHA256 {
		t.Fatal("comment retry import provenance", imported, err)
	}
	if result, err := i18n.ProcessRetranslationRetry(root, c, retry); err != nil || result.ValidationPassed != 1 {
		t.Fatal("normalized comment retry publication", result, err)
	}
	want := bytes.Replace(baseline, []byte(oldBody), []byte(newBody), 1)
	if got := mustReadFixture(t, root, batch.BatchPath+"/candidates/"+name); !bytes.Equal(got, want) {
		t.Fatal("publication changed bytes outside the authorized body")
	}
	if !bytes.Equal(previousRaw, mustReadFixture(t, root, previousPath+".article")) ||
		!bytes.Equal(previousValidation, mustReadFixture(t, root, previousPath+"-validation.json")) {
		t.Fatal("previous attempt evidence changed")
	}
	const snapshot = "comment-retry-candidate"
	if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: locale, SnapshotID: snapshot}); err != nil {
		t.Fatal("comment retry candidate reconstruction", err)
	}
	preflight, err := i18n.BuildQualityCheckPreflight(root, c, i18n.QualityCheckPreflightOptions{Locale: locale, SnapshotID: snapshot, PreviousSnapshotID: f.SnapshotID})
	if err != nil || preflight.QualityCheckRequiredCount != 1 || preflight.CarryForwardCount != 0 {
		t.Fatal("comment retry bypassed independent QC", preflight, err)
	}
	if bridgeKind != "" {
		confirmSurfaceCommentRetryBridge(t, root, c, id, snapshot, f.SnapshotID, p.Reopen.Path, want, bridgeKind == "boundary-only")
	}
}

func confirmSurfaceCommentRetryBridge(t *testing.T, root string, c *i18n.Catalog, id, snapshot, previous, reopen string, want []byte, inheritedRetry bool) {
	t.Helper()
	const locale, finding = "zh-CN", "Revise the independent QC prose finding."
	if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: locale, SnapshotID: snapshot, PreviousSnapshotID: previous, ReviewerSession: "later-independent-comment-qc", UnitIDs: []string{id}, Rating: "B", Finding: finding}); err != nil {
		t.Fatal(err)
	}
	base := "data/quality-check-snapshots/" + locale + "/" + snapshot + "/"
	read := func(p string) []byte { return mustReadFixture(t, root, p) }
	evidence := base + "quality-check-results.json"
	o := i18n.SameUnitBridgeOptions{Locale: locale, ContentPackage: c.TranslationPackages[0].ID, BridgeID: "surface-comment-ordinary-bridge", PreviousSnapshotID: snapshot, SnapshotSHA256: digest(read(base + "manifest.json")), ReviewerEvidence: i18n.GlossaryArchiveReference{Path: evidence, SHA256: digest(read(evidence))}, UnitIDs: []string{id}}
	plan, err := i18n.PrepareSameUnitRepresentationBridge(root, c, o)
	if err != nil {
		t.Fatal(err)
	}
	binding := plan.Receipt.SameUnitBridge.Bindings[0]
	if plan.Recorded || plan.Mutation != "none" || plan.Receipt.Units[0].Finding != finding ||
		binding.TransportMember != "formal/comment-revision-transport/"+id+".article.json" ||
		!strings.Contains(binding.Template, "Fixture boundary sentence.") ||
		plan.Receipt.Units[0].Snapshot.CandidateSHA256 != digest(want) {
		t.Fatal("incorrect ordinary bridge or historical identity")
	}
	var originalReopen i18n.QualityCheckSurfaceReopen
	if err := json.Unmarshal(read(reopen), &originalReopen); err != nil || originalReopen.IntegratedAuthority == nil {
		t.Fatal("fixture original Surface authority", err)
	}
	for _, p := range []string{binding.Raw.Path, binding.Archive.Path, reopen, plan.Receipt.Units[0].Snapshot.SourcePath, originalReopen.PreviousFinalizationPath, originalReopen.IntegratedAuthority.Evidence.Path} {
		t.Run("drift-"+filepath.Base(p), func(t *testing.T) {
			before := read(p)
			defer writeFixture(t, root, p, before)
			writeFixture(t, root, p, append(bytes.Clone(before), ' '))
			if _, err := i18n.PrepareSameUnitRepresentationBridge(root, c, o); err == nil {
				t.Fatal("historical dependency drift accepted:", p)
			}
		})
	}
	t.Run("rehashed-comment-mapping", func(t *testing.T) {
		ib := read(binding.Import.Path)
		defer writeFixture(t, root, binding.Import.Path, ib)
		var receipt i18n.GenerationResultBundleManifest
		if err := json.Unmarshal(ib, &receipt); err != nil {
			t.Fatal(err)
		}
		files, err := i18n.ReadTransportBundle(read(binding.Archive.Path), i18n.TranslationUnitGenerationBundleMaxFiles, i18n.TranslationUnitGenerationBundleMaxBytes)
		if err != nil {
			t.Fatal(err)
		}
		var gm i18n.GenerationBundleManifest
		var projection i18n.CommentRevisionTransport
		if err := json.Unmarshal(files["manifest.json"], &gm); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(files[binding.TransportMember], &projection); err != nil {
			t.Fatal(err)
		}
		if len(projection.Slots[0].OriginalTokens) != 0 {
			projection.Slots[0].OriginalTokens[0] += "tampered"
		} else {
			projection.Boundaries[0] += "tampered"
		}
		files[binding.TransportMember], _ = json.Marshal(projection)
		var identity strings.Builder
		var entries []i18n.TransportBundleEntry
		for i, f := range gm.Files {
			b := files[f.BundlePath]
			gm.Files[i] = i18n.NewTransportBundleFile(f.BundlePath, f.RepositoryPath, b)
			identity.WriteString(f.BundlePath + "\x00" + gm.Files[i].SHA256 + "\x00")
			entries = append(entries, i18n.TransportBundleEntry{Path: f.BundlePath, Data: b})
		}
		gm.InputIdentitySHA256 = digest([]byte(identity.String()))
		mb, _ := json.Marshal(gm)
		bundle, err := i18n.WriteDeterministicTransportBundle(mb, entries)
		if err != nil {
			t.Fatal(err)
		}
		receipt.GenerationManifest = i18n.NewTransportBundleFile("generation-manifest.json", "", mb)
		receipt.GenerationBundleSHA256, receipt.InputIdentitySHA256 = digest(bundle), gm.InputIdentitySHA256
		writeFixture(t, root, "data/generation-archives/"+locale+"/"+receipt.GenerationBundleSHA256+".zip", bundle)
		b, _ := json.MarshalIndent(receipt, "", "  ")
		writeFixture(t, root, binding.Import.Path, append(b, '\n'))
		if _, err := i18n.PrepareSameUnitRepresentationBridge(root, c, o); err == nil || !strings.Contains(err.Error(), "comment retry archived projection changed") {
			t.Fatal("rehashed mapping did not fail at the canonical projection check", err)
		}
	})
	// Install the plan only in the disposable fixture. A successor Snapshot
	// must independently reconstruct the exact frozen decoder from that proof.
	receipt, err := json.Marshal(plan.Receipt)
	if err != nil || digest(append(receipt, '\n')) != plan.ReceiptSHA256 {
		t.Fatal("fixture receipt encoding", err)
	}
	writeFixture(t, root, plan.ReceiptPath, append(receipt, '\n'))
	next, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: locale, Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}, AllowReexport: true, PreviousSnapshotID: snapshot, RepresentationBridgeID: o.BridgeID})
	if err != nil {
		t.Fatal(err)
	}
	bundle, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: locale, BatchID: next.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	surfaceImport(t, root, c, bundle, map[string][]byte{id: []byte(binding.Template)})
	result, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: locale, BatchID: next.BatchID})
	if err != nil || result.ValidationPassed != 1 {
		t.Fatal("ordinary template processing", result, err)
	}
	frozen, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: locale, SnapshotID: "comment-bridge-successor"})
	if err != nil || frozen.Units[0].CandidateSHA256 != digest(want) || frozen.Units[0].SelectedBatchID != next.BatchID {
		t.Fatal("frozen bridge did not reconstruct the exact ordinary decoder", err)
	}
	if inheritedRetry {
		testInheritedEditableWhitespaceRetry(t, root, c, id, snapshot, frozen.SnapshotID)
	}
}

func testInheritedEditableWhitespaceRetry(t *testing.T, root string, c *i18n.Catalog, id, previous, snapshot string) {
	t.Helper()
	const locale = "zh-CN"
	if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{
		Locale: locale, SnapshotID: snapshot, PreviousSnapshotID: previous, ReviewerSession: "independent-editor-qc",
		UnitIDs: []string{id}, Rating: "B", Finding: "Revise the selected sentence.",
	}); err != nil {
		t.Fatal(err)
	}
	batch, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{
		Locale: locale, Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}, AllowReexport: true, PreviousSnapshotID: snapshot,
	})
	if err != nil {
		t.Fatal(err)
	}
	bundle, gm, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: locale, BatchID: batch.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	name := filepath.Base(gm.ExpectedOutputs[0].BundlePath)
	files, err := i18n.ReadTransportBundle(bundle, i18n.TranslationUnitGenerationBundleMaxFiles, i18n.TranslationUnitGenerationBundleMaxBytes)
	if err != nil || len(files["formal/current-revision-transport/"+id+".json"]) == 0 || files["formal/representation-lineage/"+id+".json"] != nil {
		t.Fatal("requires the current editor without an inherited bridge", err)
	}
	template := files["formal/protected-candidates/"+name]
	clean := bytes.Replace(template, []byte("Fixture boundary sentence."), []byte("Revised fixture sentence."), 1)
	bad := bytes.Replace(clean, []byte("Revised fixture sentence."), []byte("Revised fixture sentence. "), 1)
	if bytes.Equal(bad, clean) || bytes.Equal(clean, template) {
		t.Fatal("missing editable prose in current editor template")
	}
	surfaceImport(t, root, c, bundle, map[string][]byte{id: bad})
	result, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: locale, BatchID: batch.BatchID})
	if err != nil || result.ValidationFailed != 1 || !strings.HasPrefix(result.Units[0].Error, "candidate has trailing whitespace at line ") {
		t.Fatal("expected exact editable-tail failure", result, err)
	}
	targets := []i18n.RetryHandoffTarget{{UnitID: id, Mode: "ordinary"}}
	candidatePath := batch.BatchPath + "/candidates/" + name
	candidate := mustReadFixture(t, root, candidatePath)
	writeFixture(t, root, candidatePath, append(bytes.Clone(candidate), ' '))
	if _, _, err := i18n.ExportRetryHandoffForUnits(root, c, locale, batch.BatchID, 2, targets); err == nil || !strings.Contains(err.Error(), "does not restore the failed candidate") {
		t.Fatal("changed failed candidate did not stop ordinary retry", err)
	}
	writeFixture(t, root, candidatePath, candidate)
	t.Run("invalid-import-binding", func(t *testing.T) {
		path := batch.BatchPath + "/generation-imports/initial-manifest.json"
		original := mustReadFixture(t, root, path)
		defer writeFixture(t, root, path, original)
		var receipt i18n.GenerationResultBundleManifest
		if err := json.Unmarshal(original, &receipt); err != nil {
			t.Fatal(err)
		}
		receipt.Outputs[0].SHA256 = digest(clean)
		mutated, err := json.MarshalIndent(receipt, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, path, append(mutated, '\n'))
		if _, _, err := i18n.ExportRetryHandoffForUnits(root, c, locale, batch.BatchID, 2, targets); err == nil {
			t.Fatal("ordinary retry accepted a rebound raw digest")
		}
	})
	handoff, _, err := i18n.ExportRetryHandoffForUnits(root, c, locale, batch.BatchID, 2, targets)
	if err != nil {
		t.Fatal(err)
	}
	staging := t.TempDir()
	writeFixture(t, staging, name, clean)
	if _, err := i18n.ImportRetryHandoffOutputDirectory(root, c, handoff, "chatgpt", i18n.FormalChatGPTGenerationModel, staging); err != nil {
		t.Fatal(err)
	}
	if result, err = i18n.ProcessRetranslationRetry(root, c, i18n.RetranslationRetryOptions{Locale: locale, BatchID: batch.BatchID, UnitID: id}); err != nil || result.ValidationPassed != 1 {
		t.Fatal("failed ordinary retry through current editor", result, err)
	}
	want := bytes.Replace(candidate, []byte("Revised fixture sentence. \n"), []byte("Revised fixture sentence.\n"), 1)
	if bytes.Equal(candidate, want) || !bytes.Equal(want, mustReadFixture(t, root, candidatePath)) {
		t.Fatal("ordinary repair changed bytes outside the editable suffix")
	}
	final, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: locale, SnapshotID: "comment-bridge-ordinary-retry"})
	if err != nil || final.Units[0].Attempt != 2 || final.Units[0].CandidateSHA256 != digest(want) {
		t.Fatal("Snapshot did not verify the exact passed retry", err)
	}
}
