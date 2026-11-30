package i18n

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sameUnitLegacyFixture(t *testing.T) (string, *Catalog, LegacyGenerationProvenanceOptions, []byte, string) {
	t.Helper()
	root, c, _ := futureContentFixtureSize(t, 1)
	id := sum(c.Adapted[0].Unit.Source)
	c.Adapted[0].Unit.ID = id
	c.TranslationPackages[0].Units[0].Unit.ID = id
	c.TranslationScope = []string{id}
	checkpointGenerate(t, root, c, []string{id})
	futureSnapshot(t, root, c, "ordinary-before")
	futureRecord(t, root, c, "ordinary-before", "", "B", "Synthetic ordinary wording finding.", []string{id})
	e, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: "zh-CN", Generator: RetranslationGeneratorChatGPT, UnitIDs: []string{id}, AllowReexport: true, PreviousSnapshotID: "ordinary-before"})
	if err != nil {
		t.Fatal(err)
	}
	bundle, gm, err := ExportTranslationUnitGenerationBundle(root, c, GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	_, files, err := readGenerationBundle(bundle)
	if err != nil {
		t.Fatal(err)
	}
	futureImport(t, root, c, bundle, map[string][]byte{id: files["formal/protected-candidates/"+filepath.Base(gm.ExpectedOutputs[0].BundlePath)]})
	if r, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: "zh-CN", BatchID: e.BatchID}); err != nil || r.ValidationPassed != 1 {
		t.Fatal(r, err)
	}
	const historical = "ordinary-independent-a"
	s := futureSnapshot(t, root, c, historical)
	futureRecord(t, root, c, historical, "ordinary-before", "A", "", []string{id})
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: historical}); err != nil {
		t.Fatal(err)
	}
	const current = "ordinary-zero-review-carry"
	futureSnapshot(t, root, c, current)
	if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: current, PreviousSnapshotID: historical}); err != nil {
		t.Fatal(err)
	}
	sp := "data/quality-check-snapshots/zh-CN/" + s.SnapshotID + "/manifest.json"
	ip := "data/retranslation-runs/zh-CN/" + e.BatchID + "/generation-imports/initial-manifest.json"
	o := LegacyGenerationProvenanceOptions{Locale: "zh-CN", ContentPackage: c.TranslationPackages[0].ID, BatchID: e.BatchID, UnitID: id, CurrentUnitID: id, Attempt: 1, TaskKind: "translation-unit-revision", ImportReceipt: GlossaryArchiveReference{ip, sum(mustReadAuthorizationFixture(t, root, ip))}, OriginalBundleSHA256: sum(bundle), PreviousSnapshotID: historical, SnapshotSHA256: sum(mustReadAuthorizationFixture(t, root, sp))}
	if err := os.Remove(filepath.Join(root, importedGenerationArchive(o.Locale, o.OriginalBundleSHA256))); err != nil {
		t.Fatal(err)
	}
	return root, c, o, bundle, current
}

func TestSameUnitLegacyFinalizationSelector(t *testing.T) {
	root, c, o, archive, current := sameUnitLegacyFixture(t)
	plan, err := PrepareLegacyGenerationProvenance(root, c, o, false, "")
	if err != nil || plan.Recorded || plan.Mutation != "none" {
		t.Fatal("ordinary same-unit inspection", plan, err)
	}
	r := plan.PlannedReceipt
	if r.Schema != LegacyGenerationProvenanceSchema || r.Reconciliation != (GlossaryArchiveReference{}) || r.SemanticReceipt != (GlossaryArchiveReference{}) || r.SemanticBundle != (GlossaryArchiveReference{}) || r.SemanticDecision != (GlossaryArchiveReference{}) || r.HistoricalRepresentation != (GlossaryArchiveReference{}) || r.ProofAlgorithm != "ordinary-same-unit-surviving-import/v1" {
		t.Fatal("same-unit receipt fabricated replacement/semantic evidence", r)
	}
	// No authority namespace exists, nor may inspection create one.
	if _, err := os.Lstat(filepath.Join(root, "data/generation-provenance-authorities")); !os.IsNotExist(err) {
		t.Fatal("readonly inspection wrote authority", err)
	}
	assess := func() (*CurrentTranslationAuthorization, error) {
		return AssessCurrentTranslation(root, c, o.Locale, current)
	}
	for _, unrelated := range []bool{false, true} {
		if unrelated {
			writeSnapshotSource(t, root, legacyProvenancePath(o.Locale, sum([]byte("unrelated authority"))), []byte("{must not be scanned}\n"))
		}
		if _, err := assess(); err == nil || !strings.Contains(err.Error(), "missing deterministic same-unit legacy authority") || !strings.Contains(err.Error(), plan.PlannedPath) || !strings.Contains(err.Error(), plan.Identity) {
			t.Fatal("missing exact authority was discovered/bypassed", err)
		}
	}
	if err := os.Remove(filepath.Join(root, legacyProvenancePath(o.Locale, sum([]byte("unrelated authority"))))); err != nil {
		t.Fatal(err)
	}
	// Explicit synthetic record is separate from the readonly consumer.
	recorded, err := PrepareLegacyGenerationProvenance(root, c, o, true, plan.Identity)
	if err != nil {
		t.Fatal(err)
	}
	ref := GlossaryArchiveReference{recorded.ReceiptPath, recorded.ReceiptSHA256}
	if _, err := VerifyLegacyGenerationProvenance(root, c, ref, o); err != nil {
		t.Fatal(err)
	}
	a, err := assess()
	if err != nil || !a.Ready() || a.Units[0].Validation != "passed" {
		t.Fatal("same-unit historical A carry blocked", a, err)
	}
	found := false
	bound, err := bindHistoricalInvocationProvenance(root, c, &a.Historical)
	if err != nil {
		t.Fatal(err)
	}
	for _, dep := range bound.proof.References {
		found = found || dep == ref
	}
	if !found || a.Historical.Finalization.Units[0].SourceSnapshotID != o.PreviousSnapshotID {
		t.Fatal("authority or original A omitted from consumer proof")
	}
	for _, dep := range a.Historical.References {
		if dep == ref {
			t.Fatal("same-unit consumer authority persisted into original A")
		}
	}
	before := mustReadAuthorizationFixture(t, root, ref.Path)
	writeSnapshotSource(t, root, ref.Path, append(bytes.Clone(before), ' '))
	if _, err := assess(); err == nil {
		t.Fatal("tampered exact recorded authority accepted")
	}
	writeSnapshotSource(t, root, ref.Path, before)
	qcPath := "data/quality-check-snapshots/" + o.Locale + "/" + o.PreviousSnapshotID + "/quality-check-results.json"
	qcBytes := mustReadAuthorizationFixture(t, root, qcPath)
	writeSnapshotSource(t, root, qcPath, append(bytes.Clone(qcBytes), ' '))
	if _, err := assess(); err == nil {
		t.Fatal("tampered immutable historical A accepted")
	}
	writeSnapshotSource(t, root, qcPath, qcBytes)
	if _, checkpoint, err := EstablishCurrentTranslationAuthorization(root, c, o.Locale, current); err != nil {
		t.Fatal("same-unit current checkpoint", err)
	} else if _, err := CheckCurrentTranslationAuthorization(root, c, checkpoint); err != nil {
		t.Fatal("sealed same-unit current assessment", err)
	}
	original := c.Adapted[0].Adapter
	c.Adapted[0].Adapter = authorizationRepresentationEpoch{futureCardAdapter: original.(futureCardAdapter), reject: true}
	c.TranslationPackages[0].Units[0].Adapter = c.Adapted[0].Adapter
	if failed, err := assess(); err != nil || failed.Affected != 1 || failed.Units[0].Validation != "failed" || !strings.Contains(strings.Join(failed.Units[0].Reasons, ";"), "current_validation_failed: synthetic active canonical validation failure") {
		t.Fatal("legacy authority changed active validator semantics", failed, err)
	}
	c.Adapted[0].Adapter = original
	c.TranslationPackages[0].Units[0].Adapter = original
	wrong := o
	wrong.PreviousSnapshotID = current
	if _, err := VerifyLegacyGenerationProvenance(root, c, ref, wrong); err == nil {
		t.Fatal("authority reused for different requested options")
	}
	// Stronger archive evidence remains mandatory when it returns.
	path := importedGenerationArchive(o.Locale, o.OriginalBundleSHA256)
	writeSnapshotSource(t, root, path, []byte("corrupt archive"))
	if _, err := assess(); err == nil {
		t.Fatal("present corrupt archive fell back to legacy")
	}
	writeSnapshotSource(t, root, path, archive)
	v, err := VerifyLegacyGenerationProvenance(root, c, ref, o)
	if err != nil || v.ProvenanceSource != "normal-archive" {
		t.Fatal("normal archive priority", v, err)
	}
	if _, err := PrepareLegacyGenerationProvenance(root, c, o, false, ""); err == nil || !strings.Contains(err.Error(), "normal archive") {
		t.Fatal("archive-present legacy inspection accepted", err)
	}
	if a, err := assess(); err != nil || !a.Ready() {
		t.Fatal("normal accepted invocation", a, err)
	}
}

func TestSameUnitLegacyProvenanceFrozenSnapshotBinding(t *testing.T) {
	const locale = "zh-CN"
	root, current, _, plan, applied, appliedBytes := authorizationMachineFixtureSize(t, 2, 1)
	frozen, err := current.ReplacementResolver(root, current, plan.Receipt.Options.HistoricalDocuments)
	if err != nil {
		t.Fatal(err)
	}
	const historicalID = "same-unit-frozen-package"
	s, path, err := CreateQualityCheckCandidateSnapshot(root, frozen.HistoricalCatalog, QualityCheckSnapshotOptions{
		Locale: locale, SnapshotID: historicalID, ContentPackage: plan.Receipt.Options.Package,
	})
	if err != nil {
		t.Fatal(err)
	}
	u := s.Units[0]
	if s.ContentPackage == nil || len(s.Units) != 2 || u.UnitID != current.TranslationScope[0] || s.Units[1].UnitID == current.TranslationScope[1] {
		t.Fatal("fixture requires an ordinary unchanged Unit and a representation successor sibling")
	}
	futureRecord(t, root, frozen.HistoricalCatalog, historicalID, "", "A", "", []string{u.UnitID})
	var imported GenerationResultBundleManifest
	importPath := "data/retranslation-runs/" + locale + "/" + u.SelectedBatchID + "/generation-imports/initial-manifest.json"
	importBytes := mustReadAuthorizationFixture(t, root, importPath)
	if err := json.Unmarshal(importBytes, &imported); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, importedGenerationArchive(locale, imported.GenerationBundleSHA256))); err != nil {
		t.Fatal(err)
	}
	o := LegacyGenerationProvenanceOptions{
		Locale: locale, ContentPackage: s.ContentPackage.ID, BatchID: u.SelectedBatchID,
		UnitID: u.UnitID, CurrentUnitID: u.UnitID, Attempt: u.Attempt, TaskKind: imported.TaskKind,
		PreviousSnapshotID: s.SnapshotID, OriginalBundleSHA256: imported.GenerationBundleSHA256,
		ImportReceipt: GlossaryArchiveReference{Path: importPath, SHA256: sum(importBytes)},
	}
	o.SnapshotSHA256 = sum(mustReadAuthorizationFixture(t, root, path))
	if err := checkSnapshotPackageBinding(root, current, s, false); err == nil {
		t.Fatal("strict package binding accepted the current sibling's Unit ID")
	}
	build := func() (*LegacyGenerationProvenance, error) {
		return buildSameUnitLegacyGenerationProvenance(root, current, o)
	}
	proof, err := build()
	if err != nil {
		t.Fatal("native successor evidence did not restore the same-unit historical binding", err)
	}
	for _, expected := range []GlossaryArchiveReference{applied, plan.Receipt.Options.HistoricalDocuments, plan.Receipt.Units[0].Validation} {
		found := false
		for _, dep := range proof.Dependencies {
			found = found || (dep.Path == expected.Path && dep.SHA256 == expected.SHA256 && dep.Size > 0)
		}
		if !found {
			t.Fatalf("representation dependency missing from proof: %s", expected.Path)
		}
	}
	for _, name := range []string{"missing", "tampered"} {
		t.Run(name, func(t *testing.T) {
			defer writeSnapshotSource(t, root, applied.Path, appliedBytes)
			if name == "missing" {
				if err := os.Remove(filepath.Join(root, applied.Path)); err != nil {
					t.Fatal(err)
				}
			} else {
				writeSnapshotSource(t, root, applied.Path, append(bytes.Clone(appliedBytes), '\n'))
			}
			if _, err := build(); err == nil {
				t.Fatal("unverified applied reconciliation accepted")
			}
			if err := verifyLegacyDependencies(root, proof); err == nil {
				t.Fatal("previously bound proof accepted drifted representation dependency")
			}
		})
	}
}

func TestSameUnitLegacyProvenanceRejectsInvalidEvidence(t *testing.T) {
	root, c, o, _, current := sameUnitLegacyFixture(t)
	plan, err := PrepareLegacyGenerationProvenance(root, c, o, false, "")
	if err != nil {
		t.Fatal(err)
	}
	r := plan.PlannedReceipt
	for name, path := range map[string]string{"candidate": r.Candidate.Path, "raw": r.Raw.Path, "input": r.HistoricalInput.Path, "source": r.CurrentSource.Path, "import": o.ImportReceipt.Path, "QC": "data/quality-check-snapshots/" + o.Locale + "/" + o.PreviousSnapshotID + "/quality-check-results.json"} {
		t.Run(name, func(t *testing.T) {
			before := mustReadAuthorizationFixture(t, root, path)
			defer writeSnapshotSource(t, root, path, before)
			writeSnapshotSource(t, root, path, append(bytes.Clone(before), ' '))
			if _, err := PrepareLegacyGenerationProvenance(root, c, o, false, ""); err == nil && name != "QC" {
				t.Fatal("tampered surviving evidence accepted")
			}
			if name == "QC" {
				var qc QualityCheckResults
				if err := json.Unmarshal(before, &qc); err != nil {
					t.Fatal(err)
				}
				qc.Results[0].Rating, qc.Results[0].Finding = "B", "Synthetic unresolved finding."
				writeSnapshotSource(t, root, path, mustJSON(qc))
				if _, err := PrepareLegacyGenerationProvenance(root, c, o, false, ""); err == nil {
					t.Fatal("historical non-A accepted")
				}
			}
		})
	}
	for _, field := range []string{"hash", "size"} {
		t.Run("output-"+field, func(t *testing.T) {
			before := mustReadAuthorizationFixture(t, root, o.ImportReceipt.Path)
			defer writeSnapshotSource(t, root, o.ImportReceipt.Path, before)
			var imported GenerationResultBundleManifest
			json.Unmarshal(before, &imported)
			if field == "hash" {
				imported.Outputs[0].SHA256 = sum([]byte("wrong raw"))
			} else {
				imported.Outputs[0].Size++
			}
			data := mustJSON(imported)
			writeSnapshotSource(t, root, o.ImportReceipt.Path, data)
			want := o
			want.ImportReceipt.SHA256 = sum(data)
			if _, err := PrepareLegacyGenerationProvenance(root, c, want, false, ""); err == nil {
				t.Fatal("output hash/size mismatch accepted")
			}
		})
	}
	wrong := o
	wrong.CurrentUnitID = sum([]byte("different current Unit"))
	if _, err := PrepareLegacyGenerationProvenance(root, c, wrong, false, ""); err == nil {
		t.Fatal("different Units without reconciliation accepted")
	}
	proof, err := VerifyHistoricalQualityCheckFinalization(root, o.Locale, current, c)
	if err != nil {
		t.Fatal(err)
	}
	importBytes := mustReadAuthorizationFixture(t, root, o.ImportReceipt.Path)
	var imported GenerationResultBundleManifest
	json.Unmarshal(importBytes, &imported)
	accepted := proof.Finalization.Units[0]
	accepted.SourceSnapshotID = current
	if _, err := sameUnitFinalizationLegacyInvocation(root, c, proof, accepted, imported); err == nil {
		t.Fatal("circular current finalization selected as historical A")
	}
	accepted.SourceSnapshotID = "absent-source-snapshot"
	if _, err := sameUnitFinalizationLegacyInvocation(root, c, proof, accepted, imported); err == nil {
		t.Fatal("unbound/missing source Snapshot accepted")
	}
	alias := *proof
	alias.Finalization.SnapshotID = "later-current-snapshot"
	accepted.SourceSnapshotID = current // existing zero-review carry, no real A row
	if _, err := sameUnitFinalizationLegacyInvocation(root, c, &alias, accepted, imported); err == nil {
		t.Fatal("zero-review source substituted for independent A")
	}
	qcPath := "data/quality-check-snapshots/" + o.Locale + "/" + o.PreviousSnapshotID + "/quality-check-results.json"
	qcBytes := mustReadAuthorizationFixture(t, root, qcPath)
	if err := os.Remove(filepath.Join(root, qcPath)); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepareLegacyGenerationProvenance(root, c, o, false, ""); err == nil {
		t.Fatal("missing historical A proof accepted")
	}
	writeSnapshotSource(t, root, qcPath, qcBytes)
	sp := "data/quality-check-snapshots/" + o.Locale + "/" + o.PreviousSnapshotID + "/manifest.json"
	for _, kind := range []string{"batch", "candidate", "validation", "reconciliation"} {
		t.Run("Snapshot-"+kind, func(t *testing.T) {
			before := mustReadAuthorizationFixture(t, root, sp)
			defer writeSnapshotSource(t, root, sp, before)
			var s QualityCheckSnapshotManifest
			json.Unmarshal(before, &s)
			switch kind {
			case "batch":
				s.Units[0].SelectedBatchID = "chatgpt-zh-CN-999"
			case "candidate":
				s.Units[0].CandidateSHA256 = sum([]byte("different candidate"))
			case "validation":
				s.Units[0].ValidationSHA256 = sum([]byte("different validation"))
			case "reconciliation":
				s.Units[0].RepresentationReconciliation = &GlossaryArchiveReference{Path: "unrelated.json", SHA256: sum([]byte("unrelated"))}
			}
			data := mustJSON(s)
			writeSnapshotSource(t, root, sp, data)
			var qc QualityCheckResults
			json.Unmarshal(qcBytes, &qc)
			qc.SnapshotManifestSHA256 = sum(data)
			changedQC := mustJSON(qc)
			writeSnapshotSource(t, root, qcPath, changedQC)
			defer writeSnapshotSource(t, root, qcPath, qcBytes)
			frozen := *proof
			frozen.References = append([]GlossaryArchiveReference(nil), proof.References...)
			for i := range frozen.References {
				if frozen.References[i].Path == sp {
					frozen.References[i].SHA256 = sum(data)
				}
				if frozen.References[i].Path == qcPath {
					frozen.References[i].SHA256 = sum(changedQC)
				}
			}
			if _, err := sameUnitFinalizationLegacyInvocation(root, c, &frozen, proof.Finalization.Units[0], imported); err == nil {
				t.Fatal("substituted historical selection accepted")
			}
			want := o
			want.SnapshotSHA256 = sum(data)
			if _, err := PrepareLegacyGenerationProvenance(root, c, want, false, ""); err == nil {
				t.Fatal("invalid same-unit Snapshot accepted")
			}
		})
	}
}

func TestSnapshotMembershipSameUnitLegacyProvenanceOwner(t *testing.T) {
	root, old, options, _, snapshot := sameUnitLegacyFixture(t)
	_, oldAuthority, oldScope, _, err := translationAuthorizationScope(old)
	if err != nil {
		t.Fatal(err)
	}
	historical := old.TranslationPackages[0]
	historical.AuthoritySHA256 = oldAuthority
	_, extra, _ := futureContentFixtureSize(t, 2)
	sibling := extra.TranslationPackages[0].Units[1]
	writeSnapshotSource(t, root, sibling.Unit.SourcePath, sibling.Unit.Source)
	other := TranslationPackageDescriptor{ID: "additional-pages", AuthoritySHA256: sum([]byte("additional pages")), Units: []AdaptedTranslationUnit{sibling}}
	current := &Catalog{HistoricalTranslationPackages: []TranslationPackageDescriptor{historical, other}}
	pkg := TranslationPackageDescriptor{
		ID: historical.ID, AuthoritySHA256: sum([]byte("composed package")),
		Units: []AdaptedTranslationUnit{historical.Units[0], sibling},
		Membership: &TranslationPackageMembership{
			Predecessors: []TranslationPackagePredecessor{{historical.ID, historical.AuthoritySHA256}, {other.ID, other.AuthoritySHA256}},
			References:   []GlossaryArchiveReference{{historical.Units[0].Unit.SourcePath, historical.Units[0].Unit.SourceSHA256}},
		},
	}
	if err := current.RegisterTranslationPackage(pkg); err != nil {
		t.Fatal(err)
	}
	if err := current.UseTranslationPackage(pkg.ID); err != nil {
		t.Fatal(err)
	}
	members, _, err := snapshotMembershipCatalogs(root, current)
	if err != nil {
		t.Fatal(err)
	}
	member := members[options.UnitID]
	inspection, err := PrepareLegacyGenerationProvenance(root, current, options, false, "")
	if err != nil {
		t.Fatal(err)
	}
	memberPlan, err := PrepareLegacyGenerationProvenance(root, member, options, false, "")
	if err != nil {
		t.Fatal(err)
	}
	if inspection.Identity == memberPlan.Identity || inspection.PlannedReceipt.PackageAuthority == memberPlan.PlannedReceipt.PackageAuthority ||
		inspection.PlannedReceipt.PackageScope == memberPlan.PlannedReceipt.PackageScope ||
		len(inspection.PlannedReceipt.Dependencies) != len(memberPlan.PlannedReceipt.Dependencies)+1 {
		t.Fatal("fixture must reproduce two identities for the same exact invocation")
	}
	if _, err := AssessCurrentTranslation(root, member, options.Locale, snapshot); err == nil || !strings.Contains(err.Error(), memberPlan.Identity) {
		t.Fatal("standalone member assessment must retain its exact scope", err)
	}

	// Install only the valid inspection bytes in the disposable repository.
	ref := GlossaryArchiveReference{Path: inspection.PlannedPath, SHA256: sum(append(mustJSON(inspection.PlannedReceipt), '\n'))}
	receipt := append(mustJSON(inspection.PlannedReceipt), '\n')
	writeSnapshotSource(t, root, ref.Path, receipt)
	latest, err := selectLatestRetranslationUnits(root, current, options.Locale)
	if err != nil {
		t.Fatal(err)
	}
	proofs, check, err := snapshotMembershipAssessments(root, options.Locale, current, members, latest)
	if err != nil {
		t.Fatal("Snapshot member selection could not consume the current package receipt", err)
	}
	proof := proofs[member]
	if proof == nil || !proof.authorization.Ready() || proof.authorization.ScopeIdentity != oldScope ||
		proof.authorization.PackageAuthoritySHA != oldAuthority || len(proof.authorization.Units) != 1 ||
		len(proof.historical.legacy) != 1 || proof.historical.legacy[0].ref != ref {
		t.Fatal("current provenance changed the historical eligibility scope")
	}
	g, err := LoadGlossary(root, options.Locale)
	if err != nil {
		t.Fatal(err)
	}
	u, err := current.Unit(options.UnitID)
	if err != nil {
		t.Fatal(err)
	}
	choice := latest.selectedByID[u.ID]
	validate := func() error {
		_, err := validateSnapshotMembershipCandidate(root, current, options.Locale, g, u, choice, nil, members, proofs, nil)
		return err
	}
	if err := validate(); err != nil {
		t.Fatal("Snapshot candidate must freshly check its selected provenance", err)
	}
	if err := check(); err != nil {
		t.Fatal("pre-publication assessment changed", err)
	}
	if _, err := os.Lstat(filepath.Join(root, memberPlan.PlannedPath)); !os.IsNotExist(err) {
		t.Fatal("Snapshot created an authority for the membership projection", err)
	}

	if _, err := VerifyLegacyGenerationProvenance(root, member, ref, options); err == nil {
		t.Fatal("receipt accepted under the wrong complete package scope")
	}
	wrong := options
	wrong.UnitID, wrong.CurrentUnitID = sum([]byte("foreign Unit")), sum([]byte("foreign Unit"))
	if _, err := VerifyLegacyGenerationProvenance(root, current, ref, wrong); err == nil {
		t.Fatal("receipt accepted for a different Unit")
	}
	writeSnapshotSource(t, root, ref.Path, append(bytes.Clone(receipt), ' '))
	if err := validate(); err == nil {
		t.Fatal("Snapshot accepted a changed receipt after assessment")
	}
	writeSnapshotSource(t, root, ref.Path, receipt)
	writeSnapshotSource(t, root, sibling.Unit.SourcePath, append(bytes.Clone(sibling.Unit.Source), '\n'))
	if err := check(); err == nil {
		t.Fatal("pre-publication recheck ignored drift in the complete current package")
	}
}
