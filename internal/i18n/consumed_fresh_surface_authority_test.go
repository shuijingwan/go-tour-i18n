package i18n

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func consumedFreshContractFixture() (*consumedFreshPrepared, *QualityCheckSnapshotManifest) {
	p := &consumedFreshAuthorityReceipt{
		Schema: consumedFreshSchema, Locale: consumedFreshLocale, BatchID: consumedFreshBatch,
		InitialBundleSHA256: consumedFreshBundle, ArchivedAuthority: consumedFreshOldAuthority, CurrentAuthority: consumedFreshNewAuthority,
		Archives: make([]GlossaryArchiveReference, 38), ReviewerOrigins: make([]GlossaryArchiveReference, 6),
		Package: QualityCheckSnapshotPackage{ID: consumedFreshPackage, AuthoritySHA256: sum([]byte("package")), ScopeIdentitySHA256: sum([]byte("scope"))},
	}
	for i := 1; i <= 51; i++ {
		p.Package.UnitIDs = append(p.Package.UnitIDs, fmt.Sprintf("unit-%d", i))
	}
	s := &QualityCheckSnapshotManifest{Locale: p.Locale, ContentPackage: &p.Package}
	for i, id := range p.Package.UnitIDs {
		row := QualityCheckSnapshotUnit{UnitID: id, UnitKind: UnitKindPage, SelectedBatchID: "unrelated", Attempt: 1}
		if i < 11 {
			row.SelectedBatchID = consumedFreshBatch
			p.Units = append(p.Units, consumedFreshUnitProof{Selection: row})
		}
		row.Index = i + 1
		s.Units = append(s.Units, row)
	}
	return &consumedFreshPrepared{proof: p, check: func() error { return nil }}, s
}

// Install the exact consumed Surface context without borrowing the real
// Snapshot's Unit selections. The fixture still owns its synthetic QC scope.
func installConsumedFreshCoverageFixture(t *testing.T, root string, p *consumedFreshAuthorityReceipt) (consumedFreshAuthorityReceipt, GlossaryArchiveReference, GlossaryArchiveReference) {
	t.Helper()
	repo := repoRoot(t)
	actual, err := readConsumedFreshAuthority(repo, GlossaryArchiveReference{consumedFreshTarget, sum(mustReadAuthorizationFixture(t, repo, consumedFreshTarget))})
	if err != nil {
		t.Fatal(err)
	}
	var reopen QualityCheckSurfaceReopen
	if err := json.Unmarshal(mustReadAuthorizationFixture(t, repo, actual.Reopen.Path), &reopen); err != nil || reopen.IntegratedAuthority == nil {
		t.Fatal("missing original archived Surface authority", err)
	}
	var coverage GlossaryArchiveReference
	for _, ref := range reopen.IntegratedAuthority.Context {
		if ref.Path == "locales/"+p.Locale+"/content-scope.json" {
			coverage = ref
		}
	}
	if coverage.Path == "" {
		t.Fatal("original Surface has no coverage context")
	}
	copyRef := func(ref GlossaryArchiveReference) {
		t.Helper()
		b := mustReadAuthorizationFixture(t, repo, ref.Path)
		if sum(b) != ref.SHA256 {
			t.Fatal("original archived context evidence changed", ref.Path)
		}
		path := filepath.Join(root, ref.Path)
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatal("archive fixture would overwrite an existing input", ref.Path, err)
		}
		writeSnapshotSource(t, root, ref.Path, b)
		t.Cleanup(func() {
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				t.Error(err)
			}
			if ref == actual.Finalization {
				if err := os.Remove(filepath.Dir(path)); err != nil && !os.IsNotExist(err) {
					t.Error(err)
				}
			}
		})
	}
	const initial = consumedFreshBatchPath + "generation-imports/initial-manifest.json"
	const fixtureImport = consumedFreshBatchPath + "generation-imports/fixture-00.json"
	fixtureBytes := mustReadAuthorizationFixture(t, root, fixtureImport)
	if err := os.Remove(filepath.Join(root, fixtureImport)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { writeSnapshotSource(t, root, fixtureImport, fixtureBytes) })
	withCoverage := *p
	withCoverage.Reopen, withCoverage.Surface, withCoverage.Finalization = actual.Reopen, actual.Surface, actual.Finalization
	withCoverage.References = slices.DeleteFunc(slices.Clone(p.References), func(ref GlossaryArchiveReference) bool { return ref.Path == fixtureImport })
	for _, ref := range actual.References {
		if ref.Path == initial {
			copyRef(ref)
			withCoverage.References = append(withCoverage.References, ref)
		}
	}
	withCoverage.References = append(withCoverage.References, coverage)
	archive := GlossaryArchiveReference{importedGenerationArchive(p.Locale, p.InitialBundleSHA256), p.InitialBundleSHA256}
	withCoverage.Archives = slices.Clone(p.Archives)
	withCoverage.Archives[0] = archive
	for _, ref := range []GlossaryArchiveReference{actual.Reopen, actual.Surface, actual.Finalization, reopen.IntegratedAuthority.Evidence, archive} {
		copyRef(ref)
	}
	writeSnapshotSource(t, root, coverage.Path, []byte("successor coverage"))
	return withCoverage, coverage, archive
}

func TestConsumedFreshHistoricalSurfaceContextOwnership(t *testing.T) {
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	p, err := readConsumedFreshAuthority(repo, GlossaryArchiveReference{Path: consumedFreshTarget, SHA256: sum(mustReadAuthorizationFixture(t, repo, consumedFreshTarget))})
	if err != nil {
		t.Fatal(err)
	}
	var reopen QualityCheckSurfaceReopen
	if err := json.Unmarshal(mustReadAuthorizationFixture(t, repo, p.Reopen.Path), &reopen); err != nil {
		t.Fatal(err)
	}
	archive := GlossaryArchiveReference{Path: importedGenerationArchive(p.Locale, p.InitialBundleSHA256), SHA256: p.InitialBundleSHA256}
	importPath := consumedFreshBatchPath + "generation-imports/initial-manifest.json"
	root := t.TempDir()
	copyRef := func(path string) {
		t.Helper()
		writeSnapshotSource(t, root, path, mustReadAuthorizationFixture(t, repo, path))
	}
	for _, path := range []string{p.Reopen.Path, p.Surface.Path, p.Finalization.Path, reopen.IntegratedAuthority.Evidence.Path, archive.Path, importPath} {
		copyRef(path)
	}
	c := &Catalog{SurfaceAuthorityReader: func(string, string, string, bool, *Catalog) (*SurfaceReviewAuthority, error) {
		t.Fatal("archive context must not reconstruct finding authority")
		return nil, nil
	}, HistoricalContextReader: func(string, string, GlossaryArchiveReference) ([]byte, error) {
		t.Fatal("archive context must not reconstruct Activation")
		return nil, nil
	}}
	paths := []string{"locales/zh-CN/content-scope.json", "locales/zh-CN/candidates/moretypes-1.article", "locales/zh-CN/candidates/welcome-1.article"}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			var target GlossaryArchiveReference
			for _, r := range reopen.IntegratedAuthority.Context {
				if r.Path == path {
					target = r
				}
			}
			if target.Path == "" {
				t.Fatal("missing exact original context")
			}
			for _, version := range []string{"first successor", "second successor"} {
				writeSnapshotSource(t, root, path, []byte(version))
				b, err := readConsumedFreshReference(root, c, p, target)
				if err != nil || sum(b) != target.SHA256 {
					t.Fatal("archive context", err)
				}
			}
			wrong := *p
			wrong.HistoricalReferences = append(append([]GlossaryArchiveReference(nil), p.HistoricalReferences...), target)
			if _, err := readConsumedFreshReference(root, c, &wrong, target); err == nil {
				t.Fatal("immutable history accepted via archive context")
			}
			wrong = *p
			wrong.Surface.SHA256 = sum([]byte("foreign receipt"))
			if _, err := readConsumedFreshReference(root, c, &wrong, target); err == nil {
				t.Fatal("foreign Surface accepted")
			}
			bad := target
			bad.SHA256 = sum([]byte("wrong SHA"))
			wrong = *p
			wrong.References = append(append([]GlossaryArchiveReference(nil), p.References...), bad)
			if _, err := readConsumedFreshReference(root, c, &wrong, bad); err == nil {
				t.Fatal("unbound context accepted")
			}
			for _, dep := range []string{p.Reopen.Path, p.Surface.Path, p.Finalization.Path, reopen.IntegratedAuthority.Evidence.Path, archive.Path, importPath} {
				original := mustReadAuthorizationFixture(t, root, dep)
				writeSnapshotSource(t, root, dep, []byte("tampered"))
				if _, err := readConsumedFreshReference(root, c, p, target); err == nil {
					t.Fatal("tampered immutable dependency accepted", dep)
				}
				writeSnapshotSource(t, root, dep, original)
			}
			if err := os.Remove(filepath.Join(root, path)); err != nil {
				t.Fatal(err)
			}
			if _, err := readConsumedFreshReference(root, c, p, target); err == nil {
				t.Fatal("missing physical context accepted")
			}
		})
	}
}

func TestConsumedFreshHistoricalReferenceInventory(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	p, err := readConsumedFreshAuthority(root, GlossaryArchiveReference{Path: consumedFreshTarget, SHA256: sum(mustReadAuthorizationFixture(t, root, consumedFreshTarget))})
	if err != nil {
		t.Fatal(err)
	}
	refs, err := consumedFreshHistoricalReferences(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range refs {
		b, err := readConsumedFreshReference(root, nil, p, r)
		if err != nil || sum(b) != r.SHA256 {
			t.Fatal(r.Path, err)
		}
	}
	t.Logf("EXACT_REFERENCE_COUNT=%d", len(refs))
}

func TestConsumedFreshSurfaceAuthorityCASAndSnapshot(t *testing.T) {
	root := t.TempDir()
	p, snapshot := consumedFreshContractFixture()
	snapshot.SnapshotID = consumedFreshReviewed
	installConsumedFreshReceiptEvidence(t, root, p.proof)
	var o ConsumedFreshSurfaceAuthorityOptions
	plan, err := publishConsumedFreshAuthority(root, p, o)
	if err != nil || plan.Mutation != "none" || plan.Recorded || plan.PriorSHA256 != "absent" {
		t.Fatalf("readonly plan: %+v, %v", plan, err)
	}
	if _, err := os.Stat(filepath.Join(root, plan.Receipt.Path)); !os.IsNotExist(err) {
		t.Fatalf("plan produced a receipt: %v", err)
	}
	o.Record, o.PriorSHA256, o.DependencySHA256 = true, "absent", sum([]byte("stale"))
	if _, err := publishConsumedFreshAuthority(root, p, o); err == nil || !strings.Contains(err.Error(), "CAS conflict") {
		t.Fatalf("stale dependency accepted: %v", err)
	}
	o.DependencySHA256 = plan.DependencySHA256
	record, err := publishConsumedFreshAuthority(root, p, o)
	if err != nil || record.Mutation != "known" || !record.Recorded || record.Receipt != plan.Receipt {
		t.Fatalf("immutable record: %+v, %v", record, err)
	}
	if _, err := publishConsumedFreshAuthority(root, p, o); err == nil || !strings.Contains(err.Error(), "already recorded") {
		t.Fatalf("duplicate record: %v", err)
	}
	snapshot.ConsumedFreshSurfaceAuthority = &plan.Receipt
	if _, err := checkSnapshotConsumedFreshAuthority(root, snapshot, false); err != nil {
		t.Fatal(err)
	}
	snapshot.Units[0].Attempt++
	if _, err := checkSnapshotConsumedFreshAuthority(root, snapshot, false); err == nil {
		t.Fatal("changed final attempt was accepted")
	}
	snapshot.Units[0].Attempt--
	snapshot.Units[0].SelectedBatchID = "unrelated"
	if _, err := checkSnapshotConsumedFreshAuthority(root, snapshot, false); err == nil {
		t.Fatal("partial batch was accepted")
	}
	snapshot.Units[0].SelectedBatchID = consumedFreshBatch
	snapshot.ContentPackage.ID = "wrong-package"
	if _, err := checkSnapshotConsumedFreshAuthority(root, snapshot, false); err == nil {
		t.Fatal("wrong owner was accepted")
	}
	snapshot.ContentPackage.ID = consumedFreshPackage
	snapshot.ConsumedFreshSurfaceAuthority = nil
	if _, err := checkSnapshotConsumedFreshAuthority(root, snapshot, true); err == nil {
		t.Fatal("current imported candidates accepted without their proof")
	}
	snapshot.ConsumedFreshSurfaceAuthority = &plan.Receipt
	if err := os.WriteFile(filepath.Join(root, plan.Receipt.Path), []byte("{}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := checkSnapshotConsumedFreshAuthority(root, snapshot, false); err == nil {
		t.Fatal("changed receipt was accepted")
	}
}

func TestConsumedFreshSurfaceAuthorityInputProjection(t *testing.T) {
	m := &RetranslationBatchManifest{Units: []RetranslationBatchUnit{{UnitID: "fixture"}}}
	inputs := []generationBundleInput{{path: "formal/glossary.yaml", data: []byte("glossary")}}
	got := consumedFreshArchivedInputs(inputs, m)
	if len(got) != 2 || got[0].path != inputs[0].path || string(got[0].data) != "glossary" ||
		got[1].path != "formal/current-source-authority/fixture.txt" || got[1].repositoryPath != "" ||
		string(got[1].data) != consumedFreshOldAuthority+"\n" {
		t.Fatalf("wrong archived comparison inputs: %v", got)
	}
}

func TestConsumedFreshSurfaceAuthoritySelectedOutputContext(t *testing.T) {
	root := t.TempDir()
	p, snapshot := consumedFreshContractFixture()
	latest := &latestRetranslationUnits{selectedByID: map[string]selectedRetranslationUnit{}}
	p.outputs = map[string]protectedTranslation{}
	for _, selected := range snapshot.Units {
		u := &TranslationUnit{ID: selected.UnitID, Kind: UnitKindPage}
		latest.ordered = append(latest.ordered, u)
		choice := selectedRetranslationUnit{batchID: selected.SelectedBatchID}
		if selected.SelectedBatchID == consumedFreshBatch {
			choice.manifest.RevisionFeedbackSource = "surface_review"
			choice.manifest.PreviousSnapshotID = consumedFreshPredecessor
			p.outputs[u.ID] = protectedTranslation{Text: u.ID}
		}
		latest.selectedByID[u.ID] = choice
	}
	outputs, _, err := prepareSnapshotRevisionOutputsWithAuthority(root, nil, consumedFreshLocale, nil, latest, p)
	if err != nil || len(outputs) != 11 {
		t.Fatalf("normal output context ignored the exact proof: %d, %v", len(outputs), err)
	}
	for _, row := range p.proof.Units {
		if outputs[row.Selection.UnitID].Text != row.Selection.UnitID {
			t.Fatalf("wrong protected response decoder: %s", row.Selection.UnitID)
		}
	}
}

func TestConsumedFreshSurfaceAuthorityCurrentness(t *testing.T) {
	root := t.TempDir()
	p, snapshot := consumedFreshContractFixture()
	installConsumedFreshReceiptEvidence(t, root, p.proof)
	require := "fixtures/reviewer-origin-manifest.json"
	observed := []byte("{\"glossary_sha256\":\"frozen\"}\n")
	writeSnapshotSource(t, root, require, observed)
	p.proof.HistoricalReferences = append(p.proof.HistoricalReferences, GlossaryArchiveReference{Path: require, SHA256: sum(observed)})
	implementation := []string{
		"internal/sitecontent/formal_page.go",
		"internal/i18n/candidate_snapshot.go",
		"internal/i18n/generation_import_archive.go",
		"internal/i18n/unlisted_validator.go",
		"go.mod",
		"go.sum",
	}
	for _, path := range implementation {
		data := []byte("original implementation: " + path)
		writeSnapshotSource(t, root, path, data)
		p.proof.References = append(p.proof.References, GlossaryArchiveReference{Path: path, SHA256: sum(data)})
	}
	required := map[string][]byte{
		"locales/zh-CN/locale.json":                             []byte("locale metadata"),
		"locales/zh-CN/glossary.yaml":                           []byte("glossary"),
		"_content/doc/fixture.md":                               []byte("source"),
		consumedFreshBatchPath + "inputs/unit-1.article":        []byte("protected input"),
		consumedFreshBatchPath + "raw-responses/unit-1.article": []byte("raw"),
		consumedFreshBatchPath + "candidates/unit-1.article":    []byte("candidate"),
		consumedFreshBatchPath + "validation/unit-1.json":       []byte("validation"),
	}
	for path, data := range required {
		writeSnapshotSource(t, root, path, data)
		p.proof.References = append(p.proof.References, GlossaryArchiveReference{Path: path, SHA256: sum(data)})
	}
	plan, err := publishConsumedFreshAuthority(root, p, ConsumedFreshSurfaceAuthorityOptions{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = publishConsumedFreshAuthority(root, p, ConsumedFreshSurfaceAuthorityOptions{Record: true, PriorSHA256: "absent", DependencySHA256: plan.DependencySHA256})
	if err != nil {
		t.Fatal(err)
	}
	snapshot.ConsumedFreshSurfaceAuthority = &plan.Receipt
	for _, path := range implementation {
		writeSnapshotSource(t, root, path, []byte("evolved implementation"))
	}
	for _, current := range []bool{false, true} {
		if _, err := checkSnapshotConsumedFreshAuthority(root, snapshot, current); err != nil {
			t.Fatalf("historical implementation drift invalidated recorded evidence, current=%t: %v", current, err)
		}
	}
	if err := os.Remove(filepath.Join(root, implementation[0])); err != nil {
		t.Fatal(err)
	}
	if _, err := checkSnapshotConsumedFreshAuthority(root, snapshot, true); err != nil {
		t.Fatalf("recorded admission required a live implementation file: %v", err)
	}
	p.proof.References = consumedFreshArtifactReferences(p.proof)
	replan, err := publishConsumedFreshAuthority(root, p, ConsumedFreshSurfaceAuthorityOptions{})
	if err != nil || replan.Receipt != plan.Receipt || replan.DependencySHA256 != plan.DependencySHA256 || replan.PriorSHA256 != plan.Receipt.SHA256 {
		t.Fatalf("historical implementation provenance changed the recorded receipt identity: %+v, %v", replan, err)
	}
	for _, ref := range []GlossaryArchiveReference{p.proof.Archives[0], p.proof.References[0], p.proof.ReviewerOrigins[0]} {
		required[ref.Path] = mustReadAuthorizationFixture(t, root, ref.Path)
	}
	for path, data := range required {
		t.Run(path, func(t *testing.T) {
			defer writeSnapshotSource(t, root, path, data)
			writeSnapshotSource(t, root, path, []byte("mutated"))
			if _, err := checkSnapshotConsumedFreshAuthority(root, snapshot, false); err == nil || !strings.Contains(err.Error(), path) {
				t.Fatalf("changed required evidence passed: %v", err)
			}
			if err := os.Remove(filepath.Join(root, filepath.FromSlash(path))); err != nil {
				t.Fatal(err)
			}
			wantMissing := path
			if strings.HasPrefix(path, consumedFreshBatchPath+"generation-imports/") {
				wantMissing = "import receipt exact-set changed"
			}
			if _, err := checkSnapshotConsumedFreshAuthority(root, snapshot, true); err == nil || !strings.Contains(err.Error(), wantMissing) {
				t.Fatalf("missing required evidence passed: %v", err)
			}
		})
	}
	// The Reviewer glossary field stays identical. Changing its originating
	// bytes still invalidates the receipt's exact reference at the exit guard.
	writeSnapshotSource(t, root, require, append(observed, '\n'))
	if _, err := checkSnapshotConsumedFreshAuthority(root, snapshot, true); err == nil {
		t.Fatal("origin SHA drift passed the current reader")
	}
	writeSnapshotSource(t, root, require, observed)
	writeSnapshotSource(t, root, consumedFreshBatchPath+"generation-imports/unexpected.json", []byte("{}"))
	if _, err := checkSnapshotConsumedFreshAuthority(root, snapshot, true); err == nil || !strings.Contains(err.Error(), "exact-set changed") {
		t.Fatalf("changed attempt inventory did not invalidate receipt: %v", err)
	}
}

func installConsumedFreshReceiptEvidence(t *testing.T, root string, p *consumedFreshAuthorityReceipt) {
	t.Helper()
	bind := func(path string) GlossaryArchiveReference {
		data := []byte(path)
		writeSnapshotSource(t, root, path, data)
		return GlossaryArchiveReference{Path: path, SHA256: sum(data)}
	}
	for i := range p.Archives {
		p.Archives[i] = bind(fmt.Sprintf("data/generation-archives/zh-CN/fixture-%02d.zip", i))
		p.References = append(p.References, bind(consumedFreshBatchPath+fmt.Sprintf("generation-imports/fixture-%02d.json", i)))
	}
	for i := range p.ReviewerOrigins {
		p.ReviewerOrigins[i] = bind(fmt.Sprintf("fixtures/reviewer-origin-%02d.json", i))
	}
}

type consumedFreshCardValidator struct {
	futureCardAdapter
	reject           bool
	onProtectedInput func()
	onValidate       func()
}

func (a *consumedFreshCardValidator) ProtectedInput(glossary *Glossary) (string, []string, error) {
	if a.onProtectedInput != nil {
		a.onProtectedInput()
	}
	return a.futureCardAdapter.ProtectedInput(glossary)
}

func (a *consumedFreshCardValidator) Validate(candidate []byte, glossary *Glossary) error {
	if a.onValidate != nil {
		a.onValidate()
	}
	if a.reject {
		return fmt.Errorf("candidate rejected by current adapter")
	}
	return a.futureCardAdapter.Validate(candidate, glossary)
}

func TestConsumedFreshSurfaceAuthorityActiveValidation(t *testing.T) {
	root, fixture, _ := futureContentFixtureSize(t, 51)
	d := fixture.TranslationPackages[0]
	d.ID, d.AuthoritySHA256 = consumedFreshPackage, sum([]byte("package authority"))
	validator := &consumedFreshCardValidator{futureCardAdapter: d.Units[0].Adapter.(futureCardAdapter)}
	d.Units[0].Adapter = validator
	inventory := &Catalog{}
	if err := inventory.RegisterTranslationPackage(d); err != nil {
		t.Fatal(err)
	}
	c, binding, err := snapshotPackageCatalog(inventory, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	binding.AuthorityReferences, err = snapshotPackageReferences(root, consumedFreshLocale, c)
	if err != nil {
		t.Fatal(err)
	}

	prepared, s := consumedFreshContractFixture()
	p := prepared.proof
	p.Package, s.ContentPackage = *binding, binding
	s.SnapshotID, s.SchemaVersion = consumedFreshReviewed, QualityCheckSnapshotSchemaVersion
	s.UnitCount, s.PageCount = len(s.Units), len(s.Units)
	s.GlossaryPath = glossaryReviewGlossaryPath(s.Locale)
	s.GlossarySHA256 = sum(mustReadAuthorizationFixture(t, root, s.GlossaryPath))
	for i, id := range binding.UnitIDs {
		u, err := c.Unit(id)
		if err != nil {
			t.Fatal(err)
		}
		row := &s.Units[i]
		row.UnitID, row.SourcePath, row.SourceSHA256 = id, u.SourcePath, u.SourceSHA256
		candidate, err := u.Adapter.Restore("⟬CARD_BEGIN⟭未来卡片⟬CARD_MESSAGE⟭阅读这条消息。⟬CARD_END⟭")
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(u.SourcePath)
		row.CandidatePath, row.ValidationPath = "fixtures/candidates/"+name, "fixtures/validation/"+name
		row.CandidateSHA256, row.ValidationSHA256 = sum(candidate), sum([]byte("historical PASS"))
		if i < len(p.Units) {
			writeSnapshotSource(t, root, row.CandidatePath, candidate)
			writeSnapshotSource(t, root, row.ValidationPath, []byte("historical PASS"))
			p.References = append(p.References,
				GlossaryArchiveReference{Path: row.CandidatePath, SHA256: row.CandidateSHA256},
				GlossaryArchiveReference{Path: row.ValidationPath, SHA256: row.ValidationSHA256})
			p.Units[i].Selection = *row
			p.Units[i].Selection.Index = 0
		}
	}
	installConsumedFreshReceiptEvidence(t, root, p)
	receipt := append(mustJSON(p), '\n')
	writeSnapshotSource(t, root, consumedFreshTarget, receipt)
	s.ConsumedFreshSurfaceAuthority = &GlossaryArchiveReference{Path: consumedFreshTarget, SHA256: sum(receipt)}
	writeSnapshotSource(t, root, filepath.ToSlash(qualityCheckSnapshotManifestPath("", s.Locale, s.SnapshotID)), mustJSON(s))
	if _, err := readQualityCheckSnapshot(root, s.Locale, s.SnapshotID, true, c); err != nil {
		t.Fatalf("current baseline failed: %v", err)
	}
	validator.reject = true
	if _, err := readQualityCheckSnapshot(root, s.Locale, s.SnapshotID, false); err != nil {
		t.Fatalf("historical integrity depends on active validator: %v", err)
	}
	if _, err := readQualityCheckSnapshot(root, s.Locale, s.SnapshotID, true, c); err == nil ||
		!strings.Contains(err.Error(), "consumed Fresh Surface current validation: candidate rejected by current adapter") {
		t.Fatalf("current Snapshot did not fail at the active validator: %v", err)
	}
}

func TestConsumedFreshSurfaceAuthoritySnapshotPackageBindingOrder(t *testing.T) {
	root, fixture, ids := futureContentFixtureSize(t, 51)
	d := fixture.TranslationPackages[0]
	d.ID = consumedFreshPackage
	d.AuthoritySHA256 = sum([]byte("complete package authority"))
	inventory := &Catalog{}
	if err := inventory.RegisterTranslationPackage(d); err != nil {
		t.Fatal(err)
	}
	catalog, binding, err := snapshotPackageCatalog(inventory, consumedFreshPackage)
	if err != nil {
		t.Fatal(err)
	}
	refs, err := snapshotPackageReferences(root, consumedFreshLocale, catalog)
	if err != nil || len(refs) == 0 || len(binding.AuthorityReferences) != 0 {
		t.Fatalf("fixture must have a deferred package binding: %v", err)
	}
	proof := &consumedFreshAuthorityReceipt{Locale: consumedFreshLocale, BatchID: consumedFreshBatch, Package: *binding}
	proof.Package.AuthorityReferences = refs
	manifest := &QualityCheckSnapshotManifest{Locale: consumedFreshLocale, UnitCount: 51, PageCount: 51, ContentPackage: binding}
	for i, id := range ids {
		row := QualityCheckSnapshotUnit{UnitID: id, UnitKind: UnitKindPage, Index: i + 1, SelectedBatchID: "other"}
		if i < 11 {
			row.SelectedBatchID = consumedFreshBatch
			selected := row
			selected.Index = 0
			proof.Units = append(proof.Units, consumedFreshUnitProof{Selection: selected})
		}
		manifest.Units = append(manifest.Units, row)
	}
	calls := 0
	changed := false
	consumed := &consumedFreshPrepared{proof: proof, check: func() error {
		calls++
		if changed {
			return fmt.Errorf("consumed authority drift")
		}
		return nil
	}}
	checks, err := bindSnapshotPackageAndConsumedAuthority(root, catalog, manifest, consumed, nil)
	if err != nil || len(checks) != 2 || len(manifest.ContentPackage.AuthorityReferences) != len(refs) {
		t.Fatalf("Snapshot must bind package references before comparing the consumed proof: %v", err)
	}
	for _, check := range checks {
		if err := check(); err != nil {
			t.Fatal(err)
		}
	}
	changed = true
	if err := checks[1](); err == nil || calls != 2 {
		t.Fatalf("exit must recheck the same consumed proof: %v, %d calls", err, calls)
	}
	proof.Package.AuthorityReferences = proof.Package.AuthorityReferences[1:]
	if _, err := bindSnapshotPackageAndConsumedAuthority(root, catalog, manifest, consumed, nil); err == nil {
		t.Fatal("missing package reference accepted")
	}
}

func TestConsumedFreshSurfaceAuthorityPartialQCContinuation(t *testing.T) {
	root := t.TempDir()
	prepared, prior := consumedFreshContractFixture()
	p := prepared.proof
	prior.SnapshotID, prior.SchemaVersion = consumedFreshReviewed, QualityCheckSnapshotSchemaVersion
	prior.UnitCount, prior.PageCount = 51, 51
	writeRetranslationTestGlossaryForLocale(t, root, p.Locale)
	prior.GlossaryPath = glossaryReviewGlossaryPath(p.Locale)
	prior.GlossarySHA256 = sum(mustReadAuthorizationFixture(t, root, prior.GlossaryPath))
	bind := func(path string, data []byte) GlossaryArchiveReference {
		writeSnapshotSource(t, root, path, data)
		return GlossaryArchiveReference{path, sum(data)}
	}
	paths := []string{p.Package.ID}
	sources := map[string]string{}
	descriptor := TranslationPackageDescriptor{ID: p.Package.ID, AuthoritySHA256: p.Package.AuthoritySHA256}
	inputs := map[string]protectedTranslation{}
	initial := map[string][]RetranslationBatchUnit{}
	results := map[string][]RetranslationUnitResult{}
	const revisionIndex = 26
	var validator, revisionProbe *consumedFreshCardValidator
	glossary, err := LoadGlossary(root, p.Locale)
	if err != nil {
		t.Fatal(err)
	}
	for i, u := range prior.Units {
		u.SourcePath = "fixtures/source/" + u.UnitID
		source := []byte(u.UnitID)
		u.SourceSHA256 = bind(u.SourcePath, source).SHA256
		card := futureCardAdapter{futureCard{ID: u.UnitID, Href: "https://example.invalid/identity", Heading: "Heading", Message: "Message"}}
		var adapter TranslationUnitAdapter = card
		if i == 4 {
			validator = &consumedFreshCardValidator{futureCardAdapter: card}
			adapter = validator
		} else if i == revisionIndex-1 {
			revisionProbe = &consumedFreshCardValidator{futureCardAdapter: card}
			adapter = revisionProbe
		}
		descriptor.Units = append(descriptor.Units, AdaptedTranslationUnit{
			Unit:    TranslationUnit{ID: u.UnitID, Kind: u.UnitKind, SourcePath: u.SourcePath, SourceSHA256: u.SourceSHA256, Source: source},
			Adapter: adapter, StableIndex: u.Index, Route: "/fixture/" + u.UnitID, WorkingSet: "initial", WorkingSetLimit: 51,
		})
		paths = append(paths, string(u.UnitKind)+":"+u.SourcePath)
		sources[u.SourcePath] = u.SourceSHA256
		if i >= len(p.Units) {
			u.SelectedBatchID = "chatgpt-zh-CN-001"
		}
		input, tokens, err := adapter.ProtectedInput(glossary)
		if err != nil {
			t.Fatal(err)
		}
		inputs[u.UnitID] = protectedTranslation{Text: input, Tokens: tokens, Adapter: adapter}
		record, result := installConsumedFreshFixtureCandidate(t, root, p.Locale, &u, inputs[u.UnitID], consumedFreshFixtureRaw)
		initial[u.SelectedBatchID] = append(initial[u.SelectedBatchID], record)
		results[u.SelectedBatchID] = append(results[u.SelectedBatchID], result)
		prior.Units[i] = u
		if i < len(p.Units) {
			u.Index = 0
			p.Units[i].Selection = u
			p.Units[i].ProtectedInput.SHA256 = sum([]byte(input))
			p.References = append(p.References, GlossaryArchiveReference{u.CandidatePath, u.CandidateSHA256}, GlossaryArchiveReference{u.ValidationPath, u.ValidationSHA256})
		}
	}
	for batch, units := range initial {
		base := "data/retranslation-runs/" + p.Locale + "/" + batch + "/"
		bind(base+"manifest.json", mustJSON(RetranslationBatchManifest{
			SchemaVersion: 2, Locale: p.Locale, BatchID: batch, ProtectionMode: "default", ArtifactEOF: retranslationArtifactEOFSingleLF,
			UnitKind: UnitKindPage, UnitCount: len(units), Units: units,
		}))
		bind(base+"result.json", mustJSON(RetranslationProcessResult{
			SchemaVersion: retranslationProcessSchemaVersion, Locale: p.Locale, BatchID: batch,
			UnitCount: len(units), RestorePassed: len(units), ValidationPassed: len(units), Units: results[batch],
		}))
	}
	p.Package.ScopeIdentitySHA256 = sum(mustJSON(paths))
	p.Package.AuthorityReferences = consumedFreshRefSet(sources)
	installConsumedFreshReceiptEvidence(t, root, p)
	sharedReference := bind("fixtures/receipt-only-reference", []byte("shared evidence"))
	p.References = append(p.References, sharedReference)
	receipt := bind(consumedFreshTarget, append(mustJSON(p), '\n'))
	prior.ConsumedFreshSurfaceAuthority = &receipt
	priorBytes := mustJSON(prior)
	bind(filepath.ToSlash(qualityCheckSnapshotManifestPath("", p.Locale, prior.SnapshotID)), priorBytes)
	qcPath := filepath.ToSlash(qualityCheckResultsPath("", p.Locale, prior.SnapshotID))
	qc := QualityCheckResults{SchemaVersion: QualityCheckResultsSchemaVersion, EvidenceType: QualityCheckResultsEvidenceType,
		Locale: p.Locale, SnapshotID: prior.SnapshotID, SnapshotManifestSHA256: sum(priorBytes), Rubric: TranslationQualityRubric,
		ReviewerSession: "fixture-independent-reviewer", ResultCount: 3, Results: []QualityCheckResult{
			{Index: 1, UnitID: prior.Units[0].UnitID, Rating: "B", Finding: "First finding."},
			{Index: 2, UnitID: prior.Units[1].UnitID, Rating: "B", Finding: "Second finding."},
			{Index: 3, UnitID: prior.Units[2].UnitID, Rating: "D", Finding: "Inherited finding."},
		}}
	bind(qcPath, mustJSON(qc))
	t.Run("unselected-snapshot-does-not-replay-surface-context", func(t *testing.T) {
		manifestPath := filepath.ToSlash(qualityCheckSnapshotManifestPath("", p.Locale, prior.SnapshotID))
		defer bind(manifestPath, priorBytes)
		defer bind(receipt.Path, append(mustJSON(p), '\n'))
		withCoverage, _, archive := installConsumedFreshCoverageFixture(t, root, p)
		saved := *prior
		bound := bind(receipt.Path, append(mustJSON(withCoverage), '\n'))
		saved.ConsumedFreshSurfaceAuthority = &bound
		bind(manifestPath, mustJSON(saved))

		c := &Catalog{}
		if err := c.RegisterTranslationPackage(descriptor); err != nil {
			t.Fatal(err)
		}
		if err := c.UseTranslationPackage(descriptor.ID); err != nil {
			t.Fatal(err)
		}
		archiveBytes := mustReadAuthorizationFixture(t, root, archive.Path)
		if err := os.Remove(filepath.Join(root, archive.Path)); err != nil {
			t.Fatal(err)
		}
		// Snapshot discovery sees only the synthetic Snapshot set. Install the
		// actual Finalization dependency again for the explicit historical read.
		finalizationBytes := mustReadAuthorizationFixture(t, root, withCoverage.Finalization.Path)
		finalization := filepath.Join(root, withCoverage.Finalization.Path)
		if err := os.Remove(finalization); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Dir(finalization)); err != nil {
			t.Fatal(err)
		}
		// Finding an unselected Snapshot cannot require its consumed archive.
		a, revision, _, err := selectedMixedSnapshot(root, c, p.Locale, &latestRetranslationUnits{})
		if err != nil || a != nil || revision != nil {
			t.Fatalf("unselected historical context assessment=%v, revision=%v, error=%v", a, revision, err)
		}
		writeSnapshotSource(t, root, withCoverage.Finalization.Path, finalizationBytes)
		if _, err := c.readHistoricalQualityCheckSnapshot(root, p.Locale, prior.SnapshotID); err == nil || !strings.Contains(err.Error(), archive.Path) {
			t.Fatal("explicit historical read accepted missing archive", err)
		}
		writeSnapshotSource(t, root, archive.Path, archiveBytes)
		if _, err := c.readHistoricalQualityCheckSnapshot(root, p.Locale, prior.SnapshotID); err != nil {
			t.Fatal("explicit historical read with exact archive", err)
		}
	})
	t.Run("inherited-bridge-historical-coverage", func(t *testing.T) {
		manifestPath := filepath.ToSlash(qualityCheckSnapshotManifestPath("", p.Locale, prior.SnapshotID))
		defer bind(manifestPath, priorBytes)
		defer bind(receipt.Path, append(mustJSON(p), '\n'))
		withCoverage, coverage, archive := installConsumedFreshCoverageFixture(t, root, p)
		bound := bind(receipt.Path, append(mustJSON(withCoverage), '\n'))
		saved := *prior
		saved.ConsumedFreshSurfaceAuthority = &bound
		bind(manifestPath, mustJSON(saved))
		record := initial["chatgpt-zh-CN-001"][0]
		record.RevisionFeedbackSource = "quality_check"
		record.PreviousSnapshotID = prior.SnapshotID
		if refs, err := frozenSuccessorBridgeReferences(root, p.Locale, nil, record, "chatgpt-zh-CN-083", 1); err != nil || len(refs) != 0 {
			t.Fatalf("inherited predecessor read: %v %v", refs, err)
		}
		archiveBytes := mustReadAuthorizationFixture(t, root, archive.Path)
		defer writeSnapshotSource(t, root, archive.Path, archiveBytes)
		writeSnapshotSource(t, root, archive.Path, append(archiveBytes, ' '))
		if _, err := frozenSuccessorBridgeReferences(root, p.Locale, nil, record, "chatgpt-zh-CN-083", 1); err == nil || !strings.Contains(err.Error(), coverage.Path) {
			t.Fatalf("inherited bridge accepted unproven coverage: %v", err)
		}
	})
	t.Run("representation-rejects-unbound-membership", func(t *testing.T) {
		for _, tt := range []struct {
			name    string
			indexes []int
			want    string
		}{
			{"unrelated", []int{26}, "unrelated Unit"},
			{"extra-replacement", []int{0, 1}, "ordered membership changed"},
			{"without-authorization", []int{0}, "batch manifest identity does not match"},
		} {
			t.Run(tt.name, func(t *testing.T) {
				s := *prior
				binding := *prior.ContentPackage
				s.SnapshotID, s.ContentPackage = "fixture-unbound-representation", &binding
				s.Units = append([]QualityCheckSnapshotUnit(nil), prior.Units...)
				binding.UnitIDs = append([]string(nil), binding.UnitIDs...)
				for _, i := range tt.indexes {
					id := sum([]byte("unapproved:" + s.Units[i].UnitID))
					s.Units[i].UnitID, binding.UnitIDs[i] = id, id
				}
				if _, err := checkSnapshotConsumedFreshAuthority(root, &s, false); err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Fatalf("unbound representation must fail closed: %v", err)
				}
			})
		}
	})
	s := *prior
	s.SnapshotID = "fixture-successor"
	s.Units = append([]QualityCheckSnapshotUnit(nil), prior.Units...)
	manifestPath, successorImport, successorArchive, successorRaw := installConsumedFreshQCSuccessors(t, root, &s, prior, "chatgpt-zh-CN-083", qc.Results[:2], inputs)
	for _, current := range []bool{false, true} {
		if _, err := checkSnapshotConsumedFreshAuthority(root, &s, current); err != nil {
			t.Fatalf("9 retained + 2 exact QC successors, current=%t: %v", current, err)
		}
	}
	verify := func(snapshot *QualityCheckSnapshotManifest) error {
		if _, err := checkSnapshotConsumedFreshAuthority(root, snapshot, false); err != nil {
			return err
		}
		_, err := verifyOrdinarySnapshotSuccessors(root, nil, nil, snapshot, p.Units)
		return err
	}
	if err := verify(&s); err != nil {
		t.Fatalf("first-generation direct QC successor: %v", err)
	}
	if _, err := readQualityCheckSnapshot(root, p.Locale, prior.SnapshotID, false); err != nil {
		t.Fatalf("historical admission is unreadable: %v", err)
	}
	bind(filepath.ToSlash(qualityCheckSnapshotManifestPath("", p.Locale, s.SnapshotID)), mustJSON(s))
	midQC := qc
	midQC.SnapshotID, midQC.PreviousSnapshotID = s.SnapshotID, prior.SnapshotID
	midQC.SnapshotManifestSHA256, midQC.ResultCount = sum(mustJSON(s)), 1
	midQC.Results = []QualityCheckResult{{Index: 1, UnitID: s.Units[0].UnitID, Rating: "C", Finding: "Later direct finding."}}
	bind(filepath.ToSlash(qualityCheckResultsPath("", p.Locale, s.SnapshotID)), mustJSON(midQC))
	third := s
	third.SnapshotID = "fixture-later-successor"
	third.Units = append([]QualityCheckSnapshotUnit(nil), s.Units...)
	laterManifest, _, _, _ := installConsumedFreshQCSuccessors(t, root, &third, &s, "chatgpt-zh-CN-084", []QualityCheckResult{midQC.Results[0], qc.Results[2]}, inputs)
	if err := verify(&third); err != nil {
		t.Fatalf("later generation with direct and inherited findings: %v", err)
	}
	t.Run("ordinary-frozen-ancestry", func(t *testing.T) {
		origin, selected, refs, err := consumedFreshRepresentationOrigin(root, &third, 0)
		if err != nil || origin.SnapshotID != prior.SnapshotID || selected.record.UnitID != prior.Units[0].UnitID || len(refs) == 0 {
			t.Fatal("two ordinary edges did not preserve the frozen origin", err)
		}
		path := filepath.ToSlash(qualityCheckSnapshotManifestPath("", p.Locale, s.SnapshotID))
		b := mustReadAuthorizationFixture(t, root, path)
		defer writeSnapshotSource(t, root, path, b)
		writeSnapshotSource(t, root, path, append(b, '\n'))
		if _, _, _, err := consumedFreshRepresentationOrigin(root, &third, 0); err == nil {
			t.Fatal("ordinary ancestry accepted a changed immediate predecessor manifest")
		}
	})
	t.Run("shared-reference-verification", func(t *testing.T) {
		bind(filepath.ToSlash(qualityCheckSnapshotManifestPath("", p.Locale, third.SnapshotID)), mustJSON(third))
		thirdQC := midQC
		thirdQC.SnapshotID, thirdQC.PreviousSnapshotID = third.SnapshotID, s.SnapshotID
		thirdQC.SnapshotManifestSHA256 = sum(mustJSON(third))
		thirdQC.Results = []QualityCheckResult{{Index: 4, UnitID: third.Units[3].UnitID, Rating: "B", Finding: "Third predecessor finding."}}
		bind(filepath.ToSlash(qualityCheckResultsPath("", p.Locale, third.SnapshotID)), mustJSON(thirdQC))
		selected := third
		selected.SnapshotID = "fixture-candidate-preflight"
		selected.Units = append([]QualityCheckSnapshotUnit(nil), third.Units...)
		packageBinding := *selected.ContentPackage
		selected.ContentPackage = &packageBinding
		installConsumedFreshQCSuccessors(t, root, &selected, &third, "chatgpt-zh-CN-085", thirdQC.Results, inputs)
		c := &Catalog{}
		if err := c.RegisterTranslationPackage(descriptor); err != nil {
			t.Fatal(err)
		}
		if err := c.UseTranslationPackage(p.Package.ID); err != nil {
			t.Fatal(err)
		}
		t.Run("create-commit-checks", func(t *testing.T) {
			want := selected
			want.SnapshotID = "fixture-candidate-create"
			options := QualityCheckSnapshotOptions{Locale: p.Locale, ContentPackage: p.Package.ID, SnapshotID: want.SnapshotID}
			readonly, err := PrepareQualityCheckCandidateSnapshot(root, c, options)
			if err != nil || !reflect.DeepEqual(readonly, &want) {
				t.Fatalf("readonly prepare changed the fixture manifest: %v", err)
			}
			original := mustReadAuthorizationFixture(t, root, sharedReference.Path)
			defer writeSnapshotSource(t, root, sharedReference.Path, original)
			defer func() { validator.onProtectedInput, validator.reject = nil, false }()
			var checks []func() error
			writeSnapshotSource(t, root, sharedReference.Path, append(original, ' '))
			if _, err := prepareQualityCheckCandidateSnapshot(root, c, options, &checks); err == nil || !strings.Contains(err.Error(), sharedReference.Path) || len(checks) != 0 {
				t.Fatalf("CREATE preparation missed drift during the initial scan: %v", err)
			}
			writeSnapshotSource(t, root, sharedReference.Path, original)
			// The retained decoder first prepares its input after the original
			// reviewed Snapshot has verified the shared references. None of the
			// three predecessor readers may scan this receipt-only file again.
			validator.onProtectedInput = func() {
				validator.onProtectedInput = nil
				writeSnapshotSource(t, root, sharedReference.Path, append(original, ' '))
			}
			m, err := prepareQualityCheckCandidateSnapshot(root, c, options, &checks)
			if err != nil || !reflect.DeepEqual(m, readonly) || len(checks) == 0 || validator.onProtectedInput != nil {
				t.Fatalf("CREATE preparation did not reuse proof or changed manifest/commit checks: %v", err)
			}
			if _, _, err := writeQualityCheckCandidateSnapshot(root, options, m, checks...); err == nil || !strings.Contains(err.Error(), sharedReference.Path) {
				t.Fatalf("disk check at publication missed shared reference drift: %v", err)
			}
			if _, err := os.Stat(filepath.Dir(qualityCheckSnapshotManifestPath(root, p.Locale, options.SnapshotID))); !os.IsNotExist(err) {
				t.Fatalf("failed CREATE published a Snapshot: %v", err)
			}
			writeSnapshotSource(t, root, sharedReference.Path, original)
			for _, finding := range []struct {
				qc    QualityCheckResults
				index int
			}{{qc, 1}, {midQC, 0}, {thirdQC, 0}} {
				t.Run(finding.qc.SnapshotID+"-lineage", func(t *testing.T) {
					path := filepath.ToSlash(qualityCheckResultsPath("", p.Locale, finding.qc.SnapshotID))
					defer writeSnapshotSource(t, root, path, mustJSON(finding.qc))
					changed := finding.qc
					changed.Results = append([]QualityCheckResult(nil), changed.Results...)
					changed.Results[finding.index].Finding = "Changed persisted finding."
					bind(path, mustJSON(changed))
					var checks []func() error
					if _, err := prepareQualityCheckCandidateSnapshot(root, c, options, &checks); err == nil || !strings.Contains(err.Error(), "exact effective B/C/D finding") || len(checks) != 0 {
						t.Fatalf("CREATE accepted altered predecessor lineage: %v", err)
					}
				})
			}
			validator.reject = true
			if _, _, err := CreateQualityCheckCandidateSnapshot(root, c, options); err == nil || !strings.Contains(err.Error(), "canonical validation: candidate rejected by current adapter") {
				t.Fatalf("CREATE did not fail at the active validator: %v", err)
			}
			validator.reject = false
			created, path, err := CreateQualityCheckCandidateSnapshot(root, c, options)
			if err != nil || !reflect.DeepEqual(created, readonly) {
				t.Fatalf("clean CREATE changed the complete manifest: %v", err)
			}
			var published QualityCheckSnapshotManifest
			body := mustReadAuthorizationFixture(t, root, path)
			if err := json.Unmarshal(body, &published); err != nil || !reflect.DeepEqual(&published, readonly) {
				t.Fatalf("published manifest differs from readonly prepare: %v", err)
			}
			if _, _, err := CreateQualityCheckCandidateSnapshot(root, c, options); err == nil || !strings.Contains(err.Error(), "already exists") {
				t.Fatalf("CREATE accepted an existing destination: %v", err)
			}
			if got := mustReadAuthorizationFixture(t, root, path); string(got) != string(body) {
				t.Fatal("CREATE overwrote the existing destination")
			}
		})
		t.Run("scope-and-revision", func(t *testing.T) {
			snapshot := selected
			snapshot.SnapshotID = "fixture-consumed-scope"
			path := filepath.ToSlash(qualityCheckSnapshotManifestPath("", p.Locale, snapshot.SnapshotID))
			defer func() {
				if err := os.RemoveAll(filepath.Dir(filepath.Join(root, path))); err != nil {
					t.Error(err)
				}
			}()
			snapshotRef := bind(path, mustJSON(snapshot))
			results := QualityCheckResults{
				SchemaVersion: QualityCheckResultsSchemaVersion, EvidenceType: QualityCheckResultsEvidenceType,
				Locale: p.Locale, SnapshotID: snapshot.SnapshotID, SnapshotManifestSHA256: snapshotRef.SHA256,
				PreviousSnapshotID: third.SnapshotID, Rubric: TranslationQualityRubric, ReviewerSession: qc.ReviewerSession,
				ResultCount: len(snapshot.Units),
			}
			for _, unit := range snapshot.Units {
				results.Results = append(results.Results, QualityCheckResult{Index: unit.Index, UnitID: unit.UnitID, Rating: "A"})
			}
			revised := &results.Results[revisionIndex-1]
			revised.Rating, revised.Finding = "B", "Specific revision finding."
			bind(filepath.ToSlash(qualityCheckResultsPath("", p.Locale, snapshot.SnapshotID)), mustJSON(results))
			recordSyntheticUnifiedReview(t, root, "consumed-scope-glossary", p.Locale)
			scopeOptions := QualityCheckScopeOptions{Locale: p.Locale, SnapshotID: snapshot.SnapshotID}
			stats := &qualityCheckEvaluationStats{}
			evaluation := newQualityCheckEvaluationWithStats(root, p.Locale, c, stats, nil)
			scope, err := buildQualityCheckScopeWithEvaluation(evaluation, scopeOptions)
			if err != nil || scope.ACount != 50 || scope.BCount != 1 || scope.ReadyForFinalization ||
				scope.PreviousSnapshotID != third.SnapshotID || len(scope.Pending) != 1 ||
				scope.Pending[0].Index != revised.Index || scope.Pending[0].RequiredAction != QualityCheckActionRevisionRequired {
				t.Fatalf("scope changed: %+v, %v", scope, err)
			}
			t.Logf("scope evaluation: %+v", stats)
			exportOptions := RetranslationExportOptions{
				Locale: p.Locale, Generator: RetranslationGeneratorChatGPT, UnitIDs: []string{revised.UnitID},
				AllowReexport: true, PreviousSnapshotID: snapshot.SnapshotID,
			}
			original := mustReadAuthorizationFixture(t, root, sharedReference.Path)
			defer writeSnapshotSource(t, root, sharedReference.Path, original)
			defer func() {
				validator.onValidate, validator.reject, revisionProbe.onProtectedInput = nil, false, nil
			}()
			validator.onValidate = func() {
				validator.onValidate = nil
				writeSnapshotSource(t, root, sharedReference.Path, append(original, ' '))
			}
			if _, err := BuildQualityCheckScope(root, c, scopeOptions); err == nil ||
				!strings.Contains(err.Error(), "quality-check scope historical reference recheck") ||
				!strings.Contains(err.Error(), sharedReference.Path) || validator.onValidate != nil {
				t.Fatalf("scope returned after shared reference drift: %v", err)
			}
			writeSnapshotSource(t, root, sharedReference.Path, original)
			validator.reject = true
			if _, err := BuildQualityCheckScope(root, c, scopeOptions); err == nil || !strings.Contains(err.Error(), "consumed Fresh Surface current validation: candidate rejected by current adapter") {
				t.Fatalf("scope bypassed current validator: %v", err)
			}
			validator.reject = false
			revisionProbe.onProtectedInput = func() {
				revisionProbe.onProtectedInput = nil
				writeSnapshotSource(t, root, sharedReference.Path, append(original, ' '))
			}
			if _, err := ExportRetranslationBatch(root, c, exportOptions); err == nil ||
				!strings.Contains(err.Error(), "revision export historical reference recheck") ||
				!strings.Contains(err.Error(), sharedReference.Path) || revisionProbe.onProtectedInput != nil {
				t.Fatalf("revision export accepted shared reference drift: %v", err)
			}
			if _, err := os.Stat(filepath.Join(root, "data/retranslation-runs", p.Locale, "chatgpt-zh-CN-086")); !os.IsNotExist(err) {
				t.Fatalf("failed revision export published a batch: %v", err)
			}
			writeSnapshotSource(t, root, sharedReference.Path, original)
			export, err := ExportRetranslationBatch(root, c, exportOptions)
			if err != nil {
				t.Fatal(err)
			}
			batch := readRetranslationManifest(t, root, export.BatchID)
			if len(batch.Units) != 1 || batch.Units[0].UnitID != revised.UnitID ||
				batch.Units[0].PreviousSnapshotID != snapshot.SnapshotID || batch.Units[0].PreviousRating != revised.Rating || batch.Units[0].PreviousFinding != revised.Finding {
				t.Fatalf("revision binding changed: %+v", batch.Units)
			}
		})
		latest, err := selectLatestRetranslationUnits(root, c, p.Locale)
		if err != nil {
			t.Fatal(err)
		}
		wantRefs, err := verifyOrdinarySnapshotSuccessors(root, nil, nil, &selected, p.Units)
		if err != nil {
			t.Fatal(err)
		}
		shared, ref, err := prepareSnapshotConsumedFreshAuthority(root, c, p.Locale, latest)
		if err != nil || shared == nil || ref == nil || *ref != receipt {
			t.Fatalf("consumed authority preparation: %v, %v", ref, err)
		}
		c.CandidateSnapshotConsumedFresh = shared
		if err := shared.check(); err != nil {
			t.Fatal(err)
		}
		raw := mustReadAuthorizationFixture(t, root, sharedReference.Path)
		defer writeSnapshotSource(t, root, sharedReference.Path, raw)
		// This reference belongs only to the shared inventory. A new scan
		// after preparation would reject every predecessor here.
		writeSnapshotSource(t, root, sharedReference.Path, append(raw, ' '))
		if _, _, err := prepareSnapshotConsumedFreshAuthority(root, c, p.Locale, latest); err == nil || !strings.Contains(err.Error(), sharedReference.Path) {
			t.Fatalf("initial scan did not verify the shared file: %v", err)
		}
		for _, want := range []*QualityCheckSnapshotManifest{prior, &s, &third} {
			got, err := c.readHistoricalQualityCheckSnapshot(root, p.Locale, want.SnapshotID)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("historical manifest changed or repeated the shared scan for %s: %v", want.SnapshotID, err)
			}
		}
		gotRefs, err := verifyOrdinarySnapshotSuccessors(root, c, c, &selected, p.Units)
		if err != nil || !reflect.DeepEqual(gotRefs, wantRefs) {
			t.Fatalf("successor evidence or predecessor lineage changed: %v", err)
		}
		evaluation := newQualityCheckEvaluation(root, p.Locale, c)
		for _, want := range []struct {
			qc                  QualityCheckResult
			predecessor, origin string
		}{
			{midQC.Results[0], s.SnapshotID, s.SnapshotID},
			{qc.Results[1], prior.SnapshotID, prior.SnapshotID},
			{qc.Results[2], s.SnapshotID, prior.SnapshotID},
			{thirdQC.Results[0], third.SnapshotID, third.SnapshotID},
		} {
			_, judged, err := evaluation.loadEffectiveQualityCheckResults(want.predecessor, map[string]bool{})
			if err != nil {
				t.Fatal(err)
			}
			got := judged[want.qc.UnitID]
			if got.rating != want.qc.Rating || got.finding != want.qc.Finding || got.snapshotID != want.origin {
				t.Fatalf("effective B/C/D origin changed for %s: %+v", want.qc.UnitID, got)
			}
		}
		before := mustJSON(selected)
		checks, err := bindSnapshotPackageAndConsumedAuthority(root, c, &selected, shared, nil)
		if err != nil || string(mustJSON(selected)) != string(before) || len(checks) != 3 {
			t.Fatalf("candidate manifest or exit guards changed: %v", err)
		}
		if err := checks[0](); err != nil {
			t.Fatal(err)
		}
		if err := checks[1](); err == nil || !strings.Contains(err.Error(), sharedReference.Path) {
			t.Fatalf("final disk guard missed shared reference drift: %v", err)
		}
		if _, err := readQualityCheckSnapshot(root, p.Locale, third.SnapshotID, false); err == nil || !strings.Contains(err.Error(), sharedReference.Path) {
			t.Fatalf("standalone historical reader reused the scoped proof: %v", err)
		}
		if _, err := checkSnapshotConsumedFreshAuthority(root, &third, true, shared); err == nil || !strings.Contains(err.Error(), sharedReference.Path) {
			t.Fatalf("current reader reused the historical proof: %v", err)
		}
		if _, err := os.Stat(filepath.Dir(qualityCheckSnapshotManifestPath(root, p.Locale, selected.SnapshotID))); !os.IsNotExist(err) {
			t.Fatalf("readonly preparation created a Snapshot: %v", err)
		}
		t.Run("receipt-sha-still-checked", func(t *testing.T) {
			body := mustReadAuthorizationFixture(t, root, receipt.Path)
			defer writeSnapshotSource(t, root, receipt.Path, body)
			writeSnapshotSource(t, root, receipt.Path, append(body, ' '))
			if _, err := c.readHistoricalQualityCheckSnapshot(root, p.Locale, third.SnapshotID); err == nil || !strings.Contains(err.Error(), receipt.Path) {
				t.Fatalf("scoped proof accepted changed receipt bytes: %v", err)
			}
		})
		t.Run("attempt-inventory-still-checked", func(t *testing.T) {
			path := consumedFreshBatchPath + "generation-imports/unexpected.json"
			bind(path, []byte("{}"))
			defer func() {
				if err := os.Remove(filepath.Join(root, path)); err != nil {
					t.Error(err)
				}
			}()
			if _, err := c.readHistoricalQualityCheckSnapshot(root, p.Locale, third.SnapshotID); err == nil || !strings.Contains(err.Error(), "import receipt exact-set changed") {
				t.Fatalf("scoped proof accepted changed attempt inventory: %v", err)
			}
		})
		t.Run("selection-still-checked", func(t *testing.T) {
			path := filepath.ToSlash(qualityCheckSnapshotManifestPath("", p.Locale, third.SnapshotID))
			defer writeSnapshotSource(t, root, path, mustJSON(third))
			drifted := third
			drifted.Units = append([]QualityCheckSnapshotUnit(nil), third.Units...)
			drifted.Units[4].CandidateSHA256 = sum([]byte("different retained candidate"))
			bind(path, mustJSON(drifted))
			if _, err := c.readHistoricalQualityCheckSnapshot(root, p.Locale, third.SnapshotID); err == nil || !strings.Contains(err.Error(), "selection changed") {
				t.Fatalf("scoped proof accepted changed selection: %v", err)
			}
		})
		t.Run("ordered-scope-still-checked", func(t *testing.T) {
			path := filepath.ToSlash(qualityCheckSnapshotManifestPath("", p.Locale, third.SnapshotID))
			defer writeSnapshotSource(t, root, path, mustJSON(third))
			drifted := third
			drifted.Units = append([]QualityCheckSnapshotUnit(nil), third.Units...)
			drifted.Units[0], drifted.Units[1] = drifted.Units[1], drifted.Units[0]
			drifted.Units[0].Index, drifted.Units[1].Index = 1, 2
			bind(path, mustJSON(drifted))
			if _, err := c.readHistoricalQualityCheckSnapshot(root, p.Locale, third.SnapshotID); err == nil || !strings.Contains(err.Error(), "ordered membership mismatch") {
				t.Fatalf("scoped proof accepted changed scope ordering: %v", err)
			}
		})
		t.Run("lineage-still-checked", func(t *testing.T) {
			body := mustReadAuthorizationFixture(t, root, laterManifest)
			defer writeSnapshotSource(t, root, laterManifest, body)
			var batch RetranslationBatchManifest
			if err := json.Unmarshal(body, &batch); err != nil {
				t.Fatal(err)
			}
			batch.Units[1].PreviousSnapshotID = prior.SnapshotID
			bind(laterManifest, mustJSON(batch))
			if _, err := verifyOrdinarySnapshotSuccessors(root, c, c, &selected, p.Units); err == nil || !strings.Contains(err.Error(), "revision predecessor/finding input changed") {
				t.Fatalf("scoped proof accepted a different invocation predecessor: %v", err)
			}
		})
	})
	t.Run("unbound-predecessor", func(t *testing.T) {
		body := mustReadAuthorizationFixture(t, root, laterManifest)
		defer writeSnapshotSource(t, root, laterManifest, body)
		var batch RetranslationBatchManifest
		if err := json.Unmarshal(body, &batch); err != nil {
			t.Fatal(err)
		}
		// The inherited judgment has identical words in both Snapshots.
		// The archive still binds the actual invocation's predecessor.
		batch.Units[1].PreviousSnapshotID = prior.SnapshotID
		writeSnapshotSource(t, root, laterManifest, mustJSON(batch))
		if err := verify(&third); err == nil || !strings.Contains(err.Error(), "revision predecessor/finding input changed") {
			t.Fatalf("an earlier equivalent judgment authorized changing the archived predecessor: %v", err)
		}
	})
	t.Run("fully-replaced", func(t *testing.T) {
		latest := &latestRetranslationUnits{selectedByID: map[string]selectedRetranslationUnit{}}
		for _, unit := range prior.Units {
			latest.selectedByID[unit.UnitID] = selectedRetranslationUnit{batchID: "chatgpt-zh-CN-084"}
		}
		prepared, ref, err := prepareSnapshotConsumedFreshAuthority(t.TempDir(), nil, p.Locale, latest)
		if err != nil || prepared != nil || ref != nil {
			t.Fatal("fully replaced scope requested historical admission", err)
		}
	})
	t.Run("original-independent-finding-changed", func(t *testing.T) {
		observed := mustReadAuthorizationFixture(t, root, qcPath)
		defer writeSnapshotSource(t, root, qcPath, observed)
		changed := qc
		changed.Results = append([]QualityCheckResult(nil), qc.Results...)
		changed.Results[0].Finding = "Changed Reviewer finding."
		writeSnapshotSource(t, root, qcPath, mustJSON(changed))
		if err := verify(&s); err == nil || !strings.Contains(err.Error(), "exact effective B/C/D finding") {
			t.Fatalf("changed historical finding was accepted or failed at the wrong gate: %v", err)
		}
	})
	for _, edit := range []struct {
		name string
		fn   func(*QualityCheckSnapshotManifest)
	}{
		{"missing", func(s *QualityCheckSnapshotManifest) { s.Units = s.Units[1:] }},
		{"duplicate", func(s *QualityCheckSnapshotManifest) { s.Units[1] = s.Units[0] }},
		{"extra", func(s *QualityCheckSnapshotManifest) { s.Units = append(s.Units, s.Units[0]) }},
		{"outside-receipt", func(s *QualityCheckSnapshotManifest) { s.Units[11].SelectedBatchID = consumedFreshBatch }},
		{"source-drift", func(s *QualityCheckSnapshotManifest) { s.Units[0].SourceSHA256 = sum([]byte("wrong")) }},
		{"unrelated-batch", func(s *QualityCheckSnapshotManifest) { s.Units[0].SelectedBatchID = "chatgpt-zh-CN-999" }},
	} {
		t.Run(edit.name, func(t *testing.T) {
			bad := s
			bad.Units = append([]QualityCheckSnapshotUnit(nil), s.Units...)
			edit.fn(&bad)
			if err := verify(&bad); err == nil {
				t.Fatal("unauthorized selection accepted")
			}
		})
	}
	for _, field := range []string{"predecessor", "finding", "feedback", "rating"} {
		t.Run(field, func(t *testing.T) {
			original := mustReadAuthorizationFixture(t, root, manifestPath)
			defer writeSnapshotSource(t, root, manifestPath, original)
			var m RetranslationBatchManifest
			if err := json.Unmarshal(original, &m); err != nil {
				t.Fatal(err)
			}
			switch field {
			case "predecessor":
				m.Units[0].PreviousSnapshotID = "wrong-predecessor"
			case "finding":
				m.Units[0].PreviousFinding = "Wrong finding."
			case "feedback":
				m.Units[0].RevisionFeedbackSource = "surface_review"
			case "rating":
				m.Units[0].PreviousRating = "C"
			}
			writeSnapshotSource(t, root, manifestPath, mustJSON(m))
			if err := verify(&s); err == nil {
				t.Fatal("incorrect QC authority passed or hit the wrong gate", err)
			}
		})
	}
	for _, path := range []string{receipt.Path, p.Archives[0].Path, sharedReference.Path, p.Units[0].Selection.CandidatePath, p.Units[0].Selection.ValidationPath, successorImport, successorArchive, successorRaw, s.Units[0].CandidatePath, s.Units[0].ValidationPath} {
		t.Run(path, func(t *testing.T) {
			before := mustReadAuthorizationFixture(t, root, path)
			defer writeSnapshotSource(t, root, path, before)
			writeSnapshotSource(t, root, path, append(before, ' '))
			if err := verify(&s); err == nil {
				t.Fatal("tampered evidence passed:", path)
			}
		})
	}
	t.Run("missing-successor-archive", func(t *testing.T) {
		before := mustReadAuthorizationFixture(t, root, successorArchive)
		defer writeSnapshotSource(t, root, successorArchive, before)
		if err := os.Remove(filepath.Join(root, successorArchive)); err != nil {
			t.Fatal(err)
		}
		if err := verify(&s); err == nil || !strings.Contains(err.Error(), "original imported Generation Bundle archive required") {
			t.Fatalf("missing archive passed successor verification: %v", err)
		}
	})
	t.Run("failed-validation-with-new-sha", func(t *testing.T) {
		bad := s
		bad.Units = append([]QualityCheckSnapshotUnit(nil), s.Units...)
		path := bad.Units[0].ValidationPath
		before := mustReadAuthorizationFixture(t, root, path)
		defer writeSnapshotSource(t, root, path, before)
		var validation RetranslationValidation
		if err := json.Unmarshal(before, &validation); err != nil {
			t.Fatal(err)
		}
		validation.Status = "validation_failed"
		bad.Units[0].ValidationSHA256 = bind(path, mustJSON(validation)).SHA256
		if err := verify(&bad); err == nil {
			t.Fatal("new SHA authorized a failed successor")
		}
	})
}

const consumedFreshFixtureRaw = "⟬CARD_BEGIN⟭未来卡片⟬CARD_MESSAGE⟭阅读这条消息。⟬CARD_END⟭\n"

func installConsumedFreshFixtureCandidate(t *testing.T, root, locale string, row *QualityCheckSnapshotUnit, input protectedTranslation, raw string) (RetranslationBatchUnit, RetranslationUnitResult) {
	t.Helper()
	base := "data/retranslation-runs/" + locale + "/" + row.SelectedBatchID + "/"
	name := flattenedPageArticleName(row.UnitID)
	r := RetranslationBatchUnit{UnitID: row.UnitID, UnitKind: row.UnitKind, SourcePath: row.SourcePath, SourceSHA256: row.SourceSHA256,
		InputPath: "inputs/" + name, InputSHA256: sum([]byte(input.Text)), ProtectedTokenCount: len(input.Tokens)}
	candidate, err := input.Adapter.Restore(raw)
	if err != nil {
		t.Fatal(err)
	}
	cp, vp := "candidates/"+name, "validation/"+strings.TrimSuffix(name, ".article")+".json"
	v := RetranslationValidation{SchemaVersion: retranslationProcessSchemaVersion, Locale: locale, BatchID: row.SelectedBatchID, UnitID: r.UnitID, UnitKind: r.UnitKind,
		SourceSHA256: r.SourceSHA256, InputPath: r.InputPath, RawResponsePath: "raw-responses/" + name,
		CandidatePath: cp, CandidateSHA256: sum(candidate), Status: "passed", Attempt: 1}
	vb := mustJSON(v)
	for path, data := range map[string][]byte{cp: candidate, vp: vb, v.RawResponsePath: []byte(raw), r.InputPath: []byte(input.Text)} {
		writeSnapshotSource(t, root, base+path, data)
	}
	row.CandidatePath, row.ValidationPath = base+cp, base+vp
	row.CandidateSHA256, row.ValidationSHA256 = v.CandidateSHA256, sum(vb)
	return r, RetranslationUnitResult{UnitID: r.UnitID, UnitKind: r.UnitKind, CandidatePath: cp, ValidationPath: vp, Status: "passed"}
}

func installConsumedFreshQCSuccessors(t *testing.T, root string, s, prior *QualityCheckSnapshotManifest, batch string, judgments []QualityCheckResult, inputs map[string]protectedTranslation) (manifestPath, importPath, archivePath, rawPath string) {
	t.Helper()
	base := "data/retranslation-runs/" + s.Locale + "/" + batch + "/"
	m := RetranslationBatchManifest{SchemaVersion: 2, Locale: s.Locale, BatchID: batch, ProtectionMode: "default", UnitKind: UnitKindPage,
		ArtifactEOF: retranslationArtifactEOFSingleLF, UnitCount: len(judgments)}
	result := RetranslationProcessResult{SchemaVersion: retranslationProcessSchemaVersion, Locale: s.Locale, BatchID: batch,
		UnitCount: len(judgments), RestorePassed: len(judgments), ValidationPassed: len(judgments)}
	gm := GenerationBundleManifest{SchemaVersion: GenerationBundleSchemaVersion, Kind: "go-tour-i18n/generation-bundle", Locale: s.Locale,
		BatchID: batch, TaskKind: "translation-unit-revision", Attempt: 1, UnitKind: UnitKindPage}
	receipt := GenerationResultBundleManifest{SchemaVersion: GenerationResultBundleSchemaVersion, Kind: "go-tour-i18n/generation-result-bundle",
		Locale: s.Locale, BatchID: batch, TaskKind: gm.TaskKind, Attempt: 1, Provider: "chatgpt", Model: FormalChatGPTGenerationModel}
	var entries []TransportBundleEntry
	var identity strings.Builder
	add := func(path, repo string, b []byte) {
		f := NewTransportBundleFile(path, repo, b)
		gm.Files = append(gm.Files, f)
		entries = append(entries, TransportBundleEntry{Path: path, Data: b})
		identity.WriteString(path + "\x00" + f.SHA256 + "\x00")
	}
	predecessors := "formal/predecessors/" + prior.SnapshotID + "/"
	add(predecessors+"manifest.json", "", mustJSON(prior))
	add("formal/glossary.yaml", "", mustReadAuthorizationFixture(t, root, prior.GlossaryPath))
	ctx := generationContext{TaskKind: gm.TaskKind}
	for _, q := range judgments {
		i := q.Index - 1
		old := prior.Units[i]
		s.Units[i].SelectedBatchID = batch
		input := inputs[old.UnitID]
		raw := strings.Replace(consumedFreshFixtureRaw, "未来卡片", "更新卡片", 1)
		r, row := installConsumedFreshFixtureCandidate(t, root, s.Locale, &s.Units[i], input, raw)
		r.PreviousSnapshotID, r.PreviousRating, r.PreviousFinding, r.RevisionFeedbackSource = prior.SnapshotID, q.Rating, q.Finding, "quality_check"
		m.Units = append(m.Units, r)
		ctx.UnitIDs = append(ctx.UnitIDs, r.UnitID)
		name := filepath.Base(r.InputPath)
		rawPath = "raw-responses/" + name
		result.Units = append(result.Units, row)
		gm.ExpectedOutputs = append(gm.ExpectedOutputs, GenerationBundleExpectedOutput{UnitID: r.UnitID, BundlePath: "outputs/" + name, InstallPath: rawPath})
		receipt.Outputs = append(receipt.Outputs, NewTransportBundleFile("outputs/"+name, "", []byte(raw)))
		add("formal/"+r.InputPath, base+r.InputPath, []byte(input.Text))
		add("formal/candidates/"+name, old.CandidatePath, mustReadAuthorizationFixture(t, root, old.CandidatePath))
		add(predecessors+"validation/"+name+".json", old.ValidationPath, mustReadAuthorizationFixture(t, root, old.ValidationPath))
	}
	add("generation-context.json", "", mustJSON(ctx))
	manifestPath = base + "manifest.json"
	writeSnapshotSource(t, root, manifestPath, mustJSON(m))
	writeSnapshotSource(t, root, base+"result.json", mustJSON(result))
	add("formal/manifest.json", manifestPath, mustJSON(m))
	gm.InputIdentitySHA256 = sum([]byte(identity.String()))
	mb := mustJSON(gm)
	bundle, err := WriteDeterministicTransportBundle(mb, entries)
	if err != nil {
		t.Fatal(err)
	}
	receipt.GenerationBundleSHA256, receipt.InputIdentitySHA256 = sum(bundle), gm.InputIdentitySHA256
	receipt.GenerationManifest = NewTransportBundleFile("generation-manifest.json", "", mb)
	archivePath, importPath = importedGenerationArchive(s.Locale, sum(bundle)), base+"generation-imports/initial-manifest.json"
	writeSnapshotSource(t, root, archivePath, bundle)
	rb, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	writeSnapshotSource(t, root, importPath, append(rb, '\n'))
	return manifestPath, importPath, archivePath, base + rawPath
}

// The unchanged Unit ID is insufficient to choose its review world after a
// separate slot's representation changes. The real installed revision's
// predecessor binds the complete frozen package, including that other slot.
func TestConsumedFreshSuccessorPartitions(t *testing.T) {
	root := t.TempDir()
	const locale = "zh-CN"
	writeRetranslationTestGlossaryForLocale(t, root, locale)
	glossary, err := LoadGlossary(root, locale)
	if err != nil {
		t.Fatal(err)
	}
	inputs := map[string]protectedTranslation{}
	before := QualityCheckSnapshotManifest{SchemaVersion: QualityCheckSnapshotSchemaVersion, SnapshotID: "before-representation", Locale: locale, UnitCount: 3, PageCount: 3, GlossaryPath: glossaryReviewGlossaryPath(locale),
		ContentPackage: &QualityCheckSnapshotPackage{ID: "fixture-package", AuthoritySHA256: sum([]byte("authority")), ScopeIdentitySHA256: sum([]byte("scope"))}}
	for i := 1; i <= 3; i++ {
		id := sum([]byte(fmt.Sprint("unit-", i)))
		path := fmt.Sprintf("fixtures/source-%d.md", i)
		source := []byte(path)
		writeSnapshotSource(t, root, path, source)
		row := QualityCheckSnapshotUnit{Index: i, UnitID: id, UnitKind: UnitKindPage, SourcePath: path, SourceSHA256: sum(source), SelectedBatchID: "chatgpt-zh-CN-079", Attempt: 1}
		before.ContentPackage.UnitIDs = append(before.ContentPackage.UnitIDs, id)
		before.ContentPackage.AuthorityReferences = append(before.ContentPackage.AuthorityReferences, GlossaryArchiveReference{path, sum(source)})
		before.Units = append(before.Units, row)
		a := futureCardAdapter{futureCard{ID: id, Href: "https://example.invalid/identity", Heading: "Heading", Message: "Message"}}
		input, tokens, e := a.ProtectedInput(glossary)
		if e != nil {
			t.Fatal(e)
		}
		inputs[id] = protectedTranslation{Text: input, Tokens: tokens, Adapter: a}
		installConsumedFreshFixtureCandidate(t, root, locale, &before.Units[i-1], inputs[id], consumedFreshFixtureRaw)
	}
	after := before
	after.SnapshotID = "after-representation"
	after.Units = append([]QualityCheckSnapshotUnit(nil), before.Units...)
	binding := *before.ContentPackage
	binding.UnitIDs = append([]string(nil), binding.UnitIDs...)
	after.ContentPackage = &binding
	binding.UnitIDs[2] = sum([]byte("replacement"))
	after.Units[2].UnitID = binding.UnitIDs[2]
	oldPath := filepath.ToSlash(qualityCheckSnapshotManifestPath("", locale, before.SnapshotID))
	newPath := filepath.ToSlash(qualityCheckSnapshotManifestPath("", locale, after.SnapshotID))
	writeSnapshotSource(t, root, oldPath, mustJSON(before))
	writeSnapshotSource(t, root, newPath, mustJSON(after))
	selected := after
	selected.SnapshotID = "disposable-next"
	selected.Units = append([]QualityCheckSnapshotUnit(nil), after.Units...)
	installConsumedFreshQCSuccessors(t, root, &selected, &before, "chatgpt-zh-CN-083", []QualityCheckResult{{Index: 1, UnitID: before.Units[0].UnitID, Rating: "B", Finding: "Earlier finding."}}, inputs)
	installConsumedFreshQCSuccessors(t, root, &selected, &after, "chatgpt-zh-CN-095", []QualityCheckResult{{Index: 2, UnitID: after.Units[1].UnitID, Rating: "B", Finding: "Later finding."}}, inputs)
	historical := selected
	historical.ContentPackage = before.ContentPackage
	historical.Units = append([]QualityCheckSnapshotUnit(nil), selected.Units...)
	historical.Units[2] = before.Units[2]
	originals := []consumedFreshUnitProof{{Selection: before.Units[0]}, {Selection: before.Units[1]}, {Selection: before.Units[2]}}
	check := func() {
		t.Helper()
		old, current, e := consumedFreshSuccessorPartitions(root, &historical, &selected, originals)
		if e != nil || !reflect.DeepEqual(old, []consumedFreshUnitProof{originals[0], originals[2]}) || !reflect.DeepEqual(current, []consumedFreshUnitProof{originals[1]}) {
			t.Fatal("exact routing", old, current, e)
		}
	}
	check()
	for _, tc := range []struct {
		name string
		edit func(*QualityCheckSnapshotManifest)
	}{
		{"foreign-authority", func(s *QualityCheckSnapshotManifest) { s.ContentPackage.AuthoritySHA256 = sum([]byte("wrong")) }},
		{"foreign-unit", func(s *QualityCheckSnapshotManifest) { s.ContentPackage.UnitIDs[0] = sum([]byte("wrong")) }},
		{"wrong-order", func(s *QualityCheckSnapshotManifest) {
			s.ContentPackage.UnitIDs[0], s.ContentPackage.UnitIDs[1] = s.ContentPackage.UnitIDs[1], s.ContentPackage.UnitIDs[0]
		}},
		{"wrong-source-reference", func(s *QualityCheckSnapshotManifest) {
			s.ContentPackage.AuthorityReferences[0].SHA256 = sum([]byte("wrong"))
		}},
		{"wrong-snapshot", func(s *QualityCheckSnapshotManifest) { s.SnapshotID = "wrong-snapshot" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var drift QualityCheckSnapshotManifest
			if err := decodeStrictBundleJSON(mustJSON(after), &drift); err != nil {
				t.Fatal(err)
			}
			tc.edit(&drift)
			writeSnapshotSource(t, root, newPath, mustJSON(drift))
			defer writeSnapshotSource(t, root, newPath, mustJSON(after))
			if _, _, err := consumedFreshSuccessorPartitions(root, &historical, &selected, originals); err == nil {
				t.Fatal("foreign predecessor routed")
			}
		})
	}
	check()
	bad := selected
	bad.Units = append([]QualityCheckSnapshotUnit(nil), selected.Units...)
	bad.Units[1].CandidateSHA256 = sum([]byte("changed"))
	if _, _, err := consumedFreshSuccessorPartitions(root, &historical, &bad, originals); err == nil {
		t.Fatal("current selection mismatch accepted")
	}
	t.Log("CONSUMED_FRESH_EXACT_HISTORICAL_CURRENT_PARTITIONS=PASS")
}
