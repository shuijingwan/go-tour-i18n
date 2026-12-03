package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestHistoricalFinalCandidateVerifier(t *testing.T) {
	for _, mode := range []string{"passed", "raw-tamper", "candidate-tamper", "validation-failed", "active-validator-failure"} {
		t.Run(mode, func(t *testing.T) {
			root, c, batch := processedPromotionFixture(t, 1)
			dir := filepath.Join(root, "data/retranslation-runs/zh-CN", batch)
			m, err := readRetranslationProcessManifest(dir, "zh-CN", batch)
			if err != nil {
				t.Fatal(err)
			}
			result, err := readPromotionResult(dir, "zh-CN", batch, len(m.Units))
			if err != nil {
				t.Fatal(err)
			}
			choice := selectedRetranslationUnit{batchID: batch, batchDir: dir, manifest: m.Units[0], result: result.Units[0]}
			g, err := LoadGlossary(root, "zh-CN")
			if err != nil {
				t.Fatal(err)
			}
			candidate := filepath.Join(dir, choice.result.CandidatePath)
			validation := filepath.Join(dir, choice.result.ValidationPath)
			raw := filepath.Join(dir, "raw-responses", filepath.Base(choice.manifest.InputPath))
			switch mode {
			case "raw-tamper", "candidate-tamper":
				path := raw
				if mode == "candidate-tamper" {
					path = candidate
				}
				b, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, append(b, []byte("changed\n")...), 0644); err != nil {
					t.Fatal(err)
				}
			case "validation-failed":
				b, err := os.ReadFile(validation)
				if err != nil {
					t.Fatal(err)
				}
				var v RetranslationValidation
				if err := json.Unmarshal(b, &v); err != nil {
					t.Fatal(err)
				}
				v.Status = "validation_failed"
				if err := writeTranslationJSON(validation, v); err != nil {
					t.Fatal(err)
				}
			case "active-validator-failure":
				for _, path := range []string{raw, candidate} {
					b, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					b = []byte(appendBeforeRetranslationArtifactEOF(string(b), " `unexpected`"))
					if err := os.WriteFile(path, b, 0644); err != nil {
						t.Fatal(err)
					}
				}
				bindPromotionFixtureCandidateSHA(t, dir)
			}
			verified, err := verifyHistoricalFinalCandidate(root, c, g, m, choice, nil, protectedTranslation{})
			if mode != "passed" {
				if err == nil {
					t.Fatal("invalid historical final candidate accepted", mode)
				}
				if mode == "active-validator-failure" && !strings.Contains(err.Error(), "protected structure validation failed") {
					t.Fatal("active validator was not exercised", err)
				}
				return
			}
			if err != nil || verified.attempt != 1 || verified.unit.ID != choice.manifest.UnitID {
				t.Fatal(verified, err)
			}
			if want, err := os.ReadFile(candidate); err != nil || !bytes.Equal(want, verified.candidate.data) {
				t.Fatal("candidate observation differs", err)
			}
			// Recovery retains its own import/history requirements after this
			// common verifier: a process-only fixture has no Generation receipt.
			if _, err := recoveryHistoricalFinalUnit(root, c, g, m, choice, GenerationBundleManifest{TaskKind: "translation-unit-revision"}, map[string][]byte{}, nil, protectedTranslation{}, "chatgpt", FormalChatGPTGenerationModel); err == nil || !os.IsNotExist(err) {
				t.Fatal("recovery import/provenance gate changed", err)
			}
		})
	}
}

func TestHistoricalFinalCandidateRecoveryOutputProvenance(t *testing.T) {
	root, c, batch := generationBundleFixture(t, "zh-CN", RetranslationGeneratorChatGPT)
	bundle, initial, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: "zh-CN", BatchID: batch})
	if err != nil {
		t.Fatal(err)
	}
	_, files, err := readGenerationBundle(bundle)
	if err != nil {
		t.Fatal(err)
	}
	output := t.TempDir()
	for _, expected := range initial.ExpectedOutputs {
		input := files["formal/inputs/"+filepath.Base(expected.BundlePath)]
		raw := strings.ReplaceAll(string(input), "* Page", "* 页面")
		raw = strings.ReplaceAll(raw, "Use ", "在此页面使用 ")
		raw = strings.ReplaceAll(raw, " on this page.", "。")
		if err := os.WriteFile(filepath.Join(output, filepath.Base(expected.BundlePath)), []byte(raw), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ImportGenerationOutputDirectory(root, c, bundle, "chatgpt", FormalChatGPTGenerationModel, output); err != nil {
		t.Fatal(err)
	}
	result, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: "zh-CN", BatchID: batch})
	if err != nil || result.ValidationPassed != 2 {
		t.Fatal(result, err)
	}
	dir := filepath.Join(root, "data/retranslation-runs/zh-CN", batch)
	m, err := readRetranslationProcessManifest(dir, "zh-CN", batch)
	if err != nil {
		t.Fatal(err)
	}
	choice := selectedRetranslationUnit{batchID: batch, batchDir: dir, manifest: m.Units[0], result: result.Units[0]}
	g, err := LoadGlossary(root, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	f, err := recoveryHistoricalFinalUnit(root, c, g, m, choice, initial, files, nil, protectedTranslation{}, "chatgpt", FormalChatGPTGenerationModel)
	if err != nil || f.Attempt != 1 || len(f.History) != 2 {
		t.Fatal(f, err)
	}
	t.Run("snapshot-frozen-approved-predecessor", func(t *testing.T) {
		checkSnapshotFrozenApprovedPredecessor(t, root, c, g, m, initial, files)
	})
	path := filepath.Join(dir, "generation-imports/initial-manifest.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var receipt GenerationResultBundleManifest
	if err := json.Unmarshal(b, &receipt); err != nil {
		t.Fatal(err)
	}
	receipt.Outputs[0].SHA256 = sum([]byte("not the imported raw"))
	if err := writeTranslationJSON(path, receipt); err != nil {
		t.Fatal(err)
	}
	if _, err := recoveryHistoricalFinalUnit(root, c, g, m, choice, initial, files, nil, protectedTranslation{}, "chatgpt", FormalChatGPTGenerationModel); err == nil || !strings.Contains(err.Error(), "historical output provenance mismatch") {
		t.Fatal("recovery output provenance gate changed", err)
	}
}

func TestSnapshotApprovedSemanticEquivalenceBoundary(t *testing.T) {
	type codec struct {
		Schema string `json:"schema"`
	}
	type child struct {
		Role string `json:"role"`
	}
	c := &Catalog{}
	c.DerivedTransportCodecReader = func(_ TranslationUnitAdapter, b, inventory []byte) (any, any, TranslationUnitAdapter, error) {
		var p codec
		var children []child
		if err := json.Unmarshal(b, &p); err != nil {
			return nil, nil, nil, err
		}
		if err := json.Unmarshal(inventory, &children); err != nil {
			return nil, nil, nil, err
		}
		return p, children, nil, nil
	}
	u := &TranslationUnit{ID: "fixture"}
	old := ApprovedIntervalTransport{Schema: ApprovedIntervalTransportSchema, Mode: ApprovedIntervalMode, CurrentAuthority: sum([]byte("old validator")), Dependencies: []GlossaryArchiveReference{{Path: approvedIntervalImplementationPaths[0], SHA256: sum([]byte("old implementation"))}, {Path: "locales/fr-FR/glossary.yaml", SHA256: sum([]byte("same language"))}}, Projection: ApprovedIntervalProjection{Codec: json.RawMessage(`{"schema":"fixture-codec/v1"}`), Children: json.RawMessage(`[{"role":"source-child"}]`)}}
	current := old
	current.Dependencies = append([]GlossaryArchiveReference(nil), old.Dependencies...)
	current.CurrentAuthority = sum([]byte("current validator"))
	current.Dependencies[0].SHA256 = sum([]byte("current implementation"))
	if err := snapshotApprovedProofEquivalent(c, u, &old, &current); err != nil {
		t.Fatal("code-owned drift must remain admissible", err)
	}
	current.Projection.ParentSHA256 = sum([]byte("changed semantic parent"))
	if err := snapshotApprovedProofEquivalent(c, u, &old, &current); err == nil {
		t.Fatal("semantic body drift accepted")
	}
	current.Projection = old.Projection
	current.Dependencies[1].SHA256 = sum([]byte("changed language evidence"))
	if err := snapshotApprovedProofEquivalent(c, u, &old, &current); err == nil {
		t.Fatal("non-implementation dependency drift accepted")
	}
}

func TestSnapshotApprovedEventDependencyClassification(t *testing.T) {
	root := t.TempDir()
	write := func(path, data string) GlossaryArchiveReference {
		t.Helper()
		writeSnapshotSource(t, root, path, []byte(data))
		return GlossaryArchiveReference{Path: path, SHA256: sum([]byte(data))}
	}
	record := func(name string) GlossaryArchiveReference {
		return write("fixture/"+name+".json", name)
	}
	semantic := record("semantic")
	retainedSuccessor := record("recorded-successor")
	machine := &machineSelection{
		ref: record("machine-receipt"),
		receipt: &RepresentationReconciliation{
			Snapshot: record("snapshot"),
			Options:  RepresentationReconciliationOptions{Impact: record("impact"), HistoricalDocuments: record("historical-documents")},
		},
		unit: RepresentationMachineUnit{
			OriginalManifest: record("original-manifest"), OriginalResult: record("original-result"), OriginalRaw: record("original-raw"),
			CurrentRaw: record("current-raw"), Candidate: record("candidate"), Validation: record("validation"),
			SemanticInputs: []GlossaryArchiveReference{semantic, semantic},
		},
		ctx: &machineReconciliationContext{resolution: &TranslationUnitReplacementResolution{
			EventCatalog: &Catalog{},
		}},
	}
	var event []GlossaryArchiveReference
	for i := 0; i < 6; i++ {
		// Distinct paths with identical bytes still require independent checks.
		event = append(event, write(fmt.Sprintf("fixture/event-%d.json", i), "same event content"))
	}
	machine.ctx.resolution.SuccessorReferences = append([]GlossaryArchiveReference{retainedSuccessor}, event...)
	historical := append(machineRecordedAuthorityReferences(machine), retainedSuccessor)
	const id = "fixture-unit"
	old := ApprovedIntervalTransport{
		Schema: ApprovedIntervalTransportSchema, Mode: ApprovedIntervalMode, Record: RetranslationBatchUnit{UnitID: id}, Dependencies: historical,
	}
	old.Identity = approvedIntervalIdentity(old)
	archive := map[string][]byte{approvedIntervalProofMember(id): mustJSON(old)}
	var members []TransportBundleFile
	var expected []string
	seen := map[string]bool{}
	for _, ref := range historical {
		if seen[ref.SHA256] {
			continue
		}
		key := representationAuthorityMemberPrefix + ref.SHA256 + ".json"
		data, err := readCompatibilityReference(root, ref)
		if err != nil {
			t.Fatal(err)
		}
		archive[key] = data
		members = append(members, NewTransportBundleFile(key, ref.Path, data))
		expected = append(expected, ref.Path)
		seen[ref.SHA256] = true
	}
	// Another member family does not define the representation-authority inventory.
	members = append(members, TransportBundleFile{BundlePath: "authority/other.json", RepositoryPath: event[0].Path, SHA256: event[0].SHA256})
	dependencies := newSnapshotApprovedDependencies(archive, members)
	proofRefs, err := dependencies.approvedReferences(root, id, machine)
	if err != nil || !reflect.DeepEqual(proofRefs, old.Dependencies) {
		t.Fatalf("historical proof dependency order/count/duplicates changed: %v, got %v", err, proofRefs)
	}
	inputs, err := appendRepresentationAuthorityInputs(root, nil, machine, map[string]bool{}, dependencies)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, in := range inputs {
		paths = append(paths, in.repositoryPath)
		if in.path != representationAuthorityMemberPrefix+sum(in.data)+".json" {
			t.Fatalf("unexpected historical member key: %s", in.path)
		}
	}
	if !reflect.DeepEqual(paths, expected) {
		t.Fatalf("historical representation members changed: %v", paths)
	}
	ordinary, err := appendRepresentationAuthorityInputs(root, nil, machine, map[string]bool{}, nil)
	if err != nil || len(ordinary) != len(inputs)+1 || ordinary[len(ordinary)-1].repositoryPath != event[0].Path {
		t.Fatalf("ordinary resolver reference generation changed: %v, %v", len(ordinary), err)
	}
	observed := map[string]string{}
	if err := dependencies.recheck(root, observed); err != nil || len(observed) != len(event) {
		t.Fatalf("did not retain all six independently verified references: %v, %v", observed, err)
	}
	for _, ref := range event {
		if observed[ref.Path] != ref.SHA256 {
			t.Fatalf("incorrect observed event reference: %v", ref)
		}
		t.Run(filepath.Base(ref.Path), func(t *testing.T) {
			writeSnapshotSource(t, root, ref.Path, []byte("drift"))
			t.Cleanup(func() { writeSnapshotSource(t, root, ref.Path, []byte("same event content")) })
			fresh := newSnapshotApprovedDependencies(archive, members)
			if _, err := fresh.approvedReferences(root, id, machine); err == nil || !strings.Contains(err.Error(), ref.Path) {
				t.Fatalf("historical proof rebuild admitted event SHA drift: %v", err)
			}
			if _, err := appendRepresentationAuthorityInputs(root, nil, machine, map[string]bool{}, fresh); err == nil || !strings.Contains(err.Error(), ref.Path) {
				t.Fatalf("historical member generation admitted event SHA drift: %v", err)
			}
			if err := dependencies.recheck(root, map[string]string{}); err == nil || !strings.Contains(err.Error(), ref.Path) {
				t.Fatalf("final disk recheck admitted event SHA drift: %v", err)
			}
		})
	}
}
