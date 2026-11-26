package i18n

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

type countedReopenMachineAdapter struct {
	authorizationMachineCard
	onReconcile func()
}

func (a countedReopenMachineAdapter) ReconcileRepresentation(old TranslationUnitAdapter, raw []byte) ([]byte, error) {
	a.onReconcile()
	return a.authorizationMachineCard.ReconcileRepresentation(old, raw)
}

func TestQC030SameReopenMachineContextBoundary(t *testing.T) {
	const locale, pages, artifactCount = "zh-CN", 51, 11
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	defer contentidentity.BeginMemoization()()

	root, current, _, legacy, legacyRef, _ := authorizationMachineFixtureSize(t, pages, pages-1)
	baseResolver := current.ReplacementResolver
	nativeOptions := legacy.Receipt.Options
	frozen, err := baseResolver(root, current, nativeOptions.HistoricalDocuments)
	if err != nil {
		t.Fatal(err)
	}
	// Use an explicitly bound predecessor in both paths. The shared fixture
	// supplies valid inputs and adapters, but its original manifest is legacy.
	if err := os.Rename(filepath.Join(root, filepath.Dir(legacyRef.Path)), filepath.Join(t.TempDir(), "legacy-receipt")); err != nil {
		t.Fatal(err)
	}
	const snapshotID = "same-reopen-explicit-package"
	snapshot, _, err := CreateQualityCheckCandidateSnapshot(root, frozen.HistoricalCatalog, QualityCheckSnapshotOptions{
		Locale: locale, SnapshotID: snapshotID, ContentPackage: nativeOptions.Package,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range snapshot.Units {
		futureRecord(t, root, frozen.HistoricalCatalog, snapshotID, "", "A", "", []string{u.UnitID})
	}
	if _, _, err := FinalizeQualityCheck(root, frozen.HistoricalCatalog, QualityCheckFinalizeOptions{Locale: locale, SnapshotID: snapshot.SnapshotID}); err != nil {
		t.Fatal(err)
	}
	manifest, err := successorReference(root, "data/quality-check-snapshots/"+locale+"/"+snapshotID+"/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	nativeOptions.PreviousSnapshotID, nativeOptions.SnapshotSHA256, nativeOptions.Apply = snapshotID, manifest.SHA256, true
	plan, err := ReconcileTranslationUnitRepresentations(root, current, nativeOptions)
	if err != nil {
		t.Fatal(err)
	}
	receipt := plan.Receipt
	if !plan.Applied || len(receipt.Units) != 1 || receipt.Snapshot != manifest {
		t.Fatal("expected one native applied edge bound to the exact predecessor")
	}
	edge := receipt.Units[0]
	receiptRef, err := successorReference(root, machineReceiptPath(nativeOptions))
	if err != nil {
		t.Fatal(err)
	}
	authority, options := aggregateSurfaceAuthorityFixture(t, root, frozen.HistoricalCatalog, snapshot.SnapshotID)
	authority.Findings = authority.Findings[:artifactCount]
	options.Findings = options.Findings[:artifactCount]
	options.UnitIDs = options.UnitIDs[:artifactCount]
	artifacts := make([]SurfaceCandidateArtifact, artifactCount)
	for i, finding := range authority.Findings {
		artifacts[i] = finding.Artifacts[0]
	}

	// Count the authoritative resolver entry unique to each cold preparation,
	// and the actual deterministic machine reconciliation performed by buildUnit.
	type observation struct {
		Root, Locale, Package, Authority, Scope, Snapshot, Glossary string
		MachineIdentity, Reopen, SurfaceIdentity, SurfaceScope      string
		WorldInputs                                                 string
		Receipt, Manifest, Representation, Impact, Surface          GlossaryArchiveReference
		Units                                                       int
	}
	type counts struct {
		preparations []observation
		edges        int
	}
	branch := "predecessor"
	observed := map[string]*counts{"surface": {}, "predecessor": {}}
	var direct *counts
	counter := func() *counts {
		if direct != nil {
			return direct
		}
		return observed[branch]
	}
	machineAdapter := countedReopenMachineAdapter{
		authorizationMachineCard: current.Adapted[pages-1].Adapter.(authorizationMachineCard),
		onReconcile:              func() { counter().edges++ },
	}
	current.Adapted[pages-1].Adapter = machineAdapter
	current.TranslationPackages[0].Units[pages-1].Adapter = machineAdapter

	observe := false
	current.ReplacementResolver = func(repo string, c *Catalog, ref GlossaryArchiveReference) (*TranslationUnitReplacementResolution, error) {
		r, err := baseResolver(repo, c, ref)
		if err != nil || !observe {
			return r, err
		}
		pkg, auth, scope, ordered, err := translationAuthorizationScope(c)
		if err != nil {
			return nil, err
		}
		if repo != root || pkg != receipt.Options.Package || auth != snapshot.ContentPackage.AuthoritySHA256 || scope != snapshot.ContentPackage.ScopeIdentitySHA256 ||
			len(ordered) != pages || len(r.Units) != pages || !reflect.DeepEqual(c.TranslationScope, current.TranslationScope) {
			t.Fatal("cold preparation used a different registered owner or scope")
		}
		actualReceipt, err := readMachineReceipt(repo, receiptRef)
		if err != nil {
			return nil, err
		}
		worldInputs := sum(mustJSON(struct {
			Scope       []string
			Snapshot    []QualityCheckSnapshotUnit
			Receipt     *RepresentationReconciliation
			Replacement map[string]TranslationUnitReplacement
		}{c.TranslationScope, snapshot.Units, actualReceipt, r.Units}))
		m := counter()
		m.preparations = append(m.preparations, observation{
			Root: repo, Locale: actualReceipt.Options.Locale, Package: pkg, Authority: auth, Scope: scope,
			Snapshot: actualReceipt.Options.PreviousSnapshotID, Glossary: actualReceipt.GlossarySHA256,
			MachineIdentity: actualReceipt.Identity, Reopen: options.ReopenID, SurfaceIdentity: authority.ReceiptIdentity,
			SurfaceScope: authority.ScopeIdentity, WorldInputs: worldInputs, Receipt: receiptRef, Manifest: actualReceipt.Snapshot,
			Representation: ref, Impact: actualReceipt.Options.Impact, Surface: authority.Receipt, Units: len(r.Units),
		})
		return r, nil
	}

	var betweenBranches func()
	current.SurfaceAuthorityReader = func(repo, lang, id string, now bool, inventory *Catalog) (*SurfaceReviewAuthority, error) {
		if repo != root || lang != locale || id != options.SurfaceReviewID || now {
			return nil, fmt.Errorf("unexpected reopen scope or validation phase")
		}
		branch = "surface"
		defer func() { branch = "predecessor" }()
		if err := ValidateReviewedSurfaceCandidateArtifacts(repo, inventory, lang, artifacts); err != nil {
			return nil, err
		}
		if betweenBranches != nil {
			betweenBranches()
		}
		return authority, nil
	}

	t.Run("unchanged-two-consumers", func(t *testing.T) {
		observe = true
		defer func() { observe = false }()
		resolved, err := resolveSurfaceReopenAuthority(root, current, options, false)
		if err != nil {
			t.Fatal(err)
		}
		for phase, count := range observed {
			if len(count.preparations) != 1 || count.edges != 1 {
				t.Fatalf("%s cold preparations=%d edge validations=%d", phase, len(count.preparations), count.edges)
			}
			t.Logf("%s cold=1 edges=1 preparation_sha=%s %+v", phase, sum(mustJSON(count.preparations[0])), count.preparations[0])
		}
		if observed["surface"].preparations[0] != observed["predecessor"].preparations[0] {
			t.Fatal("observed machine preparation inputs differ in the two branches")
		}
		if !reflect.DeepEqual(resolved.catalog.TranslationScope, snapshot.ContentPackage.UnitIDs) ||
			len(resolved.history.Finalization.Units) != pages || len(resolved.unitFindings) != artifactCount {
			t.Fatal("historical package, finalization, or exact affected set changed")
		}
		t.Logf("receipts=1 selected_machine_units=%d historical_units=%d exact_artifacts=%d",
			len(receipt.Units), len(resolved.history.Finalization.Units), len(resolved.unitFindings))
	})

	t.Run("each-artifact-still-independently-checked", func(t *testing.T) {
		for i := range artifacts {
			before := artifacts[i]
			artifacts[i].Unit.Attempt++
			_, err := resolveSurfaceReopenAuthority(root, current, options, false)
			artifacts[i] = before
			if err == nil || !strings.Contains(err.Error(), "differs from reviewed Snapshot") {
				t.Fatalf("artifact %d expected exact attempt rejection, got %v", i+1, err)
			}
		}
		t.Logf("rejected invalid attempt independently for each of %d artifacts", len(artifacts))
	})

	glossaryPath, err := glossaryArchivePath(locale, receipt.GlossarySHA256)
	if err != nil {
		t.Fatal(err)
	}
	tamper := func(t *testing.T, path string) func() {
		t.Helper()
		b, err := readSnapshotReferencedFile(root, path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { writeSnapshotSource(t, root, path, b) })
		return func() { writeSnapshotSource(t, root, path, append(bytes.Clone(b), ' ')) }
	}
	for _, drift := range []struct{ name, path, want string }{
		{"predecessor-manifest-sha", receipt.Snapshot.Path, "predecessor Snapshot hash mismatch"},
		{"receipt-sha", receiptRef.Path, "reconciliation receipt hash/canonical identity mismatch"},
		{"archived-glossary", glossaryPath, "glossary archive hash mismatch"},
		{"representation-authority", receipt.Options.HistoricalDocuments.Path, "historical representation evidence stale"},
		{"physical-source", artifacts[0].Unit.SourcePath, "frozen Snapshot physical source mismatch"},
		{"artifact-candidate", artifacts[0].Unit.CandidatePath, "candidate"},
		{"artifact-validation", artifacts[0].Unit.ValidationPath, "validation"},
		{"reopen-surface-authority", authority.Receipt.Path, "Surface authority reference stale"},
	} {
		t.Run(drift.name, func(t *testing.T) {
			betweenBranches = tamper(t, drift.path)
			defer func() { betweenBranches = nil }()
			if _, err := resolveSurfaceReopenAuthority(root, current, options, false); err == nil || !strings.Contains(err.Error(), drift.want) {
				t.Fatalf("expected %q after the first consumer, got %v", drift.want, err)
			}
		})
	}
	t.Run("package-authority", func(t *testing.T) {
		before := current.TranslationPackages[0].AuthoritySHA256
		defer func() { current.TranslationPackages[0].AuthoritySHA256, betweenBranches = before, nil }()
		betweenBranches = func() { current.TranslationPackages[0].AuthoritySHA256 = sum([]byte("different package authority")) }
		if _, err := resolveSurfaceReopenAuthority(root, current, options, false); err == nil || !strings.Contains(err.Error(), "unregistered historical package authority") {
			t.Fatalf("changed complete package authority accepted: %v", err)
		}
	})
	t.Run("predecessor-id", func(t *testing.T) {
		other := options
		other.PreviousSnapshotID = "different-predecessor"
		if _, err := resolveSurfaceReopenAuthority(root, current, other, false); err == nil || !strings.Contains(err.Error(), other.PreviousSnapshotID) {
			t.Fatalf("wrong predecessor ID accepted: %v", err)
		}
	})

	t.Run("existing-verifier-warm-currentness-gap", func(t *testing.T) {
		direct = &counts{}
		observe = true
		defer func() { direct, observe = nil, false }()
		v := NewRepresentationSuccessorVerifier(root, current, locale)
		verify := func(v *RepresentationSuccessorVerifier) error {
			_, _, err := v.VerifyHistorical(edge.Replacement.OldUnitID, edge.Replacement.CurrentUnitID)
			return err
		}
		for i := 0; i < 2; i++ {
			if err := verify(v); err != nil {
				t.Fatal(err)
			}
		}
		selected := v.selections.selectedByID[edge.Replacement.CurrentUnitID].machine
		ctx := selected.ctx
		if len(direct.preparations) != 1 || direct.edges != 2 ||
			len(v.selections.selectedByID) != 1 || selected.ref != receiptRef ||
			!ctx.historical || ctx.snapshot.SnapshotID != snapshot.SnapshotID || len(ctx.effective) != pages ||
			ctx.currentGlossarySHA != receipt.GlossarySHA256 || ctx.compatibility.historicalSHA != receipt.GlossarySHA256 {
			t.Fatalf("existing verifier warm preparation or per-edge proof changed: %+v", direct)
		}
		t.Log("same verifier, unchanged evidence: cold=1 edge validations=2")

		pending := filepath.Join(root, filepath.Dir(filepath.Dir(receiptRef.Path)), ".same-reopen-staging")
		betweenBranches = func() {
			if err := os.Mkdir(pending, 0755); err != nil {
				t.Fatal(err)
			}
		}
		defer func() { betweenBranches = nil }()
		if _, err := resolveSurfaceReopenAuthority(root, current, options, false); err == nil || !strings.Contains(err.Error(), "unfinished representation reconciliation transaction") {
			t.Fatalf("fresh predecessor consumer should reject new pending transaction: %v", err)
		}
		beforeCold, beforeEdges := len(direct.preparations), direct.edges
		if err := verify(v); err != nil {
			t.Fatalf("expected warm verifier to exhibit the registry currentness gap: %v", err)
		}
		if len(direct.preparations) != beforeCold || direct.edges != beforeEdges+1 {
			t.Fatal("warm verifier did not exercise the unchanged context and the native edge")
		}
		t.Log("new pending transaction between consumers: production reopen rejected; warmed verifier accepted despite rerunning the edge")
	})
}
