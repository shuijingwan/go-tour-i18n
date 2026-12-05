package i18n_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/site"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

func TestQC036AggregateSurfaceReopenHistory(t *testing.T) {
	if os.Getenv("GO_TOUR_QC036_AGGREGATE_SURFACE_REOPEN") != "1" {
		t.Skip("requires the recorded QC036 closure and Integrated Surface 003 receipt")
	}
	root, c := qc034RegisteredCatalog(t)
	if err := c.UseTranslationPackage("learn-docs-v1"); err != nil {
		t.Fatal(err)
	}
	const review = "20261204-zh-CN-integrated-surface-003"
	b, err := os.ReadFile(filepath.Join(root, "data/locale-language/zh-CN/surface", review+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var receipt sitecontent.IntegratedSurfaceReceipt
	if err := json.Unmarshal(b, &receipt); err != nil {
		t.Fatal(err)
	}
	o := i18n.QualityCheckSurfaceReopenOptions{
		Locale: "zh-CN", PreviousSnapshotID: "learn-docs-v1-qc-036", SurfaceReviewID: review,
		ReopenID: "learn-docs-qc-036-integrated-surface-003-reopen-001", IntegratedSurface: true,
	}
	for _, f := range receipt.ExactFindings {
		if f.Class != i18n.SurfaceTranslationUnitLanguage {
			continue
		}
		if len(f.Artifacts) != 1 {
			t.Fatalf("expected one exact artifact for %s", f.ID)
		}
		o.Findings = append(o.Findings, f.Finding)
		o.UnitIDs = append(o.UnitIDs, f.Artifacts[0].Unit.UnitID)
	}
	if len(o.UnitIDs) != 9 {
		t.Fatalf("expected all nine TU findings, got %d", len(o.UnitIDs))
	}
	i18n.CheckQC036AggregateSurfaceReopenHistory(t, root, c, o)
}

func TestQC028HistoricalSurfaceMachineCatalog(t *testing.T) {
	if os.Getenv("GO_TOUR_QC028_HISTORICAL_SURFACE") != "1" {
		t.Skip("requires local QC034 and Batch 090 evidence for the real historical Surface reader")
	}
	root, c := qc034RegisteredCatalog(t)
	i18n.CheckQC028SurfaceMachineHistory(t, root, c)
}

func TestQC034CurrentMachineCandidateKeepsReceiptWorld(t *testing.T) {
	if os.Getenv("GO_TOUR_QC034_MACHINE_SELECTION") != "1" {
		t.Skip("requires local QC034 and Batch 090 evidence for the installed machine selection")
	}
	root, c := qc034RegisteredCatalog(t)
	i18n.CheckQC034CurrentMachineCandidate(t, root, c)
}

func TestQC035OrdinaryRevisionEffectiveHistory(t *testing.T) {
	if os.Getenv("GO_TOUR_QC035_REVISION_HISTORY") != "1" {
		t.Skip("requires the recorded QC035 Snapshot, its original QC lineage, and Batch 090 evidence")
	}
	root, c := qc034RegisteredCatalog(t)
	i18n.CheckQC035OrdinaryRevisionEffectiveHistory(t, root, c)
}

func TestQC036FinalizationSurfaceMachineHistory(t *testing.T) {
	if os.Getenv("GO_TOUR_QC036_CLOSURE_HISTORY") != "1" {
		t.Skip("requires the recorded QC036 finalization and its original Surface lineage")
	}
	root, c := qc034RegisteredCatalog(t)
	i18n.CheckQC036FinalizationSurfaceMachineHistory(t, root, c)
}

func TestQC036HistoricalSiblingReviewerLineage(t *testing.T) {
	if os.Getenv("GO_TOUR_QC036_CLOSURE_HISTORY") != "1" {
		t.Skip("requires the recorded QC036 and docs-entry Reviewer lineage")
	}
	root, c := qc034RegisteredCatalog(t)
	i18n.CheckQC036HistoricalSiblingReviewerLineage(t, root, c)
}

func qc034RegisteredCatalog(t *testing.T) (string, *i18n.Catalog) {
	t.Helper()
	t.Cleanup(contentidentity.BeginMemoization())
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	c, err := i18n.BuildCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := sitecontent.AttachRegisteredTranslationPackagesReadonly(root, c); err != nil {
		t.Fatal(err)
	}
	sitecontent.AttachIntegratedSurfaceAuthority(c)
	site.AttachPreviewFailureAuthority(c)
	return root, c
}
