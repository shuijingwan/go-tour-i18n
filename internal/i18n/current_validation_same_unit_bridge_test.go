package i18n

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The behavioral QC033 projection test shows that the same protected raw
// decodes differently in the original WS1 and selected 088 invocations.
// Keep the predecessor call bound to the selecting Snapshot's batch.
func TestCurrentValidationPredecessorPassesSelectedBatchToInheritedDecoder(t *testing.T) {
	assertInheritedDecoderBatchArgument(t, "current_validation_predecessor.go", "inspectCurrentValidationPredecessor", "s", "SelectedBatchID")
}

func TestSnapshotAndRevisionCapabilityPassBatchToInheritedDecoder(t *testing.T) {
	t.Run("selected-snapshot", func(t *testing.T) {
		assertInheritedDecoderBatchArgument(t, "candidate_snapshot_outputs.go", "prepareSnapshotRevisionOutputsWithAuthority", "choice", "batchID")
	})
	t.Run("revision-capability", func(t *testing.T) {
		assertInheritedDecoderBatchArgument(t, "generation_revision_capability.go", "validateOrdinaryQCRevisionTemplates", "m", "BatchID")
	})
}

func TestQC033InlineWhitespaceSelectsOnlyExactBatch(t *testing.T) {
	for _, tc := range []struct {
		locale, batch string
		projected     bool
	}{
		{"zh-CN", "chatgpt-zh-CN-088", true},
		{"zh-CN", "chatgpt-zh-CN-086", false},
		{"zh-CN", "chatgpt-zh-CN-087", false},
		{"zh-CN", "chatgpt-zh-CN-089", false},
		{"zh-CN", "codex-zh-CN-088", false},
		{"zh-CN", "", false},
		{"fr-FR", "chatgpt-zh-CN-088", false},
	} {
		if qc033InlineWhitespaceBatch(tc.locale, tc.batch) != tc.projected {
			t.Errorf("wrong QC033 projection decision for locale=%q batch=%q", tc.locale, tc.batch)
		}
	}
}

func assertInheritedDecoderBatchArgument(t *testing.T, path, function, receiver, field string) {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != function {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			callee, ok := call.Fun.(*ast.Ident)
			if !ok || callee.Name != "inheritedBridgeOutput" {
				return true
			}
			calls++
			if len(call.Args) != 6 {
				t.Fatal("historical decoder lookup must include the selected batch identity")
			}
			batch, ok := call.Args[5].(*ast.SelectorExpr)
			if !ok || batch.Sel.Name != field {
				t.Fatalf("historical decoder lookup did not use %s.%s", receiver, field)
			}
			owner, ok := batch.X.(*ast.Ident)
			if !ok || owner.Name != receiver {
				t.Fatalf("historical decoder lookup did not use %s.%s", receiver, field)
			}
			return false
		})
	}
	if calls != 1 {
		t.Fatalf("expected one inherited decoder lookup in the predecessor reader, got %d", calls)
	}
}

func TestFrozenCurrentValidationInvocationUnchangedScope(t *testing.T) {
	root, registered, _ := futureContentFixture(t)
	for _, current := range []*Catalog{registered, retranslationTestCatalog(2)} {
		ordered, _, _, err := localeWorkflowUnitList(current)
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, u := range ordered {
			ids = append(ids, u.ID)
		}
		got, err := frozenCurrentValidationInvocationCatalog(root, current, "zh-CN", RetranslationBatchUnit{}, CurrentValidationPredecessor{OrderedScope: ids})
		if err != nil || got != current {
			t.Fatal("unchanged actual inventory must preserve its existing reader", err)
		}
	}
}

func TestConsumedFreshHistoricalBridgeContinuationScope(t *testing.T) {
	root, inventory, _ := futureContentFixtureSize(t, 51)
	packageCatalog := func(changed ...int) *Catalog {
		t.Helper()
		d := inventory.TranslationPackages[0]
		d.ID, d.AuthoritySHA256 = consumedFreshPackage, sum([]byte("bridge scope authority"))
		d.Units = slices.Clone(d.Units)
		for _, index := range changed {
			d.Units[index-1].Unit.ID += "-other-representation"
		}
		c := &Catalog{}
		if err := c.RegisterTranslationPackage(d); err != nil {
			t.Fatal(err)
		}
		if err := c.UseTranslationPackage(d.ID); err != nil {
			t.Fatal(err)
		}
		return c
	}
	current, historical := packageCatalog(), packageCatalog(50, 51)
	_, currentBinding, err := snapshotPackageCatalog(current, consumedFreshPackage)
	if err != nil {
		t.Fatal(err)
	}
	_, historicalBinding, err := snapshotPackageCatalog(historical, consumedFreshPackage)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := &QualityCheckSnapshotManifest{SnapshotID: "qc023-fixture", ContentPackage: historicalBinding}
	for i, a := range historical.TranslationPackages[0].Units {
		u := a.Unit
		snapshot.Units = append(snapshot.Units, QualityCheckSnapshotUnit{
			Index: i + 1, UnitID: u.ID, UnitKind: u.Kind, SourcePath: u.SourcePath, SourceSHA256: u.SourceSHA256,
		})
		historicalBinding.AuthorityReferences = append(historicalBinding.AuthorityReferences, GlossaryArchiveReference{u.SourcePath, u.SourceSHA256})
	}
	slices.SortFunc(historicalBinding.AuthorityReferences, func(a, b GlossaryArchiveReference) int {
		return strings.Compare(a.Path, b.Path)
	})
	documents := []byte("QC014 frozen resolver input")
	documentsRef := GlossaryArchiveReference{"fixtures/qc014-frozen.json", sum(documents)}
	writeSnapshotSource(t, root, documentsRef.Path, documents)
	receipt := &RepresentationReconciliation{
		Schema: representationReconciliationSchema,
		Options: RepresentationReconciliationOptions{
			Locale: consumedFreshLocale, Package: consumedFreshPackage, ReconciliationID: "learn-docs-qc014-machine-successors",
			PreviousSnapshotID: "learn-docs-v1-qc-014", SnapshotSHA256: sum([]byte("QC014 snapshot")), HistoricalDocuments: documentsRef,
		},
		GlossarySHA256: sum([]byte("QC014 glossary")),
		Units:          []RepresentationMachineUnit{{Replacement: TranslationUnitReplacement{CurrentUnitID: current.TranslationScope[0]}}},
	}
	receipt.Identity = machineReceiptIdentity(*receipt)
	receiptBytes := mustJSON(receipt)
	ref := GlossaryArchiveReference{machineReceiptPath(receipt.Options), sum(receiptBytes)}
	writeSnapshotSource(t, root, ref.Path, receiptBytes)
	reachedResolver := errors.New("reached the existing QC014 event resolver")
	predecessor := *current
	predecessor.ReplacementResolver = func(_ string, c *Catalog, ref GlossaryArchiveReference) (*TranslationUnitReplacementResolution, error) {
		if c != &predecessor || ref != documentsRef {
			t.Fatal("QC014 did not use the original resolver owner/input")
		}
		return nil, reachedResolver
	}
	prepared := &consumedFreshPrepared{
		verifiedRoot: root, predecessor: &predecessor, predecessorRefs: []GlossaryArchiveReference{documentsRef},
		proof: &consumedFreshAuthorityReceipt{
			Locale: consumedFreshLocale, Package: *currentBinding,
			Units: []consumedFreshUnitProof{{Selection: QualityCheckSnapshotUnit{UnitID: current.TranslationScope[25]}}},
		},
	}
	current.CandidateSnapshotConsumedFresh = prepared
	historical.CandidateSnapshotConsumedFresh = prepared
	check := func(c *Catalog) error {
		_, err := prepareRecordedMachineReconciliation(root, c, receipt, ref, receipt.GlossarySHA256)
		return err
	}
	for _, tc := range []struct {
		name   string
		change []int
		want   string
	}{
		{name: "same-current-binding"},
		{name: "authorized-index-26", change: []int{26}},
		{name: "unauthorized-index-50", change: []int{50}, want: "changed an unrelated Unit"},
		{name: "unauthorized-index-51", change: []int{51}, want: "changed an unrelated Unit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			owner := packageCatalog(tc.change...)
			frozen := consumedFreshBridgeCatalog(historical, owner, prepared, snapshot)
			p := frozen.snapshotConsumedFresh()
			if p.bridgeCurrent == owner || p.bridgeCurrent.snapshotConsumedFresh() != p ||
				!slices.Equal(frozen.TranslationScope, historicalBinding.UnitIDs) ||
				!slices.Equal(p.bridgeCurrent.TranslationScope, owner.TranslationScope) {
				t.Fatal("bridge views lost their separate ordered bindings or owner")
			}
			err := check(frozen)
			if tc.want == "" && !errors.Is(err, reachedResolver) {
				t.Fatalf("verified current and historical bindings did not reach the resolver: %v", err)
			}
			if tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("unapproved current membership was not rejected: %v", err)
			}
		})
	}
	t.Run("missing-owner", func(t *testing.T) {
		if err := check(historical); err == nil || !strings.Contains(err.Error(), "changed an unrelated Unit") {
			t.Fatalf("unbound historical scope did not retain the old guard: %v", err)
		}
	})
	t.Run("wrong-owner-proof", func(t *testing.T) {
		frozen := consumedFreshBridgeCatalog(historical, current, prepared, snapshot)
		frozen.snapshotConsumedFresh().bridgeCurrent.CandidateSnapshotConsumedFresh = prepared
		if err := check(frozen); err == nil || !strings.Contains(err.Error(), "continuation identity mismatch") {
			t.Fatalf("mismatched owner proof was not rejected: %v", err)
		}
	})
	t.Run("wrong-historical-binding", func(t *testing.T) {
		frozen := consumedFreshBridgeCatalog(packageCatalog(50), current, prepared, snapshot)
		if err := check(frozen); err == nil || !strings.Contains(err.Error(), "historical bridge invocation scope") {
			t.Fatalf("mismatched historical inventory was not rejected: %v", err)
		}
	})
	t.Run("removed-historical-unit-uses-frozen-response", func(t *testing.T) {
		frozen := consumedFreshBridgeCatalog(historical, current, prepared, snapshot)
		unit, err := frozen.Unit(historicalBinding.UnitIDs[49])
		if err != nil {
			t.Fatal(err)
		}
		got, err := currentValidationResponseCatalog(frozen, unit, frozen.snapshotConsumedFresh().bridgeCurrent)
		if err != nil || got != frozen || got.snapshotConsumedFresh().bridgeCurrent == nil {
			t.Fatalf("historical unit did not retain its frozen response and current owner: %v", err)
		}
	})
	if prepared.bridgeCurrent != nil || prepared.bridgeSnapshot != nil || predecessor.snapshotConsumedFresh() != nil {
		t.Fatal("private bridge scope mutated the shared preparation")
	}
}

func TestQC014Index15RecordedMappingUsesHistoricalSnapshotScope(t *testing.T) {
	const locale = "zh-CN"
	const oldID = "99824b13c26ffe219230ad0171e93d850003d16aa9f780c2f06c41bc46845cb3"
	const eventID = "b49d8e873a0f66f6803077eb534583a155d2bd209a032d7c00fba8fea856da5c"
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	reopen, err := readCurrentQualityCheckSurfaceReopen(root, nil, locale, "zh-CN-learn-docs-qc023-language-audit-current-validation")
	if err != nil {
		t.Fatal(err)
	}
	assessment, err := decodeCurrentValidationAssessment(reopen.CurrentValidation)
	if err != nil {
		t.Fatal(err)
	}
	frozen := assessment.Historical.Finalization.Units
	unit := frozen[14].Snapshot
	if unit.UnitID != eventID || unit.RepresentationReconciliation == nil {
		t.Fatal("QC023 no longer selects the recorded Index 15 successor")
	}
	ref := *unit.RepresentationReconciliation
	receipt, err := readMachineReceipt(root, ref)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(receipt.Units, func(row RepresentationMachineUnit) bool {
		return row.Replacement.CurrentUnitID == eventID
	})
	if i < 0 {
		t.Fatal("QC014 receipt lacks the Index 15 successor")
	}
	row := receipt.Units[i]
	if row.Replacement.OldUnitID != oldID || row.Predecessor.UnitID != oldID || row.Replacement.StableIndex != 15 ||
		row.Replacement.SourcePath != unit.SourcePath || row.Replacement.SourceSHA256 != unit.SourceSHA256 {
		t.Fatal("QC014 receipt no longer binds the exact Index 15 source transition")
	}
	consumedRef, err := successorReference(root, consumedFreshTarget)
	if err != nil {
		t.Fatal(err)
	}
	proof, err := readConsumedFreshAuthority(root, consumedRef)
	if err != nil {
		t.Fatal(err)
	}
	units := make([]AdaptedTranslationUnit, len(frozen))
	for i, accepted := range frozen {
		u := accepted.Snapshot
		source, err := readHistoricalContextReference(root, nil, assessment.Locale, GlossaryArchiveReference{u.SourcePath, u.SourceSHA256})
		if err != nil {
			t.Fatal(err)
		}
		units[i] = AdaptedTranslationUnit{
			Unit:    TranslationUnit{ID: u.UnitID, Kind: u.UnitKind, SourcePath: u.SourcePath, SourceSHA256: u.SourceSHA256, Source: source},
			Adapter: projectionTestAdapter{}, StableIndex: i + 1, Route: "/" + u.SourcePath,
		}
	}
	makeCatalog := func(ids []string) *Catalog {
		t.Helper()
		d := TranslationPackageDescriptor{ID: proof.Package.ID, AuthoritySHA256: proof.Package.AuthoritySHA256, Units: slices.Clone(units)}
		for i := range ids {
			d.Units[i].Unit.ID = ids[i]
		}
		c := &Catalog{}
		if err := c.RegisterTranslationPackage(d); err != nil {
			t.Fatal(err)
		}
		if err := c.UseTranslationPackage(d.ID); err != nil {
			t.Fatal(err)
		}
		return c
	}
	// The formal receipt and Snapshot above supply the real identities. The
	// fixture resolver only marks that the native event verifier was reached.
	predecessor := makeCatalog(proof.Package.UnitIDs)
	reached := errors.New("existing QC014 resolver was reached")
	predecessor.ReplacementResolver = func(_ string, c *Catalog, docs GlossaryArchiveReference) (*TranslationUnitReplacementResolution, error) {
		if c != predecessor || docs != receipt.Options.HistoricalDocuments {
			t.Fatal("wrong QC014 resolver scope or documents")
		}
		return nil, reached
	}
	prepared := &consumedFreshPrepared{proof: proof, verifiedRoot: root, verifiedRef: consumedRef, predecessor: predecessor,
		predecessorRefs: []GlossaryArchiveReference{receipt.Options.HistoricalDocuments}}
	historical := makeCatalog(nil)
	historical.CandidateSnapshotConsumedFresh = prepared
	owner := makeCatalog(proof.Package.UnitIDs)
	owner.CandidateSnapshotConsumedFresh = prepared
	if _, err := prepareRecordedMachineReconciliation(root, historical, receipt, ref, receipt.GlossarySHA256); err == nil ||
		!strings.Contains(err.Error(), "changed an unrelated Unit") {
		t.Fatalf("fixture failed to reproduce the mis-scoped continuation: %v", err)
	}
	bound, err := bindSnapshotCurrentValidationPredecessor(root, owner, historical, reopen, assessment)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(bound.TranslationScope, historical.TranslationScope) || bound.TranslationScope[14] != eventID ||
		bound.snapshotConsumedFresh().bridgeSnapshot.SnapshotID != "learn-docs-v1-qc-023" {
		t.Fatal("binding changed the historical event inventory")
	}
	if _, err := prepareRecordedMachineReconciliation(root, bound, receipt, ref, receipt.GlossarySHA256); !errors.Is(err, reached) {
		t.Fatalf("recorded Index 15 scope did not reach the historical resolver: %v", err)
	}
	wrong := slices.Clone(proof.Package.UnitIDs)
	wrong[14] = oldID
	owner = makeCatalog(wrong)
	owner.CandidateSnapshotConsumedFresh = prepared
	bound, err = bindSnapshotCurrentValidationPredecessor(root, owner, historical, reopen, assessment)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := prepareRecordedMachineReconciliation(root, bound, receipt, ref, receipt.GlossarySHA256); err == nil ||
		!strings.Contains(err.Error(), "changed an unrelated Unit") {
		t.Fatalf("old Index 15 ID was admitted as a current continuation change: %v", err)
	}
}

func TestCurrentValidationSameUnitBridgeGuards(t *testing.T) {
	r := RetranslationBatchUnit{UnitID: "page", InputPath: "inputs/page.article", SourcePath: "_content/page.md", InputSHA256: sum([]byte("formal"))}
	old := CurrentValidationPredecessor{Schema: "go-learning/current-validation-predecessor-transport/v1", Locale: "zh-CN", UnitID: r.UnitID, SourcePath: r.SourcePath, CurrentInputSHA256: r.InputSHA256, RecoveryClass: "DETERMINISTIC_REBASE_PASS", Template: "template", TemplateSHA256: sum([]byte("template"))}
	for name, edit := range map[string]func(*CurrentValidationPredecessor){
		"schema":         func(p *CurrentValidationPredecessor) { p.Schema = "unknown" },
		"locale":         func(p *CurrentValidationPredecessor) { p.Locale = "ja-JP" },
		"Unit":           func(p *CurrentValidationPredecessor) { p.UnitID = "different" },
		"source":         func(p *CurrentValidationPredecessor) { p.SourcePath = "other.md" },
		"input":          func(p *CurrentValidationPredecessor) { p.CurrentInputSHA256 = sum([]byte("different")) },
		"recovery-class": func(p *CurrentValidationPredecessor) { p.RecoveryClass = "OTHER_FAIL_CLOSED" },
		"empty-template": func(p *CurrentValidationPredecessor) { p.Template = "" },
		"template-SHA":   func(p *CurrentValidationPredecessor) { p.TemplateSHA256 = sum([]byte("different")) },
	} {
		t.Run(name, func(t *testing.T) {
			bad := old
			edit(&bad)
			_, _, _, err := currentValidationSameUnitBridgeOutput(t.TempDir(), nil, nil, "zh-CN", r, nil, nil, map[string][]byte{currentValidationBridgeMember(r): mustJSON(bad)}, nil, nil)
			if err == nil || !strings.Contains(err.Error(), "identity/template mismatch") {
				t.Fatal("malformed cvpred did not fail before construction", err)
			}
		})
	}
	t.Run("ambiguous-members", func(t *testing.T) {
		for _, other := range []string{surfaceBridgeMember(r.UnitID), approvedIntervalProofMember(r.UnitID), commentTransportPath(r)} {
			err := sameUnitBridgeRepresentationUnambiguous(map[string][]byte{currentValidationBridgeMember(r): mustJSON(old), other: []byte("present")}, r)
			if err == nil || !strings.Contains(err.Error(), "representation is ambiguous") {
				t.Fatal(other, err)
			}
		}
	})
	t.Run("ordinary-capability", func(t *testing.T) {
		normal := cvpredOrdinaryTestDecoder{}
		if err := sameUnitPredecessorOrdinaryDecoder(normal, normal); err != nil {
			t.Fatal(err)
		}
		if err := sameUnitPredecessorOrdinaryDecoder(normal, cvpredRestrictedDecoder{}); err == nil {
			t.Fatal("restricted decoder accepted")
		}
		if err := sameUnitPredecessorOrdinaryDecoder(normal, nil); err == nil {
			t.Fatal("missing decoder accepted")
		}
		if err := sameUnitPredecessorOrdinaryDecoder(normal, cvpredUnknownDecoder{}); err == nil {
			t.Fatal("unknown decoder accepted")
		}
	})
}

type cvpredRestrictedDecoder struct{ cvpredOrdinaryTestDecoder }

func (cvpredRestrictedDecoder) UnrestrictedRevisionTransport() bool { return false }

type cvpredUnknownDecoder struct{ cvpredOrdinaryTestDecoder }

type cvpredOrdinaryTestDecoder struct{}

func (cvpredOrdinaryTestDecoder) ProtectedInput(*Glossary) (string, []string, error) {
	return "", nil, nil
}
func (cvpredOrdinaryTestDecoder) Restore(s string) ([]byte, error) { return []byte(s), nil }
func (cvpredOrdinaryTestDecoder) Validate([]byte, *Glossary) error { return nil }
