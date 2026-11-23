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

const docsEntryCompositionHistorical = "docs/protected-representation-evidence/docs-entry-qc028-historical-representations.json"
const docsEntryCompositionImpact = "docs/protected-representation-evidence/docs-entry-qc028-copypaste-formal-impact.json"

func docsEntryCompositionInputs() PageRepresentationComposition {
	return PageRepresentationComposition{
		Adoption:          Reference{"data/content-package-adoptions/receipts/7eb752cada868bec3cc8299db5976aacb809a773f70ff91764afe08ece680ed4.json", "0f082be3c0cfe4d6ae2399ff54b229bdd8f5b3f9f111a3b70be37902a51e18bc"},
		PredecessorReopen: Reference{"data/quality-check-reopens/zh-CN/docs-entry-qc001-doc-root-representation.json", "1d0d82cdf77f3b436fc89db8cecde037398e0dde43d24ac40541893b9906edea"},
		Bundle:            Reference{"zh-CN-integrated-surface-reviewer-9ecc0537191d9964.zip", "18761e9004908fd660fed28be1fb592d991a620d7d11f76a6bb8fc9ad26c9769"},
		Membership:        Reference{"data/content-package-memberships/receipts/d22c5795a42059abc46b7877f2098329fce644b3a678e88411c9dcc8e9785b11.json", "d001e57bfee9cf7a84e893cc353090a658842c866654b2b6e0b2b261e8a79035"},
	}
}

// Opt-in bounded engineering proof. It only creates existing-format engineering
// inputs in docs when explicitly requested; the lifecycle API is always readonly.
// Long machine evidence is saved outside the repository, never to formal state.
func TestDocsEntryCurrentRepresentationComposition(t *testing.T) {
	out := os.Getenv("GO_TOUR_DOCS_ENTRY_COMPOSITION_PROOF")
	if out == "" {
		t.Skip("explicit engineering evidence directory required")
	}
	done := contentidentity.BeginMemoization()
	defer done()
	root := repositoryRoot(t)
	c, err := i18n.BuildCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := AttachRegisteredTranslationPackagesReadonly(root, c); err != nil {
		t.Fatal(err)
	}
	if err := c.UseTranslationPackage("learn-docs-v1"); err != nil {
		t.Fatal(err)
	}
	t.Log("current registered package loaded")
	composition, err := composePageRepresentations(root, c, docsEntryCompositionInputs())
	if err != nil {
		t.Fatal(err)
	}
	frozen := composition.frozen
	if len(frozen.Documents) != 51 || frozen.Documents[49].Units[0].ID != "00a849ced4775e5dc75d72ecbdc81549135697ba84c51d26d05ac84d4989b866" || frozen.Documents[50].Units[0].ID != "4b6d5c2294accb01dad0184b82adbf114a8a74186199fff44f115c880b2d96c7" {
		t.Fatal("exact qc028 event-time predecessor inventory required")
	}
	var snapshot i18n.QualityCheckSnapshotManifest
	manifestPath := "data/quality-check-snapshots/zh-CN/learn-docs-v1-qc-028/manifest.json"
	manifest, err := readRegular(root, manifestPath)
	if err != nil || StrictJSON(manifest, &snapshot) != nil || len(snapshot.Units) != 51 {
		t.Fatal("complete accepted Snapshot required", err)
	}
	rows := []map[string]any{}
	for i, old := range frozen.Documents {
		u, err := c.Unit(c.TranslationScope[i])
		if err != nil {
			t.Fatal(err)
		}
		current, err := replacementPageAdapter(u.Adapter)
		if err != nil {
			t.Fatal(err)
		}
		accepted := snapshot.Units[i]
		if accepted.UnitID != old.Units[0].ID || accepted.SourcePath != old.Path || accepted.SourceSHA256 != old.SourceSHA || digest(current.Source) != old.SourceSHA {
			t.Fatal("wrong accepted old Unit or changed physical source", old.Path)
		}
		if i < 49 {
			if !reflect.DeepEqual(old, current.Document) {
				t.Fatal("unrelated Page representation drift", old.Path)
			}
			continue
		}
		count := 1
		if i == 50 {
			count = 7
		}
		if err := copyPasteRepresentationDelta(old, current.Document, current.Source, count); err != nil {
			t.Fatal(old.Path, err)
		}
		rows = append(rows, map[string]any{"current_unit_id": u.ID, "snapshot_representation_unit_id": accepted.UnitID, "source_path": old.Path, "source_sha256": old.SourceSHA, "copy_paste_aria_label_count": count, "labels": map[string]bool{"representation_reconciliation_required": true, "true_language_defect": false, "unknown": false}})
	}
	if len(rows) != 2 {
		t.Fatal("exact affected set must be two")
	}
	write := func(path string, value any) i18n.GlossaryArchiveReference {
		t.Helper()
		b, err := Encode(value)
		if err != nil {
			t.Fatal(err)
		}
		if os.Getenv("GO_TOUR_DOCS_ENTRY_WRITE_ENGINEERING_INPUTS") == "1" {
			if err := writeCompatibilityProofFile(root, path, b); err != nil {
				t.Fatal(err)
			}
		}
		actual, err := readRegular(root, path)
		if err != nil || !bytes.Equal(actual, b) {
			t.Fatal("frozen engineering input differs from canonical reconstruction", path, err)
		}
		return i18n.GlossaryArchiveReference{Path: path, SHA256: digest(b)}
	}
	historical := write(docsEntryCompositionHistorical, frozen)
	impact := write(docsEntryCompositionImpact, map[string]any{"units": rows})
	r, err := resolvePageReplacements(root, c, historical)
	if err != nil {
		t.Fatal(err)
	}
	for i, old := range frozen.Documents {
		p := r.Units[old.Units[0].ID]
		if (p.OldUnitID != p.CurrentUnitID) != (i >= 49) || p.StableIndex != i+1 {
			t.Fatal("exact carry/replacement mapping", p)
		}
	}
	// Exercise the original immutable A->B reader through the composed catalog.
	oldHistorical := i18n.GlossaryArchiveReference{Path: "docs/protected-representation-evidence/docs-entry-v1-doc-root-historical-pages-20261022.json", SHA256: "45ba3063bd0b2834ff9d20b1e2f9c3a6f4efe3ed9421a6b529631df2c8962c82"}
	original, err := r.HistoricalCatalog.ReplacementResolver(root, r.HistoricalCatalog, oldHistorical)
	if err != nil || original.Units[composition.old.Documents[0].Units[0].ID].CurrentUnitID != frozen.Documents[49].Units[0].ID {
		t.Fatal("original docs-entry historical reader lost A->B", err)
	}
	options := i18n.RepresentationReconciliationOptions{Locale: "zh-CN", Package: frozen.Package, ReconciliationID: "docs-entry-qc028-copypaste-successors", PreviousSnapshotID: snapshot.SnapshotID, SnapshotSHA256: digest(manifest), Impact: impact, HistoricalDocuments: historical}
	plan, err := i18n.ReconcileTranslationUnitRepresentations(root, c, options)
	if err != nil {
		t.Fatal("bounded readonly reconciliation", err)
	}
	if plan.Applied || len(plan.Rows) != 2 || plan.Ready+plan.Blocked != 2 || plan.Excluded != 0 {
		t.Fatal("readonly exact-set disposition", plan)
	}
	for _, row := range plan.Rows {
		if row.Status == "blocked" {
			for _, unit := range plan.Receipt.Units {
				if unit.Replacement.CurrentUnitID == row.UnitID {
					t.Fatal("blocked successor inherited machine/A eligibility")
				}
			}
		}
		t.Log(row.Route, row.Status, row.Reason)
	}
	if _, err := os.Lstat(filepath.Join(root, "data/translation-unit-reconciliations/zh-CN/"+options.ReconciliationID)); !os.IsNotExist(err) {
		t.Fatal("readonly proof wrote formal state", err)
	}
	if err := os.MkdirAll(out, 0755); err != nil {
		t.Fatal(err)
	}
	b, _ := json.MarshalIndent(plan, "", "  ")
	if err := os.WriteFile(filepath.Join(out, "readonly-plan.json"), append(b, '\n'), 0644); err != nil {
		t.Fatal(err)
	}
	t.Logf("affected=2 carry=49 ready=%d blocked=%d applied=false", plan.Ready, plan.Blocked)
	// Exact immutable references fail before any candidate/authority can carry.
	for _, name := range []string{"adoption-hash", "bundle-hash", "membership-hash", "predecessor-hash", "missing-predecessor"} {
		t.Run(name, func(t *testing.T) {
			bad := docsEntryCompositionInputs()
			switch name {
			case "adoption-hash":
				bad.Adoption.SHA256 = strings.Repeat("0", 64)
			case "bundle-hash":
				bad.Bundle.SHA256 = strings.Repeat("0", 64)
			case "membership-hash":
				bad.Membership.SHA256 = strings.Repeat("0", 64)
			case "predecessor-hash":
				bad.PredecessorReopen.SHA256 = strings.Repeat("0", 64)
			case "missing-predecessor":
				bad.PredecessorReopen.Path += ".missing"
			}
			if _, err := composePageRepresentations(root, c, bad); err == nil {
				t.Fatal("unverified immutable evidence accepted")
			}
		})
	}
}

func TestFrozenPageCompositionCoordinatesFailClosed(t *testing.T) {
	oldDocs := frozenEntryPages(t)
	// The checked-in existing-format engineering input is a test fixture here;
	// production readers independently reverify its complete immutable composition.
	b, err := readRegular(repositoryRoot(t), docsEntryCompositionHistorical)
	if err != nil {
		t.Fatal(err)
	}
	var inventory HistoricalPageRepresentations
	if err := StrictJSON(b, &inventory); err != nil {
		t.Fatal(err)
	}
	event := i18n.TranslationPackageDescriptor{ID: "docs-entry-v1", AuthoritySHA256: "63058db3ad64e6ab1b61e75e6ad8ee371dbc5454812bb4f4b5b4cd4ce4dc0ca5"}
	for index, old := range oldDocs {
		for _, d := range inventory.Documents {
			if d.Path != old.Path {
				continue
			}
			d.StableIndex = old.StableIndex
			raw, err := readRegular(repositoryRoot(t), d.Path)
			if err != nil {
				t.Fatal(err)
			}
			event.Units = append(event.Units, i18n.AdaptedTranslationUnit{Unit: i18n.TranslationUnit{ID: d.Units[0].ID, Kind: i18n.UnitKindPage, SourcePath: d.Path, SourceSHA256: d.SourceSHA, Source: raw}, Adapter: PageAdapter{d, raw}, StableIndex: d.StableIndex, Route: d.Route})
			current, err := ParseWorkflowDocument(documentSource(d), raw, d.StableIndex)
			if err != nil {
				t.Fatal(err)
			}
			count := 1
			if index == 1 {
				count = 7
			}
			if err := copyPasteRepresentationDelta(d, *current, raw, count); err != nil {
				t.Fatal("exact CopyPaste delta", d.Path, err)
			}
			if err := copyPasteRepresentationDelta(d, *current, raw, count+1); err == nil {
				t.Fatal("wrong CopyPaste exact set accepted")
			}
		}
	}
	frozen := HistoricalPageRepresentations{Package: event.ID, PackageSHA256: event.AuthoritySHA256, Documents: oldDocs}
	if _, err := frozenPageProjection(&frozen, &event); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"old-id", "current-id", "source-sha", "path", "route", "stable-index", "frozen-atom", "physical-source"} {
		t.Run(name, func(t *testing.T) {
			b, _ := json.Marshal(frozen)
			var bad HistoricalPageRepresentations
			json.Unmarshal(b, &bad)
			e := event
			e.Units = append([]i18n.AdaptedTranslationUnit(nil), event.Units...)
			a := e.Units[0].Adapter.(PageAdapter)
			switch name {
			case "old-id":
				bad.Documents[0].Units[0].ID = strings.Repeat("0", 64)
			case "current-id":
				e.Units[0].Unit.ID = strings.Repeat("0", 64)
			case "source-sha":
				bad.Documents[0].SourceSHA = strings.Repeat("0", 64)
			case "path":
				bad.Documents[0].Path += ".other"
			case "route":
				bad.Documents[0].Route += "other"
			case "stable-index":
				bad.Documents[0].StableIndex++
			case "frozen-atom":
				bad.Documents[0].Units[0].Protected[0].Raw += "tamper"
			case "physical-source":
				a.Source = append(bytes.Clone(a.Source), 'x')
				e.Units[0].Adapter = a
			}
			if _, err := frozenPageProjection(&bad, &e); err == nil {
				t.Fatal("wrong frozen event accepted")
			}
		})
	}
}
