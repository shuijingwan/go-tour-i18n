package i18n

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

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
