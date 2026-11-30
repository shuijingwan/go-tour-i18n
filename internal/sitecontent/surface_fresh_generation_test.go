package sitecontent

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestSurfaceFreshCurrentGeneration(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, c, batch := surfaceCapabilityFixtureSize(t, 12, 11)
	implementation, err := os.ReadFile("../i18n/surface_fresh_generation.go")
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, "internal/i18n/surface_fresh_generation.go", implementation)
	o := i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: batch, FreshSurfaceGeneration: true}
	base := "data/retranslation-runs/zh-CN/" + batch + "/"
	manifestBytes := mustReadFixture(t, root, base+"manifest.json")
	var manifest i18n.RetranslationBatchManifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatal(err)
	}
	previous := manifest.Units[0].PreviousSnapshotID
	// No Surface transport receipt or historical decoder is available. The
	// selected source adapters retain the same formal machine authority.
	calls := 0
	original := append([]i18n.AdaptedTranslationUnit(nil), c.Adapted...)
	for i := 0; i < 11; i++ {
		a := unavailableSurfaceHistoryPage{c.Adapted[i].Adapter.(PageAdapter), &calls, false}
		c.Adapted[i].Adapter, c.TranslationPackages[0].Units[i].Adapter = a, a
	}
	bundle, gm, err := i18n.ExportTranslationUnitGenerationBundle(root, c, o)
	if err != nil {
		t.Fatal("source-only export", err)
	}
	if calls != 0 || gm.TaskKind != "translation-unit-surface-fresh-generation" || len(gm.ExpectedOutputs) != 11 {
		t.Fatal("fresh semantics or scope", calls, gm.TaskKind)
	}
	files, err := i18n.ReadTransportBundle(bundle, 8192, 128<<20)
	if err != nil {
		t.Fatal(err)
	}
	for path := range files {
		for _, forbidden := range []string{"formal/candidates/", "formal/protected-candidates/", "formal/historical-protected-candidates/", "formal/surface-transport/"} {
			if strings.HasPrefix(path, forbidden) {
				t.Fatal("historical editor exposed", path)
			}
		}
	}
	if !bytes.Contains(files["generation-context.json"], []byte("No predecessor A is carried")) || !bytes.Contains(files["generation-context.json"], []byte("fresh independent re-QC")) {
		t.Fatal("fresh QC semantics absent")
	}
	reopenPath := "data/quality-check-reopens/zh-CN/" + manifest.Units[0].RevisionAuthorizationID + ".json"
	if !bytes.Equal(files["formal/surface-authority/"+reopenPath], mustReadFixture(t, root, reopenPath)) {
		t.Fatal("exact reopen not bound")
	}
	for _, r := range manifest.Units {
		if !bytes.Equal(files["formal/"+r.InputPath], mustReadFixture(t, root, base+r.InputPath)) {
			t.Fatal("protected current source input changed")
		}
	}
	if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, bundle); err != nil {
		t.Fatal("fresh current-check", err)
	}
	for _, name := range []string{"imported", "unit-set", "source", "input", "glossary", "review", "reopen", "finding", "non-surface", "machine-authority"} {
		t.Run(name, func(t *testing.T) {
			path := ""
			var before []byte
			switch name {
			case "machine-authority":
				before := c.Adapted[0].Adapter
				changed := true
				a := surfaceTransportAuthorityDriftPage{original[0].Adapter.(PageAdapter), &changed}
				c.Adapted[0].Adapter, c.TranslationPackages[0].Units[0].Adapter = a, a
				defer func() { c.Adapted[0].Adapter, c.TranslationPackages[0].Units[0].Adapter = before, before }()
				if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, bundle); err == nil {
					t.Fatal("changed machine authority remained CURRENT")
				}
				return
			case "imported":
				path = base + "generation-imports"
				if err := os.MkdirAll(filepath.Join(root, path), 0700); err != nil {
					t.Fatal(err)
				}
				defer os.Remove(filepath.Join(root, path))
			case "source":
				path = manifest.Units[0].SourcePath
			case "input":
				path = base + manifest.Units[0].InputPath
			case "glossary":
				path = "locales/zh-CN/glossary.yaml"
			case "review":
				for _, f := range gm.Files {
					if strings.Contains(f.RepositoryPath, "glossary-review") {
						path = f.RepositoryPath
						break
					}
				}
				if path == "" {
					t.Fatal("review binding missing")
				}
			case "unit-set", "reopen", "finding", "non-surface":
				path = base + "manifest.json"
				changed := manifest
				changed.Units = append([]i18n.RetranslationBatchUnit(nil), manifest.Units...)
				switch name {
				case "unit-set":
					changed.Units = changed.Units[:10]
					changed.UnitCount = 10
				case "reopen":
					changed.Units[0].RevisionAuthorizationID = "different-reopen"
				case "finding":
					changed.Units[0].PreviousFinding += " unsealed finding"
				case "non-surface":
					changed.Units[0].RevisionFeedbackSource = "quality_check"
				}
				before = mustReadFixture(t, root, path)
				writeFixture(t, root, path, mustEncodeFixture(t, changed))
				defer writeFixture(t, root, path, before)
			}
			if name == "source" || name == "input" || name == "glossary" || name == "review" {
				before = mustReadFixture(t, root, path)
				writeFixture(t, root, path, append(bytes.Clone(before), ' '))
				defer writeFixture(t, root, path, before)
			}
			if _, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, o); err == nil {
				t.Fatal("invalid fresh admission accepted", name)
			}
		})
	}
	// The source-only archive, not a hidden mode flag on process, selects the
	// ordinary current decoder. Use a complete fresh output in this fixture.
	for i := 0; i < 11; i++ {
		c.Adapted[i].Adapter = original[i].Adapter
		c.TranslationPackages[0].Units[i].Adapter = original[i].Adapter
	}
	outputs := map[string][]byte{}
	for _, out := range gm.ExpectedOutputs {
		// Even byte-identical fresh outputs must not inherit the old A: the
		// new imported invocation/candidate identity requires independent QC.
		outputs[out.UnitID] = bytes.Clone(files["formal/inputs/"+filepath.Base(out.BundlePath)])
	}
	staging := t.TempDir()
	for _, out := range gm.ExpectedOutputs {
		if err := os.WriteFile(filepath.Join(staging, filepath.Base(out.BundlePath)), outputs[out.UnitID], 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, result, err := i18n.PackGenerationResultBundle(root, c, bundle, "chatgpt", i18n.FormalChatGPTGenerationModel, staging); err != nil || result.TaskKind != gm.TaskKind {
		t.Fatal("source-only result-pack", err)
	}
	surfaceImport(t, root, c, bundle, outputs)
	if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, bundle); err != nil {
		t.Fatal("exact imported source-only Bundle currentness", err)
	}
	for _, path := range []string{base + "raw-responses/" + filepath.Base(gm.ExpectedOutputs[0].BundlePath), manifest.Units[0].PreviousReviewPath} {
		t.Run("imported-tamper-"+filepath.Base(path), func(t *testing.T) {
			b := mustReadFixture(t, root, path)
			writeFixture(t, root, path, append(bytes.Clone(b), ' '))
			defer writeFixture(t, root, path, b)
			if _, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: o.Locale, BatchID: batch}); err == nil {
				t.Fatal("tampered source-only provenance accepted")
			}
		})
	}
	if _, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, o); err == nil {
		t.Fatal("consumed batch admitted again")
	}
	processed, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: o.Locale, BatchID: batch})
	if err != nil || processed.ValidationPassed != 11 {
		t.Fatal("fresh source process", processed, err)
	}
	if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: o.Locale, SnapshotID: "surface-fresh-successor"}); err != nil {
		t.Fatal("fresh candidate Snapshot", err)
	}
	p, err := i18n.BuildQualityCheckPreflight(root, c, i18n.QualityCheckPreflightOptions{Locale: o.Locale, SnapshotID: "surface-fresh-successor", PreviousSnapshotID: previous})
	if err != nil || p.CarryForwardCount != 1 || p.QualityCheckRequiredCount != 11 || p.RevisionRequiredCount != 0 {
		t.Fatal("fresh candidates inherited A or sibling reopened", p, err)
	}
	for _, pending := range p.Pending {
		if _, ok := outputs[pending.UnitID]; !ok || pending.BatchID != batch || pending.RequiredAction != i18n.QualityCheckActionRequired {
			t.Fatal("fresh QC exact set changed", pending)
		}
	}
	if !bytes.Equal(manifestBytes, mustReadFixture(t, root, base+"manifest.json")) {
		t.Fatal("formal export manifest rewritten")
	}
}
