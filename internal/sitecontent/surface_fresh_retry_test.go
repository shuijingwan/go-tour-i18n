package sitecontent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

type unsupportedFreshRetryPage struct{ PageAdapter }

func (a unsupportedFreshRetryPage) InspectStructuralWhitespace([]byte) ([]i18n.StructuralWhitespaceRepair, string, error) {
	return nil, "", fmt.Errorf("unsupported original decoder")
}

type readyFreshRetryPage struct{ PageAdapter }

func (a readyFreshRetryPage) InspectStructuralWhitespace([]byte) ([]i18n.StructuralWhitespaceRepair, string, error) {
	return nil, "fixture-ready", nil
}

func TestSurfaceFreshValidationFreshRetry(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, c, batch := surfaceCapabilityFixtureSize(t, 2, 2)
	for _, path := range []string{"internal/i18n/surface_fresh_generation.go", "internal/i18n/surface_fresh_retry.go"} {
		b, err := os.ReadFile(filepath.Join("../..", path))
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, path, b)
	}
	base := "data/retranslation-runs/zh-CN/" + batch + "/"
	var manifest i18n.RetranslationBatchManifest
	if err := json.Unmarshal(mustReadFixture(t, root, base+"manifest.json"), &manifest); err != nil {
		t.Fatal(err)
	}
	first, passed := manifest.Units[0], manifest.Units[1]
	a := unsupportedFreshRetryPage{c.Adapted[0].Adapter.(PageAdapter)}
	c.Adapted[0].Adapter, c.TranslationPackages[0].Units[0].Adapter = a, a
	initial, gm, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: batch, FreshSurfaceGeneration: true})
	if err != nil {
		t.Fatal(err)
	}
	files, err := i18n.ReadTransportBundle(initial, 8192, 128<<20)
	if err != nil {
		t.Fatal(err)
	}
	outputs := map[string][]byte{}
	for _, out := range gm.ExpectedOutputs {
		outputs[out.UnitID] = bytes.Clone(files["formal/inputs/"+filepath.Base(out.BundlePath)])
	}
	last := a.Document.Units[0].Protected[len(a.Document.Units[0].Protected)-1].Token
	outputs[first.UnitID] = bytes.Replace(outputs[first.UnitID], []byte(last), []byte(" "+last), 1)
	surfaceImport(t, root, c, initial, outputs)
	r, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: batch})
	if err != nil || r.RestorePassed != 2 || r.ValidationFailed != 1 || r.ValidationPassed != 1 {
		t.Fatal("fixture restore/validation", r, err)
	}
	o := i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: batch, UnitID: first.UnitID, FreshSurfaceRetry: true}
	ordinary := o
	ordinary.FreshSurfaceRetry = false
	if _, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, ordinary); err == nil {
		t.Fatal("ordinary retry silently switched to fresh")
	}
	// Past implementation/documentation reproduction drift does not invalidate
	// a sealed source-only invocation; public CURRENT remains byte-exact.
	doc := "docs/TRANSLATION_TASK_SPEC.md"
	writeFixture(t, root, doc, append(mustReadFixture(t, root, doc), []byte("\nsource-only retry contract extension\n")...))
	transport := "internal/i18n/surface_fresh_generation.go"
	writeFixture(t, root, transport, append(mustReadFixture(t, root, transport), []byte("\n// transport contract extension; source protector/validator unchanged\n")...))
	if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, initial); err == nil {
		t.Fatal("old ZIP falsely current after docs changed")
	}
	validationPath := base + "validation/" + strings.TrimSuffix(filepath.Base(first.InputPath), ".article") + ".json"
	candidatePath := base + "candidates/" + filepath.Base(first.InputPath)
	initialReceipt := base + "generation-imports/initial-manifest.json"
	for _, name := range []string{"ordinary-ready", "non-fresh", "passed", "restore-failed", "wrong-unit", "wrong-package", "source", "glossary", "machine-authority", "input", "candidate", "receipt-missing", "receipt-tamper", "archive", "attempt-gap", "output-exists"} {
		t.Run(name, func(t *testing.T) {
			bad := o
			catalog := c
			path := ""
			var before []byte
			switch name {
			case "ordinary-ready":
				previous := c.Adapted[0].Adapter
				ready := readyFreshRetryPage{a.PageAdapter}
				c.Adapted[0].Adapter, c.TranslationPackages[0].Units[0].Adapter = ready, ready
				defer func() { c.Adapted[0].Adapter, c.TranslationPackages[0].Units[0].Adapter = previous, previous }()
			case "non-fresh":
				var previous i18n.QualityCheckSnapshotManifest
				json.Unmarshal(mustReadFixture(t, root, "data/quality-check-snapshots/zh-CN/"+first.PreviousSnapshotID+"/manifest.json"), &previous)
				bad.BatchID = previous.Units[0].SelectedBatchID
			case "passed":
				bad.UnitID = passed.UnitID
			case "wrong-unit":
				bad.UnitID = strings.Repeat("0", 64)
			case "wrong-package":
				local := *c
				local.TranslationScope = local.TranslationScope[:1]
				catalog = &local
			case "source":
				path = first.SourcePath
			case "glossary":
				path = "locales/zh-CN/glossary.yaml"
			case "machine-authority":
				previous := c.Adapted[0].Adapter
				changed := true
				a := surfaceTransportAuthorityDriftPage{a.PageAdapter, &changed}
				c.Adapted[0].Adapter, c.TranslationPackages[0].Units[0].Adapter = a, a
				defer func() { c.Adapted[0].Adapter, c.TranslationPackages[0].Units[0].Adapter = previous, previous }()
			case "input":
				path = base + first.InputPath
			case "candidate":
				path = candidatePath
			case "receipt-missing", "receipt-tamper":
				path = initialReceipt
			case "archive":
				var receipt i18n.GenerationResultBundleManifest
				json.Unmarshal(mustReadFixture(t, root, initialReceipt), &receipt)
				path = "data/generation-archives/zh-CN/" + receipt.GenerationBundleSHA256 + ".zip"
			case "restore-failed":
				path = validationPath
				before = mustReadFixture(t, root, path)
				var v i18n.RetranslationValidation
				json.Unmarshal(before, &v)
				v.Status = "restore_failed"
				writeFixture(t, root, path, mustEncodeFixture(t, v))
				defer writeFixture(t, root, path, before)
			case "attempt-gap", "output-exists":
				attempt := 3
				if name == "output-exists" {
					attempt = 2
				}
				path = base + "retries/" + first.UnitID + fmt.Sprintf("/attempt-%03d.article", attempt)
				writeFixture(t, root, path, []byte("immutable existing retry\n"))
				defer os.RemoveAll(filepath.Join(root, base, "retries", first.UnitID))
			}
			if path != "" && name != "restore-failed" && name != "attempt-gap" && name != "output-exists" {
				before = mustReadFixture(t, root, path)
				defer writeFixture(t, root, path, before)
				if name == "receipt-missing" {
					os.Remove(filepath.Join(root, path))
				} else {
					writeFixture(t, root, path, append(bytes.Clone(before), ' '))
				}
			}
			if _, _, err := i18n.ExportTranslationUnitGenerationBundle(root, catalog, bad); err == nil {
				t.Fatal("unsafe fresh retry accepted", name)
			}
		})
	}
	retry, rm, err := i18n.ExportTranslationUnitGenerationBundle(root, c, o)
	if err != nil {
		t.Fatal("explicit fresh retry", err)
	}
	rf, err := i18n.ReadTransportBundle(retry, 8192, 128<<20)
	if err != nil {
		t.Fatal(err)
	}
	var context struct {
		Fresh       bool   `json:"fresh_surface_retry"`
		Instruction string `json:"instruction"`
	}
	if err := json.Unmarshal(rf["generation-context.json"], &context); err != nil {
		t.Fatal(err)
	}
	if rm.TaskKind != "translation-unit-retry" || rm.Attempt != 2 || len(rm.ExpectedOutputs) != 1 || rm.ExpectedOutputs[0].UnitID != first.UnitID || !context.Fresh || !strings.Contains(context.Instruction, "Do NOT edit or recover") {
		t.Fatal("fresh retry semantics", context, rm)
	}
	if strings.Contains(context.Instruction, "Ordinary retry editing baseline:") {
		t.Fatal("fresh retry requires a previous target editor")
	}
	for path := range rf {
		if strings.HasPrefix(path, "formal/retry/predecessor-response") || strings.HasPrefix(path, "formal/protected-candidates/") {
			t.Fatal("target baseline exposed", path)
		}
	}
	if !bytes.Equal(rf["formal/"+first.InputPath], files["formal/"+first.InputPath]) || !bytes.Equal(rf["formal/retry/fresh-evidence/candidate.article"], mustReadFixture(t, root, candidatePath)) {
		t.Fatal("source or immutable audit candidate missing")
	}
	if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, retry); err != nil {
		t.Fatal("retry currentness", err)
	}
	frozen := map[string][]byte{}
	for _, path := range []string{base + "raw-responses/" + filepath.Base(first.InputPath), validationPath, initialReceipt} {
		frozen[path] = mustReadFixture(t, root, path)
	}
	surfaceImport(t, root, c, retry, map[string][]byte{first.UnitID: files["formal/"+first.InputPath]})
	if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, retry); err == nil {
		t.Fatal("installed retry could overwrite output")
	}
	r, err = i18n.ProcessRetranslationRetry(root, c, i18n.RetranslationRetryOptions{Locale: "zh-CN", BatchID: batch, UnitID: first.UnitID})
	if err != nil || r.RestorePassed != 2 || r.ValidationPassed != 2 {
		t.Fatal("source-only retry process", r, err)
	}
	var imported i18n.GenerationResultBundleManifest
	if err := json.Unmarshal(mustReadFixture(t, root, base+"generation-imports/"+first.UnitID+"-attempt-002-manifest.json"), &imported); err != nil {
		t.Fatal(err)
	}
	archived, err := i18n.ReadTransportBundle(mustReadFixture(t, root, "data/generation-archives/zh-CN/"+imported.GenerationBundleSHA256+".zip"), 8192, 128<<20)
	if err != nil || !bytes.Equal(archived["formal/retry/fresh-evidence/candidate.article"], rf["formal/retry/fresh-evidence/candidate.article"]) {
		t.Fatal("previous failed candidate was not preserved in immutable imported archive", err)
	}
	for path, before := range frozen {
		if path == validationPath {
			path = base + "retries/" + first.UnitID + "/attempt-001-validation.json"
		}
		if !bytes.Equal(mustReadFixture(t, root, path), before) {
			t.Fatal("old formal evidence mutated", path)
		}
	}
	const successor = "surface-fresh-retry-successor"
	if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: successor}); err != nil {
		t.Fatal(err)
	}
	p, err := i18n.BuildQualityCheckPreflight(root, c, i18n.QualityCheckPreflightOptions{Locale: "zh-CN", SnapshotID: successor, PreviousSnapshotID: first.PreviousSnapshotID})
	if err != nil || p.CarryForwardCount != 0 || p.QualityCheckRequiredCount != 2 {
		t.Fatal("fresh output inherited A", p, err)
	}
}
