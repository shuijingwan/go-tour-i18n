package i18n

import (
	"bytes"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

func TestSurfaceCandidateBatchReusesHistoricalRepresentation(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, c, original, plan, receiptRef, _ := authorizationMachineFixtureSize(t, 3, 2)
	resolution, err := c.ReplacementResolver(root, c, plan.Receipt.Options.HistoricalDocuments)
	if err != nil {
		t.Fatal(err)
	}
	s := *original
	s.SnapshotID = "surface-frozen-representation"
	_, s.ContentPackage, err = snapshotPackageCatalog(resolution.HistoricalCatalog, plan.Receipt.Options.Package)
	if err != nil {
		t.Fatal(err)
	}
	s.ContentPackage.AuthorityReferences, err = snapshotPackageReferences(root, "zh-CN", resolution.HistoricalCatalog)
	if err != nil {
		t.Fatal(err)
	}
	path := "data/quality-check-snapshots/zh-CN/" + s.SnapshotID + "/manifest.json"
	writeSnapshotSource(t, root, path, mustJSON(s))
	artifacts := []SurfaceCandidateArtifact{{SnapshotID: s.SnapshotID, Unit: s.Units[0]}, {SnapshotID: s.SnapshotID, Unit: s.Units[1]}}
	resolve := c.ReplacementResolver
	calls := 0
	c.ReplacementResolver = func(root string, c *Catalog, ref GlossaryArchiveReference) (*TranslationUnitReplacementResolution, error) {
		calls++
		return resolve(root, c, ref)
	}
	for _, a := range artifacts {
		if err := ValidateSurfaceCandidateArtifact(root, c, "zh-CN", a); err != nil {
			t.Fatal("single artifact", err)
		}
	}
	if calls != 2 {
		t.Fatal("single calls not independent", calls)
	}
	calls = 0
	if err := ValidateSurfaceCandidateArtifacts(root, c, "zh-CN", artifacts); err != nil {
		t.Fatal("batch", err)
	}
	if calls != 1 {
		t.Fatal("same frozen Snapshot reconstructed more than once", calls)
	}
	if err := ValidateSurfaceCandidateArtifacts(root, c, "zh-CN", artifacts); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatal("catalog escaped invocation lifetime", calls)
	}
	for _, name := range []string{"source-mapping", "source-sha", "membership", "candidate-sha"} {
		t.Run(name, func(t *testing.T) {
			bad := append([]SurfaceCandidateArtifact(nil), artifacts...)
			switch name {
			case "source-mapping":
				bad[1].Unit.UnitID = artifacts[0].Unit.UnitID
			case "source-sha":
				bad[1].Unit.SourceSHA256 = strings.Repeat("0", 64)
			case "membership":
				bad[1].Unit.Index++
			case "candidate-sha":
				bad[1].Unit.CandidateSHA256 = strings.Repeat("0", 64)
			}
			if err := ValidateSurfaceCandidateArtifacts(root, c, "zh-CN", bad); err == nil {
				t.Fatal("cached world replaced per-artifact verification")
			}
		})
	}
	for name, refPath := range map[string]string{
		"snapshot": path, "receipt": receiptRef.Path,
		"historical-representation": plan.Receipt.Options.HistoricalDocuments.Path,
		"impact":                    plan.Receipt.Options.Impact.Path, "qc": plan.Receipt.QCInputs[0].Path,
		"machine-raw":         plan.Receipt.Units[0].CurrentRaw.Path,
		"selected-candidate":  artifacts[1].Unit.CandidatePath,
		"selected-validation": artifacts[1].Unit.ValidationPath,
		"physical-source":     artifacts[1].Unit.SourcePath,
	} {
		t.Run("warm-tamper-"+name, func(t *testing.T) {
			context := map[string]surfaceSnapshotEvidence{}
			if err := validateSurfaceCandidateArtifact(root, c, "zh-CN", artifacts[0], nil, false, context); err != nil {
				t.Fatal(err)
			}
			before, err := readSnapshotReferencedFile(root, refPath)
			if err != nil {
				t.Fatal(err)
			}
			defer writeSnapshotSource(t, root, refPath, before)
			writeSnapshotSource(t, root, refPath, append(bytes.Clone(before), ' '))
			if err := validateSurfaceCandidateArtifact(root, c, "zh-CN", artifacts[1], nil, false, context); err == nil {
				t.Fatal("warm references hid tamper")
			}
		})
	}
	// A different Snapshot can execute native resolution after the first one
	// was last consulted. The final guard must still rebind the first manifest.
	t.Run("final-reference-guard", func(t *testing.T) {
		other := s
		other.SnapshotID = "surface-second-frozen-snapshot"
		writeSnapshotSource(t, root, "data/quality-check-snapshots/zh-CN/"+other.SnapshotID+"/manifest.json", mustJSON(other))
		before, err := readSnapshotReferencedFile(root, path)
		if err != nil {
			t.Fatal(err)
		}
		defer writeSnapshotSource(t, root, path, before)
		defer func() { c.ReplacementResolver = resolve }()
		n := 0
		c.ReplacementResolver = func(root string, c *Catalog, ref GlossaryArchiveReference) (*TranslationUnitReplacementResolution, error) {
			r, err := resolve(root, c, ref)
			n++
			if n == 2 {
				writeSnapshotSource(t, root, path, append(bytes.Clone(before), ' '))
			}
			return r, err
		}
		mixed := append([]SurfaceCandidateArtifact(nil), artifacts...)
		mixed[1].SnapshotID = other.SnapshotID
		err = ValidateSurfaceCandidateArtifacts(root, c, "zh-CN", mixed)
		if err == nil || !strings.Contains(err.Error(), s.SnapshotID) {
			t.Fatal("last native work concealed earlier Snapshot mutation", err)
		}
	})
	// Historical package projection must not add a current Glossary gate for
	// ordinary artifacts; current native machine artifacts still require it.
	t.Run("glossary-worlds", func(t *testing.T) {
		machine := *original
		machine.SnapshotID = "surface-current-machine-artifact"
		machine.ContentPackage = nil
		unit := (&machineSelection{receipt: plan.Receipt, unit: plan.Receipt.Units[0], ref: receiptRef}).snapshot(1)
		machine.Units = []QualityCheckSnapshotUnit{unit}
		machine.UnitCount = 1
		machine.PageCount = 1
		machine.ExampleCount = 0
		writeSnapshotSource(t, root, "data/quality-check-snapshots/zh-CN/"+machine.SnapshotID+"/manifest.json", mustJSON(machine))
		current := SurfaceCandidateArtifact{SnapshotID: machine.SnapshotID, Unit: unit}
		if err := ValidateSurfaceCandidateArtifact(root, c, "zh-CN", current); err != nil {
			t.Fatal("current machine fixture", err)
		}
		if err := ValidateSurfaceCandidateArtifacts(root, c, "zh-CN", []SurfaceCandidateArtifact{current}); err != nil {
			t.Fatal(err)
		}
		gpath := glossaryReviewGlossaryPath("zh-CN")
		g, err := readSnapshotReferencedFile(root, gpath)
		if err != nil {
			t.Fatal(err)
		}
		defer writeSnapshotSource(t, root, gpath, g)
		writeSnapshotSource(t, root, gpath, append(bytes.Clone(g), []byte("\n# new current epoch without Review\n")...))
		if err := RequireCurrentGlossaryReview(root, "zh-CN"); err == nil {
			t.Fatal("fixture did not stale the Review")
		}
		for _, a := range artifacts {
			if err := ValidateSurfaceCandidateArtifact(root, c, "zh-CN", a); err != nil {
				t.Fatal("historical single imposed current Review", err)
			}
		}
		if err := ValidateSurfaceCandidateArtifacts(root, c, "zh-CN", artifacts); err != nil {
			t.Fatal("historical batch imposed current Review", err)
		}
		if err := ValidateSurfaceCandidateArtifact(root, c, "zh-CN", current); err == nil {
			t.Fatal("single lost current Review gate")
		}
		if err := ValidateSurfaceCandidateArtifacts(root, c, "zh-CN", []SurfaceCandidateArtifact{current}); err == nil {
			t.Fatal("batch lost current Review gate")
		}
	})
}
