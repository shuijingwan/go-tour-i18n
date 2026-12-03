package i18n_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/site"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

func TestQC021HistoricalSurfaceReopenMachineCatalog(t *testing.T) {
	if os.Getenv("GO_TOUR_QC021_HISTORICAL_SURFACE") != "1" {
		t.Skip("requires local QC034 and Batch 090 evidence")
	}
	defer contentidentity.BeginMemoization()()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	c, err := i18n.BuildCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := sitecontent.AttachRegisteredTranslationPackagesReadonly(root, c); err != nil {
		t.Fatal(err)
	}
	sitecontent.AttachIntegratedSurfaceAuthority(c)
	site.AttachPreviewFailureAuthority(c)
	i18n.CheckQC021SurfaceReopenHistory(t, root, c)
}
