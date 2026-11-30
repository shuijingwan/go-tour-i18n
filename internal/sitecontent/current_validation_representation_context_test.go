package sitecontent

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// A synthetic source-owned representation change, confined to t.TempDir.
type cvpredRepresentationPage struct{ PageAdapter }

const cvpredRepresentationBoundary = "⟬CVPRED_REPRESENTATION⟭"

func (a cvpredRepresentationPage) ProtectedInput(g *i18n.Glossary) (string, []string, error) {
	s, tokens, err := a.PageAdapter.ProtectedInput(g)
	return cvpredRepresentationBoundary + s, append(tokens, cvpredRepresentationBoundary), err
}

func (a cvpredRepresentationPage) Restore(raw string) ([]byte, error) {
	if !strings.HasPrefix(raw, cvpredRepresentationBoundary) || strings.Count(raw, cvpredRepresentationBoundary) != 1 {
		return nil, fmt.Errorf("fixture representation boundary mismatch")
	}
	return a.PageAdapter.Restore(strings.TrimPrefix(raw, cvpredRepresentationBoundary))
}

func (a cvpredRepresentationPage) ReconcileRepresentation(_ i18n.TranslationUnitAdapter, raw []byte) ([]byte, error) {
	return append([]byte(cvpredRepresentationBoundary), raw...), nil
}

func checkCurrentValidationBridgeRepresentationContext(t *testing.T, root string, old *i18n.Catalog, o i18n.CurrentValidationReopenOptions, previous, batch string) {
	t.Helper()
	// Unit zero inherits the real cvpred -> ordinary bridge. Only its sibling
	// changes representation, so the original invocation's complete inventory
	// must remain historical even though the selected decoder is still current.
	current := *old
	current.Adapted, current.TranslationPackages, current.TranslationScope = nil, nil, nil
	d := old.TranslationPackages[0]
	d.Units = append([]i18n.AdaptedTranslationUnit(nil), d.Units...)
	mappings := map[string]i18n.TranslationUnitReplacement{}
	for i := range d.Units {
		u := &d.Units[i]
		oldID := u.Unit.ID
		before, _, err := u.Adapter.ProtectedInput(&i18n.Glossary{})
		if err != nil {
			t.Fatal(err)
		}
		if i == 1 {
			u.Unit.ID = digest([]byte(oldID + "-representation"))
			u.Adapter = cvpredRepresentationPage{u.Adapter.(PageAdapter)}
		}
		after, _, err := u.Adapter.ProtectedInput(&i18n.Glossary{})
		if err != nil {
			t.Fatal(err)
		}
		mappings[oldID] = i18n.TranslationUnitReplacement{OldUnitID: oldID, CurrentUnitID: u.Unit.ID, Package: d.ID, PackageSHA256: d.AuthoritySHA256, SourcePath: u.Unit.SourcePath, SourceSHA256: u.Unit.SourceSHA256, StableIndex: u.StableIndex, Route: u.Route, OldInputSHA256: digest(bridgeEOF([]byte(before))), CurrentInputSHA256: digest(bridgeEOF([]byte(after))), ReconciliationSHA256: digest([]byte("fixture exact representation relation"))}
	}
	if err := current.RegisterTranslationPackage(d); err != nil {
		t.Fatal(err)
	}
	if err := current.UseTranslationPackage(d.ID); err != nil {
		t.Fatal(err)
	}
	frozen := mustEncodeFixture(t, mappings)
	writeFixture(t, root, "engineering/cvpred-representation.json", frozen)
	ref := i18n.GlossaryArchiveReference{Path: "engineering/cvpred-representation.json", SHA256: digest(frozen)}
	current.ReplacementResolver = func(root string, _ *i18n.Catalog, ref i18n.GlossaryArchiveReference) (*i18n.TranslationUnitReplacementResolution, error) {
		b, err := readRegular(root, ref.Path)
		if err != nil || digest(b) != ref.SHA256 {
			return nil, fmt.Errorf("fixture frozen representation stale")
		}
		var units map[string]i18n.TranslationUnitReplacement
		if err := json.Unmarshal(b, &units); err != nil {
			return nil, err
		}
		return &i18n.TranslationUnitReplacementResolution{HistoricalCatalog: old, Units: units}, nil
	}
	p := mappings[old.TranslationScope[1]]
	impact := mustEncodeFixture(t, map[string]any{"units": []any{map[string]any{"snapshot_representation_unit_id": p.OldUnitID, "current_unit_id": p.CurrentUnitID, "source_path": p.SourcePath, "source_sha256": p.SourceSHA256, "labels": map[string]bool{"representation_reconciliation_required": true, "true_language_defect": false, "unknown": false}}}})
	writeFixture(t, root, "engineering/cvpred-impact.json", impact)
	snapshotPath := "data/quality-check-snapshots/zh-CN/" + previous + "/manifest.json"
	plan, err := i18n.ReconcileTranslationUnitRepresentations(root, &current, i18n.RepresentationReconciliationOptions{Locale: o.Locale, Package: d.ID, ReconciliationID: "cvpred-representation", PreviousSnapshotID: previous, SnapshotSHA256: digest(mustReadFixture(t, root, snapshotPath)), HistoricalDocuments: ref, Impact: i18n.GlossaryArchiveReference{Path: "engineering/cvpred-impact.json", SHA256: digest(impact)}, Apply: true})
	if err != nil || !plan.Applied || plan.Ready != 1 {
		t.Fatal("fixture native representation proof", plan, err)
	}
	var reopen i18n.QualityCheckSurfaceReopen
	reopenPath := "data/quality-check-reopens/zh-CN/" + o.ReopenID + ".json"
	if err := json.Unmarshal(mustReadFixture(t, root, reopenPath), &reopen); err != nil || reopen.ReplacementContext != nil {
		t.Fatal("fixture must retain original reopen without replacement context", err)
	}
	// Observe exactly the frozen bridge reader boundary. The fixture's later
	// ordinary Snapshot has old sibling membership too; its separate admission
	// is outside this reader regression. No production error is suppressed.
	completed := errors.New("fixture: byte-exact frozen bridge reconstructed")
	resolver := current.BridgeResolver
	historicalEpoch := false
	current.BridgeResolver = func(root string, c *i18n.Catalog, mode string, ref i18n.GlossaryArchiveReference, build func() (*i18n.SameUnitBridgeResolution, error)) (*i18n.SameUnitBridgeResolution, error) {
		var verifier *i18n.RepresentationSuccessorVerifier
		var currentReviewPath string
		if historicalEpoch && mode == "historical" {
			// Snapshot's current eligibility checks precede this callback. Change
			// only the current glossary epoch at the frozen reader boundary; the
			// applied receipt and its archived glossary stay byte-identical.
			glossaryPath := "locales/" + o.Locale + "/glossary.yaml"
			glossary := mustReadFixture(t, root, glossaryPath)
			defer writeFixture(t, root, glossaryPath, glossary)
			writeFixture(t, root, glossaryPath, append(bytes.Clone(glossary), []byte("\nforbidden:\n  - fixture-unused-current-epoch-term\n")...))
			if _, err := i18n.LoadGlossary(root, o.Locale); err != nil {
				return nil, err
			}
			bundle, _, err := i18n.ExportUnifiedGlossaryBundle(root, o.Locale, "reviewer")
			if err != nil {
				return nil, err
			}
			_, currentReviewPath, err = i18n.RecordUnifiedGlossaryReview(root, bundle, "cvpred-current-epoch-review", "synthetic-independent-reviewer", "synthetic-generation", "passed", nil)
			if err != nil {
				return nil, err
			}
			defer os.Remove(filepath.Join(root, currentReviewPath))
			// The new glossary has its own Review, but no compatibility PASS
			// authorizes the old machine candidate in this new epoch.
			verifier = i18n.NewRepresentationSuccessorVerifier(root, c, o.Locale)
			if _, _, err := verifier.VerifyHistorical(p.OldUnitID, p.CurrentUnitID); err != nil {
				return nil, fmt.Errorf("fixture intact historical successor: %w", err)
			}
			if _, _, err := verifier.Verify(p.OldUnitID, p.CurrentUnitID); err == nil || !strings.Contains(err.Error(), "glossary-stale") {
				return nil, fmt.Errorf("fixture current successor must reject stale compatibility: %v", err)
			}
		}
		var result *i18n.SameUnitBridgeResolution
		var err error
		if resolver == nil {
			result, err = build()
		} else {
			result, err = resolver(root, c, mode, ref, build)
		}
		if err != nil || mode != "historical" {
			return result, err
		}
		if result == nil || len(result.Receipt.Units) != 1 || len(result.Receipt.SameUnitBridge.Bindings) != 1 {
			return nil, fmt.Errorf("fixture bridge result incomplete")
		}
		q, b := result.Receipt.Units[0], result.Receipt.SameUnitBridge.Bindings[0]
		candidate, err := result.Adapters[q.UnitID].Restore(b.Template)
		if err != nil || !bytes.Equal(bridgeEOF(candidate), mustReadFixture(t, root, q.Snapshot.CandidatePath)) {
			return nil, fmt.Errorf("fixture frozen inverse mismatch: %v", err)
		}
		if verifier != nil {
			if _, _, err := verifier.Verify(p.OldUnitID, p.CurrentUnitID); err == nil || !strings.Contains(err.Error(), "glossary-stale") {
				return nil, fmt.Errorf("frozen reconstruction granted current successor eligibility: %v", err)
			}
			// Removing current language authority must still block Generation,
			// even after both the historical verifier and frozen inverse passed.
			if err := os.Remove(filepath.Join(root, currentReviewPath)); err != nil {
				return nil, err
			}
			if _, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: o.Locale, Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{p.CurrentUnitID}}); err == nil || !strings.Contains(err.Error(), "Review") {
				return nil, fmt.Errorf("frozen reconstruction granted current Generation eligibility: %v", err)
			}
		}
		return nil, completed
	}
	options := i18n.QualityCheckSnapshotOptions{Locale: o.Locale, ContentPackage: d.ID, SnapshotID: "cvpred-representation-successor"}
	_, err = i18n.PrepareQualityCheckCandidateSnapshot(root, &current, options)
	if !errors.Is(err, completed) {
		t.Fatal("frozen cvpred bridge must reconstruct in original inventory", err)
	}
	if current.TranslationScope[1] != p.CurrentUnitID || old.TranslationScope[1] != p.OldUnitID {
		t.Fatal("historical/current inventory changed")
	}
	t.Run("historical proof across current glossary epoch", func(t *testing.T) {
		historicalEpoch = true
		defer func() { historicalEpoch = false }()
		if _, err := i18n.PrepareQualityCheckCandidateSnapshot(root, &current, options); !errors.Is(err, completed) {
			t.Fatal("intact frozen bridge must survive current compatibility epoch change", err)
		}
		if current.TranslationScope[1] != p.CurrentUnitID || old.TranslationScope[1] != p.OldUnitID {
			t.Fatal("historical proof changed current identity")
		}
	})
	for name, path := range map[string]string{
		"source drift":                 p.SourcePath,
		"historical Snapshot tamper":   "data/quality-check-snapshots/zh-CN/" + o.PreviousSnapshotID + "/manifest.json",
		"historical reopen tamper":     reopenPath,
		"frozen representation tamper": ref.Path,
		"applied receipt tamper":       "data/translation-unit-reconciliations/zh-CN/cvpred-representation/receipt.json",
	} {
		t.Run(name, func(t *testing.T) {
			before := mustReadFixture(t, root, path)
			writeFixture(t, root, path, append(bytes.Clone(before), '\n'))
			defer writeFixture(t, root, path, before)
			if _, err := i18n.PrepareQualityCheckCandidateSnapshot(root, &current, options); err == nil || errors.Is(err, completed) {
				t.Fatal("changed immutable evidence admitted")
			}
		})
	}
	t.Run("no successor authority", func(t *testing.T) {
		dir := filepath.Join(root, "data/translation-unit-reconciliations/zh-CN/cvpred-representation")
		absent := filepath.Join(root, "absent-representation-receipt")
		if err := os.Rename(dir, absent); err != nil {
			t.Fatal(err)
		}
		defer os.Rename(absent, dir)
		if _, err := i18n.PrepareQualityCheckCandidateSnapshot(root, &current, options); err == nil || errors.Is(err, completed) {
			t.Fatal("same path/SHA without successor authority admitted")
		}
	})
}
