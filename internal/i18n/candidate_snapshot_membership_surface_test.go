package i18n

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

type surfaceMembershipValidationAdapter struct {
	futureCardAdapter
	validated *bool
}

func (a surfaceMembershipValidationAdapter) Validate(candidate []byte, g *Glossary) error {
	*a.validated = true
	return a.futureCardAdapter.Validate(candidate, g)
}

func TestSnapshotMembershipSurfaceUsesCompleteOwner(t *testing.T) {
	defer contentidentity.BeginMemoization()()
	const locale, snapshot = "zh-CN", "surface-owner-predecessor"
	root, inventory, _, plan, receiptRef, _ := authorizationMachineFixtureSize(t, 51, 49)
	resolution, err := inventory.ReplacementResolver(root, inventory, plan.Receipt.Options.HistoricalDocuments)
	if err != nil {
		t.Fatal(err)
	}
	frozen := resolution.HistoricalCatalog
	d := inventory.TranslationPackages[0]
	old50, new50 := frozen.TranslationScope[49], inventory.TranslationScope[49]
	mapping := resolution.Units[old50]
	if old50 == new50 || mapping.CurrentUnitID != new50 || mapping.StableIndex != 50 || mapping.SourcePath != d.Units[49].Unit.SourcePath || mapping.SourceSHA256 != d.Units[49].Unit.SourceSHA256 {
		t.Fatal("fixture needs an exact same-source representation successor at index 50", mapping)
	}
	// Match the Learn/Docs shape: index 51 has the applied machine receipt;
	// index 50 changes identity in the projection without an applied candidate.
	receipt := *plan.Receipt
	if len(receipt.Units) != 2 || receipt.Units[1].Predecessor.Index != 51 {
		t.Fatal("fixture needs both representation transitions")
	}
	receipt.Units = receipt.Units[1:]
	receipt.Identity = machineReceiptIdentity(receipt)
	receiptBytes := append(mustJSON(receipt), '\n')
	writeSnapshotSource(t, root, receiptRef.Path, receiptBytes)
	s, _, err := CreateQualityCheckCandidateSnapshot(root, frozen, QualityCheckSnapshotOptions{Locale: locale, SnapshotID: snapshot, ContentPackage: d.ID})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range frozen.TranslationScope {
		futureRecord(t, root, frozen, snapshot, "", "A", "", []string{id})
	}
	if _, _, err := FinalizeQualityCheck(root, frozen, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: snapshot}); err != nil {
		t.Fatal(err)
	}
	a, options := aggregateSurfaceAuthorityFixture(t, root, frozen, snapshot)
	a.Findings, options.Findings, options.UnitIDs = a.Findings[:1], options.Findings[:1], options.UnitIDs[:1]
	if _, _, err := RecordQualityCheckSurfaceReopen(root, frozen, options); err != nil {
		t.Fatal(err)
	}
	exported, err := ExportRetranslationBatch(root, frozen, RetranslationExportOptions{Locale: locale, Generator: RetranslationGeneratorChatGPT, UnitIDs: options.UnitIDs, PreviousSnapshotID: snapshot, SurfaceReopenID: options.ReopenID, AllowReexport: true})
	if err != nil {
		t.Fatal(err)
	}
	copyBundleAuthority(t, root, []string{"internal/i18n/surface_fresh_generation.go"})
	bundle, gm, err := ExportTranslationUnitGenerationBundle(root, frozen, GenerationBundleOptions{Locale: locale, BatchID: exported.BatchID, FreshSurfaceGeneration: true})
	if err != nil {
		t.Fatal(err)
	}
	_, files, err := readGenerationBundle(bundle)
	if err != nil || gm.TaskKind != surfaceFreshGenerationTask {
		t.Fatal("fixture needs the imported source-only archive", gm.TaskKind, err)
	}
	raw := map[string][]byte{}
	for _, output := range gm.ExpectedOutputs {
		raw[output.UnitID] = files["formal/inputs/"+filepath.Base(output.BundlePath)]
	}
	futureImport(t, root, frozen, bundle, raw)
	if result, err := ProcessRetranslationBatch(root, frozen, RetranslationProcessOptions{Locale: locale, BatchID: exported.BatchID}); err != nil || result.ValidationPassed != len(options.UnitIDs) {
		t.Fatal("processed Surface fixture", result, err)
	}
	primary, sibling := d, d
	primary.AuthoritySHA256, primary.Units = sum([]byte("historical 49 Pages")), d.Units[:49]
	sibling.ID, sibling.AuthoritySHA256, sibling.Units = "two-docs-pages", sum([]byte("historical 2 Pages")), d.Units[49:]
	declaration := &TranslationPackageMembership{Predecessors: []TranslationPackagePredecessor{{primary.ID, primary.AuthoritySHA256}, {sibling.ID, sibling.AuthoritySHA256}}}
	membershipBytes := mustJSON(declaration)
	writeSnapshotSource(t, root, "fixtures/membership.json", membershipBytes)
	declaration.References = []GlossaryArchiveReference{{"fixtures/membership.json", sum(membershipBytes)}}
	inventory.TranslationPackages[0].Membership = declaration
	inventory.HistoricalTranslationPackages = []TranslationPackageDescriptor{primary, sibling, inventory.TranslationPackages[0]}
	inventory.SurfaceAuthorityReader = frozen.SurfaceAuthorityReader
	current, binding, err := snapshotPackageCatalog(inventory, d.ID)
	if err != nil || len(binding.UnitIDs) != 51 || binding.UnitIDs[49] != new50 {
		t.Fatal("fixture needs the explicit 51-Page owner", binding, err)
	}
	members, _, err := snapshotMembershipCatalogs(root, current)
	if err != nil {
		t.Fatal(err)
	}
	id := options.UnitIDs[0]
	member := members[id]
	if member == nil || len(member.TranslationScope) != 49 || member.inTranslationScope(old50) || member.inTranslationScope(new50) {
		t.Fatal("fixture needs the 49-Page evidence scope with index 50 absent")
	}
	var memberValidated bool
	for i, a := range member.Adapted {
		if a.Unit.ID == id {
			member.Adapted[i].Adapter = surfaceMembershipValidationAdapter{a.Adapter.(futureCardAdapter), &memberValidated}
		}
	}
	latest, err := selectLatestRetranslationUnits(root, current, locale)
	if err != nil {
		t.Fatal(err)
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		t.Fatal(err)
	}
	u, err := current.Unit(id)
	if err != nil {
		t.Fatal(err)
	}
	logScope := func(stage string, c *Catalog) {
		t.Helper()
		pkg, authority, scope, units, err := translationAuthorizationScope(c)
		if err != nil {
			t.Fatal(err)
		}
		index50 := "absent"
		if len(units) >= 50 {
			row := units[49]
			index50 = fmt.Sprintf("%s %s %s", row.ID, row.SourcePath, row.SourceSHA256)
		}
		t.Logf("%s package=%s authority=%s scope=%s units=%d index50=%s", stage, pkg, authority, scope, len(units), index50)
	}
	logScope("Snapshot package selection", current)
	logScope("historical member", member)
	registered, err := HistoricalTranslationPackageCatalog(current, d.ID, d.AuthoritySHA256)
	if err != nil {
		t.Fatal(err)
	}
	logScope("registered predecessor membership", registered)
	verified, refs, err := snapshotRepresentationEvidenceCatalog(root, registered, locale, s)
	if err != nil || len(refs) == 0 || verified.TranslationScope[49] != old50 {
		t.Fatal("native receipt did not reconstruct the exact predecessor", err)
	}
	logScope("native frozen predecessor", verified)
	memberLatest := *latest
	memberLatest.ordered = []*TranslationUnit{u}
	prepare := func(owner *Catalog) (map[string]protectedTranslation, []func() error, error) {
		return prepareSnapshotRevisionOutputs(root, owner, locale, g, &memberLatest, members)
	}
	if _, _, err := prepare(member); err == nil || !strings.Contains(err.Error(), "Surface predecessor Unit outside explicit current package membership: "+new50) {
		t.Fatal("49-page member must fail the actual fresh preparation chain", err)
	}
	reader := current.SurfaceAuthorityReader
	var freshOwner *Catalog
	current.SurfaceAuthorityReader = func(root, locale, reviewID string, active bool, c *Catalog) (*SurfaceReviewAuthority, error) {
		freshOwner = c
		return reader(root, locale, reviewID, active, c)
	}
	outputs, checks, err := prepare(current)
	current.SurfaceAuthorityReader = reader
	if err != nil || freshOwner != current || len(outputs) != 1 || outputs[id].Adapter == nil || len(checks) != 1 {
		t.Fatal("fresh output preparation must use the explicit owner", err)
	}
	logScope("fresh Surface reopen caller", freshOwner)
	if err := checks[0](); err != nil {
		t.Fatal("fresh output guard lost its current owner", err)
	}
	output := outputs[id]
	validate := func(owner *Catalog) error {
		_, err := validateSnapshotMembershipCandidate(root, owner, locale, g, u, latest.selectedByID[id], &output, members, nil, nil)
		return err
	}
	if err := validate(current); err != nil {
		t.Fatal("complete owner must validate the Surface reopen", err)
	}
	if !memberValidated {
		t.Fatal("candidate validation did not use the historical member adapter")
	}
	t.Run("recheck-fresh-bundle-without-prepared-output", func(t *testing.T) {
		memberValidated = false
		_, err := validateSnapshotMembershipCandidate(root, current, locale, g, u, latest.selectedByID[id], nil, members, nil, nil)
		if err != nil || !memberValidated {
			t.Fatal("fresh Bundle recheck must use the current owner before validating member evidence", err)
		}
	})
	t.Run("missing-native-successor", func(t *testing.T) {
		path := filepath.Join(root, receiptRef.Path)
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		defer writeSnapshotSource(t, root, receiptRef.Path, receiptBytes)
		if err := validate(current); err == nil {
			t.Fatal("membership accepted missing applied successor evidence")
		}
	})
	t.Run("missing-Surface-authority", func(t *testing.T) {
		owner := *current
		owner.SurfaceAuthorityReader = nil
		if err := validate(&owner); err == nil || !strings.Contains(err.Error(), "Integrated Surface authority reader required") {
			t.Fatal("membership accepted a reopen without the Surface authority reader", err)
		}
	})
	for _, kind := range []string{"source-path", "source-sha"} {
		t.Run(kind, func(t *testing.T) {
			owner := *current
			owner.Adapted = append([]AdaptedTranslationUnit(nil), current.Adapted...)
			for i, a := range owner.Adapted {
				if a.Unit.ID != new50 {
					continue
				}
				if kind == "source-path" {
					owner.Adapted[i].Unit.SourcePath = "fixtures/foreign.xml"
				} else {
					owner.Adapted[i].Unit.SourceSHA256 = sum([]byte("changed source"))
				}
			}
			if err := validate(&owner); err == nil || !strings.Contains(err.Error(), "Surface predecessor Unit outside explicit current package membership: "+new50) {
				t.Fatal("membership accepted inconsistent current source identity", err)
			}
		})
	}
}

func TestSnapshotMembershipSurfaceUnitIDJoin(t *testing.T) {
	root, c, ids, snapshot := checkpointFixture(t)
	_, options := aggregateSurfaceAuthorityFixture(t, root, c, snapshot)
	reopen, reopenPath, err := RecordQualityCheckSurfaceReopen(root, c, options)
	if err != nil {
		t.Fatal(err)
	}
	if len(reopen.Units) < 3 {
		t.Fatal("three frozen Surface Units required")
	}
	exported, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: options.Locale, Generator: RetranslationGeneratorChatGPT, UnitKind: UnitKindPage, UnitIDs: ids, PreviousSnapshotID: snapshot, SurfaceReopenID: options.ReopenID, AllowReexport: true})
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "data/retranslation-runs", options.Locale, exported.BatchID)
	m, err := readRetranslationProcessManifest(dir, options.Locale, exported.BatchID)
	if err != nil {
		t.Fatal(err)
	}
	// Freeze a different, legal manifest order before export/import/process.
	// Neither the Surface receipt nor its per-Unit findings are reordered.
	m.Units = append(append([]RetranslationBatchUnit{}, m.Units[1:]...), m.Units[0])
	if m.Units[0].UnitID == reopen.Units[0].UnitID {
		t.Fatal("fixture order did not differ")
	}
	manifestPath := filepath.Join(dir, "manifest.json")
	if err := writeTranslationJSON(manifestPath, m); err != nil {
		t.Fatal(err)
	}
	// Reuse the existing ordinary Surface process path; this fixture needs no
	// optional Surface decoder capability or new imported transport authority.
	if err := os.MkdirAll(filepath.Join(dir, "raw-responses"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, record := range m.Units {
		input, err := os.ReadFile(filepath.Join(dir, record.InputPath))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "raw-responses", filepath.Base(record.InputPath)), input, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if result, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: options.Locale, BatchID: exported.BatchID}); err != nil || result.ValidationPassed != len(ids) {
		t.Fatal("processed Surface fixture", result, err)
	}
	latest, err := selectLatestRetranslationUnits(root, c, options.Locale)
	if err != nil {
		t.Fatal(err)
	}
	g, err := LoadGlossary(root, options.Locale)
	if err != nil {
		t.Fatal(err)
	}
	current := *c
	members := map[string]*Catalog{}
	for _, id := range ids {
		members[id] = c
	}
	prepared := PrepareGlossaryCompatibility(root, options.Locale, c)
	validate := func(id string) error {
		u, err := c.Unit(id)
		if err != nil {
			return err
		}
		_, err = validateSnapshotMembershipCandidate(root, &current, options.Locale, g, u, latest.selectedByID[id], nil, members, nil, prepared)
		return err
	}
	t.Run("exact-set-different-order", func(t *testing.T) {
		for _, id := range ids {
			if err := validate(id); err != nil {
				t.Fatal("identity-aligned Surface membership must pass", err)
			}
		}
	})
	for _, mode := range []string{"missing-extra", "duplicate-manifest", "count", "source-path", "source-sha", "finding", "authority", "previous-snapshot", "review-sha", "review-path", "rating", "kind", "feedback"} {
		t.Run(mode, func(t *testing.T) {
			changed := *m
			changed.Units = append([]RetranslationBatchUnit{}, m.Units...)
			switch mode {
			case "missing-extra":
				changed.Units[1].UnitID = "outside-reopen"
			case "duplicate-manifest":
				changed.Units[1] = changed.Units[0]
			case "count":
				changed.Units = changed.Units[:len(changed.Units)-1]
				changed.UnitCount--
			case "source-path":
				changed.Units[1].SourcePath = "different-source.xml"
			case "source-sha":
				changed.Units[1].SourceSHA256 = sum([]byte("different source"))
			case "finding":
				changed.Units[1].PreviousFinding = "unrelated finding"
			case "authority":
				changed.Units[1].RevisionAuthorizationID = "different-authority"
			case "previous-snapshot":
				changed.Units[1].PreviousSnapshotID = "different-snapshot"
			case "review-sha":
				changed.Units[1].PreviousReviewSHA256 = sum([]byte("different review"))
			case "review-path":
				changed.Units[1].PreviousReviewPath = "data/wrong-review.json"
			case "rating":
				changed.Units[1].PreviousRating = "B"
			case "kind":
				changed.Units[1].UnitKind = UnitKindExample
			case "feedback":
				changed.Units[1].RevisionFeedbackSource = "quality_check"
			}
			if err := writeTranslationJSON(manifestPath, changed); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := writeTranslationJSON(manifestPath, m); err != nil {
					t.Fatal(err)
				}
			}()
			if err := validate(ids[0]); err == nil {
				t.Fatal("invalid Surface lineage accepted", mode)
			} else if (mode == "source-path" || mode == "source-sha" || mode == "finding" || mode == "authority" || mode == "review-sha") && !strings.Contains(err.Error(), "Snapshot membership Surface revision frozen lineage mismatch") {
				t.Fatal("expected exact lineage gate", err)
			}
		})
	}
	t.Run("duplicate-reopen", func(t *testing.T) {
		changed := *reopen
		changed.Units = append([]QualityCheckSurfaceReopenUnit{}, reopen.Units...)
		changed.Units[1] = changed.Units[0]
		if err := writeTranslationJSON(filepath.Join(root, reopenPath), changed); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := writeTranslationJSON(filepath.Join(root, reopenPath), reopen); err != nil {
				t.Fatal(err)
			}
		}()
		if err := validate(ids[0]); err == nil {
			t.Fatal("duplicate frozen Surface Unit accepted")
		}
	})
	// The manifest ordering is process provenance and stays unchanged by join.
	after, err := readRetranslationProcessManifest(dir, options.Locale, exported.BatchID)
	if err != nil || !reflect.DeepEqual(after, m) {
		t.Fatal("membership verifier rewrote manifest order", err)
	}
}
