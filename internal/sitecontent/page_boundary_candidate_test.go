package sitecontent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestPageBoundaryCandidateNormalization(t *testing.T) {
	for _, tc := range []struct {
		name, ext, source string
		change            bool
	}{
		{"ordinary HTML paragraph", ".html", "<p>Plain prose. \n</p>\n", true},
		{"ordinary Markdown paragraphs", ".md", "Plain prose. \n\nOther prose. \n\n", true},
		{"Markdown hard break", ".md", "Plain prose.  \nOther prose.\n", false},
		{"Markdown fenced code", ".md", "Plain prose.\n\n```text\ncode \n```\n", false},
		{"inline literal", ".md", "Plain prose `code `\n\nOther prose.\n", false},
		{"HTML pre", ".html", "<pre>Literal code \n</pre>\n<p>Plain prose.</p>\n", false},
		{"HTML styled paragraph", ".html", "<p style=\"white-space: pre\">Plain prose. \n</p>\n", false},
		{"HTML enclosing element", ".html", "<div class=\"whitespace\"><p>Plain prose. \n</p></div>\n", false},
		{"HTML attribute", ".html", "<p><a href=\"https://example.test\" title=\"Label \n\">Plain prose.</a></p>\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte("<!--{\"Title\":\"Test page\"}-->\n\n" + tc.source)
			d, err := ParseWorkflowDocument(Source{Path: "_content/doc/test" + tc.ext, Kind: "page", SHA256: digest(src)}, src, 1)
			if err != nil {
				t.Fatal(err)
			}
			a := PageAdapter{*d, src}
			if a.HasPageBoundarySpace() != tc.change {
				t.Fatal("initial admission differs from source proof")
			}
			input, _, err := a.ProtectedInput(nil)
			if err != nil {
				t.Fatal(err)
			}
			raw := []byte(input + "\n")
			restored, err := a.Restore(string(raw))
			if err != nil || !bytes.Equal(restored, src) {
				t.Fatal("ordinary inverse changed", err)
			}
			got, err := a.NormalizePageBoundaryCandidate(raw, restored)
			want := restored
			if tc.change {
				want = bytes.ReplaceAll(restored, []byte(". \n"), []byte(".\n"))
			}
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("materialized %q, want %q: %v", got, want, err)
			}
			if tc.change {
				generatorRaw := bytes.Replace(raw, []byte("Plain prose."), []byte("Plain prose. "), 1)
				generatorRestore, err := a.Restore(string(generatorRaw))
				if err != nil {
					t.Fatal(err)
				}
				failed, err := a.NormalizePageBoundaryCandidate(generatorRaw, generatorRestore)
				if err != nil || !bytes.Contains(failed, []byte("Plain prose.  \n")) {
					t.Fatal("masked unlawful Generator whitespace", err)
				}
				ambiguous := bytes.Replace(raw, []byte("Plain prose."), []byte("Plain prose.\n"), 1)
				if got, err := a.NormalizePageBoundaryCandidate(ambiguous, restored); err != nil || !bytes.Equal(got, restored) {
					t.Fatal("accepted unproved raw-to-source coordinates", err)
				}
			}
		})
	}
}

func TestInitialPageBoundaryRoundTrip(t *testing.T) {
	defer contentidentity.BeginMemoization()()
	const locale, snapshot = "zh-CN", "initial-boundary"
	root, _, c, _ := replacementPageFixtureSize(t, 2, 2, func(i int, src []byte) []byte {
		if i == 1 {
			return []byte("# Page\n\nPlain prose. \n\nOther prose.\n")
		}
		return src
	})
	for _, path := range []string{"internal/i18n/page_boundary_candidate.go", "internal/sitecontent/page_boundary_candidate.go"} {
		writeFixture(t, root, path, mustReadFixture(t, repositoryRoot(t), path))
	}
	batch, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{
		Locale: locale, Generator: i18n.RetranslationGeneratorChatGPT, UnitKind: i18n.UnitKindPage, CompleteInitial: true,
	})
	if err != nil || batch.UnitCount != 2 {
		t.Fatal(batch, err)
	}
	initialBatch := batch.BatchID
	export := func(batch, retry string) ([]byte, map[string][]byte) {
		t.Helper()
		z, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: locale, BatchID: batch, UnitID: retry})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, z); err != nil {
			t.Fatal(err)
		}
		files, err := i18n.ReadTransportBundle(z, 8192, 64<<20)
		if err != nil || batch == initialBatch && !bytes.Contains(files["generation-context.json"], []byte("page-boundary-ascii-space/v1")) {
			t.Fatal("missing invocation policy", err)
		}
		return z, files
	}
	z, files := export(batch.BatchID, "")
	a, b := c.TranslationScope[0], c.TranslationScope[1]
	raw := map[string][]byte{}
	for _, id := range c.TranslationScope {
		raw[id] = files["formal/inputs/"+id+".article"]
	}
	// Generation's own extra space must fail, even beside a proved boundary.
	good := raw[a]
	raw[a] = bytes.Replace(good, []byte("Plain prose."), []byte("Plain prose. "), 1)
	surfaceImport(t, root, c, z, raw)
	if r, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: locale, BatchID: batch.BatchID}); err != nil || r.ValidationFailed != 1 || r.ValidationPassed != 1 {
		t.Fatal(r, err)
	}
	if _, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: locale, BatchID: batch.BatchID, UnitID: a, ProtectedWhitespaceRepair: true}); err == nil {
		t.Fatal("mixed Page and WS1 retry admitted")
	}
	retry, _ := export(batch.BatchID, a)
	raw[a] = good
	surfaceImport(t, root, c, retry, raw)
	if r, err := i18n.ProcessRetranslationRetry(root, c, i18n.RetranslationRetryOptions{Locale: locale, BatchID: batch.BatchID, UnitID: a}); err != nil || r.ValidationPassed != 2 {
		t.Fatal(r, err)
	}
	if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: locale, SnapshotID: snapshot}); err != nil {
		t.Fatal(err)
	}
	if _, err := i18n.RecordQualityCheckJudgments(root, c, i18n.QualityCheckRecordJudgmentsOptions{
		Locale: locale, SnapshotID: snapshot, ReviewerSession: "independent-fixture",
		Judgments: []i18n.QualityCheckJudgment{{UnitID: a, Rating: "B", Finding: "Fixture finding."}, {UnitID: b, Rating: "A"}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := i18n.FinalizeQualityCheck(root, c, i18n.QualityCheckFinalizeOptions{Locale: locale, SnapshotID: snapshot}); err == nil {
		t.Fatal("non-A finalization")
	}
	revision, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: locale, Generator: i18n.RetranslationGeneratorChatGPT, PreviousSnapshotID: snapshot, UnitIDs: []string{a}, AllowReexport: true})
	if err != nil {
		t.Fatal(err)
	}
	z, files = export(revision.BatchID, "")
	template := files["formal/protected-candidates/"+a+".article"]
	if len(files["formal/current-revision-transport/"+a+".json"]) == 0 || !bytes.Contains(template, []byte("Plain prose.")) {
		t.Fatal("lost the current editor for the normalized predecessor")
	}
	raw[a] = bytes.Replace(template, []byte("Plain prose."), []byte("Changed fixture."), 1)
	surfaceImport(t, root, c, z, raw)
	if r, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: locale, BatchID: revision.BatchID}); err != nil || r.ValidationPassed != 1 {
		t.Fatal(r, err)
	}
	surfaceFinalize(t, root, c, "revised-boundary", snapshot, []string{a})
}

func TestPageBoundaryEditableWhitespaceProofRejectsProtectedSuffix(t *testing.T) {
	src := []byte("<!--{\"Title\":\"Test page\"}-->\n\nPlain prose. \n\n```text\nprotected literal \n```\n")
	d, err := ParseWorkflowDocument(Source{Path: "_content/doc/test.md", Kind: "page", SHA256: digest(src)}, src, 1)
	if err != nil {
		t.Fatal(err)
	}
	a := PageAdapter{*d, src}
	raw := []byte(d.Units[0].Source + "\n")
	restored, err := a.Restore(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	normalized, err := a.NormalizePageBoundaryCandidate(raw, restored)
	if err != nil || !bytes.Contains(normalized, []byte("Plain prose.\n\n")) {
		t.Fatal("expected the existing boundary normalization", err)
	}
	if err := a.ProveEditablePageBoundaryWhitespace(raw, restored, normalized); err == nil || !strings.Contains(err.Error(), "protected trailing whitespace") {
		t.Fatal("protected-only continuation did not fail closed", err)
	}
	if err := a.ProveEditableStructuralWhitespace(raw, restored); err == nil || !strings.Contains(err.Error(), "protected trailing whitespace") {
		t.Fatal("ordinary retry admitted a protected suffix", err)
	}
	deleted := bytes.Replace(raw, []byte("⟦P0⟧"), nil, 1)
	if err := a.ProveEditableStructuralWhitespace(deleted, restored); err == nil {
		t.Fatal("ordinary retry proof accepted a changed token set")
	}
}

// The finalized seed needs a passed candidate from before this defect. Keep
// that fixture intact and inject the boundary into only the test invocations.
// The actual Page ownership proof is covered separately above.
type boundaryRetryFixturePage struct{ PageAdapter }

func (a boundaryRetryFixturePage) Restore(raw string) ([]byte, error) {
	b, err := a.PageAdapter.Restore(raw)
	if err == nil && strings.Contains(raw, "Fixture boundary sentence") {
		b = bytes.Replace(b, []byte("Fixture boundary sentence.\n\n"), []byte("Fixture boundary sentence. \n\n"), 1)
	}
	return b, err
}

func (a boundaryRetryFixturePage) NormalizePageBoundaryCandidate(_, b []byte) ([]byte, error) {
	return bytes.Replace(b, []byte("Fixture boundary sentence. \n\n"), []byte("Fixture boundary sentence.\n\n"), 1), nil
}

func (a boundaryRetryFixturePage) ProveEditablePageBoundaryWhitespace(raw, _, normalized []byte) error {
	// The synthetic boundary insertion is absent from PageAdapter's inverse.
	restored, err := a.PageAdapter.Restore(string(raw))
	if err != nil {
		return err
	}
	return a.PageAdapter.ProveEditablePageBoundaryWhitespace(raw, restored, normalized)
}

func (a boundaryRetryFixturePage) Validate(b []byte, g *i18n.Glossary) error {
	if bytes.Contains(b, []byte("Unresolved fixture defect")) {
		return fmt.Errorf("fixture language defect")
	}
	return a.PageAdapter.Validate(b, g)
}

func TestPageBoundaryRetryInvocationContract(t *testing.T) {
	t.Run("initial adoption requires hygiene", func(t *testing.T) {
		testPageBoundaryRetryInvocationContract(t, true)
	})
	t.Run("continued policy with editable whitespace", func(t *testing.T) {
		testPageBoundaryRetryInvocationContract(t, false)
	})
}

type boundaryValidationFixturePage struct{ PageAdapter }

func (a boundaryValidationFixturePage) Validate(b []byte, g *i18n.Glossary) error {
	if bytes.Contains(b, []byte("Unresolved fixture defect")) {
		return fmt.Errorf("fixture language defect")
	}
	return a.PageAdapter.Validate(b, g)
}

func TestOrdinaryQCRevisionPageBoundaryContinuity(t *testing.T) {
	t.Run("ordinary editor with sealed retry", func(t *testing.T) { testOrdinaryQCRevisionPageBoundary(t, false) })
	t.Run("synthetic boundary has no source owner", func(t *testing.T) { testOrdinaryQCRevisionPageBoundary(t, true) })
}

func testOrdinaryQCRevisionPageBoundary(t *testing.T, synthetic bool) {
	t.Helper()
	defer contentidentity.BeginMemoization()()
	const locale, snapshot = "zh-CN", "boundary-ordinary-qc"
	root, c, originalBatch := surfaceCapabilityFixtureSize(t, 2, 2)
	for _, path := range []string{"internal/i18n/surface_fresh_generation.go", "internal/i18n/page_boundary_candidate.go", "internal/sitecontent/page_boundary_candidate.go"} {
		writeFixture(t, root, path, mustReadFixture(t, repositoryRoot(t), path))
	}
	options := i18n.GenerationBundleOptions{Locale: locale, BatchID: originalBatch, FreshSurfaceGeneration: true}
	initial, gm, err := i18n.ExportTranslationUnitGenerationBundle(root, c, options)
	if err != nil {
		t.Fatal(err)
	}
	readBundle := func(b []byte) map[string][]byte {
		t.Helper()
		files, err := i18n.ReadTransportBundle(b, 8192, 128<<20)
		if err != nil {
			t.Fatal(err)
		}
		return files
	}
	files := readBundle(initial)
	a, b := gm.ExpectedOutputs[0], gm.ExpectedOutputs[1]
	raw := map[string][]byte{}
	for i, out := range gm.ExpectedOutputs {
		raw[out.UnitID] = files["formal/inputs/"+filepath.Base(out.BundlePath)]
		page := c.Adapted[i].Adapter.(PageAdapter)
		var adapter i18n.TranslationUnitAdapter = boundaryValidationFixturePage{page}
		if synthetic {
			adapter = boundaryRetryFixturePage{page}
		}
		c.Adapted[i].Adapter, c.TranslationPackages[0].Units[i].Adapter = adapter, adapter
	}
	raw[a.UnitID] = bytes.Replace(raw[a.UnitID], []byte("Unrelated prose remains unchanged."), []byte("Unresolved fixture defect. Fixture boundary sentence."), 1)
	surfaceImport(t, root, c, initial, raw)
	if r, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: locale, BatchID: originalBatch}); err != nil || r.ValidationFailed != 1 {
		t.Fatal("one prior Page must need boundary normalization", r, err)
	}
	retry, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: locale, BatchID: originalBatch, UnitID: a.UnitID})
	if err != nil {
		t.Fatal(err)
	}
	raw[a.UnitID] = bytes.Replace(raw[a.UnitID], []byte("Unresolved fixture defect. "), nil, 1)
	surfaceImport(t, root, c, retry, raw)
	if r, err := i18n.ProcessRetranslationRetry(root, c, i18n.RetranslationRetryOptions{Locale: locale, BatchID: originalBatch, UnitID: a.UnitID}); err != nil || r.ValidationPassed != 2 {
		t.Fatal("normalized predecessor and ordinary sibling must pass", r, err)
	}
	if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: locale, SnapshotID: snapshot}); err != nil {
		t.Fatal(err)
	}
	if _, err := i18n.RecordQualityCheckJudgments(root, c, i18n.QualityCheckRecordJudgmentsOptions{
		Locale: locale, SnapshotID: snapshot, ReviewerSession: "synthetic-independent-reviewer", FullRereview: true,
		Judgments: []i18n.QualityCheckJudgment{
			{UnitID: a.UnitID, Rating: "B", Finding: "Revise the exact fixture prose."},
			{UnitID: b.UnitID, Rating: "C", Finding: "Revise the exact fixture prose."},
		},
	}); err != nil {
		t.Fatal(err)
	}
	revision, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: locale, PreviousSnapshotID: snapshot,
		Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{a.UnitID, b.UnitID}, AllowReexport: true})
	if err != nil {
		t.Fatal(err)
	}
	export := func() ([]byte, error) {
		z, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: locale, BatchID: revision.BatchID})
		return z, err
	}
	z, err := export()
	if synthetic {
		if err == nil || !strings.Contains(err.Error(), "Page boundary source proof mismatch") {
			t.Fatal("synthetic restore mutation granted source ownership", err)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	members := readBundle(z)
	for _, out := range gm.ExpectedOutputs {
		var projection i18n.SurfaceTransportProjection
		if err := json.Unmarshal(members["formal/current-revision-transport/"+out.UnitID+".json"], &projection); err != nil {
			t.Fatal(err)
		}
		u, err := c.Unit(out.UnitID)
		if err != nil {
			t.Fatal(err)
		}
		editor, err := u.Adapter.(boundaryValidationFixturePage).ReadSurfaceTransportProjection(projection.Codec)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(out.BundlePath)
		raw[out.UnitID] = members["formal/protected-candidates/"+name]
		restored, err := editor.Restore(string(raw[out.UnitID]))
		if err != nil || !bytes.Equal(bridgeEOF(restored), members["formal/candidates/"+name]) {
			t.Fatal("current editor lost selected candidate", err)
		}
	}
	var receipt i18n.GenerationResultBundleManifest
	receiptPath := "data/retranslation-runs/" + locale + "/" + originalBatch + "/generation-imports/" + a.UnitID + "-attempt-002-manifest.json"
	if err := json.Unmarshal(mustReadFixture(t, root, receiptPath), &receipt); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{receiptPath, "data/generation-archives/" + locale + "/" + receipt.GenerationBundleSHA256 + ".zip"} {
		t.Run(path, func(t *testing.T) {
			old := mustReadFixture(t, root, path)
			defer writeFixture(t, root, path, old)
			if err := os.Remove(filepath.Join(root, path)); err != nil {
				t.Fatal(err)
			}
			if _, err := export(); err == nil {
				t.Fatal("missing old evidence admitted by QC export")
			}
			writeFixture(t, root, path, append(bytes.Clone(old), ' '))
			if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, z); err == nil {
				t.Fatal("tampered old evidence admitted by current-check")
			}
		})
	}
	if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, z); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []struct{ name, from, to string }{
		{"technical-token", string(regexp.MustCompile(`⟦P[0-9]+⟧`).Find(raw[a.UnitID])), "⟦P99999⟧"},
		{"active-validator", "Fixture boundary sentence.", "Unresolved fixture defect. Fixture boundary sentence."},
		{"editable-whitespace", "Fixture boundary sentence.", "Added fixture line. \n\nFixture boundary sentence."},
	} {
		t.Run(bad.name, func(t *testing.T) {
			if bad.from == "" || !bytes.Contains(raw[a.UnitID], []byte(bad.from)) {
				t.Fatal("invalid output mutation fixture")
			}
			stage := t.TempDir()
			writeFixture(t, stage, filepath.Base(a.BundlePath), bytes.Replace(raw[a.UnitID], []byte(bad.from), []byte(bad.to), 1))
			writeFixture(t, stage, filepath.Base(b.BundlePath), raw[b.UnitID])
			if _, _, err := i18n.PackGenerationResultBundle(root, c, z, "chatgpt", i18n.FormalChatGPTGenerationModel, stage); err == nil {
				t.Fatal("staging accepted invalid policy-bound output")
			}
		})
	}
	sibling := bytes.Clone(raw[b.UnitID])
	raw[a.UnitID] = bytes.Replace(raw[a.UnitID], []byte("Fixture boundary sentence."), []byte("Updated. Fixture boundary sentence."), 1)
	raw[b.UnitID] = bytes.Replace(sibling, []byte("Unrelated prose remains unchanged."), []byte("Fixture boundary sentence. "), 1)
	staging := t.TempDir()
	for _, out := range gm.ExpectedOutputs {
		writeFixture(t, staging, filepath.Base(out.BundlePath), raw[out.UnitID])
	}
	if _, err := i18n.ImportGenerationOutputDirectory(root, c, z, "chatgpt", i18n.FormalChatGPTGenerationModel, staging); err != nil {
		t.Fatal(err)
	}
	result, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: locale, BatchID: revision.BatchID})
	if err != nil || result.ValidationPassed != 1 || result.ValidationFailed != 1 {
		t.Fatal("first Process must apply policy only to the authorized QC Unit", result, err)
	}
	for _, u := range result.Units {
		if (u.UnitID == a.UnitID) != (u.Status == "passed") || (u.UnitID == b.UnitID && !strings.Contains(u.Error, "trailing whitespace")) {
			t.Fatal("mixed QC Page boundary policy leaked or was not applied", u)
		}
	}
	raw[b.UnitID] = bytes.Replace(sibling, []byte("Unrelated prose remains unchanged."), []byte("Updated unrelated prose."), 1)
	retry, _, err = i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: locale, BatchID: revision.BatchID, UnitID: b.UnitID})
	if err != nil {
		t.Fatal(err)
	}
	surfaceImport(t, root, c, retry, raw)
	r, err := i18n.ProcessRetranslationRetry(root, c, i18n.RetranslationRetryOptions{Locale: locale, BatchID: revision.BatchID, UnitID: b.UnitID})
	if err != nil || r.ValidationPassed != 2 {
		t.Fatal("retry of ordinary sibling:", r, err)
	}
	next, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: locale, SnapshotID: "boundary-ordinary-next"})
	if err != nil || next.UnitCount != 2 {
		t.Fatal("normalized successor Snapshot:", next, err)
	}
	scope, err := i18n.BuildQualityCheckScope(root, c, i18n.QualityCheckScopeOptions{Locale: locale, SnapshotID: next.SnapshotID, PreviousSnapshotID: snapshot})
	if err != nil || scope.PendingCount != 2 || scope.CarryForwardCount != 0 {
		t.Fatal("independent re-QC must cover both successors:", scope, err)
	}

}

func TestPageBoundaryCurrentRevisionInverse(t *testing.T) {
	// The ordinary QC editor composes an actual source boundary into its
	// own inverse. A synthetic insertion at Restore time cannot authorize it.
	src := []byte("<!--{\"Title\":\"Test page\"}-->\n\nPlain prose. \n\nOther prose.\n")
	doc, err := ParseWorkflowDocument(Source{Path: "_content/doc/test.md", Kind: "page", SHA256: digest(src)}, src, 1)
	if err != nil {
		t.Fatal(err)
	}
	page := PageAdapter{*doc, src}
	raw := bridgeEOF([]byte(doc.Units[0].Source))
	reviewed := bytes.Replace(src, []byte(". \n"), []byte(".\n"), 1)
	decoder, template, err := page.BridgePageBoundaryRevision(raw, reviewed)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decoder.Restore(string(template))
	if err != nil || !bytes.Equal(bridgeEOF(got), reviewed) {
		t.Fatal("boundary editor does not reproduce reviewed bytes", err)
	}
	projection, _, err := page.CurrentRevisionProjection(decoder, template, reviewed)
	if err != nil {
		t.Fatal(err)
	}
	editor, err := page.ReadSurfaceTransportProjection(projection.Codec)
	if err != nil {
		t.Fatal(err)
	}
	updated := strings.Replace(projection.Template, "Plain prose.", "Updated prose.", 1)
	want := bytes.Replace(reviewed, []byte("Plain prose."), []byte("Updated prose."), 1)
	got, err = editor.Restore(updated)
	if err != nil || !bytes.Equal(bridgeEOF(got), want) {
		t.Fatal("ordinary edit did not preserve the source-owned boundary", err)
	}
	if _, _, err := page.BridgePageBoundaryRevision(raw, src); err == nil {
		t.Fatal("nonmatching predecessor admitted")
	}
	if _, _, err := page.BridgePageBoundaryRevision(bytes.Replace(raw, []byte("Plain prose."), []byte("Plain prose. "), 1), reviewed); err == nil {
		t.Fatal("editable whitespace gained source authority")
	}
	if _, err := editor.Restore(strings.Replace(updated, "⟦P0⟧", "", 1)); err == nil {
		t.Fatal("lost protected token admitted")
	}
}

func testPageBoundaryRetryInvocationContract(t *testing.T, initialEditableWhitespace bool) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, c, batch := surfaceCapabilityFixtureSize(t, 2, 2)
	for _, path := range []string{"internal/i18n/surface_fresh_generation.go", "internal/i18n/page_boundary_candidate.go", "internal/sitecontent/page_boundary_candidate.go"} {
		writeFixture(t, root, path, mustReadFixture(t, repositoryRoot(t), path))
	}
	const locale = "zh-CN"
	initial, gm, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: locale, BatchID: batch, FreshSurfaceGeneration: true})
	if err != nil {
		t.Fatal(err)
	}
	files, err := i18n.ReadTransportBundle(initial, 8192, 128<<20)
	if err != nil {
		t.Fatal(err)
	}
	base := "data/retranslation-runs/" + locale + "/" + batch + "/"
	outputs := map[string][]byte{}
	adapters := map[string]boundaryRetryFixturePage{}
	var units []string
	var targets []i18n.RetryHandoffTarget
	for i, out := range gm.ExpectedOutputs {
		id := out.UnitID
		name := filepath.Base(out.BundlePath)
		raw := files["formal/inputs/"+name]
		withDefect := bytes.Replace(raw, []byte("Unrelated prose remains unchanged."), []byte("Unresolved fixture defect. Fixture boundary sentence."), 1)
		if bytes.Equal(raw, withDefect) {
			t.Fatal("fixture source changed")
		}
		if initialEditableWhitespace {
			withDefect = bytes.Replace(withDefect, []byte(" now."), []byte(" now. "), 1)
		}
		a := boundaryRetryFixturePage{c.Adapted[i].Adapter.(PageAdapter)}
		c.Adapted[i].Adapter, c.TranslationPackages[0].Units[i].Adapter = a, a
		adapters[id], outputs[id] = a, withDefect
		units = append(units, id)
		targets = append(targets, i18n.RetryHandoffTarget{UnitID: id, Mode: "ordinary"})
	}
	surfaceImport(t, root, c, initial, outputs)
	r, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: locale, BatchID: batch})
	if err != nil || r.ValidationFailed != 2 {
		t.Fatal("legacy candidates expected to fail hygiene", r, err)
	}
	if initialEditableWhitespace {
		bundle, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: locale, BatchID: batch, UnitID: units[0]})
		if err != nil {
			t.Fatal("fixture's ordinary path should still be available", err)
		}
		members, err := i18n.ReadTransportBundle(bundle, 8192, 128<<20)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(members["generation-context.json"], []byte("candidate_byte_policy")) {
			t.Fatal("first adoption accepted remaining editable whitespace")
		}
		return
	}
	oldCandidates, oldValidations := map[string][]byte{}, map[string][]byte{}
	for _, out := range gm.ExpectedOutputs {
		name := filepath.Base(out.BundlePath)
		oldCandidates[out.UnitID] = mustReadFixture(t, root, base+"candidates/"+name)
		oldValidations[out.UnitID] = mustReadFixture(t, root, base+"validation/"+strings.TrimSuffix(name, ".article")+".json")
		if !bytes.Contains(oldCandidates[out.UnitID], []byte("sentence. \n")) {
			t.Fatal("legacy byte contract was normalized")
		}
	}
	for attempt := 2; attempt <= 3; attempt++ {
		zip, h, err := i18n.ExportRetryHandoffForUnits(root, c, locale, batch, attempt, targets)
		if err != nil {
			t.Fatal("ordinary retry admission", attempt, err)
		}
		_, bundles, err := i18n.ReadRetryHandoff(zip)
		if err != nil || len(bundles) != 2 {
			t.Fatal("original member transport", err)
		}
		staging := t.TempDir()
		for i, bundle := range bundles {
			member := h.Members[i]
			name := filepath.Base(member.ExpectedOutput.BundlePath)
			members, err := i18n.ReadTransportBundle(bundle, 8192, 128<<20)
			if err != nil {
				t.Fatal(err)
			}
			var context struct {
				Policy string `json:"candidate_byte_policy"`
				Fresh  bool   `json:"fresh_surface_retry"`
			}
			if err := json.Unmarshal(members["generation-context.json"], &context); err != nil || context.Policy != "page-boundary-ascii-space/v1" || context.Fresh ||
				!bytes.Equal(members["formal/inputs/"+name], files["formal/inputs/"+name]) {
				t.Fatal("new policy lost original input/ordinary mode", context, err)
			}
			if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, bundle); err != nil {
				t.Fatal("new member currentness", err)
			}
			response := outputs[member.UnitID]
			if attempt == 2 {
				response = bytes.Replace(response, []byte(" now."), []byte(" now. "), 1)
				if bytes.Equal(response, outputs[member.UnitID]) {
					t.Fatal("missing editable fixture whitespace")
				}
			} else {
				response = bytes.Replace(response, []byte("Unresolved fixture defect. "), nil, 1)
			}
			writeFixture(t, staging, name, response)
		}
		imported, err := i18n.ImportRetryHandoffOutputDirectory(root, c, zip, "chatgpt", i18n.FormalChatGPTGenerationModel, staging)
		if err != nil || len(imported) != 2 {
			t.Fatal("batch Import", imported, err)
		}
		for i, item := range imported {
			if item.GenerationBundleSHA256 != h.Members[i].BundleSHA256 || item.InputIdentitySHA256 != h.Members[i].InputIdentitySHA256 {
				t.Fatal("batch Import lost original member provenance", item)
			}
		}
		r, err = i18n.ProcessRetranslationRetryBatch(root, c, locale, batch, units, attempt)
		if err != nil || r.ValidationPassed != 2*(attempt-2) {
			t.Fatal("retry outcome", attempt, r, err)
		}
		for _, unit := range r.Units {
			candidate := mustReadFixture(t, root, base+unit.CandidatePath)
			if !bytes.Contains(candidate, []byte("sentence.\n")) || bytes.Contains(candidate, []byte("sentence. \n")) {
				t.Fatal("normalized bytes were not published")
			}
			if attempt == 2 && (!strings.HasPrefix(unit.Error, "candidate has trailing whitespace at line ") || !bytes.Contains(candidate, []byte(" now. \n"))) {
				t.Fatal("normalization masked editable whitespace validation", unit.Error)
			}
		}
	}
	for _, out := range gm.ExpectedOutputs {
		id := out.UnitID
		if !bytes.Equal(outputs[id], mustReadFixture(t, root, base+out.InstallPath)) ||
			!bytes.Equal(oldValidations[id], mustReadFixture(t, root, base+"retries/"+id+"/attempt-001-validation.json")) {
			t.Fatal("legacy immutable evidence changed")
		}
		if got, err := adapters[id].Restore(string(outputs[id])); err != nil || !bytes.Equal(bridgeEOF(got), oldCandidates[id]) {
			t.Fatal("legacy candidate no longer reproducible", err)
		}
	}
	const snapshot = "normalized-candidate"
	if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: locale, SnapshotID: snapshot}); err != nil {
		t.Fatal("published and reconstructed bytes differ", err)
	}
	var m i18n.RetranslationBatchManifest
	if err := json.Unmarshal(mustReadFixture(t, root, base+"manifest.json"), &m); err != nil {
		t.Fatal(err)
	}
	preflight, err := i18n.BuildQualityCheckPreflight(root, c, i18n.QualityCheckPreflightOptions{Locale: locale, SnapshotID: snapshot, PreviousSnapshotID: m.Units[0].PreviousSnapshotID})
	if err != nil || preflight.CarryForwardCount != 0 || preflight.QualityCheckRequiredCount != 2 {
		t.Fatal("changed output bypassed Independent QC", preflight, err)
	}
}
