package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func exportLocaleSurfaceReviewCommand(root string, catalog *i18n.Catalog, args []string) error {
	fs := flag.NewFlagSet("surface-review export", flag.ContinueOnError)
	locale := fs.String("locale", "", "locale")
	output := fs.String("output", "", "review package JSON output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *locale == "" || *output == "" || fs.NArg() != 0 {
		return fmt.Errorf("usage: surface-review export --locale <locale> --output <output.json>")
	}
	data, coverage, err := i18n.ExportLocaleSurfaceReviewPackage(root, *locale, catalog)
	if err != nil {
		return err
	}
	path, err := writeNewTransportOutput(*output, data)
	if err != nil {
		return err
	}
	fmt.Printf("Locale Surface Review package exported: %s (locale=%s pages=%d ui=%d articles=%d translation_units=%d other_surfaces=%d)\n", path, *locale, coverage.Pages, coverage.UI, coverage.Articles, coverage.TranslationUnits, coverage.OtherSurfaces)
	return nil
}

func exportLocaleSurfaceReviewReviewerBundleCommand(root string, catalog *i18n.Catalog, args []string) error {
	fs := flag.NewFlagSet("surface-review reviewer-bundle", flag.ContinueOnError)
	locale := fs.String("locale", "", "locale")
	output := fs.String("output", "", "reviewer upload ZIP output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *locale == "" || *output == "" || fs.NArg() != 0 {
		return fmt.Errorf("usage: surface-review reviewer-bundle --locale <locale> --output <output.zip>")
	}
	data, manifest, err := i18n.ExportLocaleSurfaceReviewReviewerBundle(root, *locale, catalog)
	if err != nil {
		return err
	}
	path, err := writeNewTransportOutput(*output, data)
	if err != nil {
		return err
	}
	coverage := manifest.Coverage
	fmt.Printf("Locale Surface Review reviewer bundle exported: %s (locale=%s package_sha256=%s pages=%d ui=%d articles=%d translation_units=%d other_surfaces=%d authority=%d)\n", path, *locale, manifest.ReviewPackage.SHA256, coverage.Pages, coverage.UI, coverage.Articles, coverage.TranslationUnits, coverage.OtherSurfaces, len(manifest.Authority))
	return nil
}

func checkLocaleSurfaceReviewACommand(root string, catalog *i18n.Catalog, args []string) error {
	fs := flag.NewFlagSet("surface-review check-a", flag.ContinueOnError)
	locale := fs.String("locale", "", "locale")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *locale == "" || fs.NArg() != 0 {
		return fmt.Errorf("usage: surface-review check-a --locale <locale>")
	}
	if err := i18n.RequireCurrentLocaleSurfaceReviewA(root, *locale, catalog); err != nil {
		return err
	}
	fmt.Printf("Locale Surface Review A gate: PASS (locale=%s)\n", *locale)
	return nil
}

func recordLocaleSurfaceReviewACommand(root string, catalog *i18n.Catalog, args []string) error {
	fs := flag.NewFlagSet("surface-review record-a", flag.ContinueOnError)
	locale := fs.String("locale", "", "locale")
	reviewID := fs.String("review-id", "", "review identity")
	reviewer := fs.String("reviewer", "", "human reviewer")
	if err := parseStageOrRecordFlags(fs, args); err != nil {
		return err
	}
	if *locale == "" || *reviewID == "" || *reviewer == "" {
		return fmt.Errorf("--locale, --review-id, and --reviewer are required")
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected surface-review record-a arguments: %s", strings.Join(fs.Args(), " "))
	}
	gatePath, err := i18n.LocaleSurfaceReviewAGatePath(root, *locale, *reviewID)
	if err != nil {
		return err
	}
	evidencePath := strings.TrimSuffix(gatePath, ".a-gate.json") + ".md"
	evidence, err := readRegularBundleFile(evidencePath)
	if err != nil {
		return fmt.Errorf("Surface Review evidence must exist before record-a: %w", err)
	}
	if err := validateTourReviewEvidence(root, *locale, evidencePath, evidence); err != nil {
		return err
	}
	gate, path, err := i18n.RecordLocaleSurfaceReviewA(root, *locale, *reviewID, *reviewer, catalog)
	if err != nil {
		return err
	}
	fmt.Printf("Locale Surface Review A gate recorded: locale=%s review_id=%s reviewer=%s path=%s\n", gate.Locale, gate.ReviewID, gate.Reviewer, path)
	return nil
}

func recordLocaleSurfaceReviewRegistryBaselineCommand(root string, catalog *i18n.Catalog, args []string) error {
	fs := flag.NewFlagSet("surface-review registry-baseline", flag.ContinueOnError)
	locale := fs.String("locale", "", "locale")
	reviewID := fs.String("review-id", "", "schema v2 review identity")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *locale == "" || *reviewID == "" || fs.NArg() != 0 {
		return fmt.Errorf("usage: surface-review registry-baseline --locale <locale> --review-id <schema-v2-review-id>")
	}
	baseline, path, err := i18n.RecordLocaleSurfaceReviewRegistryBaseline(root, *locale, *reviewID, catalog)
	if err != nil {
		return err
	}
	fmt.Printf("Locale Surface Review registry baseline recorded: locale=%s review_id=%s gate_sha256=%s path=%s\n", baseline.Locale, baseline.ReviewID, baseline.GateSHA256, path)
	return nil
}

// Check the recorded file and explicit unfinished scaffold markers only.
// The decision itself belongs to the independent reviewer.
func validateTourReviewEvidence(root, locale, path string, evidence []byte) error {
	if err := i18n.ValidateReviewerMarkdown(path, evidence); err != nil {
		return err
	}
	if strings.Contains(string(evidence), "`REVIEWER_TO_COMPLETE`") {
		return fmt.Errorf("unfinished Tour Surface Reviewer evidence")
	}
	data, err := readRegularBundleFile(filepath.Join(root, "production", "identity.json"))
	if err != nil {
		return fmt.Errorf("read production identity: %w", err)
	}
	var identity finalizeIdentity
	if err := json.Unmarshal(data, &identity); err != nil {
		return fmt.Errorf("malformed production identity")
	}
	profiles := []finalizeProfile{}
	for _, profile := range identity.Locales {
		if profile.Locale == locale {
			profiles = append(profiles, profile)
		}
	}
	if len(profiles) != 1 {
		return fmt.Errorf("production identity must contain exactly one locale %s", locale)
	}
	if profiles[0].State != "first-production" {
		return nil
	}
	return validateFinalizationPlaceholder(evidence)
}
