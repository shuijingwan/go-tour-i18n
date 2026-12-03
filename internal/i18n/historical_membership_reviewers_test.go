package i18n

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

func CheckQC036HistoricalSiblingReviewerLineage(t *testing.T, root string, inventory *Catalog) {
	t.Helper()
	const locale = "zh-CN"
	const id = "learn-docs-v1-qc-036"
	current, _, err := snapshotPackageCatalog(inventory, consumedFreshPackage)
	if err != nil {
		t.Fatal(err)
	}
	var f QualityCheckFinalization
	readComposedFixtureJSON(t, root, "data/quality-check-snapshots/zh-CN/"+id+"/finalization.json", &f)
	manifest, err := readCompatibilityReference(root, GlossaryArchiveReference{f.SnapshotManifestPath, f.SnapshotManifestSHA256})
	if err != nil {
		t.Fatal(err)
	}
	s, scoped, history, err := historicalFinalizationSnapshot(root, current, f, manifest)
	if err != nil || history == nil || len(f.Units) != 51 {
		t.Fatal("expected complete QC036 historical preparation", err)
	}
	bound := map[string]string{}
	bind := func(path, sha string) ([]byte, error) {
		b, err := readCompatibilityReference(root, GlossaryArchiveReference{path, sha})
		if err == nil {
			bound[path] = sha
		}
		return b, err
	}
	// Only membership lookup is under test here. The primary result map is
	// used to exclude its already bound origins from the sibling search.
	results := map[string]*QualityCheckResults{}
	for _, ref := range f.QCResults {
		results[ref.SnapshotID] = &QualityCheckResults{}
	}
	h := &historicalMembershipReviewers{
		root: root, locale: locale, catalog: scoped, snapshot: s, finalization: &f, bind: bind, results: results,
		visiting: map[string]bool{id: true}, machines: map[string]*machineSelection{}, proofs: map[*Catalog]*HistoricalFinalizationIntegrity{},
	}
	row := f.Units[50]
	r, original, err := h.resolve(row)
	if err != nil || r.SnapshotID != "docs-entry-v1-qc-001" || original.SnapshotID != r.SnapshotID {
		t.Fatal("Index 51 must keep its original independent Reviewer", err)
	}
	member := h.members[row.UnitID]
	proof := h.proofs[member]
	if proof == nil || proof.Finalization.SnapshotID != "docs-entry-v1-qc-002" || len(proof.Finalization.Units) != 2 {
		t.Fatal("Index 51 must use the complete two-Page member finalization")
	}
	m := h.machines[row.Snapshot.RepresentationReconciliation.SHA256+row.UnitID]
	old := proof.Finalization.Units[1]
	if m == nil || old.SourceSnapshotID != r.SnapshotID || !qualityCheckSnapshotIdentityMatches(old.Snapshot, m.unit.Predecessor) ||
		len(r.Results) != 2 || r.Results[1].UnitID != old.UnitID || r.Results[1].Rating != "A" ||
		!qualityCheckSnapshotIdentityMatches(original.Units[1], old.Snapshot) ||
		bound[f.SnapshotManifestPath] != "" || current.TranslationScope[50] != row.UnitID || current.snapshotConsumedFresh() != nil {
		t.Fatal("sibling proof changed the original A, its frozen identity, or current ownership")
	}
	t.Logf("QC036 Index 51 %s -> %s, original %s Index 2 A via %s", row.UnitID, old.UnitID, r.SnapshotID, proof.Finalization.SnapshotID)

	t.Run("wrong-inherited-member-mapping", func(t *testing.T) {
		for _, pos := range []int{0, 1} {
			bad := *m.ctx.resolution
			bad.Units = maps.Clone(bad.Units)
			delete(bad.Units, proof.Finalization.Units[pos].UnitID)
			if _, err := h.siblingFinalizationCatalog(member, proof.Finalization, &bad); err == nil || !strings.Contains(err.Error(), "exact ordered machine mapping") {
				t.Fatal("incomplete member mapping accepted", err)
			}
		}
	})
	t.Run("wrong-receipt-SHA", func(t *testing.T) {
		bad := *h
		bad.proofs, bad.machines = map[*Catalog]*HistoricalFinalizationIntegrity{}, map[string]*machineSelection{}
		finalization, snapshot := *h.finalization, *h.snapshot
		finalization.Units = append([]QualityCheckFinalizationUnit(nil), finalization.Units...)
		snapshot.Units = append([]QualityCheckSnapshotUnit(nil), snapshot.Units...)
		ref := *row.Snapshot.RepresentationReconciliation
		ref.SHA256 = sum([]byte("wrong receipt"))
		row.Snapshot.RepresentationReconciliation = &ref
		finalization.Units[50], snapshot.Units[50] = row, row.Snapshot
		bad.finalization, bad.snapshot = &finalization, &snapshot
		if _, _, err := bad.resolve(row); err == nil || !strings.Contains(err.Error(), "reconciliation receipt hash mismatch") {
			t.Fatal("invalid machine receipt accepted", err)
		}
	})
}

func composedReviewerFixture(t *testing.T) (string, *Catalog, *QualityCheckFinalization) {
	t.Helper()
	root, main, original, plan, _, _ := authorizationMachineFixtureSize(t, 49)
	resolution, err := main.ReplacementResolver(root, main, plan.Receipt.Options.HistoricalDocuments)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := FinalizeQualityCheck(root, resolution.HistoricalCatalog, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: original.SnapshotID}); err != nil {
		t.Fatal(err)
	}
	primary := futureSnapshot(t, root, main, "composed-main-final")
	if _, _, err := FinalizeQualityCheck(root, main, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: primary.SnapshotID, PreviousSnapshotID: original.SnapshotID}); err != nil {
		t.Fatal(err)
	}
	current, added := expandedMachinePackage(t, root, main, 2)
	sibling, err := HistoricalTranslationPackageCatalog(current, added.ID, added.AuthoritySHA256)
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{added.Units[0].Unit.ID, added.Units[1].Unit.ID}
	checkpointGenerate(t, root, sibling, ids)
	first := futureSnapshot(t, root, sibling, "sibling-qc-001")
	futureRecord(t, root, sibling, first.SnapshotID, "", "A", "", ids[1:])
	second := futureSnapshot(t, root, sibling, "sibling-qc-002")
	futureRecord(t, root, sibling, second.SnapshotID, first.SnapshotID, "A", "", ids[:1])
	if _, _, err := FinalizeQualityCheck(root, sibling, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: second.SnapshotID, PreviousSnapshotID: first.SnapshotID}); err != nil {
		t.Fatal(err)
	}
	declaration := TranslationPackageMembership{Predecessors: []TranslationPackagePredecessor{
		{ID: main.TranslationPackages[0].ID, AuthoritySHA256: main.TranslationPackages[0].AuthoritySHA256},
		{ID: added.ID, AuthoritySHA256: added.AuthoritySHA256},
	}}
	data := mustJSON(declaration)
	writeSnapshotSource(t, root, "fixtures/composed-membership.json", data)
	declaration.References = []GlossaryArchiveReference{{Path: "fixtures/composed-membership.json", SHA256: sum(data)}}
	pointer := []byte("fixture-current-membership-pointer\n")
	writeSnapshotSource(t, root, "data/content-package-memberships/current.json", pointer)
	declaration.References = append(declaration.References, GlossaryArchiveReference{Path: "data/content-package-memberships/current.json", SHA256: sum(pointer)})
	current.TranslationPackages[0].Membership = &declaration
	s, _, err := CreateQualityCheckCandidateSnapshot(root, current, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "composed-current-final", ContentPackage: current.TranslationPackages[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	futureRecord(t, root, current, s.SnapshotID, primary.SnapshotID, "A", "", []string{s.Units[24].UnitID})
	f, _, err := FinalizeQualityCheck(root, current, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: s.SnapshotID, PreviousSnapshotID: primary.SnapshotID})
	if err != nil {
		t.Fatal(err)
	}
	return root, current, f
}

func TestHistoricalFinalizationComposedReviewerOrigins(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, c, f := composedReviewerFixture(t)
	if len(f.Units) != 51 || f.Units[49].SourceSnapshotID != "sibling-qc-002" || f.Units[50].SourceSnapshotID != "sibling-qc-001" {
		t.Fatal("fixture must retain actual sibling Reviewer origins")
	}
	for _, q := range f.QCResults {
		if strings.HasPrefix(q.SnapshotID, "sibling-") {
			t.Fatal("wire contract freezes primary response lineage")
		}
	}
	before, err := os.ReadFile(qualityCheckFinalizationPath(root, "zh-CN", f.SnapshotID))
	if err != nil {
		t.Fatal(err)
	}
	proof, err := VerifyHistoricalQualityCheckFinalization(root, "zh-CN", f.SnapshotID, c)
	if err != nil || len(proof.ReviewerGlossaries) != 51 {
		t.Fatal("complete composed history", err)
	}
	for _, id := range []string{"sibling-qc-001", "sibling-qc-002"} {
		for _, name := range []string{"manifest.json", "quality-check-results.json"} {
			found := false
			for _, ref := range proof.References {
				found = found || ref.Path == "data/quality-check-snapshots/zh-CN/"+id+"/"+name
			}
			if !found {
				t.Fatal("flattened proof omitted actual Reviewer dependency", id, name)
			}
		}
	}
	if a, err := AssessCurrentTranslation(root, c, "zh-CN", f.SnapshotID); err != nil || !a.Ready() || a.Compatible != 51 {
		t.Fatal("current authorization cannot consume composed historical proof", a, err)
	}
	tests := []struct {
		name string
		edit func(string, *Catalog)
	}{
		{"missing-source-snapshot", func(r string, _ *Catalog) {
			removeComposedFixture(t, filepath.Join(r, "data/quality-check-snapshots/zh-CN/sibling-qc-001/manifest.json"))
		}},
		{"missing-sibling-result", func(r string, _ *Catalog) {
			removeComposedFixture(t, qualityCheckResultsPath(r, "zh-CN", "sibling-qc-002"))
		}},
		{"tampered-sibling-result", func(r string, _ *Catalog) {
			writeSnapshotSource(t, r, "data/quality-check-snapshots/zh-CN/sibling-qc-002/quality-check-results.json", []byte("{}"))
		}},
		{"non-A-with-rebound-result-sha", func(r string, _ *Catalog) {
			path := "data/quality-check-snapshots/zh-CN/sibling-qc-002/quality-check-results.json"
			var q QualityCheckResults
			readComposedFixtureJSON(t, r, path, &q)
			q.Results[0].Rating = "B"
			b := mustJSON(q)
			writeSnapshotSource(t, r, path, b)
			var child QualityCheckFinalization
			cp := "data/quality-check-snapshots/zh-CN/sibling-qc-002/finalization.json"
			readComposedFixtureJSON(t, r, cp, &child)
			for i := range child.QCResults {
				if child.QCResults[i].Path == path {
					child.QCResults[i].SHA256 = sum(b)
				}
			}
			writeSnapshotSource(t, r, cp, mustJSON(child))
		}},
		{"unrelated-exact-A-snapshot", func(r string, _ *Catalog) {
			var s QualityCheckSnapshotManifest
			var q QualityCheckResults
			readComposedFixtureJSON(t, r, "data/quality-check-snapshots/zh-CN/sibling-qc-002/manifest.json", &s)
			readComposedFixtureJSON(t, r, "data/quality-check-snapshots/zh-CN/sibling-qc-002/quality-check-results.json", &q)
			s.SnapshotID, q.SnapshotID = "unrelated-exact-A", "unrelated-exact-A"
			b := mustJSON(s)
			q.SnapshotManifestSHA256 = sum(b)
			writeSnapshotSource(t, r, "data/quality-check-snapshots/zh-CN/"+s.SnapshotID+"/manifest.json", b)
			writeSnapshotSource(t, r, "data/quality-check-snapshots/zh-CN/"+s.SnapshotID+"/quality-check-results.json", mustJSON(q))
			copy := *f
			copy.Units = append([]QualityCheckFinalizationUnit(nil), f.Units...)
			copy.Units[49].SourceSnapshotID = s.SnapshotID
			writeSnapshotSource(t, r, "data/quality-check-snapshots/zh-CN/"+f.SnapshotID+"/finalization.json", mustJSON(copy))
		}},
		{"candidate-mismatch", func(r string, _ *Catalog) {
			alterComposedChild(t, r, func(f *QualityCheckFinalization) { f.Units[0].Snapshot.CandidateSHA256 = sum([]byte("different")) })
		}},
		{"validation-mismatch", func(r string, _ *Catalog) {
			alterComposedChild(t, r, func(f *QualityCheckFinalization) { f.Units[0].Snapshot.ValidationSHA256 = sum([]byte("different")) })
		}},
		{"attempt-mismatch", func(r string, _ *Catalog) {
			alterComposedChild(t, r, func(f *QualityCheckFinalization) { f.Units[0].Snapshot.Attempt++ })
		}},
		{"membership-not-authorized", func(_ string, c *Catalog) { c.TranslationPackages[0].Membership = nil }},
		{"membership-reference-tamper", func(r string, _ *Catalog) {
			writeSnapshotSource(t, r, "fixtures/composed-membership.json", []byte("{}"))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := cloneCompositionFixture(t, root)
			copy := *c
			copy.TranslationPackages = append([]TranslationPackageDescriptor(nil), c.TranslationPackages...)
			tt.edit(r, &copy)
			if _, err := VerifyHistoricalQualityCheckFinalization(r, "zh-CN", f.SnapshotID, &copy); err == nil {
				t.Fatal("invalid sibling authority accepted")
			}
		})
	}
	t.Run("later-membership-pointer-preserves-history", func(t *testing.T) {
		r := cloneCompositionFixture(t, root)
		writeSnapshotSource(t, r, "data/content-package-memberships/current.json", []byte("later-membership-pointer\n"))
		after, err := VerifyHistoricalQualityCheckFinalization(r, "zh-CN", f.SnapshotID, c)
		if err != nil || !bytes.Equal(mustJSON(proof), mustJSON(after)) {
			t.Fatal("current pointer retroactively changed historical A", err)
		}
	})
	after, err := os.ReadFile(qualityCheckFinalizationPath(root, "zh-CN", f.SnapshotID))
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("immutable parent changed", err)
	}
}

func TestHistoricalMembershipReviewersFrozenRepresentation(t *testing.T) {
	const locale = "zh-CN"
	root, current, snapshot, plan, receipt, receiptBytes := authorizationMachineFixtureSize(t, 2, 1)
	resolved, err := current.ReplacementResolver(root, current, plan.Receipt.Options.HistoricalDocuments)
	if err != nil {
		t.Fatal(err)
	}
	frozen := resolved.HistoricalCatalog
	pkg := frozen.TranslationPackages[0]
	primary := TranslationPackageDescriptor{ID: pkg.ID, AuthoritySHA256: sum([]byte("primary member")), Units: pkg.Units[:1]}
	sibling := TranslationPackageDescriptor{ID: "sibling-member", AuthoritySHA256: sum([]byte("sibling member")), Units: pkg.Units[1:]}
	decl := &TranslationPackageMembership{Predecessors: []TranslationPackagePredecessor{
		{ID: primary.ID, AuthoritySHA256: primary.AuthoritySHA256},
		{ID: sibling.ID, AuthoritySHA256: sibling.AuthoritySHA256},
	}}
	declBytes := mustJSON(decl)
	membership := GlossaryArchiveReference{Path: "fixtures/membership-authority.json", SHA256: sum(declBytes)}
	writeSnapshotSource(t, root, membership.Path, declBytes)
	decl.References = []GlossaryArchiveReference{membership}
	current.TranslationPackages[0].Membership = decl
	frozen.HistoricalTranslationPackages = []TranslationPackageDescriptor{primary, sibling}

	// The frozen representation resolver supplies the original Units and local
	// member descriptors. The registered package supplies the declaration.
	_, snapshot.ContentPackage, err = snapshotPackageCatalog(frozen, pkg.ID)
	if err != nil {
		t.Fatal(err)
	}
	refs, err := snapshotPackageReferences(root, locale, frozen)
	if err != nil {
		t.Fatal(err)
	}
	snapshot.ContentPackage.AuthorityReferences = append(refs, membership)
	if err := checkSnapshotPackageBinding(root, current, snapshot, false); err == nil {
		t.Fatal("fixture must fail strict binding in the current representation")
	}

	bound := map[GlossaryArchiveReference]bool{}
	prepare := func(s *QualityCheckSnapshotManifest) (*historicalMembershipReviewers, error) {
		h := &historicalMembershipReviewers{root: root, locale: locale, catalog: current, snapshot: s,
			bind: func(path, sha string) ([]byte, error) {
				ref := GlossaryArchiveReference{Path: path, SHA256: sha}
				data, err := readCompatibilityReference(root, ref)
				if err == nil {
					bound[ref] = true
				}
				return data, err
			},
		}
		return h, h.prepare()
	}
	h, err := prepare(snapshot)
	if err != nil {
		t.Fatal("historical Reviewer membership with verified representation", err)
	}
	first, second := h.members[snapshot.Units[0].UnitID], h.members[snapshot.Units[1].UnitID]
	if len(h.members) != 2 || first == nil || second == nil || first == second ||
		h.members[current.TranslationScope[1]] != nil || frozen.TranslationPackages[0].Membership != nil {
		t.Fatal("historical member projection changed its owner or the frozen resolver result")
	}
	for _, ref := range []GlossaryArchiveReference{receipt, plan.Receipt.Options.HistoricalDocuments, plan.Receipt.Units[0].Validation, membership} {
		if !bound[ref] {
			t.Errorf("historical dependency missing: %s", ref.Path)
		}
	}
	bad := *snapshot
	binding := *snapshot.ContentPackage
	binding.AuthorityReferences = refs
	bad.ContentPackage = &binding
	if _, err := prepare(&bad); err == nil || !strings.Contains(err.Error(), "membership authority not frozen") {
		t.Fatal("missing frozen membership declaration did not fail closed", err)
	}
	for _, name := range []string{"missing", "tampered"} {
		t.Run(name, func(t *testing.T) {
			defer writeSnapshotSource(t, root, receipt.Path, receiptBytes)
			if name == "missing" {
				removeComposedFixture(t, filepath.Join(root, receipt.Path))
			} else {
				writeSnapshotSource(t, root, receipt.Path, append(bytes.Clone(receiptBytes), '\n'))
			}
			if h, err := prepare(snapshot); err == nil || h.members != nil {
				t.Fatal("invalid applied receipt authorized historical members", err)
			}
		})
	}
}

func readComposedFixtureJSON(t *testing.T, root, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

func alterComposedChild(t *testing.T, root string, edit func(*QualityCheckFinalization)) {
	t.Helper()
	path := "data/quality-check-snapshots/zh-CN/sibling-qc-002/finalization.json"
	var f QualityCheckFinalization
	readComposedFixtureJSON(t, root, path, &f)
	edit(&f)
	writeSnapshotSource(t, root, path, mustJSON(f))
}

func removeComposedFixture(t *testing.T, path string) {
	t.Helper()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
}
