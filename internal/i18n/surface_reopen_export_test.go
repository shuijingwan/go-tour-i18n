package i18n

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestSupersededQCExportOrdinaryProvenance(t *testing.T) {
	u := &TranslationUnit{ID: "fixture/item", Kind: UnitKindPage, SourcePath: "fixtures/item.md", SourceSHA256: sum([]byte("source"))}
	input := RetranslationBatchUnit{InputSHA256: sum([]byte("saved input")), ProtectedTokenCount: 3}
	judgment := QualityCheckResult{Index: 1, UnitID: u.ID, Rating: "B", Finding: "Exact original independent finding."}
	record := RetranslationBatchUnit{UnitID: u.ID, UnitKind: u.Kind, SourcePath: u.SourcePath, SourceSHA256: u.SourceSHA256,
		InputPath: "inputs/fixture-item.article", InputSHA256: input.InputSHA256, ProtectedTokenCount: input.ProtectedTokenCount,
		PreviousSnapshotID: "old-review", RevisionFeedbackSource: "quality_check", PreviousRating: judgment.Rating, PreviousFinding: judgment.Finding}
	for _, rating := range []string{"B", "C", "D"} {
		for _, issues := range [][]string{nil, {}} {
			legal, original := record, judgment
			legal.PreviousRating, original.Rating, legal.PreviousReviewIssues = rating, rating, issues
			if !matchesOrdinaryQCExportProvenance(legal, u, "old-review", original, input) {
				t.Fatalf("legal ordinary QC record rejected: rating=%s issues=%#v", rating, issues)
			}
		}
	}
	// Exercise every real struct field, including every optional provenance
	// field. A future field silently ignored by the predicate fails this test.
	typ := reflect.TypeOf(record)
	for i := 0; i < typ.NumField(); i++ {
		t.Run(typ.Field(i).Name, func(t *testing.T) {
			bad := record
			field := reflect.ValueOf(&bad).Elem().Field(i)
			switch field.Kind() {
			case reflect.String:
				field.SetString(field.String() + "-foreign")
			case reflect.Int:
				field.SetInt(field.Int() + 1)
			case reflect.Pointer:
				field.Set(reflect.New(field.Type().Elem()))
			case reflect.Slice:
				field.Set(reflect.ValueOf([]string{"foreign review issue"}))
			default:
				t.Fatal("new provenance field requires an explicit contract test", field.Kind())
			}
			if matchesOrdinaryQCExportProvenance(bad, u, "old-review", judgment, input) {
				t.Fatal("changed or forbidden provenance accepted", typ.Field(i).Name)
			}
		})
	}
	for _, rating := range []string{"A", "", "unknown"} {
		bad, original := record, judgment
		bad.PreviousRating, original.Rating = rating, rating
		if matchesOrdinaryQCExportProvenance(bad, u, "old-review", original, input) {
			t.Fatal("non-B/C/D origin accepted", rating)
		}
	}
}

func TestSurfaceReopenExportAfterCorrectedAncestorQC(t *testing.T) {
	root, c, ids := futureContentFixtureSize(t, 1)
	checkpointGenerate(t, root, c, ids)
	const old = "original-non-a-review"
	s := futureSnapshot(t, root, c, old)
	futureRecord(t, root, c, old, "", "B", "Original finding later withdrawn by its Independent Reviewer.", ids)
	o := RetranslationExportOptions{Locale: "zh-CN", Generator: RetranslationGeneratorChatGPT, UnitIDs: ids, AllowReexport: true, PreviousSnapshotID: old, BatchID: "chatgpt-zh-CN-900"}
	branch, err := ExportRetranslationBatch(root, c, o)
	if err != nil {
		t.Fatal(err)
	}
	// Match the real false negative: original B/finding and its export remain
	// immutable, while a separate legitimate correction overlays A/empty finding.
	correction, err := RecordQualityCheckCorrection(root, c, correctionEvidenceFor(t, root, s, ids[0]))
	if err != nil {
		t.Fatal(err)
	}
	original, err := readOriginalQualityCheckResults(root, o.Locale, s)
	if err != nil {
		t.Fatal(err)
	}
	effective, err := readQualityCheckResults(root, o.Locale, s)
	if err != nil || original.Results[0].Rating != "B" || effective.Results[0].Rating != "A" || effective.Results[0].Finding != "" {
		t.Fatal("fixture must distinguish original export provenance from corrected judgment", original, effective, err)
	}
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: o.Locale, SnapshotID: old}); err != nil {
		t.Fatal(err)
	}
	// Install the shared Surface fixture's complete machine authority before
	// freezing a zero-review successor's current re-attestation.
	aggregateSurfaceAuthorityFixture(t, root, c, old)
	const current = "accepted-after-correction"
	futureSnapshot(t, root, c, current)
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: o.Locale, SnapshotID: current, PreviousSnapshotID: old}); err != nil {
		t.Fatal(err)
	}
	_, reopen := aggregateSurfaceAuthorityFixture(t, root, c, current)
	if _, _, err := RecordQualityCheckSurfaceReopen(root, c, reopen); err != nil {
		t.Fatal(err)
	}
	o.PreviousSnapshotID, o.SurfaceReopenID, o.BatchID = current, reopen.ReopenID, "chatgpt-zh-CN-901"
	data, err := readCompatibilityFile(root, correction.Path)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"tampered-correction", "missing-correction"} {
		t.Run(name, func(t *testing.T) {
			defer writeSnapshotSource(t, root, correction.Path, data)
			if name == "missing-correction" {
				if err := os.Remove(filepath.Join(root, correction.Path)); err != nil {
					t.Fatal(err)
				}
			} else {
				writeSnapshotSource(t, root, correction.Path, append(bytes.Clone(data), 'x'))
			}
			if _, _, err := TerminateRetranslationBranch(root, c, o.Locale, branch.BatchID, current, false); err == nil {
				t.Fatal("unverified correction accepted")
			}
		})
	}
	if _, recorded, err := TerminateRetranslationBranch(root, c, o.Locale, branch.BatchID, current, true); err != nil || !recorded {
		t.Fatal("explicit termination after the independent correction", recorded, err)
	}
	result, err := ExportRetranslationBatch(root, c, o)
	if err != nil || result.UnitCount != 1 {
		t.Fatal("later correction retroactively changed original export provenance", result, err)
	}
	m, err := readRetranslationProcessManifest(filepath.Join(root, branch.BatchPath), o.Locale, branch.BatchID)
	if err != nil || m.Units[0].PreviousRating != "B" || m.Units[0].PreviousFinding != original.Results[0].Finding {
		t.Fatal("original branch was rewritten", m, err)
	}
}

func TestSurfaceReopenExportAfterFinalizedAncestorBranch(t *testing.T) {
	testSurfaceReopenExportAfterFinalizedAncestorBranch(t, false)
}

func TestSurfaceReopenExportAfterFinalizedBridgeBranch(t *testing.T) {
	testSurfaceReopenExportAfterFinalizedAncestorBranch(t, true)
}

// Isolate consumption of an already-recorded frozen receipt. Source-owned
// bridge construction/decoding is covered by the existing WS1 bridge tests.
func supersededBridgeReceiptFixture(t *testing.T, root string, c *Catalog, branch *RetranslationExportResult, snapshot *QualityCheckSnapshotManifest) (*QualityCheckSurfaceReopen, GlossaryArchiveReference) {
	t.Helper()
	m, err := readRetranslationProcessManifest(filepath.Join(root, branch.BatchPath), branch.Locale, branch.BatchID)
	if err != nil {
		t.Fatal(err)
	}
	record, old := m.Units[0], snapshot.Units[0]
	e, err := readSnapshotUnitRepositoryEvidence(root, c, branch.Locale, old)
	if err != nil {
		t.Fatal(err)
	}
	ref := func(path string) GlossaryArchiveReference {
		data, err := readCompatibilityFile(root, path)
		if err != nil {
			t.Fatal(err)
		}
		return GlossaryArchiveReference{Path: path, SHA256: sum(data)}
	}
	base := "data/retranslation-runs/" + branch.Locale + "/" + old.SelectedBatchID + "/"
	snapshotRef := ref(filepath.ToSlash(qualityCheckSnapshotManifestPath("", branch.Locale, snapshot.SnapshotID)))
	qcRef := ref(filepath.ToSlash(qualityCheckResultsPath("", branch.Locale, snapshot.SnapshotID)))
	writeSnapshotSource(t, root, "engineering/old-bridge-review.md", []byte(old.UnitID+": "+record.PreviousFinding+"\n"))
	review := ref("engineering/old-bridge-review.md")
	importRef := ref(base + "generation-imports/initial-manifest.json")
	var imported GenerationResultBundleManifest
	data, _ := readCompatibilityFile(root, importRef.Path)
	if err := json.Unmarshal(data, &imported); err != nil {
		t.Fatal(err)
	}
	input := ref(base + e.record.InputPath)
	text, _ := readCompatibilityFile(root, input.Path)
	pkg, identity, _, _, err := translationAuthorizationScope(c)
	if err != nil {
		t.Fatal(err)
	}
	binding := SameUnitBridgeBinding{UnitID: old.UnitID, ProtectedInput: input, FormalInputSHA256: input.SHA256,
		OriginalManifest: ref(base + "manifest.json"), OriginalResult: ref(base + "result.json"), Raw: ref(base + e.validation.RawResponsePath),
		Import: importRef, Archive: ref(importedGenerationArchive(branch.Locale, imported.GenerationBundleSHA256)),
		Template: string(text), TemplateSHA256: sum(text), CurrentAuthority: sum([]byte("frozen adapter authority"))}
	a := &SameUnitBridgeAuthority{PackageIdentity: identity, ProjectionImplementationSHA256: sum([]byte("historical bridge implementation")),
		Options: SameUnitBridgeOptions{Locale: branch.Locale, ContentPackage: pkg, BridgeID: "old-ordinary-qc-bridge", PreviousSnapshotID: snapshot.SnapshotID, SnapshotSHA256: snapshotRef.SHA256, ReviewerEvidence: review, UnitIDs: []string{old.UnitID}}, Bindings: []SameUnitBridgeBinding{binding}}
	for _, u := range snapshot.Units {
		a.OrderedUnits = append(a.OrderedUnits, u.UnitID)
	}
	for _, d := range []GlossaryArchiveReference{snapshotRef, qcRef, review, input, binding.OriginalManifest, binding.OriginalResult, binding.Raw, binding.Import, binding.Archive, ref(old.SourcePath), ref(old.CandidatePath), ref(old.ValidationPath)} {
		a.FrozenDependencies = append(a.FrozenDependencies, d)
	}
	sort.Slice(a.FrozenDependencies, func(i, j int) bool { return a.FrozenDependencies[i].Path < a.FrozenDependencies[j].Path })
	a.Dependencies = append([]GlossaryArchiveReference(nil), a.FrozenDependencies...)
	writeSnapshotSource(t, root, "engineering/old-bridge-implementation.go", []byte("frozen implementation\n"))
	a.Dependencies = append(a.Dependencies, ref("engineering/old-bridge-implementation.go"))
	r := &QualityCheckSurfaceReopen{SchemaVersion: qualityCheckSurfaceReopenSchemaVersion, EvidenceType: qualityCheckSurfaceReopenEvidenceType, Locale: branch.Locale, ReopenID: a.Options.BridgeID, PreviousSnapshotID: snapshot.SnapshotID, AuthoritySource: SameUnitBridgeAuthoritySource, SameUnitBridge: a, UnitCount: 1,
		Units: []QualityCheckSurfaceReopenUnit{{UnitID: old.UnitID, Index: old.Index, Snapshot: old, PreviousRating: record.PreviousRating, Finding: record.PreviousFinding}}}
	a.Identity = sameUnitBridgeIdentity(r)
	path := "data/quality-check-reopens/" + branch.Locale + "/" + r.ReopenID + ".json"
	writeSnapshotSource(t, root, path, bridgeReceiptBytes(r))
	bridge := ref(path)
	m.Units[0].RepresentationBridge = &bridge
	if err := writeTranslationJSON(filepath.Join(root, branch.BatchPath, "manifest.json"), m); err != nil {
		t.Fatal(err)
	}
	if _, err := readFrozenSameUnitBridge(root, branch.Locale, bridge); err != nil {
		t.Fatal(err)
	}
	return r, bridge
}

func testSurfaceReopenExportAfterFinalizedAncestorBranch(t *testing.T, bridge bool) {
	root, c, ids := futureContentFixture(t)
	checkpointGenerate(t, root, c, ids)
	const old = "old-review"
	oldSnapshot := futureSnapshot(t, root, c, old)
	futureRecord(t, root, c, old, "", "B", "Old independent QC defect.", ids[:1])
	for _, id := range ids[1:] {
		futureRecord(t, root, c, old, "", "A", "", []string{id})
	}
	o := RetranslationExportOptions{Locale: "zh-CN", Generator: RetranslationGeneratorChatGPT, UnitIDs: ids[:1], AllowReexport: true, PreviousSnapshotID: old, BatchID: "chatgpt-zh-CN-004"}
	revision, err := ExportRetranslationBatch(root, c, o)
	if err != nil {
		t.Fatal(err)
	}
	// Seed the historical abandoned export in the fixture. Today's exact
	// ordinary exporter rejects a second export from the same QC event, even
	// for the larger batch number. Normal termination still handles old data.
	abandoned := *revision
	abandoned.BatchID = "chatgpt-zh-CN-900"
	abandoned.BatchPath = retranslationBranchPath(o.Locale, abandoned.BatchID)
	branch := &abandoned
	oldManifest, err := readRetranslationProcessManifest(filepath.Join(root, revision.BatchPath), o.Locale, revision.BatchID)
	if err != nil {
		t.Fatal(err)
	}
	oldManifest.BatchID = branch.BatchID
	for _, row := range oldManifest.Units {
		data, err := readCompatibilityFile(root, revision.BatchPath+"/"+row.InputPath)
		if err != nil {
			t.Fatal(err)
		}
		writeSnapshotSource(t, root, branch.BatchPath+"/"+row.InputPath, data)
	}
	if err := writeTranslationJSON(filepath.Join(root, branch.BatchPath, "manifest.json"), oldManifest); err != nil {
		t.Fatal(err)
	}
	var frozenBridge *QualityCheckSurfaceReopen
	var bridgeRef GlossaryArchiveReference
	if bridge {
		frozenBridge, bridgeRef = supersededBridgeReceiptFixture(t, root, c, branch, oldSnapshot)
	}
	// Process and independently review the legal revision. The abandoned
	// branch's larger batch number proves no ancestry.
	bundle, m, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: o.Locale, BatchID: revision.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	_, files, err := readGenerationBundle(bundle)
	if err != nil {
		t.Fatal(err)
	}
	raw := files["formal/inputs/"+filepath.Base(m.ExpectedOutputs[0].BundlePath)]
	updated := bytes.Replace(raw, []byte("Read this message."), []byte("Read this updated message."), 1)
	if bytes.Equal(raw, updated) {
		t.Fatal("fixture did not revise the reviewed candidate")
	}
	futureImport(t, root, c, bundle, map[string][]byte{ids[0]: updated})
	if result, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: o.Locale, BatchID: revision.BatchID}); err != nil || result.ValidationPassed != 1 {
		t.Fatal(result, err)
	}
	const intermediate = "second-review"
	futureSnapshot(t, root, c, intermediate)
	futureRecord(t, root, c, intermediate, old, "C", "The revised message still needs a correction.", ids[:1])
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: o.Locale, SnapshotID: intermediate, PreviousSnapshotID: old}); err == nil || !strings.Contains(err.Error(), "A-only") {
		t.Fatal("intermediate C passed Finalization", err)
	}
	o.PreviousSnapshotID, o.BatchID = intermediate, "chatgpt-zh-CN-005"
	second, err := ExportRetranslationBatch(root, c, o)
	if err != nil {
		t.Fatal(err)
	}
	secondBundle, secondManifest, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: o.Locale, BatchID: second.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	_, secondFiles, err := readGenerationBundle(secondBundle)
	if err != nil {
		t.Fatal(err)
	}
	secondRaw := secondFiles["formal/protected-candidates/"+filepath.Base(secondManifest.ExpectedOutputs[0].BundlePath)]
	secondOutput := bytes.Replace(secondRaw, []byte("Read this updated message."), []byte("Read the corrected message."), 1)
	if bytes.Equal(secondOutput, secondRaw) {
		t.Fatal("fixture did not revise the second reviewed candidate")
	}
	futureImport(t, root, c, secondBundle, map[string][]byte{ids[0]: secondOutput})
	if result, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: o.Locale, BatchID: second.BatchID}); err != nil || result.ValidationPassed != 1 {
		t.Fatal(result, err)
	}
	const current = "accepted-successor"
	futureSnapshot(t, root, c, current)
	futureRecord(t, root, c, current, intermediate, "A", "", ids[:1])
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: o.Locale, SnapshotID: current, PreviousSnapshotID: intermediate}); err != nil {
		t.Fatal(err)
	}
	_, reopen := aggregateSurfaceAuthorityFixture(t, root, c, current)
	if _, _, err := RecordQualityCheckSurfaceReopen(root, c, reopen); err != nil {
		t.Fatal(err)
	}
	o.PreviousSnapshotID, o.SurfaceReopenID, o.UnitIDs = current, reopen.ReopenID, ids
	o.BatchID = "chatgpt-zh-CN-901"
	manifestPath := branch.BatchPath + "/manifest.json"
	manifestBytes, err := readCompatibilityFile(root, manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := decodeRetranslationManifest(manifestBytes)
	if err != nil {
		t.Fatal(err)
	}
	inputPath := branch.BatchPath + "/" + manifest.Units[0].InputPath
	input, err := readCompatibilityFile(root, inputPath)
	if err != nil {
		t.Fatal(err)
	}
	reject := func(t *testing.T) {
		t.Helper()
		if _, err := ExportRetranslationBatch(root, c, o); err == nil {
			t.Fatal("conflicting or unproved export branch accepted")
		}
		if _, err := os.Lstat(filepath.Join(root, "data/retranslation-runs/zh-CN", o.BatchID)); !os.IsNotExist(err) {
			t.Fatal("rejected export published a batch", err)
		}
	}
	cases := []string{"same-predecessor", "same-reopen", "hidden-current-export", "unknown-ancestor", "unknown-provenance-field", "wrong-finding", "wrong-source", "input-tamper", "input-rehashed", "input-missing", "processed", "imported", "raw-response", "candidate", "validation", "pending-output", "ancestor-tamper", "ancestor-missing"}
	if bridge {
		cases = append(cases, "missing-bridge", "bridge-sha", "tampered-bridge", "bridge-locale", "bridge-predecessor", "bridge-unit", "bridge-snapshot", "bridge-rating", "bridge-finding", "bridge-options", "bridge-unknown-field", "bridge-current-validation", "bridge-dependency")
	}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			bad := *manifest
			bad.Units = append([]RetranslationBatchUnit(nil), manifest.Units...)
			defer writeSnapshotSource(t, root, manifestPath, manifestBytes)
			if strings.HasPrefix(name, "bridge-") || name == "missing-bridge" || name == "tampered-bridge" {
				data, err := readCompatibilityFile(root, bridgeRef.Path)
				if err != nil {
					t.Fatal(err)
				}
				defer writeSnapshotSource(t, root, bridgeRef.Path, data)
				var receipt QualityCheckSurfaceReopen
				if err := json.Unmarshal(data, &receipt); err != nil {
					t.Fatal(err)
				}
				switch name {
				case "missing-bridge":
					if err := os.Remove(filepath.Join(root, bridgeRef.Path)); err != nil {
						t.Fatal(err)
					}
				case "tampered-bridge":
					writeSnapshotSource(t, root, bridgeRef.Path, append(bytes.Clone(data), 'x'))
				case "bridge-sha":
					wrong := bridgeRef
					wrong.SHA256 = sum([]byte("wrong bridge"))
					bad.Units[0].RepresentationBridge = &wrong
				case "bridge-dependency":
					d := receipt.SameUnitBridge.Options.ReviewerEvidence
					b, _ := readCompatibilityFile(root, d.Path)
					defer writeSnapshotSource(t, root, d.Path, b)
					writeSnapshotSource(t, root, d.Path, append(bytes.Clone(b), 'x'))
				default:
					switch name {
					case "bridge-locale":
						receipt.Locale = "fr-FR"
					case "bridge-predecessor":
						receipt.PreviousSnapshotID = "foreign-snapshot"
					case "bridge-unit":
						receipt.Units[0].UnitID = "foreign-unit"
					case "bridge-snapshot":
						receipt.Units[0].Snapshot.CandidateSHA256 = sum([]byte("foreign candidate"))
					case "bridge-rating":
						receipt.Units[0].PreviousRating = "D"
					case "bridge-finding":
						receipt.Units[0].Finding = "Foreign finding."
					case "bridge-options":
						receipt.SameUnitBridge.Options.UnitIDs = []string{"foreign-unit"}
					case "bridge-current-validation":
						receipt.AuthoritySource = CurrentValidationAuthority
					}
					receipt.SameUnitBridge.Identity = sameUnitBridgeIdentity(&receipt)
					data = bridgeReceiptBytes(&receipt)
					if name == "bridge-unknown-field" {
						var wire map[string]any
						if err := json.Unmarshal(data, &wire); err != nil {
							t.Fatal(err)
						}
						wire["same_unit_bridge"].(map[string]any)["unknown_provenance"] = true
						data = append(mustJSON(wire), '\n')
					}
					writeSnapshotSource(t, root, bridgeRef.Path, data)
					changed := bridgeRef
					changed.SHA256 = sum(data)
					bad.Units[0].RepresentationBridge = &changed
				}
			}
			switch name {
			case "same-predecessor":
				bad.Units[0].PreviousSnapshotID = current
			case "same-reopen":
				bad.Units[0].RevisionFeedbackSource = "surface_review"
				bad.Units[0].RevisionAuthorizationID = reopen.ReopenID
			case "hidden-current-export":
				// A numerically newer abandoned branch cannot hide a conflicting
				// current-predecessor export elsewhere in the batch namespace.
				conflict := bad
				conflict.BatchID = "chatgpt-zh-CN-006"
				conflict.Units = append([]RetranslationBatchUnit(nil), bad.Units...)
				conflict.Units[0].PreviousSnapshotID = current
				conflictPath := "data/retranslation-runs/zh-CN/" + conflict.BatchID
				writeSnapshotSource(t, root, conflictPath+"/inputs/"+filepath.Base(inputPath), input)
				if err := writeTranslationJSON(filepath.Join(root, conflictPath, "manifest.json"), conflict); err != nil {
					t.Fatal(err)
				}
				defer os.RemoveAll(filepath.Join(root, conflictPath))
			case "unknown-ancestor":
				bad.Units[0].PreviousSnapshotID = "unrelated-review"
			case "wrong-finding":
				bad.Units[0].PreviousFinding = "Unbound finding."
			case "wrong-source":
				bad.Units[0].SourceSHA256 = sum([]byte("changed source"))
			case "input-tamper", "input-rehashed", "input-missing":
				defer writeSnapshotSource(t, root, inputPath, input)
				if name == "input-missing" {
					if err := os.Remove(filepath.Join(root, inputPath)); err != nil {
						t.Fatal(err)
					}
				} else {
					writeSnapshotSource(t, root, inputPath, append(bytes.Clone(input), 'x'))
					if name == "input-rehashed" {
						bad.Units[0].InputSHA256 = sum(append(bytes.Clone(input), 'x'))
					}
				}
			case "processed", "imported", "raw-response", "candidate", "validation", "pending-output":
				path := map[string]string{"processed": "result.json", "imported": "generation-imports/initial-manifest.json", "raw-response": "raw-responses/output.article", "candidate": "candidates/output.article", "validation": "validation/output.json", "pending-output": ".generation-import.pending"}[name]
				writeSnapshotSource(t, root, branch.BatchPath+"/"+path, []byte("must not be ignored\n"))
				defer os.RemoveAll(filepath.Join(root, branch.BatchPath, strings.Split(path, "/")[0]))
			case "ancestor-tamper", "ancestor-missing":
				path := filepath.ToSlash(qualityCheckResultsPath("", o.Locale, old))
				data, err := readCompatibilityFile(root, path)
				if err != nil {
					t.Fatal(err)
				}
				defer writeSnapshotSource(t, root, path, data)
				if name == "ancestor-missing" {
					if err := os.Remove(filepath.Join(root, path)); err != nil {
						t.Fatal(err)
					}
				} else {
					writeSnapshotSource(t, root, path, append(bytes.Clone(data), 'x'))
				}
			}
			if err := writeTranslationJSON(filepath.Join(root, manifestPath), bad); err != nil {
				t.Fatal(err)
			}
			if name == "unknown-provenance-field" {
				var wire map[string]any
				if err := json.Unmarshal(mustJSON(bad), &wire); err != nil {
					t.Fatal(err)
				}
				wire["units"].([]any)[0].(map[string]any)["unknown_provenance"] = "foreign"
				if err := writeTranslationJSON(filepath.Join(root, manifestPath), wire); err != nil {
					t.Fatal(err)
				}
			}
			if name != "hidden-current-export" {
				if _, _, err := TerminateRetranslationBranch(root, c, o.Locale, branch.BatchID, current, false); err == nil {
					t.Fatal("conflicting or unproved branch passed termination inspection")
				}
			}
			reject(t)
		})
	}
	if bridge {
		// Obsolete implementation is not a new CURRENT authorization. Frozen
		// classification may pass while the old active dependency gate refuses it.
		writeSnapshotSource(t, root, "engineering/old-bridge-implementation.go", []byte("new implementation\n"))
		if err := verifySameUnitBridgeDependencies(root, frozenBridge); err == nil {
			t.Fatal("stale bridge became current")
		}
		t.Run("frozen-member-with-replaced-current-id", func(t *testing.T) {
			// The whole historical bridge is verified even if one of its
			// members is outside the new reopen. Its old ID may no longer exist.
			desc := c.TranslationPackages[0]
			desc.AuthoritySHA256 = frozenBridge.SameUnitBridge.PackageIdentity
			desc.Units = append([]AdaptedTranslationUnit(nil), desc.Units...)
			desc.Units[0].Unit.ID += "-replacement"
			current := &Catalog{}
			if err := current.RegisterTranslationPackage(desc); err != nil {
				t.Fatal(err)
			}
			if err := current.UseTranslationPackage(desc.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := current.Unit(ids[0]); err == nil {
				t.Fatal("fixture retained the old Unit ID")
			}
			qc, err := readOriginalQualityCheckResults(root, o.Locale, oldSnapshot)
			if err != nil {
				t.Fatal(err)
			}
			if err := verifyFrozenQCBridgeExport(root, current, manifest, oldSnapshot, qc, bridgeRef); err != nil {
				t.Fatal("obsolete bridge was checked against the current representation", err)
			}
			source := oldSnapshot.Units[0].SourcePath
			writeSnapshotSource(t, root, source, []byte("tampered historical source\n"))
			defer writeSnapshotSource(t, root, source, desc.Units[0].Unit.Source)
			if err := verifyFrozenQCBridgeExport(root, current, manifest, oldSnapshot, qc, bridgeRef); err == nil || !strings.Contains(err.Error(), "frozen bridge dependency drift") {
				t.Fatal("tampered historical source did not fail closed", err)
			}
		})
	}
	reject(t) // The alternative A by itself leaves the unused branch active.
	if _, _, err := TerminateRetranslationBranch(root, c, o.Locale, revision.BatchID, current, false); err == nil {
		t.Fatal("termination accepted a selected branch")
	}
	var abandonedBundle []byte
	if !bridge {
		var abandonedManifest GenerationBundleManifest
		abandonedBundle, abandonedManifest, err = ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: o.Locale, BatchID: branch.BatchID})
		if err != nil {
			t.Fatal(err)
		}
		_, inputs, err := readGenerationBundle(abandonedBundle)
		if err != nil {
			t.Fatal(err)
		}
		raw := inputs["formal/protected-candidates/"+filepath.Base(abandonedManifest.ExpectedOutputs[0].BundlePath)]
		futureImport(t, root, c, abandonedBundle, map[string][]byte{ids[0]: raw})
		result, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: o.Locale, BatchID: branch.BatchID})
		if err != nil || result.ValidationPassed != 1 {
			t.Fatal("process abandoned branch", result, err)
		}
		if latest, err := selectLatestRetranslationUnits(root, c, o.Locale); err != nil || latest.selectedByID[ids[0]].batchID != branch.BatchID {
			t.Fatal("active branch must still be selected by normal precedence", err)
		}
	}
	if _, recorded, err := TerminateRetranslationBranch(root, c, o.Locale, branch.BatchID, current, false); err != nil || recorded {
		t.Fatal("expected a readonly termination result", recorded, err)
	}
	if record, err := readRetranslationTermination(root, o.Locale, branch.BatchID); err != nil || record != nil {
		t.Fatal("readonly inspection published a record", record, err)
	}
	if _, recorded, err := TerminateRetranslationBranch(root, c, o.Locale, branch.BatchID, current, true); err != nil || !recorded {
		t.Fatal("record termination", recorded, err)
	}
	if _, recorded, err := TerminateRetranslationBranch(root, c, o.Locale, branch.BatchID, current, true); err != nil || recorded {
		t.Fatal("expected exact replay", recorded, err)
	}
	replay := o
	replay.PreviousSnapshotID, replay.SurfaceReopenID, replay.UnitIDs = old, "", ids[:1]
	if _, err := ExportRetranslationBatch(root, c, replay); err == nil || !strings.Contains(err.Error(), "already consumed predecessor") {
		t.Fatal("termination restored the right to re-export from the old QC event", err)
	}
	if _, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: o.Locale, BatchID: branch.BatchID}); err == nil || !strings.Contains(err.Error(), "is terminated") {
		t.Fatal("terminated branch was not rejected by Process", err)
	}
	if _, _, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: o.Locale, BatchID: branch.BatchID}); err == nil || !strings.Contains(err.Error(), "is terminated") {
		t.Fatal("terminated branch was not rejected by Generation export", err)
	}
	if !bridge {
		if latest, err := selectLatestRetranslationUnits(root, c, o.Locale); err != nil || latest.selectedByID[ids[0]].batchID != second.BatchID {
			t.Fatal("terminated branch entered candidate selection", err)
		}
		if _, err := ImportGenerationOutputDirectory(root, c, abandonedBundle, "chatgpt", FormalChatGPTGenerationModel, t.TempDir()); err == nil || !strings.Contains(err.Error(), "is terminated") {
			t.Fatal("terminated branch was not rejected by Import", err)
		}
		if _, err := ProcessRetranslationRetry(root, c, RetranslationRetryOptions{Locale: o.Locale, BatchID: branch.BatchID, UnitID: ids[0]}); err == nil || !strings.Contains(err.Error(), "is terminated") {
			t.Fatal("terminated branch was not rejected by Retry", err)
		}
	}
	writeSnapshotSource(t, root, inputPath, append(bytes.Clone(input), 'x'))
	reject(t)
	writeSnapshotSource(t, root, inputPath, input)
	result, err := ExportRetranslationBatch(root, c, o)
	if err != nil || result.UnitCount != len(ids) {
		t.Fatal("unconsumed ancestor branch blocked the new Surface finding", result, err)
	}
	newManifest, err := readRetranslationProcessManifest(filepath.Join(root, result.BatchPath), o.Locale, result.BatchID)
	if err != nil {
		t.Fatal(err)
	}
	for _, unit := range newManifest.Units {
		if unit.PreviousSnapshotID != current || unit.RevisionAuthorizationID != reopen.ReopenID || unit.RevisionFeedbackSource != "surface_review" || unit.PreviousRating != "A" || unit.PreviousFinding == manifest.Units[0].PreviousFinding {
			t.Fatal("old QC branch replaced the new Surface authority", unit)
		}
	}
	if data, err := readCompatibilityFile(root, manifestPath); err != nil || !bytes.Equal(data, manifestBytes) {
		t.Fatal("export changed the abandoned branch", err)
	}
	// A current reopen is consumed even before its Generation/import/process.
	o.BatchID = "chatgpt-zh-CN-902"
	reject(t)
}
