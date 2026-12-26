package sitecontent

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestSnapshotInheritedCurrentValidationBridgeMembershipContext(t *testing.T) {
	checkSnapshotInheritedCurrentValidationBridgeContext(t, false)
}

func TestSnapshotInheritedCurrentValidationBridgeRepresentationContext(t *testing.T) {
	checkSnapshotInheritedCurrentValidationBridgeContext(t, true)
}

func checkSnapshotInheritedCurrentValidationBridgeContext(t *testing.T, representation bool) {
	checkApprovedIntervalLifecycleWithPackage(t, false, representation, func(t *testing.T, root string, c *i18n.Catalog, reopen i18n.CurrentValidationReopenOptions, batch, approvedID string, _ i18n.GenerationBundleOptions) {
		c.DerivedTransportCodecReader = derivedApprovedCodec
		cvpredBridgeFixtureContext(t, root, c)
		writeFixture(t, root, "internal/i18n/current_validation_same_unit_bridge.go", mustReadFixture(t, repositoryRoot(t), "internal/i18n/current_validation_same_unit_bridge.go"))
		id := c.TranslationScope[0] // The sealed cvpred sibling, not the approved interval.
		const reviewed = "approved-after-retry"
		const finding = "Improve ordinary prose."
		for _, judgement := range []struct{ id, rating, finding string }{{id, "B", finding}, {approvedID, "A", ""}} {
			if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: reopen.Locale, SnapshotID: reviewed, PreviousSnapshotID: reopen.PreviousSnapshotID, ReviewerSession: "independent-membership-bridge-reviewer", UnitIDs: []string{judgement.id}, Rating: judgement.rating, Finding: judgement.finding}); err != nil {
				t.Fatal(err)
			}
		}
		reviewPath := "engineering/membership-cvpred-review.md"
		reviewBytes := []byte("Independent Reviewer B: Improve ordinary prose.\n")
		writeFixture(t, root, reviewPath, reviewBytes)
		bridge, err := i18n.PrepareSameUnitRepresentationBridge(root, c, i18n.SameUnitBridgeOptions{Locale: reopen.Locale, ContentPackage: reopen.ContentPackage, BridgeID: "membership-cvpred-bridge", PreviousSnapshotID: reviewed, SnapshotSHA256: digest(mustReadFixture(t, root, "data/quality-check-snapshots/zh-CN/"+reviewed+"/manifest.json")), ReviewerEvidence: i18n.GlossaryArchiveReference{Path: reviewPath, SHA256: digest(reviewBytes)}, UnitIDs: []string{id}, Record: true})
		if err != nil {
			t.Fatal("cvpred bridge fixture", err)
		}
		publish := func(previous, bridgeID string) string {
			t.Helper()
			e, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: reopen.Locale, Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}, AllowReexport: true, PreviousSnapshotID: previous, RepresentationBridgeID: bridgeID})
			if err != nil {
				t.Fatal(err)
			}
			bundle, m, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: reopen.Locale, BatchID: e.BatchID})
			if err != nil {
				t.Fatal(err)
			}
			files, err := i18n.ReadTransportBundle(bundle, 8192, 64<<20)
			if err != nil {
				t.Fatal(err)
			}
			surfaceImport(t, root, c, bundle, map[string][]byte{id: files["formal/protected-candidates/"+filepath.Base(m.ExpectedOutputs[0].BundlePath)]})
			if r, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: reopen.Locale, BatchID: e.BatchID}); err != nil || r.ValidationPassed != 1 {
				t.Fatal("inherited successor fixture", r, err)
			}
			return e.BatchID
		}
		bridgeBatch := publish(reviewed, bridge.Receipt.ReopenID)
		const successor = "membership-cvpred-reviewed"
		if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: reopen.Locale, SnapshotID: successor}); err != nil {
			t.Fatal(err)
		}
		if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: reopen.Locale, SnapshotID: successor, PreviousSnapshotID: reviewed, ReviewerSession: "independent-membership-bridge-reviewer", UnitIDs: []string{id}, Rating: "B", Finding: finding}); err != nil {
			t.Fatal(err)
		}
		latestBatch := publish(successor, "") // Ordinary QC: RepresentationBridge is nil.
		if representation {
			checkCurrentValidationBridgeRepresentationContext(t, root, c, reopen, reviewed, latestBatch, bridgeBatch)
			return
		}

		full := c.TranslationPackages[0]
		child, addition := full, full
		child.AuthoritySHA256 = digest([]byte("historical membership prefix"))
		child.Units = full.Units[:len(full.Units)-1]
		addition.AuthoritySHA256 = digest([]byte("historical membership suffix"))
		addition.Units = full.Units[len(full.Units)-1:]
		declaration := i18n.TranslationPackageMembership{Predecessors: []i18n.TranslationPackagePredecessor{{ID: child.ID, AuthoritySHA256: child.AuthoritySHA256}, {ID: addition.ID, AuthoritySHA256: addition.AuthoritySHA256}}}
		membershipPath := "engineering/inherited-membership.json"
		membershipBytes := mustEncodeFixture(t, declaration)
		writeFixture(t, root, membershipPath, membershipBytes)
		declaration.References = []i18n.GlossaryArchiveReference{{Path: membershipPath, SHA256: digest(membershipBytes)}}
		current := *c
		current.TranslationPackages = append([]i18n.TranslationPackageDescriptor(nil), c.TranslationPackages...)
		current.TranslationPackages[0].Membership = &declaration
		current.HistoricalTranslationPackages = append(append([]i18n.TranslationPackageDescriptor(nil), c.HistoricalTranslationPackages...), full, child, addition)
		member, err := i18n.HistoricalTranslationPackageCatalog(&current, child.ID, child.AuthoritySHA256)
		if err != nil {
			t.Fatal(err)
		}
		var manifest i18n.RetranslationBatchManifest
		if err := json.Unmarshal(mustReadFixture(t, root, "data/retranslation-runs/zh-CN/"+batch+"/manifest.json"), &manifest); err != nil {
			t.Fatal(err)
		}
		fresh, err := i18n.InspectCurrentValidationPredecessors(root, &current, reopen.Locale, manifest.Units)
		if err != nil {
			t.Fatal(err)
		}
		wrong, err := i18n.InspectCurrentValidationPredecessors(root, member, reopen.Locale, manifest.Units)
		if err != nil {
			t.Fatal(err)
		}
		if len(fresh) != len(wrong) || fresh[0].PackageIdentity != full.AuthoritySHA256 || !reflect.DeepEqual(fresh[0].OrderedScope, current.TranslationScope) || wrong[0].PackageIdentity == fresh[0].PackageIdentity || len(wrong[0].OrderedScope) != len(child.Units) || !reflect.DeepEqual(fresh[0].Snapshot, wrong[0].Snapshot) || fresh[0].Raw != wrong[0].Raw || fresh[0].Template != wrong[0].Template {
			t.Fatal("fixture did not isolate complete current identity from exact member evidence")
		}
		o := i18n.QualityCheckSnapshotOptions{Locale: reopen.Locale, ContentPackage: reopen.ContentPackage, SnapshotID: "inherited-membership-snapshot"}
		s, err := i18n.PrepareQualityCheckCandidateSnapshot(root, &current, o)
		if err != nil {
			t.Fatal("ordinary inherited bridge used member scope as current authority", err)
		}
		if s.UnitCount != len(full.Units) || !reflect.DeepEqual(s.ContentPackage.UnitIDs, current.TranslationScope) || s.Units[0].SelectedBatchID != latestBatch || len(member.TranslationScope) != len(child.Units) || len(c.TranslationScope) != len(full.Units) {
			t.Fatal("current/member scope or latest selection changed")
		}
		for _, mode := range []string{"package", "order", "membership"} {
			t.Run(mode, func(t *testing.T) {
				bad := current
				bad.TranslationPackages = append([]i18n.TranslationPackageDescriptor(nil), current.TranslationPackages...)
				if mode == "package" {
					bad.TranslationPackages[0].AuthoritySHA256 = digest([]byte("substituted current package"))
				} else if mode == "order" {
					bad.TranslationPackages[0].Units = append([]i18n.AdaptedTranslationUnit(nil), full.Units...)
					bad.TranslationPackages[0].Units[0], bad.TranslationPackages[0].Units[1] = bad.TranslationPackages[0].Units[1], bad.TranslationPackages[0].Units[0]
				} else {
					writeFixture(t, root, membershipPath, append(bytes.Clone(membershipBytes), '\n'))
					defer writeFixture(t, root, membershipPath, membershipBytes)
				}
				if _, err := i18n.PrepareQualityCheckCandidateSnapshot(root, &bad, o); err == nil {
					t.Fatal("substituted package/scope/evidence admitted")
				}
			})
		}
	})
}

func cvpredBridgeFixtureContext(t *testing.T, root string, c *i18n.Catalog) {
	t.Helper()
	data, err := json.Marshal(c.TranslationPackages[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{SourceManifestPath, GlobalPath, PageRegistryPath} {
		if _, err := os.Stat(filepath.Join(root, path)); os.IsNotExist(err) {
			writeFixture(t, root, path, data)
		} else if err != nil {
			t.Fatal(err)
		}
	}
}

func TestCurrentValidationSameUnitBridge(t *testing.T) {
	for _, viaBridge := range []bool{false, true} {
		name := "Surface-derived"
		if viaBridge {
			name = "ordinary-bridge-derived"
		}
		t.Run(name, func(t *testing.T) {
			done := contentidentity.BeginMemoization()
			defer done()
			root, c, batch, _ := currentValidationSurfacePredecessorFixture(t, viaBridge)
			cvpredBridgeFixtureContext(t, root, c)
			writeFixture(t, root, "internal/i18n/current_validation_same_unit_bridge.go", mustReadFixture(t, repositoryRoot(t), "internal/i18n/current_validation_same_unit_bridge.go"))
			bundle, bm, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: batch})
			if err != nil {
				t.Fatal(err)
			}
			files, err := i18n.ReadTransportBundle(bundle, 8192, 64<<20)
			if err != nil {
				t.Fatal(err)
			}
			id := c.TranslationScope[0]
			base := filepath.Base(bm.ExpectedOutputs[0].BundlePath)
			member := "formal/current-validation-predecessor-transport/" + base + ".json"
			var frozen i18n.CurrentValidationPredecessor
			if err := json.Unmarshal(files[member], &frozen); err != nil {
				t.Fatal(err)
			}
			if frozen.RecoveryClass != "DETERMINISTIC_REBASE_PASS" || frozen.OrdinaryRestore {
				t.Fatal("fixture lacks derived predecessor")
			}
			replacement := bridgeEOF([]byte(strings.ReplaceAll(string(files["formal/protected-candidates/"+base]), ".", "。")))
			surfaceImport(t, root, c, bundle, map[string][]byte{id: replacement})
			result, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: batch})
			if err != nil || result.ValidationPassed != 1 {
				t.Fatal("cvpred process", err)
			}
			const snapshot = "cvpred-reviewed"
			if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: snapshot}); err != nil {
				t.Fatal(err)
			}
			if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: snapshot, PreviousSnapshotID: frozen.Selected[0].PreviousSnapshotID, UnitIDs: []string{id}, Rating: "B", Finding: "Improve ordinary prose.", ReviewerSession: "independent-synthetic-reviewer"}); err != nil {
				t.Fatal(err)
			}
			review := []byte("Independent Reviewer B: Improve ordinary prose.\n")
			writeFixture(t, root, "engineering/cvpred-bridge-review.md", review)
			options := i18n.SameUnitBridgeOptions{Locale: "zh-CN", ContentPackage: c.TranslationPackages[0].ID, BridgeID: "cvpred-ordinary", PreviousSnapshotID: snapshot, SnapshotSHA256: digest(mustReadFixture(t, root, "data/quality-check-snapshots/zh-CN/"+snapshot+"/manifest.json")), ReviewerEvidence: i18n.GlossaryArchiveReference{Path: "engineering/cvpred-bridge-review.md", SHA256: digest(review)}, UnitIDs: []string{id}}
			implementation := "internal/i18n/generation_revision_inputs.go"
			writeFixture(t, root, implementation, append(bytes.Clone(mustReadFixture(t, root, implementation)), []byte("\n// synthetic producer-only drift\n")...))
			before := mustReadFixture(t, root, "data/retranslation-runs/zh-CN/"+batch+"/manifest.json")
			plan, err := i18n.PrepareSameUnitRepresentationBridge(root, c, options)
			if err != nil {
				t.Fatal("cvpred bridge preflight", err)
			}
			if plan.Recorded || plan.Mutation != "none" {
				t.Fatal("readonly mutation")
			}
			binding := plan.Receipt.SameUnitBridge.Bindings[0]
			if binding.TransportMember != member || binding.TransportSHA256 != digest(files[member]) || binding.Template != string(replacement) || binding.TemplateSHA256 != digest(replacement) {
				t.Fatal("cvpred member/template binding changed")
			}
			if !bytes.Equal(before, mustReadFixture(t, root, "data/retranslation-runs/zh-CN/"+batch+"/manifest.json")) {
				t.Fatal("old manifest changed")
			}
			if _, err := os.Stat(filepath.Join(root, plan.ReceiptPath)); !os.IsNotExist(err) {
				t.Fatal("preflight published")
			}
			candidate := mustReadFixture(t, root, "data/retranslation-runs/zh-CN/"+batch+"/"+result.Units[0].CandidatePath)
			if err := i18n.ValidateTranslationUnitCandidate(root, c, id, "zh-CN", candidate); err != nil {
				t.Fatal(err)
			}
			for label, path := range map[string]string{"final-raw": binding.Raw.Path, "archive": binding.Archive.Path, "candidate": "data/retranslation-runs/zh-CN/" + batch + "/" + result.Units[0].CandidatePath, "reopen": frozen.Reopen.Path, "historical-raw": frozen.Raw.Path} {
				t.Run(label+"-tamper", func(t *testing.T) {
					before := mustReadFixture(t, root, path)
					defer writeFixture(t, root, path, before)
					writeFixture(t, root, path, append(bytes.Clone(before), ' '))
					if _, err := i18n.PrepareSameUnitRepresentationBridge(root, c, options); err == nil {
						t.Fatal("tampered cvpred evidence accepted", label)
					}
				})
			}
			t.Run("current-validator-failure", func(t *testing.T) {
				current := *c
				current.Adapted = append([]i18n.AdaptedTranslationUnit(nil), c.Adapted...)
				current.TranslationPackages = append([]i18n.TranslationPackageDescriptor(nil), c.TranslationPackages...)
				current.TranslationPackages[0].Units = append([]i18n.AdaptedTranslationUnit(nil), c.TranslationPackages[0].Units...)
				for i, unit := range current.Adapted {
					if unit.Unit.ID == id {
						current.Adapted[i].Adapter = approvedBridgeValidatorEpoch{PageAdapter: unit.Adapter.(PageAdapter), canonical: c, rejectedSHA: digest(candidate)}
					}
				}
				for i, unit := range current.TranslationPackages[0].Units {
					if unit.Unit.ID == id {
						current.TranslationPackages[0].Units[i].Adapter = approvedBridgeValidatorEpoch{PageAdapter: unit.Adapter.(PageAdapter), canonical: c, rejectedSHA: digest(candidate)}
					}
				}
				if err := i18n.ValidateTranslationUnitCandidate(root, &current, id, "zh-CN", candidate); err == nil {
					t.Fatal("invalid validator oracle")
				}
				if _, err := i18n.PrepareSameUnitRepresentationBridge(root, &current, options); err == nil || !strings.Contains(err.Error(), "bridge current validation failed") {
					t.Fatal("current validator was not enforced", err)
				}
			})
			options.Record = true
			sealed, err := i18n.PrepareSameUnitRepresentationBridge(root, c, options)
			if err != nil {
				t.Fatal("fixture record", err)
			}
			next, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}, AllowReexport: true, PreviousSnapshotID: snapshot, RepresentationBridgeID: options.BridgeID})
			if err != nil {
				t.Fatal(err)
			}
			out, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: next.BatchID})
			if err != nil {
				t.Fatal("frozen cvpred consumer", err)
			}
			nextFiles, err := i18n.ReadTransportBundle(out, 8192, 64<<20)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(nextFiles["formal/protected-candidates/"+base], []byte(sealed.Receipt.SameUnitBridge.Bindings[0].Template)) {
				t.Fatal("frozen template changed")
			}
			activeRoot := cloneBridgeSuccessorFixture(t, root)
			surfaceImport(t, root, c, out, map[string][]byte{id: []byte(binding.Template)})
			if p, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: next.BatchID}); err != nil || p.ValidationPassed != 1 {
				t.Fatal("frozen decoder exact restore", err)
			}
			t.Run("historical-carry-authority-drift", func(t *testing.T) {
				const approved = "bridge-approved-before-authority-drift"
				s, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: approved})
				if err != nil {
					t.Fatal("approved bridge Snapshot", err)
				}
				if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: approved, PreviousSnapshotID: snapshot, ReviewerSession: "independent-bridge-carry-reviewer", UnitIDs: []string{id}, Rating: "A"}); err != nil {
					t.Fatal(err)
				}
				if _, _, err := i18n.FinalizeQualityCheck(root, c, i18n.QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: approved}); err != nil {
					t.Fatal("trusted bridge A", err)
				}
				if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(activeRoot, c, out); err != nil {
					t.Fatal("unconsumed active baseline", err)
				}
				authorityPath := "internal/sitecontent/formal_page.go"
				source := mustReadFixture(t, root, authorityPath)
				drift := bytes.Replace(source, []byte(`const PageContract = "go-learning/page-translation-unit/v1"`), []byte(`const PageContract = "go-learning/page-translation-unit/v2-test"`), 1)
				if bytes.Equal(drift, source) {
					t.Fatal("missing executable language authority mutation anchor")
				}
				writeFixture(t, root, authorityPath, drift)
				writeFixture(t, activeRoot, authorityPath, drift)
				page := c.Adapted[0].Adapter.(PageAdapter)
				oldAuthority, err := page.ReattestationAuthority(activeRoot)
				if err != nil {
					t.Fatal(err)
				}
				writeFixture(t, activeRoot, authorityPath, source)
				originalAuthority, err := page.ReattestationAuthority(activeRoot)
				if err != nil {
					t.Fatal(err)
				}
				writeFixture(t, activeRoot, authorityPath, drift)
				if oldAuthority == originalAuthority {
					t.Fatal("fixture did not change machine authority")
				}
				if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(activeRoot, c, out); err == nil {
					t.Fatal("stale unconsumed bridge Bundle became CURRENT")
				}
				if _, err := i18n.CheckQualityCheckSurfaceReopen(activeRoot, c, "zh-CN", options.BridgeID); err == nil {
					t.Fatal("active bridge authority drift accepted")
				}
				prepare := func(catalog *i18n.Catalog) (*i18n.QualityCheckSnapshotManifest, error) {
					return i18n.PrepareQualityCheckCandidateSnapshot(root, catalog, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", ContentPackage: c.TranslationPackages[0].ID, SnapshotID: "after-bridge-authority-drift"})
				}
				carried, err := prepare(c)
				if err != nil {
					t.Fatal("historical carry rejected implementation authority drift", err)
				}
				if carried.UnitCount != len(c.TranslationScope) || !reflect.DeepEqual(carried.Units, s.Units) {
					t.Fatal("carry changed the exact full Snapshot selection")
				}
				if !bytes.Equal(mustReadFixture(t, root, sealed.ReceiptPath), mustReadFixture(t, activeRoot, sealed.ReceiptPath)) {
					t.Fatal("historical receipt rewritten")
				}
				for label, path := range map[string]string{
					"selected-raw":      "data/retranslation-runs/zh-CN/" + next.BatchID + "/raw-responses/" + base,
					"candidate":         s.Units[0].CandidatePath,
					"manifest":          binding.OriginalManifest.Path,
					"input":             binding.ProtectedInput.Path,
					"import":            binding.Import.Path,
					"archive-transport": binding.Archive.Path,
				} {
					t.Run(label+"-tamper", func(t *testing.T) {
						before := mustReadFixture(t, root, path)
						defer writeFixture(t, root, path, before)
						writeFixture(t, root, path, append(bytes.Clone(before), ' '))
						if _, err := prepare(c); err == nil {
							t.Fatal("historical evidence tamper accepted", label)
						}
					})
				}
				current := *c
				current.Adapted = append([]i18n.AdaptedTranslationUnit(nil), c.Adapted...)
				current.TranslationPackages = append([]i18n.TranslationPackageDescriptor(nil), c.TranslationPackages...)
				current.TranslationPackages[0].Units = append([]i18n.AdaptedTranslationUnit(nil), c.TranslationPackages[0].Units...)
				for i, u := range current.Adapted {
					if u.Unit.ID == id {
						current.Adapted[i].Adapter = approvedBridgeValidatorEpoch{PageAdapter: u.Adapter.(PageAdapter), canonical: c, rejectedSHA: s.Units[0].CandidateSHA256}
					}
				}
				for i, u := range current.TranslationPackages[0].Units {
					if u.Unit.ID == id {
						current.TranslationPackages[0].Units[i].Adapter = approvedBridgeValidatorEpoch{PageAdapter: u.Adapter.(PageAdapter), canonical: c, rejectedSHA: s.Units[0].CandidateSHA256}
					}
				}
				if _, err := prepare(&current); err == nil || !strings.Contains(err.Error(), "current validation failed") {
					t.Fatal("today's rejecting validator bypassed", err)
				}
			})
		})
	}
}
