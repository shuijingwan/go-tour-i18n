package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

func glossaryCompatibilityCommand(root string, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: glossary-compatibility <archive|inventory|handoff|assess|check|status|config-baseline> --locale <locale>")
	}
	fs := flag.NewFlagSet("glossary-compatibility "+args[0], flag.ContinueOnError)
	locale := fs.String("locale", "", "locale")
	all := fs.Bool("all", false, "bootstrap current 65 locale immutable archives")
	old := fs.String("old-sha256", "", "old archived glossary SHA-256")
	scope := fs.String("scope", "*", "exact artifact scope (tu:, seo:, ui:, article:, surface:) or *")
	evidence := fs.String("evidence", "", "repository-relative compatibility evidence path")
	review := fs.String("review-id", "", "historical Surface review ID")
	parse := fs.Parse
	if args[0] == "inventory" || args[0] == "handoff" {
		parse = func(a []string) error { return parseStageOrRecordFlags(fs, a) }
	}
	if err := parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected arguments")
	}
	if *all && (*locale != "" || (args[0] != "archive" && args[0] != "config-baseline")) {
		return fmt.Errorf("--all is only valid for archive/config-baseline without --locale")
	}
	allowed := map[string]map[string]bool{
		"inventory": {"locale": true},
		"handoff":   {"locale": true, "old-sha256": true},
		"archive":   {"locale": true, "all": true}, "config-baseline": {"locale": true, "all": true, "review-id": true},
		"assess": {"locale": true, "old-sha256": true}, "check": {"locale": true, "evidence": true}, "status": {"locale": true, "old-sha256": true, "scope": true},
	}
	if allowed[args[0]] == nil {
		return fmt.Errorf("unknown glossary-compatibility command %q", args[0])
	}
	var invalidFlag string
	fs.Visit(func(f *flag.Flag) {
		if !allowed[args[0]][f.Name] {
			invalidFlag = f.Name
		}
	})
	if invalidFlag != "" {
		return fmt.Errorf("--%s is not valid for %s", invalidFlag, args[0])
	}
	write := func(v any) error { return json.NewEncoder(os.Stdout).Encode(v) }
	if args[0] == "archive" {
		locales := []string{*locale}
		if *all {
			var err error
			locales, err = sitecontent.LiveLocales(root)
			if err != nil {
				return err
			}
		}
		// Preflight full-byte current Review for the complete requested cohort.
		for _, l := range locales {
			if err := i18n.RequireCurrentGlossaryReview(root, l); err != nil {
				return err
			}
		}
		refs := map[string]i18n.GlossaryArchiveReference{}
		for _, l := range locales {
			ref, err := i18n.ArchiveCurrentGlossary(root, l)
			if err != nil {
				return err
			}
			refs[l] = ref
		}
		return write(refs)
	}
	if args[0] == "config-baseline" {
		if *all {
			if *review != "" {
				return fmt.Errorf("--review-id cannot be combined with --all")
			}
			locales, err := sitecontent.LiveLocales(root)
			if err != nil {
				return err
			}
			paths, err := i18n.BootstrapTourSurfaceConfigBaselines(root, locales)
			if err != nil {
				return err
			}
			return write(paths)
		}
		path, err := i18n.RecordTourSurfaceConfigBaseline(root, *locale, *review)
		if err != nil {
			return err
		}
		return write(map[string]string{"path": path})
	}
	if err := i18n.ValidateLocaleName(*locale); err != nil {
		return err
	}
	if args[0] == "check" && (*evidence == "" || filepath.IsAbs(*evidence) || strings.Contains(*evidence, "\\")) {
		return fmt.Errorf("--evidence requires a repository path")
	}
	if args[0] == "handoff" && *old == "" {
		return fmt.Errorf("handoff requires --old-sha256")
	}
	catalog, err := glossaryCompatibilityCatalog(root)
	if err != nil {
		return err
	}
	if args[0] == "handoff" {
		result, err := i18n.InspectGlossaryHandoff(root, *locale, *old, catalog)
		if err != nil {
			return err
		}
		return write(result)
	}
	if args[0] == "inventory" {
		counts, err := i18n.GlossaryCompatibilityInventory(root, *locale, catalog)
		if err != nil {
			return err
		}
		return write(counts)
	}
	if args[0] == "check" {
		if err := i18n.CheckGlossaryCompatibilityEvidence(root, *locale, *evidence, catalog); err != nil {
			return err
		}
		return write(map[string]string{"status": "CURRENT", "evidence": *evidence})
	}
	if args[0] == "assess" {
		e, path, err := i18n.AssessGlossaryCompatibility(root, *locale, *old, catalog)
		if err != nil {
			return err
		}
		return write(struct {
			Path     string                              `json:"path"`
			Evidence *i18n.GlossaryCompatibilityEvidence `json:"evidence"`
		}{path, e})
	}
	if args[0] == "status" {
		return write(i18n.GlossaryCompatibilityStatus(root, *locale, *old, *scope, catalog))
	}
	return fmt.Errorf("unknown glossary-compatibility command %q", args[0])
}

// These commands need the same current source lock and registered adapters for
// both the ordinary context inventory and the verified TU successor fallback.
func glossaryCompatibilityCatalog(root string) (*i18n.Catalog, error) {
	current, err := i18n.BuildSourceCatalog(root)
	if err != nil {
		return nil, err
	}
	if err := i18n.CheckCatalogFiles(root, current); err != nil {
		return nil, err
	}
	catalog, err := i18n.ReadCatalog(root)
	if err != nil {
		return nil, err
	}
	if err := i18n.HydrateCatalogSources(catalog, current); err != nil {
		return nil, err
	}
	if err := sitecontent.AttachRegisteredTranslationPackagesReadonly(root, catalog); err != nil {
		return nil, err
	}
	return catalog, nil
}

// Stage consumption is conditional on the exact prior edge. Catalog creation
// belongs after processing: the inventory must see the newly installed batch.
func stageCompatibility(root string, r *lifecycleStageResult, prior string) error {
	r.begin("compatibility_handoff", false)
	c, err := glossaryCompatibilityCatalog(root)
	if err != nil {
		return err
	}
	h, err := i18n.InspectGlossaryHandoff(root, r.Locale, prior, c)
	if err != nil {
		return err
	}
	r.Facts["compatibility"] = h
	r.done("compatibility_handoff", false)
	if h.Next == "assess" {
		if h.Old != prior {
			r.begin("compatibility_authorization", false)
			return fmt.Errorf("assessment requires explicit authorization for edge %s", h.Old)
		}
		// The existing assessor can publish immutable ancestors before it
		// returns. Never infer none from an unsuccessful return.
		r.begin("compatibility_assess", true)
		_, path, err := i18n.AssessGlossaryCompatibility(root, r.Locale, prior, c)
		if err != nil {
			return err
		}
		r.done("compatibility_assess", true)
		if err := r.artifact(root, path); err != nil {
			return err
		}
		r.begin("compatibility_current", false)
		fresh, err := i18n.InspectGlossaryHandoff(root, r.Locale, prior, c)
		if err != nil {
			return err
		}
		if fresh.Next != "consume" || fresh.Evidence != path || fresh.Current != h.Current || fresh.Old != prior {
			return fmt.Errorf("new compatibility evidence is not current: %s", path)
		}
		r.Facts["compatibility"] = fresh
		r.done("compatibility_current", false)
	} else if h.Next != "consume" && h.Next != "no_edge" {
		return fmt.Errorf("unexpected compatibility handoff %q", h.Next)
	}
	return nil
}
