package sitecontent

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestIntegratedSurfaceAggregateReopenAuthority(t *testing.T) {
	// Exercise the CLI's exact-byte reuse across these reads. The tamper
	// cases below must still reject changed inputs with a warm parser.
	defer contentidentity.BeginMemoization()()
	root, c, ids := surfaceFixture(t, "learn-docs", 7)
	f := surfaceStart(t, root, c, ids)
	build := surfaceBuilder(t, root, c, &f)
	attachIntegratedSurfaceAuthority(c, build)
	closure := surfaceDescriptorClosure(t, root, c, f.SnapshotID)
	findings := []SurfaceFinding{}
	texts := []string{}
	for i := 0; i < 6; i++ {
		a := i18n.SurfaceCandidateArtifact{SnapshotID: f.SnapshotID, Unit: f.Units[i].Snapshot}
		text := fmt.Sprintf("Correct exact reviewed defect %d.", i+1)
		texts = append(texts, text)
		findings = append(findings, SurfaceFinding{ID: a.Unit.SourcePath, Finding: text, Class: i18n.SurfaceTranslationUnitLanguage, Artifacts: []i18n.SurfaceCandidateArtifact{a}})
	}
	r, ref := surfaceReceipt(t, root, c, build, []Reference{closure}, "aggregate-failed", "failed", findings)
	o := i18n.QualityCheckSurfaceReopenOptions{Locale: "zh-CN", ReopenID: "aggregate-reopen", PreviousSnapshotID: f.SnapshotID, SurfaceReviewID: r.ReviewID, Findings: texts, UnitIDs: ids[:6], IntegratedSurface: true}
	reject := func(t *testing.T, bad i18n.QualityCheckSurfaceReopenOptions) {
		t.Helper()
		bad.ReopenID = "rejected-aggregate"
		if _, _, err := i18n.RecordQualityCheckSurfaceReopen(root, c, bad); err == nil {
			t.Fatal("invalid aggregate accepted")
		}
		if _, err := os.Stat(filepath.Join(root, "data/quality-check-reopens/zh-CN", bad.ReopenID+".json")); !os.IsNotExist(err) {
			t.Fatal("rejected aggregate wrote authorization", err)
		}
	}
	for _, test := range []struct {
		name   string
		change func(*i18n.QualityCheckSurfaceReopenOptions)
	}{
		{"missing-unit", func(o *i18n.QualityCheckSurfaceReopenOptions) { o.UnitIDs = ids[:5] }},
		{"extra-unit", func(o *i18n.QualityCheckSurfaceReopenOptions) { o.UnitIDs = ids }},
		{"missing-finding", func(o *i18n.QualityCheckSurfaceReopenOptions) { o.Findings = texts[:5] }},
		{"unknown-finding", func(o *i18n.QualityCheckSurfaceReopenOptions) { o.Findings[5] = "Not in receipt." }},
		{"duplicate-finding", func(o *i18n.QualityCheckSurfaceReopenOptions) { o.Findings[5] = texts[0] }},
		{"empty-finding", func(o *i18n.QualityCheckSurfaceReopenOptions) { o.Findings[5] = "" }},
		{"untrimmed-finding", func(o *i18n.QualityCheckSurfaceReopenOptions) { o.Findings[5] += " " }},
		{"zero-findings", func(o *i18n.QualityCheckSurfaceReopenOptions) { o.Findings = nil }},
		{"duplicate-unit", func(o *i18n.QualityCheckSurfaceReopenOptions) { o.UnitIDs[5] = ids[0] }},
		{"wrong-unit-for-artifact", func(o *i18n.QualityCheckSurfaceReopenOptions) { o.UnitIDs[5] = ids[6] }},
		{"non-integrated", func(o *i18n.QualityCheckSurfaceReopenOptions) { o.IntegratedSurface = false }},
	} {
		t.Run(test.name, func(t *testing.T) {
			bad := o
			bad.Findings = append([]string(nil), o.Findings...)
			bad.UnitIDs = append([]string(nil), o.UnitIDs...)
			test.change(&bad)
			reject(t, bad)
		})
	}
	for _, class := range []string{"navigation", "structured", "runtime"} {
		t.Run(class, func(t *testing.T) {
			fs := append([]SurfaceFinding(nil), findings...)
			fs[5].Class, fs[5].Artifacts = class, nil
			nonTU := malformedSurfaceClass(t, root, c, build, r, "aggregate-"+class, fs)
			bad := o
			bad.SurfaceReviewID = nonTU.ReviewID
			reject(t, bad)
		})
	}
	t.Run("surface-integration", func(t *testing.T) {
		fs := append([]SurfaceFinding(nil), findings...)
		fs[5].Class, fs[5].Artifacts = "surface-integration", nil
		nonTU, _ := surfaceReceipt(t, root, c, build, []Reference{closure}, "aggregate-integration", "failed", fs)
		bad := o
		bad.SurfaceReviewID = nonTU.ReviewID
		reject(t, bad)
	})
	for name, path := range map[string]string{
		"receipt": ref.Path, "evidence": r.Evidence.Path, "closure": closure.Path,
		"runtime": "production/identity.json", "finalization": "data/quality-check-snapshots/zh-CN/" + f.SnapshotID + "/finalization.json",
		"candidate": f.Units[5].Snapshot.CandidatePath, "validation": f.Units[5].Snapshot.ValidationPath,
	} {
		t.Run("stale-"+name, func(t *testing.T) {
			before, err := readRegular(root, path)
			if err != nil {
				t.Fatal(err)
			}
			writeFixture(t, root, path, append(bytes.Clone(before), []byte("changed")...))
			defer writeFixture(t, root, path, before)
			reject(t, o)
		})
	}
	t.Run("stale-current-scope", func(t *testing.T) {
		before := c.TranslationPackages[0].Units[0].Route
		c.TranslationPackages[0].Units[0].Route = "/changed/"
		defer func() { c.TranslationPackages[0].Units[0].Route = before }()
		reject(t, o)
	})
	// Flag order is irrelevant: independently reverse IDs and rotate findings.
	o.UnitIDs = []string{ids[5], ids[4], ids[3], ids[2], ids[1], ids[0]}
	o.Findings = append(append([]string(nil), texts[2:]...), texts[:2]...)
	reopen, _, err := i18n.RecordQualityCheckSurfaceReopen(root, c, o)
	if err != nil {
		t.Fatal(err)
	}
	if reopen.UnitCount != 6 || reopen.SchemaVersion != 1 || reopen.Finding != "" || len(reopen.Findings) != 6 {
		t.Fatal(reopen)
	}
	for i, u := range reopen.Units {
		if u.Index != i+1 || u.UnitID != ids[i] || u.Finding != texts[i] {
			t.Fatal("stable per-unit finding", u)
		}
	}
	exportOptions := i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: ids[:6], AllowReexport: true, PreviousSnapshotID: f.SnapshotID, SurfaceReopenID: o.ReopenID}
	for _, wrong := range [][]string{ids[:5], ids} {
		bad := exportOptions
		bad.UnitIDs = wrong
		if _, err := i18n.ExportRetranslationBatch(root, c, bad); err == nil {
			t.Fatal("export accepted non-exact scope")
		}
	}
	e, err := i18n.ExportRetranslationBatch(root, c, exportOptions)
	if err != nil || e.UnitCount != 6 {
		t.Fatal(e, err)
	}
	discovery, err := i18n.PrepareSurfaceRevisionTransport(root, c, "zh-CN", e.BatchID, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	request := surfaceCapabilityRequest(t, discovery, false)
	if _, err := i18n.PrepareSurfaceRevisionTransport(root, c, "zh-CN", e.BatchID, &request, true); err != nil {
		t.Fatal(err)
	}
	b, m, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID})
	if err != nil || len(m.ExpectedOutputs) != 6 {
		t.Fatal(m, err)
	}
	files, err := i18n.ReadTransportBundle(b, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	var manifest i18n.RetranslationBatchManifest
	if err := StrictJSON(files["formal/manifest.json"], &manifest); err != nil {
		t.Fatal(err)
	}
	if len(manifest.Units) != 6 {
		t.Fatal(manifest)
	}
	for i, u := range manifest.Units {
		if u.UnitID != ids[i] || u.PreviousFinding != texts[i] || u.RevisionFeedbackSource != "surface_review" || u.RevisionAuthorizationID != o.ReopenID || u.PreviousRating != "A" || u.PreviousReviewDecision != "reopened" || u.PreviousReviewPath != ref.Path || u.PreviousReviewSHA256 != ref.SHA256 {
			t.Fatal("exact manifest finding/provenance", u)
		}
	}
	if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, b); err != nil {
		t.Fatal(err)
	}

	// Only the two exact output identities can be recovered. The other
	// four stale filenames must never be rebound to the current scope.
	var partial bytes.Buffer
	z := zip.NewWriter(&partial)
	outputs := map[string][]byte{}
	for i, out := range m.ExpectedOutputs {
		name := filepath.Base(out.BundlePath)
		raw := files["formal/protected-candidates/"+name]
		if !bytes.Equal(files["formal/candidates/"+name], mustReadFixture(t, root, f.Units[i].Snapshot.CandidatePath)) {
			t.Fatal("historical semantic predecessor changed")
		}
		outputs[out.UnitID] = bytes.Replace(raw, []byte("A page"), []byte("Revised page"), 1)
		if bytes.Equal(outputs[out.UnitID], raw) {
			t.Fatal("missing editable region")
		}
		if i == 2 {
			// Exact filename, invalid protected response.
			w, err := z.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write([]byte("Forged protected response.\n")); err != nil {
				t.Fatal(err)
			}
		}
		if i >= 2 {
			name = digest([]byte("prior representation "+out.UnitID)) + filepath.Ext(name)
		}
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(outputs[out.UnitID]); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "partial.zip")
	if err := os.WriteFile(archive, partial.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	recovered, err := i18n.RecoverGenerationOutputs(root, c, b, []string{archive}, filepath.Join(t.TempDir(), "recovered"))
	if err != nil || len(recovered.Recovered) != 2 || len(recovered.Missing) != 4 {
		if recovered != nil {
			for _, issue := range recovered.Issues {
				t.Log(issue.Reason)
			}
		}
		t.Fatal("trusted unchanged recovery", err)
	}
	for _, out := range m.ExpectedOutputs[:2] {
		got, err := os.ReadFile(filepath.Join(recovered.OutputDir, filepath.Base(out.BundlePath)))
		if err != nil || !bytes.Equal(got, outputs[out.UnitID]) {
			t.Fatal("trusted bytes changed", err)
		}
	}
	surfaceImport(t, root, c, b, outputs)
	result, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: e.BatchID})
	if err != nil || result.ValidationPassed != 6 {
		t.Fatal(result, err)
	}
	const revised = "aggregate-revised"
	if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: revised}); err != nil {
		t.Fatal(err)
	}
	scope, err := i18n.BuildQualityCheckScope(root, c, i18n.QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: revised, PreviousSnapshotID: f.SnapshotID})
	if err != nil || scope.PendingCount != 6 || scope.ACount != 1 {
		t.Fatal("only the untouched sibling may carry A", scope, err)
	}
	finishSurfaceReview(t, root, c, revised, f.SnapshotID, ids[:6], "zh-CN")
	if _, err := i18n.VerifyQualityCheckFinalization(root, c, "zh-CN", revised); err != nil {
		t.Fatal(err)
	}
	// The current editor's complete successor, including the untouched
	// sibling, must be consumable by the actual package reader.
	current := surfaceDescriptorClosure(t, root, c, revised)
	closed, files, err := CheckTranslationPackageClosure(root, c, current)
	if err != nil || len(files) != len(ids) || len(closed.Files) != len(ids) {
		t.Fatal("incomplete revised package closure", err)
	}
	withoutReader := *c
	withoutReader.SurfaceAuthorityReader = nil
	if _, _, err := CheckTranslationPackageClosure(root, &withoutReader, current); err == nil {
		t.Fatal("package closure accepted a missing Surface authority reader")
	}
	if _, err := i18n.ExportRetranslationBatch(root, c, exportOptions); err == nil {
		t.Fatal("consumed successor authorized another batch")
	}
}
