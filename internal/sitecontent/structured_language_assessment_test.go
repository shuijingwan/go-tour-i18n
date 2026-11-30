package sitecontent

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/languageaudit"
)

func TestStructuredAssessmentDeterministicLanguageDefects(t *testing.T) {
	root, closure, generation, _ := structuredLifecycleFixture(t, "site-v2-shell")
	before, err := PlanStructuredAssets(root, "zh-CN")
	if err != nil {
		t.Fatal("accepted baseline", err)
	}
	for _, a := range before.Assets {
		if a.Package == "site-v2-shell" && (a.State != "carry" || a.Assessment.Classification != "compatible") {
			t.Fatal("accepted baseline not carried", a)
		}
	}
	// The accepted source/target bytes remain unchanged. A current explicit
	// synthetic policy now rejects their sentence punctuation.
	path := "locales/zh-CN/locale.json"
	metadata, err := readRegular(root, path)
	if err != nil {
		t.Fatal(err)
	}
	var locale i18n.Locale
	if err := StrictJSON(metadata, &locale); err != nil {
		t.Fatal(err)
	}
	locale.LanguageAudit.Version++
	locale.LanguageAudit.Policy.SentenceEnd = map[string]string{".": "!"}
	currentMetadata, _ := Encode(locale)
	writeFixture(t, root, path, currentMetadata)
	plan, err := PlanStructuredAssets(root, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"locales/zh-CN/structured/data/site-shell/home.html", "locales/zh-CN/structured/data/site-shell/translation.html"}
	if !reflect.DeepEqual(plan.Expected, want) {
		t.Fatalf("complete sorted exact affected scope: got %v want %v", plan.Expected, want)
	}
	v := newClosureValidation(root)
	baseline, err := v.historicalStructuredClosure(root, closure, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range plan.Assets {
		if a.Package != "site-v2-shell" {
			continue
		}
		if a.State != "generation-required" || a.Assessment == nil || a.Assessment.Classification != "affected" || a.Assessment.Reason != "current deterministic language-audit defect" {
			t.Fatal("typed defect must authorize machine affected only", a)
		}
		raw := baseline.Inputs[generation.Path]["source/"+a.Document.Path]
		result, err := scanFormalLanguageDocument(root, plan.Locale, *a.Document, raw, baseline.Files[a.Document.Path])
		var defect *languageaudit.DefectError
		if err != nil || !errors.As(languageaudit.Blocking(result), &defect) {
			t.Fatal("fixture must reproduce a typed deterministic failure", result, err)
		}
		// A real structural/identity failure must not be hidden by the defect.
		t.Run(a.ID+"/reconstruction-mismatch", func(t *testing.T) {
			old := baseline.Files[a.Document.Path]
			baseline.Files[a.Document.Path] = append(bytes.Clone(old), '\n')
			defer func() { baseline.Files[a.Document.Path] = old }()
			x, err := v.assessStructuredAsset(root, *plan, a, baseline)
			if err != nil || x.Classification != "unknown" {
				t.Fatal("non-language mismatch authorized Generation", x, err)
			}
		})
		t.Run(a.ID+"/invalid-slot", func(t *testing.T) {
			r := baseline.Generations[generation.Path]
			for i := range r.Output.Outputs {
				if r.Output.Outputs[i].Path != a.TargetPath {
					continue
				}
				old := r.Output.Outputs[i].Slots
				r.Output.Outputs[i].Slots = nil
				defer func() { r.Output.Outputs[i].Slots = old }()
			}
			x, err := v.assessStructuredAsset(root, *plan, a, baseline)
			if err != nil || x.Classification != "unknown" {
				t.Fatal("non-language validation error authorized Generation", x, err)
			}
		})
	}
	// A machine affected assessment is sufficient for ordinary initial export;
	// it does not synthesize a finding-bound revision or input-expansion receipt.
	bundle, manifest, err := ExportStructuredAssets(root, plan.Locale)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.RevisionFinding != nil || !reflect.DeepEqual(manifest.Plan.Expected, want) {
		t.Fatal("ordinary machine delta changed revision authority", manifest)
	}
	var old StructuredGeneration
	if err := readReference(root, generation, &old); err != nil {
		t.Fatal(err)
	}
	output := StructuredOutput{Schema: StructuredSchema, BundleSHA: manifest.Identity, Outputs: []StructuredTarget{}}
	for _, target := range old.Output.Outputs {
		if target.Path != want[0] && target.Path != want[1] {
			continue
		}
		for i := range target.Slots {
			target.Slots[i].Text = strings.ReplaceAll(target.Slots[i].Text, ".", "!")
		}
		output.Outputs = append(output.Outputs, target)
	}
	encoded, _ := Encode(output)
	_, receiptPath, err := ImportStructuredAssets(root, bundle, encoded, old.Provenance)
	if err != nil {
		t.Fatal("replacement still requires current validation", err)
	}
	ref, err := ReferenceFile(root, receiptPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := newClosureValidation(root).historicalStructuredGeneration(root, ref); err != nil {
		t.Fatal("machine delta must remain independently verifiable", err)
	}
	recorded, _, frozen, err := readStructuredGeneration(root, ref)
	if err != nil {
		t.Fatal(err)
	}
	// A claimed machine reason alone cannot authorize arbitrary replacement.
	// Even internally supplied frozen inputs must actually prove the defect.
	frozen["inputs/"+path] = metadata // original policy has no defect
	if err := newClosureValidation(root).verifyFrozenStructuredDelta(root, recorded, frozen); err == nil {
		t.Fatal("unproved deterministic language reason accepted")
	}
	// Future current policy does not redefine the frozen assessment event.
	writeFixture(t, root, path, metadata)
	if _, _, _, err := newClosureValidation(root).historicalStructuredGeneration(root, ref); err != nil {
		t.Fatal("frozen policy must remain the historical authority", err)
	}
	writeFixture(t, root, path, []byte("invalid policy JSON"))
	for _, a := range plan.Assets {
		if a.Package != "site-v2-shell" {
			continue
		}
		x, err := newClosureValidation(root).assessStructuredAsset(root, *plan, a, baseline)
		if err != nil || x.Classification != "unknown" {
			t.Fatal("unknown language validation error authorized Generation", x, err)
		}
	}
}
