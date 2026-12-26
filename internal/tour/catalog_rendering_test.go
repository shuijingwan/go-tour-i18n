package tour

import (
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/webtest/catalogfixture"
)

func TestRenderingWithCatalogFixtures(t *testing.T) {
	catalogfixture.Run(t, "../..", func() {
		t.Run("PrerenderRoutesReuseSitemapLessonDataForEveryLocale", checkPrerenderRoutesReuseSitemapLessonDataForEveryLocale)
		t.Run("CanonicalRoutesUseCurrentLocalePublicIdentity", checkCanonicalRoutesUseCurrentLocalePublicIdentity)
		t.Run("ProductionHandlerAdHTMLConfiguration", checkProductionHandlerAdHTMLConfiguration)
		t.Run("ProductionHandlerServesLocaleSpecificSEODocuments", checkProductionHandlerServesLocaleSpecificSEODocuments)
		t.Run("ProjectPanelsOmitLegacyCourseCount", checkProjectPanelsOmitLegacyCourseCount)
		t.Run("RenderedRootDirectionFollowsLocaleProfile", checkRenderedRootDirectionFollowsLocaleProfile)
		t.Run("RenderIndexLocales", checkRenderIndexLocales)
		t.Run("TourHeaderProjectNavigationUsesLanguageRegistry", checkTourHeaderProjectNavigationUsesLanguageRegistry)
		t.Run("RenderedAssetURLsFollowLocaleAndEnvironment", checkRenderedAssetURLsFollowLocaleAndEnvironment)
		t.Run("HomepageLanguageRegistryAndLocaleProfiles", checkHomepageLanguageRegistryAndLocaleProfiles)
		t.Run("RenderAdHTML", checkRenderAdHTML)
		t.Run("TourPublicationRuntimePolicy", checkTourPublicationRuntimePolicy)
		t.Run("JSI18nBootstrapLocales", checkJSI18nBootstrapLocales)
		t.Run("JSRouteMetadataUsesLocaleRegistryOrigins", checkJSRouteMetadataUsesLocaleRegistryOrigins)
		t.Run("RenderHomeUsesLocaleSEOIdentity", checkRenderHomeUsesLocaleSEOIdentity)
		t.Run("RegisterHandlersLocale", checkRegisterHandlersLocale)
		t.Run("SharedChromeMetadataAndRegistry", checkSharedChromeMetadataAndRegistry)
		t.Run("SharedProjectFeedbackAllLanguages", checkSharedProjectFeedbackAllLanguages)
		t.Run("SharedPublicSecurityFiling", checkSharedPublicSecurityFiling)
		t.Run("HomepageSupportMethodsAreAudienceSpecific", checkHomepageSupportMethodsAreAudienceSpecific)
		t.Run("HomepageSupportCopyStateIsLocalizedForEveryLocale", checkHomepageSupportCopyStateIsLocalizedForEveryLocale)
		t.Run("SharedUIMessagesBootstrapContract", checkSharedUIMessagesBootstrapContract)
		t.Run("JSModuleBootstrapLocales", checkJSModuleBootstrapLocales)
	})
}
