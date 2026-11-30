package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Same source, visible language and canonical validation; only the executable
// representation has evolved. Neither historical response can be replayed by
// today's decoder in the corresponding mode.
type authorizationRepresentationEpoch struct {
	futureCardAdapter
	mode   string
	reject bool
}

func (a authorizationRepresentationEpoch) ReattestationAuthority(string) (string, error) {
	return sum([]byte(fmt.Sprintf("source-owned-representation-epoch/%s/%t", a.mode, a.reject))), nil
}
func (a authorizationRepresentationEpoch) ProtectedInput(g *Glossary) (string, []string, error) {
	text, tokens, err := a.futureCardAdapter.ProtectedInput(g)
	if a.mode == "protector" {
		for i, token := range tokens {
			next := fmt.Sprintf("⟬EPOCH%d⟭", i)
			text = strings.ReplaceAll(text, token, next)
			tokens[i] = next
		}
	}
	return text, tokens, err
}
func (a authorizationRepresentationEpoch) Restore(raw string) ([]byte, error) {
	if a.mode == "response" {
		return nil, fmt.Errorf("synthetic old locked-token response is no longer this representation")
	}
	return a.futureCardAdapter.Restore(raw)
}
func (a authorizationRepresentationEpoch) Validate(candidate []byte, g *Glossary) error {
	if a.reject {
		return fmt.Errorf("synthetic active canonical validation failure")
	}
	return a.futureCardAdapter.Validate(candidate, g)
}

func assessmentReopenOptions(t *testing.T, root string, a *CurrentTranslationAuthorization) CurrentValidationReopenOptions {
	t.Helper()
	path := "engineering/current-assessment.json"
	data := mustJSON(a)
	writeSnapshotSource(t, root, path, data)
	return CurrentValidationReopenOptions{Locale: a.Locale, ContentPackage: a.Package, ReopenID: "representation-is-not-validation", PreviousSnapshotID: a.Historical.Finalization.SnapshotID, SnapshotSHA256: a.Historical.Finalization.SnapshotManifestSHA256, AssessmentIdentity: a.Identity, Evidence: GlossaryArchiveReference{Path: path, SHA256: sum(data)}}
}

func TestAuthorizationHistoricalRepresentationDrift(t *testing.T) {
	for _, mode := range []string{"protector", "response"} {
		for _, sealed := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/sealed=%t", mode, sealed), func(t *testing.T) {
				root, c, _, snapshot := checkpointFixture(t)
				copyBundleAuthority(t, root, currentValidationReopenDependencies)
				if sealed {
					if _, _, err := EstablishCurrentTranslationAuthorization(root, c, "zh-CN", snapshot); err != nil {
						t.Fatal(err)
					}
				}
				old, err := AssessCurrentTranslation(root, c, "zh-CN", snapshot)
				if err != nil || !old.Ready() {
					t.Fatal(old, err)
				}
				u := old.Units[0].Snapshot
				batchDir := filepath.Join(root, "data/retranslation-runs/zh-CN", u.SelectedBatchID)
				m, err := readRetranslationProcessManifest(batchDir, "zh-CN", u.SelectedBatchID)
				if err != nil {
					t.Fatal(err)
				}
				var v RetranslationValidation
				vb, err := readCompatibilityFile(root, u.ValidationPath)
				if err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(vb, &v); err != nil {
					t.Fatal(err)
				}
				raw, err := os.ReadFile(filepath.Join(batchDir, v.RawResponsePath))
				if err != nil {
					t.Fatal(err)
				}
				epoch := authorizationRepresentationEpoch{futureCardAdapter: c.Adapted[0].Adapter.(futureCardAdapter), mode: mode}
				c.Adapted[0].Adapter = epoch
				c.TranslationPackages[0].Units[0] = c.Adapted[0]
				if mode == "protector" {
					text, _, err := epoch.ProtectedInput(nil)
					if err != nil || sum(canonicalizeRetranslationArtifactEOF([]byte(text))) == m.Units[0].InputSHA256 {
						t.Fatal("fixture did not change historical protector", err)
					}
				} else if _, err := epoch.Restore(string(raw)); err == nil {
					t.Fatal("fixture still reconstructs historical response")
				}
				candidate, err := readCompatibilityFile(root, u.CandidatePath)
				if err != nil {
					t.Fatal(err)
				}
				g, err := LoadGlossary(root, "zh-CN")
				if err != nil {
					t.Fatal(err)
				}
				unit, _ := c.Unit(u.UnitID)
				if err := validateTranslationUnitWithGlossary(root, c, unit, "zh-CN", candidate, g); err != nil {
					t.Fatal("active canonical validator", err)
				}
				a, err := AssessCurrentTranslation(root, c, "zh-CN", snapshot)
				if err != nil || !a.Ready() || a.Compatible != len(c.TranslationScope) || a.Units[0].Validation != "passed" || !strings.Contains(strings.Join(a.Units[0].Reasons, ";"), "semantic_delta_empty") {
					t.Fatal("representation drift became machine/language failure", a, err)
				}
				if _, _, err := InspectCurrentValidationReopen(root, c, assessmentReopenOptions(t, root, a)); err == nil {
					t.Fatal("historical representation drift manufactured reopen scope")
				}
				epoch.reject = true
				c.Adapted[0].Adapter = epoch
				c.TranslationPackages[0].Units[0] = c.Adapted[0]
				failed, err := AssessCurrentTranslation(root, c, "zh-CN", snapshot)
				if err != nil || failed.Affected != 1 || failed.Units[0].Validation != "failed" || !strings.Contains(strings.Join(failed.Units[0].Reasons, ";"), "current_validation_failed: synthetic active canonical validation failure") {
					t.Fatal("active failure lost", failed, err)
				}
				if r, _, err := InspectCurrentValidationReopen(root, c, assessmentReopenOptions(t, root, failed)); err != nil || r.UnitCount != 1 {
					t.Fatal("reproducible active failure rejected", r, err)
				}
			})
		}
	}
}

func TestAuthorizationHistoricalRepresentationIntegrity(t *testing.T) {
	for _, sealed := range []bool{false, true} {
		t.Run(fmt.Sprintf("sealed=%t", sealed), func(t *testing.T) {
			root, c, _, snapshot := checkpointFixture(t)
			var a *CurrentTranslationAuthorization
			var err error
			if sealed {
				a, _, err = EstablishCurrentTranslationAuthorization(root, c, "zh-CN", snapshot)
			} else {
				a, err = AssessCurrentTranslation(root, c, "zh-CN", snapshot)
			}
			if err != nil {
				t.Fatal(err)
			}
			u := a.Units[0].Snapshot
			base := "data/retranslation-runs/zh-CN/" + u.SelectedBatchID + "/"
			importPath := base + "generation-imports/initial-manifest.json"
			var receipt GenerationResultBundleManifest
			b, err := readCompatibilityFile(root, importPath)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(b, &receipt); err != nil {
				t.Fatal(err)
			}
			archive := importedGenerationArchive("zh-CN", receipt.GenerationBundleSHA256)
			bound, err := bindHistoricalInvocationProvenance(root, c, &a.Historical)
			if err != nil {
				t.Fatal(err)
			}
			refs := map[string]string{}
			for _, r := range bound.proof.References {
				refs[r.Path] = r.SHA256
			}
			if refs[importPath] != sum(b) || refs[archive] != receipt.GenerationBundleSHA256 {
				t.Fatal("ephemeral provenance omitted imported representation")
			}
			for _, r := range a.Historical.References {
				if r.Path == importPath || r.Path == archive {
					t.Fatal("consumer enrichment escaped into persistent historical core")
				}
			}
			epoch := authorizationRepresentationEpoch{futureCardAdapter: c.Adapted[0].Adapter.(futureCardAdapter), mode: "response"}
			c.Adapted[0].Adapter = epoch
			c.TranslationPackages[0].Units[0] = c.Adapted[0]
			for label, path := range map[string]string{"candidate": u.CandidatePath, "raw": base + "raw-responses/" + filepath.Base(u.CandidatePath), "validation": u.ValidationPath, "import": importPath, "archive": archive, "QC": a.Historical.Finalization.QCResults[0].Path, "finalization": "data/quality-check-snapshots/zh-CN/" + snapshot + "/finalization.json"} {
				t.Run(label, func(t *testing.T) {
					before, err := readCompatibilityFile(root, path)
					if err != nil {
						t.Fatal(err)
					}
					defer writeSnapshotSource(t, root, path, before)
					damaged := append(bytes.Clone(before), ' ')
					if label == "import" {
						var invalid GenerationResultBundleManifest
						if err := json.Unmarshal(before, &invalid); err != nil {
							t.Fatal(err)
						}
						invalid.Outputs[0].SHA256 = sum([]byte("wrong imported output"))
						damaged = mustJSON(invalid)
					}
					if !sealed && label == "finalization" {
						damaged = []byte("{invalid original finalization}\n")
					}
					writeSnapshotSource(t, root, path, damaged)
					if _, err := AssessCurrentTranslation(root, c, "zh-CN", snapshot); err == nil {
						t.Fatal("corrupt immutable history became compatible", label)
					}
					if err := os.Remove(filepath.Join(root, path)); err != nil {
						t.Fatal(err)
					}
					if _, err := AssessCurrentTranslation(root, c, "zh-CN", snapshot); err == nil {
						t.Fatal("missing immutable history became compatible", label)
					}
				})
			}
		})
	}
}

func TestAuthorizationHistoricalArchiveRequiresBoundAuthority(t *testing.T) {
	root, c, _, snapshot := checkpointFixture(t)
	a, err := AssessCurrentTranslation(root, c, "zh-CN", snapshot)
	if err != nil || !a.Ready() {
		t.Fatal(a, err)
	}
	unit := a.Units[0].Snapshot
	path := "data/retranslation-runs/zh-CN/" + unit.SelectedBatchID + "/generation-imports/initial-manifest.json"
	var imported GenerationResultBundleManifest
	if err := json.Unmarshal(mustReadAuthorizationFixture(t, root, path), &imported); err != nil {
		t.Fatal(err)
	}
	archive := importedGenerationArchive("zh-CN", imported.GenerationBundleSHA256)
	if err := os.Remove(filepath.Join(root, archive)); err != nil {
		t.Fatal(err)
	}
	// An unrelated namespace entry is not a selector, even when it advertises
	// this exact invocation. The reader must fail on the absent archive without
	// scanning/decoding it or falling back to today's ordinary decoder.
	writeSnapshotSource(t, root, legacyProvenancePath("zh-CN", sum([]byte("unbound authority"))), []byte("{unrelated invalid authority}\n"))
	if _, err := AssessCurrentTranslation(root, c, "zh-CN", snapshot); err == nil || !strings.Contains(err.Error(), "non-circular source_snapshot_id") {
		t.Fatal("missing archive acquired unbound legacy fallback", err)
	}
}

func mustReadAuthorizationFixture(t *testing.T, root, path string) []byte {
	t.Helper()
	b, err := readCompatibilityFile(root, path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
