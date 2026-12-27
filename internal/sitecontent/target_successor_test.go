package sitecontent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Real 122-TU and 51-Page finalized lineages share the current glossary.
// All mutations below are confined to the copied fixture, never formal state.
func TestCampaignPlanCrossPackageSuccessorSelection(t *testing.T) {
	root, cat := crossPackageReplacementFixture(t)
	f, _, err := i18n.RequireCurrentCanonicalQualityCheck(root, "zh-CN", cat)
	if err != nil || f.SnapshotID != "qc-018" || len(f.Units) != 122 {
		t.Fatalf("current Tour authorization: %v %v", f, err)
	}
	t.Log("historical and current foreign Snapshots excluded from Tour authorization")
	d, err := i18n.DiagnoseQualityCheckAuthorization(root, cat, "zh-CN", "qc-018")
	if err != nil || !d.CanonicalAuthorized || d.ReviewerACount != 122 {
		t.Fatalf("historical Tour authorization: %+v %v", d, err)
	}
	assertCrossPackageTourMutationBoundary(t, root, cat)
	// Verify the unchanged shared Learn/Docs authority with its own scope.
	packageCat := *cat
	if err := packageCat.UseTranslationPackage("learn-docs-v1"); err != nil {
		t.Fatal(err)
	}
	// The installed glossary bytes are unchanged, but the shared corpus
	// now has a newer complete review. Current package consumers verify
	// today's authorization against the immutable original A, without
	// requiring an old review Snapshot to be newly issuable.
	const id = "learn-docs-v1-qc-045"
	learn, err := i18n.RequireCurrentTranslationAuthorization(root, &packageCat, "zh-CN", id)
	if err != nil || !learn.Ready() || len(learn.Units) != 51 || learn.Historical.Finalization.SnapshotID != id ||
		len(learn.Historical.Finalization.Units) != 51 {
		t.Fatal("shared Learn/Docs authorization", err)
	}
	if files, err := i18n.FinalizedTranslationPackageCandidates(root, &packageCat, "zh-CN", id); err != nil || len(files) != 51 {
		t.Fatal("registered package consumer", err)
	}
	if _, err := i18n.VerifyQualityCheckFinalization(root, &packageCat, "zh-CN", "learn-docs-v1-qc-044"); err == nil {
		t.Fatal("historical replacement predecessor became current")
	}
	// Check both original closure files unchanged. A verified historical
	// Shell can explain the predecessor, but cannot supply current coverage.
	g, err := LoadCurrent(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"data/site-workflow/zh-CN/learn-docs-v1/closure/9dd13c2a7bb4e257a90e914266bae635f6c318f09968b16be2c0e08b64f28938.json",
		"data/site-workflow/zh-CN/site-v2-shell/closure/2e4a9980cc47ec0f3daa082753790bae61af9942acf49ec83b2ba5e15d664f9c.json",
	} {
		ref, err := ReferenceFile(root, path)
		if err != nil {
			t.Fatal(err)
		}
		before, _ := readRegular(root, path)
		closure, _, err := CheckPackageClosure(root, ref)
		if err != nil {
			t.Fatal(err)
		}
		if (validateCurrentCompletedPackage(g, closure) == nil) != (closure.Package == "learn-docs-v1") {
			t.Fatal("historical and current closures were conflated", closure.Package)
		}
		after, _ := readRegular(root, path)
		if !bytes.Equal(before, after) {
			t.Fatal("closure verification mutated evidence")
		}
	}
}

func crossPackageReplacementFixture(t *testing.T) (string, *i18n.Catalog) {
	t.Helper()
	root, _, cat, _ := currentTourCheckpointFixture(t)
	if err := AttachRegisteredTranslationPackages(root, cat); err != nil {
		t.Fatal(err)
	}
	AttachIntegratedSurfaceAuthority(cat)
	return root, cat
}

func assertCrossPackageTourMutationBoundary(t *testing.T, root string, cat *i18n.Catalog) {
	t.Helper()
	path := "data/quality-check-snapshots/zh-CN/qc-018/manifest.json"
	original, err := readRegular(root, path)
	if err != nil {
		t.Fatal(err)
	}
	for _, mutation := range []string{"membership", "identity", "foreign-id", "foreign-descriptor-disguise", "current-foreign-descriptor-disguise"} {
		t.Run(mutation, func(t *testing.T) {
			var s i18n.QualityCheckSnapshotManifest
			if err := json.Unmarshal(original, &s); err != nil {
				t.Fatal(err)
			}
			switch mutation {
			case "membership":
				s.Units = s.Units[1:]
				s.UnitCount--
				s.PageCount--
				for i := range s.Units {
					s.Units[i].Index = i + 1
				}
			case "identity":
				s.Units[0].CandidateSHA256 = digest([]byte("corrupted candidate identity"))
			case "foreign-id":
				s.Units[0].UnitID = "unknown-unit"
			case "foreign-descriptor-disguise", "current-foreign-descriptor-disguise":
				id := "learn-docs-v1-qc-044"
				if mutation == "current-foreign-descriptor-disguise" {
					id = "learn-docs-v1-qc-045"
				}
				foreign, err := readRegular(root, "data/quality-check-snapshots/zh-CN/"+id+"/manifest.json")
				if err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(foreign, &s); err != nil {
					t.Fatal(err)
				}
				s.SnapshotID = "qc-018"
			}
			b, _ := json.Marshal(s)
			writeFixture(t, root, path, b)
			defer writeFixture(t, root, path, original)
			if _, _, err := i18n.RequireCurrentCanonicalQualityCheck(root, "zh-CN", cat); err == nil {
				t.Fatal("corrupt current Tour finalized set authorized")
			}
		})
	}
}

func TestCampaignPlanCrossPackageReplacementEvidenceBoundary(t *testing.T) {
	root, cat := crossPackageReplacementFixture(t)
	// Verify historical foreign evidence in its own reader. The current
	// Tour checkpoint is independent of unrelated archived Learn/Docs work.
	const directory = "data/quality-check-snapshots/zh-CN/"
	const prior = directory + "learn-docs-v1-qc-009/"
	const successor = directory + "learn-docs-v1-qc-010/"
	const reopen = "data/quality-check-reopens/zh-CN/20261011-zh-CN-integrated-surface-001-tu-reopen-002.json"
	var authorization i18n.QualityCheckSurfaceReopen
	b, err := readRegular(root, reopen)
	if err != nil || json.Unmarshal(b, &authorization) != nil || authorization.ReplacementContext == nil {
		t.Fatal("missing real replacement fixture")
	}
	// The original 49-Page package has a sealed historical checkpoint
	// covering the two replacement reopens, their evidence and both QC
	// manifests. Use its actual scope, without replaying later machine epochs.
	ref := authorization.ReplacementContext.HistoricalDocuments
	var documents HistoricalPageRepresentations
	if err := readReference(root, Reference{ref.Path, ref.SHA256}, &documents); err != nil {
		t.Fatal(err)
	}
	cat, err = i18n.HistoricalTranslationPackageCatalog(cat, documents.Package, documents.PackageSHA256)
	if err != nil {
		t.Fatal(err)
	}
	check := func() (*i18n.HistoricalFinalizationIntegrity, error) {
		h, err := i18n.ReadHistoricalTranslationIntegrity(root, cat, "zh-CN", "learn-docs-v1-qc-012")
		if err != nil {
			return nil, err
		}
		// The intermediate QC010 finalization is outside that checkpoint.
		// Verify its original bytes and its predecessor link separately.
		var f i18n.QualityCheckFinalization
		if err := readReference(root, Reference{successor + "finalization.json", "4a65bc1c8996da4beb9dd7f6d06424796fce852aa0fdb2c29f997c9d97851772"}, &f); err != nil {
			return nil, err
		}
		if f.PredecessorFinalization == nil || f.PredecessorFinalization.Path != prior+"finalization.json" || f.PreviousSnapshotID != "learn-docs-v1-qc-009" {
			return nil, fmt.Errorf("missing historical predecessor")
		}
		return h, nil
	}
	history, err := check()
	if err != nil {
		t.Fatal("historical replacement fixture", err)
	}
	var receipt IntegratedSurfaceReceipt
	if err := readReference(root, Reference{authorization.SurfaceReviewPath, authorization.SurfaceReviewSHA256}, &receipt); err != nil {
		t.Fatal(err)
	}
	unit := history.Finalization.Units[2].Snapshot
	inputs := map[string]string{
		"Surface-receipt":  authorization.SurfaceReviewPath,
		"Surface-evidence": receipt.Evidence.Path,
		"candidate":        unit.CandidatePath,
		"validation":       unit.ValidationPath,
	}
	for _, ref := range history.References {
		if strings.HasSuffix(ref.Path, ".review.json") && strings.Contains(ref.Path, "glossary-reviews/") {
			inputs["historical-glossary-review"] = ref.Path
			break
		}
	}
	if inputs["historical-glossary-review"] == "" {
		t.Fatal("missing historical review authority")
	}
	for name, path := range inputs {
		t.Run("tamper-"+name, func(t *testing.T) {
			before := mustReadFixture(t, root, path)
			defer writeFixture(t, root, path, before)
			writeFixture(t, root, path, append(bytes.Clone(before), []byte("forged mutation\n")...))
			if _, err := check(); err == nil {
				t.Fatal("altered historical input accepted", path)
			}
		})
	}
	for _, mutation := range []string{
		"missing-replacement-proof", "changed-replacement-proof", "missing-successor-reopen", "changed-predecessor-reopen",
		"historical-manifest", "historical-finalization-binding", "current-finalization", "no-formal-successor-lineage",
		"partial-foreign", "mixed-package", "unknown-full-inventory", "source-drift", "rebound-fake-old-id",
	} {
		t.Run(mutation, func(t *testing.T) {
			originals := map[string][]byte{}
			set := func(path string, bytes []byte) {
				if _, ok := originals[path]; !ok {
					b, err := readRegular(root, path)
					if err != nil {
						t.Fatal(err)
					}
					originals[path] = b
				}
				writeFixture(t, root, path, bytes)
			}
			defer func() {
				for path, b := range originals {
					writeFixture(t, root, path, b)
				}
			}()
			appendBytes := func(path string, missing bool) {
				b, err := readRegular(root, path)
				if err != nil {
					t.Fatal(err)
				}
				set(path, append(bytes.Clone(b), '\n'))
				if missing {
					if err := os.Remove(filepath.Join(root, path)); err != nil {
						t.Fatal(err)
					}
				}
			}
			switch mutation {
			case "missing-replacement-proof", "changed-replacement-proof":
				appendBytes(authorization.ReplacementContext.HistoricalDocuments.Path, mutation == "missing-replacement-proof")
			case "missing-successor-reopen":
				appendBytes(reopen, true)
			case "changed-predecessor-reopen":
				appendBytes(authorization.ReplacementContext.PredecessorReopen.Path, false)
			case "historical-finalization-binding", "current-finalization", "no-formal-successor-lineage":
				path := prior + "finalization.json"
				if mutation != "historical-finalization-binding" {
					path = successor + "finalization.json"
				}
				b, _ := readRegular(root, path)
				var f i18n.QualityCheckFinalization
				if err := json.Unmarshal(b, &f); err != nil {
					t.Fatal(err)
				}
				if mutation == "no-formal-successor-lineage" {
					f.PredecessorFinalization, f.PreviousSnapshotID = nil, ""
				} else {
					f.SnapshotManifestSHA256 = digest([]byte("rewritten finalization binding"))
				}
				b, _ = json.Marshal(f)
				set(path, b)
			default:
				b, _ := readRegular(root, prior+"manifest.json")
				var s i18n.QualityCheckSnapshotManifest
				if err := json.Unmarshal(b, &s); err != nil {
					t.Fatal(err)
				}
				switch mutation {
				case "partial-foreign":
					s.Units = s.Units[:48]
					s.UnitCount, s.PageCount = 48, 48
				case "mixed-package":
					b, _ := readRegular(root, directory+"qc-008/manifest.json")
					var tour i18n.QualityCheckSnapshotManifest
					if err := json.Unmarshal(b, &tour); err != nil {
						t.Fatal(err)
					}
					s.Units[0] = tour.Units[0]
				case "unknown-full-inventory":
					for i := range s.Units {
						s.Units[i].UnitID = digest([]byte(s.Units[i].UnitID + "invented"))
						s.Units[i].SourcePath = "unknown/" + s.Units[i].SourcePath
					}
				case "source-drift":
					s.Units[0].SourceSHA256 = digest([]byte("unsanctioned source drift"))
				case "historical-manifest":
					s.Units[0].CandidateSHA256 = digest([]byte("rewritten historical candidate"))
				case "rebound-fake-old-id":
					s.Units[31].UnitID = digest([]byte("invented historical representation"))
				}
				b, _ = json.Marshal(s)
				set(prior+"manifest.json", b)
				if mutation == "rebound-fake-old-id" {
					// Rebind the two immediate hashes and membership as well. Only
					// formal replacement evidence can authorize the invented ID.
					manifestSHA := digest(b)
					b, _ := readRegular(root, prior+"finalization.json")
					var f i18n.QualityCheckFinalization
					if err := json.Unmarshal(b, &f); err != nil {
						t.Fatal(err)
					}
					f.SnapshotManifestSHA256 = manifestSHA
					f.Units[31].UnitID, f.Units[31].Snapshot = s.Units[31].UnitID, s.Units[31]
					b, _ = json.Marshal(f)
					set(prior+"finalization.json", b)
					priorSHA := digest(b)
					b, _ = readRegular(root, successor+"finalization.json")
					if err := json.Unmarshal(b, &f); err != nil {
						t.Fatal(err)
					}
					f.PredecessorFinalization.SHA256 = priorSHA
					b, _ = json.Marshal(f)
					set(successor+"finalization.json", b)
				}
			}
			if _, err := check(); err == nil {
				t.Fatal("unproven foreign history bypassed strict finalized Snapshot selection")
			} else {
				t.Logf("fail closed: %v", err)
			}
		})
	}
}

// Real frozen evidence is copied read-only to an isolated tree. The only apply
// below is in t.TempDir; repository historical bytes are never changed.
func TestCampaignPlanHistoricalPromotionRecoveryBoundary(t *testing.T) {
	root := copiedHistoricalTourFixture(t)
	// After a real SEO refresh, this older TU-only regression must supply its
	// original metadata explicitly to recreate the pre-refresh fixture world.
	if source := os.Getenv("COURSE_HISTORY_RECOVERY_SOURCE"); source != "" {
		b, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, "locales/zh-CN/course-metadata.json", b)
	} else {
		b, err := readRegular(root, LocalePath("zh-CN"))
		if err != nil {
			t.Fatal(err)
		}
		var closure Locale
		if err := StrictJSON(b, &closure); err != nil {
			t.Fatal(err)
		}
		current, err := readRegular(root, "locales/zh-CN/course-metadata.json")
		if err != nil {
			t.Fatal(err)
		}
		for _, completion := range closure.Packages {
			for _, ref := range completion.Evidence {
				if ref.Path == "locales/zh-CN/course-metadata.json" && digest(current) != ref.SHA256 {
					t.Skip("pre-refresh regression requires explicit exact historical metadata source")
				}
			}
		}
	}
	cat, err := checkedCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	runHistoricalPromotionBoundary(t, root, cat)
}

func copiedHistoricalTourFixture(t *testing.T) string {
	t.Helper()
	root := copiedCanonicalLocaleFixture(t)
	// Exercise the manifest-only boundary even after the maintainer
	// legally finalizes this Snapshot in the real working tree.
	for _, name := range []string{"finalization.json", "quality-check-results.json"} {
		path := filepath.Join(root, "data/quality-check-snapshots/zh-CN/qc-008", name)
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
	return root
}

func runHistoricalPromotionBoundary(t *testing.T, root string, cat *i18n.Catalog) {
	d, err := i18n.DiagnoseQualityCheckAuthorization(root, cat, "zh-CN", "qc-007")
	if err != nil || d.ReviewerACount != 122 || d.CanonicalAuthorized {
		t.Fatalf("before current finalization: %+v %v", d, err)
	}
	scope, err := i18n.BuildQualityCheckScope(root, cat, i18n.QualityCheckScopeOptions{Locale: "zh-CN", SnapshotID: "qc-008", PreviousSnapshotID: "qc-007"})
	if err != nil || scope.CarryForwardCount != 122 || scope.CurrentResultCount != 0 || !scope.ReadyForFinalization {
		t.Fatalf("real evidence scope: %+v %v", scope, err)
	}
	closure, _ := readRegular(root, LocalePath("zh-CN"))
	f, _, err := i18n.FinalizeQualityCheck(root, cat, i18n.QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: "qc-008", PreviousSnapshotID: "qc-007"})
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range f.Units {
		if u.SourceSnapshotID == "qc-008" || len(u.CompatibilityChain) == 0 {
			t.Fatalf("false current Reviewer judgment: %+v", u)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "data/quality-check-snapshots/zh-CN/qc-008/quality-check-results.json")); !os.IsNotExist(err) {
		t.Fatal("fake current results")
	}
	after, _ := readRegular(root, LocalePath("zh-CN"))
	if string(closure) != string(after) {
		t.Fatal("recovery rewrote closure")
	}
	if _, err = i18n.VerifyQualityCheckFinalization(root, cat, "zh-CN", "qc-008"); err != nil {
		t.Fatal(err)
	}
	d, err = i18n.DiagnoseQualityCheckAuthorization(root, cat, "zh-CN", "qc-007")
	if err != nil || !d.CanonicalAuthorized || d.ReviewerACount != 122 {
		t.Fatalf("current authorization: %+v %v", d, err)
	}
	_, err = planTourSurfaceLanguage(root, "zh-CN")
	if err == nil {
		t.Fatal("TU successor incorrectly carried derived SEO for delivery")
	}
	if strings.Contains(err.Error(), "historical closure evidence changed") {
		t.Fatalf("did not cross authorized Tour successor: %v", err)
	}
	t.Logf("next real consumer blocker: %v", err)
}

func TestCampaignPlanCourseSEOHistoryRecoveryBoundary(t *testing.T) {
	source := os.Getenv("COURSE_HISTORY_RECOVERY_SOURCE")
	if source == "" {
		t.Skip("explicit historical metadata source required for real-evidence integration fixture")
	}
	old, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	root := copiedHistoricalTourFixture(t)
	// The maintainer has finalized qc-008. Copy that exact evidence; do not
	// regenerate a Reviewer result or a finalization in this regression.
	b, err := readRegular(repositoryRoot(t), "data/quality-check-snapshots/zh-CN/qc-008/finalization.json")
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, "data/quality-check-snapshots/zh-CN/qc-008/finalization.json", b)
	cat, err := checkedCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	closure, _ := readRegular(root, LocalePath("zh-CN"))
	metadata, _ := readRegular(root, "locales/zh-CN/course-metadata.json")
	_, beforeErr := i18n.AuthorizeHistoricalCourseMetadataReference(root, "zh-CN", digest(old), cat)
	if beforeErr == nil {
		t.Fatal("unrecorded transition accepted")
	}
	e, _, err := i18n.RecoverCourseMetadataHistory(root, cat, "zh-CN", old, true)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"flowcontrol/9", "concurrency/1", "concurrency/2", "concurrency/5", "concurrency/6", "concurrency/9"}
	if strings.Join(e.StalePages, ",") != strings.Join(want, ",") {
		t.Fatal(e.StalePages)
	}
	plan, err := PlanLocaleLanguage(root, "zh-CN")
	if err != nil {
		t.Fatalf("post-recovery next blocker: %v", err)
	}
	blocked := []string{}
	for _, work := range plan.Work {
		if work.Package == "tour-v1" && work.State != "carry" {
			blocked = append(blocked, work.ID+":"+work.State)
		}
	}
	if len(blocked) == 0 {
		t.Fatal("derived recovery incorrectly carried affected consumers")
	}
	t.Logf("next actual Tour work: %v", blocked)
	after, _ := readRegular(root, LocalePath("zh-CN"))
	if string(after) != string(closure) {
		t.Fatal("closure changed")
	}
	after, _ = readRegular(root, "locales/zh-CN/course-metadata.json")
	if string(after) != string(metadata) {
		t.Fatal("metadata changed")
	}
}
