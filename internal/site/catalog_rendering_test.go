package site

import (
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/webtest/catalogfixture"
)

func TestRenderingWithCatalogFixtures(t *testing.T) {
	catalogfixture.Run(t, "../..", func() {
		t.Run("PreviewBrowserPlanHomepageRuntimeBoundary", checkPreviewBrowserPlanHomepageRuntimeBoundary)
		t.Run("HomepageOnlineLearningNavigation", checkHomepageOnlineLearningNavigation)
		t.Run("SitePlaygroundBootstrapRuntime", checkSitePlaygroundBootstrapRuntime)
		t.Run("SitePlaygroundBootstrapBoundaries", checkSitePlaygroundBootstrapBoundaries)
		t.Run("HomepageUnavailableShareControl", checkHomepageUnavailableShareControl)
		t.Run("TranslationProjectPresentation", checkTranslationProjectPresentation)
		t.Run("RichProjectStatusAndSupport", checkRichProjectStatusAndSupport)
		t.Run("TranslationIntroductionSEO", checkTranslationIntroductionSEO)
		t.Run("SiteDeliveryOmitsFrozenGTM", checkSiteDeliveryOmitsFrozenGTM)
		t.Run("ReleaseDeliveryResourcesSharedPolicyAcrossSiteFamilies", checkReleaseDeliveryResourcesSharedPolicyAcrossSiteFamilies)
		t.Run("SuccessorHomepageRuntimeComposition", checkSuccessorHomepageRuntimeComposition)
	})
}
