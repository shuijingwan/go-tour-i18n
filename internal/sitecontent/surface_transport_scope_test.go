package sitecontent

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Frozen candidate bytes/validation remain intact. Only reconstruction through
// this adapter is unavailable; package membership needs no response inverse.
type unavailableSurfaceHistoryPage struct {
	PageAdapter
	calls      *int
	unselected bool
}

func (a unavailableSurfaceHistoryPage) Restore(string) ([]byte, error) {
	*a.calls++
	return nil, fmt.Errorf("fixture: historical response reconstruction unavailable")
}

func (a unavailableSurfaceHistoryPage) GlossaryVisiblePair(candidate []byte) (string, string, error) {
	if a.unselected {
		*a.calls++
		return "", "", fmt.Errorf("fixture: unrelated candidate reconstruction forbidden")
	}
	return a.PageAdapter.GlossaryVisiblePair(candidate)
}

func TestSurfaceTransportDoesNotReconstructUnselectedHistory(t *testing.T) {
	root, c, batch := surfaceCapabilityFixtureSize(t, 2, 1)
	selected := c.TranslationScope[0]
	calls := 0
	install := func(c *i18n.Catalog, index int, unselected bool) {
		t.Helper()
		a := unavailableSurfaceHistoryPage{c.Adapted[index].Adapter.(PageAdapter), &calls, unselected}
		c.Adapted[index].Adapter, c.TranslationPackages[0].Units[index].Adapter = a, a
	}
	install(c, 1, true)
	before := append([]string(nil), c.TranslationScope...)
	p, err := i18n.PrepareSurfaceRevisionTransport(root, c, "zh-CN", batch, nil, false)
	if err != nil || !p.CurrentInputs || p.Recorded || p.Mutation != "none" || len(p.Authority.Bindings) != 1 || p.Authority.Bindings[0].UnitID != selected {
		t.Fatal("selected Surface discovery", err)
	}
	if calls != 0 || !reflect.DeepEqual(before, c.TranslationScope) {
		t.Fatal("unselected candidate/decoder consulted or membership replaced", calls)
	}
	for _, name := range []string{"selected-history", "membership", "reopen-scope"} {
		t.Run(name, func(t *testing.T) {
			bad := *c
			bad.Adapted = append([]i18n.AdaptedTranslationUnit(nil), c.Adapted...)
			bad.TranslationPackages = append([]i18n.TranslationPackageDescriptor(nil), c.TranslationPackages...)
			bad.TranslationPackages[0].Units = append([]i18n.AdaptedTranslationUnit(nil), c.TranslationPackages[0].Units...)
			switch name {
			case "selected-history":
				install(&bad, 0, false)
			case "membership":
				bad.TranslationPackages[0].Units = bad.TranslationPackages[0].Units[:1]
			case "reopen-scope":
				path := "data/retranslation-runs/zh-CN/" + batch + "/manifest.json"
				b := mustReadFixture(t, root, path)
				defer writeFixture(t, root, path, b)
				var manifest i18n.RetranslationBatchManifest
				if err := StrictJSON(b, &manifest); err != nil {
					t.Fatal(err)
				}
				manifest.Units[0].UnitID = c.TranslationScope[1]
				writeFixture(t, root, path, mustEncodeFixture(t, manifest))
			}
			if _, err := i18n.PrepareSurfaceRevisionTransport(root, &bad, "zh-CN", batch, nil, false); err == nil {
				t.Fatal("broken selected proof/package/scope accepted")
			}
		})
	}
}

// Multi-Unit discovery and request each own one fresh Reopen proof. Do not
// repeat its historical Surface reader for each Unit or carry it across calls.
func TestSurfaceTransportReusesVerifiedIntegratedHistory(t *testing.T) {
	root, c, batch := surfaceCapabilityFixtureSize(t, 3, 2)
	reader := c.SurfaceAuthorityReader
	calls := 0
	c.SurfaceAuthorityReader = func(root, locale, reviewID string, current bool, inventory *i18n.Catalog) (*i18n.SurfaceReviewAuthority, error) {
		if reviewID == "surface-capability-failed" && !current {
			calls++
		}
		return reader(root, locale, reviewID, current, inventory)
	}
	discovery, err := i18n.PrepareSurfaceRevisionTransport(root, c, "zh-CN", batch, nil, false)
	if err != nil || len(discovery.Authority.Bindings) != 2 || calls != 1 {
		t.Fatal("discovery must reconstruct one complete Reopen", calls, err)
	}
	request := surfaceCapabilityRequest(t, discovery, true)
	plan, err := i18n.PrepareSurfaceRevisionTransport(root, c, "zh-CN", batch, &request, false)
	if err != nil || !plan.RevisionTransportCapable || plan.Recorded || len(plan.Authority.Bindings) != 2 || calls != 2 {
		t.Fatal("request must independently reconstruct one complete Reopen", calls, err)
	}
	t.Log("FRESH_REOPEN_BUILDS=1/1 SELECTED_UNITS=2/2")
}
