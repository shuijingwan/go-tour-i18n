package sitecontent

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Explicit readonly real-receipt probe. The before run uses a Go overlay only
// to print the native gate's exact operands; no formal bytes are changed.
func TestHistoricalReconciliationPackageScopeReadonly(t *testing.T) {
	mode := os.Getenv("GO_TOUR_HISTORICAL_PACKAGE_SCOPE_PROBE")
	if mode == "" {
		t.Skip("explicit readonly historical package scope proof")
	}
	done := contentidentity.BeginMemoization()
	defer done()
	root := repositoryRoot(t)
	c, err := i18n.BuildCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := AttachRegisteredTranslationPackages(root, c); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"learn-docs-qc014-machine-successors", "site-shell-qc001-machine-successors"} {
		t.Run(name, func(t *testing.T) {
			path := "data/translation-unit-reconciliations/zh-CN/" + name + "/receipt.json"
			b, err := readRegular(root, path)
			if err != nil {
				t.Fatal(err)
			}
			var receipt i18n.RepresentationReconciliation
			if err := json.Unmarshal(b, &receipt); err != nil {
				t.Fatal(err)
			}
			scoped := *c
			if err := scoped.UseTranslationPackage(receipt.Options.Package); err != nil {
				t.Fatal(err)
			}
			u := receipt.Units[0].Replacement
			world := &scoped
			r, err := scoped.ReplacementResolver(root, &scoped, receipt.Options.HistoricalDocuments)
			if err != nil {
				t.Fatal(err)
			}
			if r.EventCatalog != nil {
				world = r.EventCatalog
			}
			_, _, err = i18n.NewRepresentationSuccessorVerifier(root, world, "zh-CN").VerifyHistorical(u.OldUnitID, u.CurrentUnitID)
			if mode == "before" && receipt.Options.Package == "learn-docs-v1" {
				if err == nil || !strings.Contains(err.Error(), "complete initial independent QC required for machine reconciliation") {
					t.Fatal("expected exact original gate", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			t.Logf("path=%s package=%s current_scope=%d error=%v", path, receipt.Options.Package, len(scoped.TranslationScope), err)
		})
	}
}

func TestQC036StructuredBaselineUsesHistoricalPageOwner(t *testing.T) {
	if os.Getenv("GO_TOUR_QC036_STRUCTURED_BASELINE") != "1" {
		t.Skip("requires the recorded QC036 and historical Structured baseline")
	}
	defer contentidentity.BeginMemoization()()
	root := repositoryRoot(t)
	v := newClosureValidation(root)
	c, err := v.packageCatalog("learn-docs-v1")
	if err != nil {
		t.Fatal(err)
	}
	page := Reference{"data/quality-check-snapshots/zh-CN/learn-docs-v1-qc-036/finalization.json", "aee2d7b629a106a65764caff6ad313ff11f6e66737790445adafad5fb948a936"}
	var f i18n.QualityCheckFinalization
	if err := v.readReference(root, page, &f); err != nil || len(f.Units) != 51 {
		t.Fatal("expected the complete QC036 finalization", err)
	}
	t.Run("wrong-owner-manifest-SHA", func(t *testing.T) {
		bad := f
		bad.SnapshotManifestSHA256 = digest(nil)
		if _, err := v.preparePageHistory(c, bad); err == nil || v.pageHistoryOwner != nil {
			t.Fatal("bad manifest installed a historical owner", err)
		}
	})
	if _, err := v.preparePageHistory(c, f); err != nil || v.pageHistoryOwner == nil || c.CandidateSnapshotConsumedFresh != nil {
		t.Fatal("expected a private finalized historical owner", err)
	}
	ref := Reference{"data/site-workflow/zh-CN/learn-docs-v1/closure/67837cd680ff6109a5c77d2a948416ba950051b733f5a3e6c0349069211f4299.json", "26bc09578d66b0c5ce60f10e37fd0bb63dbab755989ff71e62aa0a5c7a085936"}
	t.Run("wrong-baseline-SHA", func(t *testing.T) {
		bad := ref
		bad.SHA256 = digest(nil)
		if _, err := v.historicalStructuredClosure(root, bad, map[string]bool{}); err == nil {
			t.Fatal("bad Closure reference accepted")
		}
	})
	b, err := v.historicalStructuredClosure(root, ref, map[string]bool{})
	if err != nil {
		t.Fatal("readonly historical baseline reconstruction", err)
	}
	if b.Closure.PageFinalization == nil || b.Closure.PageFinalization.Path != "data/quality-check-snapshots/zh-CN/learn-docs-v1-qc-017/finalization.json" ||
		len(b.Files) != 56 || len(b.Owners) != 7 || len(c.TranslationScope) != 51 || c.TranslationScope[25] != f.Units[25].UnitID {
		t.Fatal("history changed the baseline inventory or enclosing current scope")
	}
	if err := v.verify(); err != nil {
		t.Fatal("final dependency recheck", err)
	}
	t.Log("QC017: 49 historical Pages and 7 Structured assets; the 51-Page current owner remained separate")
}
