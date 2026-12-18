package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

func pageSEOCommand(root string, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("page-seo requires a subcommand")
	}
	command := args[0]
	args = args[1:]
	source := command == "source"
	if source && len(args) == 0 {
		return fmt.Errorf("page-seo source requires a subcommand")
	}
	flags := args
	if source {
		flags = args[1:]
	}
	selected, forwarded, err := pageSEOSelectors(flags, command == "generation-bundle-check")
	if err != nil {
		return err
	}
	pkg, locale := selected["package"], selected["locale"]
	if pkg != sitecontent.LearnDocsPageSEOPackage {
		return fmt.Errorf("page-seo requires --package %s", sitecontent.LearnDocsPageSEOPackage)
	}
	if source {
		if locale != "" || selected["closure"] != "" || selected["base"] != "" {
			return fmt.Errorf("canonical Page SEO is shared across locales")
		}
		if args[0] == "inputs" && len(forwarded) != 0 {
			return fmt.Errorf("page-seo source inputs accepts only --package")
		}
	} else if locale == "" || selected["closure"] == "" {
		return fmt.Errorf("locale Page SEO requires --locale and --closure")
	}
	needsBase := command == "refresh" || command == "revise" || command == "check" || strings.HasPrefix(command, "generation-bundle")
	if needsBase != (selected["base"] != "") {
		return fmt.Errorf("unexpected or missing --base for Page SEO %s", command)
	}
	var body *sitecontent.Reference
	if !source {
		ref, err := sitecontent.ReferenceFile(root, selected["closure"])
		if err != nil {
			return err
		}
		body = &ref
	}
	catalog, err := sitecontent.LoadPageSEOCatalog(root, pkg, locale, selected["base"], body)
	if err != nil {
		return err
	}
	if source {
		if args[0] == "inputs" {
			type page struct {
				ID     string `json:"page_id"`
				Route  string `json:"route"`
				Source string `json:"english_source"`
			}
			pages := make([]page, 0, len(catalog.Pages))
			for _, p := range catalog.Pages {
				pages = append(pages, page{p.ID, p.Route, string(p.Source)})
			}
			return printJSON(struct {
				Pages []page `json:"pages"`
			}{pages})
		}
		if args[0] == "assemble" {
			if selected["output"] != i18n.PackageSEOSourcePath(catalog) {
				return fmt.Errorf("canonical Page SEO output must be %s", i18n.PackageSEOSourcePath(catalog))
			}
		}
		return courseMetadataSourceCommand(root, catalog, append([]string{args[0]}, forwarded...))
	}
	if selected["output"] != "" {
		if !strings.HasPrefix(selected["output"], "tmp/") || filepath.ToSlash(filepath.Clean(selected["output"])) != selected["output"] {
			return fmt.Errorf("Page SEO outputs require a repository-relative tmp/ path")
		}
	}
	switch command {
	case "check":
		if len(forwarded) != 2 {
			return fmt.Errorf("page-seo check accepts only --package, --locale, --closure and --base")
		}
		metadata, err := i18n.LoadCourseMetadata(root, locale, catalog)
		if err != nil {
			return err
		}
		fmt.Printf("Page SEO: CURRENT (package=%s locale=%s pages=%d)\n", pkg, locale, len(metadata.Pages))
		return nil
	case "assemble":
		return assembleCourseMetadata(root, catalog, append(forwarded, "--schema-version", "2"))
	case "refresh":
		return refreshCourseMetadata(root, catalog, forwarded)
	case "revise":
		return reviseCourseMetadata(root, catalog, forwarded)
	case "localization-bundle":
		return exportCourseLocalizationGenerationBundleCommand(root, catalog, forwarded)
	case "localization-bundle-check":
		return checkCourseLocalizationGenerationBundleCommand(root, catalog, forwarded)
	case "generation-bundle":
		return exportCourseMaintenanceGenerationBundleCommand(root, catalog, forwarded)
	case "generation-bundle-check":
		return checkCourseMaintenanceGenerationBundleCommand(root, catalog, forwarded)
	default:
		return fmt.Errorf("unknown page-seo subcommand %q", command)
	}
}

func pageSEOSelectors(args []string, maintenanceCheck ...bool) (map[string]string, []string, error) {
	selected := map[string]string{}
	forwarded := []string{}
	seen := map[string]bool{}
	for i := 0; i < len(args); i += 2 {
		key, ok := strings.CutPrefix(args[i], "--")
		if !ok || key == "" || strings.Contains(key, "=") || i+1 == len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "--") {
			return nil, nil, fmt.Errorf("Page SEO requires --flag value pairs")
		}
		if seen[key] && key != "page-id" {
			return nil, nil, fmt.Errorf("duplicate Page SEO flag --%s", key)
		}
		seen[key] = true
		switch key {
		case "schema-version":
			return nil, nil, fmt.Errorf("Page SEO fixes the schema version")
		case "package", "closure", "base":
			selected[key] = args[i+1]
			continue
		case "locale":
			selected[key] = args[i+1]
			// The Page SEO catalog requires an explicit locale/closure. The
			// shared maintenance Bundle checker obtains locale from its bound
			// manifest and verifies it against that catalog during reconstruction.
			if len(maintenanceCheck) > 0 && maintenanceCheck[0] {
				continue
			}
		case "output":
			selected[key] = args[i+1]
		}
		forwarded = append(forwarded, args[i:i+2]...)
	}
	return selected, forwarded, nil
}
