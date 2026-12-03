package i18n

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

// CheckQC021SurfaceReopenHistory is run with the real registered packages and
// Integrated Surface reader wired by the external test.
func CheckQC021SurfaceReopenHistory(t *testing.T, root string, inventory *Catalog) {
	t.Helper()
	const locale, snapshot = "zh-CN", "learn-docs-v1-qc-021"
	current, binding, err := snapshotPackageCatalog(inventory, consumedFreshPackage)
	if err != nil {
		t.Fatal(err)
	}
	var history consumedFreshPrepared
	current.CandidateSnapshotConsumedFresh = &history
	latest, err := selectLatestRetranslationUnits(root, current, locale)
	if err != nil {
		t.Fatal(err)
	}
	prepared, _, err := prepareSnapshotConsumedFreshAuthority(root, current, locale, latest)
	if err != nil || prepared == nil || prepared.predecessor == nil {
		t.Fatal("normal Snapshot preparation did not verify the continuation", err)
	}
	history = *prepared
	reviewed, err := readQualityCheckSnapshot(root, locale, snapshot, false)
	if err != nil || len(reviewed.Units) != 49 || reviewed.Units[2].RepresentationReconciliation == nil {
		t.Fatal("expected the complete QC021 predecessor and recorded Index 3", err)
	}
	ref := *reviewed.Units[2].RepresentationReconciliation
	receipt, err := readMachineReceipt(root, ref)
	if err != nil {
		t.Fatal(err)
	}
	var observed *TranslationUnitReplacementResolution
	resolve := history.predecessor.ReplacementResolver
	history.predecessor.ReplacementResolver = func(root string, c *Catalog, ref GlossaryArchiveReference) (*TranslationUnitReplacementResolution, error) {
		r, err := resolve(root, c, ref)
		if err == nil && ref == receipt.Options.HistoricalDocuments {
			observed = r
		}
		return r, err
	}
	t.Cleanup(func() { history.predecessor.ReplacementResolver = resolve })

	_, reopen, err := surfaceRevisionCatalog(root, current, locale, "learn-docs-is005-qc021-surface-reopen-001")
	if err != nil || reopen == nil || reopen.PreviousSnapshotID != snapshot || observed == nil || observed.EventCatalog == nil {
		t.Fatal("historical Surface reopen did not use the receipt's event Catalog", err)
	}
	event := observed.EventCatalog.TranslationScope
	if len(event) != 49 || len(observed.Units) != 49 || !slices.Equal(event, history.proof.Package.UnitIDs[:49]) ||
		!strings.HasPrefix(event[25], "dd353848") {
		t.Fatal("QC014 event scope differs from the exact historical membership")
	}
	for i, u := range reviewed.Units {
		if event[i] != u.UnitID {
			t.Fatalf("QC021 event identity at Index %d differs from the reviewed Snapshot", i+1)
		}
	}
	recorded := slices.IndexFunc(receipt.Units, func(row RepresentationMachineUnit) bool {
		return row.Replacement.CurrentUnitID == reviewed.Units[2].UnitID
	})
	if recorded < 0 {
		t.Fatal("QC014 receipt lacks the reviewed Index 3 row")
	}
	row := receipt.Units[recorded]
	const reconciliationSHA = "5d3a8d71c9cfa2b5385325c9291d3eb4a88e86194fb337febe80b9b48b52221b"
	if rebuilt := observed.Units[row.Replacement.OldUnitID]; rebuilt != row.Replacement || rebuilt.ReconciliationSHA256 != reconciliationSHA {
		t.Fatal("QC021 Index 3 replacement differs from the receipt", rebuilt)
	}
	// The reopen above replays every QC021 machine proof, including raw and
	// validation byte equality. Also compare the installed candidate to its
	// original reviewed bytes through both SHA-bound references.
	candidate, err := readCompatibilityReference(root, row.Candidate)
	if err != nil {
		t.Fatal(err)
	}
	original, err := readCompatibilityReference(root, GlossaryArchiveReference{row.Predecessor.CandidatePath, row.Predecessor.CandidateSHA256})
	if err != nil || !bytes.Equal(candidate, original) {
		t.Fatal("QC021 Index 3 candidate differs from the archived predecessor", err)
	}
	t.Log("QC021 Index 3 passed complete machine proof, archived raw/validation bytes and original candidate equality")

	t.Run("current-eligibility", func(t *testing.T) {
		if !slices.Equal(current.TranslationScope, binding.UnitIDs) || !strings.HasPrefix(current.TranslationScope[25], "99bcfc67") {
			t.Fatal("historical reopen changed the current package identities")
		}
		u, err := current.Unit(current.TranslationScope[25])
		if err != nil {
			t.Fatal(err)
		}
		g, err := LoadGlossary(root, locale)
		if err != nil {
			t.Fatal(err)
		}
		x, err := assessCurrentTranslationUnit(root, current, locale, u, reviewed.Units[25], reviewed.GlossarySHA256, nil, g, nil)
		if err != nil || x.Classification != "stale" || x.Validation != "not_run" || !slices.Contains(x.Reasons, "source_identity_changed") {
			t.Fatal("historical A acquired eligibility in the current package", x, err)
		}
	})

	member, err := surfaceReopenPredecessorCatalog(root, current, locale, snapshot, reopen.IntegratedAuthority)
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"wrong predecessor", "wrong receipt SHA", "wrong scope", "wrong predecessor reference SHA"} {
		t.Run(kind, func(t *testing.T) {
			owner, scoped, p, receiptRef := *current, *member, history, ref
			owner.CandidateSnapshotConsumedFresh = &p
			scoped.CandidateSnapshotConsumedFresh, scoped.sameUnitProvenanceCatalog = &p, &owner
			var want string
			switch kind {
			case "wrong predecessor":
				p.predecessor = &owner
				want = "historical machine predecessor package mismatch"
			case "wrong receipt SHA":
				receiptRef.SHA256 = sum([]byte("wrong receipt"))
				want = "reconciliation receipt hash mismatch"
			case "wrong scope":
				scoped.TranslationScope = slices.Clone(scoped.TranslationScope)
				scoped.TranslationScope[0], scoped.TranslationScope[1] = scoped.TranslationScope[1], scoped.TranslationScope[0]
				want = "complete registered member scope"
			case "wrong predecessor reference SHA":
				p.predecessorRefs = slices.Clone(p.predecessorRefs)
				p.predecessorRefs[0].SHA256 = sum([]byte("wrong predecessor reference"))
				want = p.predecessorRefs[0].Path
			}
			if _, err := prepareRecordedMachineReconciliation(root, &scoped, receipt, receiptRef, receipt.GlossarySHA256); err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("expected %q, got %v", want, err)
			}
		})
	}
}
