package i18n

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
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
	reject bool
}

func (a *consumedFreshCardValidator) Validate(candidate []byte, glossary *Glossary) error {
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
	glossary, err := LoadGlossary(root, p.Locale)
	if err != nil {
		t.Fatal(err)
	}
	for i, u := range prior.Units {
		u.SourcePath = "fixtures/source/" + u.UnitID
		source := []byte(u.UnitID)
		u.SourceSHA256 = bind(u.SourcePath, source).SHA256
		adapter := futureCardAdapter{futureCard{ID: u.UnitID, Href: "https://example.invalid/identity", Heading: "Heading", Message: "Message"}}
		descriptor.Units = append(descriptor.Units, AdaptedTranslationUnit{
			Unit:    TranslationUnit{ID: u.UnitID, Kind: u.UnitKind, SourcePath: u.SourcePath, SourceSHA256: u.SourceSHA256, Source: source},
			Adapter: adapter, StableIndex: u.Index, Route: "/fixture/" + u.UnitID, WorkingSet: "initial", WorkingSetLimit: 51,
		})
		paths = append(paths, string(u.UnitKind)+":"+u.SourcePath)
		sources[u.SourcePath] = u.SourceSHA256
		if i >= len(p.Units) {
			u.SelectedBatchID = "chatgpt-zh-CN-001"
		}
		base := "data/retranslation-runs/" + p.Locale + "/" + u.SelectedBatchID + "/"
		u.CandidatePath, u.ValidationPath = base+"candidates/"+u.UnitID+".article", base+"validation/"+u.UnitID+".json"
		candidate := bind(u.CandidatePath, []byte(u.UnitID+" candidate"))
		validation := bind(u.ValidationPath, []byte(u.UnitID+" validation"))
		u.CandidateSHA256, u.ValidationSHA256 = candidate.SHA256, validation.SHA256
		prior.Units[i] = u
		if i < len(p.Units) {
			u.Index = 0
			p.Units[i].Selection = u
			input, _, err := adapter.ProtectedInput(glossary)
			if err != nil {
				t.Fatal(err)
			}
			p.Units[i].ProtectedInput.SHA256 = sum([]byte(input))
			p.References = append(p.References, candidate, validation)
		}
	}
	p.Package.ScopeIdentitySHA256 = sum(mustJSON(paths))
	p.Package.AuthorityReferences = consumedFreshRefSet(sources)
	installConsumedFreshReceiptEvidence(t, root, p)
	originalRaw := bind(consumedFreshBatchPath+"raw-responses/unit-1.article", []byte("original raw"))
	p.References = append(p.References, originalRaw)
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
	s := *prior
	s.SnapshotID = "fixture-successor"
	s.Units = append([]QualityCheckSnapshotUnit(nil), prior.Units...)
	manifestPath, successorImport, successorArchive, successorRaw := installConsumedFreshQCSuccessors(t, root, &s, prior, "chatgpt-zh-CN-083", qc.Results[:2])
	for _, current := range []bool{false, true} {
		if _, err := checkSnapshotConsumedFreshAuthority(root, &s, current); err != nil {
			t.Fatalf("9 retained + 2 exact QC successors, current=%t: %v", current, err)
		}
	}
	verify := func(snapshot *QualityCheckSnapshotManifest) error {
		if _, err := checkSnapshotConsumedFreshAuthority(root, snapshot, false); err != nil {
			return err
		}
		_, err := verifyOrdinarySnapshotSuccessors(root, nil, snapshot, p.Units)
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
	laterManifest, _, _, _ := installConsumedFreshQCSuccessors(t, root, &third, &s, "chatgpt-zh-CN-084", []QualityCheckResult{midQC.Results[0], qc.Results[2]})
	if err := verify(&third); err != nil {
		t.Fatalf("later generation with direct and inherited findings: %v", err)
	}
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
		installConsumedFreshQCSuccessors(t, root, &selected, &third, "chatgpt-zh-CN-085", thirdQC.Results)
		c := &Catalog{}
		if err := c.RegisterTranslationPackage(descriptor); err != nil {
			t.Fatal(err)
		}
		if err := c.UseTranslationPackage(p.Package.ID); err != nil {
			t.Fatal(err)
		}
		latest := &latestRetranslationUnits{selectedByID: map[string]selectedRetranslationUnit{}}
		for _, row := range selected.Units {
			unit, err := c.Unit(row.UnitID)
			if err != nil {
				t.Fatal(err)
			}
			_, tokens, err := unit.Adapter.ProtectedInput(glossary)
			if err != nil {
				t.Fatal(err)
			}
			base := "data/retranslation-runs/" + p.Locale + "/" + row.SelectedBatchID + "/"
			latest.selectedByID[row.UnitID] = selectedRetranslationUnit{
				batchID: row.SelectedBatchID, manifest: RetranslationBatchUnit{ProtectedTokenCount: len(tokens)},
				result: RetranslationUnitResult{Status: "passed", CandidatePath: strings.TrimPrefix(row.CandidatePath, base), ValidationPath: strings.TrimPrefix(row.ValidationPath, base)},
			}
		}
		wantRefs, err := verifyOrdinarySnapshotSuccessors(root, nil, &selected, p.Units)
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
		raw := mustReadAuthorizationFixture(t, root, originalRaw.Path)
		defer writeSnapshotSource(t, root, originalRaw.Path, raw)
		// This reference belongs only to the shared inventory. A new scan
		// after preparation would reject every predecessor here.
		writeSnapshotSource(t, root, originalRaw.Path, append(raw, ' '))
		if _, _, err := prepareSnapshotConsumedFreshAuthority(root, c, p.Locale, latest); err == nil || !strings.Contains(err.Error(), originalRaw.Path) {
			t.Fatalf("initial scan did not verify the shared file: %v", err)
		}
		for _, want := range []*QualityCheckSnapshotManifest{prior, &s, &third} {
			got, err := c.readHistoricalQualityCheckSnapshot(root, p.Locale, want.SnapshotID)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("historical manifest changed or repeated the shared scan for %s: %v", want.SnapshotID, err)
			}
		}
		gotRefs, err := verifyOrdinarySnapshotSuccessors(root, c, &selected, p.Units)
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
		if err := checks[1](); err == nil || !strings.Contains(err.Error(), originalRaw.Path) {
			t.Fatalf("final disk guard missed shared reference drift: %v", err)
		}
		if _, err := readQualityCheckSnapshot(root, p.Locale, third.SnapshotID, false); err == nil || !strings.Contains(err.Error(), originalRaw.Path) {
			t.Fatalf("standalone historical reader reused the scoped proof: %v", err)
		}
		if _, err := checkSnapshotConsumedFreshAuthority(root, &third, true, shared); err == nil || !strings.Contains(err.Error(), originalRaw.Path) {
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
			if _, err := verifyOrdinarySnapshotSuccessors(root, c, &selected, p.Units); err == nil || !strings.Contains(err.Error(), "revision predecessor/finding input changed") {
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
	for _, path := range []string{receipt.Path, p.Archives[0].Path, originalRaw.Path, p.Units[0].Selection.CandidatePath, p.Units[0].Selection.ValidationPath, successorImport, successorArchive, successorRaw, s.Units[0].CandidatePath, s.Units[0].ValidationPath} {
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

func installConsumedFreshQCSuccessors(t *testing.T, root string, s, prior *QualityCheckSnapshotManifest, batch string, judgments []QualityCheckResult) (manifestPath, importPath, archivePath, rawPath string) {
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
	for _, q := range judgments {
		i := q.Index - 1
		old := prior.Units[i]
		name := old.UnitID + ".article"
		input, raw, candidate := []byte("fixture input\n"), []byte("fixture raw\n"), []byte("fixture successor\n")
		r := RetranslationBatchUnit{UnitID: old.UnitID, UnitKind: old.UnitKind, SourcePath: old.SourcePath, SourceSHA256: old.SourceSHA256,
			InputPath: "inputs/" + name, InputSHA256: sum(input), PreviousSnapshotID: prior.SnapshotID, PreviousRating: q.Rating,
			PreviousFinding: q.Finding, RevisionFeedbackSource: "quality_check"}
		m.Units = append(m.Units, r)
		rawPath = "raw-responses/" + name
		cp, vp := "candidates/"+name, "validation/"+old.UnitID+".json"
		v := RetranslationValidation{SchemaVersion: retranslationProcessSchemaVersion, Locale: s.Locale, BatchID: batch, UnitID: r.UnitID, UnitKind: r.UnitKind,
			SourceSHA256: r.SourceSHA256, InputPath: r.InputPath, RawResponsePath: rawPath, CandidatePath: cp, CandidateSHA256: sum(candidate), Status: "passed", Attempt: 1}
		vb := mustJSON(v)
		writeSnapshotSource(t, root, base+cp, candidate)
		writeSnapshotSource(t, root, base+vp, vb)
		writeSnapshotSource(t, root, base+rawPath, raw)
		writeSnapshotSource(t, root, base+r.InputPath, input)
		result.Units = append(result.Units, RetranslationUnitResult{UnitID: r.UnitID, UnitKind: r.UnitKind, CandidatePath: cp, ValidationPath: vp, Status: "passed"})
		gm.ExpectedOutputs = append(gm.ExpectedOutputs, GenerationBundleExpectedOutput{UnitID: r.UnitID, BundlePath: "outputs/" + name, InstallPath: rawPath})
		receipt.Outputs = append(receipt.Outputs, NewTransportBundleFile("outputs/"+name, "", raw))
		add("formal/"+r.InputPath, base+r.InputPath, input)
		add("formal/candidates/"+name, old.CandidatePath, mustReadAuthorizationFixture(t, root, old.CandidatePath))
		add(predecessors+"validation/"+name+".json", old.ValidationPath, mustReadAuthorizationFixture(t, root, old.ValidationPath))
		s.Units[i].SelectedBatchID = batch
		s.Units[i].CandidatePath, s.Units[i].ValidationPath = base+cp, base+vp
		s.Units[i].CandidateSHA256, s.Units[i].ValidationSHA256 = sum(candidate), sum(vb)
	}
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
