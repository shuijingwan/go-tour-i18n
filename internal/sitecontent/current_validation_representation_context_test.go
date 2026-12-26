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

func checkCurrentValidationBridgeRepresentationContext(t *testing.T, root string, old *i18n.Catalog, o i18n.CurrentValidationReopenOptions, previous, batch, bridgeBatch string) {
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
	current.ReplacementResolver = func(root string, _ *i18n.Catalog, input i18n.GlossaryArchiveReference) (*i18n.TranslationUnitReplacementResolution, error) {
		// The predecessor invocation already has its own registered Page
		// representation. Its documents do not use this fixture's map format.
		if input != ref {
			r, err := old.ReplacementResolver(root, old, input)
			if err != nil {
				return nil, err
			}
			// The two synthetic events share the original Page coordinates.
			// The later, sealed mapping binds the event-time owner explicitly.
			r.EventCatalog = old
			r.SuccessorReferences = []i18n.GlossaryArchiveReference{ref}
			return r, nil
		}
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
	// An ordinary successor now consumes its sealed current editor.
	// Verify that it restores the exact candidate from the original
	// bridge invocation and that the Snapshot selects the current IDs.
	id := old.TranslationScope[0]
	base := "data/retranslation-runs/" + o.Locale + "/" + batch + "/"
	var imported i18n.GenerationResultBundleManifest
	if err := json.Unmarshal(mustReadFixture(t, root, base+"generation-imports/initial-manifest.json"), &imported); err != nil {
		t.Fatal(err)
	}
	archive := "data/generation-archives/" + o.Locale + "/" + imported.GenerationBundleSHA256 + ".zip"
	data := mustReadFixture(t, root, archive)
	if digest(data) != imported.GenerationBundleSHA256 {
		t.Fatal("archived invocation SHA mismatch")
	}
	files, err := i18n.ReadTransportBundle(data, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	var projection i18n.SurfaceTransportProjection
	if err := json.Unmarshal(files["formal/current-revision-transport/"+id+".json"], &projection); err != nil {
		t.Fatal(err)
	}
	decoder, err := current.Adapted[0].Adapter.(PageAdapter).ReadSurfaceTransportProjection(projection.Codec)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := decoder.Restore(projection.Template)
	if err != nil {
		t.Fatal(err)
	}
	var manifest i18n.RetranslationBatchManifest
	if err := json.Unmarshal(files["formal/manifest.json"], &manifest); err != nil || len(manifest.Units) != 1 || manifest.Units[0].UnitID != id {
		t.Fatal("incorrect selected editor", err)
	}
	var prior i18n.QualityCheckSnapshotManifest
	if err := json.Unmarshal(files["formal/predecessors/"+manifest.Units[0].PreviousSnapshotID+"/manifest.json"], &prior); err != nil || prior.Units[0].SelectedBatchID != bridgeBatch || !bytes.Equal(bridgeEOF(candidate), mustReadFixture(t, root, prior.Units[0].CandidatePath)) {
		t.Fatal("frozen bridge predecessor identity or inverse mismatch", err)
	}
	options := i18n.QualityCheckSnapshotOptions{Locale: o.Locale, ContentPackage: d.ID, SnapshotID: "cvpred-representation-successor"}
	snapshot, err := i18n.PrepareQualityCheckCandidateSnapshot(root, &current, options)
	if err != nil || snapshot.Units[0].SelectedBatchID != batch || snapshot.Units[1].UnitID != p.CurrentUnitID || old.TranslationScope[1] != p.OldUnitID {
		t.Fatal("frozen bridge and current representation selection", err)
	}
	t.Run("historical proof across current glossary epoch", func(t *testing.T) {
		glossaryPath := "locales/" + o.Locale + "/glossary.yaml"
		glossary := mustReadFixture(t, root, glossaryPath)
		defer writeFixture(t, root, glossaryPath, glossary)
		writeFixture(t, root, glossaryPath, append(bytes.Clone(glossary), []byte("\nforbidden:\n  - fixture-unused-current-epoch-term\n")...))
		bundle, _, err := i18n.ExportUnifiedGlossaryBundle(root, o.Locale, "reviewer")
		if err != nil {
			t.Fatal(err)
		}
		_, reviewPath, err := i18n.RecordUnifiedGlossaryReview(root, bundle, "cvpred-current-epoch-review", "synthetic-independent-reviewer", "synthetic-generation", "passed", nil)
		if err != nil {
			t.Fatal(err)
		}
		defer os.Remove(filepath.Join(root, reviewPath))
		verifier := i18n.NewRepresentationSuccessorVerifier(root, &current, o.Locale)
		if _, _, err := verifier.VerifyHistorical(p.OldUnitID, p.CurrentUnitID); err != nil {
			t.Fatal("intact historical successor", err)
		}
		if _, _, err := verifier.Verify(p.OldUnitID, p.CurrentUnitID); err == nil || !strings.Contains(err.Error(), "glossary-stale") {
			t.Fatal("stale compatibility admitted", err)
		}
		if _, err := i18n.PrepareQualityCheckCandidateSnapshot(root, &current, options); err == nil {
			t.Fatal("historical proof granted current Snapshot eligibility")
		}
		if err := os.Remove(filepath.Join(root, reviewPath)); err != nil {
			t.Fatal(err)
		}
		if _, err := i18n.ExportRetranslationBatch(root, &current, i18n.RetranslationExportOptions{Locale: o.Locale, Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{p.CurrentUnitID}}); err == nil || !strings.Contains(err.Error(), "Review") {
			t.Fatal("frozen reconstruction granted current Generation eligibility", err)
		}
	})
	for name, path := range map[string]string{
		"archived current editor":      archive,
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
			if _, err := i18n.PrepareQualityCheckCandidateSnapshot(root, &current, options); err == nil {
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
		if _, err := i18n.PrepareQualityCheckCandidateSnapshot(root, &current, options); err == nil {
			t.Fatal("same path/SHA without successor authority admitted")
		}
	})
}
