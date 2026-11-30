package sitecontent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func unboundPageFixture(t *testing.T, line, target string) (PageAdapter, PageAdapter, []byte) {
	t.Helper()
	source := []byte("# Example\n\n" + line + "\n")
	d, err := ParseWorkflowDocument(Source{Path: "_content/doc/unbound.md", Kind: "page", Route: "/doc/unbound", SHA256: digest(source)}, source, 1)
	if err != nil {
		t.Fatal(err)
	}
	old := *d
	old.Slots = append([]Unit(nil), d.Slots...)
	for i, s := range old.Slots {
		if string(source[s.Start:s.End]) == line {
			s.Source = line
			s.Protected = nil
			s.SourceSHA = unitSourceIdentity(line, nil)
			old.Slots[i] = s
		}
	}
	old.Units = old.Slots
	old, err = FormalPage(old, source, 1)
	if err != nil {
		t.Fatal(err)
	}
	return PageAdapter{old, source}, PageAdapter{*d, source}, []byte(strings.Replace(old.Units[0].Source, line, target, 1))
}

func TestDuplicateBindingsRestoreEqualityIsNotRevisionEquivalence(t *testing.T) {
	const line = "Package A depends on package B."
	const target = "包 A 依赖包 B；A 与 B 有不同记录。"
	old, current, raw := unboundPageFixture(t, line, target)
	if _, err := current.ReconcileRepresentation(old, raw); err == nil {
		t.Fatal("ambiguous binding accepted")
	}
	if _, err := current.ReconciliationQuestion(old, raw); err == nil {
		t.Fatal("semantic authority could select repeated occurrences")
	}
	before, err := old.Restore(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	tokens := map[string]string{}
	for _, p := range current.Document.Units[0].Protected {
		if p.Raw == "A" || p.Raw == "B" {
			tokens[p.Raw] = p.Token
		}
	}
	if len(tokens) != 2 {
		t.Fatal(tokens)
	}
	sourcePart := strings.NewReplacer("A", tokens["A"], "B", tokens["B"]).Replace(line)
	allowFirstAEdit := map[int]bool{}
	variants := 0
	for ai, ap := range exactLiteralSites([]byte(target), 0, len(target), "A") {
		for _, bp := range exactLiteralSites([]byte(target), 0, len(target), "B") {
			type substitution struct {
				at   int
				text string
			}
			patches := []substitution{{ap, tokens["A"]}, {bp, tokens["B"]}}
			sort.Slice(patches, func(i, j int) bool { return patches[i].at > patches[j].at })
			part := target
			for _, p := range patches {
				part = part[:p.at] + p.text + part[p.at+1:]
			}
			variant := strings.Replace(current.Document.Units[0].Source, sourcePart, part, 1)
			after, err := current.Restore(variant)
			if err != nil || !bytes.Equal(before, after) {
				t.Fatal("fixture must restore identical bytes", err)
			}
			if err = current.Validate(after, &i18n.Glossary{}); err != nil {
				t.Fatal(err)
			}
			// The SAME rendered first-A edit is legal only when the first A is
			// unprotected. Therefore equal restore/validator results do not define
			// an equivalence relation on future exact revision permissions.
			var edited string
			if ai == 0 {
				edited = strings.Replace(variant, tokens["A"], "C", 1)
			} else {
				edited = strings.Replace(variant, "A", "C", 1)
			}
			changed, err := current.Restore(edited)
			allowed := err == nil
			if allowed {
				if err = current.Validate(changed, &i18n.Glossary{}); err != nil {
					t.Fatal(err)
				}
			}
			allowFirstAEdit[ai] = allowed
			variants++
		}
	}
	if variants != 4 || allowFirstAEdit[0] || !allowFirstAEdit[1] {
		t.Fatal("revision permission counterexample missing", variants, allowFirstAEdit)
	}
	proof, scaffold, err := current.UnbindableRevision(old, raw)
	if err != nil || len(proof.Intervals) != 1 {
		t.Fatal(proof, err)
	}
	restored, err := current.Restore(string(scaffold))
	if err != nil || bytes.Equal(before, restored) || !bytes.Contains(restored, []byte(line)) {
		t.Fatal("scaffold mislabeled accepted candidate", err)
	}
	if !bytes.Equal(before, bytes.Replace(restored, []byte(line), []byte(target), 1)) {
		t.Fatal("outside-scope translation changed")
	}
	for _, tc := range []struct{ line, target string }{{"Custom Marshal and Unmarshal", "自定义编组与解组"}, {"Return 404 or 410.", "返回 404 或 410。"}, {"Package A depends on package A.", "A、A、A"}} {
		old, cur, raw := unboundPageFixture(t, tc.line, tc.target)
		if _, _, err := cur.UnbindableRevision(old, raw); err == nil {
			t.Fatal("non-applicable/semantically distinct machine authority accepted", tc.line)
		}
	}
}

func machineRevisionFixture(t *testing.T, unchanged ...int) (string, *i18n.Catalog, i18n.RepresentationRevisionOptions) {
	t.Helper()
	const line = "Package A depends on package B."
	const target = "包 A 依赖包 B；A 与 B 有不同记录。"
	carry := 2
	if len(unchanged) != 0 {
		carry = unchanged[0]
	}
	root, _, current, frozen := replacementPageFixtureSize(t, 3, carry, func(i int, b []byte) []byte {
		if len(unchanged) != 0 && i == 1 {
			return []byte(wsBridgeSource)
		}
		if i == 3 {
			return []byte("# Example\n\n" + line + "\n")
		}
		return b
	})
	oldDoc := frozen.Documents[2]
	oldDoc.Slots = append([]Unit(nil), oldDoc.Slots...)
	unit, _ := current.Unit(current.TranslationScope[2])
	a := unit.Adapter.(PageAdapter)
	for i, s := range oldDoc.Slots {
		if string(a.Source[s.Start:s.End]) == line {
			s.Source = line
			s.Protected = nil
			s.SourceSHA = unitSourceIdentity(line, nil)
			oldDoc.Slots[i] = s
		}
	}
	oldDoc.Units = oldDoc.Slots
	var err error
	oldDoc, err = FormalPage(oldDoc, a.Source, 3)
	if err != nil {
		t.Fatal(err)
	}
	frozen.Documents[2] = oldDoc
	old := &i18n.Catalog{}
	pkg := i18n.TranslationPackageDescriptor{ID: frozen.Package, AuthoritySHA256: frozen.PackageSHA256}
	for i, b := range current.TranslationPackages[0].Units {
		b.Unit.ID = frozen.Documents[i].Units[0].ID
		b.Adapter = PageAdapter{frozen.Documents[i], b.Unit.Source}
		pkg.Units = append(pkg.Units, b)
	}
	if err = old.RegisterTranslationPackage(pkg); err != nil {
		t.Fatal(err)
	}
	if err = old.UseTranslationPackage(pkg.ID); err != nil {
		t.Fatal(err)
	}
	AttachPageReplacementResolver(old)
	e, err := i18n.ExportRetranslationBatch(root, old, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: old.TranslationScope})
	if err != nil {
		t.Fatal(err)
	}
	b, m, err := i18n.ExportTranslationUnitGenerationBundle(root, old, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	files, err := i18n.ReadTransportBundle(b, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	outputs := map[string][]byte{}
	for _, out := range m.ExpectedOutputs {
		outputs[out.UnitID] = bytes.Replace(files["formal/inputs/"+filepath.Base(out.BundlePath)], []byte(line), []byte(target), 1)
	}
	if len(unchanged) != 0 {
		_, raw := whitespacePageFixture(t, wsBridgeSource, pkg.Units[0].Unit.SourcePath)
		u, _ := old.Unit(old.TranslationScope[0])
		r, _, err := u.Adapter.(PageAdapter).InspectStructuralWhitespace(raw)
		if err != nil || len(r) == 0 {
			t.Fatal("WS1 fixture must have repairs", r, err)
		}
		outputs[old.TranslationScope[0]] = raw
	}
	surfaceImport(t, root, old, b, outputs)
	passed := 3
	if len(unchanged) != 0 {
		passed = 2
	}
	if p, err := i18n.ProcessRetranslationBatch(root, old, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: e.BatchID}); err != nil || p.ValidationPassed != passed {
		t.Fatal(p, err)
	}
	if len(unchanged) != 0 {
		id := old.TranslationScope[0]
		retry, _, err := i18n.ExportTranslationUnitGenerationBundle(root, old, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID, UnitID: id, ProtectedWhitespaceRepair: true})
		if err != nil {
			t.Fatal(err)
		}
		files, err := i18n.ReadTransportBundle(retry, 8192, 64<<20)
		if err != nil {
			t.Fatal(err)
		}
		surfaceImport(t, root, old, retry, map[string][]byte{id: bytes.ReplaceAll(files["formal/whitespace-attempt/response.article"], []byte(" "), nil)})
		if p, err := i18n.ProcessRetranslationRetry(root, old, i18n.RetranslationRetryOptions{Locale: "zh-CN", BatchID: e.BatchID, UnitID: id}); err != nil || p.ValidationPassed != 3 {
			t.Fatal(p, err)
		}
		// Reuse the existing WS1 -> ordinary bridge contract, then an ordinary
		// QC successor inheriting its frozen response. This is the unchanged
		// accepted Unit whose editor must never run during mixed projection.
		cvpredBridgeFixtureContext(t, root, old)
		previous := "mixed-ws1"
		if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, old, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: previous}); err != nil {
			t.Fatal(err)
		}
		finding := "Improve the ordinary prose."
		if _, err := i18n.RecordQualityCheckResults(root, old, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: previous, ReviewerSession: "synthetic-ws1-reviewer", UnitIDs: []string{id}, Rating: "B", Finding: finding}); err != nil {
			t.Fatal(err)
		}
		if _, err := i18n.RecordQualityCheckResults(root, old, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: previous, ReviewerSession: "synthetic-ws1-reviewer", UnitIDs: old.TranslationScope[1:], Rating: "A"}); err != nil {
			t.Fatal(err)
		}
		review := []byte("Independent B: " + finding)
		writeFixture(t, root, "engineering/mixed-ws1-review.md", review)
		bridge, err := i18n.PrepareSameUnitRepresentationBridge(root, old, i18n.SameUnitBridgeOptions{Locale: "zh-CN", ContentPackage: pkg.ID, BridgeID: "mixed-ws1-bridge", PreviousSnapshotID: previous, SnapshotSHA256: digest(mustReadFixture(t, root, "data/quality-check-snapshots/zh-CN/"+previous+"/manifest.json")), ReviewerEvidence: i18n.GlossaryArchiveReference{Path: "engineering/mixed-ws1-review.md", SHA256: digest(review)}, UnitIDs: []string{id}, Record: true})
		if err != nil {
			t.Fatal(err)
		}
		for _, bridgeID := range []string{bridge.Receipt.ReopenID, ""} {
			e, err := i18n.ExportRetranslationBatch(root, old, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}, AllowReexport: true, PreviousSnapshotID: previous, RepresentationBridgeID: bridgeID})
			if err != nil {
				t.Fatal(err)
			}
			b, m, err := i18n.ExportTranslationUnitGenerationBundle(root, old, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID})
			if err != nil {
				t.Fatal(err)
			}
			files, err := i18n.ReadTransportBundle(b, 8192, 64<<20)
			if err != nil {
				t.Fatal(err)
			}
			surfaceImport(t, root, old, b, map[string][]byte{id: files["formal/protected-candidates/"+filepath.Base(m.ExpectedOutputs[0].BundlePath)]})
			if p, err := i18n.ProcessRetranslationBatch(root, old, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: e.BatchID}); err != nil || p.ValidationPassed != 1 {
				t.Fatal(p, err)
			}
			if bridgeID != "" {
				prior := previous
				previous = "mixed-ordinary-bridge"
				if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, old, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: previous}); err != nil {
					t.Fatal(err)
				}
				if _, err := i18n.RecordQualityCheckResults(root, old, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: previous, PreviousSnapshotID: prior, ReviewerSession: "synthetic-ws1-reviewer", UnitIDs: []string{id}, Rating: "B", Finding: finding}); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	const snapshot = "machine-revision-old"
	snapshotOptions := i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: snapshot}
	if len(unchanged) != 0 {
		snapshotOptions.ContentPackage = pkg.ID
	}
	if _, _, err = i18n.CreateQualityCheckCandidateSnapshot(root, old, snapshotOptions); err != nil {
		t.Fatal(err)
	}
	if _, err = i18n.RecordQualityCheckResults(root, old, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: snapshot, ReviewerSession: "synthetic-independent-reviewer", UnitIDs: old.TranslationScope, Rating: "A"}); err != nil {
		t.Fatal(err)
	}
	if len(unchanged) != 0 {
		if _, _, err = i18n.FinalizeQualityCheck(root, old, i18n.QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: snapshot}); err != nil {
			t.Fatal(err)
		}
	}
	historical := freezeReplacementFixture(t, root, frozen)
	mapping, err := resolvePageReplacements(root, current, historical)
	if err != nil {
		t.Fatal(err)
	}
	rows := []map[string]any{}
	for _, id := range old.TranslationScope[carry:] {
		p := mapping.Units[id]
		rows = append(rows, map[string]any{"current_unit_id": p.CurrentUnitID, "snapshot_representation_unit_id": p.OldUnitID, "source_path": p.SourcePath, "source_sha256": p.SourceSHA256, "labels": map[string]bool{"representation_reconciliation_required": true, "true_language_defect": false, "unknown": id == old.TranslationScope[2]}})
	}
	impact, _ := json.Marshal(map[string]any{"units": rows})
	writeFixture(t, root, "impact.json", impact)
	snapshotBytes, _ := readRegular(root, "data/quality-check-snapshots/zh-CN/"+snapshot+"/manifest.json")
	return root, current, i18n.RepresentationRevisionOptions{UnitID: current.TranslationScope[2], ReopenID: "machine-unbindable-revision", Reconciliation: i18n.RepresentationReconciliationOptions{Locale: "zh-CN", Package: pkg.ID, ReconciliationID: "machine-successors", PreviousSnapshotID: snapshot, SnapshotSHA256: digest(snapshotBytes), Impact: i18n.GlossaryArchiveReference{Path: "impact.json", SHA256: digest(impact)}, HistoricalDocuments: historical}}
}

type mixedBaselineHistoricalEditor struct {
	PageAdapter
	calls *int
}

func (a mixedBaselineHistoricalEditor) BridgeWhitespaceRevision([]byte, []byte, []i18n.StructuralWhitespaceRepair) (i18n.TranslationUnitAdapter, []byte, error) {
	*a.calls++
	return nil, nil, fmt.Errorf("unchanged historical editing transport must stay cold")
}

func TestRepresentationSuccessorMixedBaseline(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, c, o := machineRevisionFixture(t, 1)
	baselinePath := "data/quality-check-snapshots/zh-CN/" + o.Reconciliation.PreviousSnapshotID + "/manifest.json"
	baseline := mustReadFixture(t, root, baselinePath)
	o.Record = true
	if _, _, err := i18n.PrepareRepresentationRevision(root, c, o); err != nil {
		t.Fatal(err)
	}
	e, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{o.UnitID}, AllowReexport: true, PreviousSnapshotID: o.Reconciliation.PreviousSnapshotID, SurfaceReopenID: o.ReopenID})
	if err != nil {
		t.Fatal(err)
	}
	b, m, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	files, err := i18n.ReadTransportBundle(b, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	surfaceImport(t, root, c, b, map[string][]byte{o.UnitID: files["formal/inputs/"+filepath.Base(m.ExpectedOutputs[0].BundlePath)]})
	if p, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: e.BatchID}); err != nil || p.ValidationPassed != 1 {
		t.Fatal(p, err)
	}
	apply := o.Reconciliation
	apply.Apply = true
	plan, err := i18n.ReconcileTranslationUnitRepresentations(root, c, apply)
	if err != nil || plan.Ready != 1 || plan.Excluded != 1 || !plan.Applied {
		t.Fatal("mixed machine proof", plan, err)
	}
	// The real complete package retains its source-membership declaration after
	// adoption. Its children expose current representation IDs; they cannot
	// reinterpret the finalized full baseline's old IDs as a membership change.
	descriptor := c.TranslationPackages[0]
	prefix, suffix := descriptor, descriptor
	prefix.ID, prefix.AuthoritySHA256, prefix.Units = descriptor.ID+"-prefix", digest([]byte("prefix authority")), descriptor.Units[:2]
	suffix.ID, suffix.AuthoritySHA256, suffix.Units = descriptor.ID+"-suffix", digest([]byte("suffix authority")), descriptor.Units[2:]
	c.HistoricalTranslationPackages = append(c.HistoricalTranslationPackages, prefix, suffix)
	c.TranslationPackages[0].Membership = &i18n.TranslationPackageMembership{
		Predecessors: []i18n.TranslationPackagePredecessor{{ID: prefix.ID, AuthoritySHA256: prefix.AuthoritySHA256}, {ID: suffix.ID, AuthoritySHA256: suffix.AuthoritySHA256}},
		References:   []i18n.GlossaryArchiveReference{{Path: descriptor.Units[0].Unit.SourcePath, SHA256: descriptor.Units[0].Unit.SourceSHA256}},
	}
	var old i18n.QualityCheckSnapshotManifest
	if err := json.Unmarshal(baseline, &old); err != nil {
		t.Fatal(err)
	}
	var selected i18n.RetranslationBatchManifest
	if err := json.Unmarshal(mustReadFixture(t, root, "data/retranslation-runs/zh-CN/"+old.Units[0].SelectedBatchID+"/manifest.json"), &selected); err != nil {
		t.Fatal(err)
	}
	if selected.Units[0].RepresentationBridge != nil || selected.Units[0].PreviousSnapshotID != "mixed-ordinary-bridge" {
		t.Fatal("unchanged fixture is not an ordinary successor of the frozen WS1 bridge")
	}
	reconstructionCalls := 0
	c.Adapted[0].Adapter = mixedBaselineHistoricalEditor{c.Adapted[0].Adapter.(PageAdapter), &reconstructionCalls}
	options := i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "representation-mixed", ContentPackage: o.Reconciliation.Package}
	s, err := i18n.PrepareQualityCheckCandidateSnapshot(root, c, options)
	if err != nil {
		t.Fatal("mixed readonly preparation", err)
	}
	if s.CurrentReattestation != nil || s.CurrentRevision == nil || len(s.CurrentRevision.Delta) != 1 || s.CurrentRevision.Delta[0].UnitID != o.UnitID || s.UnitCount != 3 || s.Units[1].RepresentationReconciliation == nil || s.Units[2].SelectedBatchID != e.BatchID {
		t.Fatal("lost typed machine carry / exact fresh delta", s)
	}
	if old.ContentPackage == nil || old.ContentPackage.ID != s.ContentPackage.ID || old.ContentPackage.AuthoritySHA256 != s.ContentPackage.AuthoritySHA256 || old.ContentPackage.ScopeIdentitySHA256 != s.ContentPackage.ScopeIdentitySHA256 || !reflect.DeepEqual(old.ContentPackage.AuthorityReferences, s.ContentPackage.AuthorityReferences) {
		t.Fatal("representation projection changed the frozen package source binding")
	}
	changedIDs := 0
	for i, id := range c.TranslationScope {
		if s.Units[i].UnitID != id {
			t.Fatal("membership is not the current ordered exact set")
		}
		if old.Units[i].SourcePath != s.Units[i].SourcePath || old.Units[i].SourceSHA256 != s.Units[i].SourceSHA256 || digest(mustReadFixture(t, root, s.Units[i].SourcePath)) != s.Units[i].SourceSHA256 {
			t.Fatal("physical source membership changed")
		}
		if old.Units[i].UnitID != id {
			changedIDs++
		}
	}
	if changedIDs != 2 {
		t.Fatal("expected exactly the fresh and machine representation successors")
	}
	if _, err := os.Stat(filepath.Join(root, "data/quality-check-snapshots/zh-CN/representation-mixed")); !os.IsNotExist(err) || !bytes.Equal(baseline, mustReadFixture(t, root, baselinePath)) {
		t.Fatal("readonly preflight or baseline mutated")
	}
	if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, options); err != nil {
		t.Fatal("mixed fixture publication", err)
	}
	p, err := i18n.BuildQualityCheckPreflight(root, c, i18n.QualityCheckPreflightOptions{Locale: "zh-CN", SnapshotID: options.SnapshotID, PreviousSnapshotID: o.Reconciliation.PreviousSnapshotID})
	if err != nil || p.CarryForwardCount != 2 || p.QualityCheckRequiredCount != 1 || p.RevisionRequiredCount != 0 || len(p.Pending) != 1 || p.Pending[0].UnitID != o.UnitID {
		t.Fatal("machine / fresh Reviewer disposition", p, err)
	}
	if reconstructionCalls != 0 {
		t.Fatal("unchanged historical editor was reconstructed", reconstructionCalls)
	}
	scope, err := i18n.BuildQualityCheckScope(root, c, i18n.QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: options.SnapshotID, PreviousSnapshotID: o.Reconciliation.PreviousSnapshotID})
	if err != nil {
		t.Fatal(err)
	}
	for _, carried := range scope.CarryForward {
		if carried.UnitID == o.UnitID || carried.FromSnapshotID != o.Reconciliation.PreviousSnapshotID {
			t.Fatal("fresh A inheritance or invented successor judgment", carried)
		}
	}
	formal, err := i18n.PrepareQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", ContentPackage: o.Reconciliation.Package, SnapshotID: "formal-package-mixed"})
	if err != nil || formal.ContentPackage == nil || len(formal.ContentPackage.UnitIDs) != 3 || formal.CurrentRevision.Identity != s.CurrentRevision.Identity {
		t.Fatal("explicit complete package projection", formal, err)
	}
	// Re-read the frozen projection after each independent tamper. No new A is
	// recorded: the fresh Unit remains pending, while machine carry has its
	// original Reviewer origin rather than a fabricated successor judgment.
	for _, name := range []string{"receipt-missing", "receipt-tamper", "receipt-sha", "wrong-old", "wrong-current", "source", "mapping-source", "mapping-sha", "stable-index", "route", "ambiguous", "formal-impact", "frozen-representation", "non-A", "fresh-failed", "fresh-provenance", "fresh-previous", "arbitrary-latest", "package-authority", "package-reference", "arbitrary-package-unit", "unproven-successor"} {
		t.Run(name, func(t *testing.T) {
			machineRef := *s.Units[1].RepresentationReconciliation
			path := machineRef.Path
			data := mustReadFixture(t, root, path)
			changed := append(bytes.Clone(data), '\n')
			switch name {
			case "formal-impact":
				path = o.Reconciliation.Impact.Path
			case "frozen-representation":
				path = o.Reconciliation.HistoricalDocuments.Path
			case "non-A":
				path = "data/quality-check-snapshots/zh-CN/" + o.Reconciliation.PreviousSnapshotID + "/finalization.json"
			case "fresh-provenance":
				path = "data/retranslation-runs/zh-CN/" + e.BatchID + "/generation-imports/initial-manifest.json"
			}
			if path != machineRef.Path {
				data = mustReadFixture(t, root, path)
				changed = append(bytes.Clone(data), '\n')
				if name == "non-A" {
					var f i18n.QualityCheckFinalization
					if err := json.Unmarshal(data, &f); err != nil {
						t.Fatal(err)
					}
					f.Units[0].Rating = "B"
					changed, _ = json.Marshal(f)
				}
			}
			if name == "source" {
				path = s.Units[0].SourcePath
				data = mustReadFixture(t, root, path)
				changed = append(bytes.Clone(data), '\n')
			}
			if name == "fresh-failed" || name == "fresh-previous" || name == "arbitrary-latest" {
				path = s.Units[2].ValidationPath
				if name != "fresh-failed" {
					path = "data/retranslation-runs/zh-CN/" + e.BatchID + "/manifest.json"
				}
				data = mustReadFixture(t, root, path)
				var v map[string]any
				json.Unmarshal(data, &v)
				if name == "fresh-failed" {
					v["status"] = "validation_failed"
				} else if name == "fresh-previous" {
					v["units"].([]any)[0].(map[string]any)["previous_snapshot_id"] = "unrelated-predecessor"
				} else {
					v["units"].([]any)[0].(map[string]any)["revision_feedback_source"] = ""
				}
				changed, _ = json.Marshal(v)
			}
			if name == "receipt-sha" {
				path = "data/quality-check-snapshots/zh-CN/" + options.SnapshotID + "/manifest.json"
				data = mustReadFixture(t, root, path)
				bad := *s
				bad.Units = append([]i18n.QualityCheckSnapshotUnit(nil), s.Units...)
				ref := machineRef
				ref.SHA256 = strings.Repeat("0", 64)
				bad.Units[1].RepresentationReconciliation = &ref
				changed, _ = json.Marshal(bad)
			}
			if name == "package-authority" || name == "package-reference" || name == "arbitrary-package-unit" || name == "unproven-successor" {
				path = "data/quality-check-snapshots/zh-CN/" + options.SnapshotID + "/manifest.json"
				data = mustReadFixture(t, root, path)
				var bad i18n.QualityCheckSnapshotManifest
				if err := json.Unmarshal(data, &bad); err != nil {
					t.Fatal(err)
				}
				switch name {
				case "package-authority":
					bad.ContentPackage.AuthoritySHA256 = strings.Repeat("0", 64)
				case "package-reference":
					bad.ContentPackage.AuthorityReferences[0].SHA256 = strings.Repeat("0", 64)
				case "arbitrary-package-unit":
					bad.ContentPackage.UnitIDs[0], bad.Units[0].UnitID = "unproven-id", "unproven-id"
				case "unproven-successor":
					bad.CurrentRevision = nil
				}
				changed, _ = json.Marshal(bad)
			}
			if name == "wrong-old" || name == "wrong-current" || name == "mapping-source" || name == "mapping-sha" || name == "stable-index" || name == "route" || name == "ambiguous" {
				resolver := c.ReplacementResolver
				c.ReplacementResolver = func(root string, catalog *i18n.Catalog, ref i18n.GlossaryArchiveReference) (*i18n.TranslationUnitReplacementResolution, error) {
					r, err := resolver(root, catalog, ref)
					if err == nil {
						for id, p := range r.Units {
							switch name {
							case "wrong-old":
								p.OldUnitID = "wrong-old"
							case "wrong-current":
								p.CurrentUnitID = "wrong-current"
							case "mapping-source":
								p.SourcePath = "_content/doc/unrelated.md"
							case "mapping-sha":
								p.SourceSHA256 = strings.Repeat("0", 64)
							case "stable-index":
								p.StableIndex++
							case "route":
								p.Route = "/wrong"
							case "ambiguous":
								r.Units["duplicate"] = p
							}
							r.Units[id] = p
							break
						}
					}
					return r, err
				}
				defer func() { c.ReplacementResolver = resolver }()
			} else {
				if name == "receipt-missing" {
					if err := os.Remove(filepath.Join(root, path)); err != nil {
						t.Fatal(err)
					}
				} else {
					writeFixture(t, root, path, changed)
				}
				defer writeFixture(t, root, path, data)
			}
			if _, err := i18n.BuildQualityCheckPreflight(root, c, i18n.QualityCheckPreflightOptions{Locale: "zh-CN", SnapshotID: options.SnapshotID, PreviousSnapshotID: o.Reconciliation.PreviousSnapshotID}); err == nil {
				t.Fatal("tampered/unauthorized projection admitted")
			}
		})
	}
	t.Run("arbitrary-passed-unchanged-unit", func(t *testing.T) {
		id := c.TranslationScope[0]
		e, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}, AllowReexport: true})
		if err != nil {
			t.Fatal(err)
		}
		b, m, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID})
		if err != nil {
			t.Fatal(err)
		}
		files, err := i18n.ReadTransportBundle(b, 8192, 64<<20)
		if err != nil {
			t.Fatal(err)
		}
		surfaceImport(t, root, c, b, map[string][]byte{id: files["formal/inputs/"+filepath.Base(m.ExpectedOutputs[0].BundlePath)]})
		if p, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: e.BatchID}); err != nil || p.ValidationPassed != 1 {
			t.Fatal(p, err)
		}
		if _, err := i18n.PrepareQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "arbitrary-replacement"}); err == nil {
			t.Fatal("arbitrary passed candidate replaced baseline")
		}
	})
}

func TestRepresentationMachineRevisionExportContract(t *testing.T) {
	root, c, o := machineRevisionFixture(t)
	qaPath := "data/quality-check-snapshots/zh-CN/" + o.Reconciliation.PreviousSnapshotID + "/quality-check-results.json"
	qaBefore, _ := readRegular(root, qaPath)
	for _, name := range []string{"old-id", "other-unit", "snapshot", "impact", "frozen", "semantic-receipt"} {
		t.Run(name, func(t *testing.T) {
			bad := o
			switch name {
			case "old-id":
				b, _ := readRegular(root, o.Reconciliation.HistoricalDocuments.Path)
				var f HistoricalPageRepresentations
				json.Unmarshal(b, &f)
				bad.UnitID = f.Documents[2].Units[0].ID
			case "other-unit":
				bad.UnitID = c.TranslationScope[0]
			case "snapshot":
				bad.Reconciliation.SnapshotSHA256 = strings.Repeat("0", 64)
			case "impact":
				bad.Reconciliation.Impact.SHA256 = strings.Repeat("0", 64)
			case "frozen":
				bad.Reconciliation.HistoricalDocuments.SHA256 = strings.Repeat("0", 64)
			case "semantic-receipt":
				bad.Reconciliation.LanguageReviewIDs = []string{"not-machine-authority"}
			}
			if _, _, err := i18n.PrepareRepresentationRevision(root, c, bad); err == nil {
				t.Fatal("invalid machine revision authority accepted")
			}
		})
	}
	r, path, err := i18n.PrepareRepresentationRevision(root, c, o)
	if err != nil {
		t.Fatal(err)
	}
	if r.AuthoritySource != i18n.RepresentationMachineAuthority || r.Units[0].PreviousRating != "A" || !strings.Contains(r.Units[0].Finding, "representation-unbindable") {
		t.Fatal(r)
	}
	if _, err = os.Lstat(filepath.Join(root, path)); !os.IsNotExist(err) {
		t.Fatal("readonly wrote receipt")
	}
	o.Record = true
	if _, _, err = i18n.PrepareRepresentationRevision(root, c, o); err != nil {
		t.Fatal(err)
	}
	if _, _, err = i18n.PrepareRepresentationRevision(root, c, o); err == nil {
		t.Fatal("record overwrite accepted")
	}
	if _, err = i18n.CheckQualityCheckSurfaceReopen(root, c, "zh-CN", o.ReopenID); err != nil {
		t.Fatal(err)
	}
	receiptBytes, _ := readRegular(root, path)
	for _, name := range []string{"finding", "scaffold", "missing-proof", "unit"} {
		t.Run("tamper-"+name, func(t *testing.T) {
			var bad i18n.QualityCheckSurfaceReopen
			json.Unmarshal(receiptBytes, &bad)
			switch name {
			case "finding":
				bad.Units[0].Finding = "arbitrary translation request"
			case "scaffold":
				bad.ReplacementContext.Machine.ScaffoldSHA256 = strings.Repeat("0", 64)
			case "missing-proof":
				bad.ReplacementContext.Machine = nil
			case "unit":
				bad.Units[0].UnitID = c.TranslationScope[0]
			}
			data, _ := json.Marshal(bad)
			writeFixture(t, root, path, data)
			defer writeFixture(t, root, path, receiptBytes)
			if _, err := i18n.CheckQualityCheckSurfaceReopen(root, c, "zh-CN", o.ReopenID); err == nil {
				t.Fatal("tampered machine authority accepted")
			}
		})
	}
	revision, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{o.UnitID}, UnitKind: i18n.UnitKindPage, BatchID: "chatgpt-zh-CN-002", AllowReexport: true, PreviousSnapshotID: o.Reconciliation.PreviousSnapshotID, SurfaceReopenID: o.ReopenID})
	if err != nil {
		t.Fatal(err)
	}
	zip, m, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: revision.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	files, err := i18n.ReadTransportBundle(zip, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	if len(files["formal/representation-revision-scope.json"]) == 0 || !bytes.Contains(files["generation-context.json"], []byte("INCOMPLETE revision scaffold")) {
		t.Fatal("unbound scaffold not explicitly identified")
	}
	baseline := files["formal/protected-candidates/"+filepath.Base(m.ExpectedOutputs[0].BundlePath)]
	unit, _ := c.Unit(o.UnitID)
	candidate, err := unit.Adapter.Restore(string(baseline))
	if err != nil || !bytes.Contains(candidate, []byte("Package A depends on package B.")) {
		t.Fatal("invalid source-only scaffold", err)
	}
	qaAfter, _ := readRegular(root, qaPath)
	if !bytes.Equal(qaBefore, qaAfter) {
		t.Fatal("machine finding rewrote language judgment")
	}
	if _, err = os.Stat(filepath.Join(root, revision.BatchPath, "result.json")); !os.IsNotExist(err) {
		t.Fatal("fake Generation result")
	}
	// Explicit synthetic provider output in TempDir, separate from the machine
	// authority operation above. No real Generation or Reviewer is invoked.
	output := files["formal/inputs/"+filepath.Base(m.ExpectedOutputs[0].BundlePath)]
	surfaceImport(t, root, c, zip, map[string][]byte{o.UnitID: output})
	if p, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: revision.BatchID}); err != nil || p.ValidationPassed != 1 {
		t.Fatal(p, err)
	}
	successor, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "machine-revision-successor"})
	if err != nil {
		t.Fatal(err)
	}
	scope, err := i18n.BuildQualityCheckScope(root, c, i18n.QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: successor.SnapshotID, PreviousSnapshotID: o.Reconciliation.PreviousSnapshotID})
	if err != nil || scope.ACount != 2 || scope.PendingCount != 1 || scope.Pending[0].UnitID != o.UnitID {
		t.Fatal("new model output inherited predecessor A", scope, err)
	}
	qaAfter, _ = readRegular(root, qaPath)
	if !bytes.Equal(qaBefore, qaAfter) {
		t.Fatal("old A changed after synthetic revision")
	}
}
