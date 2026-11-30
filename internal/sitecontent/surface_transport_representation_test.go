package sitecontent

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

type surfaceTransportAuthorityDriftPage struct {
	PageAdapter
	changed *bool
}

func (a surfaceTransportAuthorityDriftPage) ReattestationAuthority(root string) (string, error) {
	sha, err := a.PageAdapter.ReattestationAuthority(root)
	if *a.changed {
		sha = digest([]byte(sha + "changed"))
	}
	return sha, err
}

func (a surfaceTransportAuthorityDriftPage) SurfaceTransportProjection(origin i18n.TranslationUnitAdapter, raw []byte, regions []string) (i18n.SurfaceTransportProjection, i18n.TranslationUnitAdapter, error) {
	p, decoder, err := a.PageAdapter.SurfaceTransportProjection(origin, raw, regions)
	*a.changed = true
	return p, decoder, err
}

func TestSurfaceTransportHistoricalRepresentation(t *testing.T) {
	checkSurfaceTransportRepresentation(t, 3, 2, 1)
}

func TestSurfaceTransportExactScopeCurrentEligibility(t *testing.T) {
	checkSurfaceTransportRepresentation(t, 51, 49, 11)
}

func TestSurfaceTransportSelectedAuthorityDrift(t *testing.T) {
	// Exercise the current authority guard without changing the native Page-only
	// representation resolver's adapter admission to accommodate a test wrapper.
	root, c, batch := surfaceCapabilityFixture(t)
	changed := false
	adapter := surfaceTransportAuthorityDriftPage{c.Adapted[0].Adapter.(PageAdapter), &changed}
	c.Adapted[0].Adapter, c.TranslationPackages[0].Units[0].Adapter = adapter, adapter
	_, err := i18n.PrepareSurfaceRevisionTransport(root, c, "zh-CN", batch, nil, false)
	if err == nil || !strings.Contains(err.Error(), "selected current authority changed") {
		t.Fatal("selected authority drift did not reach its guard", err)
	}
}

func checkSurfaceTransportRepresentation(t *testing.T, count, unchanged, selectedCount int) {
	t.Helper()
	done := contentidentity.BeginMemoization()
	defer done()
	root, old, current, frozen := replacementPageFixtureSize(t, count, unchanged, nil)
	ids := append([]string(nil), old.TranslationScope...)
	surfaceStart(t, root, old, ids)
	const snapshot = "surface-frozen-package"
	s, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, old, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: snapshot, ContentPackage: frozen.Package})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := i18n.RecordQualityCheckResults(root, old, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: snapshot, ReviewerSession: "synthetic-independent-reviewer", UnitIDs: ids, Rating: "A", FullRereview: true}); err != nil {
		t.Fatal(err)
	}
	f, _, err := i18n.FinalizeQualityCheck(root, old, i18n.QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: snapshot})
	if err != nil {
		t.Fatal(err)
	}
	build := surfaceBuilder(t, root, old, &f)
	attachIntegratedSurfaceAuthority(old, build)
	closure := surfaceDescriptorClosure(t, root, old, snapshot)
	const finding = "Correct the exact reviewed paragraph."
	u := s.Units[0]
	var findings []SurfaceFinding
	for _, unit := range s.Units[:selectedCount] {
		findings = append(findings, SurfaceFinding{ID: unit.SourcePath, Finding: finding, Class: i18n.SurfaceTranslationUnitLanguage, Artifacts: []i18n.SurfaceCandidateArtifact{{SnapshotID: snapshot, Unit: unit}}})
	}
	r, receipt := surfaceReceipt(t, root, old, build, []Reference{closure}, "surface-frozen-failed", "failed", findings)
	o := i18n.QualityCheckSurfaceReopenOptions{Locale: "zh-CN", ReopenID: "surface-frozen-reopen", PreviousSnapshotID: snapshot, SurfaceReviewID: r.ReviewID, Finding: finding, UnitIDs: ids[:selectedCount], IntegratedSurface: true}
	if _, _, err := i18n.RecordQualityCheckSurfaceReopen(root, old, o); err != nil {
		t.Fatal(err)
	}
	e, err := i18n.ExportRetranslationBatch(root, old, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: o.UnitIDs, PreviousSnapshotID: snapshot, SurfaceReopenID: o.ReopenID, AllowReexport: true})
	if err != nil {
		t.Fatal(err)
	}
	ref := freezeReplacementFixture(t, root, frozen)
	var impacted []any
	for i := unchanged; i < count; i++ {
		impacted = append(impacted, map[string]any{"snapshot_representation_unit_id": ids[i], "current_unit_id": current.TranslationScope[i], "source_path": s.Units[i].SourcePath, "source_sha256": s.Units[i].SourceSHA256, "labels": map[string]bool{"representation_reconciliation_required": true, "true_language_defect": false, "unknown": false}})
	}
	impact := mustEncodeFixture(t, map[string]any{"units": impacted})
	writeFixture(t, root, "engineering/surface-representation-impact.json", impact)
	plan, err := i18n.ReconcileTranslationUnitRepresentations(root, current, i18n.RepresentationReconciliationOptions{Locale: "zh-CN", Package: frozen.Package, ReconciliationID: "surface-representation", PreviousSnapshotID: snapshot, SnapshotSHA256: digest(mustReadFixture(t, root, f.SnapshotManifestPath)), HistoricalDocuments: ref, Impact: i18n.GlossaryArchiveReference{Path: "engineering/surface-representation-impact.json", SHA256: digest(impact)}, Apply: true})
	if err != nil || !plan.Applied || plan.Ready != count-unchanged {
		t.Fatal("native representation authority", plan, err)
	}
	attachIntegratedSurfaceAuthority(current, build)
	if a, err := i18n.RequireCurrentTranslationAuthorization(root, current, "zh-CN", snapshot); err == nil && a.Ready() {
		t.Fatal("whole old package incorrectly became today-current")
	}
	reader := current.SurfaceAuthorityReader
	ownerCalls := 0
	historicalCalls := 0
	current.SurfaceAuthorityReader = func(root, locale, review string, now bool, inventory *i18n.Catalog) (*i18n.SurfaceReviewAuthority, error) {
		if ownerCalls == 0 || now {
			if !reflect.DeepEqual(inventory.TranslationScope, current.TranslationScope) {
				t.Fatal("current Surface owner was replaced with historical inventory")
			}
		} else if reflect.DeepEqual(inventory.TranslationScope, old.TranslationScope) {
			historicalCalls++ // Existing nested frozen invocation, never current ownership.
		} else {
			t.Fatal("current Surface owner was replaced with historical inventory")
		}
		ownerCalls++
		return reader(root, locale, review, now, inventory)
	}
	before := append([]string(nil), current.TranslationScope...)
	discovery, err := i18n.PrepareSurfaceRevisionTransport(root, current, "zh-CN", e.BatchID, nil, false)
	if err != nil {
		t.Fatal("historical package discovery", err)
	}
	if ownerCalls == 0 || historicalCalls == 0 || !discovery.CurrentInputs || discovery.Recorded || discovery.Mutation != "none" || discovery.RevisionTransportCapable || len(discovery.Authority.Bindings) != selectedCount || !reflect.DeepEqual(discovery.Authority.Bindings[0].Predecessor, u) || len(discovery.Authority.Bindings[0].Projection.Available) == 0 || !reflect.DeepEqual(before, current.TranslationScope) || current.TranslationScope[unchanged] == ids[unchanged] {
		t.Fatal("historical/current owner separation lost")
	}
	if selectedCount > 1 {
		for i, binding := range discovery.Authority.Bindings {
			if binding.UnitID != ids[i] || len(binding.Projection.Available) == 0 {
				t.Fatal("selected discovery exact-set/regions lost")
			}
		}
		if _, err := os.Stat(filepath.Join(root, discovery.Path)); !os.IsNotExist(err) {
			t.Fatal("discovery recorded authority", err)
		}
		return // The same per-TU negative gates run once in the small fixture below.
	}
	for _, name := range []string{"no-successor", "receipt-tamper", "source", "package-authority", "surface-receipt", "closure", "arbitrary-unit", "arbitrary-old-unit", "selected-successor", "selected-source", "selected-candidate", "selected-input", "selected-glossary", "unsealed-unit"} {
		t.Run(name, func(t *testing.T) {
			path := receipt.Path
			catalog := *current
			catalog.TranslationPackages = append([]i18n.TranslationPackageDescriptor(nil), current.TranslationPackages...)
			if name == "selected-successor" {
				catalog.Adapted = append([]i18n.AdaptedTranslationUnit(nil), current.Adapted...)
				catalog.TranslationScope = append([]string(nil), current.TranslationScope...)
				catalog.TranslationPackages[0].Units = append([]i18n.AdaptedTranslationUnit(nil), current.TranslationPackages[0].Units...)
				id := digest([]byte("selected representation successor"))
				catalog.TranslationScope[0], catalog.Adapted[0].Unit.ID, catalog.TranslationPackages[0].Units[0].Unit.ID = id, id, id
			} else if name == "selected-glossary" {
				path = "locales/zh-CN/glossary.yaml"
				before := mustReadFixture(t, root, path)
				defer writeFixture(t, root, path, before)
				writeFixture(t, root, path, append(bytes.Clone(before), []byte("\npreferred:\n  Read: 阅读\n")...))
				bundle, _, err := i18n.ExportUnifiedGlossaryBundle(root, "zh-CN", "reviewer")
				if err != nil {
					t.Fatal(err)
				}
				_, review, err := i18n.RecordUnifiedGlossaryReview(root, bundle, "selected-incompatible-review", "synthetic-independent-reviewer", "synthetic-generation", "passed", nil)
				if err != nil {
					t.Fatal(err)
				}
				defer os.Remove(filepath.Join(root, review))
				if _, err := i18n.RequireUnifiedGlossaryReview(root, "zh-CN"); err != nil {
					t.Fatal("negative fixture needs a valid current Review", err)
				}
			} else if name == "no-successor" {
				dir := filepath.Join(root, "data/translation-unit-reconciliations/zh-CN")
				if err := os.Rename(dir, dir+"-absent"); err != nil {
					t.Fatal(err)
				}
				defer os.Rename(dir+"-absent", dir)
			} else if name == "package-authority" {
				catalog.TranslationPackages[0].AuthoritySHA256 = digest([]byte("unproven package authority"))
			} else if name == "arbitrary-unit" {
				catalog.TranslationPackages[0].Units = append([]i18n.AdaptedTranslationUnit(nil), catalog.TranslationPackages[0].Units...)
				catalog.TranslationPackages[0].Units[2].Unit.ID = digest([]byte("arbitrary substituted Unit"))
			} else {
				switch name {
				case "receipt-tamper":
					path = "data/translation-unit-reconciliations/zh-CN/surface-representation/receipt.json"
				case "source":
					path = s.Units[2].SourcePath
				case "closure":
					path = closure.Path
				case "arbitrary-old-unit":
					path = f.SnapshotManifestPath
				case "selected-source":
					path = u.SourcePath
				case "selected-candidate":
					path = u.CandidatePath
				case "selected-input", "unsealed-unit":
					path = "data/retranslation-runs/zh-CN/" + e.BatchID + "/manifest.json"
					if name == "selected-input" {
						var manifest i18n.RetranslationBatchManifest
						if err := StrictJSON(mustReadFixture(t, root, path), &manifest); err != nil {
							t.Fatal(err)
						}
						path = "data/retranslation-runs/zh-CN/" + e.BatchID + "/" + manifest.Units[0].InputPath
					}
				}
				b := mustReadFixture(t, root, path)
				defer writeFixture(t, root, path, b)
				bad := append(bytes.Clone(b), ' ')
				if name == "arbitrary-old-unit" {
					var snapshot i18n.QualityCheckSnapshotManifest
					if err := StrictJSON(b, &snapshot); err != nil {
						t.Fatal(err)
					}
					snapshot.Units[2].UnitID = digest([]byte("arbitrary old Unit"))
					snapshot.ContentPackage.UnitIDs[2] = snapshot.Units[2].UnitID
					bad = mustEncodeFixture(t, snapshot)
				} else if name == "unsealed-unit" {
					var manifest i18n.RetranslationBatchManifest
					if err := StrictJSON(b, &manifest); err != nil {
						t.Fatal(err)
					}
					manifest.Units[0].UnitID = ids[1]
					bad = mustEncodeFixture(t, manifest)
				}
				writeFixture(t, root, path, bad)
			}
			// This wrapper observes the owner only; it must not reject a negative
			// fixture before the production source/package/receipt gates see it.
			catalog.SurfaceAuthorityReader = reader
			_, err := i18n.PrepareSurfaceRevisionTransport(root, &catalog, "zh-CN", e.BatchID, nil, false)
			if err == nil {
				t.Fatal("unproven/tampered historical world accepted")
			}
			if name == "selected-glossary" && !strings.Contains(err.Error(), "selected predecessor ineligible") {
				t.Fatal("glossary case did not reach selected current assessment", err)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(root, discovery.Path)); !os.IsNotExist(err) {
		t.Fatal("discovery recorded authority", err)
	}
}
