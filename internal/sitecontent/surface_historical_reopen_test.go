package sitecontent

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestIntegratedSurfaceHistoricalReopenCurrentReader(t *testing.T) {
	root, c, ids := surfaceFixture(t, "learn-docs", 2)
	f := surfaceStart(t, root, c, ids)
	structuredGlossarySuccessor(t, root, "unused-surface-reopen-term")
	if _, err := i18n.VerifyQualityCheckFinalization(root, c, "zh-CN", f.SnapshotID); err == nil {
		t.Fatal("ordinary finalization verifier accepted historical glossary")
	}
	if _, _, err := i18n.EstablishCurrentTranslationAuthorization(root, c, "zh-CN", f.SnapshotID); err != nil {
		t.Fatal(err)
	}
	build := surfaceBuilder(t, root, c, &f)
	attachIntegratedSurfaceAuthority(c, build)
	closure := surfaceDescriptorClosure(t, root, c, f.SnapshotID)
	artifact := i18n.SurfaceCandidateArtifact{SnapshotID: f.SnapshotID, Unit: f.Units[0].Snapshot}
	const finding = "Correct the exact reviewed Page language."
	r, _ := surfaceReceipt(t, root, c, build, []Reference{closure}, "historical-reopen-failed", "failed", []SurfaceFinding{{ID: artifact.Unit.SourcePath, Finding: finding, Class: i18n.SurfaceTranslationUnitLanguage, Artifacts: []i18n.SurfaceCandidateArtifact{artifact}}})
	o := i18n.QualityCheckSurfaceReopenOptions{Locale: "zh-CN", ReopenID: "historical-page-reopen", PreviousSnapshotID: f.SnapshotID, SurfaceReviewID: r.ReviewID, Finding: finding, UnitIDs: ids[:1], IntegratedSurface: true}
	reopened, _, err := i18n.RecordQualityCheckSurfaceReopen(root, c, o)
	if err != nil || reopened == nil || reopened.Units[0].Snapshot != artifact.Unit {
		t.Fatal("actual Integrated Surface reader rejected historical Page predecessor", err)
	}
	if _, err := i18n.CheckQualityCheckSurfaceReopen(root, c, o.Locale, o.ReopenID); err != nil {
		t.Fatal("current consumption of historical predecessor", err)
	}
}

func TestIntegratedSurfaceHistoricalArtifactSuccessor(t *testing.T) {
	if os.Getenv("GO_TOUR_SURFACE_ARTIFACT_SUCCESSOR_PROOF") != "1" {
		t.Skip("requires the retained local Surface and applied reconciliation evidence")
	}
	defer contentidentity.BeginMemoization()()
	root := repositoryRoot(t)
	c, err := checkedCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := AttachRegisteredTranslationPackagesReadonly(root, c); err != nil {
		t.Fatal(err)
	}
	AttachPageReplacementInvocation(root, c)
	AttachIntegratedSurfaceAuthority(c)
	if err := c.UseTranslationPackage("learn-docs-v1"); err != nil {
		t.Fatal(err)
	}
	const (
		locale    = "zh-CN"
		review079 = "20261119-zh-CN-integrated-surface-002"
		review060 = "20261026-zh-CN-integrated-surface-005"
		oldID     = "00a849ced4775e5dc75d72ecbdc81549135697ba84c51d26d05ac84d4989b866"
		currentID = "43d6ed909ba63bed19612b52dadf0a1ba70d2e1231a25a381a7dfa49b3b2098c"
		path      = "_content/doc/index.html"
	)
	if len(c.TranslationScope) != 51 || c.TranslationScope[49] != currentID {
		t.Fatal("expected the complete current package and exact index 50 successor")
	}
	load := func(path string, value any) {
		t.Helper()
		b, err := readRegular(root, path)
		if err != nil {
			t.Fatal(err)
		}
		if err := StrictJSON(b, value); err != nil {
			t.Fatal(err)
		}
	}
	read := func(review string) *i18n.SurfaceReviewAuthority {
		t.Helper()
		a, err := c.SurfaceAuthorityReader(root, locale, review, false, c)
		if err != nil {
			t.Fatal(review, err)
		}
		return a
	}
	t.Run("eleven-qc028-batch079-artifacts", func(t *testing.T) {
		a := read(review079)
		var batch i18n.RetranslationBatchManifest
		var snapshot i18n.QualityCheckSnapshotManifest
		load("data/retranslation-runs/zh-CN/chatgpt-zh-CN-079/manifest.json", &batch)
		load("data/quality-check-snapshots/zh-CN/learn-docs-v1-qc-028/manifest.json", &snapshot)
		covered := map[string]bool{}
		for _, f := range a.Findings {
			for _, artifact := range f.Artifacts {
				u := artifact.Unit
				exact, err := c.ExactSourceTranslationUnit(u.SourcePath, u.UnitKind, u.SourceSHA256)
				if err != nil || exact.ID != u.UnitID || covered[u.UnitID] || artifact.SnapshotID != snapshot.SnapshotID ||
					u.Index < 1 || u.Index > len(snapshot.Units) || !reflect.DeepEqual(u, snapshot.Units[u.Index-1]) {
					t.Fatal("current/frozen batch 079 coordinate changed", u.UnitID, err)
				}
				covered[u.UnitID] = true
			}
		}
		if len(covered) != 11 || len(batch.Units) != 11 || len(snapshot.Units) != 51 {
			t.Fatal("wrong retained fixture scope", len(covered), len(batch.Units), len(snapshot.Units))
		}
		for _, u := range batch.Units {
			if !covered[u.UnitID] {
				t.Fatal("batch Unit outside reviewed exact set", u.UnitID)
			}
		}
	})
	t.Run("historical-batch060-receipt", func(t *testing.T) {
		membership, err := readPackageMembership(root)
		if err != nil || membership == nil || len(membership.Predecessors) != 2 {
			t.Fatal("expected the two registered composition predecessors", err)
		}
		for i, want := range []struct {
			id    string
			pages int
		}{{"learn-docs-v1", 49}, {"docs-entry-v1", 2}} {
			p := membership.Predecessors[i]
			member, err := i18n.HistoricalTranslationPackageCatalog(c, p.Package, p.Authority)
			if err != nil || p.Package != want.id || len(member.TranslationScope) != want.pages {
				t.Fatal("wrong historical composition predecessor", p.Package, err)
			}
		}
		a := read(review060)
		var old i18n.SurfaceCandidateArtifact
		count := 0
		for _, f := range a.Findings {
			for _, artifact := range f.Artifacts {
				count++
				if artifact.Unit.SourcePath == path {
					old = artifact
				}
			}
		}
		if count != 6 || old.SnapshotID != "docs-entry-v1-qc-002" || old.Unit.UnitID != oldID || old.Unit.Index != 1 {
			t.Fatal("historical receipt identity changed", count, old)
		}
		if err := i18n.ValidateSurfaceCandidateArtifact(root, c, locale, old); err == nil || !strings.Contains(err.Error(), "UnitID differs from exact source mapping") {
			t.Fatal("current Surface validation must still require the current UnitID", err)
		}
		for _, tc := range []struct {
			name, want string
			change     func(*i18n.QualityCheckSnapshotUnit)
		}{
			{"wrong-unit", "differs from reviewed Snapshot", func(u *i18n.QualityCheckSnapshotUnit) { u.UnitID = currentID }},
			{"wrong-path", "exact source mapping requires one", func(u *i18n.QualityCheckSnapshotUnit) { u.SourcePath += ".wrong" }},
			{"wrong-sha", "exact source mapping requires one", func(u *i18n.QualityCheckSnapshotUnit) { u.SourceSHA256 = strings.Repeat("0", 64) }},
			{"wrong-candidate", "differs from reviewed Snapshot", func(u *i18n.QualityCheckSnapshotUnit) { u.CandidateSHA256 = strings.Repeat("0", 64) }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				bad := old
				tc.change(&bad.Unit)
				if err := i18n.ValidateReviewedSurfaceCandidateArtifacts(root, c, locale, []i18n.SurfaceCandidateArtifact{bad}); err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatal("changed artifact passed or hit the wrong gate", err)
				}
			})
		}
		t.Run("missing-native-proof", func(t *testing.T) {
			const manifest = "data/quality-check-snapshots/zh-CN/docs-entry-v1-qc-002/manifest.json"
			b, err := readRegular(root, manifest)
			if err != nil {
				t.Fatal(err)
			}
			sparse := t.TempDir()
			writeFixture(t, sparse, manifest, b)
			if err := i18n.ValidateReviewedSurfaceCandidateArtifacts(sparse, c, locale, []i18n.SurfaceCandidateArtifact{old}); err == nil || !strings.Contains(err.Error(), "lacks applied representation authority") {
				t.Fatal("historical UnitID accepted without native successor authority", err)
			}
		})
	})
	t.Run("historical-authority-gates", func(t *testing.T) {
		var sealed IntegratedSurfaceReceipt
		load("data/locale-language/zh-CN/surface/"+review060+".json", &sealed)
		var unified i18n.UnifiedGlossaryReview
		load(sealed.Scope.UnifiedReview.Path, &unified)
		for _, tc := range []struct {
			name, want string
			change     func(*IntegratedSurfaceReceipt)
		}{
			{"receipt-identity", "receipt/scope identity mismatch", func(r *IntegratedSurfaceReceipt) { r.Identity = "changed" }},
			{"reviewer-session", "locale language role/session collision", func(r *IntegratedSurfaceReceipt) { r.Reviewer = unified.GenerationSession }},
			{"closure", "Surface context changed", func(r *IntegratedSurfaceReceipt) {
				r.Scope.Closures = append([]Reference(nil), r.Scope.Closures...)
				r.Scope.Closures[0].SHA256 = strings.Repeat("0", 64)
			}},
			{"duplicate-finding", "Surface finding outside reviewed scope", func(r *IntegratedSurfaceReceipt) {
				r.ExactFindings = append(append([]SurfaceFinding(nil), r.ExactFindings...), r.ExactFindings[0])
			}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				r := sealed
				tc.change(&r)
				if tc.name != "receipt-identity" {
					r.Scope.Identity = ""
					r.Scope.Identity = identity(r.Scope)
					r.Identity = ""
					r.Identity = identity(r)
				}
				if err := validateIntegratedSurfaceAuthority(root, c, r, nil, false); err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatal("historical authority accepted a change or hit the wrong gate", err)
				}
			})
		}
	})
}
