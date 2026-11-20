package sitecontent

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// The composition fixture injects its synthetic source graph via build, rather
// than enrolling its 51 artificial Pages in the repository's source manifest.
// Use that same verified graph for its transport context. current51 below uses
// the production PageAdapter context guard without this fixture adapter.
type composedTransportContextPage struct {
	PageAdapter
	build   integratedScopeBuilder
	closure Reference
	owner   i18n.TranslationPackageDescriptor
}

func (a composedTransportContextPage) WithCurrentSurfaceTransportContext(root string, c *i18n.Catalog, work func(string) error) error {
	if len(c.TranslationScope) != 51 {
		return fmt.Errorf("complete current 51-Page composition required")
	}
	if len(c.TranslationPackages) != 1 || !reflect.DeepEqual(c.TranslationPackages[0], a.owner) {
		return fmt.Errorf("Surface current registered package changed")
	}
	s, err := a.build(root, "zh-CN", []Reference{a.closure})
	if err != nil {
		return err
	}
	return work(s.Identity)
}

func TestSurfaceTransportPackageScope(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	for _, shape := range []string{"current51", "historical49"} {
		t.Run(shape, func(t *testing.T) {
			inventory := func(root string) map[string]string {
				t.Helper()
				files := map[string]string{}
				if err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
					if err != nil {
						return err
					}
					if !info.IsDir() {
						b, err := os.ReadFile(path)
						if err != nil {
							return err
						}
						files[path] = digest(b)
					}
					return nil
				}); err != nil {
					t.Fatal(err)
				}
				return files
			}
			var root string
			var c *i18n.Catalog
			var f *i18n.QualityCheckFinalization
			var build integratedScopeBuilder
			var closure Reference
			if shape == "historical49" {
				x := newSurfaceComposedAuthorityFixture(t, false)
				root, c, f, build, closure = x.root, x.current, x.finals[0], x.build, x.closureRef
				for i := range c.Adapted {
					if c.Adapted[i].Unit.ID == f.Units[0].UnitID {
						a := &c.Adapted[i]
						a.Adapter = composedTransportContextPage{a.Adapter.(PageAdapter), build, closure, c.TranslationPackages[0]}
					}
				}
			} else {
				var ids []string
				root, c, ids = surfaceFixture(t, "learn-docs", 51)
				bindingGenerateFixture(t, root, c, ids)
				const snapshot = "surface-package-bound"
				if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: snapshot, ContentPackage: c.TranslationPackages[0].ID}); err != nil {
					t.Fatal(err)
				}
				if _, _, err := i18n.ExportQualityCheckReviewerBundle(root, c, i18n.QualityCheckReviewerBundleOptions{Locale: "zh-CN", SnapshotID: snapshot}); err != nil {
					t.Fatal(err)
				}
				if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: snapshot, ReviewerSession: "synthetic-independent-reviewer", UnitIDs: ids, Rating: "A"}); err != nil {
					t.Fatal(err)
				}
				var err error
				f, _, err = i18n.FinalizeQualityCheck(root, c, i18n.QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: snapshot})
				if err != nil {
					t.Fatal(err)
				}
				build = surfaceBuilder(t, root, c, &f)
				attachIntegratedSurfaceAuthority(c, build)
				closure = surfaceDescriptorClosure(t, root, c, snapshot)
				var s i18n.QualityCheckSnapshotManifest
				b, err := readRegular(root, "data/quality-check-snapshots/zh-CN/"+snapshot+"/manifest.json")
				if err != nil || StrictJSON(b, &s) != nil || s.ContentPackage == nil || len(s.ContentPackage.UnitIDs) != 51 {
					t.Fatal("fixture lacks explicit complete package Snapshot", err)
				}
			}
			wantCount := 51
			if shape == "historical49" {
				wantCount = 49
			}
			if len(c.TranslationScope) != 51 || len(f.Units) != wantCount {
				t.Fatal("wrong package eras", len(c.TranslationScope), len(f.Units))
			}
			u := f.Units[0].Snapshot
			const finding = "Correct the exact reviewed paragraph."
			r, _ := surfaceReceipt(t, root, c, build, []Reference{closure}, "surface-package-failed", "failed", []SurfaceFinding{{ID: u.SourcePath, Finding: finding, Class: i18n.SurfaceTranslationUnitLanguage, Artifacts: []i18n.SurfaceCandidateArtifact{{SnapshotID: f.SnapshotID, Unit: u}}}})
			o := i18n.QualityCheckSurfaceReopenOptions{Locale: "zh-CN", ReopenID: "surface-package-reopen", PreviousSnapshotID: f.SnapshotID, SurfaceReviewID: r.ReviewID, Finding: finding, UnitIDs: []string{u.UnitID}, IntegratedSurface: true}
			if _, _, err := i18n.RecordQualityCheckSurfaceReopen(root, c, o); err != nil {
				t.Fatal(err)
			}
			e, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: o.UnitIDs, UnitKind: i18n.UnitKindPage, PreviousSnapshotID: f.SnapshotID, SurfaceReopenID: o.ReopenID, AllowReexport: true})
			if err != nil {
				t.Fatal(err)
			}
			before := inventory(root)
			scope := append([]string(nil), c.TranslationScope...)
			reader := c.SurfaceAuthorityReader
			// Observe the actual nested authority boundary: even a plain input
			// must not hide the complete selected package from its readers. More
			// involved bridge predecessors also read package-bound Snapshots here.
			c.SurfaceAuthorityReader = func(root, locale, review string, current bool, catalog *i18n.Catalog) (*i18n.SurfaceReviewAuthority, error) {
				if catalog == nil || len(catalog.TranslationScope) == 0 {
					return nil, fmt.Errorf("Surface transport discarded explicit package scope")
				}
				return reader(root, locale, review, current, catalog)
			}
			p, err := i18n.PrepareSurfaceRevisionTransport(root, c, "zh-CN", e.BatchID, nil, false)
			if err != nil {
				t.Fatal(err)
			}
			if !p.CurrentInputs || p.RevisionTransportCapable || p.Recorded || p.Mutation != "none" || len(p.Authority.Bindings) != 1 || !reflect.DeepEqual(p.Authority.Bindings[0].Predecessor, u) || len(p.Authority.Bindings[0].Projection.Editable) != 0 {
				t.Fatal("discovery changed predecessor or granted editing", p)
			}
			if !reflect.DeepEqual(scope, c.TranslationScope) || !reflect.DeepEqual(before, inventory(root)) {
				t.Fatal("discovery changed current owner or repository")
			}
			if _, err := os.Stat(filepath.Join(root, p.Path)); !os.IsNotExist(err) {
				t.Fatal("discovery published receipt", err)
			}
			c.SurfaceAuthorityReader = reader
			for _, invalid := range []string{"unscoped", "partial", "wrong-package", "wrong-authority", "foreign-member"} {
				if invalid == "unscoped" && shape == "historical49" {
					continue // This legacy predecessor has no explicit Snapshot package binding.
				}
				t.Run(invalid, func(t *testing.T) {
					bad := *c
					bad.TranslationPackages = append([]i18n.TranslationPackageDescriptor(nil), c.TranslationPackages...)
					switch invalid {
					case "unscoped":
						bad.TranslationScope = nil
					case "partial":
						bad.TranslationScope = append([]string(nil), scope[:49]...)
					case "wrong-package":
						bad.TranslationPackages[0].ID = "unrelated-package"
					case "wrong-authority":
						bad.TranslationPackages[0].AuthoritySHA256 = digest([]byte("wrong authority"))
					case "foreign-member":
						bad.TranslationPackages[0].Units = append([]i18n.AdaptedTranslationUnit(nil), c.TranslationPackages[0].Units[1:]...)
						bad.TranslationScope = append([]string(nil), scope[1:]...)
					}
					if _, err := i18n.PrepareSurfaceRevisionTransport(root, &bad, "zh-CN", e.BatchID, nil, false); err == nil {
						t.Fatal("invalid current package accepted")
					}
				})
			}
		})
	}
}
