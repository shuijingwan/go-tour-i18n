package sitecontent

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestFreshSurfaceRetryHandoffExportSharesAuthority(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, c, batch := surfaceCapabilityFixtureSize(t, 2, 2)
	for _, path := range []string{"internal/i18n/surface_fresh_generation.go", "internal/i18n/surface_fresh_retry.go"} {
		writeFixture(t, root, path, mustReadFixture(t, repositoryRoot(t), path))
	}
	const locale = "zh-CN"
	initial, gm, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: locale, BatchID: batch, FreshSurfaceGeneration: true})
	if err != nil {
		t.Fatal(err)
	}
	files, err := i18n.ReadTransportBundle(initial, 8192, 128<<20)
	if err != nil {
		t.Fatal(err)
	}
	failed := map[string][]byte{}
	var targets []i18n.RetryHandoffTarget
	var options []i18n.GenerationBundleOptions
	for i, out := range gm.ExpectedOutputs {
		page := c.Adapted[i].Adapter.(PageAdapter)
		p := page.Document.Units[0].Protected
		last := []byte(p[len(p)-1].Token)
		input := files["formal/inputs/"+filepath.Base(out.BundlePath)]
		failed[out.UnitID] = bytes.Replace(input, last, append([]byte(" "), last...), 1)
		var adapter i18n.TranslationUnitAdapter = readyFreshRetryPage{page}
		mode := "ordinary"
		if i == 1 {
			adapter, mode = unsupportedFreshRetryPage{page}, "fresh-surface"
		}
		c.Adapted[i].Adapter, c.TranslationPackages[0].Units[i].Adapter = adapter, adapter
		targets = append(targets, i18n.RetryHandoffTarget{UnitID: out.UnitID, Mode: mode})
		options = append(options, i18n.GenerationBundleOptions{Locale: locale, BatchID: batch, UnitID: out.UnitID, FreshSurfaceRetry: i == 1})
	}
	surfaceImport(t, root, c, initial, failed)
	if r, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: locale, BatchID: batch}); err != nil || r.ValidationFailed != 2 {
		t.Fatal("fixture failed validation", r, err)
	}
	reader := c.SurfaceAuthorityReader
	calls, owners := 0, 0
	c.ReadonlyInputContext = func(root string, c *i18n.Catalog, work func(*i18n.Catalog) error) error {
		owners++
		return withReadonlyTranslationInputs(root, c, work)
	}
	c.SurfaceAuthorityReader = func(root, l, review string, current bool, inventory *i18n.Catalog) (*i18n.SurfaceReviewAuthority, error) {
		calls++
		return reader(root, l, review, current, inventory)
	}
	var singles [][]byte
	for _, opts := range options {
		b, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, opts)
		if err != nil {
			t.Fatal("single exporter", err)
		}
		singles = append(singles, b)
	}
	want, _, err := i18n.ExportRetryHandoff(root, c, singles)
	if err != nil || calls != 9 || owners != 3 {
		t.Fatal("serial exports + Handoff check count", calls, owners, err)
	}
	calls, owners = 0, 0
	got, h, err := i18n.ExportRetryHandoffForUnits(root, c, locale, batch, 2, []i18n.RetryHandoffTarget{targets[1], targets[0]})
	if err != nil || calls != 3 || owners != 1 || !bytes.Equal(got, want) {
		t.Fatal("shared Handoff count and byte equality", calls, owners, err)
	}
	t.Logf("full Surface authority calls: serial export + assembly 9, combined 3")
	if len(h.Members) != 2 || h.Members[0].UnitID != targets[0].UnitID {
		t.Fatal("Handoff order", h.Members)
	}
	if _, err := i18n.VerifyCurrentRetryHandoff(root, c, got); err != nil {
		t.Fatal("new Handoff failed independent existing checker", err)
	}
	// Change a bound authority only during the final shared read. The batch
	// must not return any transport even though both member builds succeeded.
	var formal i18n.RetranslationBatchManifest
	if err := json.Unmarshal(files["formal/manifest.json"], &formal); err != nil {
		t.Fatal(err)
	}
	ref := formal.Units[0].PreviousReviewPath
	before := mustReadFixture(t, root, ref)
	calls = 0
	c.SurfaceAuthorityReader = func(root, l, review string, current bool, inventory *i18n.Catalog) (*i18n.SurfaceReviewAuthority, error) {
		calls++
		if calls == 2 {
			writeFixture(t, root, ref, append(bytes.Clone(before), ' '))
		}
		return reader(root, l, review, current, inventory)
	}
	defer writeFixture(t, root, ref, before)
	if b, _, err := i18n.ExportRetryHandoffForUnits(root, c, locale, batch, 2, targets); err == nil || b != nil || calls != 2 {
		t.Fatal("mutated authority returned a Handoff", calls, err)
	}
	writeFixture(t, root, ref, before)
	c.SurfaceAuthorityReader = func(root, l, review string, current bool, inventory *i18n.Catalog) (*i18n.SurfaceReviewAuthority, error) {
		calls++
		return reader(root, l, review, current, inventory)
	}
	calls, owners = 0, 0
	for _, b := range singles {
		// This is the canonical currentness path used by single-directory import.
		if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, b); err != nil {
			t.Fatal(err)
		}
	}
	serialCalls := calls
	staging := t.TempDir()
	for _, member := range h.Members {
		name := filepath.Base(member.ExpectedOutput.BundlePath)
		writeFixture(t, staging, name, files["formal/inputs/"+name])
	}
	calls, owners = 0, 0
	imported, err := i18n.ImportRetryHandoffOutputDirectory(root, c, got, "chatgpt", i18n.FormalChatGPTGenerationModel, staging)
	if err != nil || len(imported) != 2 || owners != 1 || calls >= serialCalls {
		t.Fatal("import did not share preparation", serialCalls, calls, owners, imported, err)
	}
	for i, item := range imported {
		if item.GenerationBundleSHA256 != h.Members[i].BundleSHA256 || item.InputIdentitySHA256 != h.Members[i].InputIdentitySHA256 {
			t.Fatal("import changed member provenance", item)
		}
	}
	t.Logf("full Surface authority calls: individual currentness %d, shared import %d", serialCalls, calls)
}

func TestWS1RetryHandoffExportMatchesSingle(t *testing.T) {
	root := siteFixture(t, "docs/RETRANSLATION_RUNBOOK.md", "docs/TRANSLATION_QUALITY_REVIEW.md", "docs/LANGUAGE_DEFECT_EXHAUSTION.md", "docs/SURFACE_REVISION_TRANSPORT.md", "current-authorization-fresh-fixture")
	a, raw := whitespacePageFixture(t, "# Fixture\n\nThis prose wraps\n    before `API` and [link](https://example.test).\n\nAnother sentence.\n", "_content/doc/whitespace.md")
	writeFixture(t, root, a.Document.Path, a.Source)
	id := a.Document.Units[0].ID
	c := &i18n.Catalog{}
	const pkg = "synthetic-whitespace"
	u := i18n.TranslationUnit{ID: id, Kind: i18n.UnitKindPage, SourcePath: a.Document.Path, Source: a.Source, SourceSHA256: digest(a.Source)}
	if err := c.RegisterTranslationPackage(i18n.TranslationPackageDescriptor{
		ID: pkg, AuthoritySHA256: digest([]byte(pkg)),
		Units: []i18n.AdaptedTranslationUnit{{Unit: u, Adapter: a, StableIndex: 1, Route: a.Document.Route, WorkingSet: "batch-1", WorkingSetLimit: 30}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := c.UseTranslationPackage(pkg); err != nil {
		t.Fatal(err)
	}
	const locale = "zh-CN"
	e, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: locale, Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}})
	if err != nil {
		t.Fatal(err)
	}
	o := i18n.GenerationBundleOptions{Locale: locale, BatchID: e.BatchID}
	initial, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, o)
	if err != nil {
		t.Fatal(err)
	}
	surfaceImport(t, root, c, initial, map[string][]byte{id: raw})
	if r, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: locale, BatchID: e.BatchID}); err != nil || r.ValidationFailed != 1 {
		t.Fatal(r, err)
	}
	o.UnitID, o.ProtectedWhitespaceRepair = id, true
	single, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, o)
	if err != nil {
		t.Fatal(err)
	}
	data, _, err := i18n.ExportRetryHandoffForUnits(root, c, locale, e.BatchID, 2, []i18n.RetryHandoffTarget{{UnitID: id, Mode: "ws1"}})
	if err != nil {
		t.Fatal(err)
	}
	h, bundles, err := i18n.ReadRetryHandoff(data)
	if err != nil || len(bundles) != 1 || !bytes.Equal(bundles[0], single) {
		t.Fatal("WS1 member changed", err)
	}
	if _, err := os.Stat(filepath.Join(root, e.BatchPath, "retries")); !os.IsNotExist(err) {
		t.Fatal("export changed retry state", err)
	}
	files, err := i18n.ReadTransportBundle(single, i18n.TranslationUnitGenerationBundleMaxFiles, i18n.TranslationUnitGenerationBundleMaxBytes)
	if err != nil {
		t.Fatal(err)
	}
	template := files["formal/whitespace-attempt/response.article"]
	staging := t.TempDir()
	name := filepath.Base(h.Members[0].ExpectedOutput.BundlePath)
	writeFixture(t, staging, name, template)
	if _, err := i18n.ImportRetryHandoffOutputDirectory(root, c, data, "chatgpt", i18n.FormalChatGPTGenerationModel, staging); err == nil {
		t.Fatal("batch WS1 import accepted unrepaired output")
	}
	writeFixture(t, staging, name, bytes.ReplaceAll(template, []byte(" "), nil))
	imported, err := i18n.ImportRetryHandoffOutputDirectory(root, c, data, "chatgpt", i18n.FormalChatGPTGenerationModel, staging)
	if err != nil || len(imported) != 1 || imported[0].GenerationBundleSHA256 != h.Members[0].BundleSHA256 {
		t.Fatal("single-member WS1 import failed", imported, err)
	}
}
