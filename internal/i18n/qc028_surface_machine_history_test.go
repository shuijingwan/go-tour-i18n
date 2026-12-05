package i18n

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func CheckQC036AggregateSurfaceReopenHistory(t *testing.T, root string, current *Catalog, options QualityCheckSurfaceReopenOptions) {
	t.Helper()
	resolved, err := resolveSurfaceReopenAuthority(root, current, options, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(resolved.unitFindings) != 9 || len(resolved.history.Finalization.Units) != 51 ||
		!slices.Equal(resolved.catalog.TranslationScope, current.TranslationScope) ||
		!strings.HasPrefix(current.TranslationScope[25], "99bcfc67") {
		t.Fatal("aggregate reopen changed the verified predecessor or current package scope")
	}
	const install = "66832f6ada78270be78ec2f96bb339767eb8df5190f1bd71acbc4ca623ebd527"
	ref := resolved.history.Finalization.Units[50].Snapshot.RepresentationReconciliation
	if resolved.unitFindings[install] == "" || ref == nil || ref.SHA256 != "e3f317bdf4219ee7a7a166bbfef3636ca485fe998ac426bfa9c5aabba7cf648d" {
		t.Fatal("aggregate reopen did not verify the exact Index 51 finding and historical machine receipt")
	}
	for i, id := range options.UnitIDs {
		if resolved.unitFindings[id] != options.Findings[i] {
			t.Fatalf("finding binding differs for %s", id)
		}
	}
}

func CheckQC036FinalizationSurfaceMachineHistory(t *testing.T, root string, inventory *Catalog) {
	t.Helper()
	current, binding, err := snapshotPackageCatalog(inventory, consumedFreshPackage)
	if err != nil {
		t.Fatal(err)
	}
	const snapshotID = "learn-docs-v1-qc-036"
	const finalPath = "data/quality-check-snapshots/zh-CN/" + snapshotID + "/finalization.json"
	var f QualityCheckFinalization
	if err := json.Unmarshal(mustReadSnapshotTestFile(t, root, finalPath), &f); err != nil || f.SnapshotID != snapshotID || len(f.Units) != 51 {
		t.Fatal("expected the complete recorded QC036 finalization", err)
	}
	manifest := mustReadSnapshotTestFile(t, root, f.SnapshotManifestPath)
	if sum(manifest) != f.SnapshotManifestSHA256 {
		t.Fatal("QC036 manifest differs from the finalization")
	}
	s, scoped, history, err := historicalFinalizationSnapshot(root, current, f, manifest)
	if err != nil || history == nil || history.predecessor == nil {
		t.Fatal("QC036 historical finalization owner", err)
	}
	if !slices.Equal(s.ContentPackage.UnitIDs, binding.UnitIDs) || !slices.Equal(scoped.TranslationScope, binding.UnitIDs) ||
		!slices.Equal(history.predecessor.TranslationScope, history.proof.Package.UnitIDs) ||
		!strings.HasPrefix(history.predecessor.TranslationScope[25], "dd353848") ||
		!strings.HasPrefix(current.TranslationScope[25], "99bcfc67") || current.snapshotConsumedFresh() != nil {
		t.Fatal("historical predecessor escaped its private scope or changed the current owner")
	}
	row := f.Units[4].Snapshot
	e, err := readOrdinarySnapshotUnitRepositoryEvidence(root, f.Locale, row)
	if err != nil || row.Index != 5 || row.SelectedBatchID != consumedFreshBatch || e.record.RevisionFeedbackSource != "surface_review" {
		t.Fatal("expected QC036's original Batch 079 Surface lineage", err)
	}
	bind := func(path, sha string) ([]byte, error) {
		if sha == "" {
			return readCompatibilityFile(root, path)
		}
		return readCompatibilityReference(root, GlossaryArchiveReference{path, sha})
	}
	if err := bindHistoricalSurfaceRevision(root, f.Locale, scoped, e.record, bind, map[TranslationUnitReplacementContext]*TranslationUnitReplacementResolution{}, nil, NewRepresentationSuccessorVerifier(root, scoped, f.Locale)); err != nil {
		t.Fatal("QC036 finalization could not verify the original Surface authority", err)
	}
	if err := history.check(); err != nil {
		t.Fatal("final historical read guard", err)
	}
	t.Log("QC036 Index 5 / Batch 079 preserved the historical Surface authority and its nested QC014 machine proof")

	// Simulate drift in a resolver-only reference without changing any real
	// receipt or formal artifact. The final disk guard must still reject it.
	ref := history.predecessorRefs[0]
	history.predecessorRefs[0].SHA256 = sum([]byte("different archived invocation"))
	if err := history.check(); err == nil || !strings.Contains(err.Error(), ref.Path) {
		t.Fatal("final historical read guard accepted reference drift", err)
	}
}

func CheckQC035OrdinaryRevisionEffectiveHistory(t *testing.T, root string, inventory *Catalog) {
	t.Helper()
	const snapshotID = "learn-docs-v1-qc-035"
	current, binding, err := snapshotPackageCatalog(inventory, consumedFreshPackage)
	if err != nil {
		t.Fatal(err)
	}
	// The Generation Bundle reader starts with a fresh registered Catalog.
	// Exercise the shared evaluation without running Scope to prepare it first.
	e := newQualityCheckEvaluation(root, consumedFreshLocale, current)
	snapshot, results, err := e.loadEffectiveQualityCheckResults(snapshotID, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 51 || snapshot.ContentPackage == nil || !slices.Equal(snapshot.ContentPackage.UnitIDs, binding.UnitIDs) ||
		!slices.Equal(current.TranslationScope, e.catalog.TranslationScope) || current.snapshotConsumedFresh() != nil {
		t.Fatal("effective QC changed the registered owner or lost the complete ordered package")
	}
	qc, err := readOriginalQualityCheckResults(root, consumedFreshLocale, snapshot)
	if err != nil || qc == nil || len(qc.Results) != 1 {
		t.Fatal("expected the single recorded independent B finding", err)
	}
	for _, u := range snapshot.Units {
		j, ok := results[u.UnitID]
		if !ok || !qualityCheckSnapshotIdentityMatches(u, j.unit) {
			t.Fatalf("Index %d lost its exact effective QC identity", u.Index)
		}
		if u.Index == 26 {
			if j.rating != "B" || j.finding != qc.Results[0].Finding || j.snapshotID != snapshotID || u.SelectedBatchID != "chatgpt-zh-CN-090" {
				t.Fatal("Index 26 must retain the recorded B finding and Batch 090 predecessor")
			}
		} else if j.rating != "A" || j.snapshotID == snapshotID {
			t.Fatalf("Index %d did not retain its original A", u.Index)
		}
	}
	history := e.catalog.snapshotConsumedFresh()
	if history == nil || history.predecessor == nil || !slices.Equal(history.predecessor.TranslationScope, history.proof.Package.UnitIDs) ||
		!strings.HasPrefix(history.predecessor.TranslationScope[25], "dd353848") || !strings.HasPrefix(binding.UnitIDs[25], "99bcfc67") {
		t.Fatal("the historical predecessor must stay separate from current membership")
	}
	for _, u := range []QualityCheckSnapshotUnit{snapshot.Units[7], snapshot.Units[50]} {
		ref := u.RepresentationReconciliation
		if ref == nil {
			t.Fatalf("Index %d lacks its machine receipt", u.Index)
		}
		selection := e.machineEvidence[ref.SHA256+u.UnitID]
		if selection == nil || !selection.ctx.historical || selection.ctx.resolution.EventCatalog == nil ||
			selection.unit.Replacement != selection.ctx.resolution.Units[selection.unit.Replacement.OldUnitID] ||
			selection.ctx.resolution.EventCatalog.TranslationScope[25] != history.predecessor.TranslationScope[25] {
			t.Fatalf("Index %d did not verify its exact recorded proof in the historical event Catalog", u.Index)
		}
	}
	t.Log("QC035 effective results: 50 original A, 1 exact B; QC014 Index 8 and QC028 Index 51 proofs verified in their own event Catalogs")
}

func CheckQC034CurrentMachineCandidate(t *testing.T, root string, inventory *Catalog) {
	t.Helper()
	const locale = "zh-CN"
	current, binding, err := snapshotPackageCatalog(inventory, consumedFreshPackage)
	if err != nil {
		t.Fatal(err)
	}
	var history consumedFreshPrepared
	current.CandidateSnapshotConsumedFresh = &history
	latest, err := selectLatestRetranslationUnits(root, current, locale)
	if err != nil || len(latest.ordered) != 51 {
		t.Fatal("expected complete Snapshot selection", err)
	}
	members, _, err := snapshotMembershipCatalogs(root, current)
	if err != nil {
		t.Fatal(err)
	}
	p, _, err := prepareSnapshotConsumedFreshAuthority(root, current, locale, latest)
	if err != nil || p == nil || p.predecessor == nil {
		t.Fatal("normal Snapshot preparation did not verify the continuation", err)
	}
	history = *p
	u := latest.ordered[50]
	choice := latest.selectedByID[u.ID]
	if choice.machine == nil || choice.machine.unit.Replacement.StableIndex != 51 || u.SourcePath != "_content/doc/install.html" {
		t.Fatal("expected the applied Index 51 machine to be selected")
	}
	if choice.machine.receipt.GlossarySHA256 != sum(mustReadSnapshotTestFile(t, root, glossaryReviewGlossaryPath(locale))) {
		t.Fatal("fixture must use the same glossary in the receipt and current worlds")
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		t.Fatal(err)
	}
	v, err := validateSnapshotMembershipCandidate(root, current, locale, g, u, choice, nil, members, nil, nil)
	if err != nil {
		t.Fatal("current Snapshot machine selection", err)
	}
	m := choice.machine
	if !m.ctx.historical || m.ctx.resolution.EventCatalog == nil || !m.ctx.resolution.ExactImpact ||
		!slices.Equal(m.ctx.resolution.EventCatalog.TranslationScope, history.proof.Package.UnitIDs) ||
		!slices.Equal(current.TranslationScope, binding.UnitIDs) || current.TranslationScope[25] == history.proof.Package.UnitIDs[25] {
		t.Fatal("receipt world and current selection did not remain separate")
	}
	if v.candidatePath != m.unit.Candidate.Path || v.validationPath != m.unit.Validation.Path ||
		!bytes.Equal(v.candidate, mustReadSnapshotTestFile(t, root, m.unit.Candidate.Path)) ||
		!bytes.Equal(v.validationData, mustReadSnapshotTestFile(t, root, m.unit.Validation.Path)) {
		t.Fatal("current selection did not retain the exact archived candidate and machine proof")
	}
	t.Log("Index 51 remained current with the exact archived machine proof and independent current eligibility")
}

func mustReadSnapshotTestFile(t *testing.T, root, path string) []byte {
	t.Helper()
	b, err := readSnapshotReferencedFile(root, path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// CheckQC028SurfaceMachineHistory is called by the external test that wires
// the real Sitecontent readers. Prepare the continuation as Snapshot does.
func CheckQC028SurfaceMachineHistory(t *testing.T, root string, inventory *Catalog) {
	t.Helper()
	const locale = "zh-CN"
	current, binding, err := snapshotPackageCatalog(inventory, consumedFreshPackage)
	if err != nil {
		t.Fatal(err)
	}
	var p consumedFreshPrepared
	current.CandidateSnapshotConsumedFresh = &p
	latest, err := selectLatestRetranslationUnits(root, current, locale)
	if err != nil {
		t.Fatal(err)
	}
	prepared, ref, err := prepareSnapshotConsumedFreshAuthority(root, current, locale, latest)
	if err != nil || prepared == nil || prepared.predecessor == nil || ref == nil {
		t.Fatal("normal preparation did not bind the historical predecessor", err)
	}
	p = *prepared
	old, err := readQualityCheckSnapshot(root, locale, consumedFreshPredecessor, false)
	if err != nil || len(old.Units) != 51 {
		t.Fatal("wrong QC028 Snapshot", err)
	}
	const receiptPath = "data/translation-unit-reconciliations/zh-CN/docs-entry-qc028-copypaste-successors/receipt.json"
	receiptRef, err := successorReference(root, receiptPath)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := readMachineReceipt(root, receiptRef)
	if err != nil || len(receipt.Units) != 1 || receipt.Units[0].Replacement.StableIndex != 51 {
		t.Fatal("expected the archived Index 51 machine edge", err)
	}
	var observed *TranslationUnitReplacementResolution
	resolve := p.predecessor.ReplacementResolver
	p.predecessor.ReplacementResolver = func(root string, c *Catalog, ref GlossaryArchiveReference) (*TranslationUnitReplacementResolution, error) {
		r, err := resolve(root, c, ref)
		if err == nil && ref == receipt.Options.HistoricalDocuments {
			observed = r
		}
		return r, err
	}
	t.Cleanup(func() { p.predecessor.ReplacementResolver = resolve })

	authority, err := current.SurfaceAuthorityReader(root, locale, "20261026-zh-CN-integrated-surface-005", false, current)
	if err != nil || authority == nil || observed == nil || !observed.ExactImpact || observed.EventCatalog == nil {
		t.Fatal("historical Surface reader did not verify the composed event", err)
	}
	if !slices.Equal(observed.EventCatalog.TranslationScope, p.proof.Package.UnitIDs) || len(observed.Units) != 51 {
		t.Fatal("historical event did not preserve the complete ordered 51-Page scope")
	}
	if observed.Units[receipt.Units[0].Replacement.OldUnitID] != receipt.Units[0].Replacement {
		t.Fatal("Index 51 does not match the archived machine edge")
	}
	impactBytes, err := readCompatibilityReference(root, receipt.Options.Impact)
	var impact representationImpact
	if err != nil || json.Unmarshal(impactBytes, &impact) != nil || len(impact.Units) != 2 {
		t.Fatal("expected the original two-row formal impact", err)
	}
	var changed []int
	for i, u := range old.Units {
		m, ok := observed.Units[u.UnitID]
		if !ok || m.OldUnitID != u.UnitID || m.StableIndex != u.Index || m.CurrentUnitID != observed.EventCatalog.TranslationScope[i] ||
			m.SourcePath != u.SourcePath || m.SourceSHA256 != u.SourceSHA256 {
			t.Fatalf("ordered representation mismatch at %d", i+1)
		}
		if m.OldUnitID == m.CurrentUnitID {
			continue
		}
		changed = append(changed, u.Index)
		if !slices.ContainsFunc(impact.Units, func(row representationImpactUnit) bool {
			return row.OldUnitID == m.OldUnitID && row.CurrentUnitID == m.CurrentUnitID && row.SourcePath == m.SourcePath &&
				row.SourceSHA256 == m.SourceSHA256 && row.Labels["representation_reconciliation_required"]
		}) {
			t.Fatalf("Index %d is absent from the original formal impact", u.Index)
		}
	}
	if !slices.Equal(changed, []int{50, 51}) || observed.EventCatalog.TranslationScope[25] != old.Units[25].UnitID ||
		!strings.HasPrefix(old.Units[25].UnitID, "dd353848") {
		t.Fatal("later Index 26 successor leaked into the historical transition", changed)
	}
	t.Log("51/51 ordered mappings, historical Index 26, and both formal impact rows verified")

	t.Run("current-owner", func(t *testing.T) {
		if !slices.Equal(current.TranslationScope, binding.UnitIDs) || !strings.HasPrefix(current.TranslationScope[25], "99bcfc67") {
			t.Fatal("historical read replaced the current package selection")
		}
		for _, f := range authority.Findings {
			for _, artifact := range f.Artifacts {
				if artifact.SnapshotID == "docs-entry-v1-qc-002" && artifact.Unit.Index == 1 {
					err := ValidateSurfaceCandidateArtifacts(root, current, locale, []SurfaceCandidateArtifact{artifact})
					if err == nil || !strings.Contains(err.Error(), "UnitID differs from exact source mapping") {
						t.Fatal("current gate accepted the historical artifact as current", err)
					}
					return
				}
			}
		}
		t.Fatal("expected the original docs-entry Surface artifact")
	})

	for _, kind := range []string{"missing predecessor", "wrong predecessor", "wrong current scope", "wrong receipt SHA", "wrong original reference SHA"} {
		t.Run(kind, func(t *testing.T) {
			owner, proof, expected := *current, p, receiptRef
			owner.CandidateSnapshotConsumedFresh = &proof
			var want string
			switch kind {
			case "missing predecessor":
				proof.predecessor = nil
				want = "formal impact differs from exact composed Page transition"
			case "wrong predecessor":
				proof.predecessor = current
				want = "historical machine predecessor package mismatch"
			case "wrong current scope":
				owner.TranslationScope = owner.TranslationScope[:50]
				want = "requires the complete registered continuation scope"
			case "wrong receipt SHA":
				expected.SHA256 = strings.Repeat("0", 64)
				want = "reconciliation receipt hash mismatch"
			case "wrong original reference SHA":
				proof.predecessorRefs = slices.Clone(proof.predecessorRefs)
				proof.predecessorRefs[0].SHA256 = strings.Repeat("0", 64)
				want = proof.predecessorRefs[0].Path
			}
			if _, err := prepareRecordedMachineReconciliation(root, &owner, receipt, expected, receipt.GlossarySHA256); err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("expected %q, got %v", want, err)
			}
		})
	}
}
