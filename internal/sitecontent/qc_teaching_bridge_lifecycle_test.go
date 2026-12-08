package sitecontent

import (
	"bytes"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

const qcTeachingLifecycleCode = "\n```go\npackage p\nfunc reply() int {\n packet := 1\n // Create a packet using a random format.\n // Return the variable packet.\n return packet\n}\n```\n"

func qcTeachingTranslatedRaw(raw string) []byte {
	return bridgeEOF([]byte(strings.NewReplacer("Create a ", "创建 ", " using a random format.", "，格式随机。", "Return the variable ", "返回变量 ").Replace(raw)))
}

func qcTeachingSelectedRegions(t *testing.T, a PageAdapter, dec i18n.TranslationUnitAdapter, raw []byte) []string {
	t.Helper()
	d, _, err := a.surfaceTransportProjectionWithQC(dec, raw, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	var regions []string
	for _, v := range d.Available {
		if v.Kind == "qc-teaching-body" {
			if v.Preview != "Create a packet using a random format." {
				t.Fatal("wrong source body", v.Preview)
			}
			regions = append(regions, v.ID)
		} else if v.Kind == "qc-teaching-noun" {
			if v.Preview != "packet" {
				t.Fatal("wrong atom", v.Preview)
			}
			regions = append(regions, v.ID)
		}
	}
	if len(regions) != 2 {
		t.Fatal("missing exact teaching regions", regions)
	}
	return regions
}

func qcTeachingProcess(t *testing.T, root string, c *i18n.Catalog, batch string, bundle, raw, want []byte, id string) {
	t.Helper()
	surfaceImport(t, root, c, bundle, map[string][]byte{id: raw})
	p, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: batch})
	if err != nil || p.ValidationPassed != 1 {
		t.Fatal("process", p, err)
	}
	if got := mustReadFixture(t, root, "data/retranslation-runs/zh-CN/"+batch+"/"+p.Units[0].CandidatePath); !bytes.Equal(got, want) {
		t.Fatalf("unexpected candidate\n got %s\nwant %s", got, want)
	}
}

func TestQCTeachingBridgeSurfaceLifecycle(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	done := contentidentity.BeginMemoization()
	defer done()
	source := []byte("# Sample\n\nRead the [`sql.OpenDB function`](https://pkg.go.dev/database/sql#OpenDB) now.\n\nUnrelated prose remains unchanged.\n" + qcTeachingLifecycleCode)
	root, _, c, _ := replacementPageFixtureSize(t, 1, 1, func(int, []byte) []byte { return source })
	unit := c.Adapted[0]
	a := unit.Adapter.(PageAdapter)
	writeFixture(t, root, "engineering/surface-bridge-package.json", mustEncodeFixture(t, c.TranslationPackages[0]))
	unit.Adapter = surfaceBridgeContextPage{a}
	c.Adapted[0], c.TranslationPackages[0].Units[0] = unit, unit
	id := unit.Unit.ID
	opts := i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}, UnitKind: i18n.UnitKindPage}
	e, err := i18n.ExportRetranslationBatch(root, c, opts)
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	initial, _, err := a.ProtectedInput(nil)
	if err != nil {
		t.Fatal(err)
	}
	raw := qcTeachingTranslatedRaw(initial)
	target, err := a.Restore(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	target = bridgeEOF(target)
	qcTeachingProcess(t, root, c, e.BatchID, b, raw, target, id)
	f := surfaceFinalize(t, root, c, "surface-initial", "", []string{id})
	build := surfaceBuilder(t, root, c, &f)
	attachIntegratedSurfaceAuthority(c, build)
	closure := surfaceDescriptorClosure(t, root, c, f.SnapshotID)
	s := f.Units[0].Snapshot
	finding := "Correct the inline API descriptor."
	r, _ := surfaceReceipt(t, root, c, build, []Reference{closure}, "surface-teaching-failed", "failed", []SurfaceFinding{{ID: s.SourcePath, Finding: finding, Class: i18n.SurfaceTranslationUnitLanguage, Artifacts: []i18n.SurfaceCandidateArtifact{{SnapshotID: f.SnapshotID, Unit: s}}}})
	reopen := i18n.QualityCheckSurfaceReopenOptions{Locale: "zh-CN", ReopenID: "surface-teaching-reopen", PreviousSnapshotID: f.SnapshotID, SurfaceReviewID: r.ReviewID, Finding: finding, UnitIDs: []string{id}, IntegratedSurface: true}
	if _, _, err := i18n.RecordQualityCheckSurfaceReopen(root, c, reopen); err != nil {
		t.Fatal(err)
	}
	exp := opts
	exp.AllowReexport = true
	exp.PreviousSnapshotID = f.SnapshotID
	exp.SurfaceReopenID = reopen.ReopenID
	e, err = i18n.ExportRetranslationBatch(root, c, exp)
	if err != nil {
		t.Fatal(err)
	}
	d, err := i18n.PrepareSurfaceRevisionTransport(root, c, "zh-CN", e.BatchID, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	req := surfaceCapabilityRequest(t, d, true)
	p, err := i18n.PrepareSurfaceRevisionTransport(root, c, "zh-CN", e.BatchID, &req, true)
	if err != nil {
		t.Fatal(err)
	}
	proj := p.Authority.Bindings[0].Projection
	oldSurface, err := a.ReadSurfaceTransportProjection(proj.Codec)
	if err != nil {
		t.Fatal(err)
	}
	surfaceRaw := bridgeEOF([]byte(strings.Replace(proj.Template, "function", "函数", 1)))
	target = bytes.Replace(target, []byte("sql.OpenDB function"), []byte("sql.OpenDB 函数"), 1)
	b, _, err = i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	qcTeachingProcess(t, root, c, e.BatchID, b, surfaceRaw, target, id)
	old, ordinary, _, err := a.BridgeSurfaceRevision(oldSurface, surfaceRaw, target)
	if err != nil {
		t.Fatal(err)
	}
	regions := qcTeachingSelectedRegions(t, a, old, ordinary)
	qcTeachingBridgeLifecycle(t, root, c, a, old, ordinary, target, regions, f.SnapshotID, opts, true)
}

func qcTeachingBridgeLifecycle(t *testing.T, root string, c *i18n.Catalog, a PageAdapter, old i18n.TranslationUnitAdapter, ordinary, target []byte, regions []string, previous string, opts i18n.RetranslationExportOptions, followup bool) {
	t.Helper()
	id := opts.UnitIDs[0]
	const snapshot = "qc-teaching-reviewed"
	const finding = "Translate the ordinary packet noun in Create a packet; keep the variable packet in the other comment and executable code."
	s, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: snapshot})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: snapshot, PreviousSnapshotID: previous, UnitIDs: opts.UnitIDs, Rating: "B", Finding: finding, ReviewerSession: "independent-qc"}); err != nil {
		t.Fatal(err)
	}
	review := []byte("Independent B: " + id + "\n" + finding + "\n")
	writeFixture(t, root, "engineering/qc-teaching-review.md", review)
	o := i18n.SameUnitBridgeOptions{Locale: "zh-CN", ContentPackage: c.TranslationPackages[0].ID, BridgeID: "qc-teaching-bridge", PreviousSnapshotID: snapshot, SnapshotSHA256: digest(mustReadFixture(t, root, "data/quality-check-snapshots/zh-CN/"+snapshot+"/manifest.json")), ReviewerEvidence: i18n.GlossaryArchiveReference{Path: "engineering/qc-teaching-review.md", SHA256: digest(review)}, UnitIDs: opts.UnitIDs, TeachingRegions: map[string][]string{id: regions}}
	legacy := o
	legacy.TeachingRegions = nil
	legacy.BridgeID = "qc-teaching-old-bridge"
	legacy.Record = true
	oldPlan, err := i18n.PrepareSameUnitRepresentationBridge(root, c, legacy)
	if err != nil {
		t.Fatal("old bridge", err)
	}
	exp := opts
	exp.AllowReexport = true
	exp.PreviousSnapshotID = snapshot
	exp.RepresentationBridgeID = legacy.BridgeID
	oldBatch, err := i18n.ExportRetranslationBatch(root, c, exp)
	if err != nil {
		t.Fatal("old zero-output branch", err)
	}
	oldManifest := mustReadFixture(t, root, oldBatch.BatchPath+"/manifest.json")
	oldReceipt := mustReadFixture(t, root, oldPlan.ReceiptPath)
	expectedProjection, expectedDecoder, err := a.BridgeQCTeachingProjection(old, ordinary, target, regions)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := i18n.PrepareSameUnitRepresentationBridge(root, c, o)
	if err != nil {
		t.Fatal("new readonly plan", err)
	}
	bind := plan.Receipt.SameUnitBridge.Bindings[0]
	if plan.Recorded || plan.Mutation != "none" || bind.TeachingProjectionSHA256 != digest(expectedProjection.Codec) || bind.Template != string(bridgeEOF([]byte(expectedProjection.Template))) || plan.Receipt.Units[0].Finding != finding || plan.Receipt.Units[0].Snapshot.CandidateSHA256 != s.Units[0].CandidateSHA256 {
		t.Fatal("plan proof mismatch", plan)
	}
	if got, err := expectedDecoder.Restore(bind.Template); err != nil || !bytes.Equal(bridgeEOF(got), target) {
		t.Fatal("exact inverse", err)
	}
	for _, bad := range [][]string{regions[:1], append(append([]string{}, regions...), regions[0]), {strings.Repeat("f", 64)}} {
		test := o
		test.TeachingRegions = map[string][]string{id: bad}
		if _, err := i18n.PrepareSameUnitRepresentationBridge(root, c, test); err == nil {
			t.Fatal("bad teaching selection accepted", bad)
		}
	}
	o.Record = true
	recorded, err := i18n.PrepareSameUnitRepresentationBridge(root, c, o)
	if err != nil || !recorded.Recorded || recorded.ReceiptSHA256 != plan.ReceiptSHA256 {
		t.Fatal("write once", err)
	}
	if _, err := i18n.PrepareSameUnitRepresentationBridge(root, c, o); err == nil {
		t.Fatal("duplicate receipt")
	}
	exp.RepresentationBridgeID = o.BridgeID
	next, err := i18n.ExportRetranslationBatch(root, c, exp)
	if err != nil {
		t.Fatal("new revision", err)
	}
	// The plain Page WS1 fixture exercises the native current and historical
	// readers with the production resolver. Compare reconstruction counts
	// against the same native callback with memo reuse disabled.
	var memo *closureValidation
	baselineBuilds := 0
	if !followup {
		c.BridgeResolver = func(_ string, _ *i18n.Catalog, _ string, _ i18n.GlossaryArchiveReference, build func() (*i18n.SameUnitBridgeResolution, error)) (*i18n.SameUnitBridgeResolution, error) {
			baselineBuilds++
			return build()
		}
	}
	bundle, m, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: next.BatchID})
	if err != nil {
		t.Fatal("bounded bridge Bundle", err)
	}
	if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, bundle); err != nil {
		t.Fatal("current check", err)
	}
	if !followup {
		memo = newClosureValidation(root)
		memo.metrics = map[string]int{}
		c.BridgeResolver = memo.resolveBridgeReconstruction
		same, sm, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: next.BatchID})
		if err != nil || !bytes.Equal(same, bundle) || !reflect.DeepEqual(sm, m) {
			t.Fatal("cached export identity", err)
		}
		if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, same); err != nil {
			t.Fatal("cached CURRENT", err)
		}
		builds, hits := 0, 0
		for key, n := range memo.metrics {
			if strings.HasPrefix(key, "bridge-reconstruction-build:") {
				builds += n
			}
			if strings.HasPrefix(key, "bridge-reconstruction-reuse:") {
				hits += n
			}
		}
		t.Logf("NATIVE_RECONSTRUCTION_COUNTS baseline=%d memo_builds=%d memo_hits=%d", baselineBuilds, builds, hits)
		if hits == 0 || builds >= baselineBuilds || builds+hits != baselineBuilds {
			t.Fatal("no exact native reconstruction reduction", memo.metrics)
		}
		// The cache is warm. Actual readers must still reject every changed
		// frozen or current proof (not merely a changed in-memory key).
		paths := []string{recorded.ReceiptPath, a.Document.Path,
			recorded.Receipt.Units[0].Snapshot.CandidatePath,
			recorded.Receipt.Units[0].Snapshot.ValidationPath,
			recorded.Receipt.SameUnitBridge.Options.ReviewerEvidence.Path,
			"internal/sitecontent/qc_teaching_occurrence.go"}
		for _, path := range paths {
			before := mustReadFixture(t, root, path)
			writeFixture(t, root, path, append(bytes.Clone(before), ' '))
			_, drift := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, bundle)
			writeFixture(t, root, path, before)
			if drift == nil {
				t.Fatal("warm cache accepted changed dependency", path)
			}
			t.Log("WARM_CACHE_DRIFT_REJECTED", path)
		}
		if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, bundle); err != nil {
			t.Fatal("restored exact inputs", err)
		}
	}
	files, err := i18n.ReadTransportBundle(bundle, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	template := files["formal/protected-candidates/"+filepath.Base(m.ExpectedOutputs[0].BundlePath)]
	if !bytes.Equal(template, []byte(bind.Template)) || !bytes.Equal(files["formal/representation-bridge/"+id+".json"], mustReadFixture(t, root, recorded.ReceiptPath)) {
		t.Fatal("bundle frozen template/receipt mismatch")
	}
	// Current construction dependency is not a frozen historical dependency.
	dep := "internal/sitecontent/qc_teaching_occurrence.go"
	before := mustReadFixture(t, root, dep)
	writeFixture(t, root, dep, append(bytes.Clone(before), '\n'))
	_, drift := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, bundle)
	writeFixture(t, root, dep, before)
	if drift == nil {
		t.Fatal("proof implementation drift accepted")
	}
	edit := string(template)
	changed := 0
	for _, part := range expectedDecoder.(*surfacePageTransport).Parts {
		if part.Comment > 0 && part.End != "" && part.Value == "packet" {
			edit = strings.Replace(edit, part.Token+part.Value+part.End, part.Token+"数据包"+part.End, 1)
			changed++
		}
	}
	if changed != 1 {
		t.Fatal("missing atom")
	}
	want := bytes.Replace(target, []byte("创建 packet"), []byte("创建 数据包"), 1)
	if bytes.Equal(want, target) {
		t.Fatal("fixture missing edit")
	}
	if followup {
		t.Run("retry", func(t *testing.T) {
			rr := cloneBridgeSuccessorFixture(t, root)
			cc := *c
			AttachPageReplacementInvocation(rr, &cc)
			broken := []byte(strings.Replace(edit, expectedDecoder.(*surfacePageTransport).Parts[0].Token, "", 1))
			surfaceImport(t, rr, &cc, bundle, map[string][]byte{id: broken})
			failed, err := i18n.ProcessRetranslationBatch(rr, &cc, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: next.BatchID})
			if err != nil || failed.RestoreFailed != 1 {
				t.Fatal("retry failure fixture", failed, err)
			}
			retry, rm, err := i18n.ExportTranslationUnitGenerationBundle(rr, &cc, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: next.BatchID, UnitID: id})
			if err != nil || rm.Attempt != 2 {
				t.Fatal("bounded retry export", err)
			}
			rf, err := i18n.ReadTransportBundle(retry, 8192, 64<<20)
			if err != nil || !bytes.Equal(rf["formal/representation-bridge/"+id+".json"], files["formal/representation-bridge/"+id+".json"]) || !bytes.Equal(rf["formal/protected-candidates/"+filepath.Base(m.ExpectedOutputs[0].BundlePath)], template) {
				t.Fatal("retry grant/template drift", err)
			}
			surfaceImport(t, rr, &cc, retry, map[string][]byte{id: []byte(edit)})
			passed, err := i18n.ProcessRetranslationRetry(rr, &cc, i18n.RetranslationRetryOptions{Locale: "zh-CN", BatchID: next.BatchID, UnitID: id})
			if err != nil || passed.ValidationPassed != 1 {
				t.Fatal("bounded retry process", passed, err)
			}
			sn, _, err := i18n.CreateQualityCheckCandidateSnapshot(rr, &cc, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "bounded-retry-snapshot"})
			if err != nil || sn.Units[0].Attempt != 2 || sn.Units[0].CandidateSHA256 != digest(want) {
				t.Fatal("bounded retry Snapshot", err)
			}
		})
	}
	qcTeachingProcess(t, root, c, next.BatchID, bundle, []byte(edit), want, id)
	if !bytes.Equal(oldManifest, mustReadFixture(t, root, oldBatch.BatchPath+"/manifest.json")) || !bytes.Equal(oldReceipt, mustReadFixture(t, root, oldPlan.ReceiptPath)) {
		t.Fatal("old zero-output evidence modified")
	}
	const nextSnapshot = "qc-teaching-successor"
	sn, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: nextSnapshot})
	if err != nil || sn.Units[0].SelectedBatchID != next.BatchID {
		t.Fatal("historical Snapshot", err)
	}
	if _, _, err := i18n.FinalizeQualityCheck(root, c, i18n.QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: nextSnapshot, PreviousSnapshotID: snapshot}); err == nil {
		t.Fatal("A-only gate bypassed")
	}
	if !followup {
		if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: nextSnapshot, PreviousSnapshotID: snapshot, UnitIDs: opts.UnitIDs, Rating: "A", ReviewerSession: "independent-second"}); err != nil {
			t.Fatal(err)
		}
		if _, _, err := i18n.FinalizeQualityCheck(root, c, i18n.QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: nextSnapshot, PreviousSnapshotID: snapshot}); err != nil {
			t.Fatal("A finalization", err)
		}
		historical := 0
		for key, entries := range memo.bridgeReconstructions {
			if strings.HasPrefix(key.mode, "historical:") {
				historical += len(entries)
			}
		}
		if historical == 0 {
			t.Fatal("historical private decoder not admitted")
		}
		t.Logf("NATIVE_HISTORICAL_MEMO_ENTRIES=%d", historical)
		return
	}
	// A new B finding may never silently inherit the old bounded grant.
	const laterFinding = "Revise the unrelated ordinary prose paragraph."
	if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: nextSnapshot, PreviousSnapshotID: snapshot, UnitIDs: opts.UnitIDs, Rating: "B", Finding: laterFinding, ReviewerSession: "independent-second"}); err != nil {
		t.Fatal(err)
	}
	exp.PreviousSnapshotID = nextSnapshot
	exp.RepresentationBridgeID = ""
	denied, err := i18n.ExportRetranslationBatch(root, c, exp)
	if err != nil {
		t.Fatal(err)
	}
	if b, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: denied.BatchID}); !errors.Is(err, i18n.ErrRevisionTemplateIncapable) || len(b) != 0 {
		t.Fatal("bounded grant inherited", err)
	}
	review = []byte("Independent B: " + id + "\n" + laterFinding + "\n")
	writeFixture(t, root, "engineering/qc-teaching-followup.md", review)
	o = i18n.SameUnitBridgeOptions{Locale: "zh-CN", ContentPackage: c.TranslationPackages[0].ID, BridgeID: "qc-teaching-followup", PreviousSnapshotID: nextSnapshot, SnapshotSHA256: digest(mustReadFixture(t, root, "data/quality-check-snapshots/zh-CN/"+nextSnapshot+"/manifest.json")), ReviewerEvidence: i18n.GlossaryArchiveReference{Path: "engineering/qc-teaching-followup.md", SHA256: digest(review)}, UnitIDs: opts.UnitIDs, Record: true}
	later, err := i18n.PrepareSameUnitRepresentationBridge(root, c, o)
	if err != nil {
		t.Fatal("explicit subsequent QC bridge", err)
	}
	if b := later.Receipt.SameUnitBridge.Bindings[0]; b.TransportMember != "formal/representation-bridge/"+id+".json" || len(b.TeachingRegions) != 0 || strings.Contains(b.Template, "数据包") || !strings.Contains(b.Template, "Unrelated prose remains unchanged.") {
		t.Fatal("later ordinary bridge representation")
	}
	exp.RepresentationBridgeID = o.BridgeID
	successor, err := i18n.ExportRetranslationBatch(root, c, exp)
	if err != nil {
		t.Fatal(err)
	}
	bundle, m, err = i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: successor.BatchID})
	if err != nil {
		t.Fatal("followup Bundle", err)
	}
	files, err = i18n.ReadTransportBundle(bundle, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	template = files["formal/protected-candidates/"+filepath.Base(m.ExpectedOutputs[0].BundlePath)]
	revised := bytes.Replace(template, []byte("Unrelated prose remains unchanged."), []byte("另一段独立修订。"), 1)
	want = bytes.Replace(want, []byte("Unrelated prose remains unchanged."), []byte("另一段独立修订。"), 1)
	qcTeachingProcess(t, root, c, successor.BatchID, bundle, revised, want, id)
	surfaceFinalize(t, root, c, "qc-teaching-final-a", nextSnapshot, opts.UnitIDs)
	if !reflect.DeepEqual(later.Receipt.Units[0].Finding, laterFinding) {
		t.Fatal("later finding drift")
	}
	t.Log("BOUNDED_QC_CURRENT_FROZEN_PROCESS_SNAPSHOT_FOLLOWUP_A_ONLY=PASS")
}

func TestQCTeachingBridgeWS1Lifecycle(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	done := contentidentity.BeginMemoization()
	defer done()
	root := siteFixture(t, "docs/RETRANSLATION_RUNBOOK.md", "docs/TRANSLATION_QUALITY_REVIEW.md", "docs/TRANSLATION_UNIT_REPLACEMENT.md", "docs/LANGUAGE_DEFECT_EXHAUSTION.md", "current-authorization-fresh-fixture")
	a, failed := whitespacePageFixture(t, wsBridgeSource+qcTeachingLifecycleCode, "_content/doc/qc-teaching-whitespace.md")
	writeFixture(t, root, a.Document.Path, a.Source)
	id := a.Document.Units[0].ID
	c := &i18n.Catalog{}
	desc := i18n.TranslationPackageDescriptor{ID: "synthetic-teaching-whitespace", AuthoritySHA256: digest([]byte("teaching-whitespace")), Units: []i18n.AdaptedTranslationUnit{{Unit: i18n.TranslationUnit{ID: id, Kind: i18n.UnitKindPage, SourcePath: a.Document.Path, Source: a.Source, SourceSHA256: digest(a.Source)}, Adapter: a, StableIndex: 1, Route: a.Document.Route, WorkingSet: "one", WorkingSetLimit: 30}}}
	if err := c.RegisterTranslationPackage(desc); err != nil {
		t.Fatal(err)
	}
	if err := c.UseTranslationPackage(desc.ID); err != nil {
		t.Fatal(err)
	}
	cvpredBridgeFixtureContext(t, root, c)
	opts := i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}, UnitKind: i18n.UnitKindPage}
	e, err := i18n.ExportRetranslationBatch(root, c, opts)
	if err != nil {
		t.Fatal(err)
	}
	bundle, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	failed = qcTeachingTranslatedRaw(string(failed))
	original, err := a.Restore(string(failed))
	if err != nil {
		t.Fatal(err)
	}
	repairs, _, err := a.InspectStructuralWhitespace(failed)
	if err != nil || len(repairs) == 0 {
		t.Fatal("fixture WS1 proof", err)
	}
	surfaceImport(t, root, c, bundle, map[string][]byte{id: failed})
	if p, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: e.BatchID}); err != nil || p.ValidationFailed != 1 {
		t.Fatal("WS1 origin failure", p, err)
	}
	retry, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID, UnitID: id, ProtectedWhitespaceRepair: true})
	if err != nil {
		t.Fatal(err)
	}
	files, err := i18n.ReadTransportBundle(retry, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	fixed := bytes.ReplaceAll(files["formal/whitespace-attempt/response.article"], []byte(" "), nil)
	surfaceImport(t, root, c, retry, map[string][]byte{id: fixed})
	if p, err := i18n.ProcessRetranslationRetry(root, c, i18n.RetranslationRetryOptions{Locale: "zh-CN", BatchID: e.BatchID, UnitID: id}); err != nil || p.ValidationPassed != 1 {
		t.Fatal("WS1 repair", p, err)
	}
	var reviewed bytes.Buffer
	pos := 0
	for _, r := range repairs {
		reviewed.Write(original[pos:r.Start])
		pos = r.End
	}
	reviewed.Write(original[pos:])
	target := bridgeEOF(reviewed.Bytes())
	old, ordinary, err := a.BridgeWhitespaceRevision(failed, target, repairs)
	if err != nil {
		t.Fatal(err)
	}
	regions := qcTeachingSelectedRegions(t, a, old, ordinary)
	qcTeachingBridgeLifecycle(t, root, c, a, old, ordinary, target, regions, "", opts, false)
	t.Log("WS1_QC_CURRENT_FROZEN_PROCESS_SNAPSHOT_A_ONLY=PASS")
}
