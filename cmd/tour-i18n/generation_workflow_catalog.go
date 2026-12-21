package main

import (
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/site"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

func readonlyGenerationCatalog(args []string) bool {
	if len(args) < 2 {
		return false
	}
	if args[0] == "stage" {
		return true
	}
	if args[0] == "quality-check" && args[1] == "snapshot" {
		_, preflight, err := parseQualityCheckSnapshotOptions(args[2:])
		return err == nil && preflight
	}
	return (args[0] == "generation-bundle" && (args[1] == "current-check" || args[1] == "import" || args[1] == "legacy-provenance" || args[1] == "retry-handoff" || args[1] == "reattest-consumed-fresh-surface")) ||
		(args[0] == "quality-check" && (args[1] == "reviewer-bundle" || args[1] == "reviewer-bundle-check" || args[1] == "surface-withdrawal")) ||
		(args[0] == "retranslation" && (args[1] == "process" || args[1] == "retry" || args[1] == "terminate" || args[1] == "artifact-check"))
}

func attachCommandTranslationPackages(root string, c *i18n.Catalog, args []string) error {
	if readonlyGenerationCatalog(args) {
		return sitecontent.AttachRegisteredTranslationPackagesReadonly(root, c)
	}
	return sitecontent.AttachRegisteredTranslationPackages(root, c)
}

// The native catalog is needed only by tasks that consume Tour TU identities.
// Registered workflows may subsequently attach the package registry.
func loadNativeCommandCatalog(root string) (*i18n.Catalog, error) {
	current, err := i18n.BuildSourceCatalog(root)
	if err != nil {
		return nil, err
	}
	c, err := i18n.ReadCatalog(root)
	if err != nil {
		return nil, err
	}
	if err := i18n.HydrateCatalogSources(c, current); err != nil {
		return nil, err
	}
	sitecontent.AttachIntegratedSurfaceAuthority(c)
	site.AttachPreviewFailureAuthority(c)
	return c, nil
}
