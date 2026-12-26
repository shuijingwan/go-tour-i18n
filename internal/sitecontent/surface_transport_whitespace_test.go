package sitecontent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// A small real imported revision-origin retry, not a copy of repository history:
// mixed QC -> ordinary revision -> passed attempt 2 -> A -> finalized carry ->
// a later, independently authorized Surface revision.
func surfaceWhitespacePredecessorFixture(t *testing.T, ws1 bool) (string, *i18n.Catalog, string, i18n.QualityCheckSnapshotUnit, []byte) {
	t.Helper()
	root := siteFixture(t, "docs/RETRANSLATION_RUNBOOK.md", "docs/TRANSLATION_QUALITY_REVIEW.md", "docs/LANGUAGE_DEFECT_EXHAUSTION.md", "docs/SURFACE_REVISION_TRANSPORT.md", "current-authorization-fresh-fixture")
	a, failedRaw := whitespacePageFixture(t, "<p>This prose wraps\n  before a\n  <a href=\"https://example.test\">managing\n        dependencies</a>.</p>\n<p>Another sentence.</p>\n", "_content/doc/tutorial/create-module.html")
	writeFixture(t, root, a.Document.Path, a.Source)
	id := a.Document.Units[0].ID
	c := &i18n.Catalog{}
	d := i18n.TranslationPackageDescriptor{ID: "surface-whitespace", AuthoritySHA256: digest([]byte("surface-whitespace")), Units: []i18n.AdaptedTranslationUnit{{Unit: i18n.TranslationUnit{ID: id, Kind: i18n.UnitKindPage, SourcePath: a.Document.Path, Source: a.Source, SourceSHA256: digest(a.Source)}, Adapter: a, StableIndex: 1, Route: a.Document.Route, WorkingSet: "one", WorkingSetLimit: 30}}}
	if err := c.RegisterTranslationPackage(d); err != nil {
		t.Fatal(err)
	}
	if err := c.UseTranslationPackage(d.ID); err != nil {
		t.Fatal(err)
	}
	initial, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}})
	if err != nil {
		t.Fatal(err)
	}
	bundle, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: initial.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	surfaceImport(t, root, c, bundle, map[string][]byte{id: bridgeEOF([]byte(a.Document.Units[0].Source))})
	if p, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: initial.BatchID}); err != nil || p.ValidationPassed != 1 {
		t.Fatal(p, err)
	}
	const old = "old-ordinary-qc"
	if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: old}); err != nil {
		t.Fatal(err)
	}
	if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: old, UnitIDs: []string{id}, Rating: "B", Finding: "Correct the independently reviewed ordinary prose.", ReviewerSession: "independent-qc"}); err != nil {
		t.Fatal(err)
	}
	revision, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}, AllowReexport: true, PreviousSnapshotID: old})
	if err != nil {
		t.Fatal(err)
	}
	bundle, _, err = i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: revision.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	if !ws1 {
		failedRaw = bridgeEOF([]byte(strings.Replace(a.Document.Units[0].Source, "Another sentence.", "Another sentence. \n", 1)))
	}
	surfaceImport(t, root, c, bundle, map[string][]byte{id: failedRaw})
	if p, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: revision.BatchID}); err != nil || p.RestoreFailed+p.ValidationFailed != 1 || (ws1 && p.ValidationFailed != 1) {
		t.Fatal("retry fixture must fail candidate whitespace hygiene", p, err)
	}
	retry, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: revision.BatchID, UnitID: id, ProtectedWhitespaceRepair: ws1})
	if err != nil {
		t.Fatal(err)
	}
	files, err := i18n.ReadTransportBundle(retry, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	fixed := bridgeEOF([]byte(a.Document.Units[0].Source))
	if ws1 {
		fixed = bytes.ReplaceAll(files["formal/whitespace-attempt/response.article"], []byte(" "), nil)
	}
	surfaceImport(t, root, c, retry, map[string][]byte{id: fixed})
	if p, err := i18n.ProcessRetranslationRetry(root, c, i18n.RetranslationRetryOptions{Locale: "zh-CN", BatchID: revision.BatchID, UnitID: id}); err != nil || p.ValidationPassed != 1 {
		t.Fatal(p, err)
	}
	previous := old
	var accepted *i18n.QualityCheckSnapshotManifest
	for i, snapshot := range []string{"accepted-retry", "finalized-carry"} {
		accepted, _, err = i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: snapshot})
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: snapshot, PreviousSnapshotID: previous, UnitIDs: []string{id}, Rating: "A", ReviewerSession: "independent-qc"}); err != nil {
				t.Fatal(err)
			}
		}
		if _, _, err := i18n.FinalizeQualityCheck(root, c, i18n.QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: snapshot, PreviousSnapshotID: previous}); err != nil {
			t.Fatal(err)
		}
		previous = snapshot
	}
	const review = "later-independent-surface"
	const finding = "Correct the link-label whitespace in this exact reviewed candidate."
	path := "data/locale-language/zh-CN/surface/" + review + ".json"
	data := []byte("synthetic immutable independent Surface evidence\n")
	writeFixture(t, root, path, data)
	ref := i18n.GlossaryArchiveReference{Path: path, SHA256: digest(data)}
	authority := &i18n.SurfaceReviewAuthority{Locale: "zh-CN", ReviewID: review, Stage: "failed", ReceiptIdentity: "synthetic-surface-identity", ScopeIdentity: "synthetic-surface-scope", Receipt: ref, Evidence: ref, Findings: []i18n.SurfaceLanguageFinding{{ID: a.Document.Path, Finding: finding, Class: i18n.SurfaceTranslationUnitLanguage, Artifacts: []i18n.SurfaceCandidateArtifact{{SnapshotID: accepted.SnapshotID, Unit: accepted.Units[0]}}}}}
	c.SurfaceAuthorityReader = func(string, string, string, bool, *i18n.Catalog) (*i18n.SurfaceReviewAuthority, error) {
		return authority, nil
	}
	r, _, err := i18n.RecordQualityCheckSurfaceReopen(root, c, i18n.QualityCheckSurfaceReopenOptions{Locale: "zh-CN", ReopenID: "ws1-surface-reopen", PreviousSnapshotID: accepted.SnapshotID, SurfaceReviewID: review, Finding: finding, UnitIDs: []string{id}, IntegratedSurface: true})
	if err != nil {
		t.Fatal(err)
	}
	exported, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}, AllowReexport: true, PreviousSnapshotID: accepted.SnapshotID, SurfaceReopenID: r.ReopenID})
	if err != nil {
		t.Fatal(err)
	}
	return root, c, exported.BatchID, accepted.Units[0], retry
}

func TestSurfaceTransportPassedWhitespacePredecessor(t *testing.T) {
	root, c, batch, predecessor, retry := surfaceWhitespacePredecessorFixture(t, true)
	if predecessor.Attempt != 2 {
		t.Fatal("fixture did not select the imported retry")
	}
	a := c.Adapted[0].Adapter.(PageAdapter)
	rawPath := "data/retranslation-runs/zh-CN/" + predecessor.SelectedBatchID + "/retries/" + predecessor.UnitID + "/attempt-002.article"
	raw := mustReadFixture(t, root, rawPath)
	if !bytes.HasPrefix(raw, []byte("⟪GTI18N_WS1_")) {
		t.Fatal("fixture is not WS1")
	}
	if _, err := a.Restore(string(raw)); err == nil {
		t.Fatal("ordinary decoder unexpectedly restored WS1")
	}
	files, err := i18n.ReadTransportBundle(retry, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	var codec struct {
		Repaired string `json:"repaired_candidate_sha256"`
	}
	if err := json.Unmarshal(files["formal/whitespace-attempt/codec.json"], &codec); err != nil || codec.Repaired != predecessor.CandidateSHA256 {
		t.Fatal("canonical imported codec did not prove the selected candidate", err)
	}
	before := map[string]string{}
	if err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			before[path] = digest(b)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	plan, err := i18n.PrepareSurfaceRevisionTransport(root, c, "zh-CN", batch, nil, false)
	if err != nil {
		t.Fatal("selected WS1 Surface discovery", err)
	}
	if !plan.CurrentInputs || plan.RevisionTransportCapable || plan.Recorded || plan.Mutation != "none" || len(plan.Authority.Bindings) != 1 {
		t.Fatal("discovery granted editing authority", plan)
	}
	binding := plan.Authority.Bindings[0]
	if !reflect.DeepEqual(binding.Predecessor, predecessor) || binding.Raw.Path != rawPath || binding.Raw.SHA256 != digest(raw) || len(binding.Projection.Available) == 0 || len(binding.Projection.Editable) != 0 {
		t.Fatal("wrong frozen predecessor/source regions", binding)
	}
	if _, err := os.Stat(filepath.Join(root, plan.Path)); !os.IsNotExist(err) {
		t.Fatal("discovery published receipt", err)
	}
	after := map[string]string{}
	if err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			after[path] = digest(b)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatal("readonly discovery modified immutable inputs")
	}
	request := surfaceCapabilityRequest(t, plan, false)
	preflight, err := i18n.PrepareSurfaceRevisionTransport(root, c, "zh-CN", batch, &request, false)
	if err != nil || !preflight.RevisionTransportCapable || preflight.Recorded {
		t.Fatal("explicit Surface scope preflight", preflight, err)
	}
	projection := preflight.Authority.Bindings[0].Projection
	if !reflect.DeepEqual(projection.Editable, request.Units[0].Regions) || len(projection.Editable) != 1 || strings.Contains(projection.Template, "Another sentence.") || strings.Contains(projection.Template, "https://example.test") {
		t.Fatal("WS1 origin expanded unselected prose/technical scope", projection)
	}
	decoder, err := a.ReadSurfaceTransportProjection(projection.Codec)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := decoder.Restore(projection.Template)
	if err != nil || !bytes.Equal(bridgeEOF(restored), mustReadFixture(t, root, predecessor.CandidatePath)) {
		t.Fatal("Surface projection changed reviewed bytes", err)
	}
	if _, err := decoder.Restore(projection.Template + "<script>foreign</script>"); err == nil {
		t.Fatal("text/markup outside Surface regions accepted")
	}
	if _, err := os.Stat(filepath.Join(root, plan.Path)); !os.IsNotExist(err) {
		t.Fatal("preflight recorded receipt", err)
	}
	// The shared primitive/adapter are current machine dependencies, while the
	// exact retry archive and import remain immutable provenance dependencies.
	deps := map[string]string{}
	for _, ref := range plan.Authority.Dependencies {
		deps[ref.Path] = ref.SHA256
	}
	for _, path := range []string{"internal/i18n/whitespace_same_unit_bridge.go", "internal/sitecontent/whitespace_same_unit_bridge.go", "data/generation-archives/zh-CN/" + digest(retry) + ".zip"} {
		if deps[path] != digest(mustReadFixture(t, root, path)) {
			t.Fatal("WS1 construction/provenance not hash-bound", path)
		}
	}
	importPath := "data/retranslation-runs/zh-CN/" + predecessor.SelectedBatchID + "/generation-imports/" + predecessor.UnitID + "-attempt-002-manifest.json"
	receiptBytes := mustReadFixture(t, root, importPath)
	archivePath := "data/generation-archives/zh-CN/" + digest(retry) + ".zip"
	validationBytes := mustReadFixture(t, root, predecessor.ValidationPath)
	for _, mode := range []string{"missing-import", "archive", "attempt", "receipt-sha", "raw", "candidate", "validation-history", "source", "input", "unsupported-composition", "codec-schema", "codec-unit", "codec-batch", "codec-attempt", "codec-source", "codec-input", "codec-repairs", "codec-unknown-field"} {
		t.Run(mode, func(t *testing.T) {
			catalog := c
			path := importPath
			switch mode {
			case "archive":
				path = archivePath
			case "attempt":
				path = predecessor.ValidationPath
			case "raw":
				path = rawPath
			case "candidate":
				path = predecessor.CandidatePath
			case "validation-history":
				path = "data/retranslation-runs/zh-CN/" + predecessor.SelectedBatchID + "/retries/" + predecessor.UnitID + "/attempt-001-validation.json"
			case "source":
				path = a.Document.Path
			case "input":
				path = "data/retranslation-runs/zh-CN/" + predecessor.SelectedBatchID + "/inputs/" + predecessor.UnitID + ".article"
			}
			original := mustReadFixture(t, root, path)
			defer writeFixture(t, root, path, original)
			switch {
			case mode == "missing-import":
				if err := os.Remove(filepath.Join(root, path)); err != nil {
					t.Fatal(err)
				}
			case mode == "attempt":
				var v i18n.RetranslationValidation
				if err := json.Unmarshal(validationBytes, &v); err != nil {
					t.Fatal(err)
				}
				v.Attempt++
				writeFixture(t, root, path, mustEncodeFixture(t, v))
			case mode == "receipt-sha":
				var receipt i18n.GenerationResultBundleManifest
				if err := json.Unmarshal(receiptBytes, &receipt); err != nil {
					t.Fatal(err)
				}
				receipt.GenerationManifest.SHA256 = digest([]byte("wrong manifest"))
				writeFixture(t, root, path, mustEncodeFixture(t, receipt))
			case strings.HasPrefix(mode, "codec-"):
				badBundle := rewriteSurfaceGenerationBundle(t, retry, func(files map[string][]byte) {
					key := "formal/whitespace-attempt/codec.json"
					b := files[key]
					var codec map[string]json.RawMessage
					if err := json.Unmarshal(b, &codec); err != nil {
						t.Fatal(err)
					}
					var oldIdentity string
					_ = json.Unmarshal(codec["identity_sha256"], &oldIdentity)
					switch mode {
					case "codec-schema":
						b = bytes.Replace(b, []byte("go-tour-i18n/protected-structural-whitespace-attempt/v1"), []byte("unknown-codec"), 1)
					case "codec-unit":
						b = bytes.Replace(b, []byte(`"unit_id":"`+predecessor.UnitID+`"`), []byte(`"unit_id":"foreign"`), 1)
					case "codec-batch":
						b = bytes.Replace(b, []byte(`"batch_id":"`+predecessor.SelectedBatchID+`"`), []byte(`"batch_id":"foreign"`), 1)
					case "codec-attempt":
						b = bytes.Replace(b, []byte(`"attempt":2`), []byte(`"attempt":3`), 1)
					case "codec-source":
						b = bytes.Replace(b, []byte(`"source_sha256":"`+predecessor.SourceSHA256+`"`), []byte(`"source_sha256":"`+strings.Repeat("0", 64)+`"`), 1)
					case "codec-input":
						inputSHA := digest(files["formal/inputs/"+predecessor.UnitID+".article"])
						b = bytes.Replace(b, []byte(`"input_sha256":"`+inputSHA+`"`), []byte(`"input_sha256":"`+strings.Repeat("0", 64)+`"`), 1)
					case "codec-repairs":
						var repairs []i18n.StructuralWhitespaceRepair
						if err := json.Unmarshal(codec["repairs"], &repairs); err != nil {
							t.Fatal(err)
						}
						from := fmt.Sprintf(`"source_start":%d`, repairs[0].Origins[0].SourceStart)
						b = bytes.Replace(b, []byte(from), []byte(fmt.Sprintf(`"source_start":%d`, repairs[0].Origins[0].SourceStart+1)), 1)
					case "codec-unknown-field":
						b = append(append(bytes.Clone(b[:len(b)-1]), []byte(`,"unknown_authority":true`)...), '}')
					}
					if bytes.Equal(b, files[key]) {
						t.Fatal("codec negative did not change bytes", mode)
					}
					b = bytes.Replace(b, []byte(`"identity_sha256":"`+oldIdentity+`"`), []byte(`"identity_sha256":""`), 1)
					identity := digest(b)
					files[key] = bytes.Replace(b, []byte(`"identity_sha256":""`), []byte(`"identity_sha256":"`+identity+`"`), 1)
				})
				fs, err := i18n.ReadTransportBundle(badBundle, 8192, 64<<20)
				if err != nil {
					t.Fatal(err)
				}
				var gm i18n.GenerationBundleManifest
				if err := json.Unmarshal(fs["manifest.json"], &gm); err != nil {
					t.Fatal(err)
				}
				var receipt i18n.GenerationResultBundleManifest
				if err := json.Unmarshal(receiptBytes, &receipt); err != nil {
					t.Fatal(err)
				}
				receipt.GenerationBundleSHA256, receipt.InputIdentitySHA256 = digest(badBundle), gm.InputIdentitySHA256
				receipt.GenerationManifest = i18n.NewTransportBundleFile("generation-manifest.json", "", fs["manifest.json"])
				badPath := "data/generation-archives/zh-CN/" + receipt.GenerationBundleSHA256 + ".zip"
				writeFixture(t, root, badPath, badBundle)
				defer os.Remove(filepath.Join(root, badPath))
				writeFixture(t, root, importPath, mustEncodeFixture(t, receipt))
			case mode == "unsupported-composition":
				copy := *c
				copy.Adapted = append([]i18n.AdaptedTranslationUnit(nil), c.Adapted...)
				copy.Adapted[0].Adapter = surfaceNoWhitespaceComposition{a}
				copy.TranslationPackages = append([]i18n.TranslationPackageDescriptor(nil), c.TranslationPackages...)
				copy.TranslationPackages[0].Units = append([]i18n.AdaptedTranslationUnit(nil), c.TranslationPackages[0].Units...)
				copy.TranslationPackages[0].Units[0].Adapter = copy.Adapted[0].Adapter
				catalog = &copy
			default:
				writeFixture(t, root, path, append(bytes.Clone(original), 'x'))
			}
			if _, err := i18n.PrepareSurfaceRevisionTransport(root, catalog, "zh-CN", batch, nil, false); err == nil {
				t.Fatal("invalid WS1 predecessor accepted", mode)
			}
			if _, err := os.Stat(filepath.Join(root, plan.Path)); !os.IsNotExist(err) {
				t.Fatal("negative discovery recorded receipt", err)
			}
		})
	}
}

func TestSurfaceTransportOrdinaryRetryIsNotWhitespace(t *testing.T) {
	root, c, batch, predecessor, retry := surfaceWhitespacePredecessorFixture(t, false)
	files, err := i18n.ReadTransportBundle(retry, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	if _, present := files["formal/whitespace-attempt/codec.json"]; present || predecessor.Attempt != 2 {
		t.Fatal("ordinary retry acquired WS1")
	}
	raw := mustReadFixture(t, root, "data/retranslation-runs/zh-CN/"+predecessor.SelectedBatchID+"/retries/"+predecessor.UnitID+"/attempt-002.article")
	a := c.Adapted[0].Adapter.(PageAdapter)
	got, err := a.Restore(string(raw))
	if err != nil || digest(got) != predecessor.CandidateSHA256 {
		t.Fatal("ordinary attempt-2 decoder changed", err)
	}
	plan, err := i18n.PrepareSurfaceRevisionTransport(root, c, "zh-CN", batch, nil, false)
	if err != nil || !plan.CurrentInputs || plan.RevisionTransportCapable || plan.Recorded || len(plan.Authority.Bindings[0].Projection.Editable) != 0 {
		t.Fatal("ordinary retry Surface contract changed", plan, err)
	}
}

// Keep a source adapter that can provide all normal Surface/current gates but
// explicitly cannot supply the WS1-to-ordinary construction proof.
type surfaceNoWhitespaceComposition struct{ PageAdapter }

// The current QC archive owns the selected editor. Exercise the missing
// composition capability on that decoded editor as well as on the source.
func (a surfaceNoWhitespaceComposition) ReadSurfaceTransportProjection(codec json.RawMessage) (i18n.TranslationUnitAdapter, error) {
	editor, err := a.PageAdapter.ReadSurfaceTransportProjection(codec)
	if err != nil {
		return nil, err
	}
	return &surfaceNoWhitespaceEditor{editor.(*surfacePageTransport)}, nil
}

type surfaceNoWhitespaceEditor struct{ *surfacePageTransport }

func (a *surfaceNoWhitespaceEditor) BridgeWhitespaceRevision([]byte, []byte, []i18n.StructuralWhitespaceRepair) (i18n.TranslationUnitAdapter, []byte, error) {
	return nil, nil, fmt.Errorf("unsupported WS1 editor composition")
}

func (a surfaceNoWhitespaceComposition) BridgeWhitespaceRevision([]byte, []byte, []i18n.StructuralWhitespaceRepair) (i18n.TranslationUnitAdapter, []byte, error) {
	return nil, nil, fmt.Errorf("unsupported WS1 source composition")
}
