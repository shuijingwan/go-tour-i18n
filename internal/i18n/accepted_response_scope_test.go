package i18n

import (
	"bytes"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

func TestQC019AcceptedResponseUsesVerifiedEventCatalog(t *testing.T) {
	testQC014SuccessorAcceptedResponse(t, "learn-docs-v1-qc-019")
}

func TestQC017AcceptedResponseUsesVerifiedEventCatalog(t *testing.T) {
	testQC014SuccessorAcceptedResponse(t, "learn-docs-v1-qc-017")
}

func testQC014SuccessorAcceptedResponse(t *testing.T, snapshotID string) {
	t.Helper()
	root := t.TempDir()
	qc017 := snapshotID == "learn-docs-v1-qc-017"
	selectedIndex, receiptID := 46, "fixture"
	replacementID := "replacement-unit-26"
	if qc017 {
		selectedIndex, receiptID = 1, "learn-docs-qc014-machine-successors"
		replacementID = "99bcfc67d240232a8ae7ad829fcd765e1343185e205b4e48c1f0605b72ed7be1"
	}
	writeRef := func(path string, data []byte) GlossaryArchiveReference {
		t.Helper()
		writeSnapshotSource(t, root, path, data)
		return GlossaryArchiveReference{Path: path, SHA256: sum(data)}
	}
	catalog := func(d TranslationPackageDescriptor) *Catalog {
		t.Helper()
		c := &Catalog{}
		if err := c.RegisterTranslationPackage(d); err != nil {
			t.Fatal(err)
		}
		if err := c.UseTranslationPackage(d.ID); err != nil {
			t.Fatal(err)
		}
		return c
	}
	d := TranslationPackageDescriptor{ID: consumedFreshPackage, AuthoritySHA256: sum([]byte("historical membership"))}
	s := QualityCheckSnapshotManifest{SchemaVersion: QualityCheckSnapshotSchemaVersion, SnapshotID: snapshotID, Locale: consumedFreshLocale,
		GlossaryPath: glossaryReviewGlossaryPath(consumedFreshLocale), GlossarySHA256: sum(nil), UnitCount: 49, PageCount: 49}
	for i := 1; i <= s.UnitCount; i++ {
		id := fmt.Sprintf("historical-unit-%d", i)
		if qc017 && i == 26 {
			id = "dd353848a883a0ce4efa4a6c72b49d08551f13701c8b98b35520092d45c6ebbe"
		}
		source := []byte(id)
		ref := writeRef(fmt.Sprintf("fixtures/page-%d.xml", i), source)
		d.Units = append(d.Units, AdaptedTranslationUnit{
			Unit:        TranslationUnit{ID: id, Kind: UnitKindPage, SourcePath: ref.Path, SourceSHA256: ref.SHA256, Source: source},
			Adapter:     futureCardAdapter{futureCard{ID: id, Href: "https://example.invalid/", Heading: "Heading", Message: "Message"}},
			StableIndex: i, Route: fmt.Sprintf("/fixture/%d", i),
		})
		s.Units = append(s.Units, QualityCheckSnapshotUnit{Index: i, UnitID: id, UnitKind: UnitKindPage, SourcePath: ref.Path, SourceSHA256: ref.SHA256,
			SelectedBatchID: "chatgpt-zh-CN-054", Attempt: 1, CandidatePath: "candidate", CandidateSHA256: sum(nil), ValidationPath: "validation", ValidationSHA256: sum(nil)})
	}
	oldDescriptor, currentMember := d, d
	oldDescriptor.Units, currentMember.Units = slices.Clone(d.Units), slices.Clone(d.Units)
	oldDescriptor.Units[0].Unit.ID = "original-unit-1"
	d.Units[0].Adapter = authorizationMachineCard{d.Units[0].Adapter.(futureCardAdapter)}
	currentMember.Units[0] = d.Units[0]
	currentMember.Units[25].Unit.ID = replacementID
	currentMember.Units[selectedIndex].Adapter = acceptedResponseRejectAdapter{d.Units[selectedIndex].Adapter}
	event := catalog(d)
	current, sibling := expandedMachinePackage(t, root, catalog(currentMember), 2)
	if qc017 {
		event.HistoricalTranslationPackages = []TranslationPackageDescriptor{currentMember, sibling}
	}
	membershipRef := writeRef("fixtures/membership.json", []byte("membership authority"))
	current.TranslationPackages[0].Membership = &TranslationPackageMembership{
		Predecessors: []TranslationPackagePredecessor{{ID: d.ID, AuthoritySHA256: d.AuthoritySHA256}, {ID: sibling.ID, AuthoritySHA256: sibling.AuthoritySHA256}},
		References:   []GlossaryArchiveReference{membershipRef},
	}
	oldInput, _, _ := oldDescriptor.Units[0].Adapter.ProtectedInput(&Glossary{})
	eventInput, _, _ := d.Units[0].Adapter.ProtectedInput(&Glossary{})
	mapping := TranslationUnitReplacement{
		OldUnitID: oldDescriptor.Units[0].Unit.ID, CurrentUnitID: d.Units[0].Unit.ID, Package: d.ID, PackageSHA256: d.AuthoritySHA256,
		SourcePath: d.Units[0].Unit.SourcePath, SourceSHA256: d.Units[0].Unit.SourceSHA256, StableIndex: 1, Route: d.Units[0].Route,
		OldInputSHA256: sum(canonicalizeRetranslationArtifactEOF([]byte(oldInput))), CurrentInputSHA256: sum(canonicalizeRetranslationArtifactEOF([]byte(eventInput))),
		ReconciliationSHA256: sum([]byte("fixture mapping")),
	}
	receipt := RepresentationReconciliation{Schema: representationReconciliationSchema,
		Options: RepresentationReconciliationOptions{Locale: s.Locale, Package: d.ID, PreviousSnapshotID: "learn-docs-v1-qc-014", ReconciliationID: receiptID,
			HistoricalDocuments: writeRef("fixtures/history.json", []byte("historical representation authority"))},
		Snapshot: writeRef("fixtures/qc014.json", []byte("historical snapshot")),
		Units:    []RepresentationMachineUnit{{Replacement: mapping}},
	}
	receipt.Identity = machineReceiptIdentity(receipt)
	receiptRef := writeRef(machineReceiptPath(receipt.Options), mustJSON(receipt))
	s.Units[0].RepresentationReconciliation = &receiptRef
	path := "data/quality-check-snapshots/" + s.Locale + "/" + snapshotID + "/manifest.json"
	writeRef(path, mustJSON(s))
	predecessorRef := writeRef("fixtures/continuation.json", []byte("verified continuation authority"))
	predecessor := *current
	predecessor.ReplacementResolver = func(_ string, owner *Catalog, ref GlossaryArchiveReference) (*TranslationUnitReplacementResolution, error) {
		if owner != &predecessor || ref != receipt.Options.HistoricalDocuments {
			return nil, fmt.Errorf("unrelated predecessor context")
		}
		return &TranslationUnitReplacementResolution{HistoricalCatalog: catalog(oldDescriptor), EventCatalog: event,
			Units: map[string]TranslationUnitReplacement{mapping.OldUnitID: mapping}, SuccessorReferences: []GlossaryArchiveReference{membershipRef}}, nil
	}
	u := s.Units[selectedIndex]
	record := RetranslationBatchUnit{UnitID: u.UnitID, UnitKind: u.UnitKind, SourcePath: u.SourcePath, SourceSHA256: u.SourceSHA256, PreviousSnapshotID: snapshotID}
	members, _, err := snapshotMembershipCatalogs(root, current)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := readQualityCheckSnapshot(root, s.Locale, snapshotID, false, members[u.UnitID]); err == nil || !strings.Contains(err.Error(), "index=26") {
		t.Fatal("former member scope did not reproduce the mismatch", err)
	}
	if _, _, err := acceptedResponseCatalog(root, current, s.Locale, record); err == nil {
		t.Fatal("unverified event Catalog admitted")
	}
	current.CandidateSnapshotConsumedFresh = &consumedFreshPrepared{
		proof:        &consumedFreshAuthorityReceipt{Locale: s.Locale, Package: QualityCheckSnapshotPackage{ID: d.ID}},
		verifiedRoot: root, predecessor: &predecessor, predecessorRefs: []GlossaryArchiveReference{predecessorRef},
	}
	got, check, err := acceptedResponseCatalog(root, current, s.Locale, record)
	if err != nil || got == nil {
		t.Fatal("QC014 event Catalog was not selected", err)
	}
	if qc017 {
		if !reflect.DeepEqual(got.TranslationPackages, event.TranslationPackages) || !slices.Equal(got.TranslationScope, event.TranslationScope) {
			t.Fatal("QC017 historical view changed the event descriptor")
		}
		if !reflect.DeepEqual(got.HistoricalTranslationPackages, []TranslationPackageDescriptor{sibling}) ||
			!reflect.DeepEqual(event.HistoricalTranslationPackages, []TranslationPackageDescriptor{currentMember, sibling}) {
			t.Fatal("QC017 historical view did not isolate the competing descriptor")
		}
		if scoped, registered, err := selectTranslationPackageScope(got, s.Units); err != nil || !registered || !slices.Equal(scoped.TranslationScope, got.TranslationScope) {
			t.Fatal("QC017 event scope could not be reselected", err)
		}
		resolution, err := replacementResolutionInWorld(root, got, &TranslationUnitReplacementContext{HistoricalDocuments: receipt.Options.HistoricalDocuments}, true)
		if err != nil || resolution.EventCatalog != event || resolution.Units[mapping.OldUnitID] != mapping {
			t.Fatal("QC017 resolver did not use the verified predecessor owner", err)
		}
	} else if got != event {
		t.Fatal("QC019 did not retain the original event Catalog")
	}
	frozen, err := readQualityCheckSnapshot(root, s.Locale, snapshotID, false, got)
	if err != nil || !reflect.DeepEqual(frozen, &s) {
		t.Fatal("strict Snapshot reader did not retain all 49 ordered units", err)
	}
	for i, snapshot := range s.Units {
		u, err := got.Unit(got.TranslationScope[i])
		if err != nil || u.ID != snapshot.UnitID || u.SourcePath != snapshot.SourcePath || u.SourceSHA256 != snapshot.SourceSHA256 {
			t.Fatalf("historical descriptor mismatch at index %d: %v", i+1, err)
		}
	}
	currentUnit, err := current.Unit(u.UnitID)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := currentUnit.Adapter.(acceptedResponseRejectAdapter); !ok || len(current.TranslationScope) != 51 ||
		current.TranslationScope[25] != replacementID || got.TranslationScope[25] != s.Units[25].UnitID {
		t.Fatal("historical decoder selection changed the complete current validator scope")
	}
	for _, tc := range []struct{ name, path string }{{"predecessor", predecessorRef.Path}, {"receipt", receiptRef.Path}, {"source", s.Units[25].SourcePath}} {
		t.Run(tc.name, func(t *testing.T) {
			original, err := readSnapshotReferencedFile(root, tc.path)
			if err != nil {
				t.Fatal(err)
			}
			writeRef(tc.path, append(bytes.Clone(original), ' '))
			defer writeRef(tc.path, original)
			if check() == nil {
				t.Fatal("historical proof recheck accepted edited evidence")
			}
			if _, _, err := acceptedResponseCatalog(root, current, s.Locale, record); err == nil {
				t.Fatal("edited historical proof admitted on fresh read")
			}
		})
	}
	if qc017 {
		t.Run("different-reconciliation-for-qc014", func(t *testing.T) {
			other := receipt
			other.Options.ReconciliationID = "another-qc014-reconciliation"
			other.Identity = machineReceiptIdentity(other)
			otherRef := writeRef(machineReceiptPath(other.Options), mustJSON(other))
			changed := s
			changed.Units = slices.Clone(s.Units)
			changed.Units[0].RepresentationReconciliation = &otherRef
			writeRef(path, mustJSON(changed))
			t.Cleanup(func() { writeRef(path, mustJSON(s)) })
			if _, _, err := acceptedResponseCatalog(root, current, s.Locale, record); err == nil || !strings.Contains(err.Error(), "requires the applied QC014 machine receipt") {
				t.Fatal("substituted receipt did not fail at the QC014 binding", err)
			}
		})
		for _, tc := range []struct {
			name   string
			change func(*TranslationPackageDescriptor)
		}{
			{"missing-unit", func(d *TranslationPackageDescriptor) { d.Units = d.Units[:48] }},
			{"extra-unit", func(d *TranslationPackageDescriptor) {
				extra := d.Units[48]
				extra.StableIndex, extra.Unit.ID, extra.Unit.SourcePath = 50, "extra-unit", "fixtures/page-50.xml"
				d.Units = append(d.Units, extra)
			}},
			{"wrong-order", func(d *TranslationPackageDescriptor) {
				d.Units[25].StableIndex, d.Units[26].StableIndex = d.Units[26].StableIndex, d.Units[25].StableIndex
			}},
			{"wrong-unit-id", func(d *TranslationPackageDescriptor) { d.Units[25].Unit.ID = replacementID }},
			{"wrong-source-path", func(d *TranslationPackageDescriptor) { d.Units[25].Unit.SourcePath = "fixtures/wrong-page.xml" }},
			{"wrong-source-sha", func(d *TranslationPackageDescriptor) {
				u := &d.Units[25].Unit
				u.Source = []byte("different source")
				u.SourceSHA256 = sum(u.Source)
			}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				original := event
				t.Cleanup(func() { event = original })
				changed := d
				changed.Units = slices.Clone(d.Units)
				tc.change(&changed)
				event = catalog(changed)
				if _, _, err := acceptedResponseCatalog(root, current, s.Locale, record); err == nil || !strings.Contains(err.Error(), "response event Catalog") {
					t.Fatal("invalid event inventory did not fail at the event Catalog binding", err)
				}
			})
		}
	}
	foreign := *event
	foreign.TranslationPackages = slices.Clone(event.TranslationPackages)
	foreign.TranslationPackages[0].AuthoritySHA256 = sum([]byte("unrelated authority"))
	event = &foreign
	if _, _, err := acceptedResponseCatalog(root, current, s.Locale, record); err == nil {
		t.Fatal("unrelated event authority admitted")
	}
}

func TestAcceptedResponseMembershipScope(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, old, original, plan, _, _ := authorizationMachineFixtureSize(t, 49)
	resolution, err := old.ReplacementResolver(root, old, plan.Receipt.Options.HistoricalDocuments)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := FinalizeQualityCheck(root, resolution.HistoricalCatalog, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: original.SnapshotID}); err != nil {
		t.Fatal(err)
	}
	s := futureSnapshot(t, root, old, "accepted-response-old")
	if _, _, err := FinalizeQualityCheck(root, old, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: s.SnapshotID, PreviousSnapshotID: original.SnapshotID}); err != nil {
		t.Fatal(err)
	}
	current, added := expandedMachinePackage(t, root, old, 2)
	decl := TranslationPackageMembership{Predecessors: []TranslationPackagePredecessor{
		{ID: old.TranslationPackages[0].ID, AuthoritySHA256: old.TranslationPackages[0].AuthoritySHA256},
		{ID: added.ID, AuthoritySHA256: added.AuthoritySHA256},
	}}
	data := mustJSON(decl)
	writeSnapshotSource(t, root, "fixtures/accepted-response-membership.json", data)
	decl.References = []GlossaryArchiveReference{{Path: "fixtures/accepted-response-membership.json", SHA256: sum(data)}}
	current.TranslationPackages[0].Membership = &decl
	u := s.Units[0]
	record := RetranslationBatchUnit{UnitID: u.UnitID, UnitKind: u.UnitKind, SourcePath: u.SourcePath, SourceSHA256: u.SourceSHA256, PreviousSnapshotID: s.SnapshotID}
	// An event-time projection can retain the complete 51-Unit representation
	// while omitting the canonical package's membership declaration. It owns
	// frozen candidate/input evidence, never the nested response lookup context.
	projected := *current
	projected.TranslationPackages = append([]TranslationPackageDescriptor(nil), current.TranslationPackages...)
	projected.TranslationPackages[0].Membership = nil
	responseUnit, err := projected.Unit(record.UnitID)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("current-validation-projected-evidence-canonical-response", func(t *testing.T) {
		if _, _, err := acceptedResponseCatalog(root, &projected, "zh-CN", record); err == nil {
			t.Fatal("fixture did not reproduce missing projected membership context")
		}
		lookup, err := currentValidationResponseCatalog(&projected, responseUnit, current)
		if err != nil || lookup != current {
			t.Fatal("response lookup lost complete canonical invocation catalog", err)
		}
		h, check, err := acceptedResponseCatalog(root, lookup, "zh-CN", record)
		if err != nil || len(h.TranslationScope) != 49 || s.ContentPackage != nil {
			t.Fatal("legacy 49-Unit response reconstruction", err)
		}
		if _, err := readQualityCheckSnapshot(root, "zh-CN", s.SnapshotID, false, h); err != nil {
			t.Fatal("frozen member/native representation proof", err)
		}
		e, err := readSnapshotUnitRepositoryEvidence(root, h, "zh-CN", u)
		if err != nil {
			t.Fatal(err)
		}
		g, err := LoadGlossary(root, "zh-CN")
		if err != nil {
			t.Fatal(err)
		}
		p, err := prepareTranslationUnitInput(e.unit, g)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := readSnapshotReferencedFile(root, e.machine.unit.CurrentRaw.Path)
		if err != nil {
			t.Fatal(err)
		}
		got, failures := p.restore(string(raw))
		if len(failures) != 0 || !bytes.Equal(canonicalizeRetranslationArtifactEOF([]byte(got)), e.candidate) {
			t.Fatal("historical response did not reconstruct exact candidate", failures)
		}
		if err := check(); err != nil {
			t.Fatal(err)
		}
		if projected.TranslationPackages[0].Membership != nil || len(projected.TranslationScope) != 51 || len(current.TranslationScope) != 51 {
			t.Fatal("response selection mutated frozen/current caller worlds")
		}
		wrong := *responseUnit
		wrong.SourceSHA256 = sum([]byte("source drift"))
		if _, err := currentValidationResponseCatalog(&projected, &wrong, current); err == nil {
			t.Fatal("same-ID source drift accepted")
		}
	})
	t.Run("explicit-historical-world-with-retained-eras", func(t *testing.T) {
		copy := *old
		era := old.TranslationPackages[0]
		era.AuthoritySHA256 = sum([]byte("another retained representation era"))
		copy.HistoricalTranslationPackages = append(append([]TranslationPackageDescriptor(nil), old.HistoricalTranslationPackages...), era)
		h, check, err := acceptedResponseCatalog(root, &copy, "zh-CN", record)
		if err != nil || h != &copy {
			t.Fatal("explicit historical world was rediscovered", err)
		}
		if err := check(); err != nil {
			t.Fatal(err)
		}
	})
	// These are context-owner tests, not manufactured Generation invocations.
	// Exact real055/054/051 restoration is separately covered by the bounded
	// production-path diagnostic, using their unchanged manifests/raw bytes.
	for _, name := range []string{"batch055-like", "batch054-like", "batch051-like"} {
		t.Run(name, func(t *testing.T) {
			r := record
			r.RevisionFeedbackSource = "quality_check"
			if name == "batch051-like" {
				r.RevisionFeedbackSource = CurrentValidationRevisionFeedback
			}
			h, check, err := acceptedResponseCatalog(root, current, "zh-CN", r)
			if err != nil || len(h.TranslationScope) != 49 || len(current.TranslationScope) != 51 {
				t.Fatal("historical/current world routing", err)
			}
			if _, err := readQualityCheckSnapshot(root, "zh-CN", s.SnapshotID, false, h); err != nil {
				t.Fatal(err)
			}
			if name == "batch051-like" {
				if _, _, err := SelectFinalizedTranslationPackage(root, h, "zh-CN", s.SnapshotID); err != nil {
					t.Fatal(err)
				}
			}
			if err := check(); err != nil {
				t.Fatal(err)
			}
		})
	}
	// The strict original readers are deliberately unchanged. A historical
	//49-Snapshot never becomes a complete current51-Snapshot or QC plan.
	if _, err := readQualityCheckSnapshot(root, "zh-CN", s.SnapshotID, false, current); err == nil {
		t.Fatal("initial complete-scope gate weakened")
	}
	if _, _, err := SelectFinalizedTranslationPackage(root, current, "zh-CN", s.SnapshotID); err == nil {
		t.Fatal("explicit package scope gate weakened")
	}
	if _, err := PrepareQualityCheckCandidateSnapshot(root, current, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: "incomplete-current", ContentPackage: current.TranslationPackages[0].ID}); err == nil {
		t.Fatal("missing generation for the two new members accepted")
	}
	for _, name := range []string{"missing-membership", "partial-explicit", "wrong-explicit", "tampered-membership", "package-authority", "arbitrary-unit", "historical-batch-source", "historical-batch-scope", "concurrent-predecessor"} {
		t.Run(name, func(t *testing.T) {
			r := cloneCompositionFixture(t, root)
			c := *current
			c.TranslationPackages = append([]TranslationPackageDescriptor(nil), current.TranslationPackages...)
			rec := record
			switch name {
			case "missing-membership":
				c.TranslationPackages[0].Membership = nil
			case "partial-explicit":
				c.TranslationScope = c.TranslationScope[:50]
			case "wrong-explicit":
				h, err := HistoricalTranslationPackageCatalog(current, added.ID, added.AuthoritySHA256)
				if err != nil {
					t.Fatal(err)
				}
				c = *h
			case "tampered-membership":
				writeSnapshotSource(t, r, "fixtures/accepted-response-membership.json", []byte("{}"))
			case "package-authority":
				decl := *c.TranslationPackages[0].Membership
				decl.Predecessors = append([]TranslationPackagePredecessor(nil), decl.Predecessors...)
				decl.Predecessors[0].AuthoritySHA256 = sum([]byte("wrong historical package authority"))
				c.TranslationPackages[0].Membership = &decl
			case "arbitrary-unit":
				rec.UnitID = sum([]byte("arbitrary Unit substitution"))
			case "historical-batch-source":
				rec.SourceSHA256 = sum([]byte("wrong source"))
			case "historical-batch-scope":
				rec.PreviousSnapshotID = original.SnapshotID // Old representation IDs are not this same-ID response chain.
			}
			lookup, err := currentValidationResponseCatalog(&projected, responseUnit, &c)
			if err != nil {
				return // A mismatched response source fails before scope selection.
			}
			_, check, err := acceptedResponseCatalog(r, lookup, "zh-CN", rec)
			if name == "concurrent-predecessor" {
				if err != nil {
					t.Fatal(err)
				}
				path := "data/quality-check-snapshots/zh-CN/" + s.SnapshotID + "/manifest.json"
				b, e := readSnapshotReferencedFile(r, path)
				if e != nil {
					t.Fatal(e)
				}
				writeSnapshotSource(t, r, path, append(b, ' '))
				if check() == nil {
					t.Fatal("predecessor mutation not detected")
				}
				return
			}
			if err == nil {
				t.Fatal("wrong scope accepted", name)
			}
		})
	}
	g, err := LoadGlossary(root, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	unit, err := current.Unit(u.UnitID)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := readSnapshotReferencedFile(root, u.CandidatePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateTranslationUnitWithGlossary(root, current, unit, "zh-CN", candidate, g); err != nil {
		t.Fatal("current51 validator failed", err)
	}
	if err := validateTranslationUnitWithGlossary(root, current, unit, "zh-CN", []byte("broken candidate"), g); err == nil {
		t.Fatal("bad candidate accepted")
	}
	// Current validation cannot be replaced by a historical decoder's PASS.
	changed := *unit
	changed.Adapter = acceptedResponseRejectAdapter{unit.Adapter}
	x, err := assessCurrentTranslationUnit(root, current, "zh-CN", &changed, u, s.GlossarySHA256, mustReadResponseGlossary(t, root), g, map[string]*machineSelection{})
	if err != nil || x.Classification != "affected" || x.Validation != "failed" {
		t.Fatal("changed rejecting validator bypassed", x, err)
	}
}

type acceptedResponseRejectAdapter struct{ TranslationUnitAdapter }

func (a acceptedResponseRejectAdapter) ReattestationAuthority(string) (string, error) {
	return sum([]byte("rejecting-current-validator")), nil
}
func (a acceptedResponseRejectAdapter) GlossaryVisiblePair([]byte) (string, string, error) {
	return "source", "target", nil
}
func (a acceptedResponseRejectAdapter) Validate([]byte, *Glossary) error {
	return fmt.Errorf("current validator epoch rejects this candidate")
}
func mustReadResponseGlossary(t *testing.T, root string) []byte {
	t.Helper()
	b, e := readCompatibilityFile(root, "locales/zh-CN/glossary.yaml")
	if e != nil {
		t.Fatal(e)
	}
	return b
}
