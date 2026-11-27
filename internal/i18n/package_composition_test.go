package i18n

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func finalizedCompositionFixture(t *testing.T) (string, *Catalog, []TranslationFinalizationInput) {
	t.Helper()
	root, c, ids := futureContentFixture(t)
	checkpointGenerate(t, root, c, ids)
	old := c.TranslationPackages[0]
	old.AuthoritySHA256 = sum([]byte("original-source-registry"))
	a, b := old, old
	a.Units = append([]AdaptedTranslationUnit{}, old.Units[:2]...)
	b.ID = "separate-source-adoption"
	b.AuthoritySHA256 = sum([]byte("adopted-source-registry"))
	b.Units = append([]AdaptedTranslationUnit{}, old.Units[2:]...)
	c.TranslationPackages = []TranslationPackageDescriptor{a, b}
	inputs := []TranslationFinalizationInput{}
	for i, d := range c.TranslationPackages {
		if err := c.UseTranslationPackage(d.ID); err != nil {
			t.Fatal(err)
		}
		snapshot := fmt.Sprintf("composition-predecessor-%d", i+1)
		futureSnapshot(t, root, c, snapshot)
		for _, u := range d.Units {
			futureRecord(t, root, c, snapshot, "", "A", "", []string{u.Unit.ID})
		}
		_, path, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: snapshot})
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		inputs = append(inputs, TranslationFinalizationInput{Package: d.ID, PackageAuthority: d.AuthoritySHA256, Finalization: GlossaryArchiveReference{Path: path, SHA256: sum(data)}})
	}
	c.HistoricalTranslationPackages = append([]TranslationPackageDescriptor{}, c.TranslationPackages...)
	old.AuthoritySHA256 = sum([]byte("unified-membership-successor"))
	c.TranslationPackages = []TranslationPackageDescriptor{old}
	if err := c.UseTranslationPackage(old.ID); err != nil {
		t.Fatal(err)
	}
	return root, c, inputs
}

func cloneCompositionFixture(t *testing.T, root string) string {
	t.Helper()
	out := t.TempDir()
	if err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(out, rel), 0700)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(out, rel), b, 0600)
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestFinalizedPackageComposition(t *testing.T) {
	root, c, inputs := finalizedCompositionFixture(t)
	proof, files, err := ComposeFinalizedTranslationPackage(root, c, "zh-CN", inputs)
	if err != nil || len(files) != 3 || len(proof.Units) != 3 {
		t.Fatal("valid disjoint finalized histories", err)
	}
	again, _, err := ComposeFinalizedTranslationPackage(root, c, "zh-CN", inputs)
	if err != nil || !reflect.DeepEqual(proof, again) {
		t.Fatal("deterministic proof", err)
	}
	for _, a := range proof.Assessments {
		if !a.Ready() {
			t.Fatal("not current")
		}
	}
	// Composition emits no new Snapshot, A, finalization or checkpoint.
	entries, err := os.ReadDir(filepath.Join(root, "data/quality-check-snapshots/zh-CN"))
	if err != nil || len(entries) != 2 {
		t.Fatal("composition changed historical reviews", err)
	}
	tests := []struct {
		name   string
		mutate func(*testing.T, string, *Catalog, []TranslationFinalizationInput)
	}{
		{"missing-finalization", func(t *testing.T, r string, c *Catalog, in []TranslationFinalizationInput) {
			if err := os.Remove(filepath.Join(r, in[1].Finalization.Path)); err != nil {
				t.Fatal(err)
			}
		}},
		{"wrong-sha", func(t *testing.T, r string, c *Catalog, in []TranslationFinalizationInput) {
			in[1].Finalization.SHA256 = strings.Repeat("a", 64)
		}},
		{"wrong-descriptor", func(t *testing.T, r string, c *Catalog, in []TranslationFinalizationInput) {
			in[1].PackageAuthority = strings.Repeat("b", 64)
		}},
		{"duplicate-predecessor", func(t *testing.T, r string, c *Catalog, in []TranslationFinalizationInput) { in[1] = in[0] }},
		{"coverage-gap", func(t *testing.T, r string, c *Catalog, in []TranslationFinalizationInput) {
			d := c.TranslationPackages[0]
			u := d.Units[0]
			u.Unit.ID = "new-not-reviewed"
			u.StableIndex = 4
			d.Units = append(d.Units, u)
			c.TranslationPackages = []TranslationPackageDescriptor{d}
			c.Adapted = append(c.Adapted, u)
			c.TranslationScope = append(c.TranslationScope, u.Unit.ID)
		}},
		{"extra-unit", func(t *testing.T, r string, c *Catalog, in []TranslationFinalizationInput) {
			d := c.TranslationPackages[0]
			d.Units = d.Units[:2]
			c.TranslationPackages = []TranslationPackageDescriptor{d}
			c.TranslationScope = c.TranslationScope[:2]
		}},
		{"stale-source", func(t *testing.T, r string, c *Catalog, in []TranslationFinalizationInput) {
			p := c.Adapted[0].Unit.SourcePath
			data, _ := os.ReadFile(filepath.Join(r, p))
			writeSnapshotSource(t, r, p, append(data, ' '))
		}},
		{"candidate-drift", func(t *testing.T, r string, c *Catalog, in []TranslationFinalizationInput) {
			p := proof.Units[0].CandidatePath
			data, _ := os.ReadFile(filepath.Join(r, p))
			writeSnapshotSource(t, r, p, append(data, ' '))
		}},
		{"validation-drift", func(t *testing.T, r string, c *Catalog, in []TranslationFinalizationInput) {
			p := proof.Units[0].ValidationPath
			data, _ := os.ReadFile(filepath.Join(r, p))
			writeSnapshotSource(t, r, p, append(data, ' '))
		}},
		{"incompatible-current-glossary", func(t *testing.T, r string, c *Catalog, in []TranslationFinalizationInput) {
			writeSnapshotSource(t, r, "locales/zh-CN/glossary.yaml", []byte("locale: zh-CN\nterms: []\n"))
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := cloneCompositionFixture(t, root)
			copy := *c
			in := append([]TranslationFinalizationInput{}, inputs...)
			copy.Adapted = append([]AdaptedTranslationUnit{}, c.Adapted...)
			copy.TranslationScope = append([]string{}, c.TranslationScope...)
			tc.mutate(t, r, &copy, in)
			if _, _, err := ComposeFinalizedTranslationPackage(r, &copy, "zh-CN", in); err == nil {
				t.Fatal("invalid composition authorized")
			}
		})
	}
}

func TestHistoricalPackageSelectionAfterMembershipSuccessor(t *testing.T) {
	root, c, inputs := finalizedCompositionFixture(t)
	for _, in := range inputs {
		data, _ := os.ReadFile(filepath.Join(root, in.Finalization.Path))
		var f QualityCheckFinalization
		if err := json.Unmarshal(data, &f); err != nil {
			t.Fatal(err)
		}
		inventory := *c
		inventory.TranslationScope = nil
		h, registered, err := SelectFinalizedTranslationPackage(root, &inventory, "zh-CN", f.SnapshotID)
		if err != nil || !registered || len(h.TranslationScope) != len(f.Units) {
			t.Fatal("historical complete scope selection", err)
		}
		if _, err := ReadHistoricalTranslationIntegrity(root, h, "zh-CN", f.SnapshotID); err != nil {
			t.Fatal(err)
		}
		if _, registered, err := SelectFinalizedTranslationPackage(root, h, "zh-CN", f.SnapshotID); err != nil || !registered {
			t.Fatal("nested historical reader duplicated exact descriptor", err)
		}
	}
	if err := c.UseTranslationPackage(inputs[1].Package); err == nil {
		t.Fatal("historical identity scheduled")
	}
}

func TestFinalizedPackageCompositionSameUnitLegacyProvenanceOwner(t *testing.T) {
	root, old, options, _, snapshot := sameUnitLegacyFixture(t)
	_, oldAuthority, oldScope, _, err := translationAuthorizationScope(old)
	if err != nil {
		t.Fatal(err)
	}
	historical := old.TranslationPackages[0]
	historical.AuthoritySHA256 = oldAuthority
	_, extra, ids := futureContentFixtureSize(t, 51)
	sibling := TranslationPackageDescriptor{
		ID: "additional-pages", AuthoritySHA256: sum([]byte("additional pages")),
		Units: extra.TranslationPackages[0].Units[1:],
	}
	for i := range sibling.Units {
		u := &sibling.Units[i]
		u.WorkingSet = "composition-additional-pages"
		u.WorkingSetLimit = DefaultQualityCheckBatchLimit
		writeSnapshotSource(t, root, u.Unit.SourcePath, u.Unit.Source)
	}
	siblingCatalog := &Catalog{Adapted: append([]AdaptedTranslationUnit(nil), historical.Units...)}
	if err := siblingCatalog.RegisterTranslationPackage(sibling); err != nil {
		t.Fatal(err)
	}
	if err := siblingCatalog.UseTranslationPackage(sibling.ID); err != nil {
		t.Fatal(err)
	}
	const siblingSnapshot = "composition-additional-pages"
	checkpointGenerate(t, root, siblingCatalog, ids[1:])
	futureSnapshot(t, root, siblingCatalog, siblingSnapshot)
	futureRecord(t, root, siblingCatalog, siblingSnapshot, "", "A", "", ids[1:])
	_, siblingPath, err := FinalizeQualityCheck(root, siblingCatalog, QualityCheckFinalizeOptions{Locale: options.Locale, SnapshotID: siblingSnapshot})
	if err != nil {
		t.Fatal(err)
	}

	current := &Catalog{HistoricalTranslationPackages: []TranslationPackageDescriptor{historical, sibling}}
	pkg := TranslationPackageDescriptor{
		ID: historical.ID, AuthoritySHA256: sum([]byte("composed package")),
		Units: append([]AdaptedTranslationUnit{historical.Units[0]}, sibling.Units...),
		Membership: &TranslationPackageMembership{
			Predecessors: []TranslationPackagePredecessor{{historical.ID, oldAuthority}, {sibling.ID, sibling.AuthoritySHA256}},
		},
	}
	if err := current.RegisterTranslationPackage(pkg); err != nil {
		t.Fatal(err)
	}
	if err := current.UseTranslationPackage(pkg.ID); err != nil {
		t.Fatal(err)
	}
	plan, err := PrepareLegacyGenerationProvenance(root, current, options, false, "")
	if err != nil {
		t.Fatal(err)
	}
	memberCatalog, err := HistoricalTranslationPackageCatalog(current, historical.ID, oldAuthority)
	if err != nil {
		t.Fatal(err)
	}
	memberPlan, err := PrepareLegacyGenerationProvenance(root, memberCatalog, options, false, "")
	if err != nil || memberPlan.PlannedPath == plan.PlannedPath {
		t.Fatal("fixture must distinguish current package and historical member receipt identities", err)
	}
	// Only the current package receipt exists in the disposable repository.
	receipt := append(mustJSON(plan.PlannedReceipt), '\n')
	writeSnapshotSource(t, root, plan.PlannedPath, receipt)

	oldPath := "data/quality-check-snapshots/" + options.Locale + "/" + snapshot + "/finalization.json"
	oldFinalization := mustReadAuthorizationFixture(t, root, oldPath)
	inputs := []TranslationFinalizationInput{
		{historical.ID, oldAuthority, GlossaryArchiveReference{oldPath, sum(oldFinalization)}},
		{sibling.ID, sibling.AuthoritySHA256, GlossaryArchiveReference{siblingPath, sum(mustReadAuthorizationFixture(t, root, siblingPath))}},
	}
	t.Run("current-package-receipt", func(t *testing.T) {
		proof, files, err := ComposeFinalizedTranslationPackage(root, current, options.Locale, inputs)
		if err != nil {
			t.Fatal(err)
		}
		if len(proof.Units) != 51 || len(files) != 51 || proof.PackageAuthority != pkg.AuthoritySHA256 || current.sameUnitProvenanceCatalog != nil {
			t.Fatal("composition must return the complete current package and leave its Catalog unchanged")
		}
		member := proof.Assessments[0]
		if member.PackageAuthoritySHA != oldAuthority || member.ScopeIdentity != oldScope || member.Compatible != 1 || proof.Assessments[1].Compatible != 50 {
			t.Fatal("current receipt changed the historical member's assessment scope")
		}
		var original QualityCheckFinalization
		if err := json.Unmarshal(oldFinalization, &original); err != nil {
			t.Fatal(err)
		}
		if original.Units[0].Rating != "A" || original.Units[0].SourceSnapshotID != options.PreviousSnapshotID || !reflect.DeepEqual(member.Historical.Finalization, original) || !reflect.DeepEqual(proof.Units[0], original.Units[0].Snapshot) {
			t.Fatal("composition must retain the original independent A, Snapshot, candidate and validation")
		}
		if _, err := os.Lstat(filepath.Join(root, memberPlan.PlannedPath)); !os.IsNotExist(err) {
			t.Fatal("composition created a receipt for the historical projection", err)
		}
	})
	t.Run("missing-receipt", func(t *testing.T) {
		if err := os.Remove(filepath.Join(root, plan.PlannedPath)); err != nil {
			t.Fatal(err)
		}
		defer writeSnapshotSource(t, root, plan.PlannedPath, receipt)
		_, _, err := ComposeFinalizedTranslationPackage(root, current, options.Locale, inputs)
		if err == nil || !strings.Contains(err.Error(), "missing deterministic same-unit legacy authority: path="+plan.PlannedPath) {
			t.Fatal("missing current-package receipt must fail closed", err)
		}
	})
	tampered := append(append([]byte(nil), receipt...), ' ')
	t.Run("tampered-receipt", func(t *testing.T) {
		writeSnapshotSource(t, root, plan.PlannedPath, tampered)
		defer writeSnapshotSource(t, root, plan.PlannedPath, receipt)
		_, _, err := ComposeFinalizedTranslationPackage(root, current, options.Locale, inputs)
		if err == nil || !strings.Contains(err.Error(), "deterministic same-unit legacy authority SHA mismatch: "+plan.PlannedPath) {
			t.Fatal("tampered current-package receipt must fail closed", err)
		}
	})
	t.Run("receipt-drift-after-first-assessment", func(t *testing.T) {
		defer writeSnapshotSource(t, root, plan.PlannedPath, receipt)
		changed := false
		mutating := *current
		mutating.HistoricalTranslationPackages = []TranslationPackageDescriptor{historical, sibling}
		member := &mutating.HistoricalTranslationPackages[1]
		member.Units = append([]AdaptedTranslationUnit(nil), member.Units...)
		m := &member.Units[0]
		m.Adapter = compositionMutationAdapter{futureCardAdapter: m.Adapter.(futureCardAdapter), mutate: func() {
			if !changed {
				writeSnapshotSource(t, root, plan.PlannedPath, tampered)
				changed = true
			}
		}}
		_, _, err := ComposeFinalizedTranslationPackage(root, &mutating, options.Locale, inputs)
		if !changed || err == nil || !strings.Contains(err.Error(), "checkpoint historical evidence missing/changed: "+plan.PlannedPath) {
			t.Fatal("composition must recheck the receipt after processing subsequent predecessors", err)
		}
	})
}

type compositionMutationAdapter struct {
	futureCardAdapter
	mutate func()
}

func (a compositionMutationAdapter) Validate(candidate []byte, g *Glossary) error {
	if err := a.futureCardAdapter.Validate(candidate, g); err != nil {
		return err
	}
	a.mutate()
	return nil
}

func TestFinalizedPackageCompositionRejectsConcurrentHistoryMutation(t *testing.T) {
	root, c, inputs := finalizedCompositionFixture(t)
	p := inputs[0].Finalization.Path
	before, err := os.ReadFile(filepath.Join(root, p))
	if err != nil {
		t.Fatal(err)
	}
	changed := false
	adapter := c.HistoricalTranslationPackages[1].Units[0].Adapter.(futureCardAdapter)
	c.HistoricalTranslationPackages = append([]TranslationPackageDescriptor{}, c.HistoricalTranslationPackages...)
	d := c.HistoricalTranslationPackages[1]
	d.Units = append([]AdaptedTranslationUnit{}, d.Units...)
	d.Units[0].Adapter = compositionMutationAdapter{futureCardAdapter: adapter, mutate: func() { changed = true; writeSnapshotSource(t, root, p, append(append([]byte{}, before...), ' ')) }}
	c.HistoricalTranslationPackages[1] = d
	if _, _, err := ComposeFinalizedTranslationPackage(root, c, "zh-CN", inputs); err == nil {
		t.Fatal("concurrent history mutation authorized")
	}
	if !changed {
		t.Fatal("test did not reach mutation boundary")
	}
}
