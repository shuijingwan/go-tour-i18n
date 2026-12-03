package i18n

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSurfaceAuthorityReaderIsNotCatalogIdentity(t *testing.T) {
	c := &Catalog{}
	before, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	c.SurfaceAuthorityReader = func(string, string, string, bool, *Catalog) (*SurfaceReviewAuthority, error) {
		t.Fatal("identity encoding invoked authority reader")
		return nil, nil
	}
	c.HistoricalContextReader = func(string, string, GlossaryArchiveReference) ([]byte, error) {
		t.Fatal("identity encoding invoked context verifier")
		return nil, nil
	}
	after, err := json.Marshal(c)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("runtime reader changed canonical catalog/source identity", err)
	}
}

func TestSurfaceAuthorityContextTransitionIsHistoricalOnly(t *testing.T) {
	root := t.TempDir()
	write := func(name, value string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("receipt.json", "immutable receipt")
	write("evidence.md", "immutable evidence")
	write("context.json", "baseline context")
	a := &SurfaceReviewAuthority{Locale: "zh-CN", Receipt: GlossaryArchiveReference{Path: "receipt.json", SHA256: sum([]byte("immutable receipt"))}, Evidence: GlossaryArchiveReference{Path: "evidence.md", SHA256: sum([]byte("immutable evidence"))}, Context: []GlossaryArchiveReference{{Path: "context.json", SHA256: sum([]byte("baseline context"))}}}
	c := &Catalog{}
	if err := verifySurfaceAuthorityFiles(root, c, a, false); err != nil {
		t.Fatal(err)
	}
	write("context.json", "expected successor context")
	if err := verifySurfaceAuthorityFiles(root, c, a, false); err == nil {
		t.Fatal("historical context drift accepted without adapter proof")
	}
	sealed, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	a.ReadHistoricalTourCandidate = func(_ string, locale string, ref GlossaryArchiveReference) ([]byte, error) {
		if locale != a.Locale || ref != a.Context[0] {
			t.Fatal("Tour candidate reader received a different frozen context")
		}
		return []byte("baseline context"), nil
	}
	withReader, err := json.Marshal(a)
	if err != nil || !bytes.Equal(withReader, sealed) {
		t.Fatal("historical Tour reader altered the sealed Surface authority", err)
	}
	var stored SurfaceReviewAuthority
	if err := json.Unmarshal(sealed, &stored); err != nil || !reflect.DeepEqual(a.sealed(), &stored) {
		t.Fatal("historical Tour reader changed the authority compared with a stored reopen", err)
	}
	if err := verifySurfaceAuthorityFiles(root, c, a, false); err != nil {
		t.Fatal("receipt-bound historical reader not consumed", err)
	}
	if err := verifySurfaceAuthorityFiles(root, c, a, true); err == nil {
		t.Fatal("current Surface consumed a historical Tour candidate")
	}
	a.ReadHistoricalTourCandidate = func(string, string, GlossaryArchiveReference) ([]byte, error) {
		return []byte("expected successor context"), nil
	}
	if err := verifySurfaceAuthorityFiles(root, c, a, false); err == nil {
		t.Fatal("accepted Tour candidate bytes with the wrong SHA")
	}
	a.ReadHistoricalTourCandidate = nil
	calls := 0
	c.HistoricalContextReader = func(_ string, locale string, ref GlossaryArchiveReference) ([]byte, error) {
		calls++
		if locale != a.Locale || ref != a.Context[0] {
			t.Fatal("adapter received a different frozen context")
		}
		return []byte("baseline context"), nil // Sitecontent tests verify the lifecycle proof.
	}
	if err := verifySurfaceAuthorityFiles(root, c, a, false); err != nil || calls != 1 {
		t.Fatal("historical adapter proof not consumed", err)
	}
	if _, err := resolveSurfaceReopenAuthority(root, c, QualityCheckSurfaceReopenOptions{Locale: a.Locale, Finding: "synthetic finding"}, false); err == nil || err.Error() != "Integrated Surface authority reader required" {
		t.Fatal("context verifier replaced the required independent authority reader", err)
	}
	if err := verifySurfaceAuthorityFiles(root, c, a, true); err == nil || calls != 1 {
		t.Fatal("current reopen consumed a historical transition exception")
	}
	for _, file := range []string{"receipt.json", "evidence.md"} {
		before, _ := os.ReadFile(filepath.Join(root, file))
		write(file, "rewritten immutable evidence")
		if err := verifySurfaceAuthorityFiles(root, c, a, false); err == nil || calls != 1 {
			t.Fatal("immutable evidence drift delegated to context adapter")
		}
		if err := os.WriteFile(filepath.Join(root, file), before, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSurfaceCandidateArtifactLookupIsInventoryWide(t *testing.T) {
	root, c, ids := futureContentFixture(t)
	for _, id := range ids {
		e, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: "zh-CN", Generator: RetranslationGeneratorChatGPT, UnitIDs: []string{id}})
		if err != nil {
			t.Fatal(err)
		}
		b, m, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID})
		if err != nil {
			t.Fatal(err)
		}
		_, files, err := readGenerationBundle(b)
		if err != nil {
			t.Fatal(err)
		}
		futureImport(t, root, c, b, map[string][]byte{id: files["formal/inputs/"+filepath.Base(m.ExpectedOutputs[0].BundlePath)]})
		if result, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: "zh-CN", BatchID: e.BatchID}); err != nil || result.ValidationPassed != 1 {
			t.Fatal(result, err)
		}
	}
	snapshot := futureSnapshot(t, root, c, "surface-artifacts")
	artifact := SurfaceCandidateArtifact{SnapshotID: snapshot.SnapshotID, Unit: snapshot.Units[2]}
	if err := c.UseTranslationUnitScope(ids[:1]); err != nil {
		t.Fatal(err)
	}
	if err := ValidateSurfaceCandidateArtifact(root, c, "zh-CN", artifact); err != nil {
		t.Fatal("selected scheduling scope hid integrated inventory", err)
	}
	if len(c.TranslationScope) != 1 || c.TranslationScope[0] != ids[0] {
		t.Fatal("read-only artifact lookup changed selected scope")
	}
	// This identity lookup does not authorize a partial lifecycle Snapshot/QC.
	if _, err := readQualityCheckSnapshotForReview(root, "zh-CN", snapshot.SnapshotID, c); err == nil {
		t.Fatal("artifact lookup weakened complete lifecycle scope")
	}
	artifact.Unit.UnitID = ids[0]
	if err := ValidateSurfaceCandidateArtifact(root, c, "zh-CN", artifact); err == nil {
		t.Fatal("claimed ID overrode exact source mapping")
	}
}

func TestReviewedSurfaceArtifactUsesCompositionOwner(t *testing.T) {
	root, current, snapshot, plan, _, _ := authorizationMachineFixtureSize(t, 51, 49)
	const locale = "zh-CN"
	resolve := current.ReplacementResolver
	frozenRef := plan.Receipt.Options.HistoricalDocuments
	resolution, err := resolve(root, current, frozenRef)
	if err != nil {
		t.Fatal(err)
	}
	full := current.TranslationPackages[0]
	learn := TranslationPackageDescriptor{ID: full.ID, AuthoritySHA256: sum([]byte("49 Page predecessor")), Units: full.Units[:49]}
	docs := TranslationPackageDescriptor{
		ID: "docs-entry-v1", AuthoritySHA256: sum([]byte("2 Page predecessor")),
		Units: append([]AdaptedTranslationUnit(nil), resolution.HistoricalCatalog.TranslationPackages[0].Units[49:]...),
	}
	for i := range docs.Units {
		docs.Units[i].StableIndex = i + 1
	}
	full.Membership = &TranslationPackageMembership{Predecessors: []TranslationPackagePredecessor{{learn.ID, learn.AuthoritySHA256}, {docs.ID, docs.AuthoritySHA256}}}
	current.TranslationPackages = []TranslationPackageDescriptor{full}
	current.HistoricalTranslationPackages = []TranslationPackageDescriptor{learn, docs}
	current.ReplacementResolver = func(root string, c *Catalog, ref GlossaryArchiveReference) (*TranslationUnitReplacementResolution, error) {
		r, err := resolve(root, c, ref)
		if err == nil {
			historical := *r.HistoricalCatalog
			historical.HistoricalTranslationPackages = []TranslationPackageDescriptor{docs}
			r.HistoricalCatalog, r.ExactImpact = &historical, true
		}
		return r, err
	}
	projected := *current
	projected.sameUnitProvenanceCatalog = current
	frozen, err := replacementResolution(root, &projected, &TranslationUnitReplacementContext{HistoricalDocuments: frozenRef})
	if err != nil || frozen.HistoricalCatalog.sameUnitProvenanceCatalog != current || resolution.HistoricalCatalog.sameUnitProvenanceCatalog != nil {
		t.Fatal("frozen replacement projection lost the current owner or changed the original Catalog", err)
	}
	// The integrated receipt points to the original local 2 Page Snapshot,
	// while the applied representation evidence binds the merged 51 Pages.
	legacy := *snapshot
	legacy.SnapshotID = "docs-entry-v1-qc-002"
	legacy.ContentPackage = nil
	legacy.Units = append([]QualityCheckSnapshotUnit(nil), snapshot.Units[49:]...)
	legacy.UnitCount = len(legacy.Units)
	legacy.PageCount = legacy.UnitCount
	for i := range legacy.Units {
		legacy.Units[i].Index = i + 1
	}
	writeSnapshotSource(t, root, qualityCheckSnapshotManifestPath("", locale, legacy.SnapshotID), mustJSON(legacy))
	artifact := SurfaceCandidateArtifact{SnapshotID: legacy.SnapshotID, Unit: legacy.Units[0]}
	check := func(c *Catalog, a SurfaceCandidateArtifact) error {
		return ValidateReviewedSurfaceCandidateArtifacts(root, c, locale, []SurfaceCandidateArtifact{a})
	}
	for _, predecessor := range []TranslationPackageDescriptor{learn, docs} {
		t.Run(predecessor.ID, func(t *testing.T) {
			history, err := HistoricalTranslationPackageCatalog(current, predecessor.ID, predecessor.AuthoritySHA256)
			if err != nil {
				t.Fatal(err)
			}
			if len(history.TranslationScope) != len(predecessor.Units) || len(current.TranslationScope) != 51 {
				t.Fatal("incorrect historical or current fixture scope")
			}
			want := "Surface artifact successor requires its explicit current package"
			if predecessor.ID == docs.ID {
				want = "exact source mapping requires one TranslationUnit"
			}
			if err := check(history, artifact); err == nil || !strings.Contains(err.Error(), want) {
				t.Fatal("missing current owner did not fail closed", err)
			}
			history.sameUnitProvenanceCatalog = current
			if err := check(history, artifact); err != nil {
				t.Fatal("full current package could not prove the original reviewed artifact", err)
			}
			if history.TranslationPackages[0].ID != predecessor.ID || history.TranslationPackages[0].AuthoritySHA256 != predecessor.AuthoritySHA256 {
				t.Fatal("the historical descriptor changed")
			}
			unchanged := SurfaceCandidateArtifact{SnapshotID: snapshot.SnapshotID, Unit: snapshot.Units[0]}
			if err := check(history, unchanged); err != nil {
				t.Fatal("unchanged artifact no longer uses historical evidence", err)
			}
		})
	}

	historical, err := HistoricalTranslationPackageCatalog(current, learn.ID, learn.AuthoritySHA256)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		want string
		edit func(*Catalog, *SurfaceCandidateArtifact)
	}{
		{"wrong-authority", "replacement package/registry mapping is not unique", func(c *Catalog, _ *SurfaceCandidateArtifact) {
			c.TranslationPackages[0].AuthoritySHA256 = sum([]byte("wrong authority"))
		}},
		{"partial-scope", "requires its explicit current package", func(c *Catalog, _ *SurfaceCandidateArtifact) {
			c.TranslationScope = c.TranslationScope[:49]
		}},
		{"wrong-source-sha", "exact source mapping requires one TranslationUnit", func(_ *Catalog, a *SurfaceCandidateArtifact) {
			a.Unit.SourceSHA256 = strings.Repeat("0", 64)
		}},
		{"tampered-attempt", "differs from reviewed Snapshot", func(_ *Catalog, a *SurfaceCandidateArtifact) {
			a.Unit.Attempt++
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			owner, member, bad := *current, *historical, artifact
			owner.TranslationPackages = []TranslationPackageDescriptor{full}
			tc.edit(&owner, &bad)
			if tc.name == "partial-scope" {
				// A matching historical ID must not hide a partial successor scope.
				member = *resolution.HistoricalCatalog
			}
			member.sameUnitProvenanceCatalog = &owner
			if err := check(&member, bad); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatal("invalid reviewed artifact or owner did not hit its gate", err)
			}
		})
	}
}

func TestSurfaceReopenHistoricalArtifactRepresentationSuccessor(t *testing.T) {
	const locale, snapshotID = "zh-CN", "reviewed-before-successor"
	root, current, _, legacy, legacyRef, _ := authorizationMachineFixtureSize(t, 3, 2)
	machineOptions := legacy.Receipt.Options
	resolution, err := current.ReplacementResolver(root, current, machineOptions.HistoricalDocuments)
	if err != nil {
		t.Fatal(err)
	}
	old := resolution.HistoricalCatalog
	// Bind the fixture's applied edge to an explicit reviewed package Snapshot.
	receiptPath := filepath.Join(root, filepath.FromSlash(legacyRef.Path))
	if err := os.Rename(filepath.Dir(receiptPath), filepath.Join(t.TempDir(), "legacy-receipt")); err != nil {
		t.Fatal(err)
	}
	s, _, err := CreateQualityCheckCandidateSnapshot(root, old, QualityCheckSnapshotOptions{
		Locale: locale, SnapshotID: snapshotID, ContentPackage: machineOptions.Package,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range s.Units {
		futureRecord(t, root, old, snapshotID, "", "A", "", []string{u.UnitID})
	}
	if _, _, err := FinalizeQualityCheck(root, old, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: snapshotID}); err != nil {
		t.Fatal(err)
	}
	manifest, err := successorReference(root, qualityCheckSnapshotManifestPath("", locale, snapshotID))
	if err != nil {
		t.Fatal(err)
	}
	machineOptions.PreviousSnapshotID, machineOptions.SnapshotSHA256, machineOptions.Apply = snapshotID, manifest.SHA256, true
	plan, err := ReconcileTranslationUnitRepresentations(root, current, machineOptions)
	if err != nil || !plan.Applied || len(plan.Receipt.Units) != 1 {
		t.Fatalf("expected one applied representation successor: %+v, %v", plan, err)
	}
	a, options := aggregateSurfaceAuthorityFixture(t, root, old, snapshotID)
	a.Findings, options.Findings, options.UnitIDs = a.Findings[2:], options.Findings[2:], options.UnitIDs[2:]
	artifact := a.Findings[0].Artifacts[0]
	edge := plan.Receipt.Units[0].Replacement
	if artifact.Unit.UnitID != edge.OldUnitID || current.TranslationScope[2] != edge.CurrentUnitID || edge.OldUnitID == edge.CurrentUnitID {
		t.Fatal("fixture did not select the reviewed Unit with a changed representation")
	}
	// Use the same artifact validators as the Integrated Surface reader.
	current.SurfaceAuthorityReader = func(root, locale, _ string, active bool, inventory *Catalog) (*SurfaceReviewAuthority, error) {
		validate := ValidateReviewedSurfaceCandidateArtifacts
		if active {
			validate = ValidateSurfaceCandidateArtifacts
		}
		if err := validate(root, inventory, locale, a.Findings[0].Artifacts); err != nil {
			return nil, err
		}
		return a, nil
	}
	reject := func(t *testing.T, active bool, want string) {
		t.Helper()
		if _, err := resolveSurfaceReopenAuthority(root, current, options, active); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("expected %q, got %v", want, err)
		}
	}
	t.Run("historical-preserves-reviewed-id", func(t *testing.T) {
		got, err := resolveSurfaceReopenAuthority(root, current, options, false)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got.catalog.TranslationScope, s.ContentPackage.UnitIDs) ||
			!reflect.DeepEqual(got.unitFindings, map[string]string{edge.OldUnitID: a.Findings[0].Finding}) {
			t.Fatal("reopen did not preserve original Snapshot scope and exact affected Unit")
		}
	})
	t.Run("current-rejects-historical-id", func(t *testing.T) {
		reject(t, true, "Surface artifact UnitID differs from exact source mapping")
	})
	for _, tc := range []struct {
		name, want string
		edit       func(*QualityCheckSnapshotUnit)
	}{
		{"unapproved-artifact-id", "differs from reviewed Snapshot", func(u *QualityCheckSnapshotUnit) { u.UnitID = "unapproved-id" }},
		{"wrong-source-sha", "exact source mapping requires one TranslationUnit, got 0", func(u *QualityCheckSnapshotUnit) { u.SourceSHA256 = sum([]byte("wrong source")) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() { a.Findings[0].Artifacts[0] = artifact }()
			tc.edit(&a.Findings[0].Artifacts[0].Unit)
			reject(t, false, tc.want)
		})
	}
	t.Run("rechecks-original-snapshot-artifact", func(t *testing.T) {
		reader := current.SurfaceAuthorityReader
		t.Cleanup(func() {
			current.SurfaceAuthorityReader = reader
			a.Findings[0].Artifacts[0] = artifact
		})
		current.SurfaceAuthorityReader = func(root, locale, reviewID string, active bool, inventory *Catalog) (*SurfaceReviewAuthority, error) {
			proof, err := reader(root, locale, reviewID, active, inventory)
			if err == nil {
				proof.Findings[0].Artifacts[0].Unit.Attempt++
			}
			return proof, err
		}
		reject(t, false, "differs from reviewed Snapshot")
	})
	t.Run("ambiguous-source-mapping", func(t *testing.T) {
		adapted := current.Adapted
		t.Cleanup(func() { current.Adapted = adapted })
		current.Adapted = append(append([]AdaptedTranslationUnit(nil), adapted...), adapted[2])
		reject(t, false, "exact source mapping requires one TranslationUnit, got 2")
	})
	t.Run("unapproved-current-successor", func(t *testing.T) {
		adapted := current.Adapted
		t.Cleanup(func() { current.Adapted = adapted })
		current.Adapted = append([]AdaptedTranslationUnit(nil), adapted...)
		current.Adapted[2].Unit.ID = sum([]byte("unapproved successor"))
		reject(t, false, "Surface artifact successor requires its explicit current package")
	})
	t.Run("missing-successor-authority", func(t *testing.T) {
		held := filepath.Join(t.TempDir(), "reconciliation")
		if err := os.Rename(filepath.Dir(receiptPath), held); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.Rename(held, filepath.Dir(receiptPath)); err != nil {
				t.Error(err)
			}
		})
		reject(t, false, "frozen Snapshot inventory lacks applied representation authority")
	})
}
