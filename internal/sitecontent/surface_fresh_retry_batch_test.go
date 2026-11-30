package sitecontent

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestSurfaceFreshRetryBatchSharesPreparation(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, c, batch := surfaceCapabilityFixtureSize(t, 2, 2)
	for _, path := range []string{"internal/i18n/surface_fresh_generation.go", "internal/i18n/surface_fresh_retry.go"} {
		writeFixture(t, root, path, mustReadFixture(t, repositoryRoot(t), path))
	}
	const locale = "zh-CN"
	base := "data/retranslation-runs/" + locale + "/" + batch + "/"
	initial, gm, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: locale, BatchID: batch, FreshSurfaceGeneration: true})
	if err != nil {
		t.Fatal(err)
	}
	files, err := i18n.ReadTransportBundle(initial, 8192, 128<<20)
	if err != nil {
		t.Fatal(err)
	}
	var m i18n.RetranslationBatchManifest
	if err := json.Unmarshal(files["formal/manifest.json"], &m); err != nil {
		t.Fatal(err)
	}
	source, failed := map[string][]byte{}, map[string][]byte{}
	var ids []string
	for i, r := range m.Units {
		a := unsupportedFreshRetryPage{c.Adapted[i].Adapter.(PageAdapter)}
		c.Adapted[i].Adapter, c.TranslationPackages[0].Units[i].Adapter = a, a
		p := a.Document.Units[0].Protected
		last := []byte(p[len(p)-1].Token)
		input := files["formal/"+r.InputPath]
		source[r.UnitID] = input
		failed[r.UnitID] = bytes.Replace(input, last, append([]byte(" "), last...), 1)
		ids = append(ids, r.UnitID)
	}
	if len(gm.ExpectedOutputs) != 2 {
		t.Fatal("fixture must have two Units")
	}
	surfaceImport(t, root, c, initial, failed)
	if r, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: locale, BatchID: batch}); err != nil || r.ValidationFailed != 2 || r.RestorePassed != 2 {
		t.Fatal("fixture failed validation", r, err)
	}
	for _, id := range ids {
		retry, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: locale, BatchID: batch, UnitID: id, FreshSurfaceRetry: true})
		if err != nil {
			t.Fatal(err)
		}
		surfaceImport(t, root, c, retry, map[string][]byte{id: source[id]})
	}
	reader := c.SurfaceAuthorityReader
	calls := 0
	c.SurfaceAuthorityReader = func(root, locale, review string, current bool, inventory *i18n.Catalog) (*i18n.SurfaceReviewAuthority, error) {
		calls++
		return reader(root, locale, review, current, inventory)
	}
	// Measure the full single-Unit read paths in this tiny fixture. The guard
	// stops just before publication so the batch starts with the same evidence.
	resultBefore := mustReadFixture(t, root, base+"result.json")
	stop := errors.New("fixture stops before single-Unit publication")
	c.ReadonlyInputContext = func(root string, c *i18n.Catalog, work func(*i18n.Catalog) error) error {
		if err := withReadonlyTranslationInputs(root, c, work); err != nil {
			return err
		}
		return stop
	}
	for _, id := range ids {
		if _, err := i18n.ProcessRetranslationRetry(root, c, i18n.RetranslationRetryOptions{Locale: locale, BatchID: batch, UnitID: id}); !errors.Is(err, stop) {
			t.Fatal("single retry preparation", err)
		}
	}
	if calls != 4 || !bytes.Equal(mustReadFixture(t, root, base+"result.json"), resultBefore) {
		t.Fatal("expected two complete Surface authority checks per single retry", calls)
	}
	calls = 0
	c.ReadonlyInputContext = withReadonlyTranslationInputs
	got, err := i18n.ProcessRetranslationRetryBatch(root, c, locale, batch, ids, 2)
	if err != nil || got.ValidationPassed != 2 || calls != 2 {
		t.Fatal("batch must share both complete Surface authority checks", got, err, calls)
	}
	for _, r := range m.Units {
		name := filepath.Base(r.InputPath)
		if !bytes.Equal(mustReadFixture(t, root, base+"raw-responses/"+name), failed[r.UnitID]) {
			t.Fatal("initial raw changed")
		}
		if _, err := os.Stat(filepath.Join(root, base, "retries", r.UnitID, "attempt-001-validation.json")); err != nil {
			t.Fatal("previous validation missing", err)
		}
	}
}
